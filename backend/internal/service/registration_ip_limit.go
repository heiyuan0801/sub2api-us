package service

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

const (
	DefaultRegistrationIPLimitCount       = 3
	MinRegistrationIPLimitCount           = 1
	MaxRegistrationIPLimitCount           = 1000
	DefaultRegistrationIPLimitWindowHours = 24
	MinRegistrationIPLimitWindowHours     = 0
	MaxRegistrationIPLimitWindowHours     = 8760

	DefaultRegistrationSubnetLimitCount = 5
	MinRegistrationSubnetLimitCount     = 1
	MaxRegistrationSubnetLimitCount     = 2000
)

var (
	ErrRegistrationIPLimitExceeded = infraerrors.TooManyRequests(
		"REGISTRATION_IP_LIMIT_EXCEEDED",
		"registration limit reached for this IP address",
	)
	ErrRegistrationSubnetLimitExceeded = infraerrors.TooManyRequests(
		"REGISTRATION_SUBNET_LIMIT_EXCEEDED",
		"registration limit reached for this network",
	)
)

type registrationClientIPContextKey struct{}

// WithRegistrationClientIP attaches the trusted client IP for self-registration
// rate/cap enforcement and anti-self-invite checks.
func WithRegistrationClientIP(ctx context.Context, rawIP string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, registrationClientIPContextKey{}, strings.TrimSpace(rawIP))
}

// RegistrationClientIPFromContext returns the trusted client IP attached by HTTP
// self-registration handlers, or empty string if absent.
func RegistrationClientIPFromContext(ctx context.Context) string {
	rawIP, _ := registrationClientIPFromContextWithPresence(ctx)
	return rawIP
}

func registrationClientIPFromContextWithPresence(ctx context.Context) (string, bool) {
	if ctx == nil {
		return "", false
	}
	v, ok := ctx.Value(registrationClientIPContextKey{}).(string)
	if !ok {
		return "", false
	}
	return strings.TrimSpace(v), true
}

func parseRegistrationClientAddr(rawIP string) (netip.Addr, bool) {
	trimmed := strings.TrimSpace(rawIP)
	if trimmed == "" {
		return netip.Addr{}, false
	}
	if host, _, err := net.SplitHostPort(trimmed); err == nil {
		trimmed = strings.TrimSpace(host)
	}
	trimmed = strings.TrimPrefix(trimmed, "[")
	trimmed = strings.TrimSuffix(trimmed, "]")
	addr, err := netip.ParseAddr(trimmed)
	if err != nil {
		return netip.Addr{}, false
	}
	addr = addr.WithZone("").Unmap()
	if !addr.IsValid() {
		return netip.Addr{}, false
	}
	return addr, true
}

// NormalizeRegistrationIPKey normalizes a client IP for per-IP counting:
// IPv4 keeps exact canonical representation; IPv6 is masked to /64.
func NormalizeRegistrationIPKey(rawIP string) string {
	addr, ok := parseRegistrationClientAddr(rawIP)
	if !ok {
		return ""
	}
	if addr.Is6() {
		return netip.PrefixFrom(addr, 64).Masked().String()
	}
	return addr.String()
}

// NormalizeRegistrationSubnetKey normalizes a client IP to its network prefix
// for anti-farm subnet checks: IPv4 /24 and IPv6 /48.
func NormalizeRegistrationSubnetKey(rawIP string) string {
	addr, ok := parseRegistrationClientAddr(rawIP)
	if !ok {
		return ""
	}
	if addr.Is6() {
		return netip.PrefixFrom(addr, 48).Masked().String()
	}
	return netip.PrefixFrom(addr, 24).Masked().String()
}

// NormalizeRegistrationRawIP returns the canonical unmapped IP without port or zone.
func NormalizeRegistrationRawIP(rawIP string) string {
	addr, ok := parseRegistrationClientAddr(rawIP)
	if !ok {
		return ""
	}
	return addr.String()
}

// RegistrationIPLimitPolicy describes active per-IP and per-subnet self-registration caps.
type RegistrationIPLimitPolicy struct {
	Enabled        bool
	MaxCount       int
	WindowHours    int // 0 = permanent cap, >0 = rolling window in hours
	SubnetEnabled  bool
	SubnetMaxCount int
}

// RegistrationIPGuard carries resolved IP/subnet/device keys and caps into atomic registration.
type RegistrationIPGuard struct {
	IPKey          string
	SubnetKey      string
	RawIP          string
	DeviceIDHash   string
	DeviceFPHash   string
	EnforceIP      bool
	MaxCount       int
	EnforceSubnet  bool
	SubnetMaxCount int
	WindowHours    int
}

