//go:build unit

package service

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestValidateBalanceNotifyWebhookURL_SSRFProtection(t *testing.T) {
	t.Parallel()

	validURLs := []string{
		"https://discord.com/api/webhooks/123456789/abcdef?wait=true",
		"https://hooks.slack.example.com/services/workspace/channel/sample",
		"https://alerts.example.com/v1/webhook/",
		"http://alerts.example.com:8080/hook",
	}
	for _, raw := range validURLs {
		got, err := ValidateBalanceNotifyWebhookURL("  " + raw + "  ")
		require.NoError(t, err, "expected valid URL: %s", raw)
		require.Equal(t, raw, got, "exact path and query should be preserved")
	}

	blockedURLs := []string{
		"",
		"   ",
		"ftp://example.com/hook",
		"file:///etc/passwd",
		"gopher://127.0.0.1:6379/_INFO",
		"javascript:alert(1)",
		"https://user:pass@hooks.slack.com/services/a/b/c",
		"http://localhost/hook",
		"http://sub.localhost:8080/hook",
		"http://redis.local/hook",
		"http://metadata.google.internal/computeMetadata/v1/",
		"http://service.internal/hook",
		"http://127.0.0.1/hook",
		"http://127.0.0.2:8080/hook",
		"http://[::1]/hook",
		"http://[::ffff:127.0.0.1]/hook",
		"http://10.0.0.1/hook",
		"http://172.16.0.1/hook",
		"http://192.168.1.10/hook",
		"http://169.254.169.254/latest/meta-data/",
		"http://[::ffff:169.254.169.254]/latest/meta-data/",
		"http://[fe80::1]/hook",
		"http://[fc00::1]/hook",
		"http://[fd00:ec2::254]/latest/meta-data/",
		"http://100.100.100.200/latest/meta-data/",
		"http://0.0.0.0/hook",
		"http://[::]/hook",
		"https://example.com/" + strings.Repeat("a", maxBalanceNotifyWebhookURLLen),
	}
	for _, raw := range blockedURLs {
		_, err := ValidateBalanceNotifyWebhookURL(raw)
		require.Error(t, err, "expected blocked URL: %s", raw)
	}
}

type stubWebhookResolver struct {
	ips []net.IPAddr
}

func (r stubWebhookResolver) LookupIPAddr(context.Context, string) ([]net.IPAddr, error) {
	return r.ips, nil
}

func TestSafeWebhookDialContextBlocksDNSRebinding(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		ips  []string
	}{
		{"loopback", []string{"127.0.0.1"}},
		{"metadata", []string{"169.254.169.254"}},
		{"rfc1918", []string{"10.1.2.3"}},
		{"cgnat_metadata", []string{"100.100.100.200"}},
		{"ipv6_loopback", []string{"::1"}},
		{"ipv6_aws_imds", []string{"fd00:ec2::254"}},
		{"mixed_public_and_private", []string{"93.184.216.34", "192.168.1.5"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var resolved []net.IPAddr
			for _, ipStr := range tc.ips {
				resolved = append(resolved, net.IPAddr{IP: net.ParseIP(ipStr)})
			}
			dial := newSafeWebhookDialContext(stubWebhookResolver{ips: resolved}, &net.Dialer{Timeout: time.Second})
			conn, err := dial(context.Background(), "tcp", "rebind.example.com:443")
			require.Error(t, err)
			require.Nil(t, conn)
			require.Contains(t, err.Error(), "disallowed IP")
		})
	}
}

func TestSafeWebhookHTTPClientRejectsRedirects(t *testing.T) {
	t.Parallel()

	client := newSafeWebhookHTTPClient()
	require.NotNil(t, client.CheckRedirect)
	err := client.CheckRedirect(&http.Request{}, nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "redirects are not allowed")
}

type webhookRoundTripFunc func(*http.Request) (*http.Response, error)

func (f webhookRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestBalanceNotifyServiceDispatchesWebhookOnLowBalanceCrossing(t *testing.T) {
	t.Parallel()

	received := make(chan BalanceLowWebhookPayload, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() { _ = r.Body.Close() }()
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "application/json", r.Header.Get("Content-Type"))
		var payload BalanceLowWebhookPayload
		require.NoError(t, json.NewDecoder(r.Body).Decode(&payload))
		received <- payload
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)

	settingRepo := &receiptTestSettingRepo{values: map[string]string{
		SettingKeySiteName:                  "CloudRelay US",
		SettingKeyBalanceLowNotifyEnabled:   "true",
		SettingKeyBalanceLowNotifyThreshold: "10",
	}}
	svc := NewBalanceNotifyService(nil, settingRepo, nil)
	// Route external public URL to our httptest server in unit test without bypassing URL validation.
	svc.webhookClient = &http.Client{
		Transport: webhookRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			clone := req.Clone(req.Context())
			target, err := http.NewRequestWithContext(req.Context(), req.Method, srv.URL, req.Body)
			if err != nil {
				return nil, err
			}
			target.Header = clone.Header
			return srv.Client().Do(target)
		}),
	}

	user := &User{
		ID:                         42,
		Email:                      "dev@example.com",
		BalanceNotifyEnabled:       true,
		BalanceNotifyThresholdType: thresholdTypeFixed,
		BalanceNotifyWebhookURL:    "https://discord.com/api/webhooks/123/secret",
	}

	// Crossing from 11.00 -> 9.25 (below threshold 10.00) must fire async webhook
	svc.CheckBalanceAfterDeduction(context.Background(), user, 11.00, 1.75)

	select {
	case payload := <-received:
		require.Equal(t, BalanceWebhookEventLow, payload.Event)
		require.Equal(t, "CloudRelay US", payload.SiteName)
		require.Equal(t, int64(42), payload.UserID)
		require.InDelta(t, 9.25, payload.Balance, 1e-9)
		require.InDelta(t, 10.0, payload.Threshold, 1e-9)
		require.Equal(t, "USD", payload.Currency)
		require.NotEmpty(t, payload.Timestamp)
		require.Contains(t, payload.Content, "$9.25")
		require.Contains(t, payload.Text, "$9.25")
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for async low-balance webhook")
	}

	// Already below threshold (9.25 -> 8.00) must NOT fire again
	svc.CheckBalanceAfterDeduction(context.Background(), user, 9.25, 1.25)
	select {
	case unexpected := <-received:
		t.Fatalf("unexpected second webhook: %+v", unexpected)
	case <-time.After(150 * time.Millisecond):
	}
}
