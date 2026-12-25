package mail

import (
	"strings"
	"testing"
	"time"
)

func TestContents(t *testing.T) {
	at := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	body, err := render(loginLockedContent("<b>Ana</b>", "203.0.113.7", "https://otornado.com/auth/recuperar", at))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"&lt;b&gt;Ana", "203.0.113.7", "24/12/2026 às 15:00", `href="https://otornado.com/auth/recuperar"`} {
		if !strings.Contains(body, want) {
			t.Errorf("falta %q", want)
		}
	}
	for lang, want := range map[string]string{"pt-BR": "Recuperação de senha", "en": "Password recovery", "es": "Recuperación de contraseña", "x": "Recuperação de senha"} {
		body, err := render(recoveryContent(lang, "Ana", "012345", 15))
		if err != nil || !strings.Contains(body, want) || !strings.Contains(body, "012345") {
			t.Errorf("%s: %v", lang, err)
		}
	}
}

func TestSendNotConfigured(t *testing.T) {
	t.Setenv("SMTP_HOST", "")
	if err := SendRecoveryCode("a@b.co", "pt-BR", "Ana", "1", 15); err != ErrNotConfigured {
		t.Fatal(err)
	}
}
