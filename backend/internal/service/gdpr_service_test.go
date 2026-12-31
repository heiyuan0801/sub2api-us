//go:build unit

package service

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/ent/apikey"
	"github.com/Wei-Shaw/sub2api/ent/authidentity"
	"github.com/Wei-Shaw/sub2api/ent/schema/mixins"
	"github.com/Wei-Shaw/sub2api/ent/trialcreditgrant"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

type gdprTestPMCleaner struct {
	removedUserIDs []int64
}

func (c *gdprTestPMCleaner) RemovePaymentMethod(_ context.Context, userID int64) (*AutoTopUpStatus, error) {
	c.removedUserIDs = append(c.removedUserIDs, userID)
	return &AutoTopUpStatus{}, nil
}

type gdprTestSessionRevoker struct {
	revokedUserIDs []int64
}

func (r *gdprTestSessionRevoker) RevokeAllUserTokens(_ context.Context, userID int64) error {
	r.revokedUserIDs = append(r.revokedUserIDs, userID)
	return nil
}

type gdprTestCacheInvalidator struct {
	keys    []string
	userIDs []int64
}

func (c *gdprTestCacheInvalidator) InvalidateAuthCacheByKey(_ context.Context, key string) {
	c.keys = append(c.keys, key)
}
func (c *gdprTestCacheInvalidator) InvalidateAuthCacheByUserID(_ context.Context, userID int64) {
	c.userIDs = append(c.userIDs, userID)
}
func (c *gdprTestCacheInvalidator) InvalidateAuthCacheByGroupID(context.Context, int64) {}

func TestGDPRServiceExportStripsAllSecrets(t *testing.T) {
	t.Parallel()

	client := newTrialCreditTestEntClient(t, "file:gdpr_export_test?mode=memory&cache=shared")
	ctx := context.Background()

	totpSecret := "ENC_TOTP_SUPER_SECRET_VALUE"
	hashBytes, err := bcrypt.GenerateFromPassword([]byte("MySecretPass!99"), bcrypt.MinCost)
	require.NoError(t, err)

	u, err := client.User.Create().
		SetEmail("privacy@example.com").
		SetUsername("privuser").
		SetPasswordHash(string(hashBytes)).
		SetTotpEnabled(true).
		SetTotpSecretEncrypted(totpSecret).
		SetBillingName("Acme Labs").
		SetBillingAddress("100 Market St").
		SetBillingCountry("US").
		SetBillingTaxID("US-99-111").
		SetBalance(42.5).
		Save(ctx)
	require.NoError(t, err)

	_, err = client.AuthIdentity.Create().
		SetUserID(u.ID).
		SetProviderType("google").
		SetProviderKey("google").
		SetProviderSubject("google-sub-42").
		SetMetadata(map[string]any{"access_token": "ya29.secret_oauth_token"}).
		Save(ctx)
	require.NoError(t, err)

	rawKey := "sk-supersecretkeyvalue9876"
	_, err = client.APIKey.Create().
		SetUserID(u.ID).
		SetKey(rawKey).
		SetName("Prod Key").
		SetStatus(StatusActive).
		SetQuota(100).
		SetQuotaUsed(12.5).
		Save(ctx)
	require.NoError(t, err)

	_, err = client.PaymentOrder.Create().
		SetUserID(u.ID).
		SetUserEmail(u.Email).
		SetUserName(u.Username).
		SetAmount(50).
		SetPayAmount(50).
		SetRechargeCode("rc_1").
		SetOutTradeNo("sub2_order_99").
		SetPaymentType("stripe").
		SetPaymentTradeNo("pi_99").
		SetOrderType("balance").
		SetStatus("COMPLETED").
		SetExpiresAt(time.Now().Add(time.Hour)).
		SetClientIP("127.0.0.1").
		SetSrcHost("example.com").
		SetProviderSnapshot(map[string]any{"currency": "USD", "internal_secret": "do_not_export"}).
		Save(ctx)
	require.NoError(t, err)

	tm, err := client.Team.Create().
		SetName("Core Eng").
		SetOwnerUserID(u.ID).
		SetStatus(TeamStatusActive).
		Save(ctx)
	require.NoError(t, err)

	_, err = client.TeamMember.Create().
		SetTeamID(tm.ID).
		SetUserID(u.ID).
		SetRole(TeamRoleOwner).
		SetStatus(TeamStatusActive).
		Save(ctx)
	require.NoError(t, err)

	svc := NewGDPRService(client, nil, nil, nil)
	export, err := svc.ExportUserData(ctx, u.ID)
	require.NoError(t, err)

	rawJSON, err := json.Marshal(export)
	require.NoError(t, err)
	body := string(rawJSON)

	// Must NOT leak any secret fields
	require.NotContains(t, body, string(hashBytes))
	require.NotContains(t, body, totpSecret)
	require.NotContains(t, body, rawKey)
	require.NotContains(t, body, "ya29.secret_oauth_token")
	require.NotContains(t, body, "do_not_export")
	require.NotContains(t, body, "password_hash")
	require.NotContains(t, body, "totp_secret")

	// Must contain sanitized account data
	require.Equal(t, "privacy@example.com", export.Profile.Email)
	require.Equal(t, "Acme Labs", export.BillingProfile.BillingName)
	require.Len(t, export.AuthIdentities, 1)
	require.Equal(t, "google", export.AuthIdentities[0].ProviderType)
	require.Len(t, export.APIKeys, 1)
	require.Equal(t, "sk-***9876", export.APIKeys[0].MaskedKey)
	require.Len(t, export.PaymentOrders, 1)
	require.Equal(t, "USD", export.PaymentOrders[0].Currency)
	require.Len(t, export.TeamMemberships, 1)
	require.Equal(t, "Core Eng", export.TeamMemberships[0].TeamName)
}

