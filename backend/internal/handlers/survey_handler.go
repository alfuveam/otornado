package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode/utf8"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"otornado-backend/internal/database"
	"otornado-backend/internal/models"
)

type SurveyQuestion struct {
	ID       string   `json:"id"`
	Label    string   `json:"label"`
	Type     string   `json:"type"`
	Required bool     `json:"required"`
	Options  []string `json:"options,omitempty"`
}
type SurveyDefinition struct {
	Title     string           `json:"title"`
	Consent   string           `json:"consent"`
	Questions []SurveyQuestion `json:"questions"`
}

func validateDefinition(d SurveyDefinition) bool {
	if strings.TrimSpace(d.Title) == "" || len(d.Title) > 200 || strings.TrimSpace(d.Consent) == "" || len(d.Consent) > 10000 || len(d.Questions) < 1 || len(d.Questions) > 100 {
		return false
	}
	seen := map[string]bool{}
	for _, q := range d.Questions {
		if q.ID == "" || len(q.ID) > 80 || seen[q.ID] || strings.TrimSpace(q.Label) == "" || len(q.Label) > 2000 {
			return false
		}
		seen[q.ID] = true
		if q.Type != "text" && q.Type != "choice" {
			return false
		}
		if q.Type == "choice" && (len(q.Options) < 2 || len(q.Options) > 20) {
			return false
		}
		opts := map[string]bool{}
		for _, o := range q.Options {
			if strings.TrimSpace(o) == "" || len(o) > 500 || opts[o] {
				return false
			}
			opts[o] = true
		}
	}
	return true
}
func surveyHash(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func CreateSurveyInvites(c *fiber.Ctx) error {
	var req struct {
		TemplateID string `json:"templateId"`
		StartDate  string `json:"startDate"`
		EndDate    string `json:"endDate"`
	}
	if c.BodyParser(&req) != nil {
		return fiber.ErrBadRequest
	}
	starts, expires, err := surveyDateRange(req.StartDate, req.EndDate, time.Now())
	if err != nil {
		return fiber.NewError(400, err.Error())
	}
	var access models.SurveyAccess
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		var template models.SurveyTemplate
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&template, "id = ?", req.TemplateID).Error; err != nil {
			return fiber.NewError(404, "Questionário não encontrado.")
		}
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("template_id = ?", template.ID).First(&access).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			bytes := make([]byte, 24)
			if _, err := rand.Read(bytes); err != nil {
				return err
			}
			access = models.SurveyAccess{ID: uuid.NewString(), TemplateID: template.ID, Code: hex.EncodeToString(bytes), Definition: template.Definition, Version: surveyHash(template.Definition)}
		} else if err != nil {
			return err
		}
		access.StartsAt = &starts
		access.ExpiresAt = expires
		access.Revoked = false
		return tx.Save(&access).Error
	})
	if err != nil {
		var fe *fiber.Error
		if errors.As(err, &fe) {
			return fe
		}
		return fiber.ErrInternalServerError
	}
	c.Set("Cache-Control", "no-store")
	return c.Status(201).JSON(accessDetails(access))
}
func accessDetails(a models.SurveyAccess) fiber.Map {
	return fiber.Map{"id": a.ID, "templateId": a.TemplateID, "code": a.Code, "definition": a.Definition, "version": a.Version, "startsAt": a.StartsAt, "expiresAt": a.ExpiresAt, "revoked": a.Revoked}
}
func ListSurveyAccess(c *fiber.Ctx) error {
	var rows []models.SurveyAccess
	if err := database.DB.Order("created_at DESC").Find(&rows).Error; err != nil {
		return fiber.ErrInternalServerError
	}
	result := []fiber.Map{}
	for _, row := range rows {
		result = append(result, accessDetails(row))
	}
	c.Set("Cache-Control", "no-store")
	return c.JSON(result)
}
func ListSurveyParticipants(c *fiber.Ctx) error {
	var p []models.SurveyParticipant
	if e := database.DB.Order("created_at DESC").Find(&p).Error; e != nil {
		return fiber.NewError(500, "Falha ao carregar participantes.")
	}
	c.Set("Cache-Control", "no-store")
	return c.JSON(p)
}
func RevokeSurveyInvite(c *fiber.Ctx) error {
	result := database.DB.Model(&models.SurveyAccess{}).Where("id = ?", c.Params("id")).Update("revoked", true)
	if result.Error != nil {
		return fiber.NewError(500, "Falha ao revogar convite.")
	}
	if result.RowsAffected == 0 {
		return fiber.ErrNotFound
	}
	return c.SendStatus(204)
}
func ExportSurvey(c *fiber.Ctx) error {
	var p []models.SurveyParticipant
	var e []models.SurveyEvent
	var surveys []models.SurveyAccess
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SET TRANSACTION ISOLATION LEVEL REPEATABLE READ").Error; err != nil {
			return err
		}
		if err := tx.Order("created_at, id").Find(&p).Error; err != nil {
			return err
		}
		if err := tx.Order("created_at, id").Find(&e).Error; err != nil {
			return err
		}
		return tx.Order("created_at, id").Find(&surveys).Error
	})
	if err != nil {
		return fiber.NewError(500, "Falha ao exportar dados.")
	}
	c.Set("Cache-Control", "no-store")
	c.Set("Content-Disposition", `attachment; filename="questionario.json"`)
	return c.JSON(fiber.Map{"schemaVersion": 2, "surveys": surveys, "exportedAt": time.Now().UTC(), "participants": p, "events": e})
}

