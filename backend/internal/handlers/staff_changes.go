package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"maps"
	"math"
	"os"
	"slices"
	"time"

	"otornado-backend/internal/database"
	sqldb "otornado-backend/internal/db"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Histórico do que a equipe altera (staff_changes) e como se desfaz. Cada alteração guarda os campos que mudaram,
// antes e depois, na mesma transação. Desfazer só devolve o valor antigo enquanto o atual ainda é o que a alteração
// deixou: se alguém mudou depois, responde change_conflict e não toca em nada.

type fields map[string]json.RawMessage

func toFields(v map[string]any) fields {
	out := fields{}
	for k, x := range v {
		out[k], _ = json.Marshal(x)
	}
	return out
}

// snapshot lê os campos registrados e trava a linha até o fim da transação.
func snapshot(ctx context.Context, q *sqldb.Queries, entity, id string) (now fields, label string, err error) {
	var data []byte
	switch entity {
	case "access":
		user, err := q.GetUserByID(ctx, id)
		if err != nil {
			return nil, "", err
		}
		have, err := q.ActiveAbilities(ctx, id)
		return toFields(map[string]any{"abilities": have}), user.Name, err
	case "user":
		row, e := q.SnapshotUserBlock(ctx, id)
		data, label, err = row.Data, row.Name, e
	case "report":
		row, e := q.SnapshotReportBlock(ctx, id)
		data, label, err = row.Data, row.Title, e
	case "survey":
		row, e := q.SnapshotSurveyTemplate(ctx, id)
		data, label, err = row.Data, row.Title, e
	case "survey_access":
		row, e := q.SnapshotSurveyAccess(ctx, id)
		data, label, err = row.Data, row.Title, e
	default:
		err = fmt.Errorf("history: unknown entity %q", entity)
	}
	if err != nil {
		return nil, "", err
	}
	return now, label, json.Unmarshal(data, &now)
}

