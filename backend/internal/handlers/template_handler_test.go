package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"otornado-backend/internal/database"
	sqldb "otornado-backend/internal/db"
	"otornado-backend/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
)

// fakeTemplateQuerier implements the subset of sqldb.Querier exercised by
// template HTTP handlers. Embedding sqldb.Querier ensures any unexpected DB
// call fails loudly instead of silently returning zero values.
type fakeTemplateQuerier struct {
	sqldb.Querier

	listTemplatesFn      func(ctx context.Context, arg sqldb.ListTemplatesParams) ([]sqldb.Template, error)
	getTemplateByIDFn    func(ctx context.Context, id string) (sqldb.Template, error)
	getTemplateVersionFn func(ctx context.Context, arg sqldb.GetTemplateVersionParams) (sqldb.TemplateVersion, error)
	getUserByIDFn        func(ctx context.Context, id string) (sqldb.User, error)
	listUsersByIDsFn     func(ctx context.Context, ids []string) ([]sqldb.User, error)
}

func (f *fakeTemplateQuerier) ListTemplates(ctx context.Context, arg sqldb.ListTemplatesParams) ([]sqldb.Template, error) {
	return f.listTemplatesFn(ctx, arg)
}

func (f *fakeTemplateQuerier) GetTemplateByID(ctx context.Context, id string) (sqldb.Template, error) {
	return f.getTemplateByIDFn(ctx, id)
}

func (f *fakeTemplateQuerier) GetTemplateVersion(ctx context.Context, arg sqldb.GetTemplateVersionParams) (sqldb.TemplateVersion, error) {
	return f.getTemplateVersionFn(ctx, arg)
}

func (f *fakeTemplateQuerier) GetUserByID(ctx context.Context, id string) (sqldb.User, error) {
	return f.getUserByIDFn(ctx, id)
}

func (f *fakeTemplateQuerier) ListUsersByIDs(ctx context.Context, ids []string) ([]sqldb.User, error) {
	return f.listUsersByIDsFn(ctx, ids)
}

func withTestUser(userID string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Locals("user", jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"user_id": userID}))
		return c.Next()
	}
}

func TestGetTemplatesHandler(t *testing.T) {
	t.Run("rejects unsupported language with 400", func(t *testing.T) {
		prev := database.SetQuerier(&fakeTemplateQuerier{})
		defer database.SetQuerier(prev)

		app := fiber.New()
		app.Get("/templates", GetTemplatesHandler)

		req := httptest.NewRequest(http.MethodGet, "/templates?language=fr-FR", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test: %v", err)
		}
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
		}
		var body map[string]string
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("decode error body: %v", err)
		}
		if body["error"] != "Idioma inválido" {
			t.Errorf("error = %q, want %q", body["error"], "Idioma inválido")
		}
	})

	t.Run("filters, normalizes pages, and hydrates authors", func(t *testing.T) {
		var gotParams sqldb.ListTemplatesParams
		fake := &fakeTemplateQuerier{
			listTemplatesFn: func(_ context.Context, arg sqldb.ListTemplatesParams) ([]sqldb.Template, error) {
				gotParams = arg
				return []sqldb.Template{{
					ID:          "tpl-1",
					Title:       "Severe Storm Bulletin",
					CreatedByID: "user-1",
					Language:    "en",
					Pages:       []byte(`[{"title":"Cover","content":"Body","pageOrder":0}]`),
					Version:     2,
				}}, nil
			},
			listUsersByIDsFn: func(_ context.Context, ids []string) ([]sqldb.User, error) {
				if len(ids) != 1 || ids[0] != "user-1" {
					t.Errorf("ListUsersByIDs ids = %v, want [user-1]", ids)
				}
				return []sqldb.User{{ID: "user-1", Name: "Ada Lovelace", Email: "ada@example.com"}}, nil
			},
		}
		prev := database.SetQuerier(fake)
		defer database.SetQuerier(prev)

		app := fiber.New()
		app.Get("/templates", GetTemplatesHandler)

		req := httptest.NewRequest(http.MethodGet, "/templates?language=en&q=Storm", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
		}
		if gotParams.Language == nil || *gotParams.Language != "en" {
			t.Errorf("Language param = %v, want en", gotParams.Language)
		}
		if string(gotParams.LanguageJson) != `[{"language":"en"}]` {
			t.Errorf("LanguageJson = %s, want [{\"language\":\"en\"}]", gotParams.LanguageJson)
		}
		if gotParams.Q == nil || *gotParams.Q != "%storm%" {
			t.Errorf("Q param = %v, want %%storm%%", gotParams.Q)
		}

		var got []models.Template
		if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if len(got) != 1 {
			t.Fatalf("len(templates) = %d, want 1", len(got))
		}
		if got[0].CreatedBy.Name != "Ada Lovelace" {
			t.Errorf("CreatedBy.Name = %q, want %q", got[0].CreatedBy.Name, "Ada Lovelace")
		}
		if len(got[0].Pages) != 1 || got[0].Pages[0].Language != "en" {
			t.Errorf("Pages = %+v, want single page with normalized language en", got[0].Pages)
		}
	})

	t.Run("returns 500 when ListTemplates fails", func(t *testing.T) {
		fake := &fakeTemplateQuerier{
			listTemplatesFn: func(_ context.Context, _ sqldb.ListTemplatesParams) ([]sqldb.Template, error) {
				return nil, errors.New("connection reset")
			},
		}
		prev := database.SetQuerier(fake)
		defer database.SetQuerier(prev)

		app := fiber.New()
		app.Get("/templates", GetTemplatesHandler)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/templates", nil))
		if err != nil {
			t.Fatalf("app.Test: %v", err)
		}
		if resp.StatusCode != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusInternalServerError)
		}
	})
}

