package database

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	goosedb "github.com/pressly/goose/v3/database"
	"github.com/pressly/goose/v3/lock"
)

// Migrator applies the goose migrations of one filesystem to one database.
type Migrator struct {
	db       *sql.DB
	provider *goose.Provider
}

func NewMigrator(pool *pgxpool.Pool, fsys fs.FS) (*Migrator, error) {
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	db := stdlib.OpenDBFromPool(pool)
	provider, err := goose.NewProvider(goose.DialectPostgres, db, fsys, goose.WithSessionLocker(locker))
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return &Migrator{db: db, provider: provider}, nil
}

func (m *Migrator) Close() error { return m.db.Close() }

func (m *Migrator) Up(ctx context.Context) ([]*goose.MigrationResult, error) {
	if err := m.adoptLedger(ctx); err != nil {
		return nil, err
	}
	return m.provider.Up(ctx)
}

func (m *Migrator) Down(ctx context.Context) (*goose.MigrationResult, error) {
	if err := m.adoptLedger(ctx); err != nil {
		return nil, err
	}
	return m.provider.Down(ctx)
}

func (m *Migrator) Status(ctx context.Context) ([]*goose.MigrationStatus, error) {
	if err := m.adoptLedger(ctx); err != nil {
		return nil, err
	}
	return m.provider.Status(ctx)
}

// Baseline is the version the schema was folded into. The runner goose replaced
// must have applied everything up to it.
const Baseline int64 = 240

const lastOldMigration = "240_user_content_indexes"

// adoptLedger marks the baseline as applied the first time goose meets a
// database the old runner built: run on one, the baseline would create tables
// that hold data. The old _migrations stays: an image rolled back to before
// goose still reads it.
func (m *Migrator) adoptLedger(ctx context.Context) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("adopt ledger: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext('kungal.adopt_ledger'))`); err != nil {
		return fmt.Errorf("adopt ledger: %w", err)
	}
	var pending bool
	if err := tx.QueryRowContext(ctx, `SELECT to_regclass('_migrations') IS NOT NULL AND to_regclass($1) IS NULL`,
		goose.DefaultTablename).Scan(&pending); err != nil {
		return fmt.Errorf("adopt ledger: %w", err)
	}
	if !pending {
		return nil
	}
	var complete bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM _migrations WHERE name = $1)`, lastOldMigration).Scan(&complete); err != nil {
		return fmt.Errorf("adopt ledger: %w", err)
	}
	if !complete {
		return fmt.Errorf("adopt ledger: this database stops before %s; bring it there with the runner at 04357bdf0 first", lastOldMigration)
	}
	store, err := goosedb.NewStore(goosedb.DialectPostgres, goose.DefaultTablename)
	if err != nil {
		return fmt.Errorf("adopt ledger: %w", err)
	}
	if err := store.CreateVersionTable(ctx, tx); err != nil {
		return fmt.Errorf("adopt ledger: %w", err)
	}
	for _, v := range []int64{0, Baseline} {
		if err := store.Insert(ctx, tx, goosedb.InsertRequest{Version: v}); err != nil {
			return fmt.Errorf("adopt ledger: version %d: %w", v, err)
		}
	}
	return tx.Commit()
}
