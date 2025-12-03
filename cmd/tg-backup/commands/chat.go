package commands

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kitos7/tg-backup/internal/cli"
	container2 "github.com/kitos7/tg-backup/internal/container"
	"github.com/kitos7/tg-backup/internal/storage/repository"
	"github.com/kitos7/tg-backup/internal/telegram"
)

var chatCmd = &cobra.Command{
	Use:   "chat",
	Short: "Manage chats",
}

var chatListCmd = &cobra.Command{
	Use:   "list [account_id]",
	Short: "List chats for an account",
	Args:  cobra.MaximumNArgs(1),
	RunE:  runChatList,
}

var chatSyncCmd = &cobra.Command{
	Use:   "sync <account_id>",
	Short: "Sync chats from Telegram for an account",
	Args:  cobra.ExactArgs(1),
	RunE:  runChatSync,
}

var chatMessagesCmd = &cobra.Command{
	Use:   "messages <chat_id>",
	Short: "Fetch latest messages from a chat",
	Args:  cobra.ExactArgs(1),
	RunE:  runChatMessages,
}

var chatEnableCmd = &cobra.Command{
	Use:   "enable <chat_id>",
	Short: "Enable backup for a chat",
	Args:  cobra.ExactArgs(1),
	RunE:  runChatEnable,
}

var chatDisableCmd = &cobra.Command{
	Use:   "disable <chat_id>",
	Short: "Disable backup for a chat",
	Args:  cobra.ExactArgs(1),
	RunE:  runChatDisable,
}

var (
	chatTypeFilter     string
	chatBackupFilter   *bool
	onlyBackupEnabled  bool
	onlyBackupDisabled bool
	messagesLimit      int
)

func init() {
	chatListCmd.Flags().StringVar(&chatTypeFilter, "type", "", "Filter by type (user, group, supergroup, channel)")
	chatListCmd.Flags().BoolVar(&onlyBackupEnabled, "backup-enabled", false, "Show only chats with backup enabled")
	chatListCmd.Flags().BoolVar(&onlyBackupDisabled, "backup-disabled", false, "Show only chats with backup disabled")

	chatMessagesCmd.Flags().IntVarP(&messagesLimit, "limit", "l", 50, "Number of messages to fetch")

	chatCmd.AddCommand(chatListCmd)
	chatCmd.AddCommand(chatSyncCmd)
	chatCmd.AddCommand(chatMessagesCmd)
	chatCmd.AddCommand(chatEnableCmd)
	chatCmd.AddCommand(chatDisableCmd)
	rootCmd.AddCommand(chatCmd)
}

func runChatList(cmd *cobra.Command, args []string) error {
	container, cleanup, err := container2.InitializeContainer()
	if err != nil {
		return err
	}
	defer cleanup()

	input := repository.ListChatsInput{}

	// Parse account ID if provided
	if len(args) > 0 {
		var accountID int
		if _, err := fmt.Sscanf(args[0], "%d", &accountID); err != nil {
			return fmt.Errorf("invalid account ID: %w", err)
		}
		input.AccountID = &accountID
	}

	// Apply filters
	if chatTypeFilter != "" {
		input.ChatType = &chatTypeFilter
	}

	if onlyBackupEnabled {
		enabled := true
		input.BackupEnabled = &enabled
	} else if onlyBackupDisabled {
		disabled := false
		input.BackupEnabled = &disabled
	}

	chats, err := container.ChatRepository.List(input)
	if err != nil {
		return fmt.Errorf("list chats: %w", err)
	}

	if jsonOut {
		return cli.PrintJSON(map[string]interface{}{"chats": chats})
	}

	if len(chats) == 0 {
		fmt.Println("No chats found")
		return nil
	}

	headers := []string{"ID", "ACCOUNT", "TELEGRAM_ID", "TYPE", "TITLE", "USERNAME", "MEMBERS", "BACKUP"}
	rows := [][]string{}

	for _, chat := range chats {
		username := "-"
		if chat.Username != nil {
			username = "@" + *chat.Username
		}

		members := "-"
		if chat.MembersCount != nil {
			members = fmt.Sprintf("%d", *chat.MembersCount)
		}

		backup := "disabled"
		if chat.IsBackupEnabled {
			backup = "enabled"
		}

		rows = append(rows, []string{
			fmt.Sprintf("%d", chat.ID),
			fmt.Sprintf("%d", chat.AccountID),
			fmt.Sprintf("%d", chat.TelegramChatID),
			chat.ChatType,
			chat.Title,
			username,
			members,
			backup,
		})
	}

	cli.PrintTable(headers, rows)
	return nil
}

