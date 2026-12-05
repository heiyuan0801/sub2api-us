package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/util/urlvalidator"
)

const (
	maxBalanceNotifyWebhookURLLen = 500
	balanceWebhookSendTimeout     = 10 * time.Second
	balanceWebhookDNSLookupLimit  = 5 * time.Second
	balanceWebhookMaxRespBytes    = 4096
	balanceWebhookCurrencyUSD     = "USD"

	BalanceWebhookEventLow     = "balance.low"
	BalanceWebhookEventLowTest = "balance.low.test"
)

var (
	ErrBalanceWebhookURLInvalid = infraerrors.BadRequest("BALANCE_WEBHOOK_URL_INVALID", "invalid or disallowed webhook URL")
	ErrBalanceWebhookNotSet     = infraerrors.BadRequest("BALANCE_WEBHOOK_NOT_CONFIGURED", "balance alert webhook URL is not configured")
)

// Extra non-public CIDR blocks not covered by netip.Addr.IsPrivate/IsLoopback/IsLinkLocal*.
var disallowedWebhookPrefixes = mustParseNetIPPrefixes(
	"0.0.0.0/8",         // "This network" (RFC 1122)
	"100.64.0.0/10",     // Shared/CGNAT + cloud metadata (e.g. 100.100.100.200)
	"192.0.0.0/24",      // IETF protocol assignments
	"192.0.2.0/24",      // TEST-NET-1
	"198.18.0.0/15",     // Benchmarking
	"198.51.100.0/24",   // TEST-NET-2
	"203.0.113.0/24",    // TEST-NET-3
	"240.0.0.0/4",       // Reserved / broadcast
	"fd00:ec2::/32",     // AWS IMDSv2 IPv6
	"64:ff9b::/96",      // NAT64 well-known prefix
	"64:ff9b:1::/48",    // NAT64 local-use prefix
	"100::/64",          // Discard-only
	"2001:db8::/32",     // Documentation
)

func mustParseNetIPPrefixes(cidrs ...string) []netip.Prefix {
	out := make([]netip.Prefix, 0, len(cidrs))
	for _, cidr := range cidrs {
		out = append(out, netip.MustParsePrefix(cidr))
	}
	return out
}

// BalanceLowWebhookPayload is the JSON body sent to Discord, Slack, or custom webhooks.
type BalanceLowWebhookPayload struct {
	Event     string  `json:"event"`
	SiteName  string  `json:"site_name"`
	UserID    int64   `json:"user_id"`
	Balance   float64 `json:"balance"`
	Threshold float64 `json:"threshold"`
	Currency  string  `json:"currency"`
	Timestamp string  `json:"timestamp"`
	Content   string  `json:"content"` // Discord-compatible message field
	Text      string  `json:"text"`    // Slack-compatible message field
}

// ValidateBalanceNotifyWebhookURL validates a user-supplied webhook URL for scheme,
// structure, length, and SSRF host/IP safety. Preserves the exact URL path/query.
func ValidateBalanceNotifyWebhookURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("webhook URL is required")
	}
	if utf8.RuneCountInString(trimmed) > maxBalanceNotifyWebhookURLLen {
		return "", fmt.Errorf("webhook URL must be at most %d characters", maxBalanceNotifyWebhookURLLen)
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed == nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", fmt.Errorf("invalid webhook URL format")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "https" && scheme != "http" {
		return "", fmt.Errorf("webhook URL must use http or https scheme")
	}
	if parsed.User != nil {
		return "", fmt.Errorf("webhook URL must not contain embedded credentials")
	}
	if portStr := parsed.Port(); portStr != "" {
		port, err := strconv.Atoi(portStr)
		if err != nil || port <= 0 || port > 65535 {
			return "", fmt.Errorf("invalid webhook URL port")
		}
	}

	host := strings.ToLower(strings.TrimRight(strings.TrimSpace(parsed.Hostname()), "."))
	if host == "" {
		return "", fmt.Errorf("webhook URL host is required")
	}
	if isDisallowedWebhookHost(host) {
		return "", fmt.Errorf("webhook URL host %q is not allowed", host)
	}
	return trimmed, nil
}

func isDisallowedWebhookHost(host string) bool {
	if host == "" {
		return true
	}
	if urlvalidator.IsBlockedHost(host) {
		return true
	}
	if host == "localhost" ||
		host == "metadata" ||
		host == "metadata.google.internal" ||
		host == "instance-data" ||
		strings.HasSuffix(host, ".localhost") ||
		strings.HasSuffix(host, ".local") ||
		strings.HasSuffix(host, ".internal") {
		return true
	}
	if addr, err := netip.ParseAddr(host); err == nil {
		return isDisallowedWebhookAddr(addr)
	}
	return false
}

