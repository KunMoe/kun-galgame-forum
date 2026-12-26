// Package sqllike picks the cheaper of LIKE and ILIKE.
package sqllike

import "strings"

// Op is LIKE for a keyword without letter case, which matches the same rows.
// ILIKE folds the whole column first: on production text a two-character
// Chinese keyword took 1,115 ms with it and 276 ms without, and searching was a
// fifth of all database time at the 2026-12-26 evening peak.
func Op(keyword string) string {
	if HasCase(keyword) {
		return "ILIKE"
	}
	return "LIKE"
}

func HasCase(keyword string) bool {
	return strings.ToLower(keyword) != strings.ToUpper(keyword)
}
