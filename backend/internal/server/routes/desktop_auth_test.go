package routes

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

const desktopBrowser = "test-browser"

type desktopUsers struct {
	service.UserRepository
	user service.User
}

func (u *desktopUsers) GetByID(_ context.Context, id int64) (*service.User, error) {
	if u.user.ID != id {
		return nil, service.ErrUserNotFound
	}
	copy := u.user
	return &copy, nil
}

func (*desktopUsers) GetUserAvatar(context.Context, int64) (*service.UserAvatar, error) {
	return nil, nil
}

type desktopFixture struct {
	router *gin.Engine
	users  *desktopUsers
	cache  *miniredis.Miniredis
	client *redis.Client
	keys   *desktopKeyRepo
}

func newDesktopFixture(t *testing.T) *desktopFixture {
	t.Helper()
	gin.SetMode(gin.TestMode)
	cache := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: cache.Addr(), MaxRetries: -1})
	t.Cleanup(func() { _ = client.Close() })
	users := &desktopUsers{user: service.User{ID: 42, Email: "demo@example.test", Username: "OpenMo Demo", Role: service.RoleAdmin, Status: service.StatusActive, Balance: 12.34}}
	auth := handler.NewAuthHandler(nil, nil, service.NewUserService(users, nil, nil, nil), nil, nil, nil, nil, nil)
	router := gin.New()
	jwt := func(c *gin.Context) {
		if c.GetHeader("Authorization") != "Bearer "+desktopBrowser {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: users.user.ID})
		c.Next()
	}
	f := &desktopFixture{router: router, users: users, cache: cache, client: client}
	keys := f.stubDesktopGateway()
	RegisterAuthRoutes(router.Group("/api/v1"), &handler.Handlers{Auth: auth, Setting: &handler.SettingHandler{}, APIKey: handler.NewAPIKeyHandler(keys)}, jwt, func(c *gin.Context) { c.Next() }, client, nil, nil)
	return f
}

func newDesktopSecrets(t *testing.T) (string, string) {
	t.Helper()
	var entropy [32]byte
	_, err := rand.Read(entropy[:])
	require.NoError(t, err)
	verifier := base64.RawURLEncoding.EncodeToString(entropy[:])
	hash := sha256.Sum256([]byte(verifier))
	return verifier, base64.RawURLEncoding.EncodeToString(hash[:])
}

