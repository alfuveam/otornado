package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"otornado-backend/internal/auth"
	"otornado-backend/internal/database"
	"otornado-backend/internal/migrations"

	jwtware "github.com/gofiber/contrib/jwt"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

type staffHarness struct {
	*testing.T
	db  *pgxpool.Pool
	app *fiber.App
}

// TEST_DATABASE_URL=... go test ./internal/handlers/ -run Staff
func newStaffHarness(t *testing.T) *staffHarness {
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
	t.Setenv("JWT_SECRET", strings.Repeat("s", 32))
	auth.Init()
	previous := database.Pool
	database.SetPool(db)
	h := &staffHarness{t, db, fiber.New()}
	api := h.app.Group("/v1", jwtware.New(jwtware.Config{SigningKey: jwtware.SigningKey{Key: auth.JWTSecret}}), CheckActiveUserMiddleware)
	api.Get("/auth/me", AuthMeHandler)
	AdminRoutes(api.Group("/admin"))
	t.Cleanup(func() {
		db.Exec(ctx, `DELETE FROM users WHERE email LIKE '%@staff.test'`)
		database.SetPool(previous)
		db.Close()
	})
	return h
}

func (h *staffHarness) one(query string, args ...any) (v string) {
	h.Helper()
	if err := h.db.QueryRow(context.Background(), query, args...).Scan(&v); err != nil {
		h.Fatal(query, err)
	}
	return v
}

type person struct{ id, token string }

func (h *staffHarness) person(name string, have ...string) person {
	h.Helper()
	p := person{id: h.one(`INSERT INTO users (name, email, password) VALUES ($1, $2, 'x') RETURNING id::text`, name, fmt.Sprintf("%s%d@staff.test", name, time.Now().UnixNano()))}
	for _, a := range have {
		h.one(`INSERT INTO user_access (user_id, ability) VALUES ($1, $2) RETURNING ability`, p.id, a)
	}
	var err error
	if p.token, err = auth.GenerateJWT(p.id); err != nil {
		h.Fatal(err)
	}
	return p
}

