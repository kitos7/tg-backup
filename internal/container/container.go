package container

import (
	"database/sql"
	"log/slog"

	"github.com/kitos7/tg-backup/internal/backup"
	"github.com/kitos7/tg-backup/internal/config"
	"github.com/kitos7/tg-backup/internal/media"
	"github.com/kitos7/tg-backup/internal/storage/repository"
	"github.com/kitos7/tg-backup/internal/telegram"
)

// Container holds the application's dependencies.
type Container struct {
	DB                  *sql.DB
	AccountRepository   *repository.AccountRepository
	ChatRepository      *repository.ChatRepository
	Config              *config.Config
	MediaDownloader     *media.Downloader
	MediaFileRepository *repository.MediaFileRepository
	MessageRepository   *repository.MessageRepository
	Logger              *slog.Logger
	BackupExecutor      *backup.Executor
	ClientFactory       *telegram.ClientFactory
}
