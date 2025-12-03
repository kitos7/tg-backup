package repository

import (
	"testing"
)

func TestChatRepository_Create(t *testing.T) {
	t.Parallel()

	db := setupTestDB(t)
	accountRepo := NewAccountRepository(db)
	chatRepo := NewChatRepository(db)

	acc, err := accountRepo.Create(CreateAccountInput{
		Phone:     "+79991234567",
		PhoneHash: "hash123",
		Status:    "authorized",
	})
	if err != nil {
		t.Fatalf("Create account failed: %v", err)
	}

	input := CreateChatInput{
		AccountID:      acc.ID,
		TelegramChatID: -1001234567890,
		ChatType:       "supergroup",
		Title:          "Test Group",
	}

	chat, err := chatRepo.Create(input)
	if err != nil {
		t.Fatalf("Create chat failed: %v", err)
	}

	if chat.ID == 0 {
		t.Error("expected non-zero ID")
	}

	if chat.AccountID != acc.ID {
		t.Errorf("expected account_id %d, got %d", acc.ID, chat.AccountID)
	}

	if chat.Title != input.Title {
		t.Errorf("expected title %s, got %s", input.Title, chat.Title)
	}

	if chat.IsBackupEnabled {
		t.Error("expected backup disabled by default")
	}
}

func TestChatRepository_GetByID(t *testing.T) {
	t.Parallel()

	db := setupTestDB(t)
	accountRepo := NewAccountRepository(db)
	chatRepo := NewChatRepository(db)

	acc, _ := accountRepo.Create(CreateAccountInput{
		Phone:     "+79991234567",
		PhoneHash: "hash123",
		Status:    "authorized",
	})

	created, err := chatRepo.Create(CreateChatInput{
		AccountID:      acc.ID,
		TelegramChatID: -1001234567890,
		ChatType:       "supergroup",
		Title:          "Test Group",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	retrieved, err := chatRepo.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}

	if retrieved.ID != created.ID {
		t.Errorf("expected ID %d, got %d", created.ID, retrieved.ID)
	}
}

func TestChatRepository_List(t *testing.T) {
	t.Parallel()

	db := setupTestDB(t)
	accountRepo := NewAccountRepository(db)
	chatRepo := NewChatRepository(db)

	acc, _ := accountRepo.Create(CreateAccountInput{
		Phone:     "+79991234567",
		PhoneHash: "hash123",
		Status:    "authorized",
	})

	_, err := chatRepo.Create(CreateChatInput{
		AccountID:      acc.ID,
		TelegramChatID: -1001111111111,
		ChatType:       "supergroup",
		Title:          "Group 1",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	chat2, err := chatRepo.Create(CreateChatInput{
		AccountID:      acc.ID,
		TelegramChatID: -1002222222222,
		ChatType:       "channel",
		Title:          "Channel 1",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	enabled := true
	_ = chatRepo.Update(UpdateChatInput{
		ID:              chat2.ID,
		IsBackupEnabled: &enabled,
	})

	all, err := chatRepo.List(ListChatsInput{AccountID: &acc.ID})
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}

	if len(all) != 2 {
		t.Errorf("expected 2 chats, got %d", len(all))
	}

	backupEnabled := true
	filtered, err := chatRepo.List(ListChatsInput{
		AccountID:     &acc.ID,
		BackupEnabled: &backupEnabled,
	})
	if err != nil {
		t.Fatalf("List with filter failed: %v", err)
	}

	if len(filtered) != 1 {
		t.Errorf("expected 1 chat with backup enabled, got %d", len(filtered))
	}
}

func TestChatRepository_Update(t *testing.T) {
	t.Parallel()

	db := setupTestDB(t)
	accountRepo := NewAccountRepository(db)
	chatRepo := NewChatRepository(db)

	acc, _ := accountRepo.Create(CreateAccountInput{
		Phone:     "+79991234567",
		PhoneHash: "hash123",
		Status:    "authorized",
	})

	chat, err := chatRepo.Create(CreateChatInput{
		AccountID:      acc.ID,
		TelegramChatID: -1001234567890,
		ChatType:       "supergroup",
		Title:          "Test Group",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	enabled := true
	err = chatRepo.Update(UpdateChatInput{
		ID:              chat.ID,
		IsBackupEnabled: &enabled,
	})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	updated, err := chatRepo.GetByID(chat.ID)
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}

	if !updated.IsBackupEnabled {
		t.Error("expected backup to be enabled")
	}
}
