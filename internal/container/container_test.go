package container

import (
	"path/filepath"
	"testing"
)

func TestInitializeContainer(t *testing.T) {
	tmpDir := t.TempDir()
	dataDir := filepath.Join(tmpDir, "test-data")

	// Set required environment variables
	t.Setenv("DATA_DIR", dataDir)
	t.Setenv("API_ID", "12345")
	t.Setenv("API_HASH", "test-hash")
	t.Setenv("ADMIN_LOGIN", "admin")
	t.Setenv("ADMIN_PASSWORD", "password")

	container, cleanup, err := InitializeContainer()
	if err != nil {
		t.Fatalf("InitializeContainer() error = %v", err)
	}
	t.Cleanup(cleanup)

	if container == nil {
		t.Fatal("InitializeContainer() returned nil container")
	}

	if container.DB == nil {
		t.Fatal("container.DB is nil")
	}

	if err := container.DB.Ping(); err != nil {
		t.Fatalf("DB.Ping() error = %v", err)
	}
}

func TestCleanup(t *testing.T) {
	tmpDir := t.TempDir()
	dataDir := filepath.Join(tmpDir, "test-data")

	// Set required environment variables
	t.Setenv("DATA_DIR", dataDir)
	t.Setenv("API_ID", "12345")
	t.Setenv("API_HASH", "test-hash")
	t.Setenv("ADMIN_LOGIN", "admin")
	t.Setenv("ADMIN_PASSWORD", "password")

	container, cleanup, err := InitializeContainer()
	if err != nil {
		t.Fatalf("InitializeContainer() error = %v", err)
	}

	if container.DB == nil {
		t.Fatal("container.DB is nil")
	}

	cleanup()

	if err := container.DB.Ping(); err == nil {
		t.Fatal("expected DB.Ping() to fail after cleanup, but it succeeded")
	}
}
