package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"otornado-backend/internal/auth"
	"otornado-backend/internal/database"
	sqldb "otornado-backend/internal/db"
	"otornado-backend/internal/models"

	"github.com/gofiber/fiber/v2"
)

// GetTemplatesHandler exposes searchable community patterns. Search text is
// generated on creation from the document itself, including all page content.
// ?language=pt-BR|en|es limits the list to models written in that language.
func GetTemplatesHandler(c *fiber.Ctx) error {
	ctx := c.UserContext()
	query := strings.TrimSpace(c.Query("q"))
	var langParam *string
	var langJSON []byte
	if raw := strings.TrimSpace(c.Query("language")); raw != "" {
		lang := models.NormalizeLanguage(raw)
		if lang == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Idioma inválido"})
		}
		langParam = &lang
		langJSON = []byte(fmt.Sprintf(`[{"language":%q}]`, lang))
	}
	var qParam *string
	if query != "" {
		needle := "%" + strings.ToLower(query) + "%"
		qParam = &needle
	}

	rows, err := database.Queries.ListTemplates(ctx, sqldb.ListTemplatesParams{
		Language:     langParam,
		LanguageJson: langJSON,
		Q:            qParam,
	})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível buscar os modelos"})
	}
	templates := make([]models.Template, len(rows))
	for i, row := range rows {
		templates[i] = templateFromDB(row)
		models.PageLanguages(templates[i].Pages, templateLanguage(&templates[i]))
	}
	if err := hydrateTemplates(ctx, templates); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível buscar os modelos"})
	}
	return c.JSON(templates)
}

func CreateTemplateHandler(c *fiber.Ctx) error {
	var req models.CreateTemplateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Corpo da requisição inválido"})
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.ReportID == "" || req.Title == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Relatório e título do modelo são obrigatórios"})
	}

	ctx := c.UserContext()
	userID := auth.GetUserIDFromContext(c)
	rRow, err := database.Queries.GetReportByID(ctx, req.ReportID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Relatório não encontrado"})
	}
	reports := []models.Report{reportFromDB(rRow)}
	if err := hydrateReports(ctx, reports, true); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível carregar o relatório"})
	}
	report := reports[0]
	if report.CreatedByID != userID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Apenas o autor pode transformar este relatório em modelo"})
	}

	models.PageLanguages(report.Pages, report.Language)
	pages := make([]models.ReportPage, len(report.Pages))
	searchParts := []string{req.Title, req.Description, report.Title, report.Description, report.PublishText}
	for i, page := range report.Pages {
		// IDs and report ownership are deliberately omitted from the snapshot.
		pages[i] = models.ReportPage{Title: page.Title, SectionTitle: page.SectionTitle, SubSectionTitle: page.SubSectionTitle, Content: page.Content, PageOrder: page.PageOrder, Language: page.Language}
		searchParts = append(searchParts, page.Title, page.SectionTitle, page.SubSectionTitle, page.Content)
	}

	// Combina as skills do modelo original (se houver) + as skills customizadas do boletim
	var mergedSkills []models.TemplateSkill
	if report.Template != nil && len(report.Template.Skills) > 0 {
		mergedSkills = append(mergedSkills, report.Template.Skills...)
	}
	if len(report.CustomSkills) > 0 {
		mergedSkills = append(mergedSkills, report.CustomSkills...)
	}
	if len(req.Skills) > 0 {
		mergedSkills = append(mergedSkills, req.Skills...)
	}

	for _, skill := range mergedSkills {
		searchParts = append(searchParts, skill.Name, skill.PromptText)
	}

	language := models.NormalizeLanguage(req.Language)
	if language == "" {
		language = models.NormalizeLanguage(report.Language)
	}
	if language == "" {
		language = models.DefaultLanguage
	}

	translations := report.Translations.Clean()
	translations[language] = models.LocalizedText{Title: req.Title, Description: strings.TrimSpace(req.Description)}
	for _, text := range translations {
		searchParts = append(searchParts, text.Title, text.Description)
	}

	template := models.Template{
		Title:          req.Title,
		Description:    strings.TrimSpace(req.Description),
		Skills:         mergedSkills,
		Translations:   translations,
		SourceReportID: report.ID,
		CreatedByID:    userID,
		Pages:          pages,
		SearchText:     strings.Join(searchParts, " "),
		DocumentType:   report.DocumentType,
		Language:       language,
		PaperWidthMM:   report.PaperWidthMM,
		PaperHeightMM:  report.PaperHeightMM,
		Version:        1,
	}

	if err := database.WithTx(ctx, func(q *sqldb.Queries) error {
		created, err := q.CreateTemplate(ctx, sqldb.CreateTemplateParams{
			Title:          template.Title,
			Description:    template.Description,
			SearchText:     template.SearchText,
			SourceReportID: optUUIDPtr(template.SourceReportID),
			CreatedByID:    template.CreatedByID,
			Pages:          marshalJSONDefault(template.Pages, "[]"),
			Skills:         marshalJSONDefault(template.Skills, "[]"),
			Translations:   marshalJSONOrNil(template.Translations),
			DocumentType:   template.DocumentType,
			Language:       template.Language,
			PaperWidthMm:   template.PaperWidthMM,
			PaperHeightMm:  template.PaperHeightMM,
			Version:        int32(template.Version),
		})
		if err != nil {
			return err
		}
		template = templateFromDB(created)
		v := newTemplateVersion(&template, "Versão inicial", userID)
		return insertTemplateVersion(ctx, q, v)
	}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível salvar o modelo"})
	}

	if uRow, err := database.Queries.GetUserByID(ctx, template.CreatedByID); err == nil {
		template.CreatedBy = authorFromDB(uRow)
	}
	return c.Status(fiber.StatusCreated).JSON(template)
}

