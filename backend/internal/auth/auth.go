package auth

import (
	"log"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

var JWTSecret []byte

// Init reads JWT_SECRET; must run after godotenv.Load(), so it is not an init().
func Init() {
	JWTSecret = []byte(os.Getenv("JWT_SECRET"))
	// Sem segredo, qualquer um conseguiria assinar um token (inclusive de admin).
	if len(JWTSecret) < 32 {
		log.Fatal("JWT_SECRET precisa estar definido com pelo menos 32 caracteres (gere com: openssl rand -hex 32)")
	}
}

// GenerateJWT creates a new JWT token for a user ID
func GenerateJWT(userID string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"iat":     time.Now().Unix(),
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(JWTSecret)
}

// GetUserIDFromContext extracts the user ID from the Fiber context (set by JWT middleware)
func GetUserIDFromContext(c *fiber.Ctx) string {
	user := c.Locals("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)
	id := claims["user_id"].(string)
	return id
}

// IssuedBefore reports whether the token in the context is older than t. Tokens without "iat"
// predate the claim and count as older.
func IssuedBefore(c *fiber.Ctx, t time.Time) bool {
	iat, err := c.Locals("user").(*jwt.Token).Claims.GetIssuedAt()
	return err != nil || iat == nil || iat.Unix() < t.Unix()
}

// GetOptionalUserID returns the user ID from the Authorization header on public
// routes, or "" when there is no valid token.
func GetOptionalUserID(c *fiber.Ctx) string {
	header := c.Get(fiber.HeaderAuthorization)
	raw, ok := strings.CutPrefix(header, "Bearer ")
	if !ok || raw == "" {
		return ""
	}

	token, err := jwt.Parse(raw, func(t *jwt.Token) (interface{}, error) {
		return JWTSecret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil || !token.Valid {
		return ""
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return ""
	}
	id, _ := claims["user_id"].(string)
	return id
}
