package database

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// The helpers below are for the few statements sqlc cannot hold: a table or a
// column known only at run time, or filters composed per request.

// Rows collects every row into T, matching columns to fields by name.
func Rows[T any](ctx context.Context, db Conn, sql string, args ...any) ([]T, error) {
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[T])
}

// Column collects a one-column result.
func Column[T any](ctx context.Context, db Conn, sql string, args ...any) ([]T, error) {
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[T])
}

// Value reads one value, and answers pgx.ErrNoRows without one.
func Value[T any](ctx context.Context, db Conn, sql string, args ...any) (T, error) {
	var out T
	err := db.QueryRow(ctx, sql, args...).Scan(&out)
	return out, err
}

// Exec answers how many rows a statement touched.
func Exec(ctx context.Context, db Conn, sql string, args ...any) (int64, error) {
	tag, err := db.Exec(ctx, sql, args...)
	return tag.RowsAffected(), err
}
