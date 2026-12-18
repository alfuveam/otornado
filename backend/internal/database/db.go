package database

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"os"
	"time"

	sqldb "otornado-backend/internal/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	Pool    *pgxpool.Pool
	Queries sqldb.Querier
)

// Connect opens the pgxpool connection pool and initializes the sqlc Queries handle.
func Connect(ctx context.Context) *pgxpool.Pool {
	dsn := buildDSN()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Fatal("Failed to parse database config: ", err)
	}
	cfg.MaxConns = 25
	cfg.MinConns = 5
	cfg.MaxConnLifetime = time.Hour
	cfg.MaxConnIdleTime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Fatal("Failed to connect to the database: ", err)
	}
	if err := pool.Ping(ctx); err != nil {
		log.Fatal("Failed to ping the database: ", err)
	}

	SetPool(pool)
	log.Println("Database connection successfully opened")
	return pool
}

// SetPool sets the active pool and sqlc Queries handle (also used by tests).
func SetPool(pool *pgxpool.Pool) {
	Pool = pool
	if pool != nil {
		Queries = sqldb.New(pool)
	} else {
		Queries = nil
	}
}

// SetQuerier replaces the active sqlc Querier and returns the previous value
// so unit tests can inject an in-memory fake and restore it via defer.
func SetQuerier(q sqldb.Querier) sqldb.Querier {
	prev := Queries
	Queries = q
	return prev
}

// WithTx runs fn inside a database transaction with default isolation level.
func WithTx(ctx context.Context, fn func(q *sqldb.Queries) error) error {
	return WithTxOptions(ctx, pgx.TxOptions{}, fn)
}

// WithTxOptions runs fn inside a database transaction with custom pgx.TxOptions.
func WithTxOptions(ctx context.Context, opts pgx.TxOptions, fn func(q *sqldb.Queries) error) error {
	tx, err := Pool.BeginTx(ctx, opts)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := fn(sqldb.New(tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func buildDSN() string {
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		return dsn
	}
	host := os.Getenv("DATABASE_HOST")
	port := os.Getenv("DATABASE_PORT")
	user := os.Getenv("DATABASE_USER")
	password := os.Getenv("DATABASE_PASSWORD")
	dbname := os.Getenv("DATABASE_NAME")

	u := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, password),
		Host:     fmt.Sprintf("%s:%s", host, port),
		Path:     dbname,
		RawQuery: "sslmode=disable",
	}
	return u.String()
}