// UseTemplateHandler creates an independent draft from the pattern.
func UseTemplateHandler(c *fiber.Ctx) error {
	ctx := c.UserContext()
	tRow, err := database.Queries.GetTemplateByID(ctx, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Modelo não encontrado"})
	}
	template := templateFromDB(tRow)
	if len(template.Pages) == 0 {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": "Este modelo não possui páginas"})
	}

	userID := auth.GetUserIDFromContext(c)
	models.PageLanguages(template.Pages, templateLanguage(&template))
	var report models.Report
	if err := database.WithTx(ctx, func(q *sqldb.Queries) error {
		created, err := q.CreateReport(ctx, sqldb.CreateReportParams{
			Title:             fmt.Sprintf("Cópia de %s", template.Title),
			Description:       strPtr(template.Description),
			PublishText:       strPtr(""),
			IsPublic:          boolPtr(false),
			TemplateID:        &template.ID,
			EditingTemplateID: nil,
			DocumentType:      template.DocumentType,
			Language:          templateLanguage(&template),
			PaperWidthMm:      template.PaperWidthMM,
			PaperHeightMm:     template.PaperHeightMM,
			CreatedByID:       optUUIDPtr(userID),
			CustomSkills:      []byte("[]"),
			Translations:      marshalJSONOrNil(template.Translations),
		})
		if err != nil {
			return err
		}
		report = reportFromDB(created)
		report.Pages = make([]models.ReportPage, 0, len(template.Pages))
		for i, page := range template.Pages {
			pRow, err := q.CreateReportPage(ctx, sqldb.CreateReportPageParams{
				ReportID:        report.ID,
				Title:           page.Title,
				SectionTitle:    page.SectionTitle,
				SubSectionTitle: page.SubSectionTitle,
				Language:        page.Language,
				Content:         page.Content,
				PageOrder:       int32(i),
			})
			if err != nil {
				return err
			}
			report.Pages = append(report.Pages, reportPageFromDB(pRow))
		}
		return nil
	}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível criar o relatório a partir do modelo"})
	}
	return c.Status(fiber.StatusCreated).JSON(report)
}

