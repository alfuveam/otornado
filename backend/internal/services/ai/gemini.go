package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"otornado-backend/internal/models"
)

type GeminiProvider struct{}

func NewGeminiProvider() *GeminiProvider {
	return &GeminiProvider{}
}

func (p *GeminiProvider) GenerateReport(ctx context.Context, apiKey string, model string, text string, imageBase64 string) (*models.GenerateResponse, error) {
	endpoint := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", url.PathEscape(ResolveModel("gemini", model)), apiKey)

	systemPrompt := `You are an expert meteorologist. Analyze the provided text and image (if any) about a tornado or severe weather event.
Return a JSON object with the following keys:
- title: A short title for the event.
- description: A detailed meteorological description.
- publishText: A text ready to be published as an alert.`

	// Construct request body
	// This is a simplified version. Gemini accepts 'parts' with 'text' and 'inline_data' for images.
	var parts []map[string]interface{}
	parts = append(parts, map[string]interface{}{"text": systemPrompt + "\n\nUser Input:\n" + text})

	if imageBase64 != "" {
		parts = append(parts, map[string]interface{}{
			"inline_data": map[string]interface{}{
				"mime_type": "image/jpeg", // Assuming JPEG for now, could be passed or detected
				"data":      imageBase64,
			},
		})
	}

	reqBody := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"parts": parts,
			},
		},
		"generationConfig": map[string]interface{}{
			"response_mime_type": "application/json",
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("gemini api error: %s", string(bodyBytes))
	}

	var result struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if len(result.Candidates) == 0 || len(result.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("empty response from gemini")
	}

	jsonText := result.Candidates[0].Content.Parts[0].Text

	var genResp models.GenerateResponse
	if err := json.Unmarshal([]byte(jsonText), &genResp); err != nil {
		return nil, err
	}

	return &genResp, nil
}
