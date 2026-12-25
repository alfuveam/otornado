package handlers

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"otornado-backend/internal/auth"
	"otornado-backend/internal/database"
	"otornado-backend/internal/loginguard"
	"otornado-backend/internal/migrations"

	jwtware "github.com/gofiber/contrib/jwt"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type captchaAlwaysOK struct{}

func (captchaAlwaysOK) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(bytes.NewBufferString(`{"success":true}`))}, nil
}

// TEST_DATABASE_URL=... go test ./internal/handlers/ -run Lockout
func TestLoginLockout(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL não definido")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	if err := migrations.Up(ctx, db); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TURNSTILE_SECRET_KEY", "x")
	t.Setenv("JWT_SECRET", strings.Repeat("s", 32))
	auth.Init()
	// Porta fechada: o aviso é reservado, mas nenhum e-mail sai.
	t.Setenv("SMTP_HOST", "127.0.0.1")
	t.Setenv("SMTP_PORT", "1")
	t.Setenv("SMTP_USERNAME", "x")
	t.Setenv("SMTP_PASSWORD", "x")
	oldPool, oldQueries, oldTransport := database.Pool, database.Queries, turnstileClient.Transport
	database.SetPool(db)
	turnstileClient.Transport = captchaAlwaysOK{}
	email := fmt.Sprintf("lock%d@example.com", time.Now().UnixNano())
	subject := loginguard.Subject("", email)
	t.Cleanup(func() {
		db.Exec(ctx, `DELETE FROM users WHERE email = $1`, email)
		for _, table := range []string{"login_failures", "login_notices", "login_known_ips"} {
			db.Exec(ctx, `DELETE FROM `+table+` WHERE subject = $1`, subject)
		}
		database.Pool, database.Queries, turnstileClient.Transport = oldPool, oldQueries, oldTransport
		db.Close()
	})
	hash, err := bcrypt.GenerateFromPassword([]byte("certa-certa"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO users (name, email, password, provider, provider_id) VALUES ('Ana', $1, $2, 'local', '')`, email, string(hash)); err != nil {
		t.Fatal(err)
	}
	app := fiber.New()
	app.Post("/login", AuthLoginHandler)
	login := func(password, ip string) (int, string) {
		r := httptest.NewRequest("POST", "/login", strings.NewReader(fmt.Sprintf(`{"email":%q,"password":%q,"captchaToken":"x"}`, email, password)))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Real-IP", ip)
		res, err := app.Test(r, 5000)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(body)
	}
	const ip = "203.0.113.7"
	for i := 1; i <= loginguard.MaxFailures; i++ {
		if code, body := login("errada-errada", ip); code != 401 {
			t.Fatalf("erro %d: %d %s", i, code, body)
		}
	}
	if code, body := login("certa-certa", ip); code != 429 {
		t.Fatalf("a senha certa passou durante o bloqueio: %d %s", code, body)
	}
	if code, body := login("certa-certa", "203.0.113.8"); code != 200 {
		t.Fatalf("o dono, em outro IP, não entrou: %d %s", code, body)
	}
	if loginguard.ClaimNotice(ctx, db, subject) {
		t.Fatal("o aviso por e-mail não foi pedido")
	}

	// Recuperação de senha
	codes := make(chan string, 1)
	oldSend := sendRecoveryCode
	sendRecoveryCode = func(_, _, _, code string, _ int) error { codes <- code; return nil }
	t.Cleanup(func() { sendRecoveryCode = oldSend })
	app.Post("/recovery", AuthRecoveryHandler)
	app.Post("/reset", AuthRecoveryResetHandler)
	jwtOnly := jwtware.New(jwtware.Config{SigningKey: jwtware.SigningKey{Key: auth.JWTSecret}})
	app.Get("/me", jwtOnly, CheckActiveUserMiddleware, AuthMeHandler)
	post := func(path, body string) (int, string) {
		r := httptest.NewRequest("POST", path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Real-IP", ip)
		res, err := app.Test(r, 5000)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}
	me := func(token string) int {
		r := httptest.NewRequest("GET", "/me", nil)
		r.Header.Set("Authorization", "Bearer "+token)
		res, err := app.Test(r, 5000)
		if err != nil {
			t.Fatal(err)
		}
		return res.StatusCode
	}
	ask := func(who string) string {
		code, body := post("/recovery", fmt.Sprintf(`{"email":%q,"captchaToken":"x"}`, who))
		if code != 200 {
			t.Fatalf("pedir código: %d %s", code, body)
		}
		return body
	}
	reset := func(code, password string) int {
		status, _ := post("/reset", fmt.Sprintf(`{"email":%q,"code":%q,"password":%q}`, email, code, password))
		return status
	}
	var userID string
	if err := db.QueryRow(ctx, `SELECT id::text FROM users WHERE email = $1`, email).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	oldToken, err := auth.GenerateJWT(userID)
	if err != nil {
		t.Fatal(err)
	}
	if me(oldToken) != 200 {
		t.Fatal("o token devia valer antes da troca")
	}
	if ask(email) != ask("ninguem-"+email) {
		t.Fatal("a resposta revela quem tem conta")
	}
	first := <-codes
	wrong := "000000"
	if first == wrong {
		wrong = "000001"
	}
	for range recoveryMaxAttempts {
		if reset(wrong, "nova-senha-1") != 400 {
			t.Fatal("código errado aceito")
		}
	}
	if reset(first, "nova-senha-1") != 400 {
		t.Fatal("o código vale depois de 5 erros")
	}
	db.Exec(ctx, `UPDATE password_recoveries SET created_at = created_at - interval '2 minutes' WHERE user_id = $1`, userID)
	ask(email)
	select {
	case <-codes:
		t.Fatal("código esgotado foi trocado antes de vencer")
	case <-time.After(100 * time.Millisecond):
	}
	db.Exec(ctx, `UPDATE password_recoveries SET expires_at = now() WHERE user_id = $1`, userID)
	ask(email)
	second := <-codes
	time.Sleep(1100 * time.Millisecond) // o "iat" do token tem precisão de segundos
	if reset(second, "nova-senha-1") != 200 {
		t.Fatal("código certo recusado")
	}
	if reset(second, "outra-senha-1") != 400 {
		t.Fatal("código usado duas vezes")
	}
	if me(oldToken) != 401 {
		t.Fatal("o token antigo continua valendo depois da troca de senha")
	}
	// Trocar a senha encerra o bloqueio deste IP.
	if code, body := login("nova-senha-1", ip); code != 200 {
		t.Fatalf("a senha nova não entrou: %d %s", code, body)
	}
}