func (f *desktopFixture) call(t *testing.T, action, bearer string, body gin.H, status int) map[string]any {
	t.Helper()
	encoded, err := json.Marshal(body)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/desktop/"+action, strings.NewReader(string(encoded)))
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	w := httptest.NewRecorder()
	f.router.ServeHTTP(w, req)
	require.Equal(t, status, w.Code)
	if status != http.StatusOK {
		return nil
	}
	require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	var result struct {
		Code int            `json:"code"`
		Data map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
	require.Zero(t, result.Code)
	return result.Data
}

func (f *desktopFixture) start(t *testing.T) (string, string) {
	t.Helper()
	verifier, challenge := newDesktopSecrets(t)
	data := f.call(t, "start", "", gin.H{"challenge": challenge}, 200)
	require.Equal(t, float64(300), data["expires_in"])
	require.Regexp(t, "^[A-Z2-7]{4}-[A-Z2-7]{4}$", data["user_code"])
	require.Regexp(t, "^[a-zA-Z0-9_-]{43}$", data["request_id"])
	id, ok := data["request_id"].(string)
	require.True(t, ok)
	info := f.call(t, "info", desktopBrowser, gin.H{"request_id": id}, 200)
	require.Equal(t, data["user_code"], info["user_code"])
	require.Equal(t, "pending", info["status"])
	require.Len(t, info, 3)
	return id, verifier
}

func (f *desktopFixture) issue(t *testing.T) string {
	t.Helper()
	id, verifier := f.start(t)
	require.Equal(t, "approved", f.call(t, "decision", desktopBrowser, gin.H{"request_id": id, "approve": true}, 200)["status"])
	data := f.call(t, "exchange", "", gin.H{"request_id": id, "verifier": verifier}, 200)
	require.Equal(t, "approved", data["status"])
	require.Equal(t, float64(30*86400), data["expires_in"])
	require.Equal(t, map[string]any{"id": float64(42), "email": "demo@example.test", "username": "OpenMo Demo", "balance": f.users.user.Balance}, data["user"])
	token, ok := data["token"].(string)
	require.True(t, ok)
	return token
}

func TestDesktopAuthScopedSession(t *testing.T) {
	f := newDesktopFixture(t)
	token := f.issue(t)
	require.Regexp(t, "^omd_[a-zA-Z0-9_-]{43}$", token)
	require.NotContains(t, f.cache.Dump(), token)
	auth := service.NewAuthService(nil, f.users, nil, repository.NewRefreshTokenCache(f.client), &config.Config{}, nil, nil, nil, nil, nil, nil, nil, nil)
	_, err := auth.ValidateToken(token)
	require.Error(t, err)
	_, err = auth.RefreshTokenPair(context.Background(), token)
	require.ErrorIs(t, err, service.ErrRefreshTokenInvalid)
	f.call(t, "info", token, gin.H{}, 401)
	f.call(t, "me", desktopBrowser, nil, 401)
	f.call(t, "me", "", nil, 401)
	f.users.user.Balance = 0
	me := f.call(t, "me", token, nil, 200)
	require.Equal(t, float64(0), me["balance"])
	require.Len(t, me, 4)
	other := f.issue(t)
	f.call(t, "logout", token, nil, 200)
	f.call(t, "me", token, nil, 401)
	f.call(t, "me", other, nil, 200)
	require.NoError(t, auth.RevokeAllUserTokens(context.Background(), f.users.user.ID))
	f.call(t, "me", other, nil, 401)
	token = f.issue(t)
	f.users.user.PasswordHash = "changed"
	f.call(t, "me", token, nil, 401)
	token = f.issue(t)
	f.cache.FastForward(30 * 24 * time.Hour)
	f.call(t, "me", token, nil, 401)
}

func TestDesktopAuthSingleUse(t *testing.T) {
	f := newDesktopFixture(t)
	id, verifier := f.start(t)
	f.call(t, "decision", desktopBrowser, gin.H{"request_id": id, "approve": true}, 200)
	payload, err := json.Marshal(gin.H{"request_id": id, "verifier": verifier})
	require.NoError(t, err)
	const count = 8
	var wg sync.WaitGroup
	results := make([]*httptest.ResponseRecorder, count)
	for i := range count {
		wg.Go(func() {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/desktop/exchange", strings.NewReader(string(payload)))
			req.Header.Set("Content-Type", "application/json")
			results[i] = httptest.NewRecorder()
			f.router.ServeHTTP(results[i], req)
		})
	}
	wg.Wait()
	issued := 0
	for _, result := range results {
		require.Equal(t, 200, result.Code)
		if strings.Contains(result.Body.String(), `"token":`) {
			issued++
		} else {
			require.Contains(t, result.Body.String(), `"expired"`)
		}
	}
	require.Equal(t, 1, issued)
}

func TestDesktopAuthBrowserApprovalAndProof(t *testing.T) {
	f := newDesktopFixture(t)
	id, verifier := f.start(t)
	proof := gin.H{"request_id": id, "verifier": verifier}
	f.call(t, "decision", "", gin.H{"request_id": id, "approve": true}, 401)
	f.call(t, "info", "", gin.H{"request_id": id}, 401)
	f.call(t, "decision", desktopBrowser, gin.H{"request_id": id}, 400)
	f.call(t, "decision", desktopBrowser, gin.H{"request_id": id, "approve": "false"}, 400)
	require.Equal(t, map[string]any{"status": "pending"}, f.call(t, "exchange", "", proof, 200))
	decision := gin.H{"request_id": id, "approve": true, "user_id": 909}
	require.Equal(t, "approved", f.call(t, "decision", desktopBrowser, decision, 200)["status"])
	decision["approve"] = false
	require.Equal(t, "expired", f.call(t, "decision", desktopBrowser, decision, 200)["status"])
	wrong, _ := newDesktopSecrets(t)
	f.call(t, "exchange", "", gin.H{"request_id": id, "verifier": wrong}, 401)
	result := f.call(t, "exchange", "", proof, 200)
	require.Equal(t, "approved", result["status"])
	user, ok := result["user"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, float64(f.users.user.ID), user["id"])
	require.Equal(t, map[string]any{"status": "expired"}, f.call(t, "exchange", "", proof, 200))
}

func TestDesktopAuthDenialAndExpiry(t *testing.T) {
	f := newDesktopFixture(t)
	id, verifier := f.start(t)
	input := gin.H{"request_id": id, "approve": false}
	require.Equal(t, "denied", f.call(t, "decision", desktopBrowser, input, 200)["status"])
	input["approve"] = true
	require.Equal(t, "expired", f.call(t, "decision", desktopBrowser, input, 200)["status"])
	require.Equal(t, map[string]any{"status": "denied"}, f.call(t, "exchange", "", gin.H{"request_id": id, "verifier": verifier}, 200))
	id, verifier = f.start(t)
	f.cache.FastForward(299 * time.Second)
	require.Equal(t, "approved", f.call(t, "decision", desktopBrowser, gin.H{"request_id": id, "approve": true}, 200)["status"])
	info := f.call(t, "info", desktopBrowser, gin.H{"request_id": id}, 200)
	require.Equal(t, float64(1), info["expires_in"])
	f.cache.FastForward(time.Second)
	require.Equal(t, map[string]any{"status": "expired"}, f.call(t, "exchange", "", gin.H{"request_id": id, "verifier": verifier}, 200))
	require.Equal(t, "expired", f.call(t, "info", desktopBrowser, gin.H{"request_id": id}, 200)["status"])
}

func TestDesktopAuthAccountChanges(t *testing.T) {
	f := newDesktopFixture(t)
	id, verifier := f.start(t)
	f.call(t, "decision", desktopBrowser, gin.H{"request_id": id, "approve": true}, 200)
	f.users.user.PasswordHash = "new"
	f.call(t, "exchange", "", gin.H{"request_id": id, "verifier": verifier}, 401)
	token := f.issue(t)
	f.users.user.Status = "disabled"
	f.call(t, "me", token, nil, 401)
	f.users.user.Status = service.StatusActive
	f.call(t, "me", token, nil, 401)
	id, verifier = f.start(t)
	f.call(t, "decision", desktopBrowser, gin.H{"request_id": id, "approve": true}, 200)
	require.NoError(t, repository.NewRefreshTokenCache(f.client).DeleteUserRefreshTokens(context.Background(), f.users.user.ID))
	require.Equal(t, map[string]any{"status": "expired"}, f.call(t, "exchange", "", gin.H{"request_id": id, "verifier": verifier}, 200))
}

func TestDesktopAuthValidationAndLimits(t *testing.T) {
	f := newDesktopFixture(t)
	for _, challenge := range []string{"", "short", strings.Repeat(" ", 43), strings.Repeat("a", 42) + "\n", strings.Repeat("Z", 4096)} {
		f.call(t, "start", "", gin.H{"challenge": challenge}, 400)
	}
	f.call(t, "info", desktopBrowser, gin.H{"request_id": "bogus"}, 400)
	f.call(t, "exchange", "", gin.H{"request_id": "bogus", "verifier": "bogus"}, 400)
	f.call(t, "logout", "", nil, 401)
	_, challenge := newDesktopSecrets(t)
	for range 15 {
		f.call(t, "start", "", gin.H{"challenge": challenge}, 200)
	}
	f.call(t, "start", "", gin.H{"challenge": challenge}, 429)
}
