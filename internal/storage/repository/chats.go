package repository

import (
	"database/sql"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/kitos7/tg-backup/internal/models"
)

type ChatRepository struct {
	db *sql.DB
}

func NewChatRepository(db *sql.DB) *ChatRepository {
	return &ChatRepository{db: db}
}

type CreateChatInput struct {
	AccountID      int
	TelegramChatID int64
	ChatType       string
	Title          string
	Username       *string
	MembersCount   *int
	AccessHash     *int64
}

func (r *ChatRepository) Create(input CreateChatInput) (*models.Chat, error) {
	query := squirrel.Insert("chats").
		Columns("account_id", "telegram_chat_id", "chat_type", "title", "username", "members_count", "access_hash").
		Values(input.AccountID, input.TelegramChatID, input.ChatType, input.Title, input.Username, input.MembersCount, input.AccessHash).
		PlaceholderFormat(squirrel.Dollar).
		RunWith(r.db)

	result, err := query.Exec()
	if err != nil {
		return nil, fmt.Errorf("insert chat: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get last insert id: %w", err)
	}

	return r.GetByID(int(id))
}

func (r *ChatRepository) GetByID(id int) (*models.Chat, error) {
	var chat models.Chat
	query := squirrel.Select(
		"id", "account_id", "telegram_chat_id", "chat_type", "title", "username",
		"members_count", "access_hash", "is_backup_enabled", "last_synced_at", "created_at",
	).
		From("chats").
		Where(squirrel.Eq{"id": id}).
		PlaceholderFormat(squirrel.Dollar).
		RunWith(r.db)

	err := query.QueryRow().Scan(
		&chat.ID, &chat.AccountID, &chat.TelegramChatID, &chat.ChatType, &chat.Title,
		&chat.Username, &chat.MembersCount, &chat.AccessHash, &chat.IsBackupEnabled, &chat.LastSyncedAt, &chat.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("chat not found")
		}
		return nil, fmt.Errorf("query chat: %w", err)
	}

	return &chat, nil
}

type ListChatsInput struct {
	AccountID     *int
	BackupEnabled *bool
	ChatType      *string
}

func (r *ChatRepository) List(input ListChatsInput) ([]*models.Chat, error) {
	baseQuery := squirrel.Select(
		"id", "account_id", "telegram_chat_id", "chat_type", "title", "username",
		"members_count", "access_hash", "is_backup_enabled", "last_synced_at", "created_at",
	).
		From("chats").
		OrderBy("title").
		PlaceholderFormat(squirrel.Dollar).
		RunWith(r.db)

	if input.AccountID != nil {
		baseQuery = baseQuery.Where(squirrel.Eq{"account_id": *input.AccountID})
	}
	if input.BackupEnabled != nil {
		baseQuery = baseQuery.Where(squirrel.Eq{"is_backup_enabled": *input.BackupEnabled})
	}
	if input.ChatType != nil {
		baseQuery = baseQuery.Where(squirrel.Eq{"chat_type": *input.ChatType})
	}

	rows, err := baseQuery.Query()
	if err != nil {
		return nil, fmt.Errorf("query chats: %w", err)
	}
	defer rows.Close()

	var chats []*models.Chat
	for rows.Next() {
		var chat models.Chat
		if err := rows.Scan(
			&chat.ID, &chat.AccountID, &chat.TelegramChatID, &chat.ChatType, &chat.Title,
			&chat.Username, &chat.MembersCount, &chat.AccessHash, &chat.IsBackupEnabled, &chat.LastSyncedAt, &chat.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan chat: %w", err)
		}
		chats = append(chats, &chat)
	}

	return chats, nil
}

type UpdateChatInput struct {
	ID              int
	IsBackupEnabled *bool
	LastSyncedAt    *string
}

func (r *ChatRepository) Update(input UpdateChatInput) error {
	updateBuilder := squirrel.Update("chats").
		PlaceholderFormat(squirrel.Dollar).
		RunWith(r.db)

	if input.IsBackupEnabled != nil {
		updateBuilder = updateBuilder.Set("is_backup_enabled", *input.IsBackupEnabled)
	}
	if input.LastSyncedAt != nil {
		updateBuilder = updateBuilder.Set("last_synced_at", *input.LastSyncedAt)
	}

	updateBuilder = updateBuilder.Where(squirrel.Eq{"id": input.ID})

	_, err := updateBuilder.Exec()
	if err != nil {
		return fmt.Errorf("update chat: %w", err)
	}

	return nil
}

// UpdateBackupEnabled updates the is_backup_enabled flag for a chat
func (r *ChatRepository) UpdateBackupEnabled(chatID int, enabled bool) error {
	query := squirrel.Update("chats").
		Set("is_backup_enabled", enabled).
		Where(squirrel.Eq{"id": chatID}).
		PlaceholderFormat(squirrel.Dollar).
		RunWith(r.db)

	_, err := query.Exec()
	if err != nil {
		return fmt.Errorf("update backup enabled: %w", err)
	}
	return nil
}