// loadOwnedTemplate fetches the template in :id and checks that the current
// user is its author. On failure it has already written the HTTP response.
func loadOwnedTemplate(c *fiber.Ctx, action string) (*models.Template, string, error) {
	userID := auth.GetUserIDFromContext(c)
	row, err := database.Queries.GetTemplateByID(c.UserContext(), c.Params("id"))
	if err != nil {
		return nil, userID, c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Modelo não encontrado"})
	}
	template := templateFromDB(row)
	if template.CreatedByID != userID {
		return nil, userID, c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Apenas o autor pode " + action + " este modelo"})
	}
	return &template, userID, nil
}

func newTemplateVersion(t *models.Template, note, userID string) *models.TemplateVersion {
	return &models.TemplateVersion{
		TemplateID: t.ID, Version: t.Version, Title: t.Title, Description: t.Description, Note: strings.TrimSpace(note),
		Pages: t.Pages, Skills: t.Skills, Translations: t.Translations, DocumentType: t.DocumentType, Language: templateLanguage(t), PaperWidthMM: t.PaperWidthMM, PaperHeightMM: t.PaperHeightMM,
		CreatedByID: userID,
		CreatedAt:   time.Now().UTC(),
	}
}

func insertTemplateVersion(ctx context.Context, q sqldb.Querier, v *models.TemplateVersion) error {
	createdAt := v.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	_, err := q.CreateTemplateVersion(ctx, sqldb.CreateTemplateVersionParams{
		TemplateID:    v.TemplateID,
		Version:       int32(v.Version),
		Title:         v.Title,
		Description:   v.Description,
		Note:          v.Note,
		Pages:         marshalJSONDefault(v.Pages, "[]"),
		Skills:        marshalJSONDefault(v.Skills, "[]"),
		Translations:  marshalJSONOrNil(v.Translations),
		DocumentType:  v.DocumentType,
		Language:      v.Language,
		PaperWidthMm:  v.PaperWidthMM,
		PaperHeightMm: v.PaperHeightMM,
		CreatedByID:   optUUIDPtr(v.CreatedByID),
		CreatedAt:     timePtr(createdAt),
	})
	return err
}

// ensureBaselineVersion stores the current state as a version when the
// template has no history yet (templates created before versioning existed).
func ensureBaselineVersion(ctx context.Context, q sqldb.Querier, t *models.Template) error {
	count, err := q.CountTemplateVersions(ctx, t.ID)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	if t.Version < 1 {
		t.Version = 1
	}
	v := newTemplateVersion(t, "Versão inicial", t.CreatedByID)
	v.CreatedAt = t.UpdatedAt
	return insertTemplateVersion(ctx, q, v)
}

func nextTemplateVersion(ctx context.Context, q sqldb.Querier, templateID string) (int, error) {
	max, err := q.MaxTemplateVersion(ctx, templateID)
	return int(max) + 1, err
}

// templateFingerprint captures everything that is versioned, so saving an
// unchanged template does not create an empty version.
func templateFingerprint(t *models.Template) string {
	pages := make([]models.ReportPage, len(t.Pages))
	for i, p := range t.Pages {
		pages[i] = models.ReportPage{Title: p.Title, SectionTitle: p.SectionTitle, SubSectionTitle: p.SubSectionTitle, Content: p.Content, PageOrder: p.PageOrder, Language: p.Language}
	}
	models.PageLanguages(pages, templateLanguage(t))
	skills := t.Skills
	if skills == nil {
		skills = []models.TemplateSkill{}
	}
	b, _ := json.Marshal([]any{t.Title, t.Description, pages, skills, t.Translations.Clean(), t.DocumentType, templateLanguage(t), t.PaperWidthMM, t.PaperHeightMM})
	return string(b)
}

// templateLanguage never returns an empty language (rows created before the
// column existed are Portuguese).
func templateLanguage(t *models.Template) string {
	if lang := models.NormalizeLanguage(t.Language); lang != "" {
		return lang
	}
	return models.DefaultLanguage
}

