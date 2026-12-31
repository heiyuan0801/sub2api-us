package routes

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type lookupLogs struct {
	service.UsageLogRepository
	got       []string
	user, key int64
	err       error
}

func (r *lookupLogs) ListByAPIKeyAndRequestIDs(_ context.Context, user, key int64, ids []string) ([]*service.UsageLog, error) {
	r.user, r.key, r.got = user, key, ids
	mode := "token"
	return []*service.UsageLog{
		{UserID: 42, APIKeyID: 1, RequestID: "client:00000001", Model: "deepseek-v4.1-flash", InputTokens: 67800, OutputTokens: 14600, CacheReadTokens: 160700, InputCost: .12, OutputCost: .38, CacheReadCost: .1, TotalCost: .6, ActualCost: .3, RateMultiplier: .5, BillingMode: &mode, CreatedAt: time.Unix(10000, 0)},
		{UserID: 43, APIKeyID: 1, RequestID: "client:00000002", ActualCost: 11},
		{UserID: 42, APIKeyID: 2, RequestID: "client:00000003", BillingType: service.BillingTypeSubscription},
	}, r.err
}

func lookupRouter(f *desktopFixture, logs *lookupLogs) *gin.Engine {
	cfg := &config.Config{RunMode: config.RunModeStandard}
	keys := service.NewAPIKeyService(f.keys, f.users, desktopGroups{keys: f.keys}, desktopSubscriptions{}, nil, nil, cfg)
	users := service.NewUserService(f.users, nil, nil, nil)
	usage := service.NewUsageService(logs, f.users, nil, nil)
	h := handler.NewGatewayHandler(nil, nil, nil, nil, users, nil, nil, usage, keys, nil, nil, nil, nil, cfg, nil)
	r := gin.New()
	RegisterGatewayRoutes(r, &handler.Handlers{Gateway: h, OpenAIGateway: &handler.OpenAIGatewayHandler{}}, middleware.ProvideAPIKeyAuthMiddleware(keys, nil, cfg, f.client), keys, nil, nil, nil, nil, cfg, f.client)
	return r
}

const lookupBody = `{"client_request_ids":[" 00000001 ","00000002","00000003","00000001"]}`

func lookupCall(t *testing.T, r *gin.Engine, credential, body string, status int) map[string]any {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, middleware.BillingRequestsPath, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if credential != "" {
		req.Header.Set("Authorization", "Bearer "+credential)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, status, w.Code, w.Body.String())
	require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	if credential != "" {
		require.NotContains(t, w.Body.String(), credential)
	}
	for _, field := range []string{"upstream_model", "account_id", "account_rate_multiplier", "channel_id", "model_mapping_chain", "api_key_id", "user_id"} {
		require.NotContains(t, w.Body.String(), field)
	}
	var data map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &data))
	return data
}

func TestBillingRequestsGatewayScope(t *testing.T) {
	f := newDesktopFixture(t)
	_, modelToken := f.issueModel(t, 1)
	_, otherToken := f.issueModel(t, 2)
	logs := &lookupLogs{}
	r := lookupRouter(f, logs)
	for _, cred := range []string{modelToken, f.keys.records[0].Key} {
		data := lookupCall(t, r, cred, lookupBody, 200)
		require.Equal(t, int64(42), logs.user)
		require.Equal(t, int64(1), logs.key)
		require.Equal(t, []string{"client:00000001", "client:00000002", "client:00000003"}, logs.got)
		require.Equal(t, "USD", data["currency"])
		require.Equal(t, []any{"00000002", "00000003"}, data["pending_client_request_ids"])
		items := requireJSONValue[[]any](t, data["items"])
		require.Len(t, items, 1)
		first := requireJSONValue[map[string]any](t, items[0])
		require.Equal(t, "00000001", first["client_request_id"])
		require.Equal(t, "balance", first["billing_type"])
		require.Equal(t, "token", first["billing_mode"])
		require.Equal(t, 0.6, first["total_cost"])
		require.Equal(t, 0.3, first["actual_cost"])
		require.Equal(t, 0.5, first["rate_multiplier"])
		require.Equal(t, 0.1, first["cache_read_cost"])
		require.Equal(t, 0.0, first["cache_creation_cost"])
		require.Equal(t, 12.34, requireJSONValue[map[string]any](t, data["balance"])["remaining"])
		require.Equal(t, "user_balance", requireJSONValue[map[string]any](t, data["balance"])["scope"])
	}
	data := lookupCall(t, r, otherToken, lookupBody, 200)
	require.Equal(t, []any{"00000001", "00000002"}, data["pending_client_request_ids"])
	require.Equal(t, "subscription", requireJSONValue[map[string]any](t, requireJSONValue[[]any](t, data["items"])[0])["billing_type"])
	f.users.user.Balance = 0
	require.Equal(t, 0.0, requireJSONValue[map[string]any](t, lookupCall(t, r, f.keys.records[0].Key, lookupBody, 200)["balance"])["remaining"])
	logs.err = errors.New("hidden")
	lookupCall(t, r, modelToken, lookupBody, 503)
}

