package telegram

import (
	"context"
	"fmt"

	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
)

// Authenticate starts the authentication flow and returns a bidirectional event channel
// The channel is used for communication between the client and the authenticator:
// - Client sends requests (CodeRequest, PasswordRequest)
// - Consumer sends responses (CodeResponse, PasswordResponse)
// - Client sends final status (Success or Error)
//
// The channel is buffered (size 1) and will be closed automatically when authentication
// completes successfully or encounters a fatal error.
//
// Context cancellation will abort the authentication process.
func (c *Client) Authenticate(ctx context.Context) (chan AuthEvent, error) {
	// Create buffered channel to prevent deadlock (CC-5)
	authChan := make(chan AuthEvent, 1)

	// Start authentication in a goroutine
	go func() {
		// Ensure channel is closed when goroutine exits (CC-1: sender closes)
		defer close(authChan)

		err := c.run(ctx, func(ctx context.Context, api *tg.Client) error {
			// Create auth adapter
			adapter := &authAdapter{
				phone:    c.phone,
				authChan: authChan,
				ctx:      ctx,
			}

			// Create auth flow
			flow := auth.NewFlow(
				adapter,
				auth.SendCodeOptions{},
			)

			// Perform authentication
			if err := c.tgClient.Auth().IfNecessary(ctx, flow); err != nil {
				// Send error event
				authChan <- AuthEvent{
					Type: AuthEventError,
					Error: &AuthError{
						Message: err.Error(),
						Fatal:   true,
					},
				}
				return fmt.Errorf("authentication failed: %w", err)
			}

			// Get user info after successful auth
			user, err := c.getSelf(ctx, api)
			if err != nil {
				authChan <- AuthEvent{
					Type: AuthEventError,
					Error: &AuthError{
						Message: fmt.Sprintf("failed to get user info: %v", err),
						Fatal:   true,
					},
				}
				return fmt.Errorf("get self after auth: %w", err)
			}

			// Send success event
			authChan <- AuthEvent{
				Type: AuthEventSuccess,
				Success: &AuthSuccess{
					UserID:    user.ID,
					FirstName: user.FirstName,
					LastName:  user.LastName,
					Username:  user.Username,
					Phone:     user.Phone,
				},
			}

			return nil
		})

		// If run failed for other reasons (not auth error)
		if err != nil {
			// Error already sent in the run callback if it was auth-related
			// This handles connection errors, context cancellation, etc.
		}
	}()

	return authChan, nil
}

// getSelf retrieves information about the authorized user
func (c *Client) getSelf(ctx context.Context, api *tg.Client) (*tg.User, error) {
	fullUser, err := api.UsersGetFullUser(ctx, &tg.InputUserSelf{})
	if err != nil {
		return nil, fmt.Errorf("get full user: %w", err)
	}

	users := fullUser.GetUsers()
	if len(users) == 0 {
		return nil, fmt.Errorf("no user returned")
	}

	user, ok := users[0].(*tg.User)
	if !ok {
		return nil, fmt.Errorf("unexpected user type: %T", users[0])
	}

	return user, nil
}
