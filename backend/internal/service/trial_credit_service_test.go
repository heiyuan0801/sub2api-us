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
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS user_trial_credit_balances (
			user_id INTEGER PRIMARY KEY,
			remaining_balance REAL NOT NULL DEFAULT 0,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)
	`)
	require.NoError(t, err)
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

func TestTrialCreditServiceRemainingBalanceAndAllowedGroups(t *testing.T) {
	t.Parallel()

	client := newTrialCreditTestEntClient(t, "file:trial_credit_allowed_groups?mode=memory&cache=shared")
	ctx := context.Background()

	grpAllowed, err := client.Group.Create().
		SetName("Trial Sandbox").
		SetPlatform(PlatformOpenAI).
		SetStatus(StatusActive).
		Save(ctx)
	require.NoError(t, err)

	grpOther, err := client.Group.Create().
		SetName("Paid Only").
		SetPlatform(PlatformAnthropic).
		SetStatus(StatusActive).
		Save(ctx)
	require.NoError(t, err)
	_ = grpOther

	repo := &trialCreditTestSettingRepo{
		values: map[string]string{
			SettingKeyTrialCreditEnabled:              "true",
			SettingKeyTrialCreditSignupAmount:         "1.0",
			SettingKeyTrialCreditRequireEmailVerified: "false",
			SettingKeyTrialCreditOAuthBindAmount:      "0.5",
			SettingKeyTrialCreditOAuthProviders:       "google",
			SettingKeyTrialCreditMaxPerUser:           "1.5",
			SettingKeyTrialCreditAllowedGroupIDs:      MarshalTrialCreditAllowedGroupIDs([]int64{grpAllowed.ID}),
		},
	}
	settingSvc := NewSettingService(repo, &config.Config{})
	svc := NewTrialCreditService(client, settingSvc, nil, nil)

	user, err := client.User.Create().
		SetEmail("trial-groups@example.com").
		SetPasswordHash("hash").
		SetBalance(0).
		Save(ctx)
	require.NoError(t, err)

	// Grant 1.0 signup bonus -> remaining trial balance becomes 1.0
	granted, err := svc.GrantSignupBonusIfEligible(ctx, user.ID, user.Email, true)
	require.NoError(t, err)
	require.InDelta(t, 1.0, granted, 1e-9)

	remaining, err := svc.GetUserRemainingTrialCredit(ctx, user.ID)
	require.NoError(t, err)
	require.InDelta(t, 1.0, remaining, 1e-9)

	// Status exposes remaining_trial_balance + allowed_group_ids + allowed_groups
	status, err := svc.GetUserTrialCreditStatus(ctx, user.ID)
	require.NoError(t, err)
	require.InDelta(t, 1.0, status.RemainingTrialBalance, 1e-9)
	require.Equal(t, []int64{grpAllowed.ID}, status.AllowedGroupIDs)
	require.Len(t, status.AllowedGroups, 1)
	require.Equal(t, grpAllowed.ID, status.AllowedGroups[0].ID)
	require.Equal(t, "Trial Sandbox", status.AllowedGroups[0].Name)
	require.Equal(t, PlatformOpenAI, status.AllowedGroups[0].Platform)

	// Simulate paid top-up (+10.0 -> total balance 11.0, trial balance stays 1.0)
	require.NoError(t, client.User.UpdateOneID(user.ID).AddBalance(10.0).Exec(ctx))

	// Non-deductible spend (3.0 in paid-only group): wallet balance becomes 8.0, trial credit stays 1.0
	require.NoError(t, client.User.UpdateOneID(user.ID).AddBalance(-3.0).Exec(ctx))
	require.NoError(t, svc.DeductUserTrialCredit(ctx, user.ID, 3.0, false))
	remaining, err = svc.GetUserRemainingTrialCredit(ctx, user.ID)
	require.NoError(t, err)
	require.InDelta(t, 1.0, remaining, 1e-9)

	// Deductible spend (0.4 in allowed group): remaining trial credit reduces to 0.6
	require.NoError(t, client.User.UpdateOneID(user.ID).AddBalance(-0.4).Exec(ctx))
	require.NoError(t, svc.DeductUserTrialCredit(ctx, user.ID, 0.4, true))
	remaining, err = svc.GetUserRemainingTrialCredit(ctx, user.ID)
	require.NoError(t, err)
	require.InDelta(t, 0.6, remaining, 1e-9)

	// Overshoot clamp: if user balance drops below remaining trial (e.g. 0.2), non-deductible clamp lowers it to 0.2
	require.NoError(t, client.User.UpdateOneID(user.ID).SetBalance(0.2).Exec(ctx))
	require.NoError(t, svc.DeductUserTrialCredit(ctx, user.ID, 7.4, false))
	remaining, err = svc.GetUserRemainingTrialCredit(ctx, user.ID)
	require.NoError(t, err)
	require.InDelta(t, 0.2, remaining, 1e-9)
}

func TestNormalizeTrialCreditIPBucket(t *testing.T) {
	require.Equal(t, "178.150.68.140", NormalizeTrialCreditIPBucket("178.150.68.140"))
	require.Equal(t, "178.150.68.140", NormalizeTrialCreditIPBucket("::ffff:178.150.68.140"))
	require.Equal(t, "2600:1f16:1aa0:fe00::/64", NormalizeTrialCreditIPBucket("2600:1f16:1aa0:fe00:3f50:a629:e434:c694"))
	require.Equal(t, "2600:1f16:1aa0:fe00::/64", NormalizeTrialCreditIPBucket("2600:1f16:1aa0:fe00::1"))
	require.Equal(t, "", NormalizeTrialCreditIPBucket(""))
	require.Equal(t, "", NormalizeTrialCreditIPBucket("not-an-ip"))
}

func TestTrialCreditService_DeduplicatesGrantsPerIPAndIPv6Subnet(t *testing.T) {
	t.Parallel()

	client := newTrialCreditTestEntClient(t, "file:trial_credit_ip_dedup?mode=memory&cache=shared")
	ctx := context.Background()

	_, err := client.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS trial_credit_ip_claims (
			ip_bucket  VARCHAR(64) NOT NULL,
			grant_type VARCHAR(32) NOT NULL,
			user_id    BIGINT NOT NULL,
			raw_ip     VARCHAR(64) NOT NULL DEFAULT '',
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (ip_bucket, grant_type)
		);
	`)
	require.NoError(t, err)

	repo := &trialCreditTestSettingRepo{
		values: map[string]string{
			SettingKeyTrialCreditEnabled:              "true",
			SettingKeyTrialCreditSignupAmount:         "2.0",
			SettingKeyTrialCreditRequireEmailVerified: "false",
			SettingKeyTrialCreditMaxPerUser:           "5.0",
		},
	}
	settingSvc := NewSettingService(repo, &config.Config{})
	svc := NewTrialCreditService(client, settingSvc, nil, nil)

	createUser := func(email string) *dbent.User {
		u, err := client.User.Create().SetEmail(email).SetPasswordHash("hash").SetBalance(0).Save(ctx)
		require.NoError(t, err)
		return u
	}

	// First signup from IPv4 receives $2.00
	u1 := createUser("first@example.com")
	g1, err := svc.GrantSignupBonusIfEligible(WithTrialCreditClientIP(ctx, "178.150.68.140"), u1.ID, u1.Email, true)
	require.NoError(t, err)
	require.InDelta(t, 2.0, g1, 1e-9)

	// Second distinct user from the exact same IPv4 gets $0.00 (no error)
	u2 := createUser("second@example.com")
	g2, err := svc.GrantSignupBonusIfEligible(WithTrialCreditClientIP(ctx, "178.150.68.140"), u2.ID, u2.Email, true)
	require.NoError(t, err)
	require.Zero(t, g2)

	// First signup from an IPv6 /64 receives $2.00
	u3 := createUser("v6-a@example.com")
	g3, err := svc.GrantSignupBonusIfEligible(WithTrialCreditClientIP(ctx, "2600:1f16:1aa0:fe00::1"), u3.ID, u3.Email, true)
	require.NoError(t, err)
	require.InDelta(t, 2.0, g3, 1e-9)

	// Different address in the same IPv6 /64 subnet gets $0.00
	u4 := createUser("v6-b@example.com")
	g4, err := svc.GrantSignupBonusIfEligible(WithTrialCreditClientIP(ctx, "2600:1f16:1aa0:fe00:dead:beef::99"), u4.ID, u4.Email, true)
	require.NoError(t, err)
	require.Zero(t, g4)

	// Different IP gets $2.00 normally
	u5 := createUser("legit@example.com")
	g5, err := svc.GrantSignupBonusIfEligible(WithTrialCreditClientIP(ctx, "8.8.8.8"), u5.ID, u5.Email, true)
	require.NoError(t, err)
	require.InDelta(t, 2.0, g5, 1e-9)
}
