// Package db opens the databases and applies migrations.
package db

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/Leo-Zh9/lexicon/migrations"
)

// OpenMySQL opens the authoritative database. parseTime and UTC keep
// DATETIME values comparable across services.
func OpenMySQL(dsn string) (*sql.DB, error) {
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return nil, err
	}
	cfg.ParseTime = true
	cfg.Loc = time.UTC
	cfg.MultiStatements = true
	cfg.InterpolateParams = true
	if cfg.Params == nil {
		cfg.Params = map[string]string{}
	}
	cfg.Params["time_zone"] = "'+00:00'"
	cfg.Params["transaction_isolation"] = "'READ-COMMITTED'"
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(32)
	db.SetMaxIdleConns(16)
	db.SetConnMaxLifetime(30 * time.Minute)
	return db, nil
}

func OpenPostgres(dsn string) (*sql.DB, error) {
	return sql.Open("pgx", dsn)
}

// Wait retries Ping until the database answers or ctx ends.
func Wait(ctx context.Context, db *sql.DB) error {
	for {
		err := db.PingContext(ctx)
		if err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("database not reachable: %w", err)
		case <-time.After(time.Second):
		}
	}
}

type dialect struct {
	create, insert, check string
	fs                    fs.FS
	dir                   string
}

var (
	mysqlDialect = dialect{
		create: "CREATE TABLE IF NOT EXISTS schema_migrations (version VARCHAR(255) PRIMARY KEY, applied_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6))",
		insert: "INSERT INTO schema_migrations (version) VALUES (?)",
		check:  "SELECT COUNT(*) FROM schema_migrations WHERE version = ?",
		fs:     migrations.MySQL, dir: "mysql",
	}
	postgresDialect = dialect{
		create: "CREATE TABLE IF NOT EXISTS schema_migrations (version TEXT PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())",
		insert: "INSERT INTO schema_migrations (version) VALUES ($1)",
		check:  "SELECT COUNT(*) FROM schema_migrations WHERE version = $1",
		fs:     migrations.Postgres, dir: "postgres",
	}
)

func MigrateMySQL(ctx context.Context, db *sql.DB) ([]string, error) {
	return migrate(ctx, db, mysqlDialect)
}

func MigratePostgres(ctx context.Context, db *sql.DB) ([]string, error) {
	return migrate(ctx, db, postgresDialect)
}

// Pending lists migrations not yet applied; readiness fails while any are.
func PendingMySQL(ctx context.Context, db *sql.DB) ([]string, error) {
	return pending(ctx, db, mysqlDialect)
}

func files(d dialect) ([]string, error) {
	entries, err := fs.ReadDir(d.fs, d.dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

func pending(ctx context.Context, db *sql.DB, d dialect) ([]string, error) {
	names, err := files(d)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, n := range names {
		var c int
		if err := db.QueryRowContext(ctx, d.check, n).Scan(&c); err != nil {
			return nil, err
		}
		if c == 0 {
			out = append(out, n)
		}
	}
	return out, nil
}

// migrate applies each pending file. MySQL DDL is not transactional, so a
// failed file is reported and must be fixed by hand before rerunning.
func migrate(ctx context.Context, db *sql.DB, d dialect) ([]string, error) {
	if _, err := db.ExecContext(ctx, d.create); err != nil {
		return nil, err
	}
	todo, err := pending(ctx, db, d)
	if err != nil {
		return nil, err
	}
	for _, n := range todo {
		body, err := fs.ReadFile(d.fs, d.dir+"/"+n)
		if err != nil {
			return nil, err
		}
		if _, err := db.ExecContext(ctx, string(body)); err != nil {
			return nil, fmt.Errorf("%s/%s: %w", d.dir, n, err)
		}
		if _, err := db.ExecContext(ctx, d.insert, n); err != nil {
			return nil, err
		}
	}
	return todo, nil
}
