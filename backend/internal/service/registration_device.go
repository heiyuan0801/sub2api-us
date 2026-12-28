package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// RegistrationDeviceSignals carries normalized, hashed per-device signals used to
// suppress self-invited signup bonuses when a single device rotates proxy IPs or
// uses incognito windows.
type RegistrationDeviceSignals struct {
	DeviceIDHash string // SHA-256 hex of persistent device ID (HttpOnly cookie / storage)
	DeviceFPHash string // SHA-256 hex of browser hardware fingerprint digest
}

// HasAny reports whether at least one device signal is present.
func (s RegistrationDeviceSignals) HasAny() bool {
	return s.DeviceIDHash != "" || s.DeviceFPHash != ""
}

type registrationDeviceSignalsContextKey struct{}

// WithRegistrationDeviceSignals attaches hashed device signals for self-registration
// persistence and anti-self-invite verification.
func WithRegistrationDeviceSignals(ctx context.Context, sig RegistrationDeviceSignals) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, registrationDeviceSignalsContextKey{}, sig)
}

// RegistrationDeviceSignalsFromContext returns hashed registration device signals from ctx.
func RegistrationDeviceSignalsFromContext(ctx context.Context) RegistrationDeviceSignals {
	if ctx == nil {
		return RegistrationDeviceSignals{}
	}
	sig, _ := ctx.Value(registrationDeviceSignalsContextKey{}).(RegistrationDeviceSignals)
	return sig
}

// HashRegistrationDeviceID validates a raw client/server device identifier and
// returns a stable 64-char SHA-256 hex hash (or empty string if invalid).
func HashRegistrationDeviceID(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) < 8 || len(trimmed) > 128 {
		return ""
	}
	for i := 0; i < len(trimmed); i++ {
		c := trimmed[i]
		if c < 0x21 || c > 0x7e {
			return ""
		}
	}
	sum := sha256.Sum256([]byte("did:" + trimmed))
	return hex.EncodeToString(sum[:])
}

// HashRegistrationDeviceFingerprint validates a client-supplied hex fingerprint
// digest (32..64 hex chars) and returns a domain-separated 64-char SHA-256 hex hash.
func HashRegistrationDeviceFingerprint(raw string) string {
	trimmed := strings.ToLower(strings.TrimSpace(raw))
	if len(trimmed) < 32 || len(trimmed) > 64 {
		return ""
	}
	for i := 0; i < len(trimmed); i++ {
		c := trimmed[i]
		isHex := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')
		if !isHex {
			return ""
		}
	}
	sum := sha256.Sum256([]byte("fp:" + trimmed))
	return hex.EncodeToString(sum[:])
}
