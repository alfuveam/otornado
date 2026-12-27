package handlers

import (
	"context"
	"errors"
	"log"
	"slices"

	"otornado-backend/internal/database"
	sqldb "otornado-backend/internal/db"
	"otornado-backend/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Acessos da equipe. Uma pessoa pode ter vários (user_access) e o que eles permitem se soma; quem não tem nenhum
// é usuário comum. A tabela é lida a cada requisição, então revogar vale na hora.

const (
	abilityOwner      = "owner"
	abilityAdmin      = "admin"
	abilityModeration = "moderation"
	abilityContent    = "content"
	abilityAuditor    = "auditor"
)

var allAbilities = []string{abilityOwner, abilityAdmin, abilityModeration, abilityContent, abilityAuditor}

// area é uma parte da administração.
type area string

const (
	areaUsers   area = "users"
	areaReports area = "reports" // bloqueio de relatórios e leitura dos privados
	areaSurveys area = "surveys" // questionários e resultados
	areaStaff   area = "staff"   // equipe, histórico e desfazer
)

type access int

const (
	noAccess access = iota
	canRead
	canWrite
)

func (a access) MarshalText() ([]byte, error) {
	return []byte([]string{"none", "read", "write"}[a]), nil
}

// abilityAreas: o que cada acesso permite; dono e administrador alteram tudo e o auditor lê tudo.
var abilityAreas = map[string][]area{
	abilityModeration: {areaUsers, areaReports},
	abilityContent:    {areaSurveys},
}

type abilities []string

// leads: donos e administradores, que cuidam da equipe.
func (s abilities) leads() bool {
	return slices.Contains(s, abilityOwner) || slices.Contains(s, abilityAdmin)
}

func (s abilities) in(area area) access {
	if s.leads() {
		return canWrite
	}
	level := noAccess
	for _, ability := range s {
		if slices.Contains(abilityAreas[ability], area) {
			return canWrite
		}
		if ability == abilityAuditor {
			level = canRead
		}
	}
	return level
}

func (s abilities) areas() map[area]access {
	out := map[area]access{}
	for _, area := range []area{areaUsers, areaReports, areaSurveys, areaStaff} {
		out[area] = s.in(area)
	}
	return out
}

// staffError é uma resposta ao cliente: {"error": código}. O site traduz o código.
type staffError struct {
	status int
	code   string
}

func (e staffError) Error() string { return e.code }

var (
	errForbidden = staffError{fiber.StatusForbidden, "forbidden"}
	errAdminSelf = staffError{fiber.StatusBadRequest, "admin_self"}
	errNotFound  = staffError{fiber.StatusNotFound, "not_found"}
	errInvalid   = staffError{fiber.StatusBadRequest, "invalid_request"}
)

func sendStaffError(c *fiber.Ctx, err error) error {
	known := staffError{fiber.StatusInternalServerError, "internal"}
	if !errors.As(err, &known) {
		if errors.Is(err, pgx.ErrNoRows) {
			known = errNotFound
		} else {
			log.Printf("staff: %v", err)
		}
	}
	return c.Status(known.status).JSON(fiber.Map{"error": known.code})
}

// actorID é quem faz a requisição (CheckActiveUserMiddleware).
func actorID(c *fiber.Ctx) string {
	user, _ := c.Locals("user_model").(models.User)
	return user.ID
}

func hasAccess(ctx context.Context, q sqldb.Querier, userID string, area area, need access) (bool, error) {
	have, err := q.ActingAbilities(ctx, userID)
	return abilities(have).in(area) >= need, err
}

// requireStaff exige o acesso na área; vem depois de CheckActiveUserMiddleware.
func requireStaff(area area, need access) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := actorID(c)
		if id == "" {
			return sendStaffError(c, errForbidden)
		}
		ok, err := hasAccess(c.UserContext(), database.Queries, id, area, need)
		if err != nil {
			return sendStaffError(c, err)
		}
		if !ok {
			return sendStaffError(c, errForbidden)
		}
		return c.Next()
	}
}

// uuidParam lê o :id da rota.
func uuidParam(c *fiber.Ctx) (string, error) {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return "", errNotFound
	}
	return id.String(), nil
}

// mayTouchUser protege as contas da equipe: só um dono mexe em donos e administradores, e só quem cuida da equipe
// mexe no resto dela. Pega LockStaffAccess antes de ler, para enxergar uma revogação simultânea.
func mayTouchUser(ctx context.Context, q *sqldb.Queries, actor, target string) error {
	if err := q.LockStaffAccess(ctx); err != nil {
		return err
	}
	theirs, err := q.ActiveAbilities(ctx, target)
	if err != nil || len(theirs) == 0 {
		return err
	}
	mine, err := q.ActingAbilities(ctx, actor)
	if err != nil {
		return err
	}
	if !abilities(mine).leads() || (abilities(theirs).leads() && !slices.Contains(mine, abilityOwner)) {
		return errForbidden
	}
	return nil
}