// Every operation locks the participant row, serializing submission, drafts and revocation.
func SurveyAction(c *fiber.Ctx) error {
	c.Set("Cache-Control", "no-store")
	credential := strings.TrimPrefix(c.Get("Authorization"), "Bearer ")
	if len(credential) != 48 {
		return fiber.NewError(401, "ID inválido ou indisponível.")
	}
	var req struct {
		Action       string `json:"action"`
		BrowserToken string `json:"browserToken"`
		Fingerprint  string `json:"fingerprint"`
		SessionID    string `json:"sessionId"`
		EventID      string `json:"eventId"`
		QuestionID   string `json:"questionId"`
		Value        string `json:"value"`
		ElapsedMS    int64  `json:"elapsedMs"`
		Accepted     bool   `json:"accepted"`
	}
	if len(c.Body()) > 16000 || c.BodyParser(&req) != nil {
		return fiber.ErrBadRequest
	}
	if _, e := uuid.Parse(req.SessionID); e != nil {
		return fiber.NewError(400, "Sessão inválida.")
	}
	if _, e := uuid.Parse(req.EventID); e != nil {
		return fiber.NewError(400, "Evento inválido.")
	}
	if decoded, err := hex.DecodeString(req.BrowserToken); err != nil || len(decoded) != 32 {
		return fiber.NewError(400, "Identificador do navegador inválido.")
	}
	if req.Action == "consent" && req.Accepted {
		if decoded, err := hex.DecodeString(req.Fingerprint); err != nil || len(decoded) != 32 {
			return fiber.NewError(400, "Fingerprint inválido.")
		}
	}
	var result fiber.Map
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		var access models.SurveyAccess
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("code = ?", credential).First(&access).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fiber.NewError(401, "ID inválido ou indisponível.")
			}
			return err
		}
		if access.Revoked || !time.Now().Before(access.ExpiresAt) {
			return fiber.NewError(403, "Survey expirado ou revogado.")
		}
		if access.StartsAt != nil && time.Now().Before(*access.StartsAt) {
			return fiber.NewError(403, "O período de participação ainda não começou.")
		}
		browserHash := surveyHash(access.ID + ":" + req.BrowserToken)
		var p models.SurveyParticipant
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("code_hash = ? AND survey_id = ?", browserHash, access.ID).First(&p).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if req.Action != "open" {
				return fiber.NewError(403, "Acesse o survey antes de responder.")
			}
			p = models.SurveyParticipant{ID: uuid.NewString(), SurveyID: access.ID, CodeHash: browserHash, Definition: access.Definition, Version: access.Version, Answers: "{}", StartsAt: access.StartsAt, ExpiresAt: access.ExpiresAt}
			if err := tx.Create(&p).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		if p.Revoked {
			return fiber.ErrForbidden
		}
		var d SurveyDefinition
		if e := json.Unmarshal([]byte(p.Definition), &d); e != nil {
			return e
		}
		answers := map[string]string{}
		if e := json.Unmarshal([]byte(p.Answers), &answers); e != nil {
			return e
		}
		result = fiber.Map{"surveyId": p.SurveyID, "participantId": p.ID, "definition": d, "version": p.Version, "answers": answers, "consentedAt": p.ConsentedAt, "submittedAt": p.SubmittedAt}
		var prior models.SurveyEvent
		e := tx.Where("id = ?", req.EventID).First(&prior).Error
		if e == nil {
			if prior.ParticipantID != p.ID {
				return fiber.ErrConflict
			}
			return nil
		}
		if !errors.Is(e, gorm.ErrRecordNotFound) {
			return e
		}
		now := time.Now().UTC()
		payload := fiber.Map{}
		if req.Action != "open" && req.Action != "consent" && p.ConsentedAt == nil {
			return fiber.NewError(403, "Confirme o consentimento antes de responder.")
		}
		if p.SubmittedAt != nil && req.Action != "open" {
			return fiber.NewError(409, "Questionário já enviado.")
		}
		switch req.Action {
		case "open":
		case "consent":
			if !req.Accepted {
				return fiber.NewError(400, "Consentimento não confirmado.")
			}
			if p.ConsentedAt == nil {
				p.ConsentedAt = &now
				p.Fingerprint = surveyHash("fingerprint-v1:" + access.ID + ":" + req.Fingerprint)
			}
			payload["version"] = p.Version
			payload["fingerprintVersion"] = "browser-signals-v1"
		case "answer":
			var q *SurveyQuestion
			for i := range d.Questions {
				if d.Questions[i].ID == req.QuestionID {
					q = &d.Questions[i]
					break
				}
			}
			if q == nil || utf8.RuneCountInString(req.Value) > 4000 {
				return fiber.NewError(400, "Resposta inválida.")
			}
			if q.Type == "choice" && req.Value != "" {
				valid := false
				for _, o := range q.Options {
					if o == req.Value {
						valid = true
					}
				}
				if !valid {
					return fiber.NewError(400, "Opção inválida.")
				}
			}
			payload["previous"] = answers[q.ID]
			payload["value"] = req.Value
			answers[q.ID] = req.Value
			b, _ := json.Marshal(answers)
			p.Answers = string(b)
		case "question_view", "visible", "hidden", "heartbeat":
			if req.ElapsedMS < 0 || req.ElapsedMS > 86400000 {
				return fiber.ErrBadRequest
			}
			valid := false
			for _, q := range d.Questions {
				if q.ID == req.QuestionID {
					valid = true
				}
			}
			if !valid {
				return fiber.ErrBadRequest
			}
			payload["elapsedMs"] = req.ElapsedMS
		case "submit":
			for _, q := range d.Questions {
				if q.Required && strings.TrimSpace(answers[q.ID]) == "" {
					return fiber.NewError(400, "Responda todas as perguntas obrigatórias.")
				}
			}
			p.SubmittedAt = &now
		default:
			return fiber.NewError(400, "Evento inválido.")
		}
		b, _ := json.Marshal(payload)
		event := models.SurveyEvent{ID: req.EventID, ParticipantID: p.ID, SessionID: req.SessionID, Kind: req.Action, QuestionID: req.QuestionID, Payload: string(b), CreatedAt: now}
		if e := tx.Create(&event).Error; e != nil {
			return e
		}
		if e := tx.Save(&p).Error; e != nil {
			return e
		}
		result["consentedAt"] = p.ConsentedAt
		result["submittedAt"] = p.SubmittedAt
		return nil
	})
	if err != nil {
		var fe *fiber.Error
		if errors.As(err, &fe) {
			return fe
		}
		return fiber.NewError(500, "Não foi possível salvar. Tente novamente.")
	}
	return c.JSON(result)
}

