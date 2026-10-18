package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"otornado-backend/internal/database"
	"otornado-backend/internal/models"
)

func TestSurveyLifecycle(t *testing.T) {
	dsn := os.Getenv("SURVEY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("Set SURVEY_TEST_DATABASE_URL to a disposable PostgreSQL database")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	previous := database.DB
	database.DB = db
	t.Cleanup(func() { database.DB = previous })
	if err = db.AutoMigrate(&models.SurveyParticipant{}, &models.SurveyEvent{}, &models.SurveyTemplate{}, &models.SurveyAccess{}); err != nil {
		t.Fatal(err)
	}
	app := fiber.New()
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
		var participants []models.SurveyParticipant
		db.Where("survey_id = ?", access.ID).Find(&participants)
		for _, p := range participants {
			db.Where("participant_id = ?", p.ID).Delete(&models.SurveyEvent{})
		}
		db.Where("survey_id = ?", access.ID).Delete(&models.SurveyParticipant{})
		db.Delete(&models.SurveyAccess{}, "id = ?", access.ID)
		db.Delete(&models.SurveyTemplate{}, "id = ?", template.ID)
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
	db.Model(&models.SurveyAccess{}).Where("id = ?", access.ID).Update("starts_at", time.Now().Add(time.Hour))
	call("POST", "/action", code, act("open", nil), 403)
	db.Model(&models.SurveyAccess{}).Where("id = ?", access.ID).Update("starts_at", time.Now().Add(-time.Hour))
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
	db.Model(&models.SurveyEvent{}).Where("participant_id = ? AND kind = ?", id, "answer").Count(&n)
	if n != 1 {
		t.Fatalf("Retry duplicated event: %d", n)
	}
	call("POST", "/action", code, act("answer", fiber.Map{"questionId": "q1", "value": "Não"}), 200)
	var event models.SurveyEvent
	db.Where("participant_id = ? AND kind = ?", id, "answer").Order("created_at DESC").First(&event)
	if !strings.Contains(event.Payload, `"previous": "Sim"`) {
		t.Fatalf("Missing previous answer: %s", event.Payload)
	}
	d.Title = "Alterado"
	d.Consent = "Consentimento revisado"
	d.Questions = append(d.Questions, SurveyQuestion{ID: "q2", Label: "Nova pergunta", Type: "text", Required: true})
	call("PUT", "/templates/"+template.ID, "", d, 200)
	var original models.SurveyParticipant
	db.First(&original, "id = ?", id)
	var updated models.SurveyAccess
	if err := db.First(&updated, "id = ?", access.ID).Error; err != nil {
		t.Fatal(err)
	}
	if updated.Code != code || updated.Version == original.Version || !strings.Contains(updated.Definition, "Alterado") {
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
	var first models.SurveyParticipant
	db.First(&first, "id = ?", id)
	if first.Fingerprint == "" || first.Fingerprint == strings.Repeat("f", 64) {
		t.Fatal("Fingerprint missing or not scoped")
	}
	var other models.SurveyParticipant
	db.First(&other, "id = ?", second.ParticipantID)
	if other.Fingerprint != "" {
		t.Fatal("Fingerprint collected before consent")
	}
	call("POST", "/action", code, act("consent", fiber.Map{"browserToken": strings.Repeat("b", 64), "accepted": true, "fingerprint": strings.Repeat("f", 64)}), 200)
	db.First(&other, "id = ?", second.ParticipantID)
	if other.Fingerprint != first.Fingerprint || other.ID == first.ID {
		t.Fatal("Fingerprint similarity must not merge participants")
	}
	resultJSON := call("GET", "/results/"+access.ID+"?version="+original.Version, "", nil, 200)
	var quantitative SurveyResults
	if err := json.Unmarshal(resultJSON, &quantitative); err != nil {
		t.Fatal(err)
	}
	if quantitative.Submitted != 1 || quantitative.Questions[0].Answered != 1 {
		t.Fatal("Quantitative endpoint returned incorrect results")
	}
	if strings.Contains(string(resultJSON), code) || strings.Contains(string(resultJSON), first.Fingerprint) || strings.Contains(string(resultJSON), id) {
		t.Fatal("Quantitative endpoint leaked participant identifiers")
	}
	raw = call("GET", "/export", "", nil, 200)
	if strings.Contains(string(raw), code) || strings.Contains(string(raw), surveyHash(code)) || strings.Contains(string(raw), strings.Repeat("a", 64)) {
		t.Fatal("Export exposes invitation credential")
	}
	db.Model(&models.SurveyAccess{}).Where("id = ?", access.ID).Update("expires_at", time.Now().Add(-time.Hour))
	call("POST", "/action", code, act("open", nil), 403)
	db.Model(&models.SurveyAccess{}).Where("id = ?", access.ID).Update("expires_at", time.Now().Add(time.Hour))
	call("POST", "/revoke/"+access.ID, "", nil, 204)
	call("POST", "/action", code, act("open", nil), 403)
}

func TestSurveyAdminRequiresRole(t *testing.T) {
	app := fiber.New()
	app.Post("/admin", func(c *fiber.Ctx) error {
		c.Locals("user_model", models.User{ID: "test", Role: models.RoleUser})
		return c.Next()
	}, RequireRoleMiddleware(models.RoleAdmin), CreateSurveyInvites)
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
