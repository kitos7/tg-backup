package repository

import (
	"database/sql"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/kitos7/tg-backup/internal/models"
)

// MediaFileRepository handles CRUD operations for media files
type MediaFileRepository struct {
	db *sql.DB
}

// NewMediaFileRepository creates a new media file repository
func NewMediaFileRepository(db *sql.DB) *MediaFileRepository {
	return &MediaFileRepository{db: db}
}

// CreateMediaFileInput defines parameters for creating a media file
type CreateMediaFileInput struct {
	MessageID      int
	FileType       string
	FileName       string
	FilePath       string
	FileSize       *int64
	MimeType       *string
	TelegramFileID *string
	FileReference  []byte
	Width          *int
	Height         *int
	Duration       *int
}

// Create saves a media file record to the database
func (r *MediaFileRepository) Create(input CreateMediaFileInput) (*models.MediaFile, error) {
	query := squirrel.Insert("media_files").
		Columns(
			"message_id", "file_type", "file_name", "file_path",
			"file_size", "mime_type", "telegram_file_id", "file_reference",
			"width", "height", "duration",
		).
		Values(
			input.MessageID, input.FileType, input.FileName, input.FilePath,
			input.FileSize, input.MimeType, input.TelegramFileID, input.FileReference,
			input.Width, input.Height, input.Duration,
		).
		PlaceholderFormat(squirrel.Dollar).
		RunWith(r.db)

	result, err := query.Exec()
	if err != nil {
		return nil, fmt.Errorf("insert media file: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get last insert id: %w", err)
	}

	return r.GetByID(int(id))
}

// GetByID returns a media file by its ID
func (r *MediaFileRepository) GetByID(id int) (*models.MediaFile, error) {
	var mf models.MediaFile
	query := squirrel.Select(
		"id", "message_id", "file_type", "file_name", "file_path",
		"file_size", "mime_type", "telegram_file_id", "file_reference",
		"width", "height", "duration", "created_at",
	).
		From("media_files").
		Where(squirrel.Eq{"id": id}).
		PlaceholderFormat(squirrel.Dollar).
		RunWith(r.db)

	err := query.QueryRow().Scan(
		&mf.ID,
		&mf.MessageID,
		&mf.FileType,
		&mf.FileName,
		&mf.FilePath,
		&mf.FileSize,
		&mf.MimeType,
		&mf.TelegramFileID,
		&mf.FileReference,
		&mf.Width,
		&mf.Height,
		&mf.Duration,
		&mf.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("media file not found")
	}
	if err != nil {
		return nil, fmt.Errorf("query media file: %w", err)
	}

	return &mf, nil
}

// ListByMessage returns all media files for a message
func (r *MediaFileRepository) ListByMessage(messageID int) ([]models.MediaFile, error) {
	query := squirrel.Select(
		"id", "message_id", "file_type", "file_name", "file_path",
		"file_size", "mime_type", "telegram_file_id", "file_reference",
		"width", "height", "duration", "created_at",
	).
		From("media_files").
		Where(squirrel.Eq{"message_id": messageID}).
		OrderBy("created_at ASC").
		PlaceholderFormat(squirrel.Dollar).
		RunWith(r.db)

	rows, err := query.Query()
	if err != nil {
		return nil, fmt.Errorf("query media files: %w", err)
	}
	defer rows.Close()

	var files []models.MediaFile
	for rows.Next() {
		var mf models.MediaFile
		err := rows.Scan(
			&mf.ID,
			&mf.MessageID,
			&mf.FileType,
			&mf.FileName,
			&mf.FilePath,
			&mf.FileSize,
			&mf.MimeType,
			&mf.TelegramFileID,
			&mf.FileReference,
			&mf.Width,
			&mf.Height,
			&mf.Duration,
			&mf.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan media file: %w", err)
		}
		files = append(files, mf)
	}

	return files, rows.Err()
}