func isDisallowedWebhookAddr(addr netip.Addr) bool {
	if !addr.IsValid() {
		return true
	}
	addr = addr.Unmap()
	if addr.IsLoopback() ||
		addr.IsPrivate() ||
		addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() ||
		addr.IsInterfaceLocalMulticast() ||
		addr.IsMulticast() ||
		addr.IsUnspecified() {
		return true
	}
	for _, prefix := range disallowedWebhookPrefixes {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

type webhookIPResolver interface {
	LookupIPAddr(ctx context.Context, host string) ([]net.IPAddr, error)
}

func newSafeWebhookDialContext(resolver webhookIPResolver, baseDialer *net.Dialer) func(ctx context.Context, network, addr string) (net.Conn, error) {
	if resolver == nil {
		resolver = net.DefaultResolver
	}
	if baseDialer == nil {
		baseDialer = &net.Dialer{
			Timeout:   5 * time.Second,
			KeepAlive: 30 * time.Second,
		}
	}
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, fmt.Errorf("invalid webhook address: %w", err)
		}
		cleanHost := strings.ToLower(strings.TrimRight(strings.TrimSpace(host), "."))
		if isDisallowedWebhookHost(cleanHost) {
			return nil, fmt.Errorf("webhook host %q is not allowed", cleanHost)
		}

		// Direct IP literal already checked above; re-verify via netip.
		if ipAddr, err := netip.ParseAddr(cleanHost); err == nil {
			if isDisallowedWebhookAddr(ipAddr) {
				return nil, fmt.Errorf("webhook IP %s is not allowed", ipAddr.String())
			}
			return baseDialer.DialContext(ctx, network, net.JoinHostPort(ipAddr.Unmap().String(), port))
		}

		lookupCtx, cancel := context.WithTimeout(ctx, balanceWebhookDNSLookupLimit)
		defer cancel()
		ips, err := resolver.LookupIPAddr(lookupCtx, cleanHost)
		if err != nil {
			return nil, fmt.Errorf("webhook DNS lookup failed: %w", err)
		}
		if len(ips) == 0 {
			return nil, fmt.Errorf("webhook DNS lookup returned no addresses")
		}

		var safeIPs []netip.Addr
		for _, ip := range ips {
			parsed, ok := netip.AddrFromSlice(ip.IP)
			if !ok || isDisallowedWebhookAddr(parsed) {
				return nil, fmt.Errorf("webhook resolved to disallowed IP %s", ip.IP.String())
			}
			safeIPs = append(safeIPs, parsed.Unmap())
		}

		var lastErr error
		for _, ip := range safeIPs {
			conn, dialErr := baseDialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
			if dialErr == nil {
				return conn, nil
			}
			lastErr = dialErr
		}
		return nil, lastErr
	}
}

func newSafeWebhookHTTPClient() *http.Client {
	transport := &http.Transport{
		Proxy:                 nil,
		DialContext:           newSafeWebhookDialContext(net.DefaultResolver, nil),
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
	return &http.Client{
		Transport: transport,
		Timeout:   balanceWebhookSendTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return errors.New("webhook redirects are not allowed")
		},
	}
}

// balanceWebhookHTTPClientFactory is replaceable in unit tests that use httptest.NewServer on localhost.
var balanceWebhookHTTPClientFactory = newSafeWebhookHTTPClient

func buildBalanceLowWebhookPayload(event, siteName string, userID int64, balance, threshold float64) BalanceLowWebhookPayload {
	if strings.TrimSpace(siteName) == "" {
		siteName = defaultSiteName
	}
	var msg string
	if event == BalanceWebhookEventLowTest {
		msg = fmt.Sprintf("[%s] Test low-balance alert: current balance is $%.2f USD (alert threshold: $%.2f USD).", siteName, balance, threshold)
	} else {
		msg = fmt.Sprintf("[%s] Low balance alert: your balance is $%.2f USD (below threshold $%.2f USD). Please top up to avoid service interruption.", siteName, balance, threshold)
	}
	return BalanceLowWebhookPayload{
		Event:     event,
		SiteName:  siteName,
		UserID:    userID,
		Balance:   balance,
		Threshold: threshold,
		Currency:  balanceWebhookCurrencyUSD,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Content:   msg,
		Text:      msg,
	}
}

// sendBalanceLowWebhookPOST validates webhookURL (unless skipURLCheck is only used internally; always validated here)
// and delivers the JSON payload using the SSRF-safe HTTP client.
func sendBalanceLowWebhookPOST(ctx context.Context, client *http.Client, webhookURL string, payload BalanceLowWebhookPayload) (int, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return 0, fmt.Errorf("marshal webhook payload: %w", err)
	}
	reqCtx, cancel := context.WithTimeout(ctx, balanceWebhookSendTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, webhookURL, bytes.NewReader(body))
	if err != nil {
		return 0, fmt.Errorf("create webhook request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Sub2API-BalanceAlert/1.0")

	if client == nil {
		client = balanceWebhookHTTPClientFactory()
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("send webhook request: %w", err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, balanceWebhookMaxRespBytes))
		_ = resp.Body.Close()
	}()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, fmt.Errorf("webhook endpoint returned HTTP %d", resp.StatusCode)
	}
	return resp.StatusCode, nil
}

// dispatchBalanceLowWebhook queues a non-blocking async webhook delivery on the bounded worker pool.
func (s *BalanceNotifyService) dispatchBalanceLowWebhook(ctx context.Context, user *User, rawURL string, newBalance, threshold float64) {
	if s == nil || user == nil {
		return
	}
	validURL, err := ValidateBalanceNotifyWebhookURL(rawURL)
	if err != nil {
		slog.Warn("balance low webhook skipped due to invalid URL", "user_id", user.ID, "error", err)
		return
	}
	siteName := s.getSiteName(ctx)
	payload := buildBalanceLowWebhookPayload(BalanceWebhookEventLow, siteName, user.ID, newBalance, threshold)
	client := s.webhookClient
	if client == nil {
		client = balanceWebhookHTTPClientFactory()
	}
	run := func(taskCtx context.Context) {
		statusCode, sendErr := sendBalanceLowWebhookPOST(taskCtx, client, validURL, payload)
		if sendErr != nil {
			slog.Warn("failed to send balance low webhook", "user_id", user.ID, "status_code", statusCode, "error", sendErr)
			return
		}
		slog.Info("balance low webhook sent successfully", "user_id", user.ID, "status_code", statusCode)
	}
	if s.usageNotifications != nil {
		if !s.usageNotifications.submit(run) {
			slog.Warn("balance low webhook dropped: notification queue full", "user_id", user.ID)
		}
		return
	}
	go run(context.Background())
}
