//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func newEmailOAuthAutoAuthService(
	userRepo UserRepository,
	settings map[string]string,
	quotaRepo UserPlatformQuotaRepository,
) *AuthService {
	cfg := &config.Config{
		JWT: config.JWTConfig{
			Secret:                   "test-secret",
			ExpireHour:               1,
			AccessTokenExpireMinutes: 60,
			RefreshTokenExpireDays:   7,
		},
		Default: config.DefaultConfig{
			UserBalance:     3.5,
			UserConcurrency: 2,
		},
	}

	settingService := NewSettingService(&settingRepoStub{values: settings}, cfg)

	return NewAuthService(
		nil, // entClient — nil, updateUserSignupSource early return
		userRepo,
		nil, // redeemRepo — invitationCode="" 时不触发
		&refreshTokenCacheStub{},
		cfg,
		settingService,
		nil, // emailService
		nil, // turnstileService
		nil, // emailQueueService
		nil, // promoService
		nil, // defaultSubAssigner — nil, assignSubscriptions early return
		nil, // affiliateService — nil, bindOAuthAffiliate early return
		quotaRepo,
	)
}

func TestEmailOAuthAuto_SnapshotsPlatformQuotaDefaults(t *testing.T) {
	userRepo := &userRepoStub{nextID: 88}
	quotaRepo := &userPlatformQuotaRepoStub{}

	svc := newEmailOAuthAutoAuthService(
		userRepo,
		map[string]string{
			SettingKeyRegistrationEnabled:   "true",
			SettingKeyDefaultPlatformQuotas: `{"gemini": {"monthly": 100.0}}`,
		},
		quotaRepo,
	)

	user, created, err := svc.createEmailOAuthUser(
		context.Background(),
		"newoauth@example.com",
		"newoauth",
		"github",
		"", // invitationCode
		"", // affiliateCode
	)
	require.NoError(t, err)
	require.True(t, created)
	require.NotNil(t, user)
	require.Equal(t, int64(88), user.ID)

	require.Len(t, quotaRepo.bulkInsertCalls, 1, "createEmailOAuthUser must snapshot platform quotas via BulkInsertInitial")

	records := quotaRepo.bulkInsertCalls[0]
	require.Len(t, records, 1, "only platforms with a configured limit get a row")
	var geminiRecord *UserPlatformQuotaRecord
	for i := range records {
		if records[i].Platform == "gemini" {
			geminiRecord = &records[i]
			break
		}
	}
	require.NotNil(t, geminiRecord, "expected gemini platform record")
	require.NotNil(t, geminiRecord.MonthlyLimitUSD)
	require.InDelta(t, 100.0, *geminiRecord.MonthlyLimitUSD, 0.0001)
}

type oauthRegistrationIPRepoStub struct {
	*userRepoStub
	guardedCalls []RegistrationGuardOptions
	guardErr     error
}

func (r *oauthRegistrationIPRepoStub) CountRegistrationsByIP(context.Context, string, *time.Time) (int, error) {
	return 0, nil
}

func (r *oauthRegistrationIPRepoStub) CountRegistrationsBySubnet(context.Context, string, *time.Time) (int, error) {
	return 0, nil
}

func (r *oauthRegistrationIPRepoStub) CreateWithRegistrationGuards(ctx context.Context, user *User, opts RegistrationGuardOptions) error {
	r.guardedCalls = append(r.guardedCalls, opts)
	if r.guardErr != nil {
		return r.guardErr
	}
	return r.userRepoStub.Create(ctx, user)
}

func TestEmailOAuthAuto_EnforcesAndRecordsRegistrationIPGuard(t *testing.T) {
	userRepo := &oauthRegistrationIPRepoStub{userRepoStub: &userRepoStub{nextID: 101}}
	svc := newEmailOAuthAutoAuthService(
		userRepo,
		map[string]string{
			SettingKeyRegistrationEnabled:            "true",
			SettingKeyRegistrationIPLimitEnabled:     "true",
			SettingKeyRegistrationIPLimitCount:       "3",
			SettingKeyRegistrationSubnetLimitEnabled: "true",
			SettingKeyRegistrationSubnetLimitCount:   "5",
		},
		nil,
	)

	didHash := HashRegistrationDeviceID("device-id-12345678")
	fpHash := HashRegistrationDeviceFingerprint("0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")
	ctx := WithRegistrationDeviceSignals(
		WithRegistrationClientIP(context.Background(), "103.151.173.206"),
		RegistrationDeviceSignals{DeviceIDHash: didHash, DeviceFPHash: fpHash},
	)
	user, created, err := svc.createEmailOAuthUser(ctx, "oauthip@example.com", "oauthip", "github", "", "")
	require.NoError(t, err)
	require.True(t, created)
	require.Equal(t, int64(101), user.ID)
	require.Len(t, userRepo.guardedCalls, 1)
	require.NotNil(t, userRepo.guardedCalls[0].IPLimit)
	require.Equal(t, "103.151.173.206", userRepo.guardedCalls[0].IPLimit.IPKey)
	require.Equal(t, "103.151.173.0/24", userRepo.guardedCalls[0].IPLimit.SubnetKey)
	require.Equal(t, didHash, userRepo.guardedCalls[0].IPLimit.DeviceIDHash)
	require.Equal(t, fpHash, userRepo.guardedCalls[0].IPLimit.DeviceFPHash)
	require.True(t, userRepo.guardedCalls[0].IPLimit.EnforceIP)
	require.True(t, userRepo.guardedCalls[0].IPLimit.EnforceSubnet)

	// Verify IP cap error propagates directly instead of being masked as ErrServiceUnavailable.
	userRepo.guardErr = ErrRegistrationIPLimitExceeded
	_, _, err = svc.createEmailOAuthUser(ctx, "oauthip2@example.com", "oauthip2", "github", "", "")
	require.ErrorIs(t, err, ErrRegistrationIPLimitExceeded)

	userRepo.guardErr = ErrRegistrationSubnetLimitExceeded
	_, _, err = svc.createEmailOAuthUser(ctx, "oauthip3@example.com", "oauthip3", "github", "", "")
	require.ErrorIs(t, err, ErrRegistrationSubnetLimitExceeded)
}

func TestEmailOAuthAuto_ConflictingCreateDoesNotClaimAnotherSignup(t *testing.T) {
	existing := &User{ID: 7, Email: "existing@example.com", Status: StatusActive}
	repo := &userRepoStub{
		createErr:    ErrEmailExists,
		usersByEmail: map[string]*User{existing.Email: existing},
	}
	svc := newEmailOAuthAutoAuthService(repo, map[string]string{SettingKeyRegistrationEnabled: "true"}, nil)
	got, created, err := svc.createEmailOAuthUser(context.Background(), existing.Email, "", "github", "", "")
	require.NoError(t, err)
	require.False(t, created)
	require.Equal(t, existing.ID, got.ID)
}
