package routes

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/mobileauth"
	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

const mobileBrowserJWT = "mobile-test-browser-jwt"

type mobileFixture struct {
	router *gin.Engine
	users  *desktopUsers
	cache  *miniredis.Miniredis
	client *redis.Client
}

func newMobileFixture(t *testing.T) *mobileFixture {
	return newMobileFixtureWithUsage(t, nil, nil)
}

func newMobileFixtureWithUsage(t *testing.T, cfg *config.Config, usage *service.UsageService) *mobileFixture {
	t.Helper()
	gin.SetMode(gin.TestMode)
	cache := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: cache.Addr(), MaxRetries: -1})
	t.Cleanup(func() { _ = client.Close() })

	users := &desktopUsers{
		user: service.User{
			ID:           42,
			Email:        "mobile@openmo.dev",
			Username:     "OpenMo Mobile User",
			Role:         service.RoleUser,
			Status:       service.StatusActive,
			Balance:      18.75,
			TokenVersion: 1,
		},
	}
	auth := handler.NewAuthHandler(cfg, nil, service.NewUserService(users, nil, nil, nil), nil, nil, nil, nil, nil)
	router := gin.New()
	jwt := func(c *gin.Context) {
		if c.GetHeader("Authorization") != "Bearer "+mobileBrowserJWT {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: users.user.ID})
		c.Next()
	}
	RegisterMobileAuthRoutes(
		router,
		router.Group("/api/v1"),
		&handler.Handlers{Auth: auth, Setting: &handler.SettingHandler{}, Usage: handler.NewUsageHandler(usage, nil, nil, nil, nil)},
		jwt,
		func(c *gin.Context) { c.Next() },
		client,
		nil,
		nil,
	)
	return &mobileFixture{router: router, users: users, cache: cache, client: client}
}

func newPKCE(t *testing.T) (string, string) {
	t.Helper()
	var b [32]byte
	_, err := rand.Read(b[:])
	require.NoError(t, err)
	verifier := base64.RawURLEncoding.EncodeToString(b[:])
	sum := sha256.Sum256([]byte(verifier))
	return verifier, base64.RawURLEncoding.EncodeToString(sum[:])
}

func (f *mobileFixture) decide(t *testing.T, body gin.H, bearer string, wantStatus int) map[string]any {
	t.Helper()
	encoded, err := json.Marshal(body)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/mobile/oauth/decision", strings.NewReader(string(encoded)))
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	w := httptest.NewRecorder()
	f.router.ServeHTTP(w, req)
	require.Equal(t, wantStatus, w.Code, w.Body.String())
	if wantStatus != http.StatusOK {
		return nil
	}
	var envelope struct {
		Code int            `json:"code"`
		Data map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &envelope))
	require.Zero(t, envelope.Code)
	return envelope.Data
}

func (f *mobileFixture) postForm(t *testing.T, path string, values url.Values) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(values.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	f.router.ServeHTTP(w, req)
	var body map[string]any
	if w.Body.Len() > 0 {
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	}
	return w, body
}

func (f *mobileFixture) getWithBearer(t *testing.T, path, token string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	f.router.ServeHTTP(w, req)
	var body map[string]any
	if w.Body.Len() > 0 {
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	}
	return w, body
}

func (f *mobileFixture) issueCode(t *testing.T, clientID, scope, state string) (string, string) {
	t.Helper()
	verifier, challenge := newPKCE(t)
	data := f.decide(t, gin.H{
		"response_type":         "code",
		"client_id":             clientID,
		"redirect_uri":          mobileauth.RedirectURI,
		"state":                 state,
		"code_challenge":        challenge,
		"code_challenge_method": "S256",
		"scope":                 scope,
		"approve":               true,
	}, mobileBrowserJWT, http.StatusOK)
	require.Equal(t, "approved", data["status"])
	redirectURL, ok := data["redirect_url"].(string)
	require.True(t, ok)
	parsed, err := url.Parse(redirectURL)
	require.NoError(t, err)
	require.Equal(t, "openmo", parsed.Scheme)
	require.Equal(t, "auth", parsed.Host)
	require.Equal(t, state, parsed.Query().Get("state"))
	code := parsed.Query().Get("code")
	require.True(t, strings.HasPrefix(code, mobileauth.CodePrefix))
	return code, verifier
}

