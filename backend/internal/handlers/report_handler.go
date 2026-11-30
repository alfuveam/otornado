package handlers

import (
	"context"
	"otornado-backend/internal/auth"
	"otornado-backend/internal/database"
	"otornado-backend/internal/models"
	"otornado-backend/internal/services/ai"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func GenerateReportHandler(c *fiber.Ctx) error {
	var req models.GenerateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	var provider ai.Provider

	switch req.Provider {
	case "gemini":
		provider = ai.NewGeminiProvider()
	case "openai":
		provider = ai.NewOpenAIProvider()
	case "anthropic":
		provider = ai.NewAnthropicProvider()
	default:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Unsupported provider"})
	}

	text := req.Text
	if instruction := models.LanguageInstruction(req.Language); instruction != "" {
		text = instruction + "\n\n" + text
	}
	resp, err := provider.GenerateReport(context.Background(), req.APIKey, req.Model, text, req.Image)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}

func SaveReportHandler(c *fiber.Ctx) error {
	var req models.Report
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Set author from context
	userID := auth.GetUserIDFromContext(c)
	req.CreatedByID = userID
	// O editor manda templateId: "" para documento sem modelo; "" não é uuid válido.
	if req.TemplateID != nil && *req.TemplateID == "" {
		req.TemplateID = nil
	}
	req.EditingTemplateID = nil // só o servidor cria rascunhos de modelo
	if req.DocumentType == "" {
		req.DocumentType = "boletim"
	}
	if req.Language = models.NormalizeLanguage(req.Language); req.Language == "" {
		req.Language = models.DefaultLanguage
	}
	models.PageLanguages(req.Pages, req.Language)
	req.Translations = req.Translations.Clean()
	if req.PaperWidthMM == 0 {
		req.PaperWidthMM = 210
	}
	if req.PaperHeightMM == 0 {
		req.PaperHeightMM = 297
	}
	if req.PaperWidthMM < 50 || req.PaperWidthMM > 1000 || req.PaperHeightMM < 50 || req.PaperHeightMM > 1000 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "As dimensões devem estar entre 50 e 1000 mm"})
	}

	if err := database.DB.Create(&req).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to save report"})
	}

	return c.JSON(req)
}

