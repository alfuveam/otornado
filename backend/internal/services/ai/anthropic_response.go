package ai

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// AnthropicMaxTokens é o teto de saída das chamadas à Anthropic. Os modelos
// atuais pensam antes de responder e esse raciocínio conta no max_tokens;
// com 1024 a resposta era cortada antes de sobrar texto.
const AnthropicMaxTokens = 16000

// ReadAnthropicText junta os blocos "text" de uma resposta de /v1/messages.
// O content não começa necessariamente por texto: nos modelos atuais o
// primeiro bloco costuma ser "thinking" (com texto vazio), por isso ler
// content[0].text devolvia sempre "".
func ReadAnthropicText(body io.Reader) (string, error) {
	var res struct {
		StopReason string `json:"stop_reason"`
		Content    []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		StopDetails *struct {
			Category    string `json:"category"`
			Explanation string `json:"explanation"`
		} `json:"stop_details"`
	}
	if err := json.NewDecoder(body).Decode(&res); err != nil {
		return "", err
	}

	if res.StopReason == "refusal" {
		msg := "a Anthropic recusou a solicitação"
		if res.StopDetails != nil && res.StopDetails.Explanation != "" {
			msg += ": " + res.StopDetails.Explanation
		}
		return "", fmt.Errorf("%s", msg)
	}

	var sb strings.Builder
	for _, block := range res.Content {
		if block.Type == "text" {
			sb.WriteString(block.Text)
		}
	}
	text := strings.TrimSpace(sb.String())

	if text == "" {
		if res.StopReason == "max_tokens" {
			return "", fmt.Errorf("a resposta da Anthropic atingiu o limite de tokens antes de gerar texto")
		}
		return "", fmt.Errorf("empty response from anthropic (stop_reason: %s)", res.StopReason)
	}
	return text, nil
}
