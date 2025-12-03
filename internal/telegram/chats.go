package telegram

import (
	"context"
	"fmt"

	"github.com/gotd/td/telegram/query"
	"github.com/gotd/td/telegram/query/dialogs"
	"github.com/gotd/td/tg"

	"github.com/kitos7/tg-backup/internal/telegram/internal"
)

// GetChats retrieves all chats/dialogs for the authenticated user
// Chats are automatically cached for use with GetMessages
// Optional progress callback receives current count of fetched chats
func (c *Client) GetChats(ctx context.Context, onProgress func(int) error) ([]Chat, error) {
	var chats []Chat

	err := c.run(ctx, func(ctx context.Context, api *tg.Client) error {
		// Use the high-level query API for automatic pagination
		builder := query.GetDialogs(api).BatchSize(20)

		count := 0
		err := builder.ForEach(ctx, func(ctx context.Context, elem dialogs.Elem) error {
			// Convert dialog to Chat
			chat, err := internal.ConvertDialogToChat(elem)
			if err != nil {
				// Log error but don't fail the whole operation
				return nil
			}

			// Store in cache for later use by GetMessages
			c.setChatInCache(chat)

			// Convert internal Chat to public Chat
			chats = append(chats, Chat{
				ID:           chat.ID,
				Type:         chat.Type,
				Title:        chat.Title,
				Username:     chat.Username,
				MembersCount: chat.MembersCount,
				AccessHash:   chat.AccessHash,
			})

			count++

			// Call progress callback
			if onProgress != nil {
				if err := onProgress(count); err != nil {
					return fmt.Errorf("progress callback: %w", err)
				}
			}

			return nil
		})

		if err != nil {
			return fmt.Errorf("iterate dialogs: %w", err)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("get chats: %w", err)
	}

	return chats, nil
}
