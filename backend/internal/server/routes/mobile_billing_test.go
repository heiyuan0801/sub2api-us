package routes

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/mobileauth"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

const recordsPath = "/api/v1/mobile/billing/records"

type mobileBillingRepo struct {
	service.UsageLogRepository
	owner                         int64
	since                         time.Time
	page, size                    int
	badScope, statsDown, listDown bool
}

func (r *mobileBillingRepo) ListMobileBillingRecords(_ context.Context, id int64, since time.Time, page, size int) ([]*service.UsageLog, bool, error) {
	r.owner, r.since, r.page, r.size = id, since, page, size
	if r.listDown {
		return nil, false, errors.New("private database error")
	}
	if r.badScope {
		return []*service.UsageLog{{UserID: 43, Model: "private"}}, false, nil
	}
	upstream := "private"
	return []*service.UsageLog{
		{ID: 15, UserID: id, APIKeyID: 89, AccountID: 1234, RequestID: "client:00000001", Model: "visible", UpstreamModel: &upstream,
			InputTokens: 200, CacheReadTokens: 128, TotalCost: 1.22, ActualCost: .61, RateMultiplier: .5,
			CacheReadCost: .0128, CreatedAt: time.Unix(1234, 0)},
		{ID: 14, UserID: id, Model: "other", RequestID: "private", BillingType: service.BillingTypeSubscription, CreatedAt: time.Unix(1233, 0)},
	}, true, nil
}

func (r *mobileBillingRepo) GetUserDashboardStats(_ context.Context, id int64) (*usagestats.UserDashboardStats, error) {
	if r.statsDown || id != 42 {
		return nil, errors.New("stats unavailable")
	}
	return &usagestats.UserDashboardStats{TodayRequests: 8, TodayActualCost: .61}, nil
}

func billingAccess(t *testing.T, f *mobileFixture, scope string) string {
	t.Helper()
	code, verifier := f.issueCode(t, mobileauth.ClientIOS, scope, "billing-state")
	w, body := f.postForm(t, "/oauth/token", url.Values{
		"grant_type": {"authorization_code"}, "client_id": {mobileauth.ClientIOS},
		"code": {code}, "code_verifier": {verifier}, "redirect_uri": {mobileauth.RedirectURI}, "device_id": {"phone"},
	})
	require.Equal(t, http.StatusOK, w.Code)
	return requireJSONValue[string](t, body["access_token"])
}

func TestMobileBillingRecords(t *testing.T) {
	repo := &mobileBillingRepo{}
	f := newMobileFixtureWithUsage(t, nil, service.NewUsageService(repo, nil, nil, nil))
	for _, tc := range []struct {
		token  string
		status int
	}{
		{"", 401}, {"invalid", 401}, {billingAccess(t, f, "profile offline_access"), 403},
	} {
		w, _ := f.getWithBearer(t, recordsPath, tc.token)
		require.Equal(t, tc.status, w.Code)
		require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	}
	token := billingAccess(t, f, "profile offline_access billing:read")
	for _, q := range []string{"page=0", "page=1001", "page_size=51", "page_size=0", "days=-1", "days=91", "page=2&page=3", "page=%2B1", "days=", "days=1.0", "page=01", "user_id=43", "days=7;page=1"} {
		w, b := f.getWithBearer(t, recordsPath+"?"+q, token)
		require.Equal(t, 400, w.Code, q)
		require.Equal(t, "INVALID_REQUEST", requireJSONValue[map[string]any](t, b["error"])["code"])
	}
	require.Zero(t, repo.owner)
	w, b := f.getWithBearer(t, recordsPath, token)
	require.Equal(t, 200, w.Code)
	require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	require.Equal(t, int64(42), repo.owner)
	require.Equal(t, 1, repo.page)
	require.Equal(t, 20, repo.size)
	require.WithinDuration(t, time.Now().AddDate(0, 0, -30), repo.since, 5*time.Second)
	require.Equal(t, true, b["has_more"])
	require.Equal(t, "USD", b["currency"])
	summary := requireJSONValue[map[string]any](t, b["summary"])
	require.Equal(t, 18.75, summary["balance"])
	require.Equal(t, .61, summary["today_actual_cost"])
	require.Equal(t, float64(8), summary["today_requests"])
	items := requireJSONValue[[]any](t, b["items"])
	require.Len(t, items, 2)
	one := requireJSONValue[map[string]any](t, items[0])
	require.Len(t, one, 15)
	require.Equal(t, "00000001", one["client_request_id"])
	require.Equal(t, "balance", one["billing_type"])
	require.Equal(t, .61, one["actual_cost"])
	require.Equal(t, .5, one["rate_multiplier"])
	two := requireJSONValue[map[string]any](t, items[1])
	require.Nil(t, two["client_request_id"])
	require.Equal(t, "subscription", two["billing_type"])
	for _, field := range []string{"upstream_model", "account_id", "channel_id", "api_key", "ip_address", "user_agent", "account_rate_multiplier", "model_mapping_chain", "private"} {
		require.NotContains(t, w.Body.String(), field)
	}
	repo.statsDown = true
	w, b = f.getWithBearer(t, recordsPath+"?days=90&page=1000&page_size=50", token)
	require.Equal(t, 200, w.Code)
	require.Equal(t, 1000, repo.page)
	require.Equal(t, 50, repo.size)
	require.False(t, requireJSONValue[bool](t, b["has_more"]))
	require.Nil(t, requireJSONValue[map[string]any](t, b["summary"])["today_actual_cost"])
	require.Nil(t, requireJSONValue[map[string]any](t, b["summary"])["today_requests"])
	require.Len(t, b["items"], 2)
	repo.badScope = true
	w, _ = f.getWithBearer(t, recordsPath, token)
	require.Equal(t, 503, w.Code)
	require.NotContains(t, w.Body.String(), "private")
	repo.listDown = true
	w, _ = f.getWithBearer(t, recordsPath, token)
	require.Equal(t, 503, w.Code)
	require.NotContains(t, w.Body.String(), "private")
	f.users.user.TokenVersion++
	w, _ = f.getWithBearer(t, recordsPath, token)
	require.Equal(t, 401, w.Code)
}

func TestMobileBillingRecordsSimpleMode(t *testing.T) {
	f := newMobileFixtureWithUsage(t, &config.Config{RunMode: config.RunModeSimple}, nil)
	token := billingAccess(t, f, "profile offline_access billing:read")
	w, _ := f.getWithBearer(t, recordsPath, token)
	require.Equal(t, 404, w.Code)
}
