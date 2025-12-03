package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/kitos7/tg-backup/internal/models"
	"github.com/kitos7/tg-backup/internal/telegram"
)

// MessageRepository handles CRUD operations for messages
type MessageRepository struct {
	db *sql.DB
}

// NewMessageRepository creates a new message repository
func NewMessageRepository(db *sql.DB) *MessageRepository {
	return &MessageRepository{db: db}
}

// CreateMessageInput defines parameters for creating a message
type CreateMessageInput struct {
	ChatID  int
	Message telegram.Message
}

// ListMessagesInput defines parameters for listing messages
type ListMessagesInput struct {
	ChatID *int
	Limit  int
	Offset int
}

// Create saves a single message to the database
func (r *MessageRepository) Create(input CreateMessageInput) (*models.Message, error) {
	// Serialize the telegram.Message to JSON
	rawJSON, err := json.Marshal(input.Message)
	if err != nil {
		return nil, fmt.Errorf("marshal message to JSON: %w", err)
	}

	query := squirrel.Insert("messages").
		Columns("chat_id", "telegram_message_id", "raw_json", "message_date", "has_media").
		Values(input.ChatID, input.Message.ID, string(rawJSON), input.Message.Date, boolToInt(input.Message.Media != nil)).
		PlaceholderFormat(squirrel.Dollar).
		RunWith(r.db)

	result, err := query.Exec()
	if err != nil {
		return nil, fmt.Errorf("insert message: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get last insert id: %w", err)
	}

	return r.GetByID(int(id))
}

