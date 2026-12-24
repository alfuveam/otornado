package handlers

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"otornado-backend/internal/auth"
	"otornado-backend/internal/database"
	sqldb "otornado-backend/internal/db"
	"otornado-backend/internal/loginguard"
	"otornado-backend/internal/mail"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	recoveryTTL         = 15 * time.Minute
	recoveryResendWait  = time.Minute
	recoveryMaxAttempts = 5
)

// sendRecoveryCode é trocado nos testes.
var sendRecoveryCode = mail.SendRecoveryCode

type RecoveryRequest struct {
	Email        string `json:"email"`
	Locale       string `json:"locale"`
	CaptchaToken string `json:"captchaToken"`
}

type RecoveryResetRequest struct {
	Email    string `json:"email"`
	Code     string `json:"code"`
	Password string `json:"password"`
}

// hashRecoveryCode usa o JWT_SECRET: só 6 dígitos, um hash simples seria revertido na hora
// por quem lesse o banco.
func hashRecoveryCode(userID, code string) string {
	mac := hmac.New(sha256.New, auth.JWTSecret)
	mac.Write([]byte("recovery:" + userID + ":" + strings.TrimSpace(code)))
	return hex.EncodeToString(mac.Sum(nil))
}

// AuthRecoveryHandler envia um código de 6 dígitos para trocar a senha. A resposta é a mesma
// quando o e-mail não tem conta (ou entra com Google), para não revelar quem tem.
func AuthRecoveryHandler(c *fiber.Ctx) error {
	var req RecoveryRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Requisição inválida"})
	}
	if ok, err := checkCaptcha(c, req.CaptchaToken); !ok {
		return err
	}
	if !mail.Configured() {
		log.Println("AVISO: recuperação de senha pedida, mas o SMTP não está configurado")
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "O envio de e-mail não está disponível no momento"})
	}
	sent := fiber.Map{"sent": true, "minutes": int(recoveryTTL.Minutes())}

	ctx := c.UserContext()
	user, err := database.Queries.GetLocalUserByEmail(ctx, normalizeEmail(req.Email))
	if errors.Is(err, pgx.ErrNoRows) {
		return c.JSON(sent)
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Falha ao gerar o código"})
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Falha ao gerar o código"})
	}
	code, now := fmt.Sprintf("%06d", n.Int64()), time.Now()
	saved, err := database.Queries.SavePasswordRecovery(ctx, sqldb.SavePasswordRecoveryParams{
		UserID: user.ID, CodeHash: hashRecoveryCode(user.ID, code), CreatedAt: now, ExpiresAt: now.Add(recoveryTTL),
		MaxAttempts: recoveryMaxAttempts, ResendBefore: now.Add(-recoveryResendWait),
	})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Falha ao gerar o código"})
	}
	if saved == 0 { // pedido repetido cedo demais: o código anterior continua valendo
		return c.JSON(sent)
	}
	// O fiber reaproveita a memória da requisição: a goroutine precisa de uma cópia.
	locale := strings.Clone(req.Locale)
	go func() {
		if err := sendRecoveryCode(user.Email, locale, user.Name, code, int(recoveryTTL.Minutes())); err != nil {
			log.Printf("código de recuperação do usuário %s: %v", user.ID, err)
		}
	}()
	return c.JSON(sent)
}

// AuthRecoveryResetHandler troca a senha com o código recebido por e-mail.
func AuthRecoveryResetHandler(c *fiber.Ctx) error {
	var req RecoveryResetRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Requisição inválida"})
	}
	if utf8.RuneCountInString(req.Password) < minPasswordLen || len(req.Password) > maxPasswordBytes {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "A senha precisa ter entre 8 caracteres e 72 bytes"})
	}
	invalid := func() error {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Código inválido ou expirado", "code": "invalid_code"})
	}
	failed := func(err error) error {
		log.Println("troca de senha:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Falha ao trocar a senha"})
	}

	ctx := c.UserContext()
	user, err := database.Queries.GetLocalUserByEmail(ctx, normalizeEmail(req.Email))
	if errors.Is(err, pgx.ErrNoRows) {
		return invalid()
	}
	if err != nil {
		return failed(err)
	}
	want, err := database.Queries.TryPasswordRecovery(ctx, sqldb.TryPasswordRecoveryParams{UserID: user.ID, MaxAttempts: recoveryMaxAttempts})
	if errors.Is(err, pgx.ErrNoRows) {
		return invalid()
	}
	if err != nil {
		return failed(err)
	}
	if !hmac.Equal([]byte(want), []byte(hashRecoveryCode(user.ID, req.Code))) {
		return invalid()
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return failed(err)
	}
	if err := database.Queries.SetUserPassword(ctx, sqldb.SetUserPasswordParams{ID: user.ID, Password: string(hash)}); err != nil {
		return failed(err)
	}
	if err := database.Queries.DeletePasswordRecovery(ctx, user.ID); err != nil {
		log.Println("apagar código usado:", err)
	}
	loginguard.Reset(ctx, database.Pool, loginguard.Subject("", user.Email), ClientIP(c))
	return c.JSON(fiber.Map{"changed": true})
}

// notifyLoginLocked avisa o dono, sem segurar a resposta, de que erraram a senha dele até
// bloquear o login. Sem SMTP configurado não gasta o aviso do dia.
func notifyLoginLocked(c *fiber.Ctx, subject, email, name, ip string) {
	if !mail.Configured() || !loginguard.ClaimNotice(c.UserContext(), database.Pool, subject) {
		return
	}
	site := strings.TrimRight(os.Getenv("FRONTEND_URL"), "/")
	if site == "" {
		site = "https://otornado.com"
	}
	ip, at := strings.Clone(ip), time.Now()
	go func() {
		if err := mail.SendLoginLocked(email, name, ip, site+"/auth/recuperar", at); err != nil {
			log.Println("aviso de login bloqueado:", err)
		}
	}()
}