// setAbilities faz de want os acessos de target. Ninguém muda os próprios, então o dono que age sempre continua.
func setAbilities(ctx context.Context, q *sqldb.Queries, actor, target string, want []string) error {
	if actor == target {
		return errAdminSelf
	}
	if err := mayTouchUser(ctx, q, actor, target); err != nil {
		return err
	}
	mine, err := q.ActingAbilities(ctx, actor)
	if err != nil {
		return err
	}
	if !abilities(mine).leads() || (abilities(want).leads() && !slices.Contains(mine, abilityOwner)) {
		return errForbidden
	}
	current, err := q.ActiveAbilities(ctx, target)
	if err != nil {
		return err
	}
	for _, ability := range current {
		if !slices.Contains(want, ability) {
			if err := q.RevokeAbility(ctx, sqldb.RevokeAbilityParams{RevokedBy: &actor, UserID: target, Ability: ability}); err != nil {
				return err
			}
		}
	}
	for _, ability := range want {
		if !slices.Contains(current, ability) {
			if err := q.GrantAbility(ctx, sqldb.GrantAbilityParams{UserID: target, Ability: ability, GrantedBy: &actor}); err != nil {
				return err
			}
		}
	}
	return nil
}

// AdminRoutes registra /v1/admin; o grupo já passou por CheckActiveUserMiddleware.
func AdminRoutes(admin fiber.Router) {
	// Administração: cada rota diz a área e o acesso que exige.
	staff := requireStaff
	admin.Get("/users", staff(areaUsers, canRead), GetAdminUsersHandler)
	admin.Patch("/users/:id/block", staff(areaUsers, canWrite), BlockUserHandler)
	admin.Get("/reports", staff(areaReports, canRead), GetAdminReportsHandler)
	admin.Patch("/reports/:id/block", staff(areaReports, canWrite), BlockReportHandler)

	admin.Get("/team", staff(areaStaff, canRead), GetTeamHandler)
	admin.Put("/team/:id", staff(areaStaff, canWrite), SetTeamHandler)
	admin.Get("/history", staff(areaStaff, canRead), GetHistoryHandler)
	admin.Post("/history/undo", staff(areaStaff, canWrite), UndoHandler)

	readSurveys, writeSurveys := staff(areaSurveys, canRead), staff(areaSurveys, canWrite)
	admin.Get("/survey/templates", readSurveys, ListSurveyTemplates)
	admin.Post("/survey/templates", writeSurveys, SaveSurveyTemplate)
	admin.Put("/survey/templates/:id", writeSurveys, SaveSurveyTemplate)
	admin.Delete("/survey/templates/:id", writeSurveys, DeleteSurveyTemplate)
	admin.Get("/survey/:id/results", readSurveys, GetSurveyResults)
	admin.Get("/survey/access", readSurveys, ListSurveyAccess)
	admin.Post("/survey/invites", writeSurveys, CreateSurveyInvites)
	admin.Get("/survey/participants", readSurveys, ListSurveyParticipants)
	admin.Post("/survey/invites/:id/revoke", writeSurveys, RevokeSurveyInvite)
	admin.Get("/survey/export", readSurveys, ExportSurvey)
}

// GetTeamHandler lista quem administra o site.
func GetTeamHandler(c *fiber.Ctx) error {
	rows, err := database.Queries.StaffMembers(c.UserContext())
	if err != nil {
		return sendStaffError(c, err)
	}
	return c.JSON(fiber.Map{"items": rows})
}

// SetTeamHandler define a lista inteira de acessos de uma pessoa; lista vazia revoga tudo.
func SetTeamHandler(c *fiber.Ctx) error {
	id, err := uuidParam(c)
	if err != nil {
		return sendStaffError(c, err)
	}
	var in struct {
		Abilities []string `json:"abilities"`
	}
	if c.BodyParser(&in) != nil || in.Abilities == nil ||
		slices.ContainsFunc(in.Abilities, func(a string) bool { return !slices.Contains(allAbilities, a) }) {
		return sendStaffError(c, errInvalid)
	}
	slices.Sort(in.Abilities)
	want, actor, ctx := slices.Compact(in.Abilities), actorID(c), c.UserContext()
	err = staffChange(ctx, change{actor: actor, action: "access.set", entity: "access", id: id},
		func(q *sqldb.Queries) error { return setAbilities(ctx, q, actor, id, want) })
	if err != nil {
		return sendStaffError(c, err)
	}
	return c.JSON(fiber.Map{"abilities": want})
}