func TestMobileOAuthFullLifecycleAndSecurity(t *testing.T) {
	f := newMobileFixture(t)

	code, verifier := f.issueCode(t, mobileauth.ClientIOS, "profile offline_access devices billing:read", "state-123")

	// Cross-client exchange must fail and consume the single-use code.
	wBadClient, bodyBadClient := f.postForm(t, "/oauth/token", url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {mobileauth.ClientAndroid},
		"code":          {code},
		"code_verifier": {verifier},
		"redirect_uri":  {mobileauth.RedirectURI},
		"device_id":     {"dev-ios-1"},
	})
	require.Equal(t, http.StatusBadRequest, wBadClient.Code)
	require.Equal(t, "invalid_grant", bodyBadClient["error"])

	// Replaying the consumed code even with the right client must fail.
	wReplayCode, bodyReplayCode := f.postForm(t, "/oauth/token", url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {mobileauth.ClientIOS},
		"code":          {code},
		"code_verifier": {verifier},
		"redirect_uri":  {mobileauth.RedirectURI},
		"device_id":     {"dev-ios-1"},
	})
	require.Equal(t, http.StatusBadRequest, wReplayCode.Code)
	require.Equal(t, "invalid_grant", bodyReplayCode["error"])

	// Fresh code -> valid exchange.
	code2, verifier2 := f.issueCode(t, mobileauth.ClientIOS, "profile offline_access devices billing:read", "state-456")
	wToken, tokenBody := f.postForm(t, "/oauth/token", url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {mobileauth.ClientIOS},
		"code":          {code2},
		"code_verifier": {verifier2},
		"redirect_uri":  {mobileauth.RedirectURI},
		"device_id":     {"dev-ios-1"},
	})
	require.Equal(t, http.StatusOK, wToken.Code)
	require.Equal(t, "no-store", wToken.Header().Get("Cache-Control"))
	require.Equal(t, "Bearer", tokenBody["token_type"])
	require.Equal(t, float64(900), tokenBody["expires_in"])
	require.Equal(t, float64(2592000), tokenBody["refresh_expires_in"])
	access1, _ := tokenBody["access_token"].(string)
	refresh1, _ := tokenBody["refresh_token"].(string)
	sessionID1, _ := tokenBody["session_id"].(string)
	require.True(t, strings.HasPrefix(access1, mobileauth.AccessPrefix))
	require.True(t, strings.HasPrefix(refresh1, mobileauth.RefreshPrefix))
	require.NotEmpty(t, sessionID1)

	userObj, ok := tokenBody["user"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "42", userObj["id"])
	require.Equal(t, "42", userObj["sub"])
	require.Equal(t, "active", userObj["account_status"])
	require.Equal(t, "mobile@openmo.dev", userObj["email"])
	require.Equal(t, "OpenMo Mobile User", userObj["username"])

	// GET /api/v1/mobile/me and /api/v1/mobile/billing/summary succeed with access1.
	wMe, meBody := f.getWithBearer(t, "/api/v1/mobile/me", access1)
	require.Equal(t, http.StatusOK, wMe.Code)
	meUser := requireJSONValue[map[string]any](t, meBody["user"])
	require.Equal(t, "42", meUser["id"])
	require.Equal(t, "42", meUser["sub"])

	wBill, billBody := f.getWithBearer(t, "/api/v1/mobile/billing/summary", access1)
	require.Equal(t, http.StatusOK, wBill.Code)
	require.Equal(t, 18.75, billBody["balance"])
	require.Equal(t, "USD", billBody["currency"])

	// Refresh rotation returns distinct tokens in the same family and invalidates access1.
	wRef, refBody := f.postForm(t, "/oauth/token", url.Values{
		"grant_type":    {"refresh_token"},
		"client_id":     {mobileauth.ClientIOS},
		"refresh_token": {refresh1},
		"device_id":     {"dev-ios-1"},
	})
	require.Equal(t, http.StatusOK, wRef.Code)
	access2 := requireJSONValue[string](t, refBody["access_token"])
	refresh2 := requireJSONValue[string](t, refBody["refresh_token"])
	require.NotEqual(t, access1, access2)
	require.NotEqual(t, refresh1, refresh2)
	require.Equal(t, sessionID1, refBody["session_id"])

	wOldMe, _ := f.getWithBearer(t, "/api/v1/mobile/me", access1)
	require.Equal(t, http.StatusUnauthorized, wOldMe.Code)
	wNewMe, _ := f.getWithBearer(t, "/api/v1/mobile/me", access2)
	require.Equal(t, http.StatusOK, wNewMe.Code)

	// Replaying refresh1 must revoke the entire session family, invalidating refresh2 and access2.
	wReplayRef, replayRefBody := f.postForm(t, "/oauth/token", url.Values{
		"grant_type":    {"refresh_token"},
		"client_id":     {mobileauth.ClientIOS},
		"refresh_token": {refresh1},
		"device_id":     {"dev-ios-1"},
	})
	require.Equal(t, http.StatusBadRequest, wReplayRef.Code)
	require.Equal(t, "invalid_grant", replayRefBody["error"])

	wAfterReplayMe, _ := f.getWithBearer(t, "/api/v1/mobile/me", access2)
	require.Equal(t, http.StatusUnauthorized, wAfterReplayMe.Code)

	wAfterReplayRef, _ := f.postForm(t, "/oauth/token", url.Values{
		"grant_type":    {"refresh_token"},
		"client_id":     {mobileauth.ClientIOS},
		"refresh_token": {refresh2},
		"device_id":     {"dev-ios-1"},
	})
	require.Equal(t, http.StatusBadRequest, wAfterReplayRef.Code)
}

