//go:build unit

package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	adminhandler "github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type ticketRouteUsers struct{ scopedRouteUsers }

func (*ticketRouteUsers) GetFirstAdmin(context.Context) (*service.User, error) {
	return &service.User{ID: 9, Email: "admin@openmo.dev", Role: service.RoleAdmin, Status: service.StatusActive, Concurrency: 10}, nil
}

type ticketRouteSettingRepo struct {
	service.SettingRepository
	adminKey string
	values   map[string]string
}

func (r *ticketRouteSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	if key == service.SettingKeyAdminAPIKey {
		if r.adminKey == "" {
			return "", service.ErrSettingNotFound
		}
		return r.adminKey, nil
	}
	if v, ok := r.values[key]; ok {
		return v, nil
	}
	return "", service.ErrSettingNotFound
}

func (r *ticketRouteSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := r.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

func (r *ticketRouteSettingRepo) Set(_ context.Context, key, value string) error {
	if r.values == nil {
		r.values = map[string]string{}
	}
	r.values[key] = value
	return nil
}

func (r *ticketRouteSettingRepo) SetMultiple(_ context.Context, values map[string]string) error {
	if r.values == nil {
		r.values = map[string]string{}
	}
	for k, v := range values {
		r.values[k] = v
	}
	return nil
}

type ticketRouteRepo struct {
	repliedBody string
	closedID    int64
	recalled    [2]int64
}

func (*ticketRouteRepo) List(_ context.Context, _ service.SupportTicketActor, _ string, _ int64, _ int) ([]service.SupportTicket, int64, error) {
	return []service.SupportTicket{{ID: 11, UserID: 2350, Subject: "Balance missing", Status: service.SupportTicketOpen}}, 1, nil
}

func (*ticketRouteRepo) Get(_ context.Context, _ service.SupportTicketActor, id int64) (*service.SupportTicketDetail, error) {
	return &service.SupportTicketDetail{
		Ticket:   service.SupportTicket{ID: id, UserID: 2350, Subject: "Balance missing", Status: service.SupportTicketOpen},
		Messages: []service.SupportTicketMessage{{ID: 33, Role: service.SupportTicketRoleUser, Body: "My balance is gone"}},
	}, nil
}

func (*ticketRouteRepo) Create(_ context.Context, _ int64, _ service.NewSupportTicket) (*service.SupportTicketDetail, error) {
	return nil, nil
}

func (r *ticketRouteRepo) Reply(_ context.Context, _ service.SupportTicketActor, id int64, input service.NewSupportTicketMessage) (*service.SupportTicketDetail, error) {
	r.repliedBody = input.Body
	return &service.SupportTicketDetail{
		Ticket:   service.SupportTicket{ID: id, UserID: 2350, Subject: "Balance missing", Status: service.SupportTicketAnswered},
		Messages: []service.SupportTicketMessage{{ID: 34, Role: service.SupportTicketRoleStaff, Body: input.Body}},
	}, nil
}

func (r *ticketRouteRepo) Close(_ context.Context, _ service.SupportTicketActor, id int64) (*service.SupportTicketDetail, error) {
	r.closedID = id
	return &service.SupportTicketDetail{Ticket: service.SupportTicket{ID: id, UserID: 2350, Status: service.SupportTicketClosed}}, nil
}

func (*ticketRouteRepo) GetAttachment(_ context.Context, _ service.SupportTicketActor, _, attachmentID int64) (*service.SupportTicketImage, error) {
	return &service.SupportTicketImage{
		SupportTicketAttachment: service.SupportTicketAttachment{
			ID:          attachmentID,
			FileName:    "proof.png",
			ContentType: "image/png",
			Size:        3,
		},
		Data: []byte("PNG"),
	}, nil
}

func (*ticketRouteRepo) SaveAssistantReply(_ context.Context, id int64, body string, _ *service.SupportTicketAITriage, _ bool) (*service.SupportTicketDetail, error) {
	return &service.SupportTicketDetail{Ticket: service.SupportTicket{ID: id, Status: service.SupportTicketOpen}, Messages: []service.SupportTicketMessage{{ID: 35, Role: service.SupportTicketRoleAssistant, Body: body}}}, nil
}

func (*ticketRouteRepo) SaveAITriage(_ context.Context, _ int64, _ *service.SupportTicketAITriage) error {
	return nil
}

func (r *ticketRouteRepo) RecallMessage(_ context.Context, ticketID, messageID int64) (*service.SupportTicketDetail, error) {
	r.recalled = [2]int64{ticketID, messageID}
	return &service.SupportTicketDetail{Ticket: service.SupportTicket{ID: ticketID, Status: service.SupportTicketOpen}}, nil
}

func newTicketAdminTestRouter(t *testing.T, settingRepo *ticketRouteSettingRepo, keys *scopedRouteKeys) (*gin.Engine, *service.SettingService, *ticketRouteRepo) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	settings := service.NewSettingService(settingRepo, nil)
	settings.SetScopedAdminKeyRepository(keys)
	users := service.NewUserService(&ticketRouteUsers{}, nil, nil, nil)
	auth := middleware.NewAdminAuthMiddleware(nil, users, settings, nil)

	ticketRepo := &ticketRouteRepo{}
	ticketAI := service.NewSupportTicketAIService(nil, ticketRepo, settingRepo, nil, &config.Config{})
	ticketHandler := handler.NewSupportTicketHandler(ticketRepo, ticketAI, settings)
	accountHandler := adminhandler.NewAccountHandler(&scopedRouteAccounts{t: t}, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)

	r := gin.New()
	RegisterAdminRoutes(
		r.Group("/api/v1"),
		&handler.Handlers{
			Admin:         &handler.AdminHandlers{Account: accountHandler},
			SupportTicket: ticketHandler,
		},
		auth,
		middleware.AuditLogMiddleware(func(c *gin.Context) { c.Next() }),
		middleware.StepUpAuthMiddleware(func(c *gin.Context) { c.AbortWithStatus(http.StatusForbidden) }),
		nil,
		nil,
	)
	return r, settings, ticketRepo
}