func templateSearchText(t *models.Template, extra ...string) string {
	parts := append([]string{t.Title, t.Description}, extra...)
	for _, page := range t.Pages {
		parts = append(parts, page.Title, page.SectionTitle, page.SubSectionTitle, page.Content)
	}
	for _, skill := range t.Skills {
		parts = append(parts, skill.Name, skill.PromptText)
	}
	for _, text := range t.Translations {
		parts = append(parts, text.Title, text.Description)
	}
	return strings.Join(parts, " ")
}

func snapshotPages(pages []models.ReportPage) []models.ReportPage {
	out := make([]models.ReportPage, len(pages))
	for i, page := range pages {
		out[i] = models.ReportPage{Title: page.Title, SectionTitle: page.SectionTitle, SubSectionTitle: page.SubSectionTitle, Content: page.Content, PageOrder: i, Language: page.Language}
	}
	return out
}

func UpdateTemplateHandler(c *fiber.Ctx) error {
	ctx := c.UserContext()
	template, userID, err := loadOwnedTemplate(c, "alterar")
	if template == nil {
		return err
	}
	var req models.UpdateTemplateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Corpo da requisição inválido"})
	}
	before := templateFingerprint(template)
	baseline := *template

	if title := strings.TrimSpace(req.Title); title != "" {
		template.Title = title
	}
	if req.Description != nil {
		template.Description = strings.TrimSpace(*req.Description)
	}
	if req.Skills != nil {
		template.Skills = *req.Skills
	}
	if req.Language != "" {
		lang := models.NormalizeLanguage(req.Language)
		if lang == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Idioma inválido"})
		}
		template.Language = lang
	}

	var extraSearch []string
	if req.ReportID != "" {
		rRow, err := database.Queries.GetReportByID(ctx, req.ReportID)
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Texto final não encontrado"})
		}
		report := reportFromDB(rRow)
		if report.CreatedByID != userID {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Você só pode usar os seus próprios textos finais"})
		}
		pageRows, err := database.Queries.ListReportPagesByReportID(ctx, report.ID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível atualizar o modelo"})
		}
		report.Pages = make([]models.ReportPage, len(pageRows))
		for i, p := range pageRows {
			report.Pages[i] = reportPageFromDB(p)
		}
		if len(report.Pages) == 0 {
			return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": "O documento não possui páginas"})
		}
		template.SourceReportID = report.ID
		models.PageLanguages(report.Pages, report.Language)
		template.Pages = snapshotPages(report.Pages)
		template.Translations = report.Translations.Clean()
		template.DocumentType = report.DocumentType
		if req.Language == "" && models.NormalizeLanguage(report.Language) != "" {
			template.Language = models.NormalizeLanguage(report.Language)
		}
		template.PaperWidthMM = report.PaperWidthMM
		template.PaperHeightMM = report.PaperHeightMM
		extraSearch = []string{report.Title, report.Description, report.PublishText}
	}
	// The main language's title/description are the model's own fields.
	if template.Translations == nil {
		template.Translations = models.Translations{}
	}
	if len(template.Translations) > 0 || req.ReportID != "" {
		template.Translations[templateLanguage(template)] = models.LocalizedText{Title: template.Title, Description: template.Description}
	}
	template.SearchText = templateSearchText(template, extraSearch...)

	changed := templateFingerprint(template) != before
	if err := database.WithTx(ctx, func(q *sqldb.Queries) error {
		if changed {
			if err := ensureBaselineVersion(ctx, q, &baseline); err != nil {
				return err
			}
			next, err := nextTemplateVersion(ctx, q, template.ID)
			if err != nil {
				return err
			}
			template.Version = next
		}
		updated, err := q.UpdateTemplate(ctx, sqldb.UpdateTemplateParams{
			ID:             template.ID,
			Title:          template.Title,
			Description:    template.Description,
			SearchText:     template.SearchText,
			SourceReportID: optUUIDPtr(template.SourceReportID),
			Pages:          marshalJSONDefault(template.Pages, "[]"),
			Skills:         marshalJSONDefault(template.Skills, "[]"),
			Translations:   marshalJSONOrNil(template.Translations),
			DocumentType:   template.DocumentType,
			Language:       template.Language,
			PaperWidthMm:   template.PaperWidthMM,
			PaperHeightMm:  template.PaperHeightMM,
			Version:        int32(template.Version),
		})
		if err != nil {
			return err
		}
		*template = templateFromDB(updated)
		if changed {
			return insertTemplateVersion(ctx, q, newTemplateVersion(template, req.Note, userID))
		}
		return nil
	}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível atualizar o modelo"})
	}
	if uRow, err := database.Queries.GetUserByID(ctx, template.CreatedByID); err == nil {
		template.CreatedBy = authorFromDB(uRow)
	}
	return c.JSON(fiber.Map{"template": template, "changed": changed})
}

