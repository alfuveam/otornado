package handlers

import (
	"otornado-backend/internal/database"
	"otornado-backend/internal/models"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// Request payloads
type UpdateRoleRequest struct {
	Role int `json:"role"`
}

type BlockUserRequest struct {
	IsBlocked bool   `json:"isBlocked"`
	HidePDFs  bool   `json:"hidePdfs"`
	Reason    string `json:"reason"`
}

type BlockReportRequest struct {
	IsBlocked bool   `json:"isBlocked"`
	Reason    string `json:"reason"`
}

// GetAdminUsersHandler returns all registered users for moderation
func GetAdminUsersHandler(c *fiber.Ctx) error {
	var users []models.User
	if err := database.DB.Order("created_at DESC").Find(&users).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao buscar usuários"})
	}
	return c.JSON(users)
}

// UpdateUserRoleHandler allows Admins to change user roles (1: user, 2: community_manager, 3: admin)
func UpdateUserRoleHandler(c *fiber.Ctx) error {
	targetUserID := c.Params("id")

	var req UpdateRoleRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Corpo da requisição inválido"})
	}

	if req.Role != models.RoleUser && req.Role != models.RoleCommunityManager && req.Role != models.RoleAdmin {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Role inválida. Opções numéricas: 1 (Usuário), 2 (Community Manager), 3 (Admin)"})
	}

	var user models.User
	if err := database.DB.First(&user, "id = ?", targetUserID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Usuário não encontrado"})
	}

	user.Role = req.Role
	if err := database.DB.Save(&user).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao atualizar permissão do usuário"})
	}

	return c.JSON(user)
}

// BlockUserHandler handles blocking and unblocking users with PDF display options
func BlockUserHandler(c *fiber.Ctx) error {
	targetUserID := c.Params("id")

	var req BlockUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Corpo da requisição inválido"})
	}

	var user models.User
	if err := database.DB.First(&user, "id = ?", targetUserID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Usuário não encontrado"})
	}

	user.IsBlocked = req.IsBlocked
	user.HidePDFsWhenBlocked = req.HidePDFs
	user.BlockReason = req.Reason

	if err := database.DB.Save(&user).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao atualizar status do usuário"})
	}

	return c.JSON(user)
}

// GetAdminReportsHandler returns all reports (public, private, blocked) for administration
func GetAdminReportsHandler(c *fiber.Ctx) error {
	var reports []models.Report
	if err := database.DB.Preload("CreatedBy").Preload("Pages", func(db *gorm.DB) *gorm.DB {
		return db.Order("page_order ASC")
	}).Order("created_at DESC").Find(&reports).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao buscar relatórios"})
	}
	return c.JSON(reports)
}

// BlockReportHandler blocks or unblocks a specific report/PDF
func BlockReportHandler(c *fiber.Ctx) error {
	reportID := c.Params("id")

	var req BlockReportRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Corpo da requisição inválido"})
	}

	var report models.Report
	if err := database.DB.First(&report, "id = ?", reportID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Relatório não encontrado"})
	}

	report.IsBlocked = req.IsBlocked
	report.BlockReason = req.Reason

	if err := database.DB.Save(&report).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao atualizar status do relatório"})
	}

	return c.JSON(report)
}
