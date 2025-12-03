package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	container2 "github.com/kitos7/tg-backup/internal/container"
	"github.com/kitos7/tg-backup/internal/storage"
)

var (
	migrateDown   int
	migrateStatus bool
)

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Run database migrations",
	RunE:  runMigrate,
}

func init() {
	migrateCmd.Flags().IntVar(&migrateDown, "down", 0, "Rollback N migrations")
	migrateCmd.Flags().BoolVar(&migrateStatus, "status", false, "Show migration status")
	rootCmd.AddCommand(migrateCmd)
}

func runMigrate(cmd *cobra.Command, args []string) error {
	container, cleanup, err := container2.InitializeContainer()
	if err != nil {
		return err
	}
	defer cleanup()

	if migrateStatus {
		fmt.Println("Migration status check not implemented yet")
		return nil
	}

	var steps *int
	if migrateDown > 0 {
		negSteps := -migrateDown
		steps = &negSteps
	}

	if err := storage.Migrate(storage.MigrateInput{DB: container.DB, Steps: steps}); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	if migrateDown > 0 {
		fmt.Printf("✓ Rolled back %d migrations\n", migrateDown)
	} else {
		fmt.Println("✓ Migrations applied successfully")
	}

	return nil
}
