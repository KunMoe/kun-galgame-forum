package database

import (
	"context"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// UpdateColumns writes the given columns of one row and answers how many rows
// it found. The names come from code, never from a request.
func UpdateColumns(ctx context.Context, db Conn, table string, id any, columns map[string]any) (int64, error) {
	args := []any{id}
	sets := make([]string, 0, len(columns))
	for _, name := range slices.Sorted(maps.Keys(columns)) {
		args = append(args, columns[name])
		sets = append(sets, name+` = $`+strconv.Itoa(len(args)))
	}
	return Exec(ctx, db, `UPDATE `+table+` SET `+strings.Join(sets, `, `)+` WHERE id = $1`, args...)
}
