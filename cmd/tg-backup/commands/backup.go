package commands

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/kitos7/tg-backup/internal/backup"
	container2 "github.com/kitos7/tg-backup/internal/container"
)

var backupCmd = &cobra.Command{
	Use:   "backup",
	Short: "Manage backups",
}

var backupStartCmd = &cobra.Command{
	Use:   "start <account_id>",
	Short: "Start incremental backup for an account",
	Args:  cobra.ExactArgs(1),
	RunE:  runBackupStart,
}

var (
	batchSize int
)

func init() {
	backupStartCmd.Flags().IntVar(&batchSize, "batch-size", 100, "Batch size for fetching messages (1-1000)")

	backupCmd.AddCommand(backupStartCmd)
	rootCmd.AddCommand(backupCmd)
}

func runBackupStart(cmd *cobra.Command, args []string) error {
	container, cleanup, err := container2.InitializeContainer()
	if err != nil {
		return err
	}
	defer cleanup()

	var accountID int
	if _, err := fmt.Sscanf(args[0], "%d", &accountID); err != nil {
		return fmt.Errorf("invalid account ID: %w", err)
	}

	if accountID <= 0 {
		return fmt.Errorf("account ID must be positive, got: %d", accountID)
	}

	// Get account
	account, err := container.AccountRepository.GetByID(accountID)
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}

	if account.Status != "authorized" {
		return fmt.Errorf("account %s is not authorized (status: %s)", account.Phone, account.Status)
	}

	// Print start message
	fmt.Printf("Starting backup for account %s...\n\n", account.Phone)

	// Create executor
	ctx := cmd.Context()
	client, err := container.ClientFactory.NewClient(ctx, account.Phone)
	if err != nil {
		return fmt.Errorf("create client error: %w", err)
	}
	summary, err := container.BackupExecutor.Run(
		ctx,
		client,
		account,
		func(progress backup.Progress) error {
			fmt.Printf("\r[%d/%d] Processing: %s | Total: %d messages (%d new)",
				progress.ChatsProcessed,
				progress.ChatsTotal,
				progress.CurrentChat,
				progress.MessagesTotal,
				progress.MessagesNew,
			)
			return nil
		},
	)

	if err != nil {
		return fmt.Errorf("run backup: %w", err)
	}

	// Print summary
	fmt.Printf("\n\nBackup completed in %s\n", summary.Duration.Round(time.Second))
	fmt.Printf("Chats: %d/%d succeeded (%d failed)\n",
		summary.ChatsSucceeded, summary.ChatsTotal, summary.ChatsFailed)
	fmt.Printf("Messages: %d total, %d new\n", summary.MessagesTotal, summary.MessagesNew)

	// Print failures if any
	if summary.ChatsFailed > 0 {
		fmt.Printf("\nFailed chats:\n")
		for _, result := range summary.ChatResults {
			if !result.Success {
				fmt.Printf("  - %s: %v\n", result.ChatTitle, result.Error)
			}
		}
	}

	return nil
}
