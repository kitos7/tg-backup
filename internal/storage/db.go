package storage

import (
	"database/sql"
	"fmt"
	"path/filepath"

	_ "github.com/duckdb/duckdb-go/v2"
)

func Open(dataDir string) (*sql.DB, error) {
	dbPath := filepath.Join(dataDir, "tg-backup.duckdb")

	db, err := sql.Open("duckdb", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping database: %w", err)
	}

	// DuckDB doesn't need connection pool limitations like SQLite

	return db, nil
}
