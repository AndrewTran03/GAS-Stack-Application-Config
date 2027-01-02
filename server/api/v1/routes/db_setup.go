package routes

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"

	"github.com/AndrewTran03/GAS-Stack-Application-Config/server/db"
	"github.com/AndrewTran03/GAS-Stack-Application-Config/server/internal/services/log"
)

type dbConfig struct {
	Driver       string
	SQLXDriver   string
	GooseDialect goose.Dialect
	DSN          string
	Target       string
	AutoMigrate  bool
}

func loadEnvFile(paths ...string) {
	for _, envPath := range paths {
		file, err := os.Open(envPath)
		if err != nil {
			continue
		}

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}

			key, rawVal, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}

			key = strings.TrimSpace(key)
			val := strings.TrimSpace(rawVal)
			val = strings.Trim(val, `"'`)

			if key != "" && os.Getenv(key) == "" {
				_ = os.Setenv(key, val)
			}
		}

		_ = file.Close()
		return
	}
}

func envOrDefault(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func parseBoolEnv(key string, fallback bool) bool {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	isEnabled, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return isEnabled
}

func buildMySQLDSNFromEnv() (dsn, target string, err error) {
	username := strings.TrimSpace(os.Getenv("DB_USERNAME"))
	password := os.Getenv("DB_PASSWORD")
	if username == "" || password == "" {
		return "", "", fmt.Errorf("DB_USERNAME and DB_PASSWORD must be set in .env or environment")
	}

	cfg := mysql.NewConfig()
	cfg.User = username
	cfg.Passwd = password
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort(
		envOrDefault("DB_HOST", "127.0.0.1"),
		envOrDefault("DB_PORT", "3306"),
	)
	cfg.DBName = envOrDefault("DB_NAME", "products_db")
	cfg.ParseTime = true
	cfg.Loc = time.UTC
	return cfg.FormatDSN(), fmt.Sprintf("%s/%s", cfg.Addr, cfg.DBName), nil
}

func buildPostgresDSNFromEnv() (dsn, target string, err error) {
	username := strings.TrimSpace(os.Getenv("DB_USERNAME"))
	password := os.Getenv("DB_PASSWORD")
	if username == "" || password == "" {
		return "", "", fmt.Errorf("DB_USERNAME and DB_PASSWORD must be set in .env or environment")
	}

	host := envOrDefault("DB_HOST", "127.0.0.1")
	port := envOrDefault("DB_PORT", "5432")
	dbName := envOrDefault("DB_NAME", "products_db")
	sslMode := envOrDefault("DB_SSLMODE", "disable")

	query := url.Values{}
	query.Set("sslmode", sslMode)

	u := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(username, password),
		Host:     net.JoinHostPort(host, port),
		Path:     "/" + dbName,
		RawQuery: query.Encode(),
	}
	return u.String(), fmt.Sprintf("%s/%s", u.Host, dbName), nil
}

func buildDBConfigFromEnv() (dbConfig, error) {
	loadEnvFile(".env", filepath.Join("server", ".env"))

	rawDriver := envOrDefault("DB_DRIVER", "mysql")
	dialect, err := db.ResolveDialect(rawDriver)
	if err != nil {
		return dbConfig{}, err
	}

	cfg := dbConfig{
		Driver:       rawDriver,
		GooseDialect: dialect,
		AutoMigrate:  parseBoolEnv("DB_AUTO_MIGRATE", true),
	}

	customDSN := strings.TrimSpace(os.Getenv("DB_DSN"))

	switch dialect {
	case goose.DialectMySQL:
		cfg.SQLXDriver = "mysql"
		if customDSN != "" {
			cfg.DSN = customDSN
			cfg.Target = "custom-mysql-dsn"
			return cfg, nil
		}
		dsn, target, dsnErr := buildMySQLDSNFromEnv()
		if dsnErr != nil {
			return dbConfig{}, dsnErr
		}
		cfg.DSN = dsn
		cfg.Target = target
		return cfg, nil

	case goose.DialectPostgres:
		cfg.SQLXDriver = "pgx"
		if customDSN != "" {
			cfg.DSN = customDSN
			cfg.Target = "custom-postgres-dsn"
			return cfg, nil
		}
		dsn, target, dsnErr := buildPostgresDSNFromEnv()
		if dsnErr != nil {
			return dbConfig{}, dsnErr
		}
		cfg.DSN = dsn
		cfg.Target = target
		return cfg, nil

	case goose.DialectSQLite3:
		cfg.SQLXDriver = "sqlite"
		if customDSN != "" {
			cfg.DSN = customDSN
			cfg.Target = customDSN
			return cfg, nil
		}
		dbPath := envOrDefault("DB_PATH", envOrDefault("DB_NAME", "products.db"))
		cfg.DSN = dbPath
		cfg.Target = dbPath
		return cfg, nil

	default:
		if customDSN == "" {
			return dbConfig{}, fmt.Errorf("DB_DSN must be set for database driver %q", rawDriver)
		}
		cfg.SQLXDriver = string(dialect)
		cfg.DSN = customDSN
		cfg.Target = fmt.Sprintf("custom-%s-dsn", dialect)
		return cfg, nil
	}
}

func setupSQLDBConnection() (*sqlx.DB, error) {
	ctx := context.Background()
	cfg, err := buildDBConfigFromEnv()
	if err != nil {
		return nil, err
	}

	dbConn, err := sqlx.Open(cfg.SQLXDriver, cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("unable to open %s database connection: %w", cfg.GooseDialect, err)
	}

	pingCtx, pingCancel := context.WithTimeout(ctx, 3*time.Second)
	defer pingCancel()

	if pingErr := dbConn.PingContext(pingCtx); pingErr != nil {
		_ = dbConn.Close()
		return nil, fmt.Errorf("unable to ping %s database (%s): %w", cfg.GooseDialect, cfg.Target, pingErr)
	}

	if cfg.AutoMigrate {
		migCtx, migCancel := context.WithTimeout(ctx, 30*time.Second)
		defer migCancel()

		results, migErr := db.Up(migCtx, string(cfg.GooseDialect), dbConn.DB)
		if migErr != nil {
			_ = dbConn.Close()
			return nil, fmt.Errorf("unable to run %s database migrations: %w", cfg.GooseDialect, migErr)
		}

		log.Info(
			ctx,
			"Applied embedded Goose database migrations",
			slog.String("dialect", string(cfg.GooseDialect)),
			slog.Int("applied_count", len(results)),
		)
	}

	log.Info(
		ctx,
		"Connected to SQL database",
		slog.String("dialect", string(cfg.GooseDialect)),
		slog.String("target", cfg.Target),
	)
	return dbConn, nil
}