// restore grava want, que são os campos atuais com os antigos por cima.
func restore(ctx context.Context, q *sqldb.Queries, actor, entity, id string, want fields) error {
	data, err := json.Marshal(want)
	if err != nil {
		return err
	}
	var v struct {
		Abilities  []string        `json:"abilities"`
		IsBlocked  bool            `json:"is_blocked"`
		Reason     string          `json:"block_reason"`
		HidePDFs   bool            `json:"hide_pdfs_when_blocked"`
		Definition json.RawMessage `json:"definition"`
		Version    *string         `json:"version"`
		Archived   bool            `json:"archived"`
		StartsAt   *time.Time      `json:"starts_at"`
		ExpiresAt  *time.Time      `json:"expires_at"`
		Revoked    bool            `json:"revoked"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch entity {
	case "access":
		return setAbilities(ctx, q, actor, id, v.Abilities)
	case "user":
		_, err = q.UpdateUserBlockStatus(ctx, sqldb.UpdateUserBlockStatusParams{ID: id, IsBlocked: &v.IsBlocked, HidePdfsWhenBlocked: &v.HidePDFs, BlockReason: &v.Reason})
	case "report":
		_, err = q.UpdateReportBlockStatus(ctx, sqldb.UpdateReportBlockStatusParams{ID: id, IsBlocked: &v.IsBlocked, BlockReason: &v.Reason})
	case "survey":
		if _, err = q.UpdateSurveyTemplate(ctx, sqldb.UpdateSurveyTemplateParams{ID: id, Definition: v.Definition}); err != nil {
			return err
		}
		if v.Version != nil { // já publicado: o convite volta junto, com a versão que tinha
			if err = q.UpdateSurveyAccessDefinitionByTemplateID(ctx, sqldb.UpdateSurveyAccessDefinitionByTemplateIDParams{TemplateID: id, Definition: v.Definition, Version: v.Version}); err != nil {
				return err
			}
		}
		err = q.ArchiveSurveyTemplate(ctx, sqldb.ArchiveSurveyTemplateParams{ID: id, Archived: v.Archived})
	case "survey_access":
		err = q.SetSurveyAccessPeriod(ctx, sqldb.SetSurveyAccessPeriodParams{ID: id, StartsAt: v.StartsAt, ExpiresAt: v.ExpiresAt, Revoked: &v.Revoked})
	}
	return err
}

// sameJSON compara valores sem ligar para espaços e escapes.
func sameJSON(x, y json.RawMessage) bool {
	var a, b any
	if json.Unmarshal(x, &a) != nil || json.Unmarshal(y, &b) != nil {
		return bytes.Equal(x, y)
	}
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	return bytes.Equal(ja, jb)
}

// change é uma ação da equipe a registrar.
type change struct {
	actor  string
	action string // "user.block", "survey.update"...
	entity string
	id     string
	final  bool // não pode ser desfeita
	undoOf *int64

	recorded  int64 // preenchido por record
	actorName string
}

// staffLog é JSON seja qual for o formato dos outros logs: o Grafana lê estas linhas por campo.
var staffLog = slog.New(slog.NewJSONHandler(os.Stdout, nil))

// log diz quem fez o quê em qual linha, nunca os valores. Só depois do commit.
func (c *change) log() {
	if c.recorded != 0 {
		staffLog.Info("admin action", "event", "admin_action", "actor", c.actorName, "actor_id", c.actor, "action", c.action,
			"entity", c.entity, "entity_id", c.id, "change_id", c.recorded)
	}
}

func (c *change) record(ctx context.Context, q *sqldb.Queries, label string, before, after fields) error {
	b, err := json.Marshal(before)
	if err != nil {
		return err
	}
	a, err := json.Marshal(after)
	if err != nil {
		return err
	}
	row, err := q.InsertStaffChange(ctx, sqldb.InsertStaffChangeParams{ActorID: c.actor, Action: c.action, Entity: c.entity, EntityID: c.id,
		Label: label, BeforeData: b, AfterData: a, CanUndo: !c.final, UndoOf: c.undoOf})
	c.recorded, c.actorName = row.ID, row.ActorName
	return err
}

// recordSince registra o que mudou na linha desde before. Nada mudou, nada registrado.
func (c *change) recordSince(ctx context.Context, q *sqldb.Queries, before fields) error {
	after, label, err := snapshot(ctx, q, c.entity, c.id)
	if err != nil {
		return err
	}
	old, now := fields{}, fields{}
	for k := range before {
		if !sameJSON(before[k], after[k]) {
			old[k], now[k] = before[k], after[k]
		}
	}
	if len(old) == 0 {
		return nil
	}
	return c.record(ctx, q, label, old, now)
}

// staffChange executa fn numa transação e registra o que ela mudou na linha.
func staffChange(ctx context.Context, c change, fn func(q *sqldb.Queries) error) error {
	err := database.WithTx(ctx, func(q *sqldb.Queries) error {
		if c.entity == "access" || c.entity == "user" { // antes da linha, na mesma ordem de undoChange
			if err := q.LockStaffAccess(ctx); err != nil {
				return err
			}
		}
		before, _, err := snapshot(ctx, q, c.entity, c.id)
		if err != nil {
			return err
		}
		if err := fn(q); err != nil {
			return err
		}
		return c.recordSince(ctx, q, before)
	})
	if err == nil {
		c.log()
	}
	return err
}

var errConflict = staffError{fiber.StatusConflict, "change_conflict"}

// undoChange desfaz uma alteração na sua própria transação. Desfazer um "desfazer" põe a primeira em vigor de novo.
func undoChange(ctx context.Context, actor string, id int64) error {
	var done change
	err := database.WithTx(ctx, func(q *sqldb.Queries) error {
		if err := q.LockStaffAccess(ctx); err != nil {
			return err
		}
		mine, err := q.ActingAbilities(ctx, actor)
		if err != nil {
			return err
		}
		if !abilities(mine).leads() {
			return errForbidden
		}
		ch, err := q.LockStaffChange(ctx, id)
		switch {
		case err != nil:
			return err
		case !ch.CanUndo:
			return staffError{fiber.StatusConflict, "change_not_undoable"}
		case ch.UndoneAt != nil:
			return staffError{fiber.StatusConflict, "change_already_undone"}
		}
		done = change{actor: actor, action: "undo", entity: ch.Entity, id: ch.EntityID, undoOf: &ch.ID}
		if ch.UndoOf != nil {
			// A primeira alteração volta a valer e pode ser desfeita de novo; duas linhas para o mesmo efeito o aplicariam duas vezes.
			done.action, done.final = "redo", true
		}
		if ch.Entity == "user" {
			if err := mayTouchUser(ctx, q, actor, ch.EntityID); err != nil {
				return err
			}
		}
		var before, after fields
		if err := errors.Join(json.Unmarshal(ch.BeforeData, &before), json.Unmarshal(ch.AfterData, &after)); err != nil {
			return err
		}
		now, label, err := snapshot(ctx, q, ch.Entity, ch.EntityID)
		if err != nil {
			return err
		}
		for k := range before {
			if !sameJSON(now[k], after[k]) {
				return errConflict
			}
		}
		maps.Copy(now, before)
		if err := restore(ctx, q, actor, ch.Entity, ch.EntityID, now); err != nil {
			return err
		}
		if err := done.record(ctx, q, label, after, before); err != nil {
			return err
		}
		if err := q.SetStaffChangeUndone(ctx, sqldb.SetStaffChangeUndoneParams{ID: ch.ID, UndoneBy: &actor}); err != nil {
			return err
		}
		if ch.UndoOf != nil {
			return q.ClearStaffChangeUndone(ctx, *ch.UndoOf)
		}
		return nil
	})
	if err == nil {
		done.log()
	}
	return err
}

func historyPeriod(from, to string) (f, t *time.Time, err error) {
	for _, p := range []struct {
		in  string
		out **time.Time
	}{{from, &f}, {to, &t}} {
		if p.in == "" {
			continue
		}
		at, err := time.Parse(time.RFC3339, p.in)
		if err != nil {
			return nil, nil, errInvalid
		}
		*p.out = &at
	}
	return f, t, nil
}

// GetHistoryHandler lista as alterações, da mais nova para a mais antiga; ?actor=, ?from= e ?to= (RFC 3339) filtram.
func GetHistoryHandler(c *fiber.Ctx) error {
	page := min(max(c.QueryInt("page", 1), 1), 100000)
	p := sqldb.ListStaffChangesParams{Off: int32((page - 1) * 20)}
	var err error
	if p.FromAt, p.ToAt, err = historyPeriod(c.Query("from"), c.Query("to")); err != nil {
		return sendStaffError(c, err)
	}
	if v := c.Query("actor"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			return sendStaffError(c, errInvalid)
		}
		actor := id.String()
		p.Actor = &actor
	}
	rows, err := database.Queries.ListStaffChanges(c.UserContext(), p)
	if err != nil {
		return sendStaffError(c, err)
	}
	items, total := []fiber.Map{}, int64(0)
	for _, ch := range rows {
		total = ch.Total
		items = append(items, fiber.Map{"id": ch.ID, "actor_id": ch.ActorID, "actor_name": ch.ActorName, "action": ch.Action, "entity": ch.Entity, "label": ch.Label,
			"before": json.RawMessage(ch.BeforeData), "after": json.RawMessage(ch.AfterData), "can_undo": ch.CanUndo, "undone_at": ch.UndoneAt,
			"undone_by_name": ch.UndoneByName, "created_at": ch.CreatedAt})
	}
	return c.JSON(fiber.Map{"items": items, "total": total, "page": page, "limit": 20})
}

// maxUndo é quantas alterações um pedido desfaz; a resposta avisa quando sobra.
const maxUndo = 300

// UndoHandler desfaz as alterações de ids, ou tudo o que uma pessoa fez num período. Da mais nova para a mais
// antiga, cada uma por si: o que conflita é informado e fica como está, o resto é desfeito.
func UndoHandler(c *fiber.Ctx) error {
	var in struct {
		IDs   []int64 `json:"ids"`
		Actor string  `json:"actor"`
		From  string  `json:"from"`
		To    string  `json:"to"`
	}
	if c.BodyParser(&in) != nil || len(in.IDs) > maxUndo {
		return sendStaffError(c, errInvalid)
	}
	ctx, me := c.UserContext(), actorID(c)
	undone, failed, more := 0, []fiber.Map{}, false
	// try diz se deve continuar: um problema do servidor interrompe.
	try := func(id int64) bool {
		err := undoChange(ctx, me, id)
		if err == nil {
			undone++
			return true
		}
		code := "change_failed"
		var known staffError
		if errors.As(err, &known) {
			code = known.code
		} else if errors.Is(err, pgx.ErrNoRows) { // a linha não existe mais
			code = errConflict.code
		} else {
			log.Printf("staff: undoing change %d: %v", id, err)
		}
		failed = append(failed, fiber.Map{"id": id, "code": code})
		return code != "change_failed"
	}
	if len(in.IDs) > 0 {
		slices.Sort(in.IDs)
		ids := slices.Compact(in.IDs)
		slices.Reverse(ids)
		for _, id := range ids {
			if !try(id) {
				break
			}
		}
		return c.JSON(fiber.Map{"undone": undone, "failed": failed, "more": false})
	}
	actor, err := uuid.Parse(in.Actor)
	if err != nil {
		return sendStaffError(c, errInvalid)
	}
	from, to, err := historyPeriod(in.From, in.To)
	if err != nil {
		return sendStaffError(c, err)
	}
	// Só o que existe agora: o que esta execução desfaz não entra no período.
	next, err := database.Queries.LastStaffChange(ctx)
	if err != nil {
		return sendStaffError(c, err)
	}
	if next < math.MaxInt64 {
		next++
	}
	for n := 0; ; n++ {
		next, err = database.Queries.NextStaffChangeToUndo(ctx, sqldb.NextStaffChangeToUndoParams{Actor: actor.String(), BeforeID: next, FromAt: from, ToAt: to})
		if errors.Is(err, pgx.ErrNoRows) {
			break
		}
		if err != nil {
			return sendStaffError(c, err)
		}
		if n == maxUndo {
			more = true
			break
		}
		if !try(next) {
			break
		}
	}
	return c.JSON(fiber.Map{"undone": undone, "failed": failed, "more": more})
}
