package repository

import (
	"database/sql"
	"os"
	"testing"

	"github.com/kitos7/tg-backup/internal/storage"
)

func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()

	tmpDir := t.TempDir()

	db, err := storage.Open(tmpDir)
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}

	if err := storage.RunMigrations(db); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	t.Cleanup(func() {
		db.Close()
		os.RemoveAll(tmpDir)
	})

	return db
}

func TestAccountRepository_Create(t *testing.T) {
	t.Parallel()

	db := setupTestDB(t)
	repo := NewAccountRepository(db)

	input := CreateAccountInput{
		Phone:     "+79991234567",
		PhoneHash: "hash123",
		Status:    "pending",
	}

	acc, err := repo.Create(input)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	if acc.ID == 0 {
		t.Error("expected non-zero ID")
	}

	if acc.Phone != input.Phone {
		t.Errorf("expected phone %s, got %s", input.Phone, acc.Phone)
	}

	if acc.Status != input.Status {
		t.Errorf("expected status %s, got %s", input.Status, acc.Status)
	}
}

func TestAccountRepository_GetByID(t *testing.T) {
	t.Parallel()

	db := setupTestDB(t)
	repo := NewAccountRepository(db)

	created, err := repo.Create(CreateAccountInput{
		Phone:     "+79991234567",
		PhoneHash: "hash123",
		Status:    "pending",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	retrieved, err := repo.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}

	if retrieved.ID != created.ID {
		t.Errorf("expected ID %d, got %d", created.ID, retrieved.ID)
	}

	if retrieved.Phone != created.Phone {
		t.Errorf("expected phone %s, got %s", created.Phone, retrieved.Phone)
	}
}

func TestAccountRepository_GetByID_NotFound(t *testing.T) {
	t.Parallel()

	db := setupTestDB(t)
	repo := NewAccountRepository(db)

	_, err := repo.GetByID(999)
	if err == nil {
		t.Error("expected error for non-existent account")
	}
}

func TestAccountRepository_GetByPhone(t *testing.T) {
	t.Parallel()

	db := setupTestDB(t)
	repo := NewAccountRepository(db)

	phone := "+79991234567"
	created, err := repo.Create(CreateAccountInput{
		Phone:     phone,
		PhoneHash: "hash123",
		Status:    "pending",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	retrieved, err := repo.GetByPhone(phone)
	if err != nil {
		t.Fatalf("GetByPhone failed: %v", err)
	}

	if retrieved.ID != created.ID {
		t.Errorf("expected ID %d, got %d", created.ID, retrieved.ID)
	}
}

func TestAccountRepository_List(t *testing.T) {
	t.Parallel()

	db := setupTestDB(t)
	repo := NewAccountRepository(db)

	_, err := repo.Create(CreateAccountInput{
		Phone:     "+79991111111",
		PhoneHash: "hash1",
		Status:    "pending",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	_, err = repo.Create(CreateAccountInput{
		Phone:     "+79992222222",
		PhoneHash: "hash2",
		Status:    "authorized",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	all, err := repo.List(ListAccountsInput{})
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}

	if len(all) != 2 {
		t.Errorf("expected 2 accounts, got %d", len(all))
	}

	status := "pending"
	filtered, err := repo.List(ListAccountsInput{Status: &status})
	if err != nil {
		t.Fatalf("List with filter failed: %v", err)
	}

	if len(filtered) != 1 {
		t.Errorf("expected 1 pending account, got %d", len(filtered))
	}
}

func TestAccountRepository_Update(t *testing.T) {
	t.Parallel()

	db := setupTestDB(t)
	repo := NewAccountRepository(db)

	acc, err := repo.Create(CreateAccountInput{
		Phone:     "+79991234567",
		PhoneHash: "hash123",
		Status:    "pending",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	newStatus := "authorized"
	err = repo.Update(UpdateAccountInput{
		ID:     acc.ID,
		Status: &newStatus,
	})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	updated, err := repo.GetByID(acc.ID)
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}

	if updated.Status != newStatus {
		t.Errorf("expected status %s, got %s", newStatus, updated.Status)
	}
}

func TestAccountRepository_Delete(t *testing.T) {
	t.Parallel()

	db := setupTestDB(t)
	repo := NewAccountRepository(db)

	acc, err := repo.Create(CreateAccountInput{
		Phone:     "+79991234567",
		PhoneHash: "hash123",
		Status:    "pending",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	err = repo.Delete(acc.ID)
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	_, err = repo.GetByID(acc.ID)
	if err == nil {
		t.Error("expected error when getting deleted account")
	}
}
