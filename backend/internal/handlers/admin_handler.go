package handlers

import (
	"context"

	"otornado-backend/internal/database"
	sqldb "otornado-backend/internal/db"
	"otornado-backend/internal/models"

	"github.com/gofiber/fiber/v2"
)

// Request payloads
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
	type adminUser struct {
		models.User
		Abilities []string `json:"abilities"`
	}
	users := make([]adminUser, len(rows))
	for i, row := range rows {
		users[i] = adminUser{userFromDB(row.User), row.Abilities}
	}
	return c.JSON(users)
}

// BlockUserHandler handles blocking and unblocking users with PDF display options
func BlockUserHandler(c *fiber.Ctx) error {
	id, err := uuidParam(c)
	if err != nil {
		return sendStaffError(c, err)
	}
	var req BlockUserRequest
	if c.BodyParser(&req) != nil {
		return sendStaffError(c, errInvalid)
	}
	ctx, actor := c.UserContext(), actorID(c)
	if id == actor {
		return sendStaffError(c, errAdminSelf)
	}
	var updated sqldb.User
	err = staffChange(ctx, change{actor: actor, action: blockAction("user", req.IsBlocked), entity: "user", id: id}, func(q *sqldb.Queries) error {
		if err := mayTouchUser(ctx, q, actor, id); err != nil {
			return err
		}
		updated, err = q.UpdateUserBlockStatus(ctx, sqldb.UpdateUserBlockStatusParams{
			ID:                  id,
			IsBlocked:           boolPtr(req.IsBlocked),
			HidePdfsWhenBlocked: boolPtr(req.HidePDFs),
			BlockReason:         strPtr(req.Reason),
		})
		return err
	})
	if err != nil {
		return sendStaffError(c, err)
	}
	return c.JSON(userFromDB(updated))
}

func blockAction(entity string, blocked bool) string {
	if blocked {
		return entity + ".block"
	}
	return entity + ".unblock"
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
	id, err := uuidParam(c)
	if err != nil {
		return sendStaffError(c, err)
	}
	var req BlockReportRequest
	if c.BodyParser(&req) != nil {
		return sendStaffError(c, errInvalid)
	}
	ctx := c.UserContext()
	var updated sqldb.Report
	err = staffChange(ctx, change{actor: actorID(c), action: blockAction("report", req.IsBlocked), entity: "report", id: id}, func(q *sqldb.Queries) error {
		updated, err = q.UpdateReportBlockStatus(ctx, sqldb.UpdateReportBlockStatusParams{
			ID:          id,
			IsBlocked:   boolPtr(req.IsBlocked),
			BlockReason: strPtr(req.Reason),
		})
		return err
	})
	if err != nil {
		return sendStaffError(c, err)
	}
	return c.JSON(reportFromDB(updated))
}
