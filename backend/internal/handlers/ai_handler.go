package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"otornado-backend/internal/models"
	"otornado-backend/internal/services/ai"

	"github.com/gofiber/fiber/v2"
)

type ImproveRequest struct {
	Provider     string `json:"provider"`
	APIKey       string `json:"apiKey"`
	Model        string `json:"model"`
	Text         string `json:"text"`
	Prompt       string `json:"prompt"`
	SystemPrompt string `json:"systemPrompt"`
	// Language of the document (pt-BR, en or es); the result is written in it.
	Language string `json:"language"`
}

type ImproveResponse struct {
	Result string `json:"result"`
}

func ImproveContentHandler(c *fiber.Ctx) error {
	var req ImproveRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.APIKey == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "API Key is required"})
	}
	if req.Text == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Text to improve is required"})
	}

	systemPrompt := "You are a helpful AI assistant. Your task is to process the following text according to the user's prompt. Do NOT wrap the result in JSON or markdown code blocks unless requested. Just return the processed text."
	if req.SystemPrompt != "" {
		systemPrompt = fmt.Sprintf("%s\n\nActive Skill Instructions:\n%s", systemPrompt, req.SystemPrompt)
	}
	if instruction := models.LanguageInstruction(req.Language); instruction != "" {
		systemPrompt = fmt.Sprintf("%s\n\n%s", systemPrompt, instruction)
	}
	userContent := fmt.Sprintf("User Prompt: %s\n\nText to process:\n%s", req.Prompt, req.Text)

	var result string
	var err error

	switch req.Provider {
	case "gemini", "":
		result, err = improveWithGemini(req.APIKey, ai.ResolveModel("gemini", req.Model), systemPrompt, userContent)
	case "openai":
		result, err = improveWithOpenAI(req.APIKey, ai.ResolveModel("openai", req.Model), systemPrompt, userContent)
	case "anthropic":
		result, err = improveWithAnthropic(req.APIKey, ai.ResolveModel("anthropic", req.Model), systemPrompt, userContent)
	default:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Unsupported provider"})
	}

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(ImproveResponse{Result: result})
}

func improveWithGemini(apiKey, model, systemPrompt, userContent string) (string, error) {
	endpoint := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", url.PathEscape(model), apiKey)

	reqBody := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"parts": []map[string]interface{}{
					{"text": systemPrompt + "\n\n" + userContent},
				},
			},
		},
	}

	jsonData, _ := json.Marshal(reqBody)
	resp, err := http.Post(endpoint, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("gemini api error: %s", string(body))
	}

	var res struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return "", err
	}

	if len(res.Candidates) > 0 && len(res.Candidates[0].Content.Parts) > 0 {
		return res.Candidates[0].Content.Parts[0].Text, nil
	}
	return "", fmt.Errorf("empty response from gemini")
}

func improveWithOpenAI(apiKey, model, systemPrompt, userContent string) (string, error) {
	url := "https://api.openai.com/v1/chat/completions"

	reqBody := map[string]interface{}{
		"model": model,
		"messages": []map[string]interface{}{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userContent},
		},
	}

	jsonData, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("openai api error: %s", string(body))
	}

	var res struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return "", err
	}

	if len(res.Choices) > 0 {
		return res.Choices[0].Message.Content, nil
	}
	return "", fmt.Errorf("empty response from openai")
}

func improveWithAnthropic(apiKey, model, systemPrompt, userContent string) (string, error) {
	url := "https://api.anthropic.com/v1/messages"

	reqBody := map[string]interface{}{
		"model":      model,
		"max_tokens": ai.AnthropicMaxTokens,
		"system":     systemPrompt,
		"messages": []map[string]interface{}{
			{"role": "user", "content": userContent},
		},
	}

	jsonData, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("anthropic api error: %s", string(body))
	}

	return ai.ReadAnthropicText(resp.Body)
}
