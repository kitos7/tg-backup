package telegram

import (
	"context"
	"fmt"

	"github.com/gotd/td/tg"

	"github.com/kitos7/tg-backup/internal/telegram/internal"
)

// MessageReader provides paginated access to chat messages
type MessageReader struct {
	client   *Client
	chatID   int64
	afterID  int
	offsetID int
	hasMore  bool
	ctx      context.Context
}

// GetMessages creates a new MessageReader for fetching messages from a chat
func (c *Client) GetMessages(ctx context.Context, input MessageReaderInput) (*MessageReader, error) {
	// Validate input
	if input.ChatID == 0 {
		return nil, fmt.Errorf("chat ID is required")
	}

	return &MessageReader{
		client:   c,
		chatID:   input.ChatID,
		afterID:  input.AfterID,
		offsetID: 0,
		hasMore:  true,
		ctx:      ctx,
	}, nil
}

// Next fetches the next batch of messages
// Returns MessageBatch containing messages and hasMore flag
func (r *MessageReader) Next(ctx context.Context) (*MessageBatch, error) {
	if !r.hasMore {
		return &MessageBatch{Messages: nil, HasMore: false}, nil
	}

	// Get chat from cache to retrieve AccessHash and Type
	chat, ok := r.client.getChatFromCache(r.chatID)
	if !ok {
		return nil, fmt.Errorf("%w: chat ID %d not in cache, call GetChats() first", ErrChatNotFound, r.chatID)
	}

	var messages []Message

	err := r.client.run(ctx, func(ctx context.Context, api *tg.Client) error {
		// Build InputPeer from cached chat info
		inputPeer, err := internal.BuildInputPeer(chat.ID, chat.Type, chat.AccessHash)
		if err != nil {
			return fmt.Errorf("build input peer: %w", err)
		}

		// Build request
		req := &tg.MessagesGetHistoryRequest{
			Peer:  inputPeer,
			Limit: 100, // Default batch size
		}

		// Handle AfterID filter (get messages AFTER this ID)
		if r.afterID > 0 {
			// Use MinID to get messages with ID > AfterID
			// Messages come in reverse order (newest first), so we'll need to reverse them
			req.MinID = r.afterID
			req.OffsetID = r.offsetID
		} else {
			// Normal pagination from newest to oldest
			if r.offsetID > 0 {
				req.OffsetID = r.offsetID
			}
		}

		// Execute request
		history, err := api.MessagesGetHistory(ctx, req)
		if err != nil {
			return fmt.Errorf("get history: %w", err)
		}

		// Extract messages from response
		var tgMessages []tg.MessageClass

		switch h := history.(type) {
		case *tg.MessagesMessages:
			tgMessages = h.Messages
			r.hasMore = false

		case *tg.MessagesMessagesSlice:
			tgMessages = h.Messages
			r.hasMore = len(h.Messages) >= req.Limit

		case *tg.MessagesChannelMessages:
			tgMessages = h.Messages
			r.hasMore = len(h.Messages) >= req.Limit

		case *tg.MessagesMessagesNotModified:
			r.hasMore = false
			return nil

		default:
			return fmt.Errorf("unexpected history type: %T", history)
		}

		// Convert messages
		for _, msgClass := range tgMessages {
			msg, ok := msgClass.(*tg.Message)
			if !ok {
				// Skip non-message types (MessageEmpty, MessageService without data, etc.)
				continue
			}

			converted, err := internal.ConvertTGMessage(msg, r.chatID)
			if err != nil {
				// Log error but don't fail the whole batch
				continue
			}

			messages = append(messages, Message{
				ID:       converted.ID,
				ChatID:   converted.ChatID,
				Date:     converted.Date,
				Type:     converted.Type,
				Text:     converted.Text,
				Entities: convertInternalEntities(converted.Entities),
				Media:    convertInternalMedia(converted.Media),
				Service:  convertInternalServiceInfo(converted.Service),
			})
		}

		// Update offset for next batch
		if len(messages) > 0 {
			if r.afterID > 0 {
				// When using MinID, messages come in reverse order
				// Reverse them to chronological order (oldest first)
				reverseMessages(messages)
				// Next offset is the ID of the newest message
				r.offsetID = messages[len(messages)-1].ID
			} else {
				// Normal order (newest first)
				// Next offset is the ID of the oldest message
				r.offsetID = messages[len(messages)-1].ID
			}
		}

		// Check if we've reached the end
		if len(messages) == 0 || len(messages) < req.Limit {
			r.hasMore = false
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("fetch messages: %w", err)
	}

	return &MessageBatch{Messages: messages, HasMore: r.hasMore}, nil
}

// Helper functions to convert internal types to public types

func convertInternalEntities(entities []internal.MessageEntity) []MessageEntity {
	if len(entities) == 0 {
		return nil
	}
	result := make([]MessageEntity, len(entities))
	for i, e := range entities {
		result[i] = MessageEntity{
			Type:   e.Type,
			Offset: e.Offset,
			Length: e.Length,
			URL:    e.URL,
		}
	}
	return result
}

func convertInternalMedia(media *internal.Media) *Media {
	if media == nil {
		return nil
	}
	return &Media{
		Type:          media.Type,
		FileID:        media.FileID,
		FileSize:      media.FileSize,
		FileName:      media.FileName,
		MimeType:      media.MimeType,
		Width:         media.Width,
		Height:        media.Height,
		Duration:      media.Duration,
		ThumbnailURL:  media.ThumbnailURL,
		AccessHash:    media.AccessHash,
		FileReference: media.FileReference,
	}
}

func convertInternalServiceInfo(service *internal.ServiceInfo) *ServiceInfo {
	if service == nil {
		return nil
	}
	return &ServiceInfo{
		Action: service.Action,
		Data:   service.Data,
	}
}

// reverseMessages reverses a slice of Message in place
func reverseMessages(msgs []Message) {
	for i, j := 0, len(msgs)-1; i < j; i, j = i+1, j-1 {
		msgs[i], msgs[j] = msgs[j], msgs[i]
	}
}
