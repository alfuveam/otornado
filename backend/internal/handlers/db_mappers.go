package handlers

import (
	"context"
	"encoding/json"
	"time"

	"otornado-backend/internal/database"
	sqldb "otornado-backend/internal/db"
	"otornado-backend/internal/models"
)

func strPtr(s string) *string    { return &s }
func boolPtr(b bool) *bool       { return &b }
func int32Ptr(v int) *int32      { x := int32(v); return &x }
func timePtr(t time.Time) *time.Time { return &t }

func strVal(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func boolVal(p *bool) bool {
	if p == nil {
		return false
	}
	return *p
}

func int32Val(p *int32, def int) int {
	if p == nil {
		return def
	}
	return int(*p)
}

func float64Val(p *float64) float64 {
	if p == nil {
		return 0
	}
	return *p
}

func timeVal(p *time.Time) time.Time {
	if p == nil {
		return time.Time{}
	}
	return *p
}

func optUUIDPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func marshalJSONOrNil(v any) []byte {
	if v == nil {
		return nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return b
}

func marshalJSONDefault(v any, def string) []byte {
	if v == nil {
		return []byte(def)
	}
	b, err := json.Marshal(v)
	if err != nil || string(b) == "null" {
		return []byte(def)
	}
	return b
}

func userFromDB(u sqldb.User) models.User {
	return models.User{
		ID:                  u.ID,
		Name:                u.Name,
		Email:               u.Email,
		Password:            u.Password,
		Role:                int32Val(u.Role, models.RoleUser),
		Provider:            strVal(u.Provider),
		ProviderID:          strVal(u.ProviderID),
		IsBlocked:           boolVal(u.IsBlocked),
		BlockReason:         strVal(u.BlockReason),
		HidePDFsWhenBlocked: boolVal(u.HidePdfsWhenBlocked),
		CreatedAt:           timeVal(u.CreatedAt),
		UpdatedAt:           timeVal(u.UpdatedAt),
	}
}

func authorFromDB(u sqldb.User) models.Author {
	return models.Author{
		ID:                  u.ID,
		Name:                u.Name,
		IsBlocked:           boolVal(u.IsBlocked),
		HidePDFsWhenBlocked: boolVal(u.HidePdfsWhenBlocked),
	}
}

func reportPageFromDB(p sqldb.ReportPage) models.ReportPage {
	return models.ReportPage{
		ID:              p.ID,
		ReportID:        p.ReportID,
		Title:           p.Title,
		SectionTitle:    p.SectionTitle,
		SubSectionTitle: p.SubSectionTitle,
		Language:        p.Language,
		Content:         p.Content,
		PageOrder:       int(p.PageOrder),
		CreatedAt:       p.CreatedAt,
		UpdatedAt:       p.UpdatedAt,
	}
}

func reportFromDB(r sqldb.Report) models.Report {
	var customSkills []models.TemplateSkill
	if len(r.CustomSkills) > 0 {
		_ = json.Unmarshal(r.CustomSkills, &customSkills)
	}
	var translations models.Translations
	if len(r.Translations) > 0 {
		_ = json.Unmarshal(r.Translations, &translations)
	}
	return models.Report{
		ID:                r.ID,
		Title:             r.Title,
		Description:       strVal(r.Description),
		PublishText:       strVal(r.PublishText),
		IsPublic:          boolVal(r.IsPublic),
		IsBlocked:         boolVal(r.IsBlocked),
		BlockReason:       strVal(r.BlockReason),
		TemplateID:        r.TemplateID,
		EditingTemplateID: r.EditingTemplateID,
		DocumentType:      r.DocumentType,
		Language:          r.Language,
		PaperWidthMM:      r.PaperWidthMm,
		PaperHeightMM:     r.PaperHeightMm,
		CreatedByID:       strVal(r.CreatedByID),
		CustomSkills:      customSkills,
		Translations:      translations,
		CreatedAt:         timeVal(r.CreatedAt),
		UpdatedAt:         timeVal(r.UpdatedAt),
	}
}

func templateFromDB(t sqldb.Template) models.Template {
	var pages []models.ReportPage
	if len(t.Pages) > 0 {
		_ = json.Unmarshal(t.Pages, &pages)
	}
	var skills []models.TemplateSkill
	if len(t.Skills) > 0 {
		_ = json.Unmarshal(t.Skills, &skills)
	}
	var translations models.Translations
	if len(t.Translations) > 0 {
		_ = json.Unmarshal(t.Translations, &translations)
	}
	return models.Template{
		ID:             t.ID,
		Title:          t.Title,
		Description:    t.Description,
		SearchText:     t.SearchText,
		SourceReportID: strVal(t.SourceReportID),
		CreatedByID:    t.CreatedByID,
		Pages:          pages,
		Skills:         skills,
		Translations:   translations,
		DocumentType:   t.DocumentType,
		Language:       t.Language,
		PaperWidthMM:   t.PaperWidthMm,
		PaperHeightMM:  t.PaperHeightMm,
		Version:        int(t.Version),
		CreatedAt:      timeVal(t.CreatedAt),
		UpdatedAt:      timeVal(t.UpdatedAt),
	}
}

func templateVersionFromDB(v sqldb.TemplateVersion) models.TemplateVersion {
	var pages []models.ReportPage
	if len(v.Pages) > 0 {
		_ = json.Unmarshal(v.Pages, &pages)
	}
	var skills []models.TemplateSkill
	if len(v.Skills) > 0 {
		_ = json.Unmarshal(v.Skills, &skills)
	}
	var translations models.Translations
	if len(v.Translations) > 0 {
		_ = json.Unmarshal(v.Translations, &translations)
	}
	return models.TemplateVersion{
		ID:            v.ID,
		TemplateID:    v.TemplateID,
		Version:       int(v.Version),
		Title:         v.Title,
		Description:   v.Description,
		Note:          v.Note,
		Pages:         pages,
		Skills:        skills,
		Translations:  translations,
		DocumentType:  v.DocumentType,
		Language:      v.Language,
		PaperWidthMM:  v.PaperWidthMm,
		PaperHeightMM: v.PaperHeightMm,
		CreatedByID:   strVal(v.CreatedByID),
		CreatedAt:     timeVal(v.CreatedAt),
	}
}

func elNinoIndexFromDB(idx sqldb.ElNinoIndex) models.ElNinoIndex {
	return models.ElNinoIndex{
		ID:        uint(idx.ID),
		Date:      idx.Date,
		Nino12:    float64Val(idx.Nino12),
		Nino3:     float64Val(idx.Nino3),
		Nino34:    float64Val(idx.Nino34),
		Nino4:     float64Val(idx.Nino4),
		ONI:       float64Val(idx.Oni),
		SOI:       float64Val(idx.Soi),
		Status:    idx.Status,
		Intensity: strVal(idx.Intensity),
		Trend:     strVal(idx.Trend),
		Summary:   strVal(idx.Summary),
		Source:    strVal(idx.Source),
		CreatedAt: timeVal(idx.CreatedAt),
		UpdatedAt: timeVal(idx.UpdatedAt),
	}
}

func elNinoNewsFromDB(n sqldb.ElNinoNews) models.ElNinoNews {
	return models.ElNinoNews{
		ID:          uint(n.ID),
		Title:       n.Title,
		Summary:     n.Summary,
		Content:     strVal(n.Content),
		URL:         strVal(n.Url),
		Source:      n.Source,
		Category:    n.Category,
		Region:      strVal(n.Region),
		ImageURL:    strVal(n.ImageUrl),
		PublishedAt: timeVal(n.PublishedAt),
		CreatedAt:   timeVal(n.CreatedAt),
		UpdatedAt:   timeVal(n.UpdatedAt),
	}
}

func surveyTemplateFromDB(row sqldb.SurveyTemplate) models.SurveyTemplate {
	return models.SurveyTemplate{
		ID:         row.ID,
		Definition: string(row.Definition),
		CreatedAt:  timeVal(row.CreatedAt),
		UpdatedAt:  timeVal(row.UpdatedAt),
	}
}

func surveyAccessFromDB(row sqldb.SurveyAccess) models.SurveyAccess {
	return models.SurveyAccess{
		ID:         row.ID,
		TemplateID: row.TemplateID,
		Code:       row.Code,
		Definition: string(row.Definition),
		Version:    strVal(row.Version),
		StartsAt:   row.StartsAt,
		ExpiresAt:  timeVal(row.ExpiresAt),
		Revoked:    boolVal(row.Revoked),
		CreatedAt:  timeVal(row.CreatedAt),
	}
}

func surveyParticipantFromDB(row sqldb.SurveyParticipant) models.SurveyParticipant {
	return models.SurveyParticipant{
		ID:          row.ID,
		SurveyID:    strVal(row.SurveyID),
		Fingerprint: strVal(row.Fingerprint),
		CodeHash:    row.CodeHash,
		Definition:  string(row.Definition),
		Version:     strVal(row.Version),
		Answers:     string(row.Answers),
		CreatedAt:   timeVal(row.CreatedAt),
		StartsAt:    row.StartsAt,
		ExpiresAt:   timeVal(row.ExpiresAt),
		ConsentedAt: row.ConsentedAt,
		SubmittedAt: row.SubmittedAt,
		Revoked:     boolVal(row.Revoked),
	}
}

func surveyEventFromDB(row sqldb.SurveyEvent) models.SurveyEvent {
	return models.SurveyEvent{
		ID:            row.ID,
		ParticipantID: row.ParticipantID,
		SessionID:     strVal(row.SessionID),
		Kind:          strVal(row.Kind),
		QuestionID:    strVal(row.QuestionID),
		Payload:       string(row.Payload),
		CreatedAt:     timeVal(row.CreatedAt),
	}
}

func uniqueNonEmpty(ids []string) []string {
	seen := make(map[string]struct{}, len(ids))
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if id == "" {
			continue
		}
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			out = append(out, id)
		}
	}
	return out
}

