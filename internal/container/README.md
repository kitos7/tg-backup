# Container Package

This package provides dependency injection using [Google Wire](https://github.com/google/wire) for managing application dependencies.

## Overview

The container holds the database connection and provides a cleanup function to properly release resources.

## Structure

- `container.go` - Defines the Container struct
- `wire.go` - Wire provider functions and injector declaration
- `wire_gen.go` - Generated Wire code (do not edit manually)
- `container_test.go` - Tests for the container
- `example_usage.go` - Usage examples

## Usage

### Basic Usage

```go
import "github.com/kitos7/tg-backup/internal/container"

func runCommand(cmd *cobra.Command, args []string) error {
    // Initialize the container with the data directory
    container, cleanup, err := container.InitializeContainer(dataDir)
    if err != nil {
        return fmt.Errorf("initialize container: %w", err)
    }
    defer cleanup() // Always defer cleanup to ensure resources are released

    // Use the database from the container
    if err := container.DB.Ping(); err != nil {
        return fmt.Errorf("ping database: %w", err)
    }

    // Your command logic here...
    // Example: query the database
    rows, err := container.DB.Query("SELECT * FROM accounts")
    if err != nil {
        return fmt.Errorf("query accounts: %w", err)
    }
    defer rows.Close()

    return nil
}
```

## Regenerating Wire Code

If you modify `wire.go`, regenerate the wire code:

```bash
cd internal/container
wire
```

Or use the go:generate directive:

```bash
go generate ./internal/container
```

## Testing

Run tests with:

```bash
go test ./internal/container/...
```

Run tests with race detector:

```bash
go test -race ./internal/container/...
```

## Adding New Dependencies

To add new dependencies to the container:

1. Add the field to the `Container` struct in `container.go`
2. Create a provider function in `wire.go` (or add it to `ProvideDB` if it's a cleanup function)
3. Add the provider to the `wire.Build()` call in `InitializeContainer`
4. Regenerate wire code: `wire`
5. Update tests as needed

### Example: Adding a Logger

```go
// In container.go
type Container struct {
    DB     *sql.DB
    Logger *slog.Logger
}

// In wire.go
func ProvideLogger() *slog.Logger {
    return slog.New(slog.NewJSONHandler(os.Stdout, nil))
}

func InitializeContainer(dataDir string) (*Container, func(), error) {
    wire.Build(
        ProvideDB,
        ProvideLogger,
        wire.Struct(new(Container), "*"),
    )
    return nil, nil, nil
}
```

## Design Decisions

- **Cleanup Function**: Returned separately from the container to ensure resources are properly released
- **Wire over Manual DI**: Provides compile-time dependency resolution and reduces boilerplate
- **Single Responsibility**: Container only holds dependencies, initialization logic is in providers
- **Error Handling**: All providers return errors using `%w` wrapping (ERR-1)
- **Testing**: Hermetic tests using temporary directories (T-1)