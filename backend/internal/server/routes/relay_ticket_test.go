package routes

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/mobileauth"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

const relayTestKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAE"

func relayPost(router *gin.Engine, action, token, device string) *httptest.ResponseRecorder {
	body, _ := json.Marshal(gin.H{"device_id": device, "public_key": relayTestKey, "account_id": "123456"})
	req := httptest.NewRequest("POST", "/api/v1/relay/"+action, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func issueRelay(t *testing.T, r *gin.Engine, token, device string) string {
	t.Helper()
	w := relayPost(r, "ticket", token, device)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	var result struct {
		Ticket  string `json:"ticket"`
		Account string `json:"account_id"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
	require.Equal(t, "42", result.Account)
	require.True(t, strings.HasPrefix(result.Ticket, "omrt_"))
	require.NotContains(t, w.Body.String(), token)
	return result.Ticket
}

func TestOpenMoRelayDesktop(t *testing.T) {
	f := newDesktopFixture(t)
	token := f.issue(t)
	require.Equal(t, 401, relayPost(f.router, "ticket", "", "desktop").Code)
	require.Equal(t, 400, relayPost(f.router, "ticket", token, "../escape").Code)
	ticket := issueRelay(t, f.router, token, "desktop")
	require.Equal(t, 401, relayPost(f.router, "redeem", token, "desktop").Code)
	require.Equal(t, 401, relayPost(f.router, "ticket", ticket, "desktop").Code)
	var replies [2]*httptest.ResponseRecorder
	var wg sync.WaitGroup
	for i := range replies {
		wg.Add(1)
		go func() { defer wg.Done(); replies[i] = relayPost(f.router, "redeem", ticket, "other") }()
	}
	wg.Wait()
	require.ElementsMatch(t, []int{200, 401}, []int{replies[0].Code, replies[1].Code})
	for _, r := range replies {
		if r.Code == 200 {
			require.Equal(t, "no-store", r.Header().Get("Cache-Control"))
			require.JSONEq(t, `{"account_id":"42","device_id":"desktop","public_key":"`+relayTestKey+`","audience":"https://relay.openmo.dev"}`, r.Body.String())
		}
	}
	expired := issueRelay(t, f.router, token, "desktop")
	f.cache.FastForward(46 * time.Second)
	require.Equal(t, 401, relayPost(f.router, "redeem", expired, "desktop").Code)
	revoked := issueRelay(t, f.router, token, "desktop")
	f.call(t, "logout", token, gin.H{}, 200)
	require.Equal(t, 401, relayPost(f.router, "redeem", revoked, "desktop").Code)
}

func TestOpenMoRelayMobile(t *testing.T) {
	f := newMobileFixture(t)
	auth := handler.NewAuthHandler(nil, nil, service.NewUserService(f.users, nil, nil, nil), nil, nil, nil, nil, nil)
	pass := func(c *gin.Context) { c.Next() }
	RegisterAuthRoutes(f.router.Group("/api/v1"), &handler.Handlers{Auth: auth, Setting: &handler.SettingHandler{}}, pass, pass, f.client, nil, nil)
	login := func(scope string) string {
		code, verifier := f.issueCode(t, mobileauth.ClientAndroid, scope, "test-state")
		w, b := f.postForm(t, "/oauth/token", url.Values{"grant_type": {"authorization_code"}, "client_id": {mobileauth.ClientAndroid}, "code": {code}, "code_verifier": {verifier}, "redirect_uri": {mobileauth.RedirectURI}, "device_id": {"phone"}})
		require.Equal(t, 200, w.Code)
		return requireJSONValue[string](t, b["access_token"])
	}
	require.Equal(t, 403, relayPost(f.router, "ticket", login("profile offline_access"), "phone").Code)
	token := login("profile offline_access devices")
	require.Equal(t, 403, relayPost(f.router, "ticket", token, "different-phone").Code)
	ticket := issueRelay(t, f.router, token, "phone")
	require.Equal(t, 200, relayPost(f.router, "redeem", ticket, "").Code)
	revoked := issueRelay(t, f.router, token, "phone")
	f.users.user.TokenVersion++
	require.Equal(t, 401, relayPost(f.router, "redeem", revoked, "").Code)
}
