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

type OpenAIProvider struct{}

func NewOpenAIProvider() *OpenAIProvider {
	return &OpenAIProvider{}
}

func (p *OpenAIProvider) GenerateReport(ctx context.Context, apiKey string, model string, text string, imageBase64 string) (*models.GenerateResponse, error) {
	url := "https://api.openai.com/v1/chat/completions"

	systemPrompt := `You are an expert meteorologist. Analyze the provided text and image (if any) about a tornado or severe weather event.
Return a JSON object with the following keys:
- title: A short title for the event.
- description: A detailed meteorological description.
- publishText: A text ready to be published as an alert.`

	// Construct message content
	var content []map[string]interface{}
	content = append(content, map[string]interface{}{
		"type": "text",
		"text": text,
	})

	if imageBase64 != "" {
		content = append(content, map[string]interface{}{
			"type": "image_url",
			"image_url": map[string]interface{}{
				"url": fmt.Sprintf("data:image/jpeg;base64,%s", imageBase64),
			},
		})
	}

	reqBody := map[string]interface{}{
		"model": ResolveModel("openai", model),
		"messages": []map[string]interface{}{
			{
				"role":    "system",
				"content": systemPrompt,
			},
			{
				"role":    "user",
				"content": content,
			},
		},
		"response_format": map[string]interface{}{
			"type": "json_object",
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
	req.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("openai api error: %s", string(bodyBytes))
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if len(result.Choices) == 0 {
		return nil, fmt.Errorf("empty response from openai")
	}

	jsonText := result.Choices[0].Message.Content

	var genResp models.GenerateResponse
	if err := json.Unmarshal([]byte(jsonText), &genResp); err != nil {
		return nil, err
	}

	return &genResp, nil
}
