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

	"otornado-backend/internal/database"
	"otornado-backend/internal/loginguard"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type captchaAlwaysOK struct{}

func (captchaAlwaysOK) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(bytes.NewBufferString(`{"success":true}`))}, nil
}

// TEST_DATABASE_URL (banco migrado) go test ./internal/handlers/ -run Lockout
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
	t.Setenv("TURNSTILE_SECRET_KEY", "x")
	oldPool, oldQueries, oldTransport := database.Pool, database.Queries, turnstileClient.Transport
	database.SetPool(db)
	turnstileClient.Transport = captchaAlwaysOK{}
	email := fmt.Sprintf("lock%d@example.com", time.Now().UnixNano())
	subject := loginguard.Subject("", email)
	t.Cleanup(func() {
		db.Exec(ctx, `DELETE FROM users WHERE email = $1`, email)
		db.Exec(ctx, `DELETE FROM login_failures WHERE subject = $1`, subject)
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
}