// hydrateReports batch-loads CreatedBy, Pages, and optionally Template for a slice of reports.
func hydrateReports(ctx context.Context, reports []models.Report, includeTemplates bool) error {
	if len(reports) == 0 {
		return nil
	}
	reportIDs := make([]string, len(reports))
	userIDs := make([]string, 0, len(reports))
	templateIDs := make([]string, 0, len(reports))
	for i := range reports {
		reportIDs[i] = reports[i].ID
		if reports[i].CreatedByID != "" {
			userIDs = append(userIDs, reports[i].CreatedByID)
		}
		if includeTemplates && reports[i].TemplateID != nil && *reports[i].TemplateID != "" {
			templateIDs = append(templateIDs, *reports[i].TemplateID)
		}
	}

	if ids := uniqueNonEmpty(userIDs); len(ids) > 0 {
		users, err := database.Queries.ListUsersByIDs(ctx, ids)
		if err != nil {
			return err
		}
		byID := make(map[string]models.Author, len(users))
		for _, u := range users {
			byID[u.ID] = authorFromDB(u)
		}
		for i := range reports {
			if u, ok := byID[reports[i].CreatedByID]; ok {
				reports[i].CreatedBy = u
			}
		}
	}

	pages, err := database.Queries.ListReportPagesByReportIDs(ctx, reportIDs)
	if err != nil {
		return err
	}
	pagesByReport := make(map[string][]models.ReportPage, len(reports))
	for _, p := range pages {
		pagesByReport[p.ReportID] = append(pagesByReport[p.ReportID], reportPageFromDB(p))
	}
	for i := range reports {
		if ps, ok := pagesByReport[reports[i].ID]; ok {
			reports[i].Pages = ps
		} else {
			reports[i].Pages = []models.ReportPage{}
		}
	}

	if includeTemplates {
		if ids := uniqueNonEmpty(templateIDs); len(ids) > 0 {
			templates, err := database.Queries.ListTemplatesByIDs(ctx, ids)
			if err != nil {
				return err
			}
			byID := make(map[string]models.Template, len(templates))
			for _, t := range templates {
				byID[t.ID] = templateFromDB(t)
			}
			for i := range reports {
				if reports[i].TemplateID != nil {
					if tpl, ok := byID[*reports[i].TemplateID]; ok {
						tplCopy := tpl
						reports[i].Template = &tplCopy
					}
				}
			}
		}
	}
	return nil
}

// hydrateTemplates batch-loads CreatedBy for a slice of templates.
func hydrateTemplates(ctx context.Context, templates []models.Template) error {
	if len(templates) == 0 {
		return nil
	}
	userIDs := make([]string, 0, len(templates))
	for i := range templates {
		if templates[i].CreatedByID != "" {
			userIDs = append(userIDs, templates[i].CreatedByID)
		}
	}
	if ids := uniqueNonEmpty(userIDs); len(ids) > 0 {
		users, err := database.Queries.ListUsersByIDs(ctx, ids)
		if err != nil {
			return err
		}
		byID := make(map[string]models.Author, len(users))
		for _, u := range users {
			byID[u.ID] = authorFromDB(u)
		}
		for i := range templates {
			if u, ok := byID[templates[i].CreatedByID]; ok {
				templates[i].CreatedBy = u
			}
		}
	}
	return nil
}

