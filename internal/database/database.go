// Package database opens the database and keeps its tables up to date. It
// knows nothing about what is stored: each subject (see the notes package)
// receives the open *bun.DB and writes its own queries.
package database

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	"github.com/uptrace/bun/driver/sqliteshim"
	"github.com/uptrace/bun/migrate"

	"github.com/iagobragadasilva/go-template/internal/database/migrations"
)

// Open connects to the SQLite database at dsn, creating its folder if needed.
//
// Three pieces fit together here: the driver (sqliteshim) does the talking to
// SQLite, the dialect (sqlitedialect) tells bun which flavour of SQL to
// write, and bun.DB is what the queries are built on. Another database means
// another driver and dialect in this one function; nothing else changes.
func Open(dsn string) (*bun.DB, error) {
	if p := sqlitePath(dsn); p != "" {
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			return nil, fmt.Errorf("create data dir: %w", err)
		}
	}
	sqldb, err := sql.Open(sqliteshim.ShimName, dsn)
	if err != nil {
		return nil, err
	}
	// SQLite allows one writer at a time: a single connection queues the
	// writes here instead of failing them with "database is locked".
	sqldb.SetMaxOpenConns(1)
	if err := sqldb.Ping(); err != nil {
		sqldb.Close()
		return nil, err
	}
	return bun.NewDB(sqldb, sqlitedialect.New()), nil
}

// sqlitePath is the file a DSN points at, or "" for an in-memory database.
func sqlitePath(dsn string) string {
	p := strings.TrimPrefix(dsn, "file:")
	p, _, _ = strings.Cut(p, "?")
	if p == "" || strings.Contains(p, ":memory:") {
		return ""
	}
	return p
}

// Migrate applies the migrations not applied yet, in order, and returns their
// names. It is safe to call on every start.
func Migrate(ctx context.Context, db *bun.DB) ([]string, error) {
	m := migrate.NewMigrator(db, migrations.Migrations, migrate.WithMarkAppliedOnSuccess(true))
	if err := m.Init(ctx); err != nil {
		return nil, fmt.Errorf("init migrations: %w", err)
	}
	if err := m.Lock(ctx); err != nil {
		return nil, fmt.Errorf("lock migrations: %w", err)
	}
	defer m.Unlock(ctx) //nolint:errcheck
	group, err := m.Migrate(ctx)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(group.Migrations))
	for _, mg := range group.Migrations {
		names = append(names, mg.String())
	}
	return names, nil
}

// MigrationStatus lists the migrations already applied and the pending ones.
func MigrationStatus(ctx context.Context, db *bun.DB) (applied, pending []string, err error) {
	m := migrate.NewMigrator(db, migrations.Migrations)
	if err := m.Init(ctx); err != nil {
		return nil, nil, err
	}
	all, err := m.MigrationsWithStatus(ctx)
	if err != nil {
		return nil, nil, err
	}
	for _, mg := range all {
		if mg.IsApplied() {
			applied = append(applied, mg.String())
		} else {
			pending = append(pending, mg.String())
		}
	}
	return applied, pending, nil
}
