package routes

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"

	"github.com/AndrewTran03/GAS-Stack-Application-Config/server/db/migrations"
)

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

func buildMySQLConfigFromEnv() (mysql.Config, error) {
	loadEnvFile(".env", filepath.Join("server", ".env"))

	username := strings.TrimSpace(os.Getenv("DB_USERNAME"))
	password := os.Getenv("DB_PASSWORD")
	if username == "" || password == "" {
		return mysql.Config{}, fmt.Errorf("DB_USERNAME and DB_PASSWORD must be set in .env or environment")
	}

	cfg := mysql.NewConfig()
	cfg.User = username
	cfg.Passwd = password
	cfg.Net = "tcp"
	cfg.Addr = fmt.Sprintf(
		"%s:%s",
		envOrDefault("DB_HOST", "127.0.0.1"),
		envOrDefault("DB_PORT", "3306"),
	)
	cfg.DBName = envOrDefault("DB_NAME", "products_db")
	cfg.ParseTime = true
	cfg.Loc = time.UTC
	return *cfg, nil
}

func setupSQLDBConnection() (*sqlx.DB, error) {
	cfg, err := buildMySQLConfigFromEnv()
	if err != nil {
		return nil, err
	}

	dbConn, err := sqlx.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("unable to open database connection: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if pingErr := dbConn.PingContext(ctx); pingErr != nil {
		_ = dbConn.Close()
		return nil, fmt.Errorf("unable to ping MySQL (%s/%s): %w", cfg.Addr, cfg.DBName, pingErr)
	}

	for _, stmt := range []string{
		migrations.UpSQL(migrations.CreateProductsTableSQL),
		migrations.UpSQL(migrations.CreateSpaceRowsTableSQL),
	} {
		if _, execErr := dbConn.ExecContext(ctx, stmt); execErr != nil {
			_ = dbConn.Close()
			return nil, fmt.Errorf("unable to run database migration: %w", execErr)
		}
	}

	fmt.Printf("Connected to MySQL database %s at %s\n", cfg.DBName, cfg.Addr)
	return dbConn, nil
}
