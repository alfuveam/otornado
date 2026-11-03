package ai

import (
	"context"
	"otornado-backend/internal/models"
	"strings"
)

// Provider is the interface for all AI providers
type Provider interface {
	GenerateReport(ctx context.Context, apiKey string, model string, text string, imageBase64 string) (*models.GenerateResponse, error)
}

// DefaultModels é usado quando o usuário não informa um modelo para o provedor.
var DefaultModels = map[string]string{
	"gemini":    "gemini-3.5-flash",
	"openai":    "gpt-4o",
	"anthropic": "claude-sonnet-5-5",
}

// ResolveModel devolve o modelo escolhido pelo usuário ou o padrão do provedor.
func ResolveModel(provider, model string) string {
	if m := strings.TrimSpace(model); m != "" {
		return m
	}
	return DefaultModels[provider]
}