func ListSurveyTemplates(c *fiber.Ctx) error {
	var rows []models.SurveyTemplate
	if err := database.DB.Order("updated_at DESC").Find(&rows).Error; err != nil {
		return fiber.ErrInternalServerError
	}
	return c.JSON(rows)
}
func SaveSurveyTemplate(c *fiber.Ctx) error {
	var d SurveyDefinition
	if len(c.Body()) > 200000 || c.BodyParser(&d) != nil || !validateDefinition(d) {
		return fiber.NewError(400, "Revise o título, consentimento e perguntas.")
	}
	b, _ := json.Marshal(d)
	row := models.SurveyTemplate{Definition: string(b)}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if c.Params("id") != "" {
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&row, "id = ?", c.Params("id")).Error; err != nil {
				return fiber.ErrNotFound
			}
			// Update the published definition atomically; participant snapshots stay immutable.
			if err := tx.Model(&models.SurveyAccess{}).Where("template_id = ?", row.ID).
				Updates(map[string]interface{}{"definition": string(b), "version": surveyHash(string(b))}).Error; err != nil {
				return err
			}
			row.Definition = string(b)
		} else {
			row.ID = uuid.NewString()
		}
		return tx.Save(&row).Error
	})
	if err != nil {
		var fe *fiber.Error
		if errors.As(err, &fe) {
			return fe
		}
		return fiber.ErrInternalServerError
	}

	return c.JSON(row)
}
func DeleteSurveyTemplate(c *fiber.Ctx) error {
	result := database.DB.Delete(&models.SurveyTemplate{}, "id = ?", c.Params("id"))
	if result.Error != nil {
		return fiber.ErrInternalServerError
	}
	if result.RowsAffected == 0 {
		return fiber.ErrNotFound
	}
	return c.SendStatus(204)
}

// Calendar dates are inclusive in São Paulo; the stored upper bound is exclusive.
func surveyDateRange(startDate, endDate string, now time.Time) (time.Time, time.Time, error) {
	zone, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	start, e1 := time.ParseInLocation("2006-01-02", startDate, zone)
	end, e2 := time.ParseInLocation("2006-01-02", endDate, zone)
	if e1 != nil || e2 != nil || end.Before(start) {
		return time.Time{}, time.Time{}, errors.New("Informe datas válidas; a data final deve ser igual ou posterior à inicial.")
	}
	expires := end.AddDate(0, 0, 1)
	if !expires.After(now) {
		return time.Time{}, time.Time{}, errors.New("O período informado já terminou.")
	}
	return start.UTC(), expires.UTC(), nil
}