func (h *staffHarness) must(want int, p person, method, path, body string) map[string]any {
	h.Helper()
	r := httptest.NewRequest(method, "/v1"+path, strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer "+p.token)
	r.Header.Set("Content-Type", "application/json")
	res, err := h.app.Test(r, 10000)
	if err != nil {
		h.Fatal(err)
	}
	defer res.Body.Close()
	var raw bytes.Buffer
	raw.ReadFrom(res.Body)
	if res.StatusCode != want {
		h.Fatalf("%s %s: %d, esperado %d: %s", method, path, res.StatusCode, want, raw.String())
	}
	out := map[string]any{}
	json.Unmarshal(raw.Bytes(), &out)
	return out
}

func undoResult(out map[string]any) string {
	codes := []string{}
	for _, f := range out["failed"].([]any) {
		codes = append(codes, f.(map[string]any)["code"].(string))
	}
	return fmt.Sprintf("%v %s", out["undone"], strings.Join(codes, ","))
}

const surveyBody = `{"title":"%s","consent":"Concordo","questions":[{"id":"q1","label":"Pergunta","type":"text","required":true}]}`

func TestStaffAbilities(t *testing.T) {
	h := newStaffHarness(t)
	target := h.person("alvo")
	gets := []string{"/admin/users", "/admin/reports", "/admin/survey/templates", "/admin/team"}
	for _, tc := range []struct {
		have []string
		get  [4]int
		// bloquear usuário, criar questionário, mudar equipe
		write [3]int
	}{
		{nil, [4]int{403, 403, 403, 403}, [3]int{403, 403, 403}},
		{[]string{"moderation"}, [4]int{200, 200, 403, 403}, [3]int{200, 403, 403}},
		{[]string{"content"}, [4]int{403, 403, 200, 403}, [3]int{403, 200, 403}},
		{[]string{"moderation", "content"}, [4]int{200, 200, 200, 403}, [3]int{200, 200, 403}},
		{[]string{"auditor"}, [4]int{200, 200, 200, 200}, [3]int{403, 403, 403}},
		{[]string{"admin"}, [4]int{200, 200, 200, 200}, [3]int{200, 200, 200}},
	} {
		p := h.person("p", tc.have...)
		for i, path := range gets {
			h.must(tc.get[i], p, "GET", path, "")
		}
		h.must(tc.write[0], p, "PATCH", "/admin/users/"+target.id+"/block", `{"isBlocked":false}`)
		h.must(tc.write[1], p, "POST", "/admin/survey/templates", fmt.Sprintf(surveyBody, "T"))
		h.must(tc.write[2], p, "PUT", "/admin/team/"+target.id, `{"abilities":[]}`)
	}
	// users.role não vale mais nada.
	old := h.person("antigo")
	h.one(`UPDATE users SET role = 3 WHERE id = $1 RETURNING id::text`, old.id)
	h.must(403, old, "GET", "/admin/users", "")
	mod := h.person("mod", "moderation")
	if me := h.must(200, mod, "GET", "/auth/me", ""); me["areas"].(map[string]any)["users"] != "write" || me["areas"].(map[string]any)["surveys"] != "none" {
		t.Fatal(me)
	}
}

func TestStaffTeam(t *testing.T) {
	h := newStaffHarness(t)
	owner, admin, mod, user := h.person("dono", "owner"), h.person("adm", "admin"), h.person("mod", "moderation"), h.person("comum")
	team := func(p person) string { return "/admin/team/" + p.id }
	h.must(403, admin, "PUT", team(user), `{"abilities":["admin"]}`)
	h.must(403, admin, "PUT", team(owner), `{"abilities":[]}`)
	h.must(400, owner, "PUT", team(owner), `{"abilities":[]}`)
	h.must(400, owner, "PUT", team(user), `{"abilities":["root"]}`)
	h.must(400, owner, "PUT", team(user), `{}`)
	h.must(404, owner, "PUT", "/admin/team/x", `{"abilities":[]}`)
	h.must(200, admin, "PUT", team(user), `{"abilities":["content","moderation","content"]}`)
	h.must(200, user, "GET", "/admin/users", "")
	h.must(200, admin, "PUT", team(user), `{"abilities":["content"]}`)
	h.must(403, user, "GET", "/admin/users", "") // vale na hora, com o mesmo token
	// Moderação não mexe na equipe, nem em si mesma.
	h.must(403, mod, "PATCH", "/admin/users/"+admin.id+"/block", `{"isBlocked":true}`)
	h.must(400, mod, "PATCH", "/admin/users/"+mod.id+"/block", `{"isBlocked":true}`)
	h.must(403, admin, "PATCH", "/admin/users/"+owner.id+"/block", `{"isBlocked":true}`)
	h.must(200, owner, "PATCH", "/admin/users/"+admin.id+"/block", `{"isBlocked":true}`)
	h.must(403, admin, "GET", "/admin/users", "")
}

func TestStaffHistoryUndo(t *testing.T) {
	h := newStaffHarness(t)
	owner, mod, user := h.person("dono", "owner"), h.person("mod", "moderation", "content"), h.person("comum")
	report := h.one(`INSERT INTO reports (title, created_by_id) VALUES ('Boletim', $1) RETURNING id::text`, user.id)
	block := "/admin/users/" + user.id + "/block"
	undoAll := func() string {
		return undoResult(h.must(200, owner, "POST", "/admin/history/undo", `{"actor":"`+mod.id+`"}`))
	}
	state := func() string {
		return h.one(`SELECT concat_ws('|', u.is_blocked, u.block_reason, r.is_blocked, r.block_reason) FROM users u, reports r WHERE u.id = $1 AND r.id = $2`, user.id, report)
	}
	start := state()
	h.must(200, mod, "PATCH", block, `{"isBlocked":true,"hidePdfs":true,"reason":"spam"}`)
	h.must(200, mod, "PATCH", block, `{"isBlocked":true,"hidePdfs":true,"reason":"spam"}`) // nada mudou
	h.must(200, mod, "PATCH", "/admin/reports/"+report+"/block", `{"isBlocked":true,"reason":"erro"}`)
	if out := h.must(200, owner, "GET", "/admin/history?actor="+mod.id, ""); out["total"] != 2.0 {
		t.Fatal(out)
	}
	h.must(403, mod, "GET", "/admin/history", "")
	h.must(403, mod, "POST", "/admin/history/undo", `{"actor":"`+mod.id+`"}`)
	if got := undoAll(); got != "2 " || state() != start {
		t.Fatal(got, state(), start)
	}
	if got := undoAll(); got != "0 " {
		t.Fatal(got)
	}
	// Desfazer o "desfazer" refaz, e o refeito pode ser desfeito de novo.
	id := h.one(`SELECT max(id)::text FROM staff_changes WHERE actor_id = $1 AND entity = 'user'`, owner.id)
	if got := undoResult(h.must(200, owner, "POST", "/admin/history/undo", `{"ids":[`+id+`]}`)); got != "1 " || !strings.HasPrefix(state(), "t|spam") {
		t.Fatal(got, state())
	}
	if got := undoAll(); got != "1 " || state() != start {
		t.Fatal(got, state())
	}
	// Conflito: outra pessoa mudou o motivo depois.
	h.must(200, mod, "PATCH", block, `{"isBlocked":true,"reason":"a"}`)
	h.must(200, owner, "PATCH", block, `{"isBlocked":true,"reason":"b"}`)
	if got := undoAll(); got != "0 change_conflict" || !strings.HasPrefix(state(), "t|b") {
		t.Fatal(got, state())
	}
	// Período sem nada, e acessos.
	if got := undoResult(h.must(200, owner, "POST", "/admin/history/undo", `{"actor":"`+mod.id+`","to":"2020-01-01T00:00:00Z"}`)); got != "0 " {
		t.Fatal(got)
	}
	h.must(200, owner, "PUT", "/admin/team/"+mod.id, `{"abilities":[]}`)
	id = h.one(`SELECT max(id)::text FROM staff_changes WHERE entity = 'access' AND entity_id = $1`, mod.id)
	h.must(200, owner, "POST", "/admin/history/undo", `{"ids":[`+id+`]}`)
	if got := h.one(`SELECT string_agg(ability, ',' ORDER BY ability) FROM user_access WHERE user_id = $1 AND revoked_at IS NULL`, mod.id); got != "content,moderation" {
		t.Fatal(got)
	}
}

func TestStaffSurveyUndo(t *testing.T) {
	h := newStaffHarness(t)
	owner, editor := h.person("dono", "owner"), h.person("editor", "content")
	id := h.must(200, editor, "POST", "/admin/survey/templates", fmt.Sprintf(surveyBody, "Um"))["id"].(string)
	day := func(d int) string { return time.Now().AddDate(0, 0, d).Format("2006-01-02") }
	publish := func(end int) string {
		return h.must(201, editor, "POST", "/admin/survey/invites", fmt.Sprintf(`{"templateId":"%s","startDate":"%s","endDate":"%s"}`, id, day(-1), day(end)))["id"].(string)
	}
	access := publish(5)
	t.Cleanup(func() {
		h.db.Exec(context.Background(), `DELETE FROM survey_accesses WHERE id = $1`, access)
		h.db.Exec(context.Background(), `DELETE FROM survey_templates WHERE id = $1`, id)
	})
	state := func() string {
		return h.one(`SELECT concat_ws('|', t.definition->>'title', a.definition->>'title', a.version, a.expires_at, a.revoked, t.archived) FROM survey_templates t JOIN survey_accesses a ON a.template_id = t.id WHERE t.id = $1`, id)
	}
	published := state()
	h.must(200, editor, "PUT", "/admin/survey/templates/"+id, fmt.Sprintf(surveyBody, "Dois"))
	publish(9)
	h.must(204, editor, "POST", "/admin/survey/invites/"+access+"/revoke", "")
	h.must(204, editor, "DELETE", "/admin/survey/templates/"+id, "")
	h.must(404, editor, "DELETE", "/admin/survey/templates/"+id, "")
	if s := state(); !strings.HasPrefix(s, "Dois|Dois|") || !strings.HasSuffix(s, "|t|t") {
		t.Fatal(s)
	}
	last := h.one(`SELECT string_agg(id::text, ',') FROM (SELECT id FROM staff_changes WHERE actor_id = $1 ORDER BY id DESC LIMIT 4) x`, editor.id)
	if got := undoResult(h.must(200, owner, "POST", "/admin/history/undo", `{"ids":[`+last+`]}`)); got != "4 " || state() != published {
		t.Fatal(got, state(), published)
	}
	// Desfazer também a publicação e a criação: revogado e arquivado.
	if got := undoResult(h.must(200, owner, "POST", "/admin/history/undo", `{"actor":"`+editor.id+`"}`)); got != "2 " || !strings.HasSuffix(state(), "|t|t") {
		t.Fatal(got, state())
	}
}
