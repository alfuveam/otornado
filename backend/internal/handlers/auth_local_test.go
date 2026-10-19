package handlers

import "testing"

func TestValidateRegister(t *testing.T) {
	ok := RegisterRequest{Name: "Ana", Email: "ana@exemplo.com", Password: "12345678"}
	if msg := validateRegister(ok); msg != "" {
		t.Fatalf("cadastro válido rejeitado: %s", msg)
	}
	cases := map[string]RegisterRequest{
		"nome curto":       {Name: "A", Email: ok.Email, Password: ok.Password},
		"e-mail inválido":  {Name: ok.Name, Email: "ana", Password: ok.Password},
		"e-mail com nome":  {Name: ok.Name, Email: "Ana <ana@exemplo.com>", Password: ok.Password},
		"senha curta":      {Name: ok.Name, Email: ok.Email, Password: "1234567"},
		"senha > 72 bytes": {Name: ok.Name, Email: ok.Email, Password: string(make([]byte, 73))},
	}
	for name, req := range cases {
		if validateRegister(req) == "" {
			t.Errorf("%s: deveria ser rejeitado", name)
		}
	}
}
