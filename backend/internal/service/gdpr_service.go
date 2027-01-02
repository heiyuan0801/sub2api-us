package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/apikey"
	"github.com/Wei-Shaw/sub2api/ent/authidentity"
	"github.com/Wei-Shaw/sub2api/ent/paymentorder"
	"github.com/Wei-Shaw/sub2api/ent/team"
	"github.com/Wei-Shaw/sub2api/ent/teaminvite"
	"github.com/Wei-Shaw/sub2api/ent/teammember"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/sharedgroups"
	"golang.org/x/crypto/bcrypt"
)

// GDPRExportData is the sanitized self-service account data export payload.
// It deliberately strips all secrets (password_hash, totp_secret_encrypted, raw API keys, OAuth tokens).
type GDPRExportData struct {
	ExportedAt      time.Time                  `json:"exported_at"`
	Profile         GDPRExportProfile          `json:"profile"`
	BillingProfile  GDPRExportBillingProfile   `json:"billing_profile"`
	AuthIdentities  []GDPRExportAuthIdentity   `json:"auth_identities"`
	APIKeys         []GDPRExportAPIKey         `json:"api_keys"`
	PaymentOrders   []GDPRExportPaymentOrder   `json:"payment_orders"`
	TeamMemberships []GDPRExportTeamMembership `json:"team_memberships"`
}

type GDPRExportProfile struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	Username     string    `json:"username"`
	Role         string    `json:"role"`
	Status       string    `json:"status"`
	Balance      float64   `json:"balance"`
	Concurrency  int       `json:"concurrency"`
	TOTPEnabled  bool      `json:"totp_enabled"`
	SignupSource string    `json:"signup_source"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type GDPRExportBillingProfile struct {
	BillingName    string `json:"billing_name"`
	BillingAddress string `json:"billing_address"`
	BillingCountry string `json:"billing_country"`
	BillingTaxID   string `json:"billing_tax_id"`
}

type GDPRExportAuthIdentity struct {
	ProviderType    string     `json:"provider_type"`
	ProviderKey     string     `json:"provider_key"`
	ProviderSubject string     `json:"provider_subject"`
	VerifiedAt      *time.Time `json:"verified_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

type GDPRExportAPIKey struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	MaskedKey string    `json:"masked_key"`
	Status    string    `json:"status"`
	Quota     float64   `json:"quota"`
	QuotaUsed float64   `json:"quota_used"`
	TeamID    *int64    `json:"team_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type GDPRExportPaymentOrder struct {
	ID          int64      `json:"id"`
	OutTradeNo  string     `json:"out_trade_no"`
	OrderType   string     `json:"order_type"`
	Amount      float64    `json:"amount"`
	PayAmount   float64    `json:"pay_amount"`
	Currency    string     `json:"currency"`
	PaymentType string     `json:"payment_type"`
	Status      string     `json:"status"`
	PaidAt      *time.Time `json:"paid_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type GDPRExportTeamMembership struct {
	TeamID   int64     `json:"team_id"`
	TeamName string    `json:"team_name"`
	Role     string    `json:"role"`
	Status   string    `json:"status"`
	JoinedAt time.Time `json:"joined_at"`
}

// GDPRDeleteAccountRequest represents the self-service account deletion payload.
type GDPRDeleteAccountRequest struct {
	ConfirmEmail string `json:"confirm_email"`
	Password     string `json:"password,omitempty"`
}

// GDPRPaymentMethodCleaner detaches any saved Stripe auto top-up payment method during deletion.
type GDPRPaymentMethodCleaner interface {
	RemovePaymentMethod(ctx context.Context, userID int64) (*AutoTopUpStatus, error)
}

// GDPRSessionRevoker revokes active JWT / refresh / MCP sessions during deletion.
type GDPRSessionRevoker interface {
	RevokeAllUserTokens(ctx context.Context, userID int64) error
}

// GDPRService provides GDPR self-service account export and deletion.
type GDPRService struct {
	entClient            *dbent.Client
	autoTopUpCleaner     GDPRPaymentMethodCleaner
	sessionRevoker       GDPRSessionRevoker
	authCacheInvalidator APIKeyAuthCacheInvalidator
}

func NewGDPRService(
	entClient *dbent.Client,
	autoTopUpService *AutoTopUpService,
	authService *AuthService,
	authCacheInvalidator APIKeyAuthCacheInvalidator,
) *GDPRService {
	var cleaner GDPRPaymentMethodCleaner
	if autoTopUpService != nil {
		cleaner = autoTopUpService
	}
	var revoker GDPRSessionRevoker
	if authService != nil {
		revoker = authService
	}
	return &GDPRService{
		entClient:            entClient,
		autoTopUpCleaner:     cleaner,
		sessionRevoker:       revoker,
		authCacheInvalidator: authCacheInvalidator,
	}
}

