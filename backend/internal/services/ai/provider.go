package ai

import (
	"context"
	"otornado-backend/internal/models"
)

// Provider is the interface for all AI providers
type Provider interface {
	GenerateReport(ctx context.Context, apiKey string, text string, imageBase64 string) (*models.GenerateResponse, error)
}
