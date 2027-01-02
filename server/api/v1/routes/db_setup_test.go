package routes

import (
	"testing"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
)

func TestBuildDBConfigFromEnv(t *testing.T) {
	t.Run("mysql default", func(t *testing.T) {
		t.Setenv("DB_DRIVER", "")
		t.Setenv("DB_DSN", "")
		t.Setenv("DB_AUTO_MIGRATE", "")
		t.Setenv("DB_USERNAME", "root")
		t.Setenv("DB_PASSWORD", "secret")
		t.Setenv("DB_HOST", "127.0.0.1")
		t.Setenv("DB_PORT", "3306")
		t.Setenv("DB_NAME", "products_db")

		cfg, err := buildDBConfigFromEnv()
		require.NoError(t, err)
		require.Equal(t, "mysql", cfg.SQLXDriver)
		require.Equal(t, goose.DialectMySQL, cfg.GooseDialect)
		require.True(t, cfg.AutoMigrate)
		require.Contains(t, cfg.DSN, "root:secret@tcp(127.0.0.1:3306)/products_db")
	})

	t.Run("postgres with sslmode and auto migrate disabled", func(t *testing.T) {
		t.Setenv("DB_DRIVER", "postgresql")
		t.Setenv("DB_DSN", "")
		t.Setenv("DB_AUTO_MIGRATE", "false")
		t.Setenv("DB_USERNAME", "pguser")
		t.Setenv("DB_PASSWORD", "pgpass")
		t.Setenv("DB_HOST", "localhost")
		t.Setenv("DB_PORT", "5432")
		t.Setenv("DB_NAME", "gas_db")
		t.Setenv("DB_SSLMODE", "require")

		cfg, err := buildDBConfigFromEnv()
		require.NoError(t, err)
		require.Equal(t, "pgx", cfg.SQLXDriver)
		require.Equal(t, goose.DialectPostgres, cfg.GooseDialect)
		require.False(t, cfg.AutoMigrate)
		require.Equal(t, "postgres://pguser:pgpass@localhost:5432/gas_db?sslmode=require", cfg.DSN)
	})

	t.Run("sqlite with DB_PATH", func(t *testing.T) {
		t.Setenv("DB_DRIVER", "sqlite")
		t.Setenv("DB_DSN", "")
		t.Setenv("DB_PATH", ":memory:")

		cfg, err := buildDBConfigFromEnv()
		require.NoError(t, err)
		require.Equal(t, "sqlite", cfg.SQLXDriver)
		require.Equal(t, goose.DialectSQLite3, cfg.GooseDialect)
		require.Equal(t, ":memory:", cfg.DSN)
	})

	t.Run("unsupported driver", func(t *testing.T) {
		t.Setenv("DB_DRIVER", "unknown_db")
		_, err := buildDBConfigFromEnv()
		require.Error(t, err)
	})
}

func TestSetupSQLDBConnection_SQLiteConnect(t *testing.T) {
	t.Setenv("DB_DRIVER", "sqlite")
	t.Setenv("DB_DSN", ":memory:")
	t.Setenv("DB_AUTO_MIGRATE", "false")

	dbConn, err := setupSQLDBConnection()
	require.NoError(t, err)
	defer func() {
		_ = dbConn.Close()
	}()

	require.NoError(t, dbConn.Ping())
}
