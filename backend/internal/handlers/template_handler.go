package handlers

import (
	"fmt"
	"strings"

	"otornado-backend/internal/auth"
	"otornado-backend/internal/database"
	"otornado-backend/internal/models"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// GetTemplatesHandler exposes searchable community patterns. Search text is
// generated on creation from the document itself, including all page content.
func GetTemplatesHandler(c *fiber.Ctx) error {
	var templates []models.Template
	query := strings.TrimSpace(c.Query("q"))
	db := database.DB.Preload("CreatedBy").Order("created_at DESC")
	if query != "" {
		needle := "%" + strings.ToLower(query) + "%"
		db = db.Where("LOWER(title) LIKE ? OR LOWER(description) LIKE ? OR LOWER(search_text) LIKE ?", needle, needle, needle)
	}
	if err := db.Find(&templates).Error; err != nil {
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
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Boletim e título do modelo são obrigatórios"})
	}

	userID := auth.GetUserIDFromContext(c)
	var report models.Report
	if err := database.DB.Preload("Template").Preload("Pages", func(db *gorm.DB) *gorm.DB { return db.Order("page_order ASC") }).First(&report, "id = ?", req.ReportID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Boletim não encontrado"})
	}
	if report.CreatedByID != userID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Apenas o autor pode transformar este boletim em modelo"})
	}

	pages := make([]models.ReportPage, len(report.Pages))
	searchParts := []string{req.Title, req.Description, report.Title, report.Description, report.PublishText}
	for i, page := range report.Pages {
		// IDs and report ownership are deliberately omitted from the snapshot.
		pages[i] = models.ReportPage{Title: page.Title, SectionTitle: page.SectionTitle, SubSectionTitle: page.SubSectionTitle, Content: page.Content, PageOrder: page.PageOrder}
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

	template := models.Template{Title: req.Title, Description: strings.TrimSpace(req.Description), Skills: mergedSkills, SourceReportID: report.ID, CreatedByID: userID, Pages: pages, SearchText: strings.Join(searchParts, " "), DocumentType: report.DocumentType, PaperWidthMM: report.PaperWidthMM, PaperHeightMM: report.PaperHeightMM}
	if err := database.DB.Create(&template).Error; err != nil {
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
	// O boletim referencia o template (templateID). CustomSkills inicia vazio, sem duplicar as skills no banco!
	report := models.Report{Title: fmt.Sprintf("Cópia de %s", template.Title), Description: template.Description, CreatedByID: userID, TemplateID: &template.ID, DocumentType: template.DocumentType, PaperWidthMM: template.PaperWidthMM, PaperHeightMM: template.PaperHeightMM}
	if err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&report).Error; err != nil {
			return err
		}
		for i, page := range template.Pages {
			copy := models.ReportPage{ReportID: report.ID, Title: page.Title, SectionTitle: page.SectionTitle, SubSectionTitle: page.SubSectionTitle, Content: page.Content, PageOrder: i}
			if err := tx.Create(&copy).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível criar o boletim a partir do modelo"})
	}
	database.DB.Preload("Pages", func(db *gorm.DB) *gorm.DB { return db.Order("page_order ASC") }).First(&report, "id = ?", report.ID)
	return c.Status(fiber.StatusCreated).JSON(report)
}

func UpdateTemplateHandler(c *fiber.Ctx) error {
	userID := auth.GetUserIDFromContext(c)
	var template models.Template
	if err := database.DB.First(&template, "id = ?", c.Params("id")).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Modelo não encontrado"})
	}
	if template.CreatedByID != userID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Apenas o autor pode alterar este modelo"})
	}
	var req models.UpdateTemplateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Corpo da requisição inválido"})
	}
	if title := strings.TrimSpace(req.Title); title != "" {
		template.Title = title
	}
	template.Description = strings.TrimSpace(req.Description)
	template.Skills = req.Skills

	if req.ReportID != "" {
		var report models.Report
		if err := database.DB.Preload("Pages", func(db *gorm.DB) *gorm.DB { return db.Order("page_order ASC") }).First(&report, "id = ?", req.ReportID).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Texto final não encontrado"})
		}
		if report.CreatedByID != userID {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Você só pode usar os seus próprios textos finais"})
		}
		pages := make([]models.ReportPage, len(report.Pages))
		searchParts := []string{template.Title, template.Description, report.Title, report.Description, report.PublishText}
		for i, page := range report.Pages {
			pages[i] = models.ReportPage{Title: page.Title, SectionTitle: page.SectionTitle, SubSectionTitle: page.SubSectionTitle, Content: page.Content, PageOrder: page.PageOrder}
			searchParts = append(searchParts, page.Title, page.SectionTitle, page.SubSectionTitle, page.Content)
		}
		template.SourceReportID = report.ID
		template.Pages = pages
		template.DocumentType = report.DocumentType
		template.PaperWidthMM = report.PaperWidthMM
		template.PaperHeightMM = report.PaperHeightMM
		template.SearchText = strings.Join(searchParts, " ")
	}
	if err := database.DB.Save(&template).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível atualizar o modelo"})
	}
	database.DB.Preload("CreatedBy").First(&template, "id = ?", template.ID)
	return c.JSON(template)
}

func DeleteTemplateHandler(c *fiber.Ctx) error {
	userID := auth.GetUserIDFromContext(c)
	var template models.Template
	if err := database.DB.First(&template, "id = ?", c.Params("id")).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Modelo não encontrado"})
	}
	if template.CreatedByID != userID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Apenas o autor pode excluir este modelo"})
	}
	if err := database.DB.Delete(&template).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Não foi possível excluir o modelo"})
	}
	return c.SendStatus(fiber.StatusNoContent)
}
