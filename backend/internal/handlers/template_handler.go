package handlers

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"otornado-backend/internal/auth"
	"otornado-backend/internal/database"
	"otornado-backend/internal/models"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// GetTemplatesHandler exposes searchable community patterns. Search text is
// generated on creation from the document itself, including all page content.
// ?language=pt-BR|en|es limits the list to models written in that language.
func GetTemplatesHandler(c *fiber.Ctx) error {
	var templates []models.Template
	query := strings.TrimSpace(c.Query("q"))
	db := database.DB.Preload("CreatedBy").Order("created_at DESC")
	if raw := strings.TrimSpace(c.Query("language")); raw != "" {
		lang := models.NormalizeLanguage(raw)
		if lang == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Idioma inválido"})
		}
		// A model matches when it has a version in that language.
		db = db.Where("language = ? OR pages @> ?::jsonb", lang, fmt.Sprintf(`[{"language":%q}]`, lang))
	}
	if query != "" {
		needle := "%" + strings.ToLower(query) + "%"
		db = db.Where("LOWER(title) LIKE ? OR LOWER(description) LIKE ? OR LOWER(search_text) LIKE ?", needle, needle, needle)
	}
	if err := db.Find(&templates).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível buscar os modelos"})
	}
	for i := range templates {
		models.PageLanguages(templates[i].Pages, templateLanguage(&templates[i]))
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

	userID := auth.GetUserIDFromContext(c)
	var report models.Report
	if err := database.DB.Preload("Template").Preload("Pages", func(db *gorm.DB) *gorm.DB { return db.Order("page_order ASC") }).First(&report, "id = ?", req.ReportID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Relatório não encontrado"})
	}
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

	template := models.Template{Title: req.Title, Description: strings.TrimSpace(req.Description), Skills: mergedSkills, Translations: translations, SourceReportID: report.ID, CreatedByID: userID, Pages: pages, SearchText: strings.Join(searchParts, " "), DocumentType: report.DocumentType, Language: language, PaperWidthMM: report.PaperWidthMM, PaperHeightMM: report.PaperHeightMM, Version: 1}
	if err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&template).Error; err != nil {
			return err
		}
		return tx.Create(newTemplateVersion(&template, "Versão inicial", userID)).Error
	}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível salvar o modelo"})
	}
	database.DB.Preload("CreatedBy").First(&template, "id = ?", template.ID)
	return c.Status(fiber.StatusCreated).JSON(template)
}

// UseTemplateHandler creates an independent draft from the pattern.
func UseTemplateHandler(c *fiber.Ctx) error {
	var template models.Template
	if err := database.DB.First(&template, "id = ?", c.Params("id")).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Modelo não encontrado"})
	}
	if len(template.Pages) == 0 {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": "Este modelo não possui páginas"})
	}

	userID := auth.GetUserIDFromContext(c)
	models.PageLanguages(template.Pages, templateLanguage(&template))
	// O boletim referencia o template (templateID). CustomSkills inicia vazio, sem duplicar as skills no banco!
	report := models.Report{Title: fmt.Sprintf("Cópia de %s", template.Title), Description: template.Description, CreatedByID: userID, TemplateID: &template.ID, DocumentType: template.DocumentType, Language: templateLanguage(&template), Translations: template.Translations, PaperWidthMM: template.PaperWidthMM, PaperHeightMM: template.PaperHeightMM}
	if err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&report).Error; err != nil {
			return err
		}
		for i, page := range template.Pages {
			copy := models.ReportPage{ReportID: report.ID, Title: page.Title, SectionTitle: page.SectionTitle, SubSectionTitle: page.SubSectionTitle, Content: page.Content, PageOrder: i, Language: page.Language}
			if err := tx.Create(&copy).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível criar o relatório a partir do modelo"})
	}
	database.DB.Preload("Pages", func(db *gorm.DB) *gorm.DB { return db.Order("page_order ASC") }).First(&report, "id = ?", report.ID)
	return c.Status(fiber.StatusCreated).JSON(report)
}

