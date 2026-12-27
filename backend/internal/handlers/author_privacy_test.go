package handlers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	"otornado-backend/internal/database"
	sqldb "otornado-backend/internal/db"
)

var authorID = "u1"

type fakeReportQuerier struct{ sqldb.Querier }

func (fakeReportQuerier) ListPublicReports(context.Context, *string) ([]sqldb.Report, error) {
	return []sqldb.Report{{ID: "r1", CreatedByID: &authorID}}, nil
}
func (fakeReportQuerier) ListAdminReports(context.Context) ([]sqldb.Report, error) {
	return []sqldb.Report{{ID: "r1", CreatedByID: &authorID}}, nil
}
func (fakeReportQuerier) ListReportPagesByReportIDs(context.Context, []string) ([]sqldb.ReportPage, error) {
	return nil, nil
}
func (fakeReportQuerier) ListUsersByIDs(context.Context, []string) ([]sqldb.User, error) {
	provider := "google"
	return []sqldb.User{{ID: "u1", Name: "Ada", Email: "ada@example.com", Provider: &provider}}, nil
}

// A lista pública mostra só id e nome do autor; o e-mail fica para a administração.
func TestAuthorEmailOnlyForAdmin(t *testing.T) {
	prev := database.SetQuerier(fakeReportQuerier{})
	defer database.SetQuerier(prev)
	app := fiber.New()
	app.Get("/public", GetPublicReportsHandler)
	app.Get("/admin", GetAdminReportsHandler)

	get := func(path string) string {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, path, nil))
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: %v %v", path, resp, err)
		}
		b, _ := io.ReadAll(resp.Body)
		return string(b)
	}
	var public []struct{ CreatedBy map[string]any }
	if err := json.Unmarshal([]byte(get("/public")), &public); err != nil {
		t.Fatal(err)
	}
	if a := public[0].CreatedBy; len(a) != 2 || a["id"] != "u1" || a["name"] != "Ada" {
		t.Errorf("autor público = %v, quero só id e nome", a)
	}
	if !strings.Contains(get("/admin"), "ada@example.com") {
		t.Error("a administração precisa do e-mail do autor")
	}
}
