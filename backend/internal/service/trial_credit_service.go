package service

import (
	"context"
	"log/slog"
	"math"
	"net/netip"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/group"
	"github.com/Wei-Shaw/sub2api/ent/trialcreditgrant"
)

type trialCreditClientIPContextKey struct{}

// WithTrialCreditClientIP attaches the resolved client IP to ctx so trial credit grants
// enforce one-grant-per-IP (IPv4 /32, IPv6 /64) anti-abuse deduplication.
func WithTrialCreditClientIP(ctx context.Context, rawIP string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	trimmed := strings.TrimSpace(rawIP)
	if trimmed == "" {
		return ctx
	}
	return context.WithValue(ctx, trialCreditClientIPContextKey{}, trimmed)
}

// TrialCreditClientIPFromContext extracts the client IP previously attached with WithTrialCreditClientIP.
func TrialCreditClientIPFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v, ok := ctx.Value(trialCreditClientIPContextKey{}).(string); ok {
		return strings.TrimSpace(v)
	}
	return ""
}

// NormalizeTrialCreditIPBucket normalizes a client IP to its anti-abuse deduplication bucket:
// IPv4 addresses keep their exact /32 representation (including unmapped ::ffff:a.b.c.d),
// while IPv6 addresses collapse to their canonical /64 prefix to prevent rotation within a subnet.
func NormalizeTrialCreditIPBucket(rawIP string) string {
	trimmed := strings.TrimSpace(rawIP)
	if trimmed == "" {
		return ""
	}
	if idx := strings.IndexByte(trimmed, '%'); idx > 0 {
		trimmed = trimmed[:idx]
	}
	addr, err := netip.ParseAddr(trimmed)
	if err != nil {
		return ""
	}
	addr = addr.Unmap()
	if addr.Is4() {
		return addr.String()
	}
	prefix, err := addr.Prefix(64)
	if err != nil {
		return addr.String()
	}
	return prefix.Masked().String()
}

const (
	TrialCreditGrantTypeSignup    = "signup"
	TrialCreditGrantTypeOAuthBind = "oauth_bind"

	TrialCreditProviderEmail  = "email"
	TrialCreditProviderGoogle = "google"
	TrialCreditProviderGitHub = "github"
)

// TrialCreditAllowedGroup describes a group where free trial credits may be spent.
type TrialCreditAllowedGroup struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Platform string `json:"platform"`
}

// TrialCreditStatus describes a user's current trial credit eligibility and claimed grants.
type TrialCreditStatus struct {
	Enabled               bool                      `json:"enabled"`
	SignupAmount          float64                   `json:"signup_amount"`
	OAuthBindAmount       float64                   `json:"oauth_bind_amount"`
	OAuthProviders        []string                  `json:"oauth_providers"`
	MaxPerUser            float64                   `json:"max_per_user"`
	SignupClaimed         bool                      `json:"signup_claimed"`
	OAuthBindClaimed      bool                      `json:"oauth_bind_claimed"`
	TotalClaimed          float64                   `json:"total_claimed"`
	RemainingClaimable    float64                   `json:"remaining_claimable"`
	RemainingTrialBalance float64                   `json:"remaining_trial_balance"`
	AllowedGroupIDs       []int64                   `json:"allowed_group_ids"`
	AllowedGroups         []TrialCreditAllowedGroup `json:"allowed_groups"`
}

// TrialCreditService manages admin-configurable trial credit grants with strict
// anti-abuse deduplication across (user_id, grant_type) and (provider, provider_subject).
type TrialCreditService struct {
	entClient            *dbent.Client
	settingService       *SettingService
	billingCacheService  *BillingCacheService
	authCacheInvalidator APIKeyAuthCacheInvalidator
}

func NewTrialCreditService(
	entClient *dbent.Client,
	settingService *SettingService,
	billingCacheService *BillingCacheService,
	authCacheInvalidator APIKeyAuthCacheInvalidator,
) *TrialCreditService {
	svc := &TrialCreditService{
		entClient:            entClient,
		settingService:       settingService,
		billingCacheService:  billingCacheService,
		authCacheInvalidator: authCacheInvalidator,
	}
	if billingCacheService != nil {
		billingCacheService.SetTrialCreditPolicy(settingService, svc)
	}
	return svc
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
		OAuthProviders:  []string{},
		AllowedGroupIDs: []int64{},
		AllowedGroups:   []TrialCreditAllowedGroup{},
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
	allowedGroupIDs := NormalizeTrialCreditAllowedGroupIDs(settings.TrialCreditAllowedGroupIDs)
	status.Enabled = settings.TrialCreditEnabled
	status.SignupAmount = roundTrialCredit(settings.TrialCreditSignupAmount)
	status.OAuthBindAmount = roundTrialCredit(settings.TrialCreditOAuthBindAmount)
	status.OAuthProviders = providers
	status.MaxPerUser = roundTrialCredit(settings.TrialCreditMaxPerUser)
	status.AllowedGroupIDs = allowedGroupIDs

	if s.entClient != nil && len(allowedGroupIDs) > 0 {
		groups, err := s.entClient.Group.Query().
			Where(group.IDIn(allowedGroupIDs...), group.DeletedAtIsNil()).
			All(ctx)
		if err != nil {
			slog.Warn("trial_credit: failed to load allowed groups", "error", err)
		} else {
			byID := make(map[int64]TrialCreditAllowedGroup, len(groups))
			for _, g := range groups {
				byID[g.ID] = TrialCreditAllowedGroup{
					ID:       g.ID,
					Name:     g.Name,
					Platform: g.Platform,
				}
			}
			allowedGroups := make([]TrialCreditAllowedGroup, 0, len(byID))
			for _, gid := range allowedGroupIDs {
				if item, ok := byID[gid]; ok {
					allowedGroups = append(allowedGroups, item)
				}
			}
			status.AllowedGroups = allowedGroups
		}
	}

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

		remainingTrial, err := s.GetUserRemainingTrialCredit(ctx, userID)
		if err != nil {
			slog.Warn("trial_credit: failed to load remaining trial balance", "user_id", userID, "error", err)
		} else if remainingTrial > 0 {
			if userEntity, uErr := s.entClient.User.Get(ctx, userID); uErr == nil && userEntity != nil {
				if userEntity.Balance <= 0 {
					remainingTrial = 0
				} else if remainingTrial > userEntity.Balance {
					remainingTrial = userEntity.Balance
				}
			}
			status.RemainingTrialBalance = roundTrialCredit(remainingTrial)
		}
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

// GetUserRemainingTrialCredit returns the user's currently unspent trial credit balance.
func (s *TrialCreditService) GetUserRemainingTrialCredit(ctx context.Context, userID int64) (float64, error) {
	if s == nil || s.entClient == nil || userID <= 0 {
		return 0, nil
	}
	rows, err := s.entClient.QueryContext(
		ctx,
		`SELECT remaining_balance FROM user_trial_credit_balances WHERE user_id = $1`,
		userID,
	)
	if err != nil {
		if isMissingTrialCreditBalanceTableErr(err) {
			return 0, nil
		}
		return 0, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return 0, err
		}
		return 0, nil
	}
	var remaining float64
	if err := rows.Scan(&remaining); err != nil {
		return 0, err
	}
	return roundTrialCredit(remaining), nil
}

