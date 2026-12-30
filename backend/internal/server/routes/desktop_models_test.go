package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/desktopauth"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type desktopKeyRepo struct {
	service.APIKeyRepository
	records []*service.APIKey
}

func (r *desktopKeyRepo) ListByUserID(context.Context, int64, pagination.PaginationParams, service.APIKeyListFilters) ([]service.APIKey, *pagination.PaginationResult, error) {
	var keys []service.APIKey
	for _, key := range r.records {
		keys = append(keys, *key)
	}
	return keys, &pagination.PaginationResult{Pages: 1}, nil
}

func (r *desktopKeyRepo) GetByID(_ context.Context, id int64) (*service.APIKey, error) {
	for _, key := range r.records {
		if key.ID == id {
			copy := *key
			return &copy, nil
		}
	}
	return nil, service.ErrAPIKeyNotFound
}

func (r *desktopKeyRepo) GetByKeyForAuth(_ context.Context, value string) (*service.APIKey, error) {
	for _, key := range r.records {
		if key.Key == value {
			copy := *key
			return &copy, nil
		}
	}
	return nil, service.ErrAPIKeyNotFound
}

func (*desktopKeyRepo) UpdateLastUsed(context.Context, int64, time.Time) error { return nil }

type desktopGroups struct {
	service.GroupRepository
	keys *desktopKeyRepo
}

func (r desktopGroups) ListActive(context.Context) ([]service.Group, error) {
	var groups []service.Group
	for _, key := range r.keys.records {
		if key.Group != nil && key.Group.IsActive() {
			groups = append(groups, *key.Group)
		}
	}
	return groups, nil
}

type desktopSubscriptions struct {
	service.UserSubscriptionRepository
}

func (desktopSubscriptions) ListActiveByUserID(context.Context, int64) ([]service.UserSubscription, error) {
	return nil, nil
}

