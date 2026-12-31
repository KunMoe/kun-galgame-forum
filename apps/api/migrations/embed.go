// Package migrations holds the schema as goose migrations, embedded in every
// binary that needs them. 240 is the baseline; numbers below it belong to the
// runner goose replaced and are named by code and documents.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
