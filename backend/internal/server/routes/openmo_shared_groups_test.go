package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/desktopauth"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/mobileauth"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/Wei-Shaw/sub2api/internal/sharedgroups"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func groupRouter(t *testing.T, client *redis.Client, users *desktopUsers) (*gin.Engine, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	h := &handler.Handlers{Auth: handler.NewAuthHandler(nil, nil, service.NewUserService(users, nil, nil, nil), nil, nil, nil, nil, nil), SharedGroups: sharedgroups.New(db)}
	r := gin.New()
	RegisterOpenMoSharedGroups(r.Group("/api/v1"), h, client, nil)
	return r, mock
}

func requestGroup(t *testing.T, r *gin.Engine, method, path, token, body string, status int) *httptest.ResponseRecorder {
	t.Helper()
	base := "/api/v1/openmo/groups"
	if strings.HasPrefix(path, "/group-invites/") {
		base = "/api/v1/openmo"
	}
	req := httptest.NewRequest(method, base+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, status, w.Code, w.Body.String())
	require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	return w
}

func TestSharedGroupDesktopAuthorization(t *testing.T) {
	f := newDesktopFixture(t)
	r, db := groupRouter(t, f.client, f.users)
	for _, token := range []string{"", "omk." + strings.Repeat("A", 43), "omd_" + strings.Repeat("B", 43), "oma_" + strings.Repeat("C", 43), desktopBrowser} {
		requestGroup(t, r, http.MethodGet, "", token, "", 401)
	}
	token := f.issue(t)
	db.ExpectQuery("SELECT g.id,g.name").WithArgs(int64(42)).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	w := requestGroup(t, r, "GET", "", token, "", 200)
	require.JSONEq(t, `{"user_id":"42","groups":[]}`, w.Body.String())
	requestGroup(t, r, "GET", "?user_id=7", token, "", 400)
	requestGroup(t, r, "POST", "", token, `{"name":"Team","owner_user_id":7}`, 400)
	requestGroup(t, r, "POST", "", token, strings.Repeat("a", 17000), 400)
	for _, path := range []string{"/group-invites/preview", "/group-invites/accept"} {
		requestGroup(t, r, "POST", path, token, `{"token":"malformed"}`, 410)
		requestGroup(t, r, "POST", path, "", `{}`, 401)
	}
	group, bot := uuid.NewString(), uuid.NewString()
	path := "/" + group + "/messages"
	requestGroup(t, r, "GET", path+"?limit=101", token, "", 400)
	requestGroup(t, r, "GET", path+"?before_seq=4&after_seq=1", token, "", 400)
	requestGroup(t, r, "POST", path, token, `{"client_msg_id":"msg","sender_user_id":1,"sender_kind":"human","content_text":"x"}`, 400)
	db.ExpectBegin()
	db.ExpectQuery("SELECT id FROM users").WithArgs(int64(42)).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))
	db.ExpectQuery("SELECT owner_user_id,next_seq,revision").WithArgs(group).WillReturnRows(sqlmock.NewRows([]string{"owner", "seq", "revision"}).AddRow(42, 0, 1))
	db.ExpectQuery("SELECT joined_seq").WithArgs(group, int64(42)).WillReturnRows(sqlmock.NewRows([]string{"seq"}).AddRow(0))
	db.ExpectQuery("SELECT EXISTS").WithArgs(group, bot, int64(42)).WillReturnRows(sqlmock.NewRows([]string{"owned"}).AddRow(false))
	db.ExpectRollback()
	requestGroup(t, r, "POST", path, token, `{"client_msg_id":"one","sender_kind":"companion","sender_companion_id":"`+bot+`","content_text":"x"}`, 403)
	require.NoError(t, db.ExpectationsWereMet())
	require.NoError(t, desktopauth.NewStore(f.client).Logout(context.Background(), token))
	requestGroup(t, r, "GET", "", token, "", 401)
}

func TestSharedGroupMobileAuthorization(t *testing.T) {
	f := newMobileFixture(t)
	r, db := groupRouter(t, f.client, f.users)
	login := func(scope string) string {
		code, verifier := f.issueCode(t, mobileauth.ClientIOS, scope, "state-456")
		w, data := f.postForm(t, "/oauth/token", url.Values{
			"grant_type": {"authorization_code"}, "client_id": {mobileauth.ClientIOS}, "code": {code}, "code_verifier": {verifier},
			"redirect_uri": {mobileauth.RedirectURI}, "device_id": {"dev-ios-1"},
		})
		require.Equal(t, 200, w.Code)
		return data["access_token"].(string)
	}
	requestGroup(t, r, "GET", "", login("profile offline_access"), "", 403)
	token := login("profile offline_access devices billing:read")
	db.ExpectQuery("SELECT g.id,g.name").WithArgs(int64(42)).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	requestGroup(t, r, "GET", "", token, "", 200)
	require.NoError(t, db.ExpectationsWereMet())
	f.users.user.Status = "disabled"
	requestGroup(t, r, "GET", "", token, "", 401)
	f.users.user.Status = service.StatusActive
	w, _ := f.postForm(t, "/oauth/revoke", url.Values{"token": {token}, "client_id": {mobileauth.ClientIOS}})
	require.Equal(t, http.StatusOK, w.Code)
	requestGroup(t, r, "GET", "", token, "", 401)
}

func TestSharedGroupLandingDoesNotLoadThirdPartyResources(t *testing.T) {
	r := gin.New()
	r.GET("/g", OpenMoGroupInvitation)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/g", nil))
	require.Equal(t, 200, w.Code)
	require.Equal(t, "no-referrer", w.Header().Get("Referrer-Policy"))
	require.Contains(t, w.Header().Get("Content-Security-Policy"), "default-src 'none'")
	require.NotContains(t, w.Body.String(), "__NONCE__")
	require.NotContains(t, w.Body.String(), "<script src=")
	require.Contains(t, w.Body.String(), "location.hash")
}