// GetTemplateHandler returns a single model.
func GetTemplateHandler(c *fiber.Ctx) error {
	ctx := c.UserContext()
	row, err := database.Queries.GetTemplateByID(ctx, c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Modelo não encontrado"})
	}
	template := templateFromDB(row)
	if uRow, err := database.Queries.GetUserByID(ctx, template.CreatedByID); err == nil {
		template.CreatedBy = authorFromDB(uRow)
	}
	models.PageLanguages(template.Pages, templateLanguage(&template))
	return c.JSON(template)
}

func findTemplateDraft(ctx context.Context, q sqldb.Querier, templateID, userID string) (*models.Report, error) {
	row, err := q.FindTemplateDraft(ctx, sqldb.FindTemplateDraftParams{
		EditingTemplateID: optUUIDPtr(templateID),
		CreatedByID:       optUUIDPtr(userID),
	})
	if err != nil {
		return nil, err
	}
	draft := reportFromDB(row)
	return &draft, nil
}

// replaceDraftContent overwrites the working draft with the model's state.
func replaceDraftContent(ctx context.Context, q sqldb.Querier, draft *models.Report, t *models.Template) error {
	if err := q.DeleteReportPagesByReportID(ctx, draft.ID); err != nil {
		return err
	}
	models.PageLanguages(t.Pages, templateLanguage(t))
	for i, page := range t.Pages {
		if _, err := q.CreateReportPage(ctx, sqldb.CreateReportPageParams{
			ReportID:        draft.ID,
			Title:           page.Title,
			SectionTitle:    page.SectionTitle,
			SubSectionTitle: page.SubSectionTitle,
			Language:        page.Language,
			Content:         page.Content,
			PageOrder:       int32(i),
		}); err != nil {
			return err
		}
	}
	draft.Title, draft.Description, draft.CustomSkills = t.Title, t.Description, t.Skills
	draft.DocumentType, draft.PaperWidthMM, draft.PaperHeightMM = t.DocumentType, t.PaperWidthMM, t.PaperHeightMM
	draft.Language = templateLanguage(t)
	draft.Translations = t.Translations
	_, err := q.UpdateReport(ctx, sqldb.UpdateReportParams{
		ID:            draft.ID,
		Title:         draft.Title,
		Description:   strPtr(draft.Description),
		PublishText:   strPtr(draft.PublishText),
		IsPublic:      boolPtr(draft.IsPublic),
		DocumentType:  draft.DocumentType,
		Language:      draft.Language,
		PaperWidthMm:  draft.PaperWidthMM,
		PaperHeightMm: draft.PaperHeightMM,
		CustomSkills:  marshalJSONDefault(draft.CustomSkills, "[]"),
		Translations:  marshalJSONOrNil(draft.Translations),
	})
	return err
}

