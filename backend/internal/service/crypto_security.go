package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

var (
	ErrCryptoTotpRequired     = infraerrors.Forbidden("CRYPTO_TOTP_REQUIRED", "a fresh six-digit payment TOTP code is required")
	ErrCryptoTotpNotSetup     = infraerrors.Forbidden("CRYPTO_TOTP_NOT_SETUP", "bind TOTP before performing payment operations")
	ErrCryptoTotpReplayed     = infraerrors.Conflict("CRYPTO_TOTP_REPLAYED", "this verification code or setup token has already been used")
	ErrCryptoTotpRateLimited  = infraerrors.TooManyRequests("CRYPTO_TOTP_RATE_LIMITED", "too many payment verification attempts")
	ErrCryptoTotpUnavailable  = infraerrors.ServiceUnavailable("CRYPTO_TOTP_REQUIRED", "payment verification unavailable")
	ErrCryptoAdminRequired    = infraerrors.Forbidden("CRYPTO_ADMIN_REQUIRED", "an active administrator JWT session is required")
	ErrCryptoOperatorRequired = infraerrors.Forbidden("CRYPTO_OPERATOR_REQUIRED", "this account is not a configured payment administrator")
)

const cryptoReplayTTL = 90 * time.Second

// CryptoTotpStore provides atomic, shared replay and enrollment controls.
type CryptoTotpStore interface {
	IncrementCryptoAttempt(ctx context.Context, key string, ttl time.Duration) (int, error)
	SetCryptoValueIfAbsent(ctx context.Context, key, value string, ttl time.Duration) (bool, error)
	CryptoValueExists(ctx context.Context, key string) (bool, error)
	ReleaseCryptoValue(ctx context.Context, key, value string) error
}

// CryptoSecurityStatus describes payment enrollment readiness, independently of
// the global login-TOTP and step-up switches.
type CryptoSecurityStatus struct {
	Enabled        bool `json:"enabled"`
	FeatureEnabled bool `json:"feature_enabled"`
	CanSetup       bool `json:"can_setup"`
	ReadOnly       bool `json:"read_only"`
}

// CryptoSecurityService reuses TotpService's user secret, encryption, enrollment
// and verification with Redis replay protection and short-lived payment grants.
type CryptoSecurityService struct {
	totp            *TotpService
	store           CryptoTotpStore
	key             []byte
	operatorsPinned bool
	operators       map[int64]struct{}
}

// NewCryptoSecurityService builds the crypto admin security verifier.
// When CRYPTO_ADMIN_USER_IDS is set, ONLY those admin user IDs are authorized
// (malformed values fail closed). When CRYPTO_ADMIN_USER_IDS is unset/empty,
// any active admin account with a valid JWT + TOTP is allowed.
func NewCryptoSecurityService(totp *TotpService, cfg *config.Config) *CryptoSecurityService {
	rawOperators := strings.TrimSpace(os.Getenv("CRYPTO_ADMIN_USER_IDS"))
	s := &CryptoSecurityService{
		totp:            totp,
		operatorsPinned: rawOperators != "",
		operators:       cryptoOperatorIDs(rawOperators),
	}
	if totp != nil {
		totp.cryptoSecurity = s
		s.store, _ = totp.cache.(CryptoTotpStore)
	}
	if cfg != nil && cfg.Totp.HasPersistentEncryptionKey() {
		key, err := hex.DecodeString(cfg.Totp.EncryptionKey)
		if err == nil && len(key) == 32 {
			s.key = key
		}
	}
	return s
}

func cryptoOperatorIDs(raw string) map[int64]struct{} {
	if raw == "" {
		return nil
	}
	entries := strings.Split(raw, ",")
	if len(entries) > 64 {
		return nil
	}
	ids := make(map[int64]struct{}, len(entries))
	for _, entry := range entries {
		value := strings.TrimSpace(entry)
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil || id <= 0 || strconv.FormatInt(id, 10) != value {
			return nil
		}
		ids[id] = struct{}{}
	}
	return ids
}

func (s *CryptoSecurityService) ready() bool {
	return s != nil && s.totp != nil && s.totp.encryptor != nil && s.totp.cache != nil && s.store != nil && len(s.key) == 32
}