func maskAPIKeyForGDPRExport(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.HasPrefix(trimmed, "__deleted__") {
		return "***"
	}
	if len(trimmed) <= 8 {
		return "***"
	}
	prefix := trimmed[:3]
	suffix := trimmed[len(trimmed)-4:]
	return prefix + "***" + suffix
}

func extractPaymentOrderCurrency(order *dbent.PaymentOrder) string {
	if order != nil && order.ProviderSnapshot != nil {
		if raw, ok := order.ProviderSnapshot["currency"].(string); ok {
			if trimmed := strings.ToUpper(strings.TrimSpace(raw)); trimmed != "" {
				return trimmed
			}
		}
	}
	return "USD"
}

// ExportUserData gathers a sanitized, secret-free export of userID's account data.
func (s *GDPRService) ExportUserData(ctx context.Context, userID int64) (*GDPRExportData, error) {
	if s == nil || s.entClient == nil {
		return nil, ErrServiceUnavailable
	}

	u, err := s.entClient.User.Get(ctx, userID)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("gdpr export load user: %w", err)
	}

	identities, err := s.entClient.AuthIdentity.Query().
		Where(authidentity.UserIDEQ(userID)).
		Order(dbent.Asc(authidentity.FieldID)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("gdpr export load auth identities: %w", err)
	}

	apiKeys, err := s.entClient.APIKey.Query().
		Where(apikey.UserIDEQ(userID)).
		Order(dbent.Asc(apikey.FieldID)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("gdpr export load api keys: %w", err)
	}

	orders, err := s.entClient.PaymentOrder.Query().
		Where(paymentorder.UserIDEQ(userID)).
		Order(dbent.Desc(paymentorder.FieldID)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("gdpr export load payment orders: %w", err)
	}

	memberships, err := s.entClient.TeamMember.Query().
		Where(teammember.UserIDEQ(userID)).
		Order(dbent.Asc(teammember.FieldID)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("gdpr export load team memberships: %w", err)
	}

	teamNameByID := make(map[int64]string, len(memberships))
	if len(memberships) > 0 {
		teamIDs := make([]int64, 0, len(memberships))
		for _, m := range memberships {
			teamIDs = append(teamIDs, m.TeamID)
		}
		teams, tErr := s.entClient.Team.Query().
			Where(team.IDIn(teamIDs...)).
			All(ctx)
		if tErr != nil {
			return nil, fmt.Errorf("gdpr export load teams: %w", tErr)
		}
		for _, t := range teams {
			teamNameByID[t.ID] = t.Name
		}
	}

	exportIdentities := make([]GDPRExportAuthIdentity, 0, len(identities))
	for _, id := range identities {
		exportIdentities = append(exportIdentities, GDPRExportAuthIdentity{
			ProviderType:    id.ProviderType,
			ProviderKey:     id.ProviderKey,
			ProviderSubject: id.ProviderSubject,
			VerifiedAt:      id.VerifiedAt,
			CreatedAt:       id.CreatedAt,
		})
	}

	exportKeys := make([]GDPRExportAPIKey, 0, len(apiKeys))
	for _, k := range apiKeys {
		exportKeys = append(exportKeys, GDPRExportAPIKey{
			ID:        k.ID,
			Name:      k.Name,
			MaskedKey: maskAPIKeyForGDPRExport(k.Key),
			Status:    k.Status,
			Quota:     k.Quota,
			QuotaUsed: k.QuotaUsed,
			TeamID:    k.TeamID,
			CreatedAt: k.CreatedAt,
		})
	}

	exportOrders := make([]GDPRExportPaymentOrder, 0, len(orders))
	for _, o := range orders {
		exportOrders = append(exportOrders, GDPRExportPaymentOrder{
			ID:          o.ID,
			OutTradeNo:  o.OutTradeNo,
			OrderType:   o.OrderType,
			Amount:      o.Amount,
			PayAmount:   o.PayAmount,
			Currency:    extractPaymentOrderCurrency(o),
			PaymentType: o.PaymentType,
			Status:      o.Status,
			PaidAt:      o.PaidAt,
			CreatedAt:   o.CreatedAt,
		})
	}

	exportMemberships := make([]GDPRExportTeamMembership, 0, len(memberships))
	for _, m := range memberships {
		exportMemberships = append(exportMemberships, GDPRExportTeamMembership{
			TeamID:   m.TeamID,
			TeamName: teamNameByID[m.TeamID],
			Role:     m.Role,
			Status:   m.Status,
			JoinedAt: m.JoinedAt,
		})
	}

	return &GDPRExportData{
		ExportedAt: time.Now().UTC(),
		Profile: GDPRExportProfile{
			ID:           u.ID,
			Email:        u.Email,
			Username:     u.Username,
			Role:         u.Role,
			Status:       u.Status,
			Balance:      u.Balance,
			Concurrency:  u.Concurrency,
			TOTPEnabled:  u.TotpEnabled,
			SignupSource: u.SignupSource,
			CreatedAt:    u.CreatedAt,
			UpdatedAt:    u.UpdatedAt,
		},
		BillingProfile: GDPRExportBillingProfile{
			BillingName:    u.BillingName,
			BillingAddress: u.BillingAddress,
			BillingCountry: u.BillingCountry,
			BillingTaxID:   u.BillingTaxID,
		},
		AuthIdentities:  exportIdentities,
		APIKeys:         exportKeys,
		PaymentOrders:   exportOrders,
		TeamMemberships: exportMemberships,
	}, nil
}

