package service

import (
	"encoding/json"
	"os"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/cryptopay"
)

func cryptoConfigEnabled(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return false
	}
	var payload struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.Unmarshal([]byte(trimmed), &payload); err != nil {
		return false
	}
	return payload.Enabled
}

// CryptoInstanceEnabled reports whether this host runs crypto background work
// (chain scanning, pool maintenance and the admin console).
func CryptoInstanceEnabled() bool {
	return cryptopay.InstanceEnabled()
}

// CryptoUserAPIReady reports whether this process can serve customer crypto endpoints.
func CryptoUserAPIReady(cfg *config.Config) bool {
	if CryptoAdminTestReadOnly() {
		return false
	}
	return cfg != nil && cfg.Totp.HasPersistentEncryptionKey()
}

// CryptoAdminAllowHTTP is an explicit local opt-in for installations without TLS.
func CryptoAdminAllowHTTP() bool {
	allowed, err := strconv.ParseBool(strings.TrimSpace(os.Getenv("CRYPTO_ADMIN_ALLOW_HTTP")))
	return err == nil && allowed
}

// CryptoAdminTestMode restricts shared-database test mode to real admin accounts.
func CryptoAdminTestMode() bool {
	return cryptopay.TestInstance()
}

// CryptoAdminTestReadOnly reports the effective write gate.
func CryptoAdminTestReadOnly() bool { return cryptopay.ReadOnly() }
