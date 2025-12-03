package telegram

import (
	"context"
	"fmt"
	"sync"

	"github.com/gotd/contrib/bg"
	"github.com/gotd/contrib/middleware/floodwait"
	"github.com/gotd/contrib/middleware/ratelimit"
	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/dcs"
	"github.com/gotd/td/tg"
	"golang.org/x/time/rate"

	"github.com/kitos7/tg-backup/internal/telegram/internal"
)

// Client wraps the gotd/td Telegram client with simplified, channel-based API
type Client struct {
	tgClient    *telegram.Client
	apiHash     string
	apiID       int
	phone       string
	sessionPath string

	chatCacheMu sync.RWMutex
	chatCache   map[int64]internal.Chat

	closer func() error
}

// NewClient creates a new Telegram client instance
func NewClient(ctx context.Context, input NewClientInput) (*Client, error) {
	if input.APIHash == "" {
		return nil, fmt.Errorf("API hash is required")
	}
	if input.APIID == 0 {
		return nil, fmt.Errorf("API ID is required")
	}
	if input.Phone == "" {
		return nil, fmt.Errorf("phone is required")
	}
	if input.DataDir == "" {
		return nil, fmt.Errorf("data directory is required")
	}

	// Create session manager and get session path
	sessMgr := internal.NewSessionManager(input.DataDir)
	sessionPath, err := sessMgr.GetSessionPath(input.Phone)
	if err != nil {
		return nil, fmt.Errorf("get session path: %w", err)
	}

	// Create session storage
	sessionStorage := &session.FileStorage{
		Path: sessionPath,
	}

	// Configure Telegram client with middleware
	opts := telegram.Options{
		SessionStorage: sessionStorage,
		DCList:         dcs.Prod(),
		Middlewares: []telegram.Middleware{
			ratelimit.New(rate.Limit(2), 1), // 2 requests per second max
			floodwait.NewSimpleWaiter(),     // Auto-handle flood wait
		},
	}

	tgClient := telegram.NewClient(input.APIID, input.APIHash, opts)

	stop, err := bg.Connect(tgClient)
	if err != nil {
		return nil, fmt.Errorf("connect error: %w", err)
	}
	return &Client{
		tgClient:    tgClient,
		apiHash:     input.APIHash,
		apiID:       input.APIID,
		phone:       input.Phone,
		sessionPath: sessionPath,
		chatCache:   make(map[int64]internal.Chat),
		closer:      stop,
		chatCacheMu: sync.RWMutex{},
	}, nil
}

// Run executes a function with an active Telegram connection
// This follows the gotd/td pattern of running operations within a callback
func (c *Client) run(ctx context.Context, f func(ctx context.Context, cli *tg.Client) error) error {
	return f(ctx, c.tgClient.API())
}

// IsAuthorized checks if the client has a valid authorization
func (c *Client) IsAuthorized(ctx context.Context) (bool, error) {
	status, err := c.tgClient.Auth().Status(ctx)
	if err != nil {
		return false, fmt.Errorf("get auth status: %w", err)
	}
	return status.Authorized, nil
}

// getChatFromCache retrieves chat info from cache
func (c *Client) getChatFromCache(chatID int64) (internal.Chat, bool) {
	c.chatCacheMu.RLock()
	defer c.chatCacheMu.RUnlock()
	chat, ok := c.chatCache[chatID]
	return chat, ok
}

// setChatInCache stores chat info in cache
func (c *Client) setChatInCache(chat internal.Chat) {
	c.chatCacheMu.Lock()
	defer c.chatCacheMu.Unlock()
	c.chatCache[chat.ID] = chat
}

// SeedCacheFromChats populates the internal cache with chat data.
// This allows using cached chat metadata without calling GetChats().
// Only seeds chats that have complete data (non-nil AccessHash).
func (c *Client) SeedCacheFromChats(chats []SeedChat) {
	c.chatCacheMu.Lock()
	defer c.chatCacheMu.Unlock()

	for _, chat := range chats {
		c.chatCache[chat.TelegramChatID] = internal.Chat{
			ID:           chat.TelegramChatID,
			Type:         chat.ChatType,
			Title:        chat.Title,
			Username:     chat.Username,
			MembersCount: chat.MembersCount,
			AccessHash:   chat.AccessHash,
		}
	}
}

func (c *Client) Close() error {
	return c.closer()
}
