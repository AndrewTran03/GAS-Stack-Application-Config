package migrations

import (
	_ "embed"
	"strings"
)

//go:embed 00001_create_products_table.sql
var CreateProductsTableSQL string

//go:embed 00002_create_space_rows_table.sql
var CreateSpaceRowsTableSQL string

// UpSQL extracts only the `-- +goose Up` SQL statements from an embedded migration.
func UpSQL(migration string) string {
	var b strings.Builder
	isInUpSection := true

	for _, line := range strings.Split(migration, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "-- +goose Down") {
			break
		}
		if strings.HasPrefix(trimmed, "-- +goose Up") {
			isInUpSection = true
			continue
		}
		if strings.HasPrefix(trimmed, "-- +goose ") {
			continue
		}
		if isInUpSection {
			b.WriteString(line)
			b.WriteByte('\n')
		}
	}

	return strings.TrimSpace(b.String())
}
