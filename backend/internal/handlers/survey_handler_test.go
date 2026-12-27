package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"otornado-backend/internal/database"
	sqldb "otornado-backend/internal/db"
	"otornado-backend/internal/migrations"
	"otornado-backend/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestSurveyLifecycle(t *testing.T) {
	dsn := os.Getenv("SURVEY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("Set SURVEY_TEST_DATABASE_URL to a disposable PostgreSQL database")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	previous := database.Pool
	database.SetPool(pool)
	t.Cleanup(func() {
		database.SetPool(previous)
		pool.Close()
	})
	if err = migrations.Up(ctx, pool); err != nil {
		t.Fatal(err)
	}
	var actor models.User
	if err := pool.QueryRow(ctx, `INSERT INTO users (name, email, password) VALUES ('Pesquisa', $1, 'x') RETURNING id::text`, uuid.NewString()+"@example.com").Scan(&actor.ID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(ctx, "DELETE FROM users WHERE id = $1", actor.ID) })
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error { c.Locals("user_model", actor); return c.Next() })
	app.Post("/invites", CreateSurveyInvites)
	app.Post("/action", SurveyAction)
	app.Get("/export", ExportSurvey)
	app.Get("/results/:id", GetSurveyResults)
	app.Post("/templates", SaveSurveyTemplate)
	app.Put("/templates/:id", SaveSurveyTemplate)
	app.Delete("/templates/:id", DeleteSurveyTemplate)
	app.Post("/revoke/:id", RevokeSurveyInvite)
	call := func(method, path, code string, body any, want int) []byte {
		t.Helper()
		b, _ := json.Marshal(body)
		req := httptest.NewRequest(method, path, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		if code != "" {
			req.Header.Set("Authorization", "Bearer "+code)
		}
		res, e := app.Test(req)
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		data, _ := io.ReadAll(res.Body)
		if res.StatusCode != want {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, res.StatusCode, want, data)
		}
		return data
	}
	d := SurveyDefinition{Title: "Pesquisa teste", Consent: "Concordo com esta pesquisa.", Questions: []SurveyQuestion{{ID: "q1", Label: "Avaliação", Type: "choice", Required: true, Options: []string{"Sim", "Não"}}}}
	raw := call("POST", "/templates", "", d, 200)
	var template models.SurveyTemplate
	json.Unmarshal(raw, &template)
	raw = call("POST", "/invites", "", fiber.Map{"templateId": template.ID, "startDate": time.Now().Add(-24 * time.Hour).Format("2006-01-02"), "endDate": time.Now().Add(24 * time.Hour).Format("2006-01-02")}, 201)
	var access struct {
		ID   string `json:"id"`
		Code string `json:"code"`
	}
	if err = json.Unmarshal(raw, &access); err != nil {
		t.Fatal(err)
	}
	code := access.Code
	var id string
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, "DELETE FROM survey_events WHERE participant_id IN (SELECT id FROM survey_participants WHERE survey_id = $1)", access.ID)
		_, _ = pool.Exec(ctx, "DELETE FROM survey_participants WHERE survey_id = $1", access.ID)
		_, _ = pool.Exec(ctx, "DELETE FROM survey_accesses WHERE id = $1", access.ID)
		_, _ = pool.Exec(ctx, "DELETE FROM survey_templates WHERE id = $1", template.ID)
	})
	// Republishing changes the period, never the shared code or survey identity.
	repeated := call("POST", "/invites", "", fiber.Map{"templateId": template.ID, "startDate": time.Now().Add(-24 * time.Hour).Format("2006-01-02"), "endDate": time.Now().Add(24 * time.Hour).Format("2006-01-02")}, 201)
	var again struct {
		Code string `json:"code"`
	}
	json.Unmarshal(repeated, &again)
	if again.Code != code {
		t.Fatal("Shared ID changed")
	}
	session := uuid.NewString()
	act := func(kind string, extra fiber.Map) fiber.Map {
		m := fiber.Map{"action": kind, "eventId": uuid.NewString(), "sessionId": session, "browserToken": strings.Repeat("a", 64)}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}
	call("POST", "/action", "", act("open", nil), 401)
	call("POST", "/action", strings.Repeat("0", 48), act("open", nil), 401)
	call("POST", "/action", code, act("answer", fiber.Map{"questionId": "q1", "value": "Sim"}), 403)
	_, _ = pool.Exec(ctx, "UPDATE survey_accesses SET starts_at = $1 WHERE id = $2", time.Now().Add(time.Hour), access.ID)
	call("POST", "/action", code, act("open", nil), 403)
	_, _ = pool.Exec(ctx, "UPDATE survey_accesses SET starts_at = $1 WHERE id = $2", time.Now().Add(-time.Hour), access.ID)
	raw = call("POST", "/action", code, act("open", nil), 200)
	var opened struct {
		ParticipantID string `json:"participantId"`
	}
	json.Unmarshal(raw, &opened)
	id = opened.ParticipantID

	call("POST", "/action", code, act("consent", fiber.Map{"accepted": false}), 400)
	call("POST", "/action", code, act("consent", fiber.Map{"accepted": true, "fingerprint": strings.Repeat("f", 64)}), 200)
	call("POST", "/action", code, act("submit", nil), 400)
	call("POST", "/action", code, act("answer", fiber.Map{"questionId": "q1", "value": "Other"}), 400)
	call("POST", "/action", code, act("answer", fiber.Map{"questionId": "unknown", "value": "Sim"}), 400)
	answer := act("answer", fiber.Map{"questionId": "q1", "value": "Sim"})
	call("POST", "/action", code, answer, 200)
	call("POST", "/action", code, answer, 200)
	var n int64
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM survey_events WHERE participant_id = $1 AND kind = $2", id, "answer").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("Retry duplicated event: %d", n)
	}
	call("POST", "/action", code, act("answer", fiber.Map{"questionId": "q1", "value": "Não"}), 200)
	var eventPayload string
	if err := pool.QueryRow(ctx, "SELECT payload::text FROM survey_events WHERE participant_id = $1 AND kind = $2 ORDER BY created_at DESC LIMIT 1", id, "answer").Scan(&eventPayload); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(eventPayload, `"previous": "Sim"`) {
		t.Fatalf("Missing previous answer: %s", eventPayload)
	}
	d.Title = "Alterado"
	d.Consent = "Consentimento revisado"
	d.Questions = append(d.Questions, SurveyQuestion{ID: "q2", Label: "Nova pergunta", Type: "text", Required: true})
	call("PUT", "/templates/"+template.ID, "", d, 200)
	var originalVersion string
	if err := pool.QueryRow(ctx, "SELECT version FROM survey_participants WHERE id = $1", id).Scan(&originalVersion); err != nil {
		t.Fatal(err)
	}
	updatedRow, err := database.Queries.GetSurveyAccessByID(ctx, access.ID)
	if err != nil {
		t.Fatal(err)
	}
	updated := surveyAccessFromDB(updatedRow)
	if updated.Code != code || updated.Version == originalVersion || !strings.Contains(updated.Definition, "Alterado") {
		t.Fatal("Published survey was not updated in place")
	}
	if updated.Revoked {
		t.Fatal("Editing unexpectedly revoked access")
	}
	call("DELETE", "/templates/"+template.ID, "", nil, 204)
	raw = call("POST", "/action", code, act("open", nil), 200)
	if strings.Contains(string(raw), "Alterado") {
		t.Fatal("Invitation definition mutated")
	}
	submit := act("submit", nil)
	call("POST", "/action", code, submit, 200)
	call("POST", "/action", code, submit, 200)
	call("POST", "/action", code, act("submit", nil), 409)
	call("POST", "/action", code, act("answer", fiber.Map{"questionId": "q1", "value": "Sim"}), 409)
	// The same shared code must never expose another browser's answers or submission.
	raw = call("POST", "/action", code, act("open", fiber.Map{"browserToken": strings.Repeat("b", 64)}), 200)
	var second struct {
		Version       string            `json:"version"`
		Definition    SurveyDefinition  `json:"definition"`
		ParticipantID string            `json:"participantId"`
		Answers       map[string]string `json:"answers"`
		SubmittedAt   *time.Time        `json:"submittedAt"`
	}
	json.Unmarshal(raw, &second)
	if second.Version != updated.Version || second.Definition.Title != "Alterado" || len(second.Definition.Questions) != 2 || second.Definition.Consent != "Consentimento revisado" {
		t.Fatal("New participant did not receive edited survey")
	}
	if second.ParticipantID == id || len(second.Answers) != 0 || second.SubmittedAt != nil {
		t.Fatal("Browser participation leaked")
	}
	raw = call("POST", "/action", code, act("open", nil), 200)
	var resumed struct {
		ParticipantID string `json:"participantId"`
	}
	json.Unmarshal(raw, &resumed)
	if resumed.ParticipantID != id {
		t.Fatal("Browser could not resume")
	}
	var firstFP string
	if err := pool.QueryRow(ctx, "SELECT COALESCE(fingerprint, '') FROM survey_participants WHERE id = $1", id).Scan(&firstFP); err != nil {
		t.Fatal(err)
	}
	if firstFP == "" || firstFP == strings.Repeat("f", 64) {
		t.Fatal("Fingerprint missing or not scoped")
	}
	var otherFP string
	if err := pool.QueryRow(ctx, "SELECT COALESCE(fingerprint, '') FROM survey_participants WHERE id = $1", second.ParticipantID).Scan(&otherFP); err != nil {
		t.Fatal(err)
	}
	if otherFP != "" {
		t.Fatal("Fingerprint collected before consent")
	}
	call("POST", "/action", code, act("consent", fiber.Map{"browserToken": strings.Repeat("b", 64), "accepted": true, "fingerprint": strings.Repeat("f", 64)}), 200)
	if err := pool.QueryRow(ctx, "SELECT COALESCE(fingerprint, '') FROM survey_participants WHERE id = $1", second.ParticipantID).Scan(&otherFP); err != nil {
		t.Fatal(err)
	}
	if otherFP != firstFP || second.ParticipantID == id {
		t.Fatal("Fingerprint similarity must not merge participants")
	}
	resultJSON := call("GET", "/results/"+access.ID+"?version="+originalVersion, "", nil, 200)
	var quantitative SurveyResults
	if err := json.Unmarshal(resultJSON, &quantitative); err != nil {
		t.Fatal(err)
	}
	if quantitative.Submitted != 1 || quantitative.Questions[0].Answered != 1 {
		t.Fatal("Quantitative endpoint returned incorrect results")
	}
	if strings.Contains(string(resultJSON), code) || strings.Contains(string(resultJSON), firstFP) || strings.Contains(string(resultJSON), id) {
		t.Fatal("Quantitative endpoint leaked participant identifiers")
	}
	raw = call("GET", "/export", "", nil, 200)
	if strings.Contains(string(raw), code) || strings.Contains(string(raw), surveyHash(code)) || strings.Contains(string(raw), strings.Repeat("a", 64)) {
		t.Fatal("Export exposes invitation credential")
	}
	_, _ = pool.Exec(ctx, "UPDATE survey_accesses SET expires_at = $1 WHERE id = $2", time.Now().Add(-time.Hour), access.ID)
	call("POST", "/action", code, act("open", nil), 403)
	_, _ = pool.Exec(ctx, "UPDATE survey_accesses SET expires_at = $1 WHERE id = $2", time.Now().Add(time.Hour), access.ID)
	call("POST", "/revoke/"+access.ID, "", nil, 204)
	call("POST", "/action", code, act("open", nil), 403)
}

