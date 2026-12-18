package migrations

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"io/fs"
	"os"
	"strings"
	"testing"

	"otornado-backend/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pressly/goose/v3/database"
)

func TestEmbeddedMigrationsValid(t *testing.T) {
	sub, err := fs.Sub(db.Migrations, "migrations")
	if err != nil {
		t.Fatalf("fs.Sub(db.Migrations, migrations): %v", err)
	}
	entries, err := fs.ReadDir(sub, ".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	var sqlFiles []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			sqlFiles = append(sqlFiles, entry.Name())
		}
	}
	if len(sqlFiles) < 19 {
		t.Fatalf("expected at least 19 embedded migrations, got %d", len(sqlFiles))
	}
	for _, name := range sqlFiles {
		raw, err := fs.ReadFile(sub, name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if !strings.Contains(string(raw), "-- +goose Up") {
			t.Errorf("migration %s is missing '-- +goose Up'", name)
		}
	}
	// Ensure goose can construct a store dialect cleanly.
	if _, err := database.NewStore(database.DialectPostgres, "goose_db_version"); err != nil {
		t.Fatalf("goose store init: %v", err)
	}
}

func TestUpAndStatusIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL migration integration tests")
	}
	ctx := context.Background()
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	schema := "test_migrations_" + hex.EncodeToString(b)

	root, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := root.Exec(ctx, "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize()); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		_, _ = root.Exec(ctx, "DROP SCHEMA "+pgx.Identifier{schema}.Sanitize()+" CASCADE")
		root.Close()
	})

	if err := Up(ctx, pool); err != nil {
		t.Fatalf("Up failed: %v", err)
	}
	// Second run must be idempotent.
	if err := Up(ctx, pool); err != nil {
		t.Fatalf("second Up failed: %v", err)
	}
	list, err := Status(ctx, pool)
	if err != nil {
		t.Fatalf("Status failed: %v", err)
	}
	if len(list) == 0 {
		t.Fatal("expected non-empty migration status")
	}
	for _, m := range list {
		if m.AppliedAt.IsZero() {
			t.Errorf("migration %s was not applied", m.Source.Path)
		}
	}
}

