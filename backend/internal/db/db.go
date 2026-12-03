// Package db opens the PostgreSQL pool, applies migrations and loads demo data.
package db

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Open connects to PostgreSQL and checks the connection.
func Open(ctx context.Context, url string, maxConns int32) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	if maxConns > 0 {
		cfg.MaxConns = maxConns
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, nil
}

// Migrate applies every embedded migration that has not been applied yet.
// An advisory lock keeps two starting instances from migrating at once.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()

	const lockID = 7_420_031
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, lockID); err != nil {
		return fmt.Errorf("migration lock: %w", err)
	}
	defer conn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, lockID) //nolint:errcheck

	if _, err := conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version    TEXT PRIMARY KEY,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	names, err := fs.Glob(migrationFiles, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(names)

	for _, name := range names {
		version := strings.TrimSuffix(strings.TrimPrefix(name, "migrations/"), ".sql")
		var exists bool
		if err := conn.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)`, version,
		).Scan(&exists); err != nil {
			return err
		}
		if exists {
			continue
		}
		body, err := migrationFiles.ReadFile(name)
		if err != nil {
			return err
		}
		tx, err := conn.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(body)); err != nil {
			tx.Rollback(ctx) //nolint:errcheck
			return fmt.Errorf("apply migration %s: %w", version, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, version); err != nil {
			tx.Rollback(ctx) //nolint:errcheck
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

// Demo accounts. All data is synthetic; no real students are involved.
const (
	DemoClubName       = "Demo Student Club"
	DemoOrganizerEmail = "organizer@demo.aiqas.local"
)

// DemoStudentEmails lists the seeded synthetic student accounts.
var DemoStudentEmails = []string{
	"student01@demo.aiqas.local",
	"student02@demo.aiqas.local",
	"student03@demo.aiqas.local",
	"student04@demo.aiqas.local",
	"student05@demo.aiqas.local",
}

// SeedDemo inserts the demo club, one organizer and five students.
// It is idempotent and safe to run on every start.
func SeedDemo(ctx context.Context, pool *pgxpool.Pool) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if _, err := tx.Exec(ctx,
		`INSERT INTO clubs (name) VALUES ($1) ON CONFLICT (name) DO NOTHING`, DemoClubName); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO users (email, full_name, role) VALUES ($1, 'Demo Organizer', 'organizer')
		 ON CONFLICT (email) DO NOTHING`, DemoOrganizerEmail); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO club_organizers (club_id, user_id)
		 SELECT c.id, u.id FROM clubs c, users u WHERE c.name = $1 AND u.email = $2
		 ON CONFLICT DO NOTHING`, DemoClubName, DemoOrganizerEmail); err != nil {
		return err
	}
	for i, email := range DemoStudentEmails {
		if _, err := tx.Exec(ctx,
			`INSERT INTO users (email, full_name, role) VALUES ($1, $2, 'student')
			 ON CONFLICT (email) DO NOTHING`, email, fmt.Sprintf("Demo Student %02d", i+1)); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
