package handlers

import (
	"otornado-backend/internal/auth"
	"otornado-backend/internal/database"
	"otornado-backend/internal/models"

	"github.com/gofiber/fiber/v2"
)

// CheckActiveUserMiddleware ensures that the authenticated user is not blocked.
func CheckActiveUserMiddleware(c *fiber.Ctx) error {
	userID := auth.GetUserIDFromContext(c)
	if userID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Não autenticado"})
	}

	row, err := database.Queries.GetUserByID(c.UserContext(), userID)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Usuário não encontrado"})
	}
	if row.PasswordChangedAt != nil && auth.IssuedBefore(c, *row.PasswordChangedAt) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Sua senha foi trocada. Entre de novo."})
	}
	user := userFromDB(row)

	if user.IsBlocked {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":       "Sua conta está suspensa ou bloqueada. Entre em contato com a administração.",
			"isBlocked":   true,
			"blockReason": user.BlockReason,
		})
	}

	// Attach full user model to context for subsequent handlers
	c.Locals("user_model", user)
	return c.Next()
}

// RequireRoleMiddleware checks if the user has one of the required roles.
func RequireRoleMiddleware(allowedRoles ...int) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var user models.User

		// Try getting user from context
		if val := c.Locals("user_model"); val != nil {
			if u, ok := val.(models.User); ok {
				user = u
			}
		}

		// Fallback: fetch from DB
		if user.ID == "" {
			userID := auth.GetUserIDFromContext(c)
			if userID == "" {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Não autenticado"})
			}
			row, err := database.Queries.GetUserByID(c.UserContext(), userID)
			if err != nil {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Usuário não encontrado"})
			}
			user = userFromDB(row)
			c.Locals("user_model", user)
		}

		for _, role := range allowedRoles {
			if user.Role == role {
				return c.Next()
			}
		}

		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "Acesso negado: você não possui permissão para acessar este recurso.",
		})
	}
}