// CreateBatch saves multiple messages in a single transaction
// Returns the number of successfully inserted messages
func (r *MessageRepository) CreateBatch(ctx context.Context, messages []CreateMessageInput) (int, error) {
	if len(messages) == 0 {
		return 0, nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO messages (chat_id, telegram_message_id, raw_json, message_date, has_media)
		VALUES (?, ?, ?, ?, ?)
	`)
	if err != nil {
		return 0, fmt.Errorf("prepare statement: %w", err)
	}
	defer stmt.Close()

	inserted := 0
	for _, msg := range messages {
		// Serialize the telegram.Message to JSON
		rawJSON, err := json.Marshal(msg.Message)
		if err != nil {
			// Skip messages that can't be serialized
			continue
		}

		_, err = stmt.Exec(
			msg.ChatID,
			msg.Message.ID,
			string(rawJSON),
			msg.Message.Date,
			boolToInt(msg.Message.Media != nil),
		)
		if err != nil {
			// Skip duplicates (UNIQUE constraint violation)
			// Continue with next message
			continue
		}
		inserted++
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit transaction: %w", err)
	}

	return inserted, nil
}

// GetLastMessageID returns the highest telegram_message_id for a chat
// Returns 0 if no messages exist
func (r *MessageRepository) GetLastMessageID(chatID int) (int, error) {
	var lastID sql.NullInt64
	query := squirrel.Select("MAX(telegram_message_id)").
		From("messages").
		Where(squirrel.Eq{"chat_id": chatID}).
		PlaceholderFormat(squirrel.Dollar).
		RunWith(r.db)

	err := query.QueryRow().Scan(&lastID)
	if err != nil {
		return 0, fmt.Errorf("query last message id: %w", err)
	}

	if !lastID.Valid {
		return 0, nil
	}

	return int(lastID.Int64), nil
}

// ListByChat returns messages for a specific chat with pagination
func (r *MessageRepository) ListByChat(input ListMessagesInput) ([]models.Message, error) {
	baseQuery := squirrel.Select(
		"id", "chat_id", "telegram_message_id", "raw_json", "message_date", "has_media", "media_downloaded", "created_at",
	).
		From("messages").
		OrderBy("message_date DESC").
		PlaceholderFormat(squirrel.Dollar).
		RunWith(r.db)

	if input.ChatID != nil {
		baseQuery = baseQuery.Where(squirrel.Eq{"chat_id": *input.ChatID})
	}

	if input.Limit > 0 {
		baseQuery = baseQuery.Limit(uint64(input.Limit))
	}

	if input.Offset > 0 {
		baseQuery = baseQuery.Offset(uint64(input.Offset))
	}

	rows, err := baseQuery.Query()
	if err != nil {
		return nil, fmt.Errorf("query messages: %w", err)
	}
	defer rows.Close()

	var messages []models.Message
	for rows.Next() {
		var msg models.Message
		var hasMedia, mediaDownloaded int

		err := rows.Scan(
			&msg.ID,
			&msg.ChatID,
			&msg.TelegramMessageID,
			&msg.RawJSON,
			&msg.MessageDate,
			&hasMedia,
			&mediaDownloaded,
			&msg.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan message: %w", err)
		}

		msg.HasMedia = hasMedia == 1
		msg.MediaDownloaded = mediaDownloaded == 1

		messages = append(messages, msg)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate messages: %w", err)
	}

	return messages, nil
}

// GetByID returns a message by its ID
func (r *MessageRepository) GetByID(id int) (*models.Message, error) {
	var msg models.Message
	var hasMedia, mediaDownloaded int

	query := squirrel.Select(
		"id", "chat_id", "telegram_message_id", "raw_json", "message_date", "has_media", "media_downloaded", "created_at",
	).
		From("messages").
		Where(squirrel.Eq{"id": id}).
		PlaceholderFormat(squirrel.Dollar).
		RunWith(r.db)

	err := query.QueryRow().Scan(
		&msg.ID,
		&msg.ChatID,
		&msg.TelegramMessageID,
		&msg.RawJSON,
		&msg.MessageDate,
		&hasMedia,
		&mediaDownloaded,
		&msg.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("message not found")
	}
	if err != nil {
		return nil, fmt.Errorf("query message: %w", err)
	}

	msg.HasMedia = hasMedia == 1
	msg.MediaDownloaded = mediaDownloaded == 1

	return &msg, nil
}

// Count returns the total number of messages for a chat
func (r *MessageRepository) Count(chatID int) (int, error) {
	var count int
	query := squirrel.Select("COUNT(*)").
		From("messages").
		Where(squirrel.Eq{"chat_id": chatID}).
		PlaceholderFormat(squirrel.Dollar).
		RunWith(r.db)

	err := query.QueryRow().Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count messages: %w", err)
	}

	return count, nil
}

// MarkMediaDownloaded updates the media_downloaded flag for a message
func (r *MessageRepository) MarkMediaDownloaded(messageID int) error {
	query := squirrel.Update("messages").
		Set("media_downloaded", 1).
		Where(squirrel.Eq{"id": messageID}).
		PlaceholderFormat(squirrel.Dollar).
		RunWith(r.db)

	_, err := query.Exec()
	if err != nil {
		return fmt.Errorf("update media_downloaded: %w", err)
	}

	return nil
}

// ListByIDs returns messages by their IDs
func (r *MessageRepository) ListByIDs(ids []int) ([]models.Message, error) {
	if len(ids) == 0 {
		return []models.Message{}, nil
	}

	query := squirrel.Select(
		"id", "chat_id", "telegram_message_id", "raw_json", "message_date",
		"has_media", "media_downloaded", "created_at",
	).
		From("messages").
		Where(squirrel.Eq{"id": ids}).
		PlaceholderFormat(squirrel.Dollar).
		RunWith(r.db)

	rows, err := query.Query()
	if err != nil {
		return nil, fmt.Errorf("query messages: %w", err)
	}
	defer rows.Close()

	var messages []models.Message
	for rows.Next() {
		var msg models.Message
		var hasMedia, mediaDownloaded int

		err := rows.Scan(
			&msg.ID,
			&msg.ChatID,
			&msg.TelegramMessageID,
			&msg.RawJSON,
			&msg.MessageDate,
			&hasMedia,
			&mediaDownloaded,
			&msg.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan message: %w", err)
		}

		msg.HasMedia = hasMedia == 1
		msg.MediaDownloaded = mediaDownloaded == 1

		messages = append(messages, msg)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate messages: %w", err)
	}

	return messages, nil
}

// GetByTelegramID returns a message by chat_id and telegram_message_id
func (r *MessageRepository) GetByTelegramID(chatID int, telegramMessageID int) (*models.Message, error) {
	var msg models.Message
	var hasMedia, mediaDownloaded int

	query := squirrel.Select(
		"id", "chat_id", "telegram_message_id", "raw_json", "message_date",
		"has_media", "media_downloaded", "created_at",
	).
		From("messages").
		Where(squirrel.Eq{"chat_id": chatID, "telegram_message_id": telegramMessageID}).
		PlaceholderFormat(squirrel.Dollar).
		RunWith(r.db)

	err := query.QueryRow().Scan(
		&msg.ID,
		&msg.ChatID,
		&msg.TelegramMessageID,
		&msg.RawJSON,
		&msg.MessageDate,
		&hasMedia,
		&mediaDownloaded,
		&msg.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("query message: %w", err)
	}

	msg.HasMedia = hasMedia == 1
	msg.MediaDownloaded = mediaDownloaded == 1

	return &msg, nil
}

// boolToInt converts a boolean to an integer (0 or 1)
func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
