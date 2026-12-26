package service

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRegistrationIPAndSubnetNormalization(t *testing.T) {
	require.Equal(t, "108.181.24.43", NormalizeRegistrationIPKey("108.181.24.43:54321"))
	require.Equal(t, "108.181.24.0/24", NormalizeRegistrationSubnetKey("108.181.24.43"))
	require.Equal(t, "108.181.24.0/24", NormalizeRegistrationSubnetKey("108.181.24.99"))

	// IPv6: /64 exact key, /48 subnet key catches rotating residential/proxy pools
	require.Equal(t, "2605:8340:0:57::/64", NormalizeRegistrationIPKey("2605:8340:0:57::2"))
	require.Equal(t, "2605:8340::/48", NormalizeRegistrationSubnetKey("2605:8340:0:57::2"))
	require.Equal(t, "2605:8340::/48", NormalizeRegistrationSubnetKey("2605:8340:0:54::2"))

	// IPv4-mapped IPv6 unmaps cleanly
	require.Equal(t, "203.0.113.5", NormalizeRegistrationIPKey("::ffff:203.0.113.5"))
	require.Equal(t, "203.0.113.0/24", NormalizeRegistrationSubnetKey("::ffff:203.0.113.5"))

	require.Equal(t, "", NormalizeRegistrationIPKey("not-an-ip"))
	require.Equal(t, "", NormalizeRegistrationSubnetKey(""))
}

func TestNormalizeAndResolveOpsUpstreamRequestID(t *testing.T) {
	require.Equal(t, "relay-1", NormalizeSingleUpstreamRequestID("relay-1, origin-2"))
	require.Equal(t, "relay-1", NormalizeSingleUpstreamRequestID(" , relay-1 , "))
	require.Equal(t, "", NormalizeSingleUpstreamRequestID(" , "))

	acc := &Account{Extra: map[string]any{AccountExtraUpstreamRequestIDHeader: "X-Custom-Trace"}}
	h := http.Header{
		"X-Custom-Trace":      []string{"custom-id-1, custom-id-2"},
		"X-Oneapi-Request-Id": []string{"oneapi-id"},
		"X-Request-Id":        []string{"generic-id"},
	}
	require.Equal(t, "custom-id-1", ResolveOpsUpstreamRequestIDFromHeaders(acc, h))

	// Without explicit account header, relay-specific headers win over generic x-request-id
	h2 := http.Header{
		"X-Request-Id":        []string{"generic-1, generic-2"},
		"X-Oneapi-Request-Id": []string{"oneapi-99"},
	}
	require.Equal(t, "oneapi-99", ResolveOpsUpstreamRequestIDFromHeaders(&Account{}, h2))

	h3 := http.Header{"X-Request-Id": []string{"generic-1, generic-2"}}
	require.Equal(t, "generic-1", ResolveOpsUpstreamRequestIDFromHeaders(&Account{}, h3))
}

func TestCountTokensRateLimitFallbackAndGuard(t *testing.T) {
	extra := map[string]any{CountTokensRateLimitFallbackExtraKey: "LOCAL_ESTIMATE"}
	require.NoError(t, ValidateCountTokensRateLimitFallbackExtra(extra))
	require.Equal(t, CountTokensRateLimitFallbackLocalEstimate, extra[CountTokensRateLimitFallbackExtraKey])

	require.Error(t, ValidateCountTokensRateLimitFallbackExtra(map[string]any{
		CountTokensRateLimitFallbackExtraKey: "invalid_mode",
	}))

	// Only Anthropic API key accounts activate fallback mode
	apiKeyAcc := &Account{
		ID:       42,
		Platform: PlatformAnthropic,
		Type:     AccountTypeAPIKey,
		Extra:    map[string]any{CountTokensRateLimitFallbackExtraKey: CountTokensRateLimitFallbackLocalEstimate},
	}
	require.Equal(t, CountTokensRateLimitFallbackLocalEstimate, apiKeyAcc.GetCountTokensRateLimitFallbackMode())

	oauthAcc := &Account{
		ID:       43,
		Platform: PlatformAnthropic,
		Type:     AccountTypeOAuth,
		Extra:    map[string]any{CountTokensRateLimitFallbackExtraKey: CountTokensRateLimitFallbackLocalEstimate},
	}
	require.Equal(t, CountTokensRateLimitFallbackOff, oauthAcc.GetCountTokensRateLimitFallbackMode())

	// Cooldown guard respects Retry-After clamp [15s, 60s] and clears cleanly
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	guard := &countTokensRateLimitGuard{now: func() time.Time { return now }}
	require.False(t, guard.isCoolingDown(42))
	dur := guard.noteRateLimited(42, http.Header{"Retry-After": []string{"120"}})
	require.Equal(t, 60*time.Second, dur)
	require.True(t, guard.isCoolingDown(42))
	now = now.Add(61 * time.Second)
	require.False(t, guard.isCoolingDown(42))

	require.True(t, isFinancialCountTokens429([]byte(`{"error":{"message":"Your credit balance is too low"}}`)))
	require.False(t, isFinancialCountTokens429([]byte(`{"error":{"message":"Rate limit exceeded for count_tokens"}}`)))
}
