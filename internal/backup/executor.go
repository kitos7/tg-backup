package backup

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"github.com/kitos7/tg-backup/internal/config"
	"github.com/kitos7/tg-backup/internal/errors"
	"github.com/kitos7/tg-backup/internal/media"
	"github.com/kitos7/tg-backup/internal/models"
	"github.com/kitos7/tg-backup/internal/storage/repository"
	"github.com/kitos7/tg-backup/internal/telegram"
)

type ExecutorInput struct {
	Config     *config.Config
	Account    *models.Account
	DB         *sql.DB
	BatchSize  int
	OnProgress func(progress Progress) error
}

// BackupSummary contains results of a backup operation
type BackupSummary struct {
	ChatsTotal     int
	ChatsSucceeded int
	ChatsFailed    int
	MessagesTotal  int
	MessagesNew    int
	ChatResults    []ChatResult
	Duration       time.Duration
}

// ChatResult contains per-chat backup outcome
type ChatResult struct {
	ChatID        int
	ChatTitle     string
	Success       bool
	MessagesFound int
	MessagesNew   int
	Error         error
}

// Progress represents backup progress information
type Progress struct {
	ChatsTotal     int
	ChatsProcessed int
	CurrentChat    string
	MessagesTotal  int
	MessagesNew    int
}

// Executor orchestrates the backup process for an account
type Executor struct {
	cfg             *config.Config
	messageRepo     *repository.MessageRepository
	chatRepo        *repository.ChatRepository
	batchSize       int
	mediaDownloader *media.Downloader
}

func NewExecutor(cfg *config.Config, messageRepo *repository.MessageRepository, chatRepo *repository.ChatRepository, mediaDownloader *media.Downloader) *Executor {
	return &Executor{cfg: cfg, messageRepo: messageRepo, chatRepo: chatRepo, batchSize: cfg.BatchSize, mediaDownloader: mediaDownloader}
}

// Run executes the backup process
func (e *Executor) Run(
	ctx context.Context,
	client *telegram.Client,
	account *models.Account,
	onProgress func(progress Progress) error,
) (*BackupSummary, error) {
	startTime := time.Now()

	// 1. Get enabled chats
	enabledChats, err := e.getEnabledChats(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("get enabled chats: %w", err)
	}

	if len(enabledChats) == 0 {
		return nil, errors.ErrNoChatsEnabled
	}

	// 2. Initialize summary
	summary := &BackupSummary{
		ChatsTotal:  len(enabledChats),
		ChatResults: make([]ChatResult, 0, len(enabledChats)),
	}

	_, err = e.initializeCache(initializeCacheInput{
		ctx:          ctx,
		enabledChats: enabledChats,
		client:       client,
	})
	if err != nil {
		return nil, fmt.Errorf("initialize chat cache: %w", err)
	}

	// 4. Process each chat
	for i, chat := range enabledChats {
		// Check context before processing each chat
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		result := e.processChat(ctx, chat, client)
		summary.ChatResults = append(summary.ChatResults, result)

		if result.Success {
			summary.ChatsSucceeded++
			summary.MessagesTotal += result.MessagesFound
			summary.MessagesNew += result.MessagesNew
		} else {
			summary.ChatsFailed++
		}

		// Call progress callback
		if onProgress != nil {
			if err = onProgress(Progress{
				ChatsTotal:     len(enabledChats),
				ChatsProcessed: i + 1,
				CurrentChat:    chat.Title,
				MessagesTotal:  summary.MessagesTotal,
				MessagesNew:    summary.MessagesNew,
			}); err != nil {
				return nil, fmt.Errorf("progress callback: %w", err)
			}
		}
	}

	summary.Duration = time.Since(startTime)
	return summary, nil
}

// getEnabledChats returns all chats with backup enabled for the account
func (e *Executor) getEnabledChats(ctx context.Context, account *models.Account) ([]*models.Chat, error) {
	backupEnabled := true

	return e.chatRepo.List(repository.ListChatsInput{
		AccountID:     &account.ID,
		BackupEnabled: &backupEnabled,
	})
}

// initializeCacheInput holds input parameters for cache initialization
type initializeCacheInput struct {
	ctx          context.Context
	enabledChats []*models.Chat
	account      *models.Account
	client       *telegram.Client
}