// RegistrationGuardOptions specifies atomic registration guards executed inside
// userRepository's transaction under advisory locks.
type RegistrationGuardOptions struct {
	GuardEmailAlias bool
	DomainLimit     string
	IPLimit         *RegistrationIPGuard
}

// RegistrationIPRepository provides atomic per-IP/per-subnet registration counting
// and guarded user creation.
type RegistrationIPRepository interface {
	CountRegistrationsByIP(ctx context.Context, ipKey string, since *time.Time) (int, error)
	CountRegistrationsBySubnet(ctx context.Context, subnetKey string, since *time.Time) (int, error)
	CreateWithRegistrationGuards(ctx context.Context, user *User, opts RegistrationGuardOptions) error
}

// AffiliateSelfInviteChecker checks whether an affiliate signup appears to be
// self-invited from the same IP or network subnet (/24 IPv4, /48 IPv6).
type AffiliateSelfInviteChecker interface {
	DetectSuspiciousSelfInvite(ctx context.Context, inviterID, inviteeID int64, inviteeRawIP string) (bool, string)
}

func parseRegistrationIPLimitCount(raw string) int {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return DefaultRegistrationIPLimitCount
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < MinRegistrationIPLimitCount || v > MaxRegistrationIPLimitCount {
		return DefaultRegistrationIPLimitCount
	}
	return v
}

func parseRegistrationIPLimitWindowHours(raw string) int {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return DefaultRegistrationIPLimitWindowHours
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < MinRegistrationIPLimitWindowHours || v > MaxRegistrationIPLimitWindowHours {
		return DefaultRegistrationIPLimitWindowHours
	}
	return v
}

func parseRegistrationSubnetLimitCount(raw string) int {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return DefaultRegistrationSubnetLimitCount
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < MinRegistrationSubnetLimitCount || v > MaxRegistrationSubnetLimitCount {
		return DefaultRegistrationSubnetLimitCount
	}
	return v
}

func (s *SettingService) IsAffiliateAntiSelfInviteEnabled(ctx context.Context) bool {
	if s == nil || s.settingRepo == nil {
		return true
	}
	raw, err := s.settingRepo.GetValue(ctx, SettingKeyAffiliateAntiSelfInviteEnabled)
	if err != nil {
		return true // default enabled
	}
	return strings.TrimSpace(strings.ToLower(raw)) != "false"
}

func (s *SettingService) GetRegistrationIPLimitPolicy(ctx context.Context) (RegistrationIPLimitPolicy, error) {
	policy := RegistrationIPLimitPolicy{
		Enabled:        false,
		MaxCount:       DefaultRegistrationIPLimitCount,
		WindowHours:    DefaultRegistrationIPLimitWindowHours,
		SubnetEnabled:  false,
		SubnetMaxCount: DefaultRegistrationSubnetLimitCount,
	}
	if s == nil || s.settingRepo == nil {
		return policy, nil
	}
	vals, err := s.settingRepo.GetMultiple(ctx, []string{
		SettingKeyRegistrationIPLimitEnabled,
		SettingKeyRegistrationIPLimitCount,
		SettingKeyRegistrationIPLimitWindowHours,
		SettingKeyRegistrationSubnetLimitEnabled,
		SettingKeyRegistrationSubnetLimitCount,
	})
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			return policy, nil
		}
		return policy, err
	}
	policy.Enabled = vals[SettingKeyRegistrationIPLimitEnabled] == "true"
	policy.MaxCount = parseRegistrationIPLimitCount(vals[SettingKeyRegistrationIPLimitCount])
	policy.WindowHours = parseRegistrationIPLimitWindowHours(vals[SettingKeyRegistrationIPLimitWindowHours])
	policy.SubnetEnabled = vals[SettingKeyRegistrationSubnetLimitEnabled] == "true"
	policy.SubnetMaxCount = parseRegistrationSubnetLimitCount(vals[SettingKeyRegistrationSubnetLimitCount])
	return policy, nil
}

