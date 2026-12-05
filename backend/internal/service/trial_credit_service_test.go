//go:build unit

package service

import (
	"context"
	"database/sql"
	"testing"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/enttest"
	"github.com/Wei-Shaw/sub2api/ent/trialcreditgrant"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "modernc.org/sqlite"
)

type trialCreditTestSettingRepo struct {
	SettingRepository
	values map[string]string
}

func (r *trialCreditTestSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	v, ok := r.values[key]
	if !ok {
		return "", ErrSettingNotFound
	}
	return v, nil
}

func (r *trialCreditTestSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := r.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

func (r *trialCreditTestSettingRepo) GetAll(_ context.Context) (map[string]string, error) {
	out := make(map[string]string, len(r.values))
	for k, v := range r.values {
		out[k] = v
	}
	return out, nil
}

func newTrialCreditTestEntClient(t *testing.T, dsn string) *dbent.Client {
	t.Helper()
	db, err := sql.Open("sqlite", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = db.Exec("PRAGMA foreign_keys = ON")
	require.NoError(t, err)
	drv := entsql.OpenDB(dialect.SQLite, db)
	client := enttest.NewClient(t, enttest.WithOptions(dbent.Driver(drv)))
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func TestTrialCreditServiceSignupAndOAuthLifecycle(t *testing.T) {
	t.Parallel()

	client := newTrialCreditTestEntClient(t, "file:trial_credit_lifecycle?mode=memory&cache=shared")
	ctx := context.Background()

	repo := &trialCreditTestSettingRepo{
		values: map[string]string{
			SettingKeyTrialCreditEnabled:              "false",
			SettingKeyTrialCreditSignupAmount:         "0.5",
			SettingKeyTrialCreditRequireEmailVerified: "true",
			SettingKeyTrialCreditOAuthBindAmount:      "0.5",
			SettingKeyTrialCreditOAuthProviders:       "google,github",
			SettingKeyTrialCreditMaxPerUser:           "1.0",
		},
	}
	settingSvc := NewSettingService(repo, &config.Config{})
	svc := NewTrialCreditService(client, settingSvc, nil, nil)

	user, err := client.User.Create().
		SetEmail("alice@example.com").
		SetPasswordHash("hash").
		SetUsername("alice").
		SetBalance(0).
		Save(ctx)
	require.NoError(t, err)

	// Disabled -> no grant
	granted, err := svc.GrantSignupBonusIfEligible(ctx, user.ID, user.Email, true)
	require.NoError(t, err)
	require.Equal(t, 0.0, granted)

	// Enable trial credits
	repo.values[SettingKeyTrialCreditEnabled] = "true"

	// Email not verified -> blocked when require_email_verified=true
	granted, err = svc.GrantSignupBonusIfEligible(ctx, user.ID, user.Email, false)
	require.NoError(t, err)
	require.Equal(t, 0.0, granted)

	// Verified email -> granted 0.5
	granted, err = svc.GrantSignupBonusIfEligible(ctx, user.ID, user.Email, true)
	require.NoError(t, err)
	require.InDelta(t, 0.5, granted, 1e-9)

	// Duplicate signup grant -> silent no-op
	granted, err = svc.GrantSignupBonusIfEligible(ctx, user.ID, user.Email, true)
	require.NoError(t, err)
	require.Equal(t, 0.0, granted)

	// Status after signup grant only
	status, err := svc.GetUserTrialCreditStatus(ctx, user.ID)
	require.NoError(t, err)
	require.True(t, status.Enabled)
	require.True(t, status.SignupClaimed)
	require.False(t, status.OAuthBindClaimed)
	require.InDelta(t, 0.5, status.TotalClaimed, 1e-9)
	require.InDelta(t, 0.5, status.RemainingClaimable, 1e-9)
	require.Equal(t, []string{"google", "github"}, status.OAuthProviders)

	// OAuth bind grant -> granted 0.5 (total 1.0)
	granted, err = svc.GrantOAuthBonusIfEligible(ctx, user.ID, "google", "google-sub-alice")
	require.NoError(t, err)
	require.InDelta(t, 0.5, granted, 1e-9)

	// Second OAuth provider on same user -> blocked by (user_id, grant_type) unique constraint
	granted, err = svc.GrantOAuthBonusIfEligible(ctx, user.ID, "github", "github-sub-alice")
	require.NoError(t, err)
	require.Equal(t, 0.0, granted)

	// Balance is 1.0
	reloaded, err := client.User.Get(ctx, user.ID)
	require.NoError(t, err)
	require.InDelta(t, 1.0, reloaded.Balance, 1e-9)

	// Status shows fully claimed
	status, err = svc.GetUserTrialCreditStatus(ctx, user.ID)
	require.NoError(t, err)
	require.True(t, status.SignupClaimed)
	require.True(t, status.OAuthBindClaimed)
	require.InDelta(t, 1.0, status.TotalClaimed, 1e-9)
	require.Equal(t, 0.0, status.RemainingClaimable)
}

func TestTrialCreditServiceAntiAbuseAcrossAccountsAndGDPRDelete(t *testing.T) {
	t.Parallel()

	client := newTrialCreditTestEntClient(t, "file:trial_credit_anti_abuse?mode=memory&cache=shared")
	ctx := context.Background()

	repo := &trialCreditTestSettingRepo{
		values: map[string]string{
			SettingKeyTrialCreditEnabled:              "true",
			SettingKeyTrialCreditSignupAmount:         "0.5",
			SettingKeyTrialCreditRequireEmailVerified: "false",
			SettingKeyTrialCreditOAuthBindAmount:      "0.5",
			SettingKeyTrialCreditOAuthProviders:       "google,github",
			SettingKeyTrialCreditMaxPerUser:           "1.0",
		},
	}
	settingSvc := NewSettingService(repo, &config.Config{})
	trialSvc := NewTrialCreditService(client, settingSvc, nil, nil)
	gdprSvc := NewGDPRService(client, nil, nil, nil)

	user1, err := client.User.Create().
		SetEmail("bob@gmail.com").
		SetPasswordHash("hash").
		SetSignupSource("google").
		SetBalance(0).
		Save(ctx)
	require.NoError(t, err)

	g1, err := trialSvc.GrantSignupBonusIfEligible(ctx, user1.ID, user1.Email, true)
	require.NoError(t, err)
	require.InDelta(t, 0.5, g1, 1e-9)

	g2, err := trialSvc.GrantOAuthBonusIfEligible(ctx, user1.ID, "google", "google-uid-999")
	require.NoError(t, err)
	require.InDelta(t, 0.5, g2, 1e-9)

	// User 1 deletes their account via GDPR self-service
	require.NoError(t, gdprSvc.DeleteAccount(ctx, user1.ID, GDPRDeleteAccountRequest{
		ConfirmEmail: "bob@gmail.com",
	}))

	// Verify trial_credit_grants rows survived deletion
	grantCount, err := client.TrialCreditGrant.Query().Where(trialcreditgrant.UserIDEQ(user1.ID)).Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 2, grantCount)

	// User 2 re-registers with a Gmail dot+plus alias and binds the same Google UID
	user2, err := client.User.Create().
		SetEmail("b.o.b+new@gmail.com").
		SetPasswordHash("hash").
		SetSignupSource("google").
		SetBalance(0).
		Save(ctx)
	require.NoError(t, err)

	// Both signup (canonical email dedup) and OAuth bind (provider_subject dedup) must be 0
	g3, err := trialSvc.GrantSignupBonusIfEligible(ctx, user2.ID, user2.Email, true)
	require.NoError(t, err)
	require.Equal(t, 0.0, g3)

	g4, err := trialSvc.GrantOAuthBonusIfEligible(ctx, user2.ID, "google", "google-uid-999")
	require.NoError(t, err)
	require.Equal(t, 0.0, g4)

	reloaded2, err := client.User.Get(ctx, user2.ID)
	require.NoError(t, err)
	require.Equal(t, 0.0, reloaded2.Balance)
}

func TestTrialCreditServiceLifetimeCapAndProviderFilter(t *testing.T) {
	t.Parallel()

	client := newTrialCreditTestEntClient(t, "file:trial_credit_cap?mode=memory&cache=shared")
	ctx := context.Background()

	repo := &trialCreditTestSettingRepo{
		values: map[string]string{
			SettingKeyTrialCreditEnabled:              "true",
			SettingKeyTrialCreditSignupAmount:         "0.8",
			SettingKeyTrialCreditRequireEmailVerified: "false",
			SettingKeyTrialCreditOAuthBindAmount:      "0.5",
			SettingKeyTrialCreditOAuthProviders:       "github",
			SettingKeyTrialCreditMaxPerUser:           "1.0",
		},
	}
	settingSvc := NewSettingService(repo, &config.Config{})
	svc := NewTrialCreditService(client, settingSvc, nil, nil)

	user, err := client.User.Create().
		SetEmail("cap@example.com").
		SetPasswordHash("hash").
		SetBalance(0).
		Save(ctx)
	require.NoError(t, err)

	// Signup grants 0.8
	g1, err := svc.GrantSignupBonusIfEligible(ctx, user.ID, user.Email, false)
	require.NoError(t, err)
	require.InDelta(t, 0.8, g1, 1e-9)

	// Google is NOT in oauth_providers ("github" only) -> 0
	gGoogle, err := svc.GrantOAuthBonusIfEligible(ctx, user.ID, "google", "g-1")
	require.NoError(t, err)
	require.Equal(t, 0.0, gGoogle)

	// GitHub IS allowed, but capped at remaining 0.2 (1.0 - 0.8)
	gGitHub, err := svc.GrantOAuthBonusIfEligible(ctx, user.ID, "github", "gh-1")
	require.NoError(t, err)
	require.InDelta(t, 0.2, gGitHub, 1e-9)

	reloaded, err := client.User.Get(ctx, user.ID)
	require.NoError(t, err)
	require.InDelta(t, 1.0, reloaded.Balance, 1e-9)
}
