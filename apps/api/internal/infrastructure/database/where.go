package database

import (
	"strconv"
	"strings"
)

// Where composes the conditions of a list whose filters are chosen per request.
// A `?` in a condition takes the next argument, so no value is ever written
// into the statement; only fixed text may be.
type Where struct {
	conds []string
	args  []any
}

func (w *Where) And(cond string, args ...any) {
	w.conds = append(w.conds, "("+w.Bind(cond, args...)+")")
}

// Bind numbers the placeholders of a fragment that goes elsewhere in the
// statement: a LIMIT, or an ORDER BY that compares with a value.
func (w *Where) Bind(fragment string, args ...any) string {
	var b strings.Builder
	for _, arg := range args {
		before, after, ok := strings.Cut(fragment, "?")
		if !ok {
			panic("database.Where: more arguments than placeholders")
		}
		w.args = append(w.args, arg)
		b.WriteString(before + "$" + strconv.Itoa(len(w.args)))
		fragment = after
	}
	if strings.Contains(fragment, "?") {
		panic("database.Where: more placeholders than arguments")
	}
	b.WriteString(fragment)
	return b.String()
}

// SQL is the WHERE clause, or nothing when no condition was added.
func (w *Where) SQL() string {
	if len(w.conds) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(w.conds, " AND ")
}

func (w *Where) Args() []any { return w.args }
