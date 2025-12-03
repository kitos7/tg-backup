//go:build wireinject
// +build wireinject

package container

import (
	"database/sql"
	"fmt"
	"log/slog"
	"os"

	"github.com/google/wire"

	"github.com/kitos7/tg-backup/internal/backup"
	"github.com/kitos7/tg-backup/internal/config"
	"github.com/kitos7/tg-backup/internal/media"
	"github.com/kitos7/tg-backup/internal/storage"
	"github.com/kitos7/tg-backup/internal/storage/repository"
	"github.com/kitos7/tg-backup/internal/telegram"
)

// ProvideDB creates and opens a database connection.
func ProvideDB(cfg *config.Config) (*sql.DB, func(), error) {
	// Ensure data directory exists
	if err := os.MkdirAll(cfg.DataDir, 0755); err != nil {
		return nil, nil, fmt.Errorf("create data directory: %w", err)
	}

	db, err := storage.Open(cfg.DataDir)
	if err != nil {
		return nil, nil, fmt.Errorf("open database: %w", err)
	}

	cleanup := func() {
		if db != nil {
			db.Close()
		}
	}

	return db, cleanup, nil
}

func provideConfig() (*config.Config, error) {
	return config.Load()
}

func provideLogger() *slog.Logger {
	return slog.Default()
}

// InitializeContainer builds the container with all dependencies using Wire.
func InitializeContainer() (*Container, func(), error) {
	wire.Build(
		ProvideDB,
		repository.NewAccountRepository,
		provideConfig,
		repository.NewMediaFileRepository,
		repository.NewMessageRepository,
		repository.NewChatRepository,
		provideLogger,
		media.NewDownloader,
		backup.NewExecutor,
		telegram.NewClientFactory,
		wire.Struct(new(Container), "*"),
	)
	return nil, nil, nil
}
