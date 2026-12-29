package database_test

import (
	"context"
	"slices"
	"testing"
	"testing/fstest"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/infrastructure/database/testdb"

	"github.com/jackc/pgx/v5/pgxpool"
)

func scratchSchema(t *testing.T, name string) *pgxpool.Pool {
	t.Helper()
	base := testdb.Open(t)
	testdb.Exec(t, base, `DROP SCHEMA IF EXISTS `+name+` CASCADE`)
	testdb.Exec(t, base, `CREATE SCHEMA `+name)
	t.Cleanup(func() { testdb.Exec(t, base, `DROP SCHEMA `+name+` CASCADE`) })
	cfg := base.Config().Copy()
	cfg.ConnConfig.RuntimeParams["search_path"] = name
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	testdb.Exec(t, pool, `CREATE TABLE _migrations (id serial PRIMARY KEY, name varchar(255) NOT NULL UNIQUE,
		applied_at timestamp NOT NULL DEFAULT now())`)
	return pool
}

func migrator(t *testing.T, pool *pgxpool.Pool) *database.Migrator {
	t.Helper()
	m, err := database.NewMigrator(pool, fstest.MapFS{
		"240_baseline.sql": {Data: []byte("-- +goose Up\nSELECT 1/0;\n")},
		"241_next.sql":     {Data: []byte("-- +goose Up\nCREATE TABLE next (id int);\n")},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = m.Close() })
	return m
}

// A database the old runner built must never run the baseline: it would create
// tables that hold data.
func TestMigratorAdoptsTheOldLedger(t *testing.T) {
	ctx := context.Background()
	pool := scratchSchema(t, "adopt_ledger")
	testdb.Exec(t, pool, `INSERT INTO _migrations (name) VALUES ('000_baseline'), ('240_user_content_indexes')`)
	m := migrator(t, pool)
	for range 2 {
		if _, err := m.Up(ctx); err != nil {
			t.Fatal(err)
		}
	}
	versions, err := database.Column[int64](ctx, pool, `SELECT version_id FROM goose_db_version ORDER BY version_id`)
	if err != nil || !slices.Equal(versions, []int64{0, 240, 241}) {
		t.Fatalf("versions = %v, %v", versions, err)
	}
	if !testdb.Get[bool](t, pool, `SELECT to_regclass('next') IS NOT NULL`) {
		t.Fatal("the pending migration did not run")
	}
}

func TestMigratorRefusesAHalfMigratedDatabase(t *testing.T) {
	pool := scratchSchema(t, "adopt_partial")
	testdb.Exec(t, pool, `INSERT INTO _migrations (name) VALUES ('000_baseline'), ('239_annual_recap_drop_share_token')`)
	if _, err := migrator(t, pool).Up(context.Background()); err == nil {
		t.Fatal("a database without migration 240 was taken for one that has it")
	}
	if testdb.Get[bool](t, pool, `SELECT to_regclass('goose_db_version') IS NOT NULL`) {
		t.Fatal("a refused database was given a ledger")
	}
}
