package db

import (
	"context"
	"database/sql"
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func TestResolveDialect(t *testing.T) {
	tests := []struct {
		input   string
		want    goose.Dialect
		wantErr bool
	}{
		{input: "mysql", want: goose.DialectMySQL},
		{input: " MySQL ", want: goose.DialectMySQL},
		{input: "mariadb", want: goose.DialectMySQL},
		{input: "postgres", want: goose.DialectPostgres},
		{input: "postgresql", want: goose.DialectPostgres},
		{input: "pgx", want: goose.DialectPostgres},
		{input: "pg", want: goose.DialectPostgres},
		{input: "sqlite", want: goose.DialectSQLite3},
		{input: "sqlite3", want: goose.DialectSQLite3},
		{input: "", wantErr: true},
		{input: "oracle", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			got, err := ResolveDialect(tc.input)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestMigrationsFS(t *testing.T) {
	fsys, err := MigrationsFS()
	require.NoError(t, err)

	entries, err := fs.ReadDir(fsys, ".")
	require.NoError(t, err)
	require.Len(t, entries, 3)
	require.Equal(t, "00001_create_products_table.sql", entries[0].Name())
	require.Equal(t, "00002_create_space_rows_table.sql", entries[1].Name())
	require.Equal(t, "00003_seed_data.sql", entries[2].Name())
}

func TestProviderLifecycleWithSQLite(t *testing.T) {
	ctx := context.Background()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	defer func() {
		_ = sqlDB.Close()
	}()

	testFS := fstest.MapFS{
		"00001_create_items.sql": &fstest.MapFile{
			Data: []byte(`-- +goose Up
-- +goose StatementBegin
CREATE TABLE items (id TEXT PRIMARY KEY, name TEXT NOT NULL);
-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS items;
-- +goose StatementEnd
`),
		},
		"00002_seed_items.sql": &fstest.MapFile{
			Data: []byte(`-- +goose Up
-- +goose StatementBegin
INSERT INTO items (id, name) VALUES ('item-1', 'Apple'), ('item-2', 'Banana');
-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DELETE FROM items WHERE id IN ('item-1', 'item-2');
-- +goose StatementEnd
`),
		},
	}

	provider, err := NewProviderWithFS("sqlite", sqlDB, testFS)
	require.NoError(t, err)

	results, err := provider.Up(ctx)
	require.NoError(t, err)
	require.Len(t, results, 2)

	statuses, err := provider.Status(ctx)
	require.NoError(t, err)
	require.Len(t, statuses, 2)
	for _, s := range statuses {
		require.Equal(t, goose.StateApplied, s.State)
	}

	var count int
	err = sqlDB.QueryRowContext(ctx, "SELECT COUNT(*) FROM items").Scan(&count)
	require.NoError(t, err)
	require.Equal(t, 2, count)

	// Re-running Up should be a no-op because goose_db_version tracks applied migrations.
	results, err = provider.Up(ctx)
	require.NoError(t, err)
	require.Empty(t, results)

	// Roll back migration 2 and re-apply via UpByOne.
	downRes, err := provider.Down(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(2), downRes.Source.Version)

	err = sqlDB.QueryRowContext(ctx, "SELECT COUNT(*) FROM items").Scan(&count)
	require.NoError(t, err)
	require.Equal(t, 0, count)

	upOneRes, err := provider.UpByOne(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(2), upOneRes.Source.Version)

	err = sqlDB.QueryRowContext(ctx, "SELECT COUNT(*) FROM items").Scan(&count)
	require.NoError(t, err)
	require.Equal(t, 2, count)

	// Revert all migrations (DownTo 0) and apply only migration 1 (UpTo 1).
	downAll, err := provider.DownTo(ctx, 0)
	require.NoError(t, err)
	require.Len(t, downAll, 2)

	upToOne, err := provider.UpTo(ctx, 1)
	require.NoError(t, err)
	require.Len(t, upToOne, 1)
}
