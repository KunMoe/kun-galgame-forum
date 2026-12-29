// Package database opens the PostgreSQL pool and applies the migrations.
package database

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"kun-galgame-api/internal/infrastructure/sitetime"
	"kun-galgame-api/pkg/config"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Conn is a pool or a transaction. It is what sqlc's generated packages take,
// so one transaction can span the queries of several domains.
type Conn interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

func Open(ctx context.Context, cfg config.DatabaseConfig) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("database: %w", err)
	}
	params := poolCfg.ConnConfig.RuntimeParams
	if params["timezone"] == "" && params["TimeZone"] == "" {
		params["timezone"] = sitetime.Zone
	}
	poolCfg.MaxConns = int32(max(cfg.MaxOpenConns, 1))
	poolCfg.MaxConnLifetime = time.Duration(cfg.ConnMaxLifetime) * time.Second
	poolCfg.MaxConnIdleTime = 5 * time.Minute
	poolCfg.ConnConfig.Tracer = queryTracer{}
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("database: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database: %w", err)
	}
	return pool, nil
}

// Beginner is a pool, or a transaction that answers with a savepoint.
type Beginner interface {
	Begin(context.Context) (pgx.Tx, error)
}

// InTx runs fn in one transaction, committed when fn returns nil.
func InTx(ctx context.Context, db Beginner, fn func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, db, fn)
}

// NoRows reports that a :one query found nothing.
func NoRows(err error) bool { return errors.Is(err, pgx.ErrNoRows) }

// IsUniqueViolation reports that a write lost to a unique key.
func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation
}

// MustOpen is Open for a command, which has nothing to do without a database.
func MustOpen(ctx context.Context, cfg config.DatabaseConfig) *pgxpool.Pool {
	pool, err := Open(ctx, cfg)
	if err != nil {
		slog.Error("连接数据库失败", "error", err)
		os.Exit(1)
	}
	return pool
}