// DeleteAccount permanently deactivates and soft-deletes a user's own account per GDPR.
// Enforces email confirmation, non-admin guard, local password check (when applicable),
// active multi-member team ownership guard, API key revocation, auto top-up PM detachment,
// and preserves trial_credit_grants for anti-abuse.
func (s *GDPRService) DeleteAccount(ctx context.Context, userID int64, req GDPRDeleteAccountRequest) error {
	return s.deleteAccount(ctx, userID, req, nil)
}

func (s *GDPRService) deleteAccount(ctx context.Context, userID int64, req GDPRDeleteAccountRequest, mobile *mobileDeletion) error {
	if s == nil || s.entClient == nil {
		return ErrServiceUnavailable
	}

	u, err := s.entClient.User.Get(ctx, userID)
	if err != nil {
		if dbent.IsNotFound(err) {
			return ErrUserNotFound
		}
		return fmt.Errorf("gdpr delete load user: %w", err)
	}

	if mobile == nil && !strings.EqualFold(strings.TrimSpace(req.ConfirmEmail), strings.TrimSpace(u.Email)) {
		return infraerrors.BadRequest("CONFIRM_EMAIL_MISMATCH", "confirmation email does not match account email")
	}

	if strings.EqualFold(strings.TrimSpace(u.Role), RoleAdmin) {
		return infraerrors.BadRequest("ADMIN_ACCOUNT_DELETE_FORBIDDEN", "administrator accounts cannot be self-deleted")
	}

	// Verify local password for email/password accounts (OAuth-only accounts have a random hash and may omit password).
	hasLocalPassword, err := s.userHasLocalPassword(ctx, u)
	if err != nil {
		return fmt.Errorf("gdpr delete inspect auth identities: %w", err)
	}
	if hasLocalPassword && mobile == nil {
		if strings.TrimSpace(req.Password) == "" {
			return infraerrors.BadRequest("PASSWORD_REQUIRED", "password is required to delete this account")
		}
		if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)) != nil {
			return infraerrors.BadRequest("PASSWORD_INCORRECT", "password is incorrect")
		}
	}

	if mobile != nil && (u.Status != StatusActive || u.DeletedAt != nil || mobile.version != resolvedTokenVersion(&User{Email: u.Email, PasswordHash: u.PasswordHash})) {
		return ErrUserNotFound
	}
	if _, err := checkOwnedTeams(ctx, s.entClient, userID, false); err != nil {
		return err
	}
	replacement, err := randomHexString(32)
	if err != nil {
		return err
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(replacement), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// Best-effort detach saved Stripe Auto Top-Up payment method before soft-deleting user.
	if s.autoTopUpCleaner != nil {
		if _, pmErr := s.autoTopUpCleaner.RemovePaymentMethod(ctx, userID); pmErr != nil {
			slog.Warn("gdpr delete: failed to detach auto top-up payment method", "user_id", userID, "error", pmErr)
		}
	}

	now := time.Now().UTC()

	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return fmt.Errorf("gdpr delete begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	locked, err := loadAccountUser(ctx, tx.Client(), userID, true)
	if err != nil {
		return err
	}
	if strings.EqualFold(strings.TrimSpace(locked.Role), RoleAdmin) {
		return infraerrors.BadRequest("ADMIN_ACCOUNT_DELETE_FORBIDDEN", "administrator accounts cannot be self-deleted")
	}
	if locked.PasswordHash != u.PasswordHash || locked.Email != u.Email {
		return ErrUserNotFound
	}
	ownedTeams, err := checkOwnedTeams(ctx, tx.Client(), userID, true)
	if err != nil {
		return err
	}
	if mobile != nil {
		if err := mobile.save(ctx, tx.Client(), userID, now); err != nil {
			return err
		}
	}

	// Collect all API keys owned by user or attributed to user as a team member.
	keys, err := tx.APIKey.Query().
		Where(
			apikey.Or(
				apikey.UserIDEQ(userID),
				apikey.MemberUserIDEQ(userID),
			),
		).
		All(ctx)
	if err != nil {
		return fmt.Errorf("gdpr delete query api keys: %w", err)
	}

	// Soft-delete any solo owned active teams and revoke their pending invites.
	for _, owned := range ownedTeams {
		_, _ = tx.TeamInvite.Update().
			Where(teaminvite.TeamIDEQ(owned.ID), teaminvite.StatusEQ(TeamInviteStatusPending)).
			SetStatus(TeamInviteStatusRevoked).
			SetUpdatedAt(now).
			Save(ctx)
		if _, err := tx.Team.UpdateOneID(owned.ID).
			SetStatus(TeamStatusDeleted).
			SetUpdatedAt(now).
			Save(ctx); err != nil {
			return fmt.Errorf("gdpr delete solo team %d: %w", owned.ID, err)
		}
	}

	// Mark all team memberships for this user as removed.
	_, _ = tx.TeamMember.Update().
		Where(teammember.UserIDEQ(userID), teammember.StatusEQ(TeamStatusActive)).
		SetStatus("removed").
		SetUpdatedAt(now).
		Save(ctx)

	// Revoke & tombstone every API key so it immediately stops authenticating.
	rawKeys := make([]string, 0, len(keys))
	for _, k := range keys {
		if k.Key != "" {
			rawKeys = append(rawKeys, k.Key)
		}
		tombstone := fmt.Sprintf("__deleted__%d__%d", k.ID, now.UnixNano())
		if _, err := tx.APIKey.UpdateOneID(k.ID).
			SetKey(tombstone).
			SetStatus(StatusDisabled).
			SetDeletedAt(now).
			Save(ctx); err != nil {
			return fmt.Errorf("gdpr delete revoke api key %d: %w", k.ID, err)
		}
	}

	// Remove auth identities (trial_credit_grants is intentionally preserved for anti-abuse).
	if _, err := tx.AuthIdentity.Delete().
		Where(authidentity.UserIDEQ(userID)).
		Exec(ctx); err != nil {
		return fmt.Errorf("gdpr delete remove auth identities: %w", err)
	}

	// Scrub sensitive/PII fields and soft-delete the user record cleanly.
	if _, err := tx.User.UpdateOneID(userID).
		SetPasswordHash(string(passwordHash)).
		SetStatus(StatusDisabled).
		SetTotpEnabled(false).
		ClearTotpSecretEncrypted().
		ClearTotpEnabledAt().
		SetBillingName("").
		SetBillingAddress("").
		SetBillingCountry("").
		SetBillingTaxID("").
		SetBalanceNotifyWebhookURL("").
		SetBalanceNotifyExtraEmails("[]").
		SetDeletedAt(now).
		Save(ctx); err != nil {
		return fmt.Errorf("gdpr delete soft-delete user: %w", err)
	}
	if err := sharedgroups.CleanupUserOnDeletion(ctx, tx.Client().Driver(), userID); err != nil {
		return fmt.Errorf("gdpr delete shared groups: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("gdpr delete commit: %w", err)
	}

	// Post-commit cache & session invalidation (best-effort).
	if s.authCacheInvalidator != nil {
		for _, rawKey := range rawKeys {
			s.authCacheInvalidator.InvalidateAuthCacheByKey(ctx, rawKey)
		}
		s.authCacheInvalidator.InvalidateAuthCacheByUserID(ctx, userID)
	}
	if s.sessionRevoker != nil {
		if revErr := s.sessionRevoker.RevokeAllUserTokens(ctx, userID); revErr != nil {
			slog.Warn("gdpr delete: failed to revoke user sessions", "user_id", userID, "error", revErr)
		}
	}

	return nil
}

func (s *GDPRService) userHasLocalPassword(ctx context.Context, u *dbent.User) (bool, error) {
	if u == nil {
		return false, nil
	}
	identities, err := s.entClient.AuthIdentity.Query().
		Where(authidentity.UserIDEQ(u.ID)).
		All(ctx)
	if err != nil {
		return false, err
	}
	if len(identities) == 0 || (len(identities) == 1 && identities[0].ProviderType == "apple") {
		// Legacy user without auth_identities rows: email signups have a user-chosen password.
		return strings.EqualFold(strings.TrimSpace(u.SignupSource), "email"), nil
	}
	for _, id := range identities {
		if strings.EqualFold(strings.TrimSpace(id.ProviderType), "email") {
			return true, nil
		}
	}
	return false, nil
}
