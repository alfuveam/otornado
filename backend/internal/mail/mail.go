// Package mail envia e-mails via SMTP (porta 465 com TLS implícito, demais com STARTTLS).
package mail

import (
	"bytes"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"html/template"
	"mime"
	"mime/quotedprintable"
	"net"
	netmail "net/mail"
	"net/smtp"
	"os"
	"strings"
	"time"
)

var ErrNotConfigured = errors.New("SMTP não configurado")

// Configured informa se há SMTP configurado para envio.
func Configured() bool {
	return os.Getenv("SMTP_HOST") != "" && os.Getenv("SMTP_USERNAME") != "" && os.Getenv("SMTP_PASSWORD") != ""
}

func send(to, subject, htmlBody string) error {
	if !Configured() {
		return ErrNotConfigured
	}
	host, port := os.Getenv("SMTP_HOST"), os.Getenv("SMTP_PORT")
	if port == "" {
		port = "587"
	}
	from := os.Getenv("SMTP_FROM")
	if from == "" {
		from = os.Getenv("SMTP_USERNAME")
	}

	// o envelope precisa do endereço puro; o cabeçalho pode ter nome de exibição
	envelopeFrom := from
	if addr, err := netmail.ParseAddress(from); err == nil {
		envelopeFrom = addr.Address
	}
	domain := "localhost"
	if i := strings.LastIndex(envelopeFrom, "@"); i >= 0 {
		domain = envelopeFrom[i+1:]
	}
	idBytes := make([]byte, 16)
	_, _ = rand.Read(idBytes)

	// Date e Message-ID são exigidos por receptores rígidos (Outlook/Hotmail, Gmail);
	// assunto com acentos precisa ser codificado (RFC 2047).
	headers := [][2]string{
		{"From", from},
		{"To", to},
		{"Subject", mime.QEncoding.Encode("UTF-8", subject)},
		{"Date", time.Now().Format(time.RFC1123Z)},
		{"Message-ID", fmt.Sprintf("<%s@%s>", hex.EncodeToString(idBytes), domain)},
		{"MIME-Version", "1.0"},
		{"Content-Type", `text/html; charset="UTF-8"`},
		{"Content-Transfer-Encoding", "quoted-printable"},
	}
	var msg strings.Builder
	for _, h := range headers {
		fmt.Fprintf(&msg, "%s: %s\r\n", h[0], h[1])
	}
	msg.WriteString("\r\n")
	qp := quotedprintable.NewWriter(&msg)
	if _, err := qp.Write([]byte(htmlBody)); err != nil {
		return fmt.Errorf("codificar corpo: %w", err)
	}
	if err := qp.Close(); err != nil {
		return fmt.Errorf("codificar corpo: %w", err)
	}

	auth := smtp.PlainAuth("", os.Getenv("SMTP_USERNAME"), os.Getenv("SMTP_PASSWORD"), host)
	return sendSMTP(net.JoinHostPort(host, port), host, port, auth, envelopeFrom, to, []byte(msg.String()))
}

