package telegram

import "errors"

// Sentinel errors for common error conditions
var (
	// ErrNotAuthorized indicates the client is not authorized
	ErrNotAuthorized = errors.New("client not authorized")

	// ErrInvalidPhone indicates the phone number format is invalid
	ErrInvalidPhone = errors.New("invalid phone number format")

	// ErrInvalidCode indicates the verification code is invalid
	ErrInvalidCode = errors.New("invalid verification code")

	// ErrInvalidPassword indicates the 2FA password is invalid
	ErrInvalidPassword = errors.New("invalid 2FA password")

	// ErrChatNotFound indicates the requested chat was not found or is not accessible
	ErrChatNotFound = errors.New("chat not found or not accessible")

	// ErrSessionExpired indicates the session has expired and re-authentication is required
	ErrSessionExpired = errors.New("session expired, re-authentication required")
)
