package main

import (
	"log"

	"otornado-backend/internal/auth"
	"otornado-backend/internal/database"
	"otornado-backend/internal/handlers"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	jwtware "github.com/gofiber/contrib/jwt"
	"github.com/joho/godotenv"
)

func main() {
	// Carrega variáveis de ambiente (pode ignorar erro se rodar pelo docker e já existirem)
	_ = godotenv.Load()

	// Conecta ao banco de dados
	database.Connect()

	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	// Auth Routes
	app.Post("/api/auth/google/verify", handlers.AuthGoogleVerifyHandler)

	// Public Report Routes
	app.Get("/api/reports/public", handlers.GetPublicReportsHandler)
	app.Post("/api/improve", handlers.ImproveContentHandler)

	// JWT Middleware for protected routes
	jwtMiddleware := jwtware.New(jwtware.Config{
		SigningKey: jwtware.SigningKey{Key: auth.JWTSecret},
	})

	// Protected Routes
	app.Get("/api/auth/me", jwtMiddleware, handlers.AuthMeHandler)
	app.Get("/api/reports/me", jwtMiddleware, handlers.GetMyReportsHandler)
	app.Post("/api/generate", jwtMiddleware, handlers.GenerateReportHandler)
	app.Post("/api/reports", jwtMiddleware, handlers.SaveReportHandler)
	app.Put("/api/reports/:id", jwtMiddleware, handlers.UpdateReportHandler)
	app.Delete("/api/reports/:id", jwtMiddleware, handlers.DeleteReportHandler)

	log.Println("Server running on port 8101")
	log.Fatal(app.Listen(":8101"))
}