// EditTemplateHandler returns the private working draft the author edits in
// the full editor (creating it from the published version on first use).
// Changes only reach the community when the author publishes a new version,
// and a published bulletin is never used as the draft.
func EditTemplateHandler(c *fiber.Ctx) error {
	ctx := c.UserContext()
	template, userID, err := loadOwnedTemplate(c, "editar")
	if template == nil {
		return err
	}
	if draft, err := findTemplateDraft(ctx, database.Queries, template.ID, userID); err == nil {
		return c.JSON(fiber.Map{"reportId": draft.ID})
	}

	var draftID string
	if err := database.WithTx(ctx, func(q *sqldb.Queries) error {
		created, err := q.CreateReport(ctx, sqldb.CreateReportParams{
			Title:             template.Title,
			Description:       strPtr(template.Description),
			PublishText:       strPtr(""),
			IsPublic:          boolPtr(false),
			TemplateID:        nil,
			EditingTemplateID: &template.ID,
			DocumentType:      template.DocumentType,
			Language:          templateLanguage(template),
			PaperWidthMm:      template.PaperWidthMM,
			PaperHeightMm:     template.PaperHeightMM,
			CreatedByID:       optUUIDPtr(userID),
			CustomSkills:      marshalJSONDefault(template.Skills, "[]"),
			Translations:      marshalJSONOrNil(template.Translations),
		})
		if err != nil {
			return err
		}
		draft := reportFromDB(created)
		draftID = draft.ID
		if err := replaceDraftContent(ctx, q, &draft, template); err != nil {
			return err
		}
		return q.UpdateTemplateSourceReportID(ctx, sqldb.UpdateTemplateSourceReportIDParams{
			ID:             template.ID,
			SourceReportID: optUUIDPtr(draft.ID),
		})
	}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível abrir o modelo no editor"})
	}
	return c.JSON(fiber.Map{"reportId": draftID})
}

