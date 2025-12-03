package telegram

import (
	"bytes"
	"context"
	"fmt"
	"strconv"

	"github.com/gotd/td/telegram/downloader"
	"github.com/gotd/td/tg"
)

// DownloadFileInput defines parameters for downloading a file
type DownloadFileInput struct {
	FileID        string
	FileType      string
	AccessHash    int64
	FileReference []byte
}

// DownloadFileResult contains the downloaded file data
type DownloadFileResult struct {
	Data     []byte
	FileSize int64
}

// DownloadFile downloads a file from Telegram using gotd/td downloader
func (c *Client) DownloadFile(ctx context.Context, input DownloadFileInput) (*DownloadFileResult, error) {
	if input.FileID == "" {
		return nil, fmt.Errorf("file ID is required")
	}

	var result DownloadFileResult

	err := c.run(ctx, func(ctx context.Context, api *tg.Client) error {
		location, err := buildFileLocation(input)
		if err != nil {
			return fmt.Errorf("build file location: %w", err)
		}

		d := downloader.NewDownloader().WithPartSize(512 * 1024)

		buf := &bytes.Buffer{}
		var streamErr error
		_, streamErr = d.Download(api, location).Stream(ctx, buf)
		if streamErr != nil {
			return fmt.Errorf("stream file: %w", streamErr)
		}

		result.Data = buf.Bytes()
		result.FileSize = int64(len(result.Data))

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("download file %s: %w", input.FileID, err)
	}

	return &result, nil
}

// buildFileLocation constructs the appropriate InputFileLocation
func buildFileLocation(input DownloadFileInput) (tg.InputFileLocationClass, error) {
	fileID, err := strconv.ParseInt(input.FileID, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("parse file ID: %w", err)
	}

	switch input.FileType {
	case "photo":
		return &tg.InputPhotoFileLocation{
			ID:            fileID,
			AccessHash:    input.AccessHash,
			FileReference: input.FileReference,
			ThumbSize:     "y",
		}, nil

	case "document", "video", "audio", "voice", "video_note", "sticker":
		return &tg.InputDocumentFileLocation{
			ID:            fileID,
			AccessHash:    input.AccessHash,
			FileReference: input.FileReference,
			ThumbSize:     "",
		}, nil

	default:
		return nil, fmt.Errorf("unsupported file type: %s", input.FileType)
	}
}