// loadOwnedTemplate fetches the template in :id and checks that the current
// user is its author. On failure it has already written the HTTP response.
func loadOwnedTemplate(c *fiber.Ctx, action string) (*models.Template, string, error) {
	userID := auth.GetUserIDFromContext(c)
	var template models.Template
	if err := database.DB.First(&template, "id = ?", c.Params("id")).Error; err != nil {
		return nil, userID, c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Modelo não encontrado"})
	}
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
	}
}

// ensureBaselineVersion stores the current state as a version when the
// template has no history yet (templates created before versioning existed).
func ensureBaselineVersion(tx *gorm.DB, t *models.Template) error {
	var count int64
	if err := tx.Model(&models.TemplateVersion{}).Where("template_id = ?", t.ID).Count(&count).Error; err != nil {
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
	return tx.Create(v).Error
}

func nextTemplateVersion(tx *gorm.DB, templateID string) (int, error) {
	var max int
	err := tx.Model(&models.TemplateVersion{}).Where("template_id = ?", templateID).Select("COALESCE(MAX(version), 0)").Scan(&max).Error
	return max + 1, err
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
		var report models.Report
		if err := database.DB.Preload("Pages", func(db *gorm.DB) *gorm.DB { return db.Order("page_order ASC") }).First(&report, "id = ?", req.ReportID).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Texto final não encontrado"})
		}
		if report.CreatedByID != userID {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Você só pode usar os seus próprios textos finais"})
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
	if err := database.DB.Transaction(func(tx *gorm.DB) error {
		if changed {
			if err := ensureBaselineVersion(tx, &baseline); err != nil {
				return err
			}
			next, err := nextTemplateVersion(tx, template.ID)
			if err != nil {
				return err
			}
			template.Version = next
		}
		if err := tx.Save(template).Error; err != nil {
			return err
		}
		if changed {
			return tx.Create(newTemplateVersion(template, req.Note, userID)).Error
		}
		return nil
	}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível atualizar o modelo"})
	}
	database.DB.Preload("CreatedBy").First(template, "id = ?", template.ID)
	return c.JSON(fiber.Map{"template": template, "changed": changed})
}

// GetTemplateHandler returns a single model.
func GetTemplateHandler(c *fiber.Ctx) error {
	var template models.Template
	if err := database.DB.Preload("CreatedBy").First(&template, "id = ?", c.Params("id")).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Modelo não encontrado"})
	}
	models.PageLanguages(template.Pages, templateLanguage(&template))
	return c.JSON(template)
}

func findTemplateDraft(tx *gorm.DB, templateID, userID string) (*models.Report, error) {
	var draft models.Report
	err := tx.Where("editing_template_id = ? AND created_by_id = ?", templateID, userID).Order("updated_at DESC").First(&draft).Error
	if err != nil {
		return nil, err
	}
	return &draft, nil
}

// replaceDraftContent overwrites the working draft with the model's state.
func replaceDraftContent(tx *gorm.DB, draft *models.Report, t *models.Template) error {
	if err := tx.Where("report_id = ?", draft.ID).Delete(&models.ReportPage{}).Error; err != nil {
		return err
	}
	models.PageLanguages(t.Pages, templateLanguage(t))
	for i, page := range t.Pages {
		copy := models.ReportPage{ReportID: draft.ID, Title: page.Title, SectionTitle: page.SectionTitle, SubSectionTitle: page.SubSectionTitle, Content: page.Content, PageOrder: i, Language: page.Language}
		if err := tx.Create(&copy).Error; err != nil {
			return err
		}
	}
	draft.Title, draft.Description, draft.CustomSkills = t.Title, t.Description, t.Skills
	draft.DocumentType, draft.PaperWidthMM, draft.PaperHeightMM = t.DocumentType, t.PaperWidthMM, t.PaperHeightMM
	draft.Language = templateLanguage(t)
	draft.Translations = t.Translations
	return tx.Save(draft).Error
}

