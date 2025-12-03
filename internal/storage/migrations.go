package storage

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/pressly/goose/v3"

	_ "github.com/duckdb/duckdb-go/v2"

	"github.com/kitos7/tg-backup/pkg"
)

func RunMigrations(db *sql.DB) error {
	// Set dialect to "postgres" as DuckDB is PostgreSQL-compatible
	if err := goose.SetDialect("mysql"); err != nil {
		return fmt.Errorf("set dialect: %w", err)
	}

	// Get current working directory
	wd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}

	// Run migrations - use path from working directory
	migrationsPath := filepath.Join(pkg.MustFindProjectRootDown(wd), "internal/storage/migrations")
	fmt.Printf("Running migrations from: %s\n", migrationsPath)
	if err := goose.Up(db, migrationsPath, goose.WithNoVersioning()); err != nil {
		if errors.Is(err, goose.ErrNoNextVersion) {
			return nil
		}
		return fmt.Errorf("run migrations: %w", err)
	}

	return nil
}

type MigrateInput struct {
	DB    *sql.DB
	Steps *int
}

func Migrate(input MigrateInput) error {
	// Set dialect to "postgres" as DuckDB is PostgreSQL-compatible
	if err := goose.SetDialect("sqlite"); err != nil {
		return fmt.Errorf("set dialect: %w", err)
	}

	if input.Steps == nil {
		// Get absolute path to migrations directory
		migrationsPath, err := filepath.Abs("internal/storage/migrations")
		if err != nil {
			return fmt.Errorf("get migrations path: %w", err)
		}

		// Run all pending migrations
		if err := goose.Up(input.DB, migrationsPath); err != nil {
			return fmt.Errorf("migrate up: %w", err)
		}
	} else {
		// Get absolute path to migrations directory
		migrationsPath, err := filepath.Abs("internal/storage/migrations")
		if err != nil {
			return fmt.Errorf("get migrations path: %w", err)
		}

		// Run specific number of migrations (up or down)
		if *input.Steps > 0 {
			// Go up N times
			for i := 0; i < *input.Steps; i++ {
				if err := goose.Up(input.DB, migrationsPath); err != nil {
					return fmt.Errorf("migrate up step %d: %w", i+1, err)
				}
			}
		} else if *input.Steps < 0 {
			// Go down N times
			for i := 0; i < -*input.Steps; i++ {
				if err := goose.Down(input.DB, migrationsPath); err != nil {
					return fmt.Errorf("migrate down step %d: %w", i+1, err)
				}
			}
		}
	}

	return nil
}
