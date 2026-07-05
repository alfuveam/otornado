package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

type GenerateRequest struct {
	Provider string `json:"provider"`
	APIKey   string `json:"apiKey"`
	Text     string `json:"text"`
	Image    string `json:"image"` // base64
}

func main() {
	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept",
	}))

	app.Post("/api/generate", func(c *fiber.Ctx) error {
		var req GenerateRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
		}

		// Aqui iremos implementar a chamada para o provedor selecionado (OpenAI, Gemini, etc)
		// Para o escopo inicial, vamos mockar a resposta para estruturar o frontend.
		
		title := "Tornado F5 registrado na região Sul"
		description := "Um evento meteorológico severo ocorreu com ventos superiores a 400 km/h, causando danos massivos. A análise visual confirma a presença de um vórtice robusto."
		publishText := "Alerta Meteorológico: Um Tornado F5 foi confirmado hoje. Moradores devem buscar abrigo imediatamente. Danos estruturais significativos já foram reportados. " + req.Text

		return c.JSON(fiber.Map{
			"title":       title,
			"description": description,
			"publishText": publishText,
		})
	})

	log.Println("Server running on port 8100")
	log.Fatal(app.Listen(":8100"))
}
