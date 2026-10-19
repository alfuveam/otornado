package handlers

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const turnstileVerifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

var turnstileClient = &http.Client{Timeout: 10 * time.Second}

// turnstileConfigured diz se TURNSTILE_SECRET_KEY está definida. Sem ela login
// e cadastro por e-mail são recusados: falhar aberto liberaria criação de
// contas em massa e força bruta de senha em prod.
func turnstileConfigured() bool {
	return strings.TrimSpace(os.Getenv("TURNSTILE_SECRET_KEY")) != ""
}

// verifyTurnstile confere com a Cloudflare o token gerado pelo widget. Cada
// token só vale uma vez e expira em 5 minutos.
func verifyTurnstile(token, remoteIP string) bool {
	if token == "" || len(token) > 2048 {
		return false
	}
	form := url.Values{
		"secret":   {strings.TrimSpace(os.Getenv("TURNSTILE_SECRET_KEY"))},
		"response": {token},
	}
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}
	resp, err := turnstileClient.PostForm(turnstileVerifyURL, form)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	var result struct {
		Success bool `json:"success"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&result) != nil {
		return false
	}
	return result.Success
}