// searchReports filtra boletins pelo termo em título, descrição, texto de
// publicação, nome do autor e conteúdo das páginas (sem as tags HTML).
func searchReports(db *gorm.DB, query string) *gorm.DB {
	query = strings.TrimSpace(query)
	if query == "" {
		return db
	}
	escaper := strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`)
	needle := "%" + strings.ToLower(escaper.Replace(query)) + "%"
	return db.Where(`(
		LOWER(reports.title) LIKE @q OR LOWER(reports.description) LIKE @q OR LOWER(reports.publish_text) LIKE @q
		OR EXISTS (SELECT 1 FROM users author WHERE author.id = reports.created_by_id AND LOWER(author.name) LIKE @q)
		OR EXISTS (SELECT 1 FROM report_pages rp WHERE rp.report_id = reports.id AND (
			LOWER(rp.title) LIKE @q OR LOWER(rp.section_title) LIKE @q OR LOWER(rp.sub_section_title) LIKE @q
			OR LOWER(regexp_replace(rp.content, '<[^>]*>', ' ', 'g')) LIKE @q))
	)`, map[string]interface{}{"q": needle})
}

func GetPublicReportsHandler(c *fiber.Ctx) error {
	var reports []models.Report
	if err := searchReports(database.DB, c.Query("q")).
		Preload("CreatedBy").
		Preload("Pages", func(db *gorm.DB) *gorm.DB {
			return db.Order("page_order ASC")
		}).
		Joins("LEFT JOIN users ON users.id = reports.created_by_id").
		Where("reports.is_public = ? AND reports.is_blocked = ? AND (users.is_blocked = ? OR users.hide_pdfs_when_blocked = ?)", true, false, false, false).
		Order("reports.created_at desc").
		Find(&reports).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch reports"})
	}

	return c.JSON(reports)
}

func GetReportByIDHandler(c *fiber.Ctx) error {
	reportID := c.Params("id")
	if reportID == "me" || reportID == "public" {
		return c.Next()
	}
	var report models.Report
	if err := database.DB.Preload("CreatedBy").Preload("Template").Preload("Pages", func(db *gorm.DB) *gorm.DB {
		return db.Order("page_order ASC")
	}).First(&report, "id = ?", reportID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Report not found"})
	}

	if report.IsBlocked {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Este relatório foi bloqueado pela moderação."})
	}
	if report.CreatedBy.IsBlocked && report.CreatedBy.HidePDFsWhenBlocked {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Os relatórios deste autor não estão disponíveis."})
	}

	if !report.IsPublic && !canViewPrivateReport(auth.GetOptionalUserID(c), &report) {
		// 404 para não confirmar que o id existe.
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Report not found"})
	}

	return c.JSON(report)
}

// canViewPrivateReport: autor, editores e moderação.
func canViewPrivateReport(userID string, report *models.Report) bool {
	if userID == "" {
		return false
	}
	if report.CreatedByID == userID {
		return true
	}

	var user models.User
	if err := database.DB.First(&user, "id = ?", userID).Error; err != nil || user.IsBlocked {
		return false
	}
	if user.Role == models.RoleAdmin || user.Role == models.RoleCommunityManager {
		return true
	}

	var count int64
	database.DB.Table("report_editors").Where("report_id = ? AND user_id = ?", report.ID, userID).Count(&count)
	return count > 0
}

func GetMyReportsHandler(c *fiber.Ctx) error {
	userID := auth.GetUserIDFromContext(c)

	var reports []models.Report

	// Fetch reports created by user OR where user is in editors
	// GORM raw query for many2many lookup
	if err := database.DB.Preload("CreatedBy").Preload("Template").Preload("Pages", func(db *gorm.DB) *gorm.DB {
		return db.Order("page_order ASC")
	}).
		Joins("LEFT JOIN report_editors re ON re.report_id = reports.id").
		Where("reports.created_by_id = ? OR re.user_id = ?", userID, userID).
		Group("reports.id").
		Order("reports.created_at desc").
		Find(&reports).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch reports"})
	}

	// A source document is a model; TemplateID only identifies a copy's origin.
	reportIDs := make([]string, len(reports))
	for i, report := range reports {
		reportIDs[i] = report.ID
	}
	type sourceTemplate struct {
		ID             string    `json:"id"`
		Title          string    `json:"title"`
		Version        int       `json:"version"`
		UpdatedAt      time.Time `json:"updatedAt"`
		SourceReportID string    `json:"-"`
	}
	var sources []sourceTemplate
	if len(reportIDs) > 0 {
		if err := database.DB.Model(&models.Template{}).Select("id, title, version, updated_at, source_report_id").
			Where("source_report_id IN ?", reportIDs).Order("updated_at DESC").Scan(&sources).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch report types"})
		}
	}
	// When several models share one source, the most recently updated wins.
	modelSources := make(map[string]*sourceTemplate, len(sources))
	for i := range sources {
		if _, ok := modelSources[sources[i].SourceReportID]; !ok {
			modelSources[sources[i].SourceReportID] = &sources[i]
		}
	}
	type reportListItem struct {
		models.Report
		IsTemplate     bool            `json:"isTemplate"`
		SourceTemplate *sourceTemplate `json:"sourceTemplate"`
	}
	items := make([]reportListItem, len(reports))
	for i, report := range reports {
		src := modelSources[report.ID]
		items[i] = reportListItem{Report: report, IsTemplate: src != nil, SourceTemplate: src}
	}
	return c.JSON(items)
}

func UpdateReportHandler(c *fiber.Ctx) error {
	userID := auth.GetUserIDFromContext(c)
	reportID := c.Params("id")

	var report models.Report
	if err := database.DB.First(&report, "id = ?", reportID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Report not found"})
	}

	// Check if user is the creator (or editor)
	if report.CreatedByID != userID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Not allowed to edit this report"})
	}

	var req models.Report
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Update fields
	if req.Title != "" {
		report.Title = req.Title
	}
	if req.Description != "" {
		report.Description = req.Description
	}
	if req.PublishText != "" {
		report.PublishText = req.PublishText
	}
	// isPublic is boolean, we should just update it as parsed
	report.IsPublic = req.IsPublic
	if req.DocumentType != "" {
		report.DocumentType = req.DocumentType
	}
	if lang := models.NormalizeLanguage(req.Language); lang != "" {
		report.Language = lang
	}
	if req.PaperWidthMM >= 50 && req.PaperWidthMM <= 1000 {
		report.PaperWidthMM = req.PaperWidthMM
	}
	if req.PaperHeightMM >= 50 && req.PaperHeightMM <= 1000 {
		report.PaperHeightMM = req.PaperHeightMM
	}
	if req.CustomSkills != nil {
		report.CustomSkills = req.CustomSkills
	}
	if req.Translations != nil {
		report.Translations = req.Translations.Clean()
	}

	if err := database.DB.Save(&report).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update report"})
	}

	// Update Pages if provided
	if req.Pages != nil {
		var keepIDs []string
		for _, p := range req.Pages {
			if p.ID != "" {
				keepIDs = append(keepIDs, p.ID)
			}
		}

		if len(keepIDs) > 0 {
			database.DB.Where("report_id = ? AND id NOT IN ?", report.ID, keepIDs).Delete(&models.ReportPage{})
		} else {
			database.DB.Where("report_id = ?", report.ID).Delete(&models.ReportPage{})
		}

		models.PageLanguages(req.Pages, report.Language)
		for i := range req.Pages {
			req.Pages[i].ReportID = report.ID
			req.Pages[i].PageOrder = i
			if req.Pages[i].ID == "" {
				database.DB.Create(&req.Pages[i])
			} else {
				database.DB.Save(&req.Pages[i])
			}
		}
	}

	// Reload the report with pages so the response includes generated UUIDs
	database.DB.Preload("Pages", func(db *gorm.DB) *gorm.DB {
		return db.Order("page_order ASC")
	}).First(&report, "id = ?", report.ID)

	return c.JSON(report)
}

func DeleteReportHandler(c *fiber.Ctx) error {
	userID := auth.GetUserIDFromContext(c)
	reportID := c.Params("id")

	var report models.Report
	if err := database.DB.First(&report, "id = ?", reportID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Report not found"})
	}

	if report.CreatedByID != userID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Not allowed to delete this report"})
	}

	if err := database.DB.Delete(&report).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete report"})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
