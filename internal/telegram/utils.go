package telegram

import "github.com/kitos7/tg-backup/internal/telegram/internal"

// GeneratePhoneHash creates a hash from a phone number
// This is used for organizing session storage and database lookups
func GeneratePhoneHash(phone string) string {
	return internal.GeneratePhoneHash(phone)
}
