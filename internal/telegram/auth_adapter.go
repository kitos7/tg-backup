package telegram

import (
	"context"
	"fmt"

	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
)

// authAdapter implements auth.UserAuthenticator interface and bridges
// between gotd's callback-based auth and our channel-based auth
type authAdapter struct {
	phone    string
	authChan chan AuthEvent
	ctx      context.Context
}

// Phone returns the phone number for authentication
func (a *authAdapter) Phone(_ context.Context) (string, error) {
	return a.phone, nil
}

// Password requests 2FA password from the consumer via channel
func (a *authAdapter) Password(_ context.Context) (string, error) {
	// Send password request event
	a.authChan <- AuthEvent{
		Type: AuthEventPasswordNeeded,
		PasswordRequest: &PasswordRequest{
			Hint: "", // TODO: extract hint from sentCode if available
		},
	}

	// Wait for response from consumer
	select {
	case event := <-a.authChan:
		if event.PasswordResponse != nil {
			return *event.PasswordResponse, nil
		}
		return "", fmt.Errorf("expected password response, got event type %d", event.Type)

	case <-a.ctx.Done():
		return "", a.ctx.Err()
	}
}

// Code requests verification code from the consumer via channel
func (a *authAdapter) Code(_ context.Context, sentCode *tg.AuthSentCode) (string, error) {
	// Determine how code was sent
	sentVia := "sms"
	var codeLength int
	var timeout int

	switch t := sentCode.Type.(type) {
	case *tg.AuthSentCodeTypeSMS:
		sentVia = "sms"
		codeLength = t.Length
	case *tg.AuthSentCodeTypeApp:
		sentVia = "telegram_app"
		codeLength = t.Length
	case *tg.AuthSentCodeTypeCall:
		sentVia = "call"
		codeLength = t.Length
	case *tg.AuthSentCodeTypeFlashCall:
		sentVia = "flash_call"
	}

	if sentCode.Timeout != 0 {
		timeout = sentCode.Timeout
	}

	// Send code request event
	a.authChan <- AuthEvent{
		Type: AuthEventCodeNeeded,
		CodeRequest: &CodeRequest{
			Phone:      a.phone,
			SentVia:    sentVia,
			CodeLength: codeLength,
			TimeoutSec: timeout,
		},
	}

	// Wait for response from consumer
	select {
	case event := <-a.authChan:
		if event.CodeResponse != nil {
			return *event.CodeResponse, nil
		}
		return "", fmt.Errorf("expected code response, got event type %d", event.Type)

	case <-a.ctx.Done():
		return "", a.ctx.Err()
	}
}

// AcceptTermsOfService auto-accepts TOS for backup purposes
func (a *authAdapter) AcceptTermsOfService(_ context.Context, tos tg.HelpTermsOfService) error {
	// Auto-accept TOS for backup application
	return nil
}

// SignUp rejects signup - we only support existing accounts
func (a *authAdapter) SignUp(_ context.Context) (auth.UserInfo, error) {
	a.authChan <- AuthEvent{
		Type: AuthEventError,
		Error: &AuthError{
			Message: "account does not exist - signup not supported for backup",
			Code:    "signup_not_supported",
			Fatal:   true,
		},
	}
	return auth.UserInfo{}, fmt.Errorf("signup not supported")
}
