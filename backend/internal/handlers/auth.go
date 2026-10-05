package handlers

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"strings"

	"otornado-backend/internal/auth"
	"otornado-backend/internal/database"
	"otornado-backend/internal/models"

	"github.com/gofiber/fiber/v2"
)

type GoogleVerifyRequest struct {
	Credential string `json:"credential"`
}

// AuthGoogleVerifyHandler receives the Google ID Token from the frontend and verifies it
func AuthGoogleVerifyHandler(c *fiber.Ctx) error {
	var req GoogleVerifyRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	// Verify token with Google API directly to avoid extra libraries
	resp, err := http.Get("https://oauth2.googleapis.com/tokeninfo?id_token=" + url.QueryEscape(req.Credential))
	if err != nil || resp.StatusCode != 200 {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid Google token"})
	}
	defer resp.Body.Close()

	var googleUser struct {
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified string `json:"email_verified"`
		Name          string `json:"name"`
		Aud           string `json:"aud"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&googleUser); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to parse Google response"})
	}

	// O tokeninfo aceita token de QUALQUER app do Google; só o aud garante que
	// ele foi emitido para o nosso client id.
	if !allowedGoogleAudience(googleUser.Aud) || googleUser.Sub == "" || googleUser.EmailVerified != "true" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid Google token"})
	}

	// Check if user exists in DB
	var user models.User
	result := database.DB.Where("provider = ? AND provider_id = ?", "google", googleUser.Sub).First(&user)
	
	if result.Error != nil {
		// User does not exist, create a new one
		user = models.User{
			Name:       googleUser.Name,
			Email:      googleUser.Email,
			Provider:   "google",
			ProviderID: googleUser.Sub,
			Role:       models.RoleUser,
		}
		if err := database.DB.Create(&user).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create user"})
		}
	}

	// Generate JWT
	token, err := auth.GenerateJWT(user.ID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to generate token"})
	}

	return c.JSON(fiber.Map{"token": token, "user": user})
}

// allowedGoogleAudience confere o aud contra o Client ID Web (GOOGLE_CLIENT_ID:
// site e app Android) e o iOS (GOOGLE_IOS_CLIENT_ID, opcional), porque o login
// nativo do iPhone pode emitir o token para o Client ID iOS.
func allowedGoogleAudience(aud string) bool {
	for _, key := range []string{"GOOGLE_CLIENT_ID", "GOOGLE_IOS_CLIENT_ID"} {
		if id := strings.TrimSpace(os.Getenv(key)); id != "" && id == aud {
			return true
		}
	}
	return false
}

// AuthMeHandler returns the current authenticated user's details
func AuthMeHandler(c *fiber.Ctx) error {
	userID := auth.GetUserIDFromContext(c)

	var user models.User
	if err := database.DB.First(&user, "id = ?", userID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User not found"})
	}

	return c.JSON(user)
}
