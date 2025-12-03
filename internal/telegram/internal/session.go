package internal

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
)

// SessionManager handles session file paths and lifecycle (unexported)
type SessionManager struct {
	dataDir string
}

// NewSessionManager creates a new session manager
func NewSessionManager(dataDir string) *SessionManager {
	return &SessionManager{
		dataDir: dataDir,
	}
}

// GetSessionPath returns the session file path for a phone number
// Sessions are stored in: data_dir/sessions/{phone_hash}/session.dat
func (sm *SessionManager) GetSessionPath(phone string) (string, error) {
	if phone == "" {
		return "", fmt.Errorf("phone is required")
	}

	phoneHash := generatePhoneHash(phone)
	sessionDir := filepath.Join(sm.dataDir, "sessions", phoneHash)

	// Ensure directory exists with secure permissions
	if err := os.MkdirAll(sessionDir, 0700); err != nil {
		return "", fmt.Errorf("create session directory: %w", err)
	}

	sessionPath := filepath.Join(sessionDir, "session.dat")
	return sessionPath, nil
}

// SessionExists checks if a session file exists for a phone number
func (sm *SessionManager) SessionExists(phone string) (bool, error) {
	sessionPath, err := sm.GetSessionPath(phone)
	if err != nil {
		return false, err
	}

	_, err = os.Stat(sessionPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("stat session file: %w", err)
	}

	return true, nil
}

// DeleteSession removes the session file for a phone number
func (sm *SessionManager) DeleteSession(phone string) error {
	sessionPath, err := sm.GetSessionPath(phone)
	if err != nil {
		return err
	}

	if err := os.Remove(sessionPath); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("remove session file: %w", err)
	}

	return nil
}

// GeneratePhoneHash creates a hash from a phone number
// This is used as a directory name for session storage
// Exported for use in repository layer
func GeneratePhoneHash(phone string) string {
	hash := sha256.Sum256([]byte(phone))
	return fmt.Sprintf("%x", hash[:8])
}

// Internal alias for backward compatibility
func generatePhoneHash(phone string) string {
	return GeneratePhoneHash(phone)
}
