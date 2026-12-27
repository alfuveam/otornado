package handlers

import (
	"context"
	"errors"

	"otornado-backend/internal/database"
	sqldb "otornado-backend/internal/db"
	"otornado-backend/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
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
	rows, err := database.Queries.ListUsers(c.UserContext())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao buscar usuários"})
	}
	users := make([]models.User, len(rows))
	for i, row := range rows {
		users[i] = userFromDB(row)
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

	updated, err := database.Queries.UpdateUserRole(c.UserContext(), sqldb.UpdateUserRoleParams{
		ID:   targetUserID,
		Role: int32Ptr(req.Role),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Usuário não encontrado"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao atualizar permissão do usuário"})
	}

	return c.JSON(userFromDB(updated))
}

// BlockUserHandler handles blocking and unblocking users with PDF display options
func BlockUserHandler(c *fiber.Ctx) error {
	targetUserID := c.Params("id")

	var req BlockUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Corpo da requisição inválido"})
	}

	updated, err := database.Queries.UpdateUserBlockStatus(c.UserContext(), sqldb.UpdateUserBlockStatusParams{
		ID:                  targetUserID,
		IsBlocked:           boolPtr(req.IsBlocked),
		HidePdfsWhenBlocked: boolPtr(req.HidePDFs),
		BlockReason:         strPtr(req.Reason),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Usuário não encontrado"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao atualizar status do usuário"})
	}

	return c.JSON(userFromDB(updated))
}

// GetAdminReportsHandler returns all reports (public, private, blocked) for administration
func GetAdminReportsHandler(c *fiber.Ctx) error {
	ctx := c.UserContext()
	rows, err := database.Queries.ListAdminReports(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao buscar relatórios"})
	}
	reports := make([]models.Report, len(rows))
	for i, row := range rows {
		reports[i] = reportFromDB(row)
	}
	if err := hydrateReports(ctx, reports, false); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao buscar relatórios"})
	}
	if err := fillAuthorEmails(ctx, reports); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao buscar relatórios"})
	}
	return c.JSON(reports)
}

// fillAuthorEmails põe o e-mail do autor em cada relatório. Só a administração recebe esse dado.
func fillAuthorEmails(ctx context.Context, reports []models.Report) error {
	ids := make([]string, 0, len(reports))
	for _, r := range reports {
		ids = append(ids, r.CreatedByID)
	}
	ids = uniqueNonEmpty(ids)
	if len(ids) == 0 {
		return nil
	}
	users, err := database.Queries.ListUsersByIDs(ctx, ids)
	if err != nil {
		return err
	}
	emails := make(map[string]string, len(users))
	for _, u := range users {
		emails[u.ID] = u.Email
	}
	for i := range reports {
		reports[i].CreatedBy.Email = emails[reports[i].CreatedByID]
	}
	return nil
}

// BlockReportHandler blocks or unblocks a specific report/PDF
func BlockReportHandler(c *fiber.Ctx) error {
	reportID := c.Params("id")

	var req BlockReportRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Corpo da requisição inválido"})
	}

	updated, err := database.Queries.UpdateReportBlockStatus(c.UserContext(), sqldb.UpdateReportBlockStatusParams{
		ID:          reportID,
		IsBlocked:   boolPtr(req.IsBlocked),
		BlockReason: strPtr(req.Reason),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Relatório não encontrado"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Erro ao atualizar status do relatório"})
	}

	return c.JSON(reportFromDB(updated))
}
