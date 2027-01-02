//go:build unit

package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type stubSupportTicketRepo struct {
	lastActor   service.SupportTicketActor
	lastReply   service.NewSupportTicketMessage
	lastCloseID int64
	lastRecall  [2]int64
}

func (s *stubSupportTicketRepo) List(_ context.Context, actor service.SupportTicketActor, _ string, _ int64, _ int) ([]service.SupportTicket, int64, error) {
	s.lastActor = actor
	return []service.SupportTicket{{ID: 11, UserID: 2350, Subject: "Balance issue", Status: service.SupportTicketOpen}}, 1, nil
}

func (s *stubSupportTicketRepo) Get(_ context.Context, actor service.SupportTicketActor, id int64) (*service.SupportTicketDetail, error) {
	s.lastActor = actor
	return &service.SupportTicketDetail{
		Ticket:   service.SupportTicket{ID: id, UserID: 2350, Subject: "Balance issue", Status: service.SupportTicketOpen},
		Messages: []service.SupportTicketMessage{{ID: 33, Role: service.SupportTicketRoleUser, Body: "Hello", CreatedAt: time.Now().UTC()}},
	}, nil
}

func (s *stubSupportTicketRepo) Create(_ context.Context, userID int64, input service.NewSupportTicket) (*service.SupportTicketDetail, error) {
	return &service.SupportTicketDetail{Ticket: service.SupportTicket{ID: 12, UserID: userID, Subject: input.Subject}}, nil
}

func (s *stubSupportTicketRepo) Reply(_ context.Context, actor service.SupportTicketActor, id int64, input service.NewSupportTicketMessage) (*service.SupportTicketDetail, error) {
	s.lastActor = actor
	s.lastReply = input
	return &service.SupportTicketDetail{
		Ticket: service.SupportTicket{ID: id, UserID: 2350, Subject: "Balance issue", Status: service.SupportTicketAnswered},
		Messages: []service.SupportTicketMessage{
			{ID: 33, Role: service.SupportTicketRoleUser, Body: "Hello"},
			{ID: 34, Role: service.SupportTicketRoleStaff, Body: input.Body},
		},
	}, nil
}

func (s *stubSupportTicketRepo) Close(_ context.Context, actor service.SupportTicketActor, id int64) (*service.SupportTicketDetail, error) {
	s.lastActor = actor
	s.lastCloseID = id
	return &service.SupportTicketDetail{Ticket: service.SupportTicket{ID: id, UserID: 2350, Status: service.SupportTicketClosed}}, nil
}

func (s *stubSupportTicketRepo) GetAttachment(_ context.Context, actor service.SupportTicketActor, _, attachmentID int64) (*service.SupportTicketImage, error) {
	s.lastActor = actor
	return &service.SupportTicketImage{
		SupportTicketAttachment: service.SupportTicketAttachment{
			ID:          attachmentID,
			FileName:    "proof.png",
			ContentType: "image/png",
			Size:        4,
		},
		Data: []byte("PNG!"),
	}, nil
}

func (s *stubSupportTicketRepo) SaveAssistantReply(_ context.Context, id int64, body string, _ *service.SupportTicketAITriage, _ bool) (*service.SupportTicketDetail, error) {
	return &service.SupportTicketDetail{
		Ticket:   service.SupportTicket{ID: id, UserID: 2350, Status: service.SupportTicketOpen},
		Messages: []service.SupportTicketMessage{{ID: 35, Role: service.SupportTicketRoleAssistant, Body: body}},
	}, nil
}

func (s *stubSupportTicketRepo) SaveAITriage(_ context.Context, _ int64, _ *service.SupportTicketAITriage) error {
	return nil
}

func (s *stubSupportTicketRepo) RecallMessage(_ context.Context, ticketID, messageID int64) (*service.SupportTicketDetail, error) {
	s.lastRecall = [2]int64{ticketID, messageID}
	return &service.SupportTicketDetail{Ticket: service.SupportTicket{ID: ticketID, UserID: 2350, Status: service.SupportTicketOpen}}, nil
}

func TestSupportTicketHandlerStaffAuthMethods(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cases := []struct {
		name       string
		userID     int64
		role       string
		authMethod string
		wantCode   int
	}{
		{name: "jwt admin allowed", userID: 9, role: service.RoleAdmin, authMethod: service.AuditAuthMethodJWT, wantCode: http.StatusOK},
		{name: "admin api key allowed", userID: 9, role: service.RoleAdmin, authMethod: service.AuditAuthMethodAdminAPIKey, wantCode: http.StatusOK},
		{name: "mcp oauth rejected", userID: 9, role: service.RoleAdmin, authMethod: service.AuditAuthMethodMCPOAuth, wantCode: http.StatusForbidden},
		{name: "missing auth method rejected", userID: 9, role: service.RoleAdmin, authMethod: "", wantCode: http.StatusForbidden},
		{name: "non-admin role rejected even with jwt", userID: 9, role: service.RoleUser, authMethod: service.AuditAuthMethodJWT, wantCode: http.StatusForbidden},
		{name: "non-admin role rejected with admin api key", userID: 9, role: service.RoleUser, authMethod: service.AuditAuthMethodAdminAPIKey, wantCode: http.StatusForbidden},
		{name: "missing user rejected", userID: 0, role: service.RoleAdmin, authMethod: service.AuditAuthMethodAdminAPIKey, wantCode: http.StatusUnauthorized},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &stubSupportTicketRepo{}
			h := NewSupportTicketHandler(repo, nil, nil)
			r := gin.New()
			r.Use(func(c *gin.Context) {
				if tc.userID > 0 {
					c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: tc.userID})
				}
				if tc.role != "" {
					c.Set(string(middleware.ContextKeyUserRole), tc.role)
				}
				if tc.authMethod != "" {
					c.Set("auth_method", tc.authMethod)
				}
				c.Next()
			})
			r.GET("/tickets", h.List(true))
			r.POST("/tickets/:id/messages", h.Reply(true))
			r.POST("/tickets/:id/close", h.Close(true))
			r.POST("/tickets/:id/messages/:messageId/recall", h.RecallMessage)

			for _, reqSpec := range []struct {
				method string
				path   string
				body   string
			}{
				{http.MethodGet, "/tickets", ""},
				{http.MethodPost, "/tickets/11/messages", `{"body":"Restored your balance"}`},
				{http.MethodPost, "/tickets/11/close", ""},
				{http.MethodPost, "/tickets/11/messages/34/recall", ""},
			} {
				req := httptest.NewRequest(reqSpec.method, reqSpec.path, strings.NewReader(reqSpec.body))
				if reqSpec.body != "" {
					req.Header.Set("Content-Type", "application/json")
				}
				w := httptest.NewRecorder()
				r.ServeHTTP(w, req)
				require.Equal(t, tc.wantCode, w.Code, reqSpec.method+" "+reqSpec.path+": "+w.Body.String())
			}

			if tc.wantCode == http.StatusOK {
				require.True(t, repo.lastActor.Staff)
				require.Equal(t, tc.userID, repo.lastActor.UserID)
				require.Equal(t, "Restored your balance", repo.lastReply.Body)
				require.Equal(t, int64(11), repo.lastCloseID)
				require.Equal(t, [2]int64{11, 34}, repo.lastRecall)
			}
		})
	}
}
