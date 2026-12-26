package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDeliverableRealEmailAndCircuitBreakerFlag(t *testing.T) {
	require.True(t, isDeliverableRealEmail("alice@example.com"))
	require.True(t, isDeliverableRealEmail("Alice.Bob+1@sub.company.io"))
	require.False(t, isDeliverableRealEmail(""))
	require.False(t, isDeliverableRealEmail("alice@localhost"))
	require.False(t, isDeliverableRealEmail("alice@foo.local"))
	require.False(t, isDeliverableRealEmail("dingtalk-123@dingtalk-connect.invalid"))
	require.False(t, isDeliverableRealEmail("not-an-email"))

	// Circuit breaker defaults to enabled unless explicitly set to false.
	var nilAcc *Account
	require.True(t, nilAcc.IsCircuitBreakerEnabled())
	require.True(t, (&Account{}).IsCircuitBreakerEnabled())
	require.True(t, (&Account{Extra: map[string]any{AccountExtraCircuitBreakerEnabled: true}}).IsCircuitBreakerEnabled())
	require.False(t, (&Account{Extra: map[string]any{AccountExtraCircuitBreakerEnabled: false}}).IsCircuitBreakerEnabled())
	require.False(t, (&Account{Extra: map[string]any{AccountExtraCircuitBreakerEnabled: "false"}}).IsCircuitBreakerEnabled())
	require.False(t, (&Account{Extra: map[string]any{AccountExtraCircuitBreakerEnabled: 0}}).IsCircuitBreakerEnabled())
}

type p1AdminResetTokenCacheStub struct {
	EmailCache
	stored *PasswordResetTokenData
}

func (s *p1AdminResetTokenCacheStub) GetPasswordResetToken(context.Context, string) (*PasswordResetTokenData, error) {
	return s.stored, nil
}

func TestAdminIssuedPasswordResetTokenVerification(t *testing.T) {
	ctx := context.Background()
	rawToken := "admin-one-time-token-secret-123"
	cache := &p1AdminResetTokenCacheStub{
		stored: &PasswordResetTokenData{
			Token:       hashPasswordResetToken(rawToken),
			CreatedAt:   time.Now(),
			AdminIssued: true,
		},
	}
	emailSvc := &EmailService{cache: cache}

	require.True(t, emailSvc.IsAdminIssuedPasswordResetToken(ctx, "alice@example.com", rawToken))
	require.False(t, emailSvc.IsAdminIssuedPasswordResetToken(ctx, "alice@example.com", "wrong-token"))

	// Self-service token is NOT admin-issued.
	cache.stored.AdminIssued = false
	require.False(t, emailSvc.IsAdminIssuedPasswordResetToken(ctx, "alice@example.com", rawToken))
}
