package service

import (
	"context"
	"log/slog"
	"math"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/trialcreditgrant"
)

const (
	TrialCreditGrantTypeSignup    = "signup"
	TrialCreditGrantTypeOAuthBind = "oauth_bind"

	TrialCreditProviderEmail  = "email"
	TrialCreditProviderGoogle = "google"
	TrialCreditProviderGitHub = "github"
)

// TrialCreditStatus describes a user's current trial credit eligibility and claimed grants.
type TrialCreditStatus struct {
	Enabled            bool     `json:"enabled"`
	SignupAmount       float64  `json:"signup_amount"`
	OAuthBindAmount    float64  `json:"oauth_bind_amount"`
	OAuthProviders     []string `json:"oauth_providers"`
	MaxPerUser         float64  `json:"max_per_user"`
	SignupClaimed      bool     `json:"signup_claimed"`
	OAuthBindClaimed   bool     `json:"oauth_bind_claimed"`
	TotalClaimed       float64  `json:"total_claimed"`
	RemainingClaimable float64  `json:"remaining_claimable"`
}

// TrialCreditService manages admin-configurable trial credit grants with strict
// anti-abuse deduplication across (user_id, grant_type) and (provider, provider_subject).
type TrialCreditService struct {
	entClient           *dbent.Client
	settingService      *SettingService
	billingCacheService  *BillingCacheService
	authCacheInvalidator APIKeyAuthCacheInvalidator
}

func NewTrialCreditService(
	entClient *dbent.Client,
	settingService *SettingService,
	billingCacheService *BillingCacheService,
	authCacheInvalidator APIKeyAuthCacheInvalidator,
) *TrialCreditService {
	return &TrialCreditService{
		entClient:            entClient,
		settingService:       settingService,
		billingCacheService:  billingCacheService,
		authCacheInvalidator: authCacheInvalidator,
	}
}

func roundTrialCredit(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return 0
	}
	return math.Round(v*1e8) / 1e8
}

// GetUserTrialCreditStatus returns the current trial credit configuration and claim status for userID.
func (s *TrialCreditService) GetUserTrialCreditStatus(ctx context.Context, userID int64) (*TrialCreditStatus, error) {
	status := &TrialCreditStatus{
		OAuthProviders: []string{},
	}
	if s == nil || s.settingService == nil {
		return status, nil
	}

	settings, err := s.settingService.GetAllSettings(ctx)
	if err != nil {
		return nil, err
	}

	providers := ParseTrialCreditOAuthProviders(settings.TrialCreditOAuthProviders)
	if providers == nil {
		providers = []string{}
	}
	status.Enabled = settings.TrialCreditEnabled
	status.SignupAmount = roundTrialCredit(settings.TrialCreditSignupAmount)
	status.OAuthBindAmount = roundTrialCredit(settings.TrialCreditOAuthBindAmount)
	status.OAuthProviders = providers
	status.MaxPerUser = roundTrialCredit(settings.TrialCreditMaxPerUser)

	if s.entClient != nil && userID > 0 {
		grants, err := s.entClient.TrialCreditGrant.Query().
			Where(trialcreditgrant.UserIDEQ(userID)).
			All(ctx)
		if err != nil {
			return nil, err
		}
		total := 0.0
		for _, g := range grants {
			total += g.Amount
			switch g.GrantType {
			case TrialCreditGrantTypeSignup:
				status.SignupClaimed = true
			case TrialCreditGrantTypeOAuthBind:
				status.OAuthBindClaimed = true
			}
		}
		status.TotalClaimed = roundTrialCredit(total)
	}

	if status.Enabled {
		potential := 0.0
		if !status.SignupClaimed && status.SignupAmount > 0 {
			potential += status.SignupAmount
		}
		if !status.OAuthBindClaimed && status.OAuthBindAmount > 0 && len(status.OAuthProviders) > 0 {
			potential += status.OAuthBindAmount
		}
		capRemaining := status.MaxPerUser - status.TotalClaimed
		if capRemaining < 0 {
			capRemaining = 0
		}
		status.RemainingClaimable = roundTrialCredit(math.Min(potential, capRemaining))
	}

	return status, nil
}