func TestMobileOAuthDenyWrongVerifierScopeAndRevokeIsolation(t *testing.T) {
	f := newMobileFixture(t)

	// Deny returns access_denied with intact state.
	_, challenge := newPKCE(t)
	denied := f.decide(t, gin.H{
		"response_type":         "code",
		"client_id":             mobileauth.ClientAndroid,
		"redirect_uri":          mobileauth.RedirectURI,
		"state":                 "deny-state",
		"code_challenge":        challenge,
		"code_challenge_method": "S256",
		"scope":                 "profile",
		"approve":               false,
	}, mobileBrowserJWT, http.StatusOK)
	require.Equal(t, "denied", denied["status"])
	require.Equal(t, "openmo://auth?error=access_denied&state=deny-state", denied["redirect_url"])

	// Invalid redirect URI must fail with 400.
	f.decide(t, gin.H{
		"response_type":         "code",
		"client_id":             mobileauth.ClientAndroid,
		"redirect_uri":          "https://evil.invalid/cb",
		"state":                 "s1",
		"code_challenge":        challenge,
		"code_challenge_method": "S256",
		"approve":               true,
	}, mobileBrowserJWT, http.StatusBadRequest)

	// Wrong verifier fails with invalid_grant.
	codeBadV, _ := f.issueCode(t, mobileauth.ClientAndroid, "profile", "s2")
	wrongV, _ := newPKCE(t)
	wWrongV, bodyWrongV := f.postForm(t, "/oauth/token", url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {mobileauth.ClientAndroid},
		"code":          {codeBadV},
		"code_verifier": {wrongV},
		"redirect_uri":  {mobileauth.RedirectURI},
		"device_id":     {"dev-and-1"},
	})
	require.Equal(t, http.StatusBadRequest, wWrongV.Code)
	require.Equal(t, "invalid_grant", bodyWrongV["error"])

	// Device A (profile only, no billing:read) and Device B (full scope).
	codeA, verA := f.issueCode(t, mobileauth.ClientAndroid, "profile offline_access", "sA")
	_, tokA := f.postForm(t, "/oauth/token", url.Values{
		"grant_type": {"authorization_code"}, "client_id": {mobileauth.ClientAndroid},
		"code": {codeA}, "code_verifier": {verA}, "redirect_uri": {mobileauth.RedirectURI}, "device_id": {"dev-A"},
	})
	codeB, verB := f.issueCode(t, mobileauth.ClientIOS, "profile offline_access devices billing:read", "sB")
	_, tokB := f.postForm(t, "/oauth/token", url.Values{
		"grant_type": {"authorization_code"}, "client_id": {mobileauth.ClientIOS},
		"code": {codeB}, "code_verifier": {verB}, "redirect_uri": {mobileauth.RedirectURI}, "device_id": {"dev-B"},
	})

	// Device A lacks billing:read -> 403.
	wForbidden, _ := f.getWithBearer(t, "/api/v1/mobile/billing/summary", requireJSONValue[string](t, tokA["access_token"]))
	require.Equal(t, http.StatusForbidden, wForbidden.Code)

	// Revoking Device A does not affect Device B, and revoking unknown token still returns 200.
	wRevA, _ := f.postForm(t, "/oauth/revoke", url.Values{
		"client_id": {mobileauth.ClientAndroid}, "token": {requireJSONValue[string](t, tokA["refresh_token"])}, "token_type_hint": {"refresh_token"},
	})
	require.Equal(t, http.StatusOK, wRevA.Code)
	wRevUnknown, _ := f.postForm(t, "/oauth/revoke", url.Values{
		"client_id": {mobileauth.ClientAndroid}, "token": {"omr_nonexistent"},
	})
	require.Equal(t, http.StatusOK, wRevUnknown.Code)

	wAMe, _ := f.getWithBearer(t, "/api/v1/mobile/me", requireJSONValue[string](t, tokA["access_token"]))
	require.Equal(t, http.StatusUnauthorized, wAMe.Code)
	wBMe, _ := f.getWithBearer(t, "/api/v1/mobile/me", requireJSONValue[string](t, tokB["access_token"]))
	require.Equal(t, http.StatusOK, wBMe.Code)

	// Global revoke-all-sessions (DeleteUserRefreshTokens) invalidates Device B immediately.
	cache := repository.NewRefreshTokenCache(f.client)
	require.NoError(t, cache.DeleteUserRefreshTokens(context.Background(), 42))
	wBMeAfter, _ := f.getWithBearer(t, "/api/v1/mobile/me", requireJSONValue[string](t, tokB["access_token"]))
	require.Equal(t, http.StatusUnauthorized, wBMeAfter.Code)
}