func runChatSync(cmd *cobra.Command, args []string) error {
	container, cleanup, err := container2.InitializeContainer()
	if err != nil {
		return err
	}
	defer cleanup()

	var accountID int
	if _, err := fmt.Sscanf(args[0], "%d", &accountID); err != nil {
		return fmt.Errorf("invalid account ID: %w", err)
	}

	// Get account
	account, err := container.AccountRepository.GetByID(accountID)
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}

	if account.Status != "authorized" {
		return fmt.Errorf("account %s is not authorized (status: %s)", account.Phone, account.Status)
	}

	// Create Telegram client
	ctx := context.Background()
	client, err := container.ClientFactory.NewClient(ctx, account.Phone)
	if err != nil {
		return fmt.Errorf("create telegram client: %w", err)
	}

	// Fetch all chats
	fmt.Printf("Fetching chats for account %s...\n", account.Phone)

	chats, err := client.GetChats(ctx, func(count int) error {
		fmt.Printf("\rFetched %d chats...", count)
		return nil
	})
	if err != nil {
		return fmt.Errorf("get chats: %w", err)
	}

	fmt.Printf("\n")
	fmt.Printf("Found %d chats\n", len(chats))

	// Save chats to database
	newChats := 0
	for _, chat := range chats {
		// Convert telegram.Chat to repository input
		accessHash := chat.AccessHash
		createInput := repository.CreateChatInput{
			AccountID:      account.ID,
			TelegramChatID: chat.ID,
			ChatType:       chat.Type,
			Title:          chat.Title,
			Username:       &chat.Username,
			MembersCount:   &chat.MembersCount,
			AccessHash:     &accessHash,
		}

		// Try to create, ignore if already exists
		_, err := container.ChatRepository.Create(createInput)
		if err == nil {
			newChats++
		}
	}

	cli.PrintSuccess(fmt.Sprintf("Synced %d chats (%d new)", len(chats), newChats))
	return nil
}

func runChatMessages(cmd *cobra.Command, args []string) error {
	container, cleanup, err := container2.InitializeContainer()
	if err != nil {
		return err
	}
	defer cleanup()

	var chatID int
	if _, err := fmt.Sscanf(args[0], "%d", &chatID); err != nil {
		return fmt.Errorf("invalid chat ID: %w", err)
	}

	// Get chat from database
	chat, err := container.ChatRepository.GetByID(chatID)
	if err != nil {
		return fmt.Errorf("get chat: %w", err)
	}

	// Get account
	account, err := container.AccountRepository.GetByID(chat.AccountID)
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}

	if account.Status != "authorized" {
		return fmt.Errorf("account %s is not authorized (status: %s)", account.Phone, account.Status)
	}

	// Create Telegram client
	ctx := context.Background()
	client, err := container.ClientFactory.NewClient(ctx, account.Phone)
	if err != nil {
		return fmt.Errorf("create telegram client: %w", err)
	}

	// First sync chats to populate cache
	_, err = client.GetChats(ctx, nil)
	if err != nil {
		return fmt.Errorf("sync chats: %w", err)
	}

	// Fetch messages
	fmt.Printf("Fetching latest %d messages from '%s'...\n", messagesLimit, chat.Title)

	reader, err := client.GetMessages(ctx, telegram.MessageReaderInput{
		ChatID:  chat.TelegramChatID,
		AfterID: 0, // Get latest messages
	})
	if err != nil {
		return fmt.Errorf("get messages: %w", err)
	}

	batch, err := reader.Next(ctx)
	if err != nil {
		return fmt.Errorf("fetch messages: %w", err)
	}

	messages := batch.Messages

	// Limit to requested number
	if len(messages) > messagesLimit {
		messages = messages[:messagesLimit]
	}

	if jsonOut {
		return cli.PrintJSON(map[string]interface{}{
			"chat":     chat,
			"messages": messages,
			"count":    len(messages),
		})
	}

	if len(messages) == 0 {
		fmt.Println("No messages found")
		return nil
	}

	fmt.Printf("\nFound %d messages:\n\n", len(messages))

	for _, msg := range messages {
		text := msg.Text
		if text == "" {
			text = "[No text]"
		}
		if len(text) > 100 {
			text = text[:100] + "..."
		}

		mediaMarker := ""
		if msg.Media != nil {
			mediaMarker = " [MEDIA]"
		}

		fmt.Printf("ID: %d | Date: %s%s\n",
			msg.ID,
			msg.Date.Format("2006-01-02 15:04:05"),
			mediaMarker)
		fmt.Printf("  %s\n\n", text)
	}

	cli.PrintSuccess(fmt.Sprintf("Fetched %d messages", len(messages)))
	return nil
}

func runChatEnable(cmd *cobra.Command, args []string) error {
	container, cleanup, err := container2.InitializeContainer()
	if err != nil {
		return err
	}
	defer cleanup()

	var chatID int
	if _, err := fmt.Sscanf(args[0], "%d", &chatID); err != nil {
		return fmt.Errorf("invalid chat ID: %w", err)
	}

	// Get chat to verify it exists
	chat, err := container.ChatRepository.GetByID(chatID)
	if err != nil {
		return fmt.Errorf("get chat: %w", err)
	}

	// Enable backup
	if err := container.ChatRepository.UpdateBackupEnabled(chatID, true); err != nil {
		return fmt.Errorf("enable backup: %w", err)
	}

	cli.PrintSuccess(fmt.Sprintf("Backup enabled for chat '%s' (ID: %d)", chat.Title, chat.ID))
	return nil
}

func runChatDisable(cmd *cobra.Command, args []string) error {
	container, cleanup, err := container2.InitializeContainer()
	if err != nil {
		return err
	}
	defer cleanup()

	var chatID int
	if _, err := fmt.Sscanf(args[0], "%d", &chatID); err != nil {
		return fmt.Errorf("invalid chat ID: %w", err)
	}

	// Get chat to verify it exists
	chat, err := container.ChatRepository.GetByID(chatID)
	if err != nil {
		return fmt.Errorf("get chat: %w", err)
	}

	// Disable backup
	if err := container.ChatRepository.UpdateBackupEnabled(chatID, false); err != nil {
		return fmt.Errorf("disable backup: %w", err)
	}

	cli.PrintSuccess(fmt.Sprintf("Backup disabled for chat '%s' (ID: %d)", chat.Title, chat.ID))
	return nil
}
