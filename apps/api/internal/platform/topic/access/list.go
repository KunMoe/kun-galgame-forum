package access

// SharedListPredicate is what a list anyone may open can show of a topic. Role
// and user grants never make a topic visible in one.
func SharedListPredicate(table string, authenticated bool) string {
	column := "access_scope"
	if table != "" {
		column = table + "." + column
	}
	if authenticated {
		return column + " IN ('public','login')"
	}
	return column + " = 'public'"
}
