package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"otornado-backend/internal/models"
	"strings"
)

type AnthropicProvider struct{}

func NewAnthropicProvider() *AnthropicProvider {
	return &AnthropicProvider{}
}

func (p *AnthropicProvider) GenerateReport(ctx context.Context, apiKey string, model string, text string, imageBase64 string) (*models.GenerateResponse, error) {
	url := "https://api.anthropic.com/v1/messages"

	systemPrompt := `You are an expert meteorologist. Analyze the provided text and image (if any) about a tornado or severe weather event.
Return ONLY a valid JSON object with the following keys and no markdown wrapping:
{
  "title": "A short title for the event",
  "description": "A detailed meteorological description",
  "publishText": "A text ready to be published as an alert"
}`

	var content []map[string]interface{}

	if imageBase64 != "" {
		content = append(content, map[string]interface{}{
			"type": "image",
			"source": map[string]interface{}{
				"type":       "base64",
				"media_type": "image/jpeg",
				"data":       imageBase64,
			},
		})
	}

	content = append(content, map[string]interface{}{
		"type": "text",
		"text": text,
	})

	reqBody := map[string]interface{}{
		"model":      ResolveModel("anthropic", model),
		"max_tokens": AnthropicMaxTokens,
		"system":     systemPrompt,
		"messages": []map[string]interface{}{
			{
				"role":    "user",
				"content": content,
			},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("anthropic api error: %s", string(bodyBytes))
	}

	jsonText, err := ReadAnthropicText(resp.Body)
	if err != nil {
		return nil, err
	}
	// Mesmo pedindo JSON puro, o modelo às vezes embrulha em ```json ... ```.
	jsonText = strings.TrimSpace(jsonText)
	jsonText = strings.TrimPrefix(jsonText, "```json")
	jsonText = strings.TrimPrefix(jsonText, "```")
	jsonText = strings.TrimSuffix(jsonText, "```")
	jsonText = strings.TrimSpace(jsonText)

	var genResp models.GenerateResponse
	if err := json.Unmarshal([]byte(jsonText), &genResp); err != nil {
		return nil, err
	}

	return &genResp, nil
}