func TestAdminSupportTicketsAllowLegacyAndFullAccessAdminAPIKeys(t *testing.T) {
	settingRepo := &ticketRouteSettingRepo{adminKey: "legacy-admin-secret-key", values: map[string]string{}}
	keys := &scopedRouteKeys{}
	r, settings, ticketRepo := newTicketAdminTestRouter(t, settingRepo, keys)

	fullAccessKey, _, err := settings.CreateScopedAdminKey(context.Background(), service.ScopedAdminKeyInput{
		Name:              "ticket-ops-full",
		Enabled:           true,
		ConfirmFullAccess: true,
		Policy:            adminaccess.Policy{FullAccess: true},
	}, 9)
	require.NoError(t, err)

	for _, tc := range []struct {
		name string
		key  string
	}{
		{"legacy global admin api key", "legacy-admin-secret-key"},
		{"scoped full access admin api key", fullAccessKey},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ticketRepo.repliedBody = ""
			ticketRepo.closedID = 0
			ticketRepo.recalled = [2]int64{}

			for _, call := range []struct {
				method   string
				path     string
				body     string
				contains string
			}{
				{http.MethodGet, "/api/v1/admin/support/tickets", "", "Balance missing"},
				{http.MethodGet, "/api/v1/admin/support/tickets/11", "", "My balance is gone"},
				{http.MethodGet, "/api/v1/admin/support/tickets/11/attachments/2", "", "PNG"},
				{http.MethodPost, "/api/v1/admin/support/tickets/11/messages", `{"body":"Balance restored via admin API"}`, "Balance restored via admin API"},
				{http.MethodPost, "/api/v1/admin/support/tickets/11/messages/34/recall", "", `"id":11`},
				{http.MethodPost, "/api/v1/admin/support/tickets/11/close", "", `"status":"closed"`},
				{http.MethodGet, "/api/v1/admin/support/tickets/ai-settings", "", `"provider_mode":"systemone"`},
				{http.MethodGet, "/api/v1/admin/support/tickets/email-settings", "", `"mode":"smart"`},
				{http.MethodPut, "/api/v1/admin/support/tickets/email-settings", `{"mode":"smart","debounce_seconds":180,"cooldown_minutes":45,"notify_on_ai_reply":false,"admin_notify_only_human":true,"skip_if_read":true}`, `"cooldown_minutes":45`},
			} {
				req := httptest.NewRequest(call.method, call.path, strings.NewReader(call.body))
				req.Header.Set("x-api-key", tc.key)
				if call.body != "" {
					req.Header.Set("Content-Type", "application/json")
				}
				w := httptest.NewRecorder()
				r.ServeHTTP(w, req)
				require.Equal(t, http.StatusOK, w.Code, call.method+" "+call.path+": "+w.Body.String())
				require.Contains(t, w.Body.String(), call.contains)
			}

			require.Equal(t, "Balance restored via admin API", ticketRepo.repliedBody)
			require.Equal(t, int64(11), ticketRepo.closedID)
			require.Equal(t, [2]int64{11, 34}, ticketRepo.recalled)
		})
	}
}