func TestGetTemplateHandler(t *testing.T) {
	t.Run("returns 404 when template does not exist", func(t *testing.T) {
		fake := &fakeTemplateQuerier{
			getTemplateByIDFn: func(_ context.Context, _ string) (sqldb.Template, error) {
				return sqldb.Template{}, pgx.ErrNoRows
			},
		}
		prev := database.SetQuerier(fake)
		defer database.SetQuerier(prev)

		app := fiber.New()
		app.Get("/templates/:id", GetTemplateHandler)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/templates/missing", nil))
		if err != nil {
			t.Fatalf("app.Test: %v", err)
		}
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
		}
	})

	t.Run("returns 200 with hydrated author", func(t *testing.T) {
		fake := &fakeTemplateQuerier{
			getTemplateByIDFn: func(_ context.Context, id string) (sqldb.Template, error) {
				return sqldb.Template{
					ID:          id,
					Title:       "Boletim Diario",
					CreatedByID: "author-1",
					Language:    "pt-BR",
					Pages:       []byte(`[{"title":"Capa","content":"Texto"}]`),
					Version:     1,
				}, nil
			},
			getUserByIDFn: func(_ context.Context, id string) (sqldb.User, error) {
				return sqldb.User{ID: id, Name: "Maria"}, nil
			},
		}
		prev := database.SetQuerier(fake)
		defer database.SetQuerier(prev)

		app := fiber.New()
		app.Get("/templates/:id", GetTemplateHandler)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/templates/tpl-42", nil))
		if err != nil {
			t.Fatalf("app.Test: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
		}
		var got models.Template
		if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if got.ID != "tpl-42" || got.CreatedBy.Name != "Maria" {
			t.Errorf("got template = %+v, want id=tpl-42 author=Maria", got)
		}
	})
}

func TestUseTemplateHandler_RejectsMissingAndEmptyTemplates(t *testing.T) {
	tests := []struct {
		name       string
		getFn      func(ctx context.Context, id string) (sqldb.Template, error)
		wantStatus int
	}{
		{
			name: "missing template returns 404",
			getFn: func(_ context.Context, _ string) (sqldb.Template, error) {
				return sqldb.Template{}, pgx.ErrNoRows
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "template without pages returns 422",
			getFn: func(_ context.Context, id string) (sqldb.Template, error) {
				return sqldb.Template{ID: id, Title: "Empty", Pages: []byte(`[]`)}, nil
			},
			wantStatus: http.StatusUnprocessableEntity,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			prev := database.SetQuerier(&fakeTemplateQuerier{getTemplateByIDFn: tc.getFn})
			defer database.SetQuerier(prev)

			app := fiber.New()
			app.Post("/templates/:id/use", withTestUser("user-1"), UseTemplateHandler)

			resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/templates/tpl-1/use", nil))
			if err != nil {
				t.Fatalf("app.Test: %v", err)
			}
			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tc.wantStatus)
			}
		})
	}
}

func TestGetTemplateVersionHandler(t *testing.T) {
	ownedTemplate := sqldb.Template{
		ID:          "tpl-1",
		Title:       "Weather Model",
		CreatedByID: "owner-1",
		Version:     3,
	}

	tests := []struct {
		name       string
		callerID   string
		path       string
		versionFn  func(ctx context.Context, arg sqldb.GetTemplateVersionParams) (sqldb.TemplateVersion, error)
		wantStatus int
	}{
		{
			name:       "non-owner gets 403",
			callerID:   "intruder-2",
			path:       "/templates/tpl-1/versions/2",
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "non-numeric version gets 400",
			callerID:   "owner-1",
			path:       "/templates/tpl-1/versions/abc",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:     "unknown version gets 404",
			callerID: "owner-1",
			path:     "/templates/tpl-1/versions/99",
			versionFn: func(_ context.Context, _ sqldb.GetTemplateVersionParams) (sqldb.TemplateVersion, error) {
				return sqldb.TemplateVersion{}, pgx.ErrNoRows
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name:     "owner receives requested version",
			callerID: "owner-1",
			path:     "/templates/tpl-1/versions/2",
			versionFn: func(_ context.Context, arg sqldb.GetTemplateVersionParams) (sqldb.TemplateVersion, error) {
				return sqldb.TemplateVersion{
					ID:         "ver-2",
					TemplateID: arg.TemplateID,
					Version:    arg.Version,
					Title:      "Weather Model v2",
					Note:       "Adjusted layout",
					Pages:      []byte(`[]`),
				}, nil
			},
			wantStatus: http.StatusOK,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeTemplateQuerier{
				getTemplateByIDFn: func(_ context.Context, _ string) (sqldb.Template, error) {
					return ownedTemplate, nil
				},
				getTemplateVersionFn: tc.versionFn,
			}
			prev := database.SetQuerier(fake)
			defer database.SetQuerier(prev)

			app := fiber.New()
			app.Get("/templates/:id/versions/:version", withTestUser(tc.callerID), GetTemplateVersionHandler)

			resp, err := app.Test(httptest.NewRequest(http.MethodGet, tc.path, nil))
			if err != nil {
				t.Fatalf("app.Test: %v", err)
			}
			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tc.wantStatus)
			}
			if tc.wantStatus == http.StatusOK {
				var got models.TemplateVersion
				if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
					t.Fatalf("decode version: %v", err)
				}
				if got.Version != 2 || got.Note != "Adjusted layout" {
					t.Errorf("got version = %+v, want version=2 note='Adjusted layout'", got)
				}
			}
		})
	}
}
