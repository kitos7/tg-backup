package models

import "time"

type Account struct {
	ID           int        `json:"id"`
	Phone        string     `json:"phone"`
	PhoneHash    string     `json:"phone_hash"`
	Status       string     `json:"status"`
	FirstName    *string    `json:"first_name,omitempty"`
	LastName     *string    `json:"last_name,omitempty"`
	Username     *string    `json:"username,omitempty"`
	TelegramID   *int64     `json:"telegram_id,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	AuthorizedAt *time.Time `json:"authorized_at,omitempty"`
}

type Chat struct {
	ID              int        `json:"id"`
	AccountID       int        `json:"account_id"`
	TelegramChatID  int64      `json:"telegram_chat_id"`
	ChatType        string     `json:"chat_type"`
	Title           string     `json:"title"`
	Username        *string    `json:"username,omitempty"`
	MembersCount    *int       `json:"members_count,omitempty"`
	AccessHash      *int64     `json:"access_hash,omitempty"`
	IsBackupEnabled bool       `json:"is_backup_enabled"`
	LastSyncedAt    *time.Time `json:"last_synced_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

type Message struct {
	ID                int       `json:"id"`
	ChatID            int       `json:"chat_id"`
	TelegramMessageID int       `json:"telegram_message_id"`
	RawJSON           string    `json:"raw_json"` // Serialized telegram.Message (internal structure)
	MessageDate       time.Time `json:"message_date"`
	HasMedia          bool      `json:"has_media"`
	MediaDownloaded   bool      `json:"media_downloaded"`
	CreatedAt         time.Time `json:"created_at"`
}

type MediaFile struct {
	ID             int       `json:"id"`
	MessageID      int       `json:"message_id"`
	FileType       string    `json:"file_type"`
	FileName       string    `json:"file_name"`
	FilePath       string    `json:"file_path"`
	FileSize       *int64    `json:"file_size,omitempty"`
	MimeType       *string   `json:"mime_type,omitempty"`
	TelegramFileID *string   `json:"telegram_file_id,omitempty"`
	FileReference  []byte    `json:"file_reference,omitempty"`
	Width          *int      `json:"width,omitempty"`
	Height         *int      `json:"height,omitempty"`
	Duration       *int      `json:"duration,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}