func (s *AuthService) resolveRegistrationIPGuard(ctx context.Context) (*RegistrationIPGuard, error) {
	if s == nil || s.settingService == nil {
		return nil, nil
	}
	devSig := RegistrationDeviceSignalsFromContext(ctx)
	rawIP, hasKey := registrationClientIPFromContextWithPresence(ctx)
	if !hasKey {
		if !devSig.HasAny() {
			return nil, nil
		}
		return &RegistrationIPGuard{
			DeviceIDHash: devSig.DeviceIDHash,
			DeviceFPHash: devSig.DeviceFPHash,
		}, nil
	}
	policy, err := s.settingService.GetRegistrationIPLimitPolicy(ctx)
	if err != nil {
		logger.LegacyPrintf("service.auth", "[Auth] Failed to read registration IP limit policy: %v", err)
		return nil, ErrServiceUnavailable
	}
	ipKey := NormalizeRegistrationIPKey(rawIP)
	subnetKey := NormalizeRegistrationSubnetKey(rawIP)
	canonRaw := NormalizeRegistrationRawIP(rawIP)

	if !policy.Enabled && !policy.SubnetEnabled {
		if ipKey == "" && !devSig.HasAny() {
			return nil, nil
		}
		// Record IP/subnet/device signals for future anti-self-invite & audit even when hard cap is disabled.
		return &RegistrationIPGuard{
			IPKey:        ipKey,
			SubnetKey:    subnetKey,
			RawIP:        canonRaw,
			DeviceIDHash: devSig.DeviceIDHash,
			DeviceFPHash: devSig.DeviceFPHash,
		}, nil
	}
	if ipKey == "" {
		logger.LegacyPrintf("service.auth", "[Auth] Registration IP/subnet limit enabled but client IP is invalid; failing closed")
		return nil, ErrServiceUnavailable
	}
	return &RegistrationIPGuard{
		IPKey:          ipKey,
		SubnetKey:      subnetKey,
		RawIP:          canonRaw,
		DeviceIDHash:   devSig.DeviceIDHash,
		DeviceFPHash:   devSig.DeviceFPHash,
		EnforceIP:      policy.Enabled,
		MaxCount:       policy.MaxCount,
		EnforceSubnet:  policy.SubnetEnabled,
		SubnetMaxCount: policy.SubnetMaxCount,
		WindowHours:    policy.WindowHours,
	}, nil
}

func (s *AuthService) validateRegistrationIPLimit(ctx context.Context) error {
	guard, err := s.resolveRegistrationIPGuard(ctx)
	if err != nil || guard == nil || (!guard.EnforceIP && !guard.EnforceSubnet) {
		return err
	}
	ipRepo, ok := s.userRepo.(RegistrationIPRepository)
	if !ok {
		if s.entClient != nil {
			return ErrServiceUnavailable
		}
		return nil
	}
	var since *time.Time
	if guard.WindowHours > 0 {
		cutoff := time.Now().UTC().Add(-time.Duration(guard.WindowHours) * time.Hour)
		since = &cutoff
	}
	if guard.EnforceIP {
		count, err := ipRepo.CountRegistrationsByIP(ctx, guard.IPKey, since)
		if err != nil {
			logger.LegacyPrintf("service.auth", "[Auth] Failed to count registrations for IP %s: %v", guard.IPKey, err)
			return ErrServiceUnavailable
		}
		if count >= guard.MaxCount {
			return ErrRegistrationIPLimitExceeded
		}
	}
	if guard.EnforceSubnet && guard.SubnetKey != "" {
		count, err := ipRepo.CountRegistrationsBySubnet(ctx, guard.SubnetKey, since)
		if err != nil {
			logger.LegacyPrintf("service.auth", "[Auth] Failed to count registrations for subnet %s: %v", guard.SubnetKey, err)
			return ErrServiceUnavailable
		}
		if count >= guard.SubnetMaxCount {
			return ErrRegistrationSubnetLimitExceeded
		}
	}
	return nil
}

// createOAuthUserWithIPGuard creates a newly registered OAuth user while enforcing
// configured per-IP / per-subnet registration caps and persisting the user's
// registration IP in user_registration_ips for anti-self-invite and audit checks.
func (s *AuthService) createOAuthUserWithIPGuard(ctx context.Context, user *User) error {
	if s == nil || s.userRepo == nil {
		return ErrServiceUnavailable
	}
	ipGuard, err := s.resolveRegistrationIPGuard(ctx)
	if err != nil {
		return err
	}
	if ipGuard != nil {
		if guardRepo, ok := s.userRepo.(RegistrationIPRepository); ok {
			return guardRepo.CreateWithRegistrationGuards(ctx, user, RegistrationGuardOptions{
				GuardEmailAlias: false,
				IPLimit:         ipGuard,
			})
		}
		if (ipGuard.EnforceIP || ipGuard.EnforceSubnet) && s.entClient != nil {
			return ErrServiceUnavailable
		}
	}
	return s.userRepo.Create(ctx, user)
}
