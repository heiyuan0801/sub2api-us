package routes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/desktopauth"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func skillHubPost(f *desktopFixture, action string, tokens ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/skillhub/"+action,
		strings.NewReader(`{"account_id":"999","display_name":"other","scope":"other","audience":"other"}`))
	req.Header.Set("Content-Type", "application/json")
	for _, token := range tokens {
		req.Header.Add("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	f.router.ServeHTTP(w, req)
	return w
}

func issueSkillHub(t *testing.T, f *desktopFixture, token string) string {
	t.Helper()
	w := skillHubPost(f, "ticket", token)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	var data map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &data))
	ticket, ok := data["ticket"].(string)
	require.True(t, ok)
	require.Regexp(t, "^omst_[a-zA-Z0-9_-]{43}$", ticket)
	delete(data, "ticket")
	require.Equal(t, map[string]any{
		"account_id": "42", "scope": "skillhub:write", "audience": "https://relay.openmo.dev/skills-hub",
		"expires_in": float64(45),
	}, data)
	require.False(t, strings.Contains(f.cache.Dump(), ticket))
	require.False(t, strings.Contains(f.cache.Dump(), token))
	return ticket
}

func TestOpenMoSkillHubRedeemOnce(t *testing.T) {
	f := newDesktopFixture(t)
	token := f.issue(t)
	ticket := issueSkillHub(t, f, token)
	f.users.user.Username = "Updated Name"
	var results [8]*httptest.ResponseRecorder
	var wg sync.WaitGroup
	for i := range results {
		wg.Go(func() { results[i] = skillHubPost(f, "redeem", ticket) })
	}
	wg.Wait()
	ok := 0
	for _, w := range results {
		require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
		if w.Code == http.StatusOK {
			ok++
			require.JSONEq(t, `{"account_id":"42","display_name":"Updated Name","scope":"skillhub:write","audience":"https://relay.openmo.dev/skills-hub"}`, w.Body.String())
		} else {
			require.Equal(t, http.StatusUnauthorized, w.Code)
		}
	}
	require.Equal(t, 1, ok)
}

func TestOpenMoSkillHubSeparateCredentials(t *testing.T) {
	f := newDesktopFixture(t)
	token := f.issue(t)
	relay := issueRelay(t, f.router, token, "desktop")
	ticket := issueSkillHub(t, f, token)
	for _, action := range []string{"ticket", "redeem"} {
		require.Equal(t, http.StatusUnauthorized, skillHubPost(f, action).Code)
		require.Equal(t, http.StatusUnauthorized, skillHubPost(f, action, token, ticket).Code)
		for _, invalid := range []string{desktopBrowser, "oma_" + relayTestKey, "omk." + relayTestKey, "omst_", relay} {
			require.Equal(t, http.StatusUnauthorized, skillHubPost(f, action, invalid).Code)
		}
		require.Equal(t, http.StatusUnauthorized, relayPost(f.router, action, ticket, "desktop").Code)
	}
	require.Equal(t, http.StatusUnauthorized, skillHubPost(f, "ticket", ticket).Code)
	require.Equal(t, http.StatusUnauthorized, skillHubPost(f, "redeem", token).Code)
	f.call(t, "me", ticket, nil, http.StatusUnauthorized)
	require.Equal(t, http.StatusOK, relayPost(f.router, "redeem", relay, "desktop").Code)
	require.Equal(t, http.StatusOK, skillHubPost(f, "redeem", ticket).Code)
	expired := issueSkillHub(t, f, token)
	f.cache.FastForward(45 * time.Second)
	require.Equal(t, http.StatusUnauthorized, skillHubPost(f, "redeem", expired).Code)
}

func TestOpenMoSkillHubRechecksSessionAndAccount(t *testing.T) {
	for _, change := range []string{"logout", "revoke", "disabled", "version"} {
		t.Run(change, func(t *testing.T) {
			f := newDesktopFixture(t)
			token := f.issue(t)
			ticket := issueSkillHub(t, f, token)
			switch change {
			case "logout":
				f.call(t, "logout", token, nil, http.StatusOK)
			case "revoke":
				f.cache.Del(desktopauth.GenerationKey(f.users.user.ID))
			case "disabled":
				f.users.user.Status = service.StatusDisabled
			case "version":
				f.users.user.TokenVersion++
			}
			require.Equal(t, http.StatusUnauthorized, skillHubPost(f, "redeem", ticket).Code)
			require.Equal(t, http.StatusUnauthorized, skillHubPost(f, "ticket", token).Code)
			f.users.user.Status = service.StatusActive
			require.Equal(t, http.StatusUnauthorized, skillHubPost(f, "redeem", ticket).Code)
		})
	}
}

func TestOpenMoSkillHubTicketQuotaSharesSessionLimitAcrossDevices(t *testing.T) {
	f := newDesktopFixture(t)
	first, second := f.issue(t), f.issue(t)
	for range 12 {
		issueSkillHub(t, f, first)
	}
	blocked := skillHubPost(f, "ticket", second)
	require.Equal(t, http.StatusTooManyRequests, blocked.Code)
	require.Equal(t, "60", blocked.Header().Get("Retry-After"))
	f.cache.FastForward(time.Minute)
	issueSkillHub(t, f, second)
}

func TestOpenMoSkillHubWithholdsSensitiveNames(t *testing.T) {
	f := newDesktopFixture(t)
	token := f.issue(t)
	for _, name := range []string{"", f.users.user.Email, "other@example.test", "X\u202eY", strings.Repeat("名", 65), "+1 555 010 1234", "用户１２３４５６７"} {
		f.users.user.Username = name
		ticket := issueSkillHub(t, f, token)
		w := skillHubPost(f, "redeem", ticket)
		require.Equal(t, http.StatusOK, w.Code)
		require.JSONEq(t, `{"account_id":"42","display_name":"","scope":"skillhub:write","audience":"https://relay.openmo.dev/skills-hub"}`, w.Body.String())
	}
}