// CurrentAdmin reads the repository on every request so demoted/disabled admins
// lose access immediately.
func (s *CryptoSecurityService) CurrentAdmin(ctx context.Context, userID int64) (*User, error) {
	if s == nil || s.totp == nil || s.totp.userRepo == nil || userID <= 0 {
		return nil, ErrCryptoAdminRequired
	}
	user, err := s.totp.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, ErrCryptoTotpUnavailable
	}
	if user == nil || user.ID != userID || user.DeletedAt != nil || !user.IsAdmin() || !user.IsActive() {
		return nil, ErrCryptoAdminRequired
	}
	return user, nil
}

func (s *CryptoSecurityService) CurrentOperator(ctx context.Context, userID int64) (*User, error) {
	if s == nil {
		return nil, ErrCryptoAdminRequired
	}
	if s.operatorsPinned {
		if _, allowed := s.operators[userID]; !allowed {
			return nil, ErrCryptoOperatorRequired
		}
	}
	return s.CurrentAdmin(ctx, userID)
}

func (s *CryptoSecurityService) Status(ctx context.Context, userID int64) (*CryptoSecurityStatus, error) {
	u, err := s.CurrentOperator(ctx, userID)
	if err != nil {
		return nil, err
	}
	enabled := u.TotpEnabled && u.TotpSecretEncrypted != nil && *u.TotpSecretEncrypted != ""
	return &CryptoSecurityStatus{
		Enabled:        enabled,
		FeatureEnabled: s.ready(),
		CanSetup:       !u.TotpEnabled && s.ready() && !CryptoAdminTestReadOnly(),
		ReadOnly:       CryptoAdminTestReadOnly(),
	}, nil
}

func (s *CryptoSecurityService) limit(ctx context.Context, userID int64, action string, max int, ttl time.Duration) error {
	if !s.ready() {
		return ErrCryptoTotpUnavailable
	}
	key := fmt.Sprintf("crypto:totp:{%d}:attempts:%s", userID, action)
	n, err := s.store.IncrementCryptoAttempt(ctx, key, ttl)
	if err != nil || n < 0 {
		return ErrCryptoTotpUnavailable
	}
	if n > max {
		return ErrCryptoTotpRateLimited
	}
	return nil
}

func (s *CryptoSecurityService) digest(purpose string, userID int64, value string) string {
	mac := hmac.New(sha256.New, s.key)
	fmt.Fprintf(mac, "%s\x00%d\x00%s", purpose, userID, value)
	return hex.EncodeToString(mac.Sum(nil))
}

func (s *CryptoSecurityService) consume(ctx context.Context, userID int64, counter int64, code string) error {
	digest := s.digest("code", userID, fmt.Sprintf("%d:%s", counter, code))
	key := fmt.Sprintf("crypto:totp:{%d}:used:%s", userID, digest)
	ok, err := s.store.SetCryptoValueIfAbsent(ctx, key, "1", cryptoReplayTTL)
	if err != nil {
		return ErrCryptoTotpUnavailable
	}
	if !ok {
		return ErrCryptoTotpReplayed
	}
	return nil
}

func cryptoTotpError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, ErrTotpNotSetup):
		return ErrCryptoTotpNotSetup
	case errors.Is(err, ErrTotpTooManyAttempts):
		return ErrCryptoTotpRateLimited
	case errors.Is(err, ErrTotpInvalidCode), errors.Is(err, ErrTotpSetupExpired):
		return ErrCryptoTotpRequired
	case errors.Is(err, ErrTotpAlreadyEnabled):
		return ErrCryptoTotpReplayed
	case errors.Is(err, ErrTotpUnavailable):
		return ErrCryptoTotpUnavailable
	case errors.Is(err, ErrCryptoTotpRequired), errors.Is(err, ErrCryptoTotpReplayed), errors.Is(err, ErrCryptoTotpUnavailable):
		return err
	default:
		return ErrCryptoTotpUnavailable
	}
}

