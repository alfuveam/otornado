package handlers

import (
	"log"

	"github.com/gofiber/fiber/v2"
)

// serverError registra a causa no log e responde 500 só com a mensagem pública.
func serverError(c *fiber.Ctx, err error, msg string) error {
	log.Printf("ERRO %s %s: %s: %v", c.Method(), c.Path(), msg, err)
	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": msg})
}
