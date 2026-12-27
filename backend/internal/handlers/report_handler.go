package handlers

import (
	"context"
	"strings"
	"time"

	"otornado-backend/internal/auth"
	"otornado-backend/internal/database"
	sqldb "otornado-backend/internal/db"
	"otornado-backend/internal/models"
	"otornado-backend/internal/services/ai"

	"github.com/gofiber/fiber/v2"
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

	ctx := c.UserContext()
	var saved models.Report
	if err := database.WithTx(ctx, func(q *sqldb.Queries) error {
		created, err := q.CreateReport(ctx, sqldb.CreateReportParams{
			Title:             req.Title,
			Description:       strPtr(req.Description),
			PublishText:       strPtr(req.PublishText),
			IsPublic:          boolPtr(req.IsPublic),
			TemplateID:        req.TemplateID,
			EditingTemplateID: nil,
			DocumentType:      req.DocumentType,
			Language:          req.Language,
			PaperWidthMm:      req.PaperWidthMM,
			PaperHeightMm:     req.PaperHeightMM,
			CreatedByID:       optUUIDPtr(req.CreatedByID),
			CustomSkills:      marshalJSONDefault(req.CustomSkills, "[]"),
			Translations:      marshalJSONOrNil(req.Translations),
		})
		if err != nil {
			return err
		}
		saved = reportFromDB(created)
		saved.Pages = make([]models.ReportPage, 0, len(req.Pages))
		for i, page := range req.Pages {
			order := page.PageOrder
			if order == 0 && i > 0 {
				order = i
			}
			pRow, err := q.CreateReportPage(ctx, sqldb.CreateReportPageParams{
				ReportID:        saved.ID,
				Title:           page.Title,
				SectionTitle:    page.SectionTitle,
				SubSectionTitle: page.SubSectionTitle,
				Language:        page.Language,
				Content:         page.Content,
				PageOrder:       int32(order),
			})
			if err != nil {
				return err
			}
			saved.Pages = append(saved.Pages, reportPageFromDB(pRow))
		}
		return nil
	}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to save report"})
	}

	return c.JSON(saved)
}