// EditTemplateHandler returns the private working draft the author edits in
// the full editor (creating it from the published version on first use).
// Changes only reach the community when the author publishes a new version,
// and a published bulletin is never used as the draft.
func EditTemplateHandler(c *fiber.Ctx) error {
	template, userID, err := loadOwnedTemplate(c, "editar")
	if template == nil {
		return err
	}
	if draft, err := findTemplateDraft(database.DB, template.ID, userID); err == nil {
		return c.JSON(fiber.Map{"reportId": draft.ID})
	}

	draft := models.Report{CreatedByID: userID, EditingTemplateID: &template.ID}
	if err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&draft).Error; err != nil {
			return err
		}
		if err := replaceDraftContent(tx, &draft, template); err != nil {
			return err
		}
		return tx.Model(template).Update("source_report_id", draft.ID).Error
	}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível abrir o modelo no editor"})
	}
	return c.JSON(fiber.Map{"reportId": draft.ID})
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
	template, _, err := loadOwnedTemplate(c, "ver o histórico de")
	if template == nil {
		return err
	}
	if err := ensureBaselineVersion(database.DB, template); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível carregar o histórico"})
	}
	var versions []models.TemplateVersion
	if err := database.DB.Preload("CreatedBy").Where("template_id = ?", template.ID).Order("version DESC").Find(&versions).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível carregar o histórico"})
	}
	items := make([]templateVersionListItem, len(versions))
	for i, v := range versions {
		items[i] = templateVersionListItem{ID: v.ID, Version: v.Version, Title: v.Title, Description: v.Description, Note: v.Note, PageCount: len(v.Pages), SkillCount: len(v.Skills), CreatedBy: v.CreatedBy.Name, CreatedAt: v.CreatedAt, IsCurrent: v.Version == template.Version}
	}
	return c.JSON(items)
}

func loadTemplateVersion(c *fiber.Ctx, templateID string) (*models.TemplateVersion, error) {
	number, err := strconv.Atoi(c.Params("version"))
	if err != nil {
		return nil, c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Versão inválida"})
	}
	var version models.TemplateVersion
	if err := database.DB.Where("template_id = ? AND version = ?", templateID, number).First(&version).Error; err != nil {
		return nil, c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Versão não encontrada"})
	}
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
	template, userID, err := loadOwnedTemplate(c, "restaurar")
	if template == nil {
		return err
	}
	if err := ensureBaselineVersion(database.DB, template); err != nil {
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

	if err := database.DB.Transaction(func(tx *gorm.DB) error {
		next, err := nextTemplateVersion(tx, template.ID)
		if err != nil {
			return err
		}
		template.Version = next
		if err := tx.Save(template).Error; err != nil {
			return err
		}
		if err := tx.Create(newTemplateVersion(template, fmt.Sprintf("Restaurado da versão %d", version.Version), userID)).Error; err != nil {
			return err
		}

		draft, err := findTemplateDraft(tx, template.ID, userID)
		if err != nil {
			return nil // no working draft yet; it will be created from this version
		}
		return replaceDraftContent(tx, draft, template)
	}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível restaurar a versão"})
	}
	database.DB.Preload("CreatedBy").First(template, "id = ?", template.ID)
	return c.JSON(template)
}

func DeleteTemplateHandler(c *fiber.Ctx) error {
	template, _, err := loadOwnedTemplate(c, "excluir")
	if template == nil {
		return err
	}
	if err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("template_id = ?", template.ID).Delete(&models.TemplateVersion{}).Error; err != nil {
			return err
		}
		// The working draft stays with the author as an ordinary document.
		if err := tx.Model(&models.Report{}).Where("editing_template_id = ?", template.ID).Update("editing_template_id", nil).Error; err != nil {
			return err
		}
		return tx.Delete(template).Error
	}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível excluir o modelo"})
	}
	return c.SendStatus(fiber.StatusNoContent)
}