func TestMobileOAuthConcurrentDoubleRefreshRevokesFamily(t *testing.T) {
	f := newMobileFixture(t)
	code, verifier := f.issueCode(t, mobileauth.ClientIOS, "profile offline_access", "race")
	wTok, tok := f.postForm(t, "/oauth/token", url.Values{
		"grant_type": {"authorization_code"}, "client_id": {mobileauth.ClientIOS},
		"code": {code}, "code_verifier": {verifier}, "redirect_uri": {mobileauth.RedirectURI}, "device_id": {"dev-race"},
	})
	require.Equal(t, http.StatusOK, wTok.Code)
	refresh := requireJSONValue[string](t, tok["refresh_token"])

	var wg sync.WaitGroup
	results := make([]int, 2)
	accessTokens := make([]string, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			w, body := f.postForm(t, "/oauth/token", url.Values{
				"grant_type": {"refresh_token"}, "client_id": {mobileauth.ClientIOS},
				"refresh_token": {refresh}, "device_id": {"dev-race"},
			})
			results[idx] = w.Code
			if a, ok := body["access_token"].(string); ok {
				accessTokens[idx] = a
			}
		}(i)
	}
	wg.Wait()

	// At least one caller must fail with 400 invalid_grant, and the family must be revoked afterward.
	require.Contains(t, results, http.StatusBadRequest)
	for _, a := range accessTokens {
		if a != "" {
			w, _ := f.getWithBearer(t, "/api/v1/mobile/me", a)
			require.Equal(t, http.StatusUnauthorized, w.Code)
		}
	}
}