// initializeCache seeds the client cache from DB and syncs if needed.
// Returns true if sync was performed, false if DB data was sufficient.
func (e *Executor) initializeCache(input initializeCacheInput) (bool, error) {
	// Check if all enabled chats have complete data
	needsSync := false
	seedChats := make([]telegram.SeedChat, 0, len(input.enabledChats))

	for _, chat := range input.enabledChats {
		if chat.AccessHash == nil {
			// Missing AccessHash - need full sync
			needsSync = true
			break
		}

		// Chat has complete data - prepare for seeding
		seedChats = append(seedChats, telegram.SeedChat{
			TelegramChatID: chat.TelegramChatID,
			ChatType:       chat.ChatType,
			Title:          chat.Title,
			Username:       ptrToString(chat.Username),
			MembersCount:   ptrToInt(chat.MembersCount),
			AccessHash:     *chat.AccessHash,
		})
	}

	if needsSync {
		// Sync from Telegram - this updates both cache and DB
		_, err := input.client.GetChats(input.ctx, nil)
		if err != nil {
			return false, fmt.Errorf("sync chats from telegram: %w", err)
		}
		return true, nil
	}

	// Seed cache from DB data
	input.client.SeedCacheFromChats(seedChats)
	return false, nil
}

// Helper to convert *string to string
func ptrToString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// Helper to convert *int to int
func ptrToInt(i *int) int {
	if i == nil {
		return 0
	}
	return *i
}

// processChat processes a single chat and returns the result
func (e *Executor) processChat(
	ctx context.Context,
	chat *models.Chat,
	client *telegram.Client,
) ChatResult {
	result := ChatResult{
		ChatID:    chat.ID,
		ChatTitle: chat.Title,
		Success:   false,
	}

	// Get last message ID
	lastMessageID, err := e.messageRepo.GetLastMessageID(chat.ID)
	if err != nil {
		result.Error = fmt.Errorf("get last message id: %w", err)
		return result
	}

	// Get messages from Telegram
	reader, err := client.GetMessages(ctx, telegram.MessageReaderInput{
		ChatID:  chat.TelegramChatID,
		AfterID: lastMessageID,
	})
	if err != nil {
		result.Error = fmt.Errorf("get messages: %w", err)
		return result
	}

	// Fetch messages
	batch, err := reader.Next(ctx)
	if err != nil {
		result.Error = fmt.Errorf("fetch messages: %w", err)
		return result
	}

	messages := batch.Messages
	result.MessagesFound = len(messages)
	if result.MessagesFound == 0 {
		result.Success = true
		return result
	}

	// Convert to repository inputs
	messageInputs := make([]repository.CreateMessageInput, 0, len(messages))
	for _, msg := range messages {
		messageInputs = append(messageInputs, repository.CreateMessageInput{
			ChatID:  chat.ID,
			Message: msg,
		})
	}

	// Save messages
	messagesNew, err := e.messageRepo.CreateBatch(ctx, messageInputs)
	if err != nil {
		result.Error = fmt.Errorf("create message batch: %w", err)
		return result
	}

	result.MessagesNew = messagesNew

	// Download media for new messages with media
	if messagesNew > 0 {
		var messageIDs []int
		for _, msgInput := range messageInputs {
			if msgInput.Message.Media != nil {
				savedMsg, err := e.messageRepo.GetByTelegramID(chat.ID, msgInput.Message.ID)
				if err == nil && savedMsg != nil {
					messageIDs = append(messageIDs, savedMsg.ID)
				}
			}
		}

		if len(messageIDs) > 0 {
			downloadResult, err := e.mediaDownloader.DownloadBatch(ctx, media.DownloadBatchInput{
				ChatID:     chat.TelegramChatID,
				MessageIDs: messageIDs,
			}, client)
			if err != nil {
				slog.Warn("media download batch failed",
					"chat_id", chat.ID,
					"error", err,
				)
			} else if len(downloadResult.Errors) > 0 {
				for _, de := range downloadResult.Errors {
					slog.Warn("media file download failed",
						"chat_id", chat.ID,
						"message_id", de.MessageID,
						"error", de.Error,
					)
				}
			}
		}
	}

	result.Success = true
	return result
}