func (s *CryptoSecurityService) VerifyRisk(ctx context.Context, userID int64, code string) error {
	if _, err := s.CurrentOperator(ctx, userID); err != nil {
		return err
	}
	return s.verifyAdminRisk(ctx, userID, code)
}

func (s *CryptoSecurityService) verifyAdminRisk(ctx context.Context, userID int64, code string) error {
	_, err := s.verifyAdminRiskUser(ctx, userID, code)
	return err
}

func (s *CryptoSecurityService) verifyAdminRiskUser(ctx context.Context, userID int64, code string) (*User, error) {
	u, err := s.CurrentAdmin(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !u.TotpEnabled || u.TotpSecretEncrypted == nil || *u.TotpSecretEncrypted == "" {
		return nil, ErrCryptoTotpNotSetup
	}
	if err := s.limit(ctx, userID, "verify", 30, time.Minute); err != nil {
		return nil, err
	}
	verified, _, err := s.totp.verifyCode(ctx, userID, code, func(counter int64) error {
		return s.consume(ctx, userID, counter, code)
	}, false)
	if err != nil {
		return nil, cryptoTotpError(err)
	}
	if !verified.IsAdmin() || !verified.IsActive() || verified.DeletedAt != nil {
		return nil, ErrCryptoAdminRequired
	}
	return verified, nil
}

func (s *CryptoSecurityService) lockSetup(ctx context.Context, userID int64) (func(), error) {
	if !s.ready() {
		return nil, ErrCryptoTotpUnavailable
	}
	token, err := generateRandomToken(32)
	if err != nil {
		return nil, ErrCryptoTotpUnavailable
	}
	key := fmt.Sprintf("crypto:totp:{%d}:setup-lock", userID)
	ok, err := s.store.SetCryptoValueIfAbsent(ctx, key, token, 30*time.Second)
	if err != nil {
		return nil, ErrCryptoTotpUnavailable
	}
	if !ok {
		return nil, ErrCryptoTotpReplayed
	}
	return func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		_ = s.store.ReleaseCryptoValue(cleanup, key, token)
	}, nil
}

func (s *CryptoSecurityService) InitiateSetup(ctx context.Context, userID int64, sessionID string) (*TotpSetupResponse, error) {
	if _, err := s.CurrentOperator(ctx, userID); err != nil {
		return nil, err
	}
	if err := s.limit(ctx, userID, "setup", 5, totpAttemptsTTL); err != nil {
		return nil, err
	}
	if sessionID == "" {
		return nil, ErrCryptoAdminRequired
	}
	unlock, err := s.lockSetup(ctx, userID)
	if err != nil {
		return nil, err
	}
	defer unlock()
	return s.totp.initiateSetup(ctx, userID, "", "", s.digest("session", userID, sessionID), true)
}

func (s *CryptoSecurityService) Enable(ctx context.Context, userID int64, sessionID, code, setupToken string) error {
	if _, err := s.CurrentOperator(ctx, userID); err != nil {
		return err
	}
	if err := s.limit(ctx, userID, "enable", 10, totpAttemptsTTL); err != nil {
		return err
	}
	if sessionID == "" {
		return ErrCryptoAdminRequired
	}
	unlock, err := s.lockSetup(ctx, userID)
	if err != nil {
		return err
	}
	defer unlock()
	usedToken := fmt.Sprintf("crypto:totp:{%d}:setup-used:%s", userID, s.digest("setup-token", userID, sessionID+":"+setupToken))
	used, err := s.store.CryptoValueExists(ctx, usedToken)
	if err != nil {
		return ErrCryptoTotpUnavailable
	}
	if used {
		return ErrCryptoTotpReplayed
	}
	return cryptoTotpError(s.totp.completeSetup(ctx, userID, code, setupToken, s.digest("session", userID, sessionID), func(counter int64) error {
		if err := s.consume(ctx, userID, counter, code); err != nil {
			return err
		}
		ok, err := s.store.SetCryptoValueIfAbsent(ctx, usedToken, "1", totpSetupTTL)
		if err != nil {
			return ErrCryptoTotpUnavailable
		}
		if !ok {
			return ErrCryptoTotpReplayed
		}
		return nil
	}))
}
