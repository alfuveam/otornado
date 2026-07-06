package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"otornado-backend/internal/models"
)

type AnthropicProvider struct{}

func NewAnthropicProvider() *AnthropicProvider {
	return &AnthropicProvider{}
}

func (p *AnthropicProvider) GenerateReport(ctx context.Context, apiKey string, text string, imageBase64 string) (*models.GenerateResponse, error) {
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
		"model":      "claude-3-opus-20240229", // or sonnet
		"max_tokens": 1024,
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

	var result struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if len(result.Content) == 0 {
		return nil, fmt.Errorf("empty response from anthropic")
	}

	jsonText := result.Content[0].Text

	var genResp models.GenerateResponse
	if err := json.Unmarshal([]byte(jsonText), &genResp); err != nil {
		return nil, err
	}

	return &genResp, nil
}