// DeductUserTrialCredit adjusts user_trial_credit_balances for legacy non-atomic balance deductions.
// Production billing updates this table atomically inside usage_billing_repo's CTE.
func (s *TrialCreditService) DeductUserTrialCredit(ctx context.Context, userID int64, amount float64, deductible bool) error {
	if s == nil || s.entClient == nil || userID <= 0 || amount <= 0 {
		return nil
	}
	now := time.Now().UTC()
	var err error
	if deductible {
		_, err = s.entClient.ExecContext(ctx, `
			UPDATE user_trial_credit_balances
			SET remaining_balance = CASE
					WHEN remaining_balance - $1 <= 0 THEN 0
					ELSE remaining_balance - $1
				END,
				updated_at = $2
			WHERE user_id = $3 AND remaining_balance > 0
		`, amount, now, userID)
	} else {
		// Non-deductible spend only clamps remaining_balance down to the user's current positive balance.
		if userEntity, uErr := s.entClient.User.Get(ctx, userID); uErr == nil && userEntity != nil {
			floor := math.Max(userEntity.Balance, 0)
			_, err = s.entClient.ExecContext(ctx, `
				UPDATE user_trial_credit_balances
				SET remaining_balance = CASE
						WHEN remaining_balance > $1 THEN $1
						ELSE remaining_balance
					END,
					updated_at = $2
				WHERE user_id = $3 AND remaining_balance > $1
			`, floor, now, userID)
		}
	}
	if isMissingTrialCreditBalanceTableErr(err) {
		return nil
	}
	return err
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

	rawClientIP := TrialCreditClientIPFromContext(ctx)
	if ipBucket := NormalizeTrialCreditIPBucket(rawClientIP); ipBucket != "" {
		claimed, claimErr := claimTrialCreditIPBucketInTx(txCtx, tx, ipBucket, grantType, userID, rawClientIP)
		if claimErr != nil {
			return 0, claimErr
		}
		if !claimed {
			slog.Info("trial_credit: skipped duplicate grant for IP bucket",
				"user_id", userID,
				"grant_type", grantType,
				"ip_bucket", ipBucket,
			)
			return 0, nil
		}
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

	if err := upsertTrialCreditBalanceInTx(txCtx, tx, userID, grantAmount); err != nil {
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

func upsertTrialCreditBalanceInTx(ctx context.Context, tx *dbent.Tx, userID int64, grantAmount float64) error {
	if tx == nil || userID <= 0 || grantAmount <= 0 {
		return nil
	}
	_, err := tx.Client().ExecContext(ctx, `
		INSERT INTO user_trial_credit_balances (user_id, remaining_balance, updated_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id) DO UPDATE
		SET remaining_balance = user_trial_credit_balances.remaining_balance + EXCLUDED.remaining_balance,
		    updated_at = EXCLUDED.updated_at
	`, userID, grantAmount, time.Now().UTC())
	if isMissingTrialCreditBalanceTableErr(err) {
		return nil
	}
	return err
}

func isMissingTrialCreditBalanceTableErr(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "no such table: user_trial_credit_balances")
}

func claimTrialCreditIPBucketInTx(ctx context.Context, tx *dbent.Tx, ipBucket, grantType string, userID int64, rawIP string) (bool, error) {
	if tx == nil || ipBucket == "" || grantType == "" || userID <= 0 {
		return true, nil
	}
	if len(rawIP) > 64 {
		rawIP = rawIP[:64]
	}
	res, err := tx.Client().ExecContext(ctx, `
		INSERT INTO trial_credit_ip_claims (ip_bucket, grant_type, user_id, raw_ip, created_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (ip_bucket, grant_type) DO NOTHING
	`, ipBucket, grantType, userID, rawIP, time.Now().UTC())
	if err != nil {
		if isMissingTrialCreditIPClaimTableErr(err) {
			return true, nil
		}
		return false, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}

func isMissingTrialCreditIPClaimTableErr(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "no such table: trial_credit_ip_claims") ||
		strings.Contains(msg, `relation "trial_credit_ip_claims" does not exist`)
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