func TestScopedAdminSupportTicketsEnforceGranularPermissions(t *testing.T) {
	cases := []struct {
		name      string
		perms     []string
		wantCodes map[string]int
	}{
		{
			name:  "empty policy denies all ticket routes",
			perms: nil,
			wantCodes: map[string]int{
				"GET /api/v1/admin/support/tickets":              http.StatusForbidden,
				"GET /api/v1/admin/support/tickets/11":           http.StatusForbidden,
				"POST /api/v1/admin/support/tickets/11/messages": http.StatusForbidden,
				"POST /api/v1/admin/support/tickets/11/close":    http.StatusForbidden,
				"GET /api/v1/admin/support/tickets/ai-settings":  http.StatusForbidden,
				"PUT /api/v1/admin/support/tickets/ai-settings":  http.StatusForbidden,
			},
		},
		{
			name:  "tickets.read allows reads only",
			perms: []string{"tickets.read"},
			wantCodes: map[string]int{
				"GET /api/v1/admin/support/tickets":                  http.StatusOK,
				"GET /api/v1/admin/support/tickets/11":               http.StatusOK,
				"GET /api/v1/admin/support/tickets/11/attachments/2": http.StatusOK,
				"GET /api/v1/admin/support/tickets/email-settings":   http.StatusOK,
				"PUT /api/v1/admin/support/tickets/email-settings":   http.StatusForbidden,
				"POST /api/v1/admin/support/tickets/11/messages":     http.StatusForbidden,
				"POST /api/v1/admin/support/tickets/11/close":        http.StatusForbidden,
				"GET /api/v1/admin/support/tickets/ai-settings":      http.StatusForbidden,
				"PUT /api/v1/admin/support/tickets/ai-settings":      http.StatusForbidden,
			},
		},
		{
			name:  "tickets.write allows reply/close/recall only",
			perms: []string{"tickets.write"},
			wantCodes: map[string]int{
				"GET /api/v1/admin/support/tickets":                        http.StatusForbidden,
				"GET /api/v1/admin/support/tickets/email-settings":         http.StatusForbidden,
				"PUT /api/v1/admin/support/tickets/email-settings":         http.StatusOK,
				"POST /api/v1/admin/support/tickets/11/messages":           http.StatusOK,
				"POST /api/v1/admin/support/tickets/11/messages/34/recall": http.StatusOK,
				"POST /api/v1/admin/support/tickets/11/close":              http.StatusOK,
				"GET /api/v1/admin/support/tickets/ai-settings":            http.StatusForbidden,
				"PUT /api/v1/admin/support/tickets/ai-settings":            http.StatusForbidden,
			},
		},
		{
			name:  "tickets.ai.read allows reading ai settings only",
			perms: []string{"tickets.ai.read"},
			wantCodes: map[string]int{
				"GET /api/v1/admin/support/tickets":             http.StatusForbidden,
				"GET /api/v1/admin/support/tickets/ai-settings": http.StatusOK,
				"PUT /api/v1/admin/support/tickets/ai-settings": http.StatusForbidden,
			},
		},
		{
			name:  "tickets.ai.write allows updating ai settings only",
			perms: []string{"tickets.ai.write"},
			wantCodes: map[string]int{
				"GET /api/v1/admin/support/tickets":             http.StatusForbidden,
				"GET /api/v1/admin/support/tickets/ai-settings": http.StatusForbidden,
				"PUT /api/v1/admin/support/tickets/ai-settings": http.StatusOK,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			settingRepo := &ticketRouteSettingRepo{values: map[string]string{}}
			keys := &scopedRouteKeys{}
			r, settings, _ := newTicketAdminTestRouter(t, settingRepo, keys)

			scopedKey, _, err := settings.CreateScopedAdminKey(context.Background(), service.ScopedAdminKeyInput{
				Name:    tc.name,
				Enabled: true,
				Policy:  adminaccess.Policy{GlobalPermissions: tc.perms},
			}, 9)
			require.NoError(t, err)

			for endpoint, want := range tc.wantCodes {
				parts := strings.SplitN(endpoint, " ", 2)
				method, path := parts[0], parts[1]
				body := ""
				if method == http.MethodPost && strings.HasSuffix(path, "/messages") {
					body = `{"body":"Support reply"}`
				} else if method == http.MethodPut && strings.HasSuffix(path, "/ai-settings") {
					body = `{"enabled":false,"provider_mode":"systemone","systemone_url":"https://app.vllm-sr.ai/v1/systemone","systemone_model":"vllm-sr/mobius-1","max_auto_replies_per_ticket":2}`
				} else if method == http.MethodPut && strings.HasSuffix(path, "/email-settings") {
					body = `{"mode":"smart","debounce_seconds":120,"cooldown_minutes":30,"notify_on_ai_reply":false,"admin_notify_only_human":false,"skip_if_read":true}`
				}
				req := httptest.NewRequest(method, path, strings.NewReader(body))
				req.Header.Set("x-api-key", scopedKey)
				if body != "" {
					req.Header.Set("Content-Type", "application/json")
				}
				w := httptest.NewRecorder()
				r.ServeHTTP(w, req)
				require.Equal(t, want, w.Code, endpoint+": "+w.Body.String())
			}
		})
	}
}
