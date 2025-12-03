package errors

import (
	"errors"
)

// Sentinel errors for consistent error handling across the application

// Config errors
var (
	ErrAPIIDRequired         = errors.New("API_ID is required and must be a positive integer")
	ErrAPIHashRequired       = errors.New("API_HASH is required")
	ErrAdminLoginRequired    = errors.New("ADMIN_LOGIN is required")
	ErrAdminPasswordRequired = errors.New("ADMIN_PASSWORD is required")
	ErrHTTPPortInvalid       = errors.New("HTTP_PORT must be in range 1-65535")
)

// Backup errors
var (
	ErrNoChatsEnabled       = errors.New("no chats enabled for backup")
	ErrAccountNotAuthorized = errors.New("account is not authorized")
)

// Telegram errors
var (
	ErrChatIDRequired    = errors.New("chat ID is required")
	ErrMessageIDRequired = errors.New("message ID is required")
	ErrFileIDRequired    = errors.New("file ID is required")
)

// Database errors
var (
	ErrRecordNotFound  = errors.New("record not found")
	ErrInvalidInput    = errors.New("invalid input")
	ErrDuplicateRecord = errors.New("duplicate record")
)
