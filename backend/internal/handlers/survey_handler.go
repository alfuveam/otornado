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

	"otornado-backend/internal/database"
	sqldb "otornado-backend/internal/db"
	"otornado-backend/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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
	ctx := c.UserContext()
	var access models.SurveyAccess
	ch := change{actor: actorID(c), action: "survey.publish", entity: "survey_access"}
	err = database.WithTx(ctx, func(q *sqldb.Queries) error {
		template, err := q.GetSurveyTemplateForUpdate(ctx, req.TemplateID)
		if err != nil {
			return fiber.NewError(404, "Questionário não encontrado.")
		}
		// Um convite novo entra no histórico como revogado antes: desfazer a publicação o revoga.
		before := toFields(map[string]any{"revoked": true})
		existing, err := q.GetSurveyAccessByTemplateIDForUpdate(ctx, template.ID)
		if errors.Is(err, pgx.ErrNoRows) {
			bytes := make([]byte, 24)
			if _, err := rand.Read(bytes); err != nil {
				return err
			}
			access = models.SurveyAccess{
				ID:         uuid.NewString(),
				TemplateID: template.ID,
				Code:       hex.EncodeToString(bytes),
				Definition: string(template.Definition),
				Version:    surveyHash(string(template.Definition)),
			}
		} else if err != nil {
			return err
		} else {
			access = surveyAccessFromDB(existing)
			if before, _, err = snapshot(ctx, q, ch.entity, access.ID); err != nil {
				return err
			}
		}
		access.StartsAt = &starts
		access.ExpiresAt = expires
		access.Revoked = false
		saved, err := q.UpsertSurveyAccess(ctx, sqldb.UpsertSurveyAccessParams{
			ID:         access.ID,
			TemplateID: access.TemplateID,
			Code:       access.Code,
			Definition: []byte(access.Definition),
			Version:    strPtr(access.Version),
			StartsAt:   access.StartsAt,
			ExpiresAt:  timePtr(access.ExpiresAt),
			Revoked:    boolPtr(access.Revoked),
		})
		if err != nil {
			return err
		}
		access = surveyAccessFromDB(saved)
		ch.id = access.ID
		return ch.recordSince(ctx, q, before)
	})
	if err != nil {
		var fe *fiber.Error
		if errors.As(err, &fe) {
			return fe
		}
		return fiber.ErrInternalServerError
	}
	ch.log()
	c.Set("Cache-Control", "no-store")
	return c.Status(201).JSON(accessDetails(access))
}
func accessDetails(a models.SurveyAccess) fiber.Map {
	return fiber.Map{"id": a.ID, "templateId": a.TemplateID, "code": a.Code, "definition": a.Definition, "version": a.Version, "startsAt": a.StartsAt, "expiresAt": a.ExpiresAt, "revoked": a.Revoked}
}
func ListSurveyAccess(c *fiber.Ctx) error {
	rows, err := database.Queries.ListSurveyAccesses(c.UserContext())
	if err != nil {
		return fiber.ErrInternalServerError
	}
	result := make([]fiber.Map, 0, len(rows))
	for _, row := range rows {
		result = append(result, accessDetails(surveyAccessFromDB(row)))
	}
	c.Set("Cache-Control", "no-store")
	return c.JSON(result)
}
func ListSurveyParticipants(c *fiber.Ctx) error {
	rows, err := database.Queries.ListSurveyParticipants(c.UserContext())
	if err != nil {
		return fiber.NewError(500, "Falha ao carregar participantes.")
	}
	p := make([]models.SurveyParticipant, len(rows))
	for i, row := range rows {
		p[i] = surveyParticipantFromDB(row)
	}
	c.Set("Cache-Control", "no-store")
	return c.JSON(p)
}
func RevokeSurveyInvite(c *fiber.Ctx) error {
	ctx, id := c.UserContext(), c.Params("id")
	err := staffChange(ctx, change{actor: actorID(c), action: "survey.revoke", entity: "survey_access", id: id}, func(q *sqldb.Queries) error {
		_, err := q.RevokeSurveyAccess(ctx, id)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return fiber.ErrNotFound
	}
	if err != nil {
		return fiber.NewError(500, "Falha ao revogar convite.")
	}
	return c.SendStatus(204)
}
func ExportSurvey(c *fiber.Ctx) error {
	ctx := c.UserContext()
	var p []models.SurveyParticipant
	var e []models.SurveyEvent
	var surveys []models.SurveyAccess
	err := database.WithTxOptions(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead}, func(q *sqldb.Queries) error {
		pRows, err := q.ListSurveyParticipantsForExport(ctx)
		if err != nil {
			return err
		}
		p = make([]models.SurveyParticipant, len(pRows))
		for i, row := range pRows {
			p[i] = surveyParticipantFromDB(row)
		}
		eRows, err := q.ListSurveyEventsForExport(ctx)
		if err != nil {
			return err
		}
		e = make([]models.SurveyEvent, len(eRows))
		for i, row := range eRows {
			e[i] = surveyEventFromDB(row)
		}
		sRows, err := q.ListSurveyAccessesForExport(ctx)
		if err != nil {
			return err
		}
		surveys = make([]models.SurveyAccess, len(sRows))
		for i, row := range sRows {
			surveys[i] = surveyAccessFromDB(row)
		}
		return nil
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
	ctx := c.UserContext()
	var result fiber.Map
	err := database.WithTx(ctx, func(q *sqldb.Queries) error {
		accessRow, err := q.GetSurveyAccessByCodeForUpdate(ctx, credential)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return fiber.NewError(401, "ID inválido ou indisponível.")
			}
			return err
		}
		access := surveyAccessFromDB(accessRow)
		if access.Revoked || !time.Now().Before(access.ExpiresAt) {
			return fiber.NewError(403, "Survey expirado ou revogado.")
		}
		if access.StartsAt != nil && time.Now().Before(*access.StartsAt) {
			return fiber.NewError(403, "O período de participação ainda não começou.")
		}
		browserHash := surveyHash(access.ID + ":" + req.BrowserToken)
		var p models.SurveyParticipant
		pRow, err := q.GetSurveyParticipantForUpdate(ctx, sqldb.GetSurveyParticipantForUpdateParams{
			CodeHash: browserHash,
			SurveyID: strPtr(access.ID),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			if req.Action != "open" {
				return fiber.NewError(403, "Acesse o survey antes de responder.")
			}
			created, err := q.CreateSurveyParticipant(ctx, sqldb.CreateSurveyParticipantParams{
				ID:          uuid.NewString(),
				SurveyID:    strPtr(access.ID),
				Fingerprint: strPtr(""),
				CodeHash:    browserHash,
				Definition:  []byte(access.Definition),
				Version:     strPtr(access.Version),
				Answers:     []byte("{}"),
				StartsAt:    access.StartsAt,
				ExpiresAt:   timePtr(access.ExpiresAt),
				ConsentedAt: nil,
				SubmittedAt: nil,
				Revoked:     boolPtr(false),
			})
			if err != nil {
				return err
			}
			p = surveyParticipantFromDB(created)
		} else if err != nil {
			return err
		} else {
			p = surveyParticipantFromDB(pRow)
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
		prior, e := q.GetSurveyEventByID(ctx, req.EventID)
		if e == nil {
			if prior.ParticipantID != p.ID {
				return fiber.ErrConflict
			}
			return nil
		}
		if !errors.Is(e, pgx.ErrNoRows) {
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
			var qItem *SurveyQuestion
			for i := range d.Questions {
				if d.Questions[i].ID == req.QuestionID {
					qItem = &d.Questions[i]
					break
				}
			}
			if qItem == nil || utf8.RuneCountInString(req.Value) > 4000 {
				return fiber.NewError(400, "Resposta inválida.")
			}
			if qItem.Type == "choice" && req.Value != "" {
				valid := false
				for _, o := range qItem.Options {
					if o == req.Value {
						valid = true
					}
				}
				if !valid {
					return fiber.NewError(400, "Opção inválida.")
				}
			}
			payload["previous"] = answers[qItem.ID]
			payload["value"] = req.Value
			answers[qItem.ID] = req.Value
			b, _ := json.Marshal(answers)
			p.Answers = string(b)
		case "question_view", "visible", "hidden", "heartbeat":
			if req.ElapsedMS < 0 || req.ElapsedMS > 86400000 {
				return fiber.ErrBadRequest
			}
			valid := false
			for _, qItem := range d.Questions {
				if qItem.ID == req.QuestionID {
					valid = true
				}
			}
			if !valid {
				return fiber.ErrBadRequest
			}
			payload["elapsedMs"] = req.ElapsedMS
		case "submit":
			for _, qItem := range d.Questions {
				if qItem.Required && strings.TrimSpace(answers[qItem.ID]) == "" {
					return fiber.NewError(400, "Responda todas as perguntas obrigatórias.")
				}
			}
			p.SubmittedAt = &now
		default:
			return fiber.NewError(400, "Evento inválido.")
		}
		b, _ := json.Marshal(payload)
		if _, e := q.CreateSurveyEvent(ctx, sqldb.CreateSurveyEventParams{
			ID:            req.EventID,
			ParticipantID: p.ID,
			SessionID:     strPtr(req.SessionID),
			Kind:          strPtr(req.Action),
			QuestionID:    strPtr(req.QuestionID),
			Payload:       b,
			CreatedAt:     timePtr(now),
		}); e != nil {
			return e
		}
		if _, e := q.UpdateSurveyParticipant(ctx, sqldb.UpdateSurveyParticipantParams{
			ID:          p.ID,
			Fingerprint: strPtr(p.Fingerprint),
			Answers:     []byte(p.Answers),
			ConsentedAt: p.ConsentedAt,
			SubmittedAt: p.SubmittedAt,
			Revoked:     boolPtr(p.Revoked),
		}); e != nil {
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
	rows, err := database.Queries.ListSurveyTemplates(c.UserContext())
	if err != nil {
		return fiber.ErrInternalServerError
	}
	out := make([]models.SurveyTemplate, len(rows))
	for i, row := range rows {
		out[i] = surveyTemplateFromDB(row)
	}
	return c.JSON(out)
}
func SaveSurveyTemplate(c *fiber.Ctx) error {
	var d SurveyDefinition
	if len(c.Body()) > 200000 || c.BodyParser(&d) != nil || !validateDefinition(d) {
		return fiber.NewError(400, "Revise o título, consentimento e perguntas.")
	}
	b, _ := json.Marshal(d)
	ctx := c.UserContext()
	var row models.SurveyTemplate
	ch := change{actor: actorID(c), action: "survey.create", entity: "survey", id: c.Params("id")}
	err := database.WithTx(ctx, func(q *sqldb.Queries) error {
		if ch.id == "" {
			ch.id = uuid.NewString()
			created, err := q.CreateSurveyTemplate(ctx, sqldb.CreateSurveyTemplateParams{ID: ch.id, Definition: b})
			if err != nil {
				return err
			}
			row = surveyTemplateFromDB(created)
			return ch.recordSince(ctx, q, toFields(map[string]any{"archived": true}))
		}
		ch.action = "survey.update"
		if _, err := q.GetSurveyTemplateForUpdate(ctx, ch.id); err != nil {
			return fiber.ErrNotFound
		}
		before, _, err := snapshot(ctx, q, ch.entity, ch.id)
		if err != nil {
			return err
		}
		// Update the published definition atomically; participant snapshots stay immutable.
		if err := q.UpdateSurveyAccessDefinitionByTemplateID(ctx, sqldb.UpdateSurveyAccessDefinitionByTemplateIDParams{
			TemplateID: ch.id,
			Definition: b,
			Version:    strPtr(surveyHash(string(b))),
		}); err != nil {
			return err
		}
		updated, err := q.UpdateSurveyTemplate(ctx, sqldb.UpdateSurveyTemplateParams{ID: ch.id, Definition: b})
		if err != nil {
			return err
		}
		row = surveyTemplateFromDB(updated)
		return ch.recordSince(ctx, q, before)
	})
	if err != nil {
		var fe *fiber.Error
		if errors.As(err, &fe) {
			return fe
		}
		return fiber.ErrInternalServerError
	}
	ch.log()
	return c.JSON(row)
}

func DeleteSurveyTemplate(c *fiber.Ctx) error {
	ctx, id := c.UserContext(), c.Params("id")
	err := staffChange(ctx, change{actor: actorID(c), action: "survey.delete", entity: "survey", id: id}, func(q *sqldb.Queries) error {
		if _, err := q.GetSurveyTemplateForUpdate(ctx, id); err != nil {
			return err
		}
		return q.ArchiveSurveyTemplate(ctx, sqldb.ArchiveSurveyTemplateParams{ID: id, Archived: true})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return fiber.ErrNotFound
	}
	if err != nil {
		return fiber.ErrInternalServerError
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
