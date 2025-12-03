package commands

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/kitos7/tg-backup/internal/cli"
	container2 "github.com/kitos7/tg-backup/internal/container"
	"github.com/kitos7/tg-backup/internal/storage"
	"github.com/kitos7/tg-backup/internal/storage/repository"
	"github.com/kitos7/tg-backup/internal/telegram"
)

var accountCmd = &cobra.Command{
	Use:   "account",
	Short: "Manage Telegram accounts",
}

var accountListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all accounts",
	RunE:  runAccountList,
}

var accountAddCmd = &cobra.Command{
	Use:   "add <phone>",
	Short: "Add new Telegram account",
	Args:  cobra.ExactArgs(1),
	RunE:  runAccountAdd,
}

var accountRemoveCmd = &cobra.Command{
	Use:   "remove <account_id>",
	Short: "Remove account",
	Args:  cobra.ExactArgs(1),
	RunE:  runAccountRemove,
}

var (
	accountStatusFilter string
	forceRemove         bool
)

func init() {
	accountListCmd.Flags().StringVar(&accountStatusFilter, "status", "", "Filter by status")
	accountRemoveCmd.Flags().BoolVarP(&forceRemove, "force", "f", false, "Remove without confirmation")

	accountCmd.AddCommand(accountListCmd)
	accountCmd.AddCommand(accountAddCmd)
	accountCmd.AddCommand(accountRemoveCmd)
	rootCmd.AddCommand(accountCmd)
}

func runAccountList(cmd *cobra.Command, args []string) error {
	container, cleanup, err := container2.InitializeContainer()
	if err != nil {
		return err
	}
	defer cleanup()

	var statusPtr *string
	if accountStatusFilter != "" {
		statusPtr = &accountStatusFilter
	}

	accounts, err := container.AccountRepository.List(repository.ListAccountsInput{Status: statusPtr})
	if err != nil {
		return fmt.Errorf("list accounts: %w", err)
	}

	if jsonOut {
		return cli.PrintJSON(map[string]interface{}{"accounts": accounts})
	}

	if len(accounts) == 0 {
		fmt.Println("No accounts found")
		return nil
	}

	headers := []string{"ID", "PHONE", "STATUS", "NAME", "USERNAME", "AUTHORIZED"}
	rows := [][]string{}

	for _, acc := range accounts {
		name := "-"
		if acc.FirstName != nil {
			name = *acc.FirstName
			if acc.LastName != nil {
				name += " " + *acc.LastName
			}
		}

		username := "-"
		if acc.Username != nil {
			username = "@" + *acc.Username
		}

		authorized := "-"
		if acc.AuthorizedAt != nil {
			authorized = acc.AuthorizedAt.Format("2006-01-02 15:04")
		}

		rows = append(rows, []string{
			fmt.Sprintf("%d", acc.ID),
			acc.Phone,
			acc.Status,
			name,
			username,
			authorized,
		})
	}

	cli.PrintTable(headers, rows)
	return nil
}

func runAccountRemove(_ *cobra.Command, args []string) error {
	container, cleanup, err := container2.InitializeContainer()
	if err != nil {
		return err
	}
	defer cleanup()

	var accountID int
	if _, err := fmt.Sscanf(args[0], "%d", &accountID); err != nil {
		return fmt.Errorf("invalid account ID: %w", err)
	}

	acc, err := container.AccountRepository.GetByID(accountID)
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}

	if !forceRemove {
		fmt.Printf("This will delete account %s and all associated data.\n", acc.Phone)
		confirmed, err := cli.Confirm("Are you sure?")
		if err != nil {
			return err
		}
		if !confirmed {
			fmt.Println("Cancelled")
			return nil
		}
	}

	if err := container.AccountRepository.Delete(accountID); err != nil {
		return fmt.Errorf("delete account: %w", err)
	}

	cli.PrintSuccess(fmt.Sprintf("Account %s removed", acc.Phone))
	return nil
}

func runAccountAdd(cmd *cobra.Command, args []string) error {
	phone := args[0]

	container, cleanup, err := container2.InitializeContainer()
	if err != nil {
		return err
	}
	defer cleanup()

	// Run migrations
	if err := storage.RunMigrations(container.DB); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	// Check if account already exists
	existing, err := container.AccountRepository.GetByPhone(phone)
	if err == nil {
		return fmt.Errorf("account %s already exists with ID %d", phone, existing.ID)
	}

	// Create account
	phoneHash := telegram.GeneratePhoneHash(phone)
	account, err := container.AccountRepository.Create(repository.CreateAccountInput{
		Phone:     phone,
		PhoneHash: phoneHash,
		Status:    "pending",
	})
	if err != nil {
		return fmt.Errorf("create account: %w", err)
	}

	fmt.Printf("Created account with ID %d\n", account.ID)

	// Create Telegram client
	ctx := cmd.Context()
	client, err := container.ClientFactory.NewClient(ctx, phone)
	if err != nil {
		return fmt.Errorf("create telegram client: %w", err)
	}

	// Start authentication
	fmt.Println("Starting authentication...")
	authChan, err := client.Authenticate(ctx)
	if err != nil {
		return fmt.Errorf("start authentication: %w", err)
	}

	// Handle auth events via channel
	for event := range authChan {
		switch event.Type {
		case telegram.AuthEventCodeNeeded:
			fmt.Printf("Verification code sent via %s\n", event.CodeRequest.SentVia)
			code, err := cli.ReadLine("Enter code: ")
			if err != nil {
				return fmt.Errorf("read code: %w", err)
			}
			// Send code response back
			authChan <- telegram.AuthEvent{
				Type:         telegram.AuthEventCodeNeeded,
				CodeResponse: &code,
			}

		case telegram.AuthEventPasswordNeeded:
			fmt.Println("Two-factor authentication is enabled")
			if event.PasswordRequest.Hint != "" {
				fmt.Printf("Hint: %s\n", event.PasswordRequest.Hint)
			}
			password, err := cli.ReadPassword("Enter 2FA password: ")
			if err != nil {
				return fmt.Errorf("read password: %w", err)
			}
			// Send password response back
			authChan <- telegram.AuthEvent{
				Type:             telegram.AuthEventPasswordNeeded,
				PasswordResponse: &password,
			}

		case telegram.AuthEventSuccess:
			// Update account with user info
			now := time.Now().Format(time.RFC3339)
			status := "authorized"
			err := container.AccountRepository.Update(repository.UpdateAccountInput{
				ID:           account.ID,
				FirstName:    &event.Success.FirstName,
				LastName:     &event.Success.LastName,
				Username:     &event.Success.Username,
				TelegramID:   &event.Success.UserID,
				Status:       &status,
				AuthorizedAt: &now,
			})
			if err != nil {
				return fmt.Errorf("update account: %w", err)
			}

			name := event.Success.FirstName
			if event.Success.LastName != "" {
				name += " " + event.Success.LastName
			}
			cli.PrintSuccess(fmt.Sprintf("Successfully authenticated as %s", name))
			return nil

		case telegram.AuthEventError:
			// Update account status to error
			status := "error"
			container.AccountRepository.Update(repository.UpdateAccountInput{
				ID:     account.ID,
				Status: &status,
			})
			return fmt.Errorf("authentication failed: %s", event.Error.Message)
		}
	}

	return nil
}
