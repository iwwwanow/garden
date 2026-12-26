package db

import (
	"context"
	"database/sql"
	"embed"
	"fmt"

	"github.com/pressly/goose/v3"
)

//go:embed worldmigrations/*.sql
var worldMigrationsFS embed.FS

// OpenWorldAndMigrate opens the world database and applies all pending embedded migrations.
func OpenWorldAndMigrate(ctx context.Context, path string) (*sql.DB, error) {
	sqlDB, err := Open(path)
	if err != nil {
		return nil, err
	}
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("ping world sqlite: %w", err)
	}
	if err := MigrateWorld(sqlDB); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return sqlDB, nil
}

// MigrateWorld applies embedded goose migrations to the world database.
// NOTE: goose package settings are global; keep garden and world migrations sequential.
func MigrateWorld(sqlDB *sql.DB) error {
	goose.SetLogger(goose.NopLogger())
	if err := goose.SetDialect("sqlite3"); err != nil {
		return fmt.Errorf("set goose dialect: %w", err)
	}
	goose.SetBaseFS(worldMigrationsFS)
	if err := goose.Up(sqlDB, "worldmigrations"); err != nil {
		return fmt.Errorf("apply world migrations: %w", err)
	}
	return nil
}