// GrantSignupBonusIfEligible awards the one-time signup trial credit if enabled and eligible.
// Duplicate claims (same user or same canonical email across re-registrations) are silent no-ops.
// Returns the credited USD amount (0 if skipped/ineligible).
func (s *TrialCreditService) GrantSignupBonusIfEligible(
	ctx context.Context,
	userID int64,
	email string,
	emailVerified bool,
) (float64, error) {
	if s == nil || s.entClient == nil || s.settingService == nil || userID <= 0 {
		return 0, nil
	}

	rawEmail := strings.ToLower(strings.TrimSpace(email))
	if rawEmail == "" || isReservedEmail(rawEmail) {
		return 0, nil
	}
	subject := NormalizeEmailForAliasDedup(rawEmail)
	if subject == "" {
		return 0, nil
	}

	settings, err := s.settingService.GetAllSettings(ctx)
	if err != nil {
		slog.Warn("trial_credit: failed to load settings for signup bonus", "user_id", userID, "error", err)
		return 0, err
	}
	if !settings.TrialCreditEnabled {
		return 0, nil
	}
	if settings.TrialCreditRequireEmailVerified && !emailVerified {
		return 0, nil
	}
	amount := roundTrialCredit(settings.TrialCreditSignupAmount)
	if amount <= 0 {
		return 0, nil
	}

	return s.grantInTx(ctx, userID, TrialCreditGrantTypeSignup, TrialCreditProviderEmail, subject, amount, roundTrialCredit(settings.TrialCreditMaxPerUser))
}

// GrantOAuthBonusIfEligible awards the one-time OAuth bind trial credit (Google/GitHub) if enabled and eligible.
// Duplicate claims (same user or same (provider, provider_subject) across unbind/rebind or account deletion) are silent no-ops.
// Returns the credited USD amount (0 if skipped/ineligible).
func (s *TrialCreditService) GrantOAuthBonusIfEligible(
	ctx context.Context,
	userID int64,
	provider string,
	providerSubject string,
) (float64, error) {
	if s == nil || s.entClient == nil || s.settingService == nil || userID <= 0 {
		return 0, nil
	}

	normProvider := strings.ToLower(strings.TrimSpace(provider))
	normSubject := strings.TrimSpace(providerSubject)
	if (normProvider != TrialCreditProviderGoogle && normProvider != TrialCreditProviderGitHub) || normSubject == "" {
		return 0, nil
	}

	settings, err := s.settingService.GetAllSettings(ctx)
	if err != nil {
		slog.Warn("trial_credit: failed to load settings for oauth bonus", "user_id", userID, "provider", normProvider, "error", err)
		return 0, err
	}
	if !settings.TrialCreditEnabled {
		return 0, nil
	}
	amount := roundTrialCredit(settings.TrialCreditOAuthBindAmount)
	if amount <= 0 {
		return 0, nil
	}

	allowed := false
	for _, p := range ParseTrialCreditOAuthProviders(settings.TrialCreditOAuthProviders) {
		if p == normProvider {
			allowed = true
			break
		}
	}
	if !allowed {
		return 0, nil
	}

	return s.grantInTx(ctx, userID, TrialCreditGrantTypeOAuthBind, normProvider, normSubject, amount, roundTrialCredit(settings.TrialCreditMaxPerUser))
}

func (s *TrialCreditService) grantInTx(
	ctx context.Context,
	userID int64,
	grantType string,
	provider string,
	providerSubject string,
	configuredAmount float64,
	maxPerUser float64,
) (float64, error) {
	if configuredAmount <= 0 || maxPerUser <= 0 {
		return 0, nil
	}

	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	txCtx := dbent.NewTxContext(ctx, tx)

	existingGrants, err := tx.TrialCreditGrant.Query().
		Where(trialcreditgrant.UserIDEQ(userID)).
		All(txCtx)
	if err != nil {
		return 0, err
	}

	alreadyClaimed := 0.0
	for _, g := range existingGrants {
		if g.GrantType == grantType {
			return 0, nil
		}
		alreadyClaimed += g.Amount
	}

	remaining := roundTrialCredit(maxPerUser - alreadyClaimed)
	if remaining <= 0 {
		return 0, nil
	}
	grantAmount := roundTrialCredit(math.Min(configuredAmount, remaining))
	if grantAmount <= 0 {
		return 0, nil
	}

	_, err = tx.TrialCreditGrant.Create().
		SetUserID(userID).
		SetGrantType(grantType).
		SetProvider(provider).
		SetProviderSubject(providerSubject).
		SetAmount(grantAmount).
		Save(txCtx)
	if err != nil {
		if isTrialCreditUniqueConflict(err) {
			return 0, nil
		}
		return 0, err
	}

	if err := tx.User.UpdateOneID(userID).
		AddBalance(grantAmount).
		Exec(txCtx); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	cacheCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if s.billingCacheService != nil {
		_ = s.billingCacheService.InvalidateUserBalance(cacheCtx, userID)
	}
	if s.authCacheInvalidator != nil {
		s.authCacheInvalidator.InvalidateAuthCacheByUserID(cacheCtx, userID)
	}

	return grantAmount, nil
}

func isTrialCreditUniqueConflict(err error) bool {
	if err == nil {
		return false
	}
	if dbent.IsConstraintError(err) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint") ||
		strings.Contains(msg, "duplicate key") ||
		strings.Contains(msg, "uq_trial_credit_grants")
}