func TestGDPRServiceDeleteAccountGuardsAndCleanup(t *testing.T) {
	t.Parallel()

	client := newTrialCreditTestEntClient(t, "file:gdpr_delete_test?mode=memory&cache=shared")
	ctx := context.Background()

	cleaner := &gdprTestPMCleaner{}
	revoker := &gdprTestSessionRevoker{}
	invalidator := &gdprTestCacheInvalidator{}

	svc := NewGDPRService(client, nil, nil, invalidator)
	svc.autoTopUpCleaner = cleaner
	svc.sessionRevoker = revoker

	passHash, err := bcrypt.GenerateFromPassword([]byte("CorrectPass123!"), bcrypt.MinCost)
	require.NoError(t, err)

	// 1. Admin account cannot self-delete
	adminUser, err := client.User.Create().
		SetEmail("admin@example.com").
		SetPasswordHash(string(passHash)).
		SetRole(RoleAdmin).
		Save(ctx)
	require.NoError(t, err)

	err = svc.DeleteAccount(ctx, adminUser.ID, GDPRDeleteAccountRequest{
		ConfirmEmail: "admin@example.com",
		Password:     "CorrectPass123!",
	})
	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, infraerrors.Code(err))
	require.Equal(t, "ADMIN_ACCOUNT_DELETE_FORBIDDEN", infraerrors.Reason(err))

	// 2. Regular email user + team with another active member
	user, err := client.User.Create().
		SetEmail("dev@example.com").
		SetPasswordHash(string(passHash)).
		SetSignupSource("email").
		SetBillingName("Dev LLC").
		Save(ctx)
	require.NoError(t, err)

	otherMember, err := client.User.Create().
		SetEmail("colleague@example.com").
		SetPasswordHash(string(passHash)).
		Save(ctx)
	require.NoError(t, err)

	_, err = client.AuthIdentity.Create().
		SetUserID(user.ID).
		SetProviderType("email").
		SetProviderKey("email").
		SetProviderSubject("dev@example.com").
		Save(ctx)
	require.NoError(t, err)

	rawKey := "sk-dev-active-key-123456"
	keyRow, err := client.APIKey.Create().
		SetUserID(user.ID).
		SetKey(rawKey).
		SetName("My Key").
		SetStatus(StatusActive).
		Save(ctx)
	require.NoError(t, err)

	_, err = client.TrialCreditGrant.Create().
		SetUserID(user.ID).
		SetGrantType(TrialCreditGrantTypeSignup).
		SetProvider(TrialCreditProviderEmail).
		SetProviderSubject("dev@example.com").
		SetAmount(0.5).
		Save(ctx)
	require.NoError(t, err)

	tm, err := client.Team.Create().
		SetName("Shared Team").
		SetOwnerUserID(user.ID).
		SetStatus(TeamStatusActive).
		Save(ctx)
	require.NoError(t, err)
	_, err = client.TeamMember.Create().SetTeamID(tm.ID).SetUserID(user.ID).SetRole(TeamRoleOwner).SetStatus(TeamStatusActive).Save(ctx)
	require.NoError(t, err)
	otherMemRow, err := client.TeamMember.Create().SetTeamID(tm.ID).SetUserID(otherMember.ID).SetRole(TeamRoleMember).SetStatus(TeamStatusActive).Save(ctx)
	require.NoError(t, err)
	mobileState, err := svc.MobileAccount(ctx, user.ID)
	require.NoError(t, err)
	require.Contains(t, mobileState.Blockers, "TEAM_OWNERSHIP_ACTIVE")

	// Wrong confirm_email -> 400
	err = svc.DeleteAccount(ctx, user.ID, GDPRDeleteAccountRequest{ConfirmEmail: "wrong@example.com", Password: "CorrectPass123!"})
	require.Equal(t, http.StatusBadRequest, infraerrors.Code(err))
	require.Equal(t, "CONFIRM_EMAIL_MISMATCH", infraerrors.Reason(err))

	// Missing password -> 400
	err = svc.DeleteAccount(ctx, user.ID, GDPRDeleteAccountRequest{ConfirmEmail: "dev@example.com"})
	require.Equal(t, http.StatusBadRequest, infraerrors.Code(err))
	require.Equal(t, "PASSWORD_REQUIRED", infraerrors.Reason(err))

	// Wrong password -> 400
	err = svc.DeleteAccount(ctx, user.ID, GDPRDeleteAccountRequest{ConfirmEmail: "dev@example.com", Password: "wrong"})
	require.Equal(t, http.StatusBadRequest, infraerrors.Code(err))
	require.Equal(t, "PASSWORD_INCORRECT", infraerrors.Reason(err))

	// Active multi-member team -> 409 TEAM_OWNERSHIP_ACTIVE
	err = svc.DeleteAccount(ctx, user.ID, GDPRDeleteAccountRequest{ConfirmEmail: "dev@example.com", Password: "CorrectPass123!"})
	require.Equal(t, http.StatusConflict, infraerrors.Code(err))
	require.Equal(t, "TEAM_OWNERSHIP_ACTIVE", infraerrors.Reason(err))

	// Remove the other member so team is solo, then delete succeeds
	_, err = client.TeamMember.UpdateOneID(otherMemRow.ID).SetStatus("removed").Save(ctx)
	require.NoError(t, err)

	require.NoError(t, svc.DeleteAccount(ctx, user.ID, GDPRDeleteAccountRequest{
		ConfirmEmail: "DEV@example.com",
		Password:     "CorrectPass123!",
	}))

	// Verify cleanup
	require.Equal(t, []int64{user.ID}, cleaner.removedUserIDs)
	require.Equal(t, []int64{user.ID}, revoker.revokedUserIDs)
	require.Contains(t, invalidator.keys, rawKey)
	require.Contains(t, invalidator.userIDs, user.ID)

	// User is soft-deleted & scrubbed
	_, err = client.User.Get(ctx, user.ID)
	require.Error(t, err)
	rawUser, err := client.User.Get(mixins.SkipSoftDelete(ctx), user.ID)
	require.NoError(t, err)
	require.Equal(t, StatusDisabled, rawUser.Status)
	require.NotNil(t, rawUser.DeletedAt)
	require.Equal(t, "", rawUser.BillingName)

	// API key is tombstoned & soft-deleted
	rawKeyRow, err := client.APIKey.Query().Where(apikey.IDEQ(keyRow.ID)).Only(mixins.SkipSoftDelete(ctx))
	require.NoError(t, err)
	require.NotEqual(t, rawKey, rawKeyRow.Key)
	require.Equal(t, StatusDisabled, rawKeyRow.Status)
	require.NotNil(t, rawKeyRow.DeletedAt)

	// Solo team was deleted
	teamRow, err := client.Team.Get(ctx, tm.ID)
	require.NoError(t, err)
	require.Equal(t, TeamStatusDeleted, teamRow.Status)

	// Auth identities were deleted
	idCount, err := client.AuthIdentity.Query().Where(authidentity.UserIDEQ(user.ID)).Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 0, idCount)

	// trial_credit_grants MUST still exist for anti-abuse
	grantCount, err := client.TrialCreditGrant.Query().Where(trialcreditgrant.UserIDEQ(user.ID)).Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, grantCount)

	// 3. OAuth-only user can delete WITHOUT password
	oauthUser, err := client.User.Create().
		SetEmail("oauth@example.com").
		SetPasswordHash("random-unusable-hash").
		SetSignupSource("google").
		Save(ctx)
	require.NoError(t, err)
	_, err = client.AuthIdentity.Create().
		SetUserID(oauthUser.ID).
		SetProviderType("google").
		SetProviderKey("google").
		SetProviderSubject("google-sub-oauth").
		Save(ctx)
	require.NoError(t, err)

	require.NoError(t, svc.DeleteAccount(ctx, oauthUser.ID, GDPRDeleteAccountRequest{
		ConfirmEmail: "oauth@example.com",
	}))
}
