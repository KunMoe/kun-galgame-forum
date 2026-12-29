package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"

	"kun-galgame-api/pkg/config"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// This file lets the domains leave GORM one at a time, on one pool.

var pools sync.Map

// Gorm serves the domains not yet moved from the same pool.
func Gorm(pool *pgxpool.Pool) *gorm.DB {
	conn := stdlib.OpenDBFromPool(pool)
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: conn}), &gorm.Config{
		Logger:                 logger.Discard,
		SkipDefaultTransaction: true,
	})
	if err != nil {
		panic(err)
	}
	pools.Store(db.ConnPool, pool)
	return db
}

// PoolOf is the pool behind a GORM handle.
func PoolOf(db *gorm.DB) *pgxpool.Pool {
	if db == nil {
		return nil
	}
	pool, ok := pools.Load(db.ConnPool)
	if !ok {
		panic("database.PoolOf: this handle is a transaction, or was not opened by Gorm")
	}
	return pool.(*pgxpool.Pool)
}

// MustGorm opens the pool for a command that still speaks GORM.
func MustGorm(cfg config.DatabaseConfig) *gorm.DB {
	pool, err := Open(context.Background(), cfg)
	if err != nil {
		panic(err)
	}
	return Gorm(pool)
}

// ConnOf runs moved queries inside a transaction GORM began.
func ConnOf(tx *gorm.DB) Conn { return gormConn{tx.Statement.ConnPool} }

type gormConn struct{ gorm.ConnPool }

func (c gormConn) Exec(ctx context.Context, q string, args ...any) (pgconn.CommandTag, error) {
	res, err := c.ExecContext(ctx, q, args...)
	if err != nil {
		return pgconn.CommandTag{}, err
	}
	n, err := res.RowsAffected()
	return pgconn.NewCommandTag(fmt.Sprintf("UPDATE %d", n)), err
}

func (c gormConn) Query(ctx context.Context, q string, args ...any) (pgx.Rows, error) {
	rows, err := c.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	return gormRows{rows: rows}, nil
}

func (c gormConn) QueryRow(ctx context.Context, q string, args ...any) pgx.Row {
	return gormRow{c.QueryRowContext(ctx, q, args...)}
}

type gormRow struct{ *sql.Row }

func (r gormRow) Scan(dst ...any) error {
	err := r.Row.Scan(dst...)
	if errors.Is(err, sql.ErrNoRows) {
		return pgx.ErrNoRows
	}
	return err
}

// gormRows answers what generated code calls; the rest of pgx.Rows is nil.
type gormRows struct {
	pgx.Rows
	rows *sql.Rows
}

func (r gormRows) Next() bool            { return r.rows.Next() }
func (r gormRows) Scan(dst ...any) error { return r.rows.Scan(dst...) }
func (r gormRows) Err() error            { return r.rows.Err() }
func (r gormRows) Close()                { _ = r.rows.Close() }
