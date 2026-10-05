package main

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

// O Fiber dá panic na subida se uma origem da lista for inválida; garante que
// as origens do app (capacitor://localhost) passam e recebem o header.
func TestCorsAcceptsAppOrigins(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://otornado.com, https://www.otornado.com")
	app := fiber.New()
	app.Use(cors.New(cors.Config{AllowOrigins: allowedOrigins(), AllowCredentials: true}))
	app.Get("/", func(c *fiber.Ctx) error { return c.SendString("ok") })

	for _, origin := range []string{"https://otornado.com", "https://localhost", "capacitor://localhost"} {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Origin", origin)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if got := resp.Header.Get("Access-Control-Allow-Origin"); got != origin {
			t.Errorf("Origin %s: Access-Control-Allow-Origin = %q", origin, got)
		}
	}
}