func (f *desktopFixture) stubDesktopGateway() *service.APIKeyService {
	cfg := &config.Config{RunMode: config.RunModeStandard}
	f.keys = &desktopKeyRepo{}
	for i, platform := range []string{service.PlatformOpenAI, service.PlatformAnthropic} {
		group := &service.Group{ID: int64(i + 10), Name: "Test " + platform, Status: service.StatusActive, Platform: platform, Hydrated: true, SubscriptionType: service.SubscriptionTypeStandard}
		f.keys.records = append(f.keys.records, &service.APIKey{
			ID: int64(i + 1), Name: "Desktop " + platform, Key: "fixture-only-" + platform, Status: service.StatusAPIKeyActive,
			UserID: f.users.user.ID, User: &f.users.user, GroupID: &group.ID, Group: group,
		})
	}
	keys := service.NewAPIKeyService(f.keys, f.users, desktopGroups{keys: f.keys}, desktopSubscriptions{}, nil, nil, cfg)
	auth := middleware.ProvideAPIKeyAuthMiddleware(keys, nil, cfg, f.client)
	routes := f.router.Group("/v1", gin.HandlerFunc(auth), middleware.GroupModelAllowlist())
	routes.Any("/*path", func(c *gin.Context) {
		key, ok := middleware.GetAPIKeyFromContext(c)
		if !ok {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		if (key.Key == "") != (c.GetHeader("Authorization") == "" && c.GetHeader("x-api-key") == "") {
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}
		model := "gpt-5.4"
		if key.Group.Platform == service.PlatformAnthropic {
			model = "claude-sonnet-4-6"
		}
		c.JSON(http.StatusOK, gin.H{"object": "list", "data": []gin.H{{"id": model, "object": "model", "owned_by": "openmo"}}, "key_id": key.ID})
	})
	return keys
}

func (f *desktopFixture) modelRequest(t *testing.T) (string, string, []any) {
	t.Helper()
	verifier, challenge := newDesktopSecrets(t)
	start := f.call(t, "start", "", gin.H{"challenge": challenge, "model_access": true}, 200)
	id, ok := start["request_id"].(string)
	require.True(t, ok)
	info := f.call(t, "info", desktopBrowser, gin.H{"request_id": id}, 200)
	choices, ok := info["model_keys"].([]any)
	require.True(t, ok)
	require.NotContains(t, info, "token")
	return id, verifier, choices
}

func (f *desktopFixture) issueModel(t *testing.T, id int64) (string, string) {
	t.Helper()
	request, verifier, _ := f.modelRequest(t)
	f.call(t, "decision", desktopBrowser, gin.H{"request_id": request, "approve": true, "model_key_id": id}, 200)
	proof := gin.H{"request_id": request, "verifier": verifier}
	data := f.call(t, "exchange", "", proof, 200)
	require.Len(t, data, 5)
	require.Equal(t, map[string]any{"status": "expired"}, f.call(t, "exchange", "", proof, 200))
	session, ok := data["token"].(string)
	require.True(t, ok)
	model, ok := data["model_access"].(map[string]any)
	require.True(t, ok)
	require.Len(t, model, 6)
	require.Equal(t, float64(id), model["id"])
	require.NotContains(t, model, "key")
	token, ok := model["token"].(string)
	require.True(t, ok)
	require.Regexp(t, `^omk\.[A-Za-z0-9_-]{43}$`, token)
	require.NotContains(t, f.cache.Dump(), token)
	require.NotContains(t, f.cache.Dump(), "fixture-only-")
	delete(model, "token")
	require.Equal(t, model, f.call(t, "me", session, nil, 200)["model_access"])
	return session, token
}

func (f *desktopFixture) gateway(t *testing.T, token, method, path string, want int) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(`{"model":"gpt-5.4"}`))
	req.Header.Set("Content-Type", "application/json")
	if strings.Contains(path, "messages") {
		req.Header.Set("X-API-Key", token)
	} else {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	f.router.ServeHTTP(w, req)
	require.Equal(t, want, w.Code, "%s %s", method, path)
	require.NotContains(t, w.Body.String(), "fixture-only-")
	require.NotContains(t, w.Body.String(), token)
}

func TestDesktopAuthExplicitModelApproval(t *testing.T) {
	f := newDesktopFixture(t)
	legacy, _ := f.start(t)
	f.call(t, "decision", desktopBrowser, gin.H{"request_id": legacy, "approve": true, "model_key_id": 1}, 400)
	id, verifier, choices := f.modelRequest(t)
	require.Len(t, choices, 2)
	require.Equal(t, map[string]any{"id": float64(1), "name": "Desktop openai", "platform": "openai", "group_name": "Test openai", "group_id": float64(10)}, choices[0])
	for _, invalid := range []any{0, -1, 7, "1", true} {
		f.call(t, "decision", desktopBrowser, gin.H{"request_id": id, "approve": true, "model_key_id": invalid}, 400)
	}
	f.keys.records[0].Group.ID = 99
	f.call(t, "decision", desktopBrowser, gin.H{"request_id": id, "approve": true, "model_key_id": 1}, 400)
	f.call(t, "decision", desktopBrowser, gin.H{"request_id": id, "approve": true}, 200)
	result := f.call(t, "exchange", "", gin.H{"request_id": id, "verifier": verifier}, 200)
	require.NotContains(t, result, "model_access")
	require.NotContains(t, f.cache.Dump(), "omk.")
}