func TestBillingRequestsValidation(t *testing.T) {
	f := newDesktopFixture(t)
	logs := &lookupLogs{}
	r := lookupRouter(f, logs)
	lookupCall(t, r, "", lookupBody, 401)
	for _, body := range []string{`{}`, `{"client_request_ids":[]}`, `{"client_request_ids":null}`, `{"client_request_ids":["client:abc12345"]}`,
		`{"client_request_ids":["web_search:abc12345"]}`, `{"client_request_ids":["x?badinput"]}`, `{"client_request_ids":["short"]}`,
		`{"client_request_ids":["00000001"],"user_id":42}`, `{"client_request_ids":["00000001"],"api_key_id":1}`,
		`{"client_request_ids":["00000001"],"prompt":"not a lookup"}`, `{"messages":[{"role":"user","content":"not a lookup"}]}`,
		`{"client_request_ids":["00000001"],"client_request_ids":["00000002"]}`, lookupBody + "{}", lookupBody + strings.Repeat(" ", 16384),
		`{"client_request_ids":[` + strings.Repeat(`"00000001",`, 50) + `"00000001"]}`} {
		lookupCall(t, r, f.keys.records[0].Key, body, 400)
	}
	require.Nil(t, logs.got)
}

func TestBillingRequestsLimitedKey(t *testing.T) {
	f := newDesktopFixture(t)
	key := f.keys.records[0]
	key.Quota = 10
	key.QuotaUsed = 7
	r := lookupRouter(f, &lookupLogs{})
	b := requireJSONValue[map[string]any](t, lookupCall(t, r, key.Key, lookupBody, 200)["balance"])
	require.Equal(t, "key_quota", b["scope"])
	require.Equal(t, 3.0, b["remaining"])
	require.Equal(t, 7.0, b["quota_used"])
	key.QuotaUsed = 12
	b = requireJSONValue[map[string]any](t, lookupCall(t, r, key.Key, lookupBody, 200)["balance"])
	require.Equal(t, 0.0, b["remaining"])
	key.Quota, key.QuotaUsed, key.RateLimit1d = 0, 0, 1
	b = requireJSONValue[map[string]any](t, lookupCall(t, r, key.Key, lookupBody, 200)["balance"])
	require.Equal(t, "key_quota", b["scope"])
	require.Nil(t, b["remaining"])
}

func TestBillingRequestsRateLimit(t *testing.T) {
	f := newDesktopFixture(t)
	r := lookupRouter(f, &lookupLogs{})
	for i := 0; i < 120; i++ {
		lookupCall(t, r, f.keys.records[0].Key, lookupBody, 200)
	}
	lookupCall(t, r, f.keys.records[0].Key, lookupBody, 429)
	lookupCall(t, r, f.keys.records[1].Key, lookupBody, 200)
}

func TestBillingRequestsDesktopTokenBoundaries(t *testing.T) {
	f := newDesktopFixture(t)
	session, token := f.issueModel(t, 1)
	f.gateway(t, token, "GET", middleware.BillingRequestsPath, 401)
	f.gateway(t, token, "POST", middleware.BillingRequestsPath+"/more", 401)
	f.gateway(t, token, "GET", "/v1/usage", 401)
	f.gateway(t, token, "GET", "/v1/sub2api/billing", 401)
	f.call(t, "logout", session, nil, 200)
	f.gateway(t, token, "POST", middleware.BillingRequestsPath, 401)
	_, token = f.issueModel(t, 1)
	f.users.user.PasswordHash = "reset"
	f.gateway(t, token, "POST", middleware.BillingRequestsPath, 401)
	_, token = f.issueModel(t, 1)
	f.cache.FastForward(30 * 24 * time.Hour)
	f.gateway(t, token, "POST", middleware.BillingRequestsPath, 401)
}