type noAbilities struct{ sqldb.Querier }

func (noAbilities) ActingAbilities(context.Context, string) ([]string, error) { return nil, nil }

func TestSurveyAdminRequiresRole(t *testing.T) {
	previous := database.SetQuerier(noAbilities{})
	defer database.SetQuerier(previous)
	app := fiber.New()
	app.Post("/admin", func(c *fiber.Ctx) error {
		c.Locals("user_model", models.User{ID: "test"})
		return c.Next()
	}, requireStaff(areaSurveys, canWrite), CreateSurveyInvites)
	res, err := app.Test(httptest.NewRequest("POST", "/admin", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 403 {
		t.Fatalf("Non-admin got %d", res.StatusCode)
	}
}

func TestSurveyDateRange(t *testing.T) {
	now := time.Date(2026, 10, 17, 12, 0, 0, 0, time.UTC)
	start, end, err := surveyDateRange("2026-10-17", "2026-10-17", now)
	if err != nil || start.Format(time.RFC3339) != "2026-10-17T03:00:00Z" || end.Format(time.RFC3339) != "2026-10-18T03:00:00Z" {
		t.Fatalf("Wrong inclusive range: %v %v %v", start, end, err)
	}
	for _, dates := range [][2]string{{"", ""}, {"2026-02-30", "2026-11-01"}, {"2026-10-19", "2026-10-18"}, {"2026-10-15", "2026-10-16"}} {
		if _, _, err := surveyDateRange(dates[0], dates[1], now); err == nil {
			t.Errorf("Accepted invalid range: %v", dates)
		}
	}
	if _, _, err := surveyDateRange("2026-10-17", "2026-10-17", end); err == nil {
		t.Error("Accepted already expired range at exact boundary")
	}
}