func TestDesktopAuthGatewayScope(t *testing.T) {
	f := newDesktopFixture(t)
	session, token := f.issueModel(t, 1)
	f.call(t, "me", token, nil, 401)
	f.call(t, "logout", token, nil, 401)
	f.gateway(t, session, "GET", "/v1/models", 401)
	f.gateway(t, token, "GET", "/v1/models", 200)
	for _, path := range []string{"/v1/responses", "/v1/chat/completions", "/v1/responses/compact"} {
		f.gateway(t, token, "POST", path, 200)
	}
	for _, path := range []string{"/v1/messages", "/v1/messages/count_tokens", "/v1/images/generations", "/v1/models", "/v1/responses/other"} {
		f.gateway(t, token, "POST", path, 401)
	}
	for _, path := range []string{"/v1/usage", "/v1/responses", "/v1/sub2api/billing"} {
		f.gateway(t, token, "GET", path, 401)
	}
	_, anthropic := f.issueModel(t, 2)
	f.gateway(t, anthropic, "GET", "/v1/models", 200)
	f.gateway(t, anthropic, "POST", "/v1/responses", 401)
	f.gateway(t, anthropic, "POST", "/v1/messages", 200)
	f.gateway(t, anthropic, "POST", "/v1/messages/count_tokens", 200)
	f.call(t, "logout", session, nil, 200)
	f.gateway(t, token, "GET", "/v1/models", 401)
	f.gateway(t, anthropic, "GET", "/v1/models", 200)
	f.gateway(t, "fixture-only-openai", "GET", "/v1/models", 200)
}

func TestDesktopAuthModelConstraints(t *testing.T) {
	for name, change := range map[string]func(*service.APIKey){
		"disabled":     func(k *service.APIKey) { k.Status = service.StatusAPIKeyDisabled },
		"blockedgroup": func(k *service.APIKey) { k.Group.Status = "disabled" },
		"aggregate":    func(k *service.APIKey) { k.IsAggregate = true },
		"unsupported":  func(k *service.APIKey) { k.Group.Platform = service.PlatformGemini },
		"otheraccount": func(k *service.APIKey) { k.UserID++ },
		"exclusive":    func(k *service.APIKey) { k.Group.IsExclusive = true },
		"quota":        func(k *service.APIKey) { k.Quota = 1; k.QuotaUsed = 1 },
		"expired":      func(k *service.APIKey) { expires := time.Now().Add(-time.Minute); k.ExpiresAt = &expires },
	} {
		t.Run(name, func(t *testing.T) {
			f := newDesktopFixture(t)
			session, token := f.issueModel(t, 1)
			f.keys.records = f.keys.records[:1]
			change(f.keys.records[0])
			_, _, choices := f.modelRequest(t)
			require.Equal(t, []any{}, choices)
			require.NotContains(t, f.call(t, "me", session, nil, 200), "model_access")
			if name == "exclusive" {
				f.gateway(t, token, "GET", "/v1/models", 403)
			} else {
				f.gateway(t, token, "GET", "/v1/models", 401)
			}
		})
	}
}

func TestDesktopAuthModelRevocationAndPolicy(t *testing.T) {
	f := newDesktopFixture(t)
	_, token := f.issueModel(t, 1)
	key := f.keys.records[0]
	key.Group.ModelAllowlist = service.GroupModelAllowlist{Enabled: true, Models: []string{"other"}}
	f.gateway(t, token, "POST", "/v1/responses", 404)
	key.Group.ModelAllowlist = service.GroupModelAllowlist{}
	key.IPWhitelist = []string{"127.0.0.1"}
	f.gateway(t, token, "GET", "/v1/models", 403)
	key.IPWhitelist = nil
	f.users.user.Balance = -1
	f.gateway(t, token, "POST", "/v1/responses", 403)
	f.users.user.Balance = 1
	key.Group.ID = 33
	f.gateway(t, token, "GET", "/v1/models", 401)
	_, token = f.issueModel(t, 1)
	f.users.user.PasswordHash = "reset"
	f.gateway(t, token, "GET", "/v1/models", 401)
	_, token = f.issueModel(t, 1)
	require.NoError(t, f.client.Del(context.Background(), desktopauth.GenerationKey(f.users.user.ID)).Err())
	f.gateway(t, token, "GET", "/v1/models", 401)
	_, token = f.issueModel(t, 1)
	f.cache.FastForward(30 * 24 * time.Hour)
	f.gateway(t, token, "GET", "/v1/models", 401)
}
