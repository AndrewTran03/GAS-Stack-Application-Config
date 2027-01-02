package db

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"strings"

	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var embeddedMigrations embed.FS

// ResolveDialect normalizes a driver or dialect string (MySQL, PostgreSQL, SQLite, or their common
// aliases) into the corresponding Goose database dialect.
func ResolveDialect(driver string) (goose.Dialect, error) {
	switch strings.ToLower(strings.TrimSpace(driver)) {
	case "mysql", "mariadb":
		return goose.DialectMySQL, nil
	case "postgres", "postgresql", "pgx", "pg":
		return goose.DialectPostgres, nil
	case "sqlite", "sqlite3":
		return goose.DialectSQLite3, nil
	default:
		return "", fmt.Errorf("unsupported database dialect %q (supported: MySQL, PostgreSQL, SQLite)", driver)
	}
}

// MigrationsFS returns the embedded SQL migrations filesystem rooted at db/migrations.
func MigrationsFS() (fs.FS, error) {
	subFS, err := fs.Sub(embeddedMigrations, "migrations")
	if err != nil {
		return nil, fmt.Errorf("unable to open embedded migrations directory: %w", err)
	}
	return subFS, nil
}

// NewProvider creates a Goose provider backed by the embedded SQL migrations for the given driver/dialect.
func NewProvider(driver string, sqlDB *sql.DB, opts ...goose.ProviderOption) (*goose.Provider, error) {
	fsys, err := MigrationsFS()
	if err != nil {
		return nil, err
	}
	return NewProviderWithFS(driver, sqlDB, fsys, opts...)
}

// NewProviderWithFS creates a Goose provider for the given driver/dialect using a custom fs.FS.
func NewProviderWithFS(
	driver string,
	sqlDB *sql.DB,
	fsys fs.FS,
	opts ...goose.ProviderOption,
) (*goose.Provider, error) {
	dialect, err := ResolveDialect(driver)
	if err != nil {
		return nil, err
	}

	provider, err := goose.NewProvider(dialect, sqlDB, fsys, opts...)
	if err != nil {
		return nil, fmt.Errorf("unable to initialize goose provider for %s: %w", dialect, err)
	}
	return provider, nil
}

// Up applies all pending embedded migrations for the given driver/dialect.
func Up(
	ctx context.Context,
	driver string,
	sqlDB *sql.DB,
	opts ...goose.ProviderOption,
) ([]*goose.MigrationResult, error) {
	provider, err := NewProvider(driver, sqlDB, opts...)
	if err != nil {
		return nil, err
	}
	return provider.Up(ctx)
}

// UpByOne applies a single pending embedded migration for the given driver/dialect.
func UpByOne(
	ctx context.Context,
	driver string,
	sqlDB *sql.DB,
	opts ...goose.ProviderOption,
) (*goose.MigrationResult, error) {
	provider, err := NewProvider(driver, sqlDB, opts...)
	if err != nil {
		return nil, err
	}
	return provider.UpByOne(ctx)
}

// UpTo applies embedded migrations up to (and including) the target version.
func UpTo(
	ctx context.Context,
	driver string,
	sqlDB *sql.DB,
	version int64,
	opts ...goose.ProviderOption,
) ([]*goose.MigrationResult, error) {
	provider, err := NewProvider(driver, sqlDB, opts...)
	if err != nil {
		return nil, err
	}
	return provider.UpTo(ctx, version)
}

// Down rolls back the most recently applied migration for the given driver/dialect.
func Down(
	ctx context.Context,
	driver string,
	sqlDB *sql.DB,
	opts ...goose.ProviderOption,
) (*goose.MigrationResult, error) {
	provider, err := NewProvider(driver, sqlDB, opts...)
	if err != nil {
		return nil, err
	}
	return provider.Down(ctx)
}

// DownTo rolls back migrations down to the specified version (0 reverts all migrations).
func DownTo(
	ctx context.Context,
	driver string,
	sqlDB *sql.DB,
	version int64,
	opts ...goose.ProviderOption,
) ([]*goose.MigrationResult, error) {
	provider, err := NewProvider(driver, sqlDB, opts...)
	if err != nil {
		return nil, err
	}
	return provider.DownTo(ctx, version)
}

// Status returns the status of all embedded migrations for the given driver/dialect.
func Status(
	ctx context.Context,
	driver string,
	sqlDB *sql.DB,
	opts ...goose.ProviderOption,
) ([]*goose.MigrationStatus, error) {
	provider, err := NewProvider(driver, sqlDB, opts...)
	if err != nil {
		return nil, err
	}
	return provider.Status(ctx)
}
