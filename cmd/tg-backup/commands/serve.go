package commands

import (
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/kitos7/tg-backup/internal/api"
	container2 "github.com/kitos7/tg-backup/internal/container"
	"github.com/kitos7/tg-backup/internal/storage"
)

var (
	servePort int
	serveHost string
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start HTTP server",
	RunE:  runServe,
}

func init() {
	serveCmd.Flags().IntVar(&servePort, "port", 0, "HTTP server port (overrides HTTP_PORT)")
	serveCmd.Flags().StringVar(&serveHost, "host", "0.0.0.0", "Host to bind to")
	rootCmd.AddCommand(serveCmd)
}

func runServe(cmd *cobra.Command, args []string) error {
	container, cleanup, err := container2.InitializeContainer()
	if err != nil {
		return err
	}
	defer cleanup()

	if servePort > 0 {
		container.Config.HTTPPort = servePort
	}

	if err := storage.RunMigrations(container.DB); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	server := api.NewServer(api.ServerInput{
		Config: container.Config,
		DB:     container.DB,
	})

	errCh := make(chan error, 1)
	go func() {
		errCh <- server.Start()
	}()

	slog.Info("tg-backup server started", "port", container.Config.HTTPPort, "data_dir", container.Config.DataDir)
	fmt.Printf("Starting tg-backup server...\n")
	fmt.Printf("Data directory: %s\n", container.Config.DataDir)
	fmt.Printf("HTTP server listening on http://%s:%d\n", serveHost, container.Config.HTTPPort)
	fmt.Printf("Press Ctrl+C to stop\n")

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errCh:
		return err
	case <-sigCh:
		slog.Info("Shutting down...")
		return server.Shutdown()
	}
}