// buildSearchNeedle escapa curingas LIKE para a busca em boletins.
func buildSearchNeedle(query string) *string {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil
	}
	escaper := strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`)
	needle := "%" + strings.ToLower(escaper.Replace(query)) + "%"
	return &needle
}

func GetPublicReportsHandler(c *fiber.Ctx) error {
	ctx := c.UserContext()
	rows, err := database.Queries.ListPublicReports(ctx, buildSearchNeedle(c.Query("q")))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch reports"})
	}
	reports := make([]models.Report, len(rows))
	for i, row := range rows {
		reports[i] = reportFromDB(row)
	}
	if err := hydrateReports(ctx, reports, false); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch reports"})
	}

	return c.JSON(reports)
}

func GetReportByIDHandler(c *fiber.Ctx) error {
	reportID := c.Params("id")
	if reportID == "me" || reportID == "public" {
		return c.Next()
	}
	ctx := c.UserContext()
	row, err := database.Queries.GetReportByID(ctx, reportID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Report not found"})
	}
	reports := []models.Report{reportFromDB(row)}
	if err := hydrateReports(ctx, reports, true); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch report"})
	}
	report := reports[0]

	if report.IsBlocked {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Este relatório foi bloqueado pela moderação."})
	}
	if report.CreatedBy.IsBlocked && report.CreatedBy.HidePDFsWhenBlocked {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Os relatórios deste autor não estão disponíveis."})
	}

	if !report.IsPublic && !canViewPrivateReport(ctx, auth.GetOptionalUserID(c), &report) {
		// 404 para não confirmar que o id existe.
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Report not found"})
	}

	return c.JSON(report)
}

// canViewPrivateReport: autor, editores e quem lê os relatórios na administração.
func canViewPrivateReport(ctx context.Context, userID string, report *models.Report) bool {
	if userID == "" {
		return false
	}
	if report.CreatedByID == userID {
		return true
	}

	uRow, err := database.Queries.GetUserByID(ctx, userID)
	if err != nil {
		return false
	}
	user := userFromDB(uRow)
	if user.IsBlocked {
		return false
	}
	if ok, err := hasAccess(ctx, database.Queries, userID, areaReports, canRead); err == nil && ok {
		return true
	}

	count, err := database.Queries.IsReportEditor(ctx, sqldb.IsReportEditorParams{
		ReportID: report.ID,
		UserID:   userID,
	})
	return err == nil && count > 0
}

func GetMyReportsHandler(c *fiber.Ctx) error {
	ctx := c.UserContext()
	userID := auth.GetUserIDFromContext(c)

	rows, err := database.Queries.ListMyReports(ctx, optUUIDPtr(userID))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch reports"})
	}
	reports := make([]models.Report, len(rows))
	for i, row := range rows {
		reports[i] = reportFromDB(row)
	}
	if err := hydrateReports(ctx, reports, true); err != nil {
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
		srcRows, err := database.Queries.ListSourceTemplatesByReportIDs(ctx, reportIDs)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch report types"})
		}
		sources = make([]sourceTemplate, len(srcRows))
		for i, s := range srcRows {
			sources[i] = sourceTemplate{
				ID:             s.ID,
				Title:          s.Title,
				Version:        int(s.Version),
				UpdatedAt:      timeVal(s.UpdatedAt),
				SourceReportID: strVal(s.SourceReportID),
			}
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
	ctx := c.UserContext()
	userID := auth.GetUserIDFromContext(c)
	reportID := c.Params("id")

	row, err := database.Queries.GetReportByID(ctx, reportID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Report not found"})
	}
	report := reportFromDB(row)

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

	if err := database.WithTx(ctx, func(q *sqldb.Queries) error {
		updated, err := q.UpdateReport(ctx, sqldb.UpdateReportParams{
			ID:            report.ID,
			Title:         report.Title,
			Description:   strPtr(report.Description),
			PublishText:   strPtr(report.PublishText),
			IsPublic:      boolPtr(report.IsPublic),
			DocumentType:  report.DocumentType,
			Language:      report.Language,
			PaperWidthMm:  report.PaperWidthMM,
			PaperHeightMm: report.PaperHeightMM,
			CustomSkills:  marshalJSONDefault(report.CustomSkills, "[]"),
			Translations:  marshalJSONOrNil(report.Translations),
		})
		if err != nil {
			return err
		}
		report = reportFromDB(updated)

		// Update Pages if provided
		if req.Pages != nil {
			var keepIDs []string
			for _, p := range req.Pages {
				if p.ID != "" {
					keepIDs = append(keepIDs, p.ID)
				}
			}

			if len(keepIDs) > 0 {
				if err := q.DeleteReportPagesNotIn(ctx, sqldb.DeleteReportPagesNotInParams{
					ReportID: report.ID,
					Column2:  keepIDs,
				}); err != nil {
					return err
				}
			} else {
				if err := q.DeleteReportPagesByReportID(ctx, report.ID); err != nil {
					return err
				}
			}

			models.PageLanguages(req.Pages, report.Language)
			for i := range req.Pages {
				req.Pages[i].ReportID = report.ID
				req.Pages[i].PageOrder = i
				if req.Pages[i].ID == "" {
					if _, err := q.CreateReportPage(ctx, sqldb.CreateReportPageParams{
						ReportID:        report.ID,
						Title:           req.Pages[i].Title,
						SectionTitle:    req.Pages[i].SectionTitle,
						SubSectionTitle: req.Pages[i].SubSectionTitle,
						Language:        req.Pages[i].Language,
						Content:         req.Pages[i].Content,
						PageOrder:       int32(i),
					}); err != nil {
						return err
					}
				} else {
					if _, err := q.UpsertReportPage(ctx, sqldb.UpsertReportPageParams{
						ID:              req.Pages[i].ID,
						ReportID:        report.ID,
						Title:           req.Pages[i].Title,
						SectionTitle:    req.Pages[i].SectionTitle,
						SubSectionTitle: req.Pages[i].SubSectionTitle,
						Language:        req.Pages[i].Language,
						Content:         req.Pages[i].Content,
						PageOrder:       int32(i),
					}); err != nil {
						return err
					}
				}
			}
		}
		return nil
	}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update report"})
	}

	// Reload pages so the response includes generated UUIDs
	pageRows, err := database.Queries.ListReportPagesByReportID(ctx, report.ID)
	if err == nil {
		report.Pages = make([]models.ReportPage, len(pageRows))
		for i, p := range pageRows {
			report.Pages[i] = reportPageFromDB(p)
		}
	}

	return c.JSON(report)
}

func DeleteReportHandler(c *fiber.Ctx) error {
	ctx := c.UserContext()
	userID := auth.GetUserIDFromContext(c)
	reportID := c.Params("id")

	row, err := database.Queries.GetReportByID(ctx, reportID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Report not found"})
	}

	if strVal(row.CreatedByID) != userID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Not allowed to delete this report"})
	}

	if err := database.Queries.DeleteReport(ctx, reportID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete report"})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