type templateVersionListItem struct {
	ID          string    `json:"id"`
	Version     int       `json:"version"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Note        string    `json:"note"`
	PageCount   int       `json:"pageCount"`
	SkillCount  int       `json:"skillCount"`
	CreatedBy   string    `json:"createdBy"`
	CreatedAt   time.Time `json:"createdAt"`
	IsCurrent   bool      `json:"isCurrent"`
}

func ListTemplateVersionsHandler(c *fiber.Ctx) error {
	ctx := c.UserContext()
	template, _, err := loadOwnedTemplate(c, "ver o histórico de")
	if template == nil {
		return err
	}
	if err := ensureBaselineVersion(ctx, database.Queries, template); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível carregar o histórico"})
	}
	rows, err := database.Queries.ListTemplateVersions(ctx, template.ID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível carregar o histórico"})
	}
	versions := make([]models.TemplateVersion, len(rows))
	userIDs := make([]string, 0, len(rows))
	for i, row := range rows {
		versions[i] = templateVersionFromDB(row)
		if versions[i].CreatedByID != "" {
			userIDs = append(userIDs, versions[i].CreatedByID)
		}
	}
	usersByID := map[string]string{}
	if ids := uniqueNonEmpty(userIDs); len(ids) > 0 {
		if users, err := database.Queries.ListUsersByIDs(ctx, ids); err == nil {
			for _, u := range users {
				usersByID[u.ID] = u.Name
			}
		}
	}
	items := make([]templateVersionListItem, len(versions))
	for i, v := range versions {
		items[i] = templateVersionListItem{
			ID:          v.ID,
			Version:     v.Version,
			Title:       v.Title,
			Description: v.Description,
			Note:        v.Note,
			PageCount:   len(v.Pages),
			SkillCount:  len(v.Skills),
			CreatedBy:   usersByID[v.CreatedByID],
			CreatedAt:   v.CreatedAt,
			IsCurrent:   v.Version == template.Version,
		}
	}
	return c.JSON(items)
}

func loadTemplateVersion(c *fiber.Ctx, templateID string) (*models.TemplateVersion, error) {
	number, err := strconv.Atoi(c.Params("version"))
	if err != nil {
		return nil, c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Versão inválida"})
	}
	row, err := database.Queries.GetTemplateVersion(c.UserContext(), sqldb.GetTemplateVersionParams{
		TemplateID: templateID,
		Version:    int32(number),
	})
	if err != nil {
		return nil, c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Versão não encontrada"})
	}
	version := templateVersionFromDB(row)
	return &version, nil
}

func GetTemplateVersionHandler(c *fiber.Ctx) error {
	template, _, err := loadOwnedTemplate(c, "ver o histórico de")
	if template == nil {
		return err
	}
	version, err := loadTemplateVersion(c, template.ID)
	if version == nil {
		return err
	}
	return c.JSON(version)
}

// RestoreTemplateVersionHandler never rewrites history: the old content is
// published again as a new version. The private working document is updated
// too, so the editor shows the restored content.
func RestoreTemplateVersionHandler(c *fiber.Ctx) error {
	ctx := c.UserContext()
	template, userID, err := loadOwnedTemplate(c, "restaurar")
	if template == nil {
		return err
	}
	if err := ensureBaselineVersion(ctx, database.Queries, template); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível restaurar a versão"})
	}
	version, err := loadTemplateVersion(c, template.ID)
	if version == nil {
		return err
	}

	template.Title = version.Title
	template.Description = version.Description
	template.Pages = version.Pages
	template.Skills = version.Skills
	template.Translations = version.Translations
	template.DocumentType = version.DocumentType
	if lang := models.NormalizeLanguage(version.Language); lang != "" {
		template.Language = lang
	}
	template.PaperWidthMM = version.PaperWidthMM
	template.PaperHeightMM = version.PaperHeightMM
	template.SearchText = templateSearchText(template)

	if err := database.WithTx(ctx, func(q *sqldb.Queries) error {
		next, err := nextTemplateVersion(ctx, q, template.ID)
		if err != nil {
			return err
		}
		template.Version = next
		updated, err := q.UpdateTemplate(ctx, sqldb.UpdateTemplateParams{
			ID:             template.ID,
			Title:          template.Title,
			Description:    template.Description,
			SearchText:     template.SearchText,
			SourceReportID: optUUIDPtr(template.SourceReportID),
			Pages:          marshalJSONDefault(template.Pages, "[]"),
			Skills:         marshalJSONDefault(template.Skills, "[]"),
			Translations:   marshalJSONOrNil(template.Translations),
			DocumentType:   template.DocumentType,
			Language:       template.Language,
			PaperWidthMm:   template.PaperWidthMM,
			PaperHeightMm:  template.PaperHeightMM,
			Version:        int32(template.Version),
		})
		if err != nil {
			return err
		}
		*template = templateFromDB(updated)
		if err := insertTemplateVersion(ctx, q, newTemplateVersion(template, fmt.Sprintf("Restaurado da versão %d", version.Version), userID)); err != nil {
			return err
		}

		draft, err := findTemplateDraft(ctx, q, template.ID, userID)
		if err != nil {
			return nil // no working draft yet; it will be created from this version
		}
		return replaceDraftContent(ctx, q, draft, template)
	}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível restaurar a versão"})
	}
	if uRow, err := database.Queries.GetUserByID(ctx, template.CreatedByID); err == nil {
		template.CreatedBy = authorFromDB(uRow)
	}
	return c.JSON(template)
}

func DeleteTemplateHandler(c *fiber.Ctx) error {
	ctx := c.UserContext()
	template, _, err := loadOwnedTemplate(c, "excluir")
	if template == nil {
		return err
	}
	if err := database.WithTx(ctx, func(q *sqldb.Queries) error {
		if err := q.DeleteTemplateVersionsByTemplateID(ctx, template.ID); err != nil {
			return err
		}
		// The working draft stays with the author as an ordinary document.
		if err := q.ClearEditingTemplateID(ctx, optUUIDPtr(template.ID)); err != nil {
			return err
		}
		return q.DeleteTemplate(ctx, template.ID)
	}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível excluir o modelo"})
	}
	return c.SendStatus(fiber.StatusNoContent)
}
