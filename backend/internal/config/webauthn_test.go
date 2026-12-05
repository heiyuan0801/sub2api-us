package config

import (
	"strings"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

func TestValidateWebAuthnConfig(t *testing.T) {
	tests := []struct {
		name      string
		configure func(*Config)
		wantError string
	}{
		{
			name: "valid production origin",
			configure: func(cfg *Config) {
				cfg.WebAuthn = WebAuthnConfig{
					Enabled:       true,
					RPDisplayName: "Sub2API",
					RPID:          "sub2api.example.com",
					RPOrigins:     []string{"https://sub2api.example.com"},
				}
			},
		},
		{
			name: "valid localhost development origin",
			configure: func(cfg *Config) {
				cfg.WebAuthn = WebAuthnConfig{
					Enabled:       true,
					RPDisplayName: "Sub2API Dev",
					RPID:          "localhost",
					RPOrigins:     []string{"http://localhost:5173"},
				}
			},
		},
		{
			name: "missing relying party id",
			configure: func(cfg *Config) {
				cfg.WebAuthn = WebAuthnConfig{
					Enabled:       true,
					RPDisplayName: "Sub2API",
					RPOrigins:     []string{"https://sub2api.example.com"},
				}
			},
			wantError: "webauthn.rp_id",
		},
		{
			name: "relying party id contains scheme",
			configure: func(cfg *Config) {
				cfg.WebAuthn = WebAuthnConfig{
					Enabled:       true,
					RPDisplayName: "Sub2API",
					RPID:          "https://sub2api.example.com",
					RPOrigins:     []string{"https://sub2api.example.com"},
				}
			},
			wantError: "domain without scheme",
		},
		{
			name: "non-local insecure origin",
			configure: func(cfg *Config) {
				cfg.WebAuthn = WebAuthnConfig{
					Enabled:       true,
					RPDisplayName: "Sub2API",
					RPID:          "sub2api.example.com",
					RPOrigins:     []string{"http://sub2api.example.com"},
				}
			},
			wantError: "must use HTTPS",
		},
		{
			name: "origin outside relying party id",
			configure: func(cfg *Config) {
				cfg.WebAuthn = WebAuthnConfig{
					Enabled:       true,
					RPDisplayName: "Sub2API",
					RPID:          "example.com",
					RPOrigins:     []string{"https://example.net"},
				}
			},
			wantError: "not within relying party ID",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			viper.Reset()
			t.Setenv("JWT_SECRET", strings.Repeat("x", 32))
			cfg, err := Load()
			require.NoError(t, err)
			tt.configure(cfg)

			err = cfg.Validate()
			if tt.wantError == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tt.wantError)
			}
		})
	}
}

func TestLoadAutoDerivesWebAuthnAndTotpKeyDefaults(t *testing.T) {
	t.Run("derives webauthn from https server.frontend_url when webauthn.enabled omitted", func(t *testing.T) {
		viper.Reset()
		t.Setenv("JWT_SECRET", strings.Repeat("x", 32))
		t.Setenv("SERVER_FRONTEND_URL", "https://app.sub2api.us/console")

		cfg, err := Load()
		require.NoError(t, err)
		require.True(t, cfg.WebAuthn.Enabled)
		require.Equal(t, "Sub2API", cfg.WebAuthn.RPDisplayName)
		require.Equal(t, "app.sub2api.us", cfg.WebAuthn.RPID)
		require.Equal(t, []string{"https://app.sub2api.us"}, cfg.WebAuthn.RPOrigins)
		require.True(t, cfg.Totp.EncryptionKeyConfigured)
		require.Len(t, cfg.Totp.EncryptionKey, 64)
	})

	t.Run("derives webauthn from localhost/127.0.0.1 frontend_url for local dev", func(t *testing.T) {
		viper.Reset()
		t.Setenv("JWT_SECRET", strings.Repeat("x", 32))
		t.Setenv("SERVER_FRONTEND_URL", "http://127.0.0.1:8080")

		cfg, err := Load()
		require.NoError(t, err)
		require.True(t, cfg.WebAuthn.Enabled)
		require.Equal(t, "127.0.0.1", cfg.WebAuthn.RPID)
		require.Equal(t, []string{"http://127.0.0.1:8080"}, cfg.WebAuthn.RPOrigins)
	})

	t.Run("respects explicit WEBAUTHN_ENABLED=false even when server.frontend_url is set", func(t *testing.T) {
		viper.Reset()
		t.Setenv("JWT_SECRET", strings.Repeat("x", 32))
		t.Setenv("SERVER_FRONTEND_URL", "https://app.sub2api.us")
		t.Setenv("WEBAUTHN_ENABLED", "false")

		cfg, err := Load()
		require.NoError(t, err)
		require.False(t, cfg.WebAuthn.Enabled)
	})

	t.Run("does not auto-enable webauthn for insecure non-local http frontend_url", func(t *testing.T) {
		viper.Reset()
		t.Setenv("JWT_SECRET", strings.Repeat("x", 32))
		t.Setenv("SERVER_FRONTEND_URL", "http://example.com")

		cfg, err := Load()
		require.NoError(t, err)
		require.False(t, cfg.WebAuthn.Enabled)
	})

	t.Run("derived totp encryption key is deterministic across restarts for same jwt.secret", func(t *testing.T) {
		viper.Reset()
		t.Setenv("JWT_SECRET", strings.Repeat("z", 32))
		cfg1, err := Load()
		require.NoError(t, err)

		viper.Reset()
		t.Setenv("JWT_SECRET", strings.Repeat("z", 32))
		cfg2, err := Load()
		require.NoError(t, err)

		require.True(t, cfg1.Totp.EncryptionKeyConfigured)
		require.Equal(t, cfg1.Totp.EncryptionKey, cfg2.Totp.EncryptionKey)
	})
}
