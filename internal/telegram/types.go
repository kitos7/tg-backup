package telegram

import "time"

// NewClientInput defines parameters for creating a new Telegram client
type NewClientInput struct {
	APIHash string
	APIID   int
	Phone   string
	DataDir string
}

// AuthEventType represents the type of authentication event
type AuthEventType int

const (
	// AuthEventCodeNeeded is sent when Telegram requires a verification code
	AuthEventCodeNeeded AuthEventType = iota
	// AuthEventPasswordNeeded is sent when 2FA password is required
	AuthEventPasswordNeeded
	// AuthEventSuccess is sent when authentication succeeds
	AuthEventSuccess
	// AuthEventError is sent when an error occurs during authentication
	AuthEventError
)

// AuthEvent represents a bidirectional authentication event
// Events flow from Client to consumer (CodeRequest, PasswordRequest, Success, Error)
// Responses flow from consumer to Client (CodeResponse, PasswordResponse)
type AuthEvent struct {
	Type AuthEventType

	// Request data (Client -> Consumer)
	CodeRequest     *CodeRequest
	PasswordRequest *PasswordRequest
	Success         *AuthSuccess
	Error           *AuthError

	// Response data (Consumer -> Client)
	CodeResponse     *string
	PasswordResponse *string
}

// CodeRequest contains information about the verification code request
type CodeRequest struct {
	Phone      string
	SentVia    string // "sms", "telegram_app", "call", "flash_call"
	CodeLength int
	TimeoutSec int
}

// PasswordRequest contains information about the 2FA password request
type PasswordRequest struct {
	Hint string // Password hint if available
}

// AuthSuccess contains information about successful authentication
type AuthSuccess struct {
	UserID    int64
	FirstName string
	LastName  string
	Username  string
	Phone     string
}

// AuthError contains information about an authentication error
type AuthError struct {
	Message string
	Code    string
	Fatal   bool // If true, authentication cannot continue
}

// MessageReaderInput defines parameters for fetching messages from a chat
type MessageReaderInput struct {
	ChatID  int64
	AfterID int // 0 = fetch from beginning
}

// Message contains complete message information, independent of Telegram format
type Message struct {
	ID     int
	ChatID int64
	Date   time.Time

	// Message type and content
	Type string // "text", "photo", "video", "audio", "document", "sticker", "voice", "video_note", "service"

	// Text content (for text messages and captions)
	Text     string
	Entities []MessageEntity // Formatting: bold, italic, links, etc.

	// Media information (for media messages)
	Media *Media

	// Service message info (for service messages)
	Service *ServiceInfo
}

// MessageBatch represents a batch of messages with pagination info
type MessageBatch struct {
	Messages []Message
	HasMore  bool
}

// MessageEntity represents text formatting entity
type MessageEntity struct {
	Type   string // "bold", "italic", "code", "pre", "url", "text_link", "mention", "hashtag", "email", "phone"
	Offset int
	Length int
	URL    string // For "url" and "text_link" types
}

// Media contains media file information
type Media struct {
	Type          string // "photo", "video", "audio", "document", "sticker", "voice", "video_note"
	FileID        string // Telegram file identifier for downloads
	AccessHash    int64  // Access hash for downloads
	FileReference []byte // File reference for downloads, may expire
	FileSize      int64
	FileName      string
	MimeType      string

	// Dimensions (for photo/video/sticker)
	Width  int
	Height int

	// Duration in seconds (for video/audio/voice/video_note)
	Duration int

	// Thumbnail URL if available
	ThumbnailURL string
}

// ServiceInfo contains information about service messages
type ServiceInfo struct {
	Action string // "user_joined", "user_left", "chat_created", "title_changed", "photo_changed", etc.
	Data   string // JSON with action-specific data
}

// Chat represents a Telegram chat/dialog
type Chat struct {
	ID           int64
	Type         string // "user", "group", "supergroup", "channel"
	Title        string
	Username     string
	MembersCount int
	AccessHash   int64 // Required for message operations
}

// SeedChat contains the minimum data needed to seed the client cache
type SeedChat struct {
	TelegramChatID int64
	ChatType       string
	Title          string
	Username       string
	MembersCount   int
	AccessHash     int64
}
