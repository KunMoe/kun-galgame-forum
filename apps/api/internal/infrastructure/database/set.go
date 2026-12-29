package database

import (
	"context"
	"maps"
	"slices"
	"strings"
)

// SQL is an expression to write into a statement as it stands.
type SQL string

const Now SQL = `now()`

// Update writes the given columns of the rows w selects and answers how many it
// changed. The names come from code, never from a request.
func Update(ctx context.Context, db Conn, table string, columns map[string]any, w Where) (int64, error) {
	sets := make([]string, 0, len(columns))
	for _, name := range slices.Sorted(maps.Keys(columns)) {
		if expr, ok := columns[name].(SQL); ok {
			sets = append(sets, name+` = `+string(expr))
			continue
		}
		sets = append(sets, w.Bind(name+` = ?`, columns[name]))
	}
	return Exec(ctx, db, `UPDATE `+table+` SET `+strings.Join(sets, `, `)+w.SQL(), w.Args()...)
}

// UpdateColumns is Update for the one row with this id.
func UpdateColumns(ctx context.Context, db Conn, table string, id any, columns map[string]any) (int64, error) {
	var w Where
	w.And(`id = ?`, id)
	return Update(ctx, db, table, columns, w)
}