// sendSMTP envia com timeouts. net/smtp.SendMail não tem timeout nem TLS implícito,
// então na porta 465 ficaria travado esperando a saudação em texto puro.
func sendSMTP(addr, host, port string, auth smtp.Auth, from, to string, msg []byte) error {
	dialer := &net.Dialer{Timeout: 15 * time.Second}
	tlsConfig := &tls.Config{ServerName: host}

	var conn net.Conn
	var err error
	if port == "465" {
		conn, err = tls.DialWithDialer(dialer, "tcp", addr, tlsConfig)
	} else {
		conn, err = dialer.Dial("tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("smtp dial %s: %w", addr, err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))

	c, err := smtp.NewClient(conn, host)
	if err != nil {
		return fmt.Errorf("smtp client: %w", err)
	}
	defer c.Close()

	if port != "465" {
		if ok, _ := c.Extension("STARTTLS"); ok {
			if err := c.StartTLS(tlsConfig); err != nil {
				return fmt.Errorf("smtp starttls: %w", err)
			}
		}
	}
	if ok, _ := c.Extension("AUTH"); ok {
		if err := c.Auth(auth); err != nil {
			return fmt.Errorf("smtp auth: %w", err)
		}
	}
	if err := c.Mail(from); err != nil {
		return fmt.Errorf("smtp mail from: %w", err)
	}
	if err := c.Rcpt(to); err != nil {
		return fmt.Errorf("smtp rcpt to: %w", err)
	}
	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("smtp data: %w", err)
	}
	if _, err := w.Write(msg); err != nil {
		return fmt.Errorf("smtp write: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("smtp data close: %w", err)
	}
	return c.Quit()
}

// layout embutido: a imagem final não leva arquivos externos.
var layout = template.Must(template.New("layout").Parse(`<!DOCTYPE html>
<html lang="{{.Lang}}"><body style="margin:0;padding:24px;background:#f9fafb;font-family:Arial,Helvetica,sans-serif;color:#111827">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0"><tr><td align="center">
<table role="presentation" width="480" cellpadding="0" cellspacing="0" style="max-width:480px;background:#ffffff;border:1px solid #e5e7eb;border-radius:8px">
<tr><td style="padding:28px">
<p style="margin:0 0 12px;font-size:13px;font-weight:bold;color:#4b5563">oTornado</p>
<h1 style="margin:0 0 16px;font-size:20px;color:#003366">{{.Title}}</h1>
{{range .Paragraphs}}<p style="margin:0 0 16px;font-size:14px;line-height:1.5">{{.}}</p>
{{end}}{{if .Code}}<p style="margin:0 0 16px;font-size:30px;font-weight:bold;letter-spacing:8px;text-align:center;color:#003366">{{.Code}}</p>
{{end}}{{if .Link}}<p style="margin:0 0 20px;text-align:center"><a href="{{.Link}}" style="display:inline-block;padding:12px 22px;background:#003366;color:#ffffff;text-decoration:none;font-weight:bold;border-radius:6px;font-size:14px">{{.Button}}</a></p>
{{end}}<p style="margin:0;font-size:13px;line-height:1.5;color:#4b5563">{{.Note}}</p>
</td></tr></table></td></tr></table>
</body></html>`))

type content struct {
	Lang, Title        string
	Paragraphs         []string
	Code, Link, Button string
	Note               string
}

func render(c content) (string, error) {
	var buf bytes.Buffer
	err := layout.Execute(&buf, c)
	return buf.String(), err
}

func recoveryContent(lang, name, code string, minutes int) content {
	switch lang {
	case "en":
		return content{Lang: "en", Title: "Password recovery", Code: code,
			Paragraphs: []string{fmt.Sprintf("Hello, %s. We received a request to reset the password of your account. The code below is valid for %d minutes:", name, minutes)},
			Note:       "If you did not ask for it, ignore this email: your password stays the same."}
	case "es":
		return content{Lang: "es", Title: "Recuperación de contraseña", Code: code,
			Paragraphs: []string{fmt.Sprintf("Hola, %s. Recibimos una solicitud para restablecer la contraseña de su cuenta. El código de abajo vale por %d minutos:", name, minutes)},
			Note:       "Si usted no lo pidió, ignore este correo: su contraseña sigue siendo la misma."}
	}
	return content{Lang: "pt-BR", Title: "Recuperação de senha", Code: code,
		Paragraphs: []string{fmt.Sprintf("Olá, %s. Recebemos um pedido para redefinir a senha da sua conta. O código abaixo vale por %d minutos:", name, minutes)},
		Note:       "Se você não pediu a recuperação, ignore este e-mail: sua senha continua a mesma."}
}

// SendRecoveryCode envia o código de recuperação no idioma do site ("pt-BR", "en" ou "es").
func SendRecoveryCode(to, lang, name, code string, minutes int) error {
	c := recoveryContent(lang, name, code, minutes)
	body, err := render(c)
	if err != nil {
		return err
	}
	return send(to, c.Title+" - oTornado", body)
}

func loginLockedContent(name, ip, link string, at time.Time) content {
	return content{Lang: "pt-BR", Title: "Tentativa de acesso à sua conta", Link: link, Button: "Trocar minha senha",
		Paragraphs: []string{
			fmt.Sprintf("Olá, %s. Alguém errou a senha da sua conta várias vezes seguidas. Por segurança, bloqueamos por 30 minutos as tentativas suspeitas.", name),
			fmt.Sprintf("Quando: %s (horário de Brasília). Endereço IP: %s.", at.In(time.FixedZone("BRT", -3*60*60)).Format("02/01/2006 às 15:04"), ip),
			"Foi você? Então não precisa fazer nada. Se esqueceu a senha, crie uma nova pelo botão abaixo.",
			"Não foi você? Essas tentativas não entraram na conta. Mesmo assim, recomendamos trocar a senha por uma que você não use em nenhum outro site.",
		},
		Note: "Nunca pedimos sua senha por e-mail."}
}

// SendLoginLocked avisa que o login foi bloqueado por erros de senha.
func SendLoginLocked(to, name, ip, link string, at time.Time) error {
	c := loginLockedContent(name, ip, link, at)
	body, err := render(c)
	if err != nil {
		return err
	}
	return send(to, c.Title+" - oTornado", body)
}
