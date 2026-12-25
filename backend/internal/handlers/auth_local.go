package handlers

import (
	"errors"
	"net/mail"
	"strings"
	"unicode/utf8"

	"otornado-backend/internal/auth"
	"otornado-backend/internal/database"
	sqldb "otornado-backend/internal/db"
	"otornado-backend/internal/loginguard"
	"otornado-backend/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

const (
	minPasswordLen = 8
	// bcrypt ignora tudo depois de 72 bytes; acima disso a senha "funcionaria"
	// com qualquer sufixo.
	maxPasswordBytes = 72
)

// dummyHash é comparado quando o e-mail não existe, para o tempo de resposta
// não revelar quais e-mails têm conta.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("otornado-dummy-password"), bcrypt.DefaultCost)

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	// Token do widget Cloudflare Turnstile
	CaptchaToken string `json:"captchaToken"`
}

type LoginRequest struct {
	Email        string `json:"email"`
	Password     string `json:"password"`
	CaptchaToken string `json:"captchaToken"`
}

// ClientIP é o IP real do visitante: atrás do nginx c.IP() é o proxy, e ele
// sobrescreve X-Real-IP com o IP de quem conectou.
func ClientIP(c *fiber.Ctx) string {
	if ip := c.Get("X-Real-IP"); ip != "" {
		return ip
	}
	return c.IP()
}

// checkCaptcha confere o token do Turnstile; quando falha, devolve false e a
// resposta de erro já escrita.
func checkCaptcha(c *fiber.Ctx, token string) (bool, error) {
	if !turnstileConfigured() {
		return false, c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "Acesso por e-mail indisponível no momento"})
	}
	if !verifyTurnstile(token, ClientIP(c)) {
		return false, c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Verificação de segurança falhou. Tente novamente.", "captcha": true})
	}
	return true, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// validateRegister devolve a mensagem de erro para o usuário, ou "" se válido.
func validateRegister(req RegisterRequest) string {
	if n := utf8.RuneCountInString(req.Name); n < 2 || n > 255 {
		return "Informe seu nome (2 a 255 caracteres)"
	}
	if addr, err := mail.ParseAddress(req.Email); err != nil || addr.Address != req.Email || len(req.Email) > 255 {
		return "E-mail inválido"
	}
	if utf8.RuneCountInString(req.Password) < minPasswordLen {
		return "A senha precisa ter pelo menos 8 caracteres"
	}
	if len(req.Password) > maxPasswordBytes {
		return "A senha pode ter no máximo 72 bytes"
	}
	return ""
}

// AuthRegisterHandler cria uma conta com e-mail e senha (sem Google).
func AuthRegisterHandler(c *fiber.Ctx) error {
	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Requisição inválida"})
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Email = normalizeEmail(req.Email)
	if msg := validateRegister(req); msg != "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": msg})
	}
	if ok, err := checkCaptcha(c, req.CaptchaToken); !ok {
		return err
	}

	ctx := c.UserContext()
	// lower(email): contas do Google gravaram o e-mail como veio do Google.
	count, _ := database.Queries.CountUsersByLowerEmail(ctx, req.Email)
	if count > 0 {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "Este e-mail já está cadastrado"})
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Falha ao criar a conta"})
	}

	created, err := database.Queries.CreateUser(ctx, sqldb.CreateUserParams{
		Name:       req.Name,
		Email:      req.Email,
		Password:   string(hash),
		Role:       int32Ptr(models.RoleUser),
		Provider:   strPtr("local"),
		ProviderID: strPtr(""),
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if (errors.As(err, &pgErr) && pgErr.Code == "23505") || strings.Contains(err.Error(), "duplicate key") {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "Este e-mail já está cadastrado"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Falha ao criar a conta"})
	}
	user := userFromDB(created)

	token, err := auth.GenerateJWT(user.ID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to generate token"})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"token": token, "user": user})
}

// AuthLoginHandler autentica uma conta criada por AuthRegisterHandler.
func AuthLoginHandler(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Requisição inválida"})
	}
	req.Email = normalizeEmail(req.Email)
	// Antes do bcrypt: sem captcha válido nem chega a testar a senha.
	if ok, err := checkCaptcha(c, req.CaptchaToken); !ok {
		return err
	}

	// Função, não valor: c.Status() já gravaria 401 na resposta mesmo no sucesso.
	invalid := func() error {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "E-mail ou senha incorretos"})
	}

	ctx, db, ip, subject := c.UserContext(), database.Pool, ClientIP(c), loginguard.Subject("", req.Email)
	if loginguard.Locked(ctx, db, subject, ip) {
		return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{"error": loginguard.Message})
	}

	row, err := database.Queries.GetLocalUserByEmail(c.UserContext(), req.Email)
	if err != nil || row.Password == "" || len(req.Password) > maxPasswordBytes {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(req.Password))
		if err == nil || errors.Is(err, pgx.ErrNoRows) {
			loginguard.Fail(ctx, db, subject, ip)
		}
		return invalid()
	}
	user := userFromDB(row)
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
		if loginguard.Fail(ctx, db, subject, ip) {
			notifyLoginLocked(c, subject, user.Email, user.Name, ip)
		}
		return invalid()
	}
	loginguard.Reset(ctx, db, subject, ip)

	token, err := auth.GenerateJWT(user.ID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to generate token"})
	}
	return c.JSON(fiber.Map{"token": token, "user": user})
}
