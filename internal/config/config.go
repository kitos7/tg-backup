package config

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"

	"github.com/kitos7/tg-backup/internal/errors"
)

type Config struct {
	APIID          int
	APIHash        string
	AdminLogin     string
	AdminPassword  string
	HTTPPort       int
	DataDir        string
	MediaFileDir   string
	SessionSecret  string
	BatchSize      int
	MaxConcurrency int
}

func Load() (*Config, error) {
	apiID, err := strconv.Atoi(getEnv("API_ID", ""))
	if err != nil || apiID == 0 {
		return nil, errors.ErrAPIIDRequired
	}

	apiHash := getEnv("API_HASH", "")
	if apiHash == "" {
		return nil, errors.ErrAPIHashRequired
	}

	adminLogin := getEnv("ADMIN_LOGIN", "")
	if adminLogin == "" {
		return nil, errors.ErrAdminLoginRequired
	}

	adminPassword := getEnv("ADMIN_PASSWORD", "")
	if adminPassword == "" {
		return nil, errors.ErrAdminPasswordRequired
	}

	httpPort, err := strconv.Atoi(getEnv("HTTP_PORT", "8080"))
	if err != nil {
		return nil, fmt.Errorf("HTTP_PORT must be a valid integer: %w", err)
	}

	dataDir := getEnv("DATA_DIR", "./data")

	sessionSecret := getEnv("SESSION_SECRET", "")
	if sessionSecret == "" {
		sessionSecret, err = generateSecret()
		if err != nil {
			return nil, fmt.Errorf("failed to generate session secret: %w", err)
		}
	}

	batchSize, err := strconv.Atoi(getEnv("BATCH_SIZE", "100"))
	if err != nil {
		return nil, fmt.Errorf("BATCH_SIZE must be a valid integer: %w", err)
	}

	maxConcurrency, err := strconv.Atoi(getEnv("MAX_CONCURRENCY", "3"))
	if err != nil {
		return nil, fmt.Errorf("MAX_CONCURRENCY must be a valid integer: %w", err)
	}

	cfg := &Config{
		APIID:          apiID,
		APIHash:        apiHash,
		AdminLogin:     adminLogin,
		AdminPassword:  adminPassword,
		HTTPPort:       httpPort,
		DataDir:        dataDir,
		SessionSecret:  sessionSecret,
		MediaFileDir:   getEnv("MEDIA_FILE_DIR", "./media"),
		BatchSize:      batchSize,
		MaxConcurrency: maxConcurrency,
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func generateSecret() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// Validate validates the configuration values
func (c *Config) Validate() error {
	var errs []error

	if c.HTTPPort < 1 || c.HTTPPort > 65535 {
		errs = append(errs, errors.ErrHTTPPortInvalid)
	}

	if c.BatchSize <= 0 || c.BatchSize > 1000 {
		errs = append(errs, fmt.Errorf("BATCH_SIZE must be in range 1-1000, got: %d", c.BatchSize))
	}

	if c.MaxConcurrency <= 0 || c.MaxConcurrency > 20 {
		errs = append(errs, fmt.Errorf("MAX_CONCURRENCY must be in range 1-20, got: %d", c.MaxConcurrency))
	}

	if len(errs) > 0 {
		return fmt.Errorf("validation errors: %v", errs)
	}

	return nil
}
