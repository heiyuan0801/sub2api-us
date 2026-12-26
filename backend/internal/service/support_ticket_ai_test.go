package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type memSupportTicketAISettingRepo struct {
	mu   sync.RWMutex
	data map[string]string
}

func newMemSupportTicketAISettingRepo() *memSupportTicketAISettingRepo {
	return &memSupportTicketAISettingRepo{data: make(map[string]string)}
}

func (m *memSupportTicketAISettingRepo) Get(_ context.Context, key string) (*Setting, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.data[key]
	if !ok {
		return nil, ErrSettingNotFound
	}
	return &Setting{Key: key, Value: v}, nil
}

func (m *memSupportTicketAISettingRepo) GetValue(_ context.Context, key string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.data[key]
	if !ok {
		return "", ErrSettingNotFound
	}
	return v, nil
}

func (m *memSupportTicketAISettingRepo) Set(_ context.Context, key, value string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key] = value
	return nil
}

func (m *memSupportTicketAISettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := m.data[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

func (m *memSupportTicketAISettingRepo) SetMultiple(_ context.Context, settings map[string]string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, v := range settings {
		m.data[k] = v
	}
	return nil
}

func (m *memSupportTicketAISettingRepo) GetAll(_ context.Context) (map[string]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make(map[string]string, len(m.data))
	for k, v := range m.data {
		out[k] = v
	}
	return out, nil
}

func (m *memSupportTicketAISettingRepo) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, key)
	return nil
}

type stubTicketAIEncryptor struct{}

func (stubTicketAIEncryptor) Encrypt(plaintext string) (string, error) {
	return "enc:" + plaintext, nil
}

func (stubTicketAIEncryptor) Decrypt(ciphertext string) (string, error) {
	return strings.TrimPrefix(ciphertext, "enc:"), nil
}

type stubSupportTicketRepo struct {
	mu               sync.Mutex
	detail           *SupportTicketDetail
	savedReplies     []string
	savedKeepOpen    []bool
	savedTriages     []*SupportTicketAITriage
	saveReplyCounter int
}

func (r *stubSupportTicketRepo) List(context.Context, SupportTicketActor, string, int64, int) ([]SupportTicket, int64, error) {
	return nil, 0, nil
}

func (r *stubSupportTicketRepo) Get(_ context.Context, _ SupportTicketActor, id int64) (*SupportTicketDetail, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.detail == nil || r.detail.Ticket.ID != id {
		return nil, ErrSupportTicketNotFound
	}
	cp := *r.detail
	cp.Messages = append([]SupportTicketMessage(nil), r.detail.Messages...)
	return &cp, nil
}

func (r *stubSupportTicketRepo) Create(context.Context, int64, NewSupportTicket) (*SupportTicketDetail, error) {
	return nil, nil
}

func (r *stubSupportTicketRepo) Reply(context.Context, SupportTicketActor, int64, NewSupportTicketMessage) (*SupportTicketDetail, error) {
	return nil, nil
}

func (r *stubSupportTicketRepo) Close(context.Context, SupportTicketActor, int64) (*SupportTicketDetail, error) {
	return nil, nil
}

func (r *stubSupportTicketRepo) GetAttachment(context.Context, SupportTicketActor, int64, int64) (*SupportTicketImage, error) {
	return nil, ErrTicketImageNotFound
}

func (r *stubSupportTicketRepo) SaveAssistantReply(_ context.Context, id int64, body string, triage *SupportTicketAITriage, keepOpen bool) (*SupportTicketDetail, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.detail == nil || r.detail.Ticket.ID != id {
		return nil, ErrSupportTicketNotFound
	}
	r.saveReplyCounter++
	r.savedReplies = append(r.savedReplies, body)
	r.savedKeepOpen = append(r.savedKeepOpen, keepOpen)
	r.savedTriages = append(r.savedTriages, triage)
	r.detail.Ticket.AITriage = triage
	if keepOpen {
		r.detail.Ticket.Status = SupportTicketOpen
	} else {
		r.detail.Ticket.Status = SupportTicketAnswered
	}
	r.detail.Messages = append(r.detail.Messages, SupportTicketMessage{
		ID:        int64(len(r.detail.Messages) + 1),
		Role:      SupportTicketRoleAssistant,
		Body:      body,
		CreatedAt: time.Now().UTC(),
	})
	cp := *r.detail
	cp.Messages = append([]SupportTicketMessage(nil), r.detail.Messages...)
	return &cp, nil
}

func (r *stubSupportTicketRepo) SaveAITriage(_ context.Context, id int64, triage *SupportTicketAITriage) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.detail == nil || r.detail.Ticket.ID != id {
		return ErrSupportTicketNotFound
	}
	r.savedTriages = append(r.savedTriages, triage)
	r.detail.Ticket.AITriage = triage
	return nil
}

func (r *stubSupportTicketRepo) RecallMessage(_ context.Context, ticketID, messageID int64) (*SupportTicketDetail, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.detail == nil || r.detail.Ticket.ID != ticketID {
		return nil, ErrSupportTicketNotFound
	}
	filtered := make([]SupportTicketMessage, 0, len(r.detail.Messages))
	found := false
	for _, m := range r.detail.Messages {
		if m.ID == messageID && (m.Role == SupportTicketRoleStaff || m.Role == SupportTicketRoleAssistant) {
			found = true
			continue
		}
		filtered = append(filtered, m)
	}
	if !found {
		return nil, ErrSupportTicketMessageNotFound
	}
	r.detail.Messages = filtered
	cp := *r.detail
	cp.Messages = append([]SupportTicketMessage(nil), r.detail.Messages...)
	return &cp, nil
}

func ticketAIStrPtr(s string) *string { return &s }

func TestSupportTicketAISettingsPersistenceAndURLBinding(t *testing.T) {
	settingRepo := newMemSupportTicketAISettingRepo()
	svc := NewSupportTicketAIService(nil, &stubSupportTicketRepo{}, settingRepo, stubTicketAIEncryptor{}, &config.Config{})

	// Reject insecure / internal URLs in production mode.
	_, err := svc.UpdateSettings(context.Background(), SupportTicketAISettingsInput{
		Enabled:        true,
		ProviderMode:   SupportTicketAIModeSystemOne,
		SystemOneURL:   "http://127.0.0.1:8080/v1/systemone",
		SystemOneModel: "vllm-sr/mobius-1",
	})
	require.Error(t, err)

	// Save valid HTTPS config with encrypted secrets.
	saved, err := svc.UpdateSettings(context.Background(), SupportTicketAISettingsInput{
		Enabled:                 true,
		AutoReplyOnCreate:       true,
		AutoReplyOnUserReply:    true,
		KeepOpenOnAIReply:       true,
		MaxAutoRepliesPerTicket: 3,
		ProviderMode:            SupportTicketAIModeHybrid,
		SystemOneURL:            "https://app.vllm-sr.ai/v1/systemone",
		SystemOneModel:          "vllm-sr/mobius-1",
		SystemOneAPIKey:         ticketAIStrPtr("sk-vsr-secret-token-12345"),
		OpenAIBaseURL:           "https://api.openai.com/v1",
		OpenAIModel:             "gpt-4o-mini",
		OpenAIAPIKey:            ticketAIStrPtr("sk-oai-secret-token-67890"),
	})
	require.NoError(t, err)
	require.True(t, saved.HasSystemOneAPIKey)
	require.True(t, saved.HasOpenAIAPIKey)
	require.Equal(t, 3, saved.MaxAutoRepliesPerTicket)

	// Ensure plaintext secret is not persisted in config JSON.
	rawCfg, _ := settingRepo.GetValue(context.Background(), SettingKeySupportTicketAIConfig)
	require.NotContains(t, rawCfg, "sk-vsr-secret-token-12345")
	require.NotContains(t, rawCfg, "sk-oai-secret-token-67890")

	// Updating without passing keys (nil) keeps existing secrets when URLs are unchanged.
	saved2, err := svc.UpdateSettings(context.Background(), SupportTicketAISettingsInput{
		Enabled:                 true,
		AutoReplyOnCreate:       true,
		AutoReplyOnUserReply:    false,
		KeepOpenOnAIReply:       false,
		MaxAutoRepliesPerTicket: 2,
		ProviderMode:            SupportTicketAIModeHybrid,
		SystemOneURL:            "https://app.vllm-sr.ai/v1/systemone",
		SystemOneModel:          "vllm-sr/mobius-1",
		OpenAIBaseURL:           "https://api.openai.com/v1",
		OpenAIModel:             "gpt-4o-mini",
	})
	require.NoError(t, err)
	require.True(t, saved2.HasSystemOneAPIKey)
	require.True(t, saved2.HasOpenAIAPIKey)

	// Changing URL invalidates bound credential rather than leaking secret to new host.
	saved3, err := svc.UpdateSettings(context.Background(), SupportTicketAISettingsInput{
		Enabled:        false,
		ProviderMode:   SupportTicketAIModeOpenAI,
		SystemOneURL:   "https://app.vllm-sr.ai/v1/systemone",
		SystemOneModel: "vllm-sr/mobius-1",
		OpenAIBaseURL:  "https://other-host.example.com/v1",
		OpenAIModel:    "gpt-4o-mini",
	})
	require.NoError(t, err)
	require.False(t, saved3.HasOpenAIAPIKey)

	// Passing empty string explicitly clears secret.
	saved4, err := svc.UpdateSettings(context.Background(), SupportTicketAISettingsInput{
		Enabled:         false,
		ProviderMode:    SupportTicketAIModeSystemOne,
		SystemOneURL:    "https://app.vllm-sr.ai/v1/systemone",
		SystemOneModel:  "vllm-sr/mobius-1",
		SystemOneAPIKey: ticketAIStrPtr(""),
	})
	require.NoError(t, err)
	require.False(t, saved4.HasSystemOneAPIKey)
}

func TestSupportTicketAISystemOneMode(t *testing.T) {
	var callCount int32
	sysServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "Bearer test-sys-key", r.Header.Get("Authorization"))
		var req systemOneRequest
		require.NoError(t, json.NewDecoder(r.Body).Decode(&req))
		require.Equal(t, "vllm-sr/mobius-1", req.Model)
		n := atomic.AddInt32(&callCount, 1)

		w.Header().Set("Content-Type", "application/json")
		if n == 1 {
			require.Contains(t, req.Questions, "category")
			require.Contains(t, req.Questions, "primary_check")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model": "vllm-sr/mobius-1",
				"answers": map[string]any{
					"category":      map[string]any{"type": "choice", "choice": "api_error", "confidence": 0.98},
					"urgency":       map[string]any{"type": "choice", "choice": "high", "confidence": 0.92},
					"language":      map[string]any{"type": "choice", "choice": "zh", "confidence": 0.99},
					"primary_check": map[string]any{"type": "choice", "choice": "error_logs", "confidence": 0.95},
				},
			})
			return
		}
		require.Contains(t, req.State, "LIVE DIAGNOSTIC LOGS")
		require.Contains(t, req.Questions, "root_cause")
		require.Contains(t, req.Questions, "needs_human")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model": "vllm-sr/mobius-1",
			"answers": map[string]any{
				"root_cause":  map[string]any{"type": "choice", "choice": "upstream_outage", "confidence": 0.94},
				"needs_human": map[string]any{"type": "choice", "choice": "yes", "confidence": 0.91},
			},
		})
	}))
	defer sysServer.Close()

	ticketRepo := &stubSupportTicketRepo{
		detail: &SupportTicketDetail{
			Ticket: SupportTicket{
				ID:        101,
				UserID:    42,
				Subject:   "调用一直返回 500 报错",
				RequestID: "req_abc123456789",
				Status:    SupportTicketOpen,
				CreatedAt: time.Now().UTC(),
			},
			Messages: []SupportTicketMessage{
				{ID: 1, Role: SupportTicketRoleUser, Body: "从早上 9 点开始调用一直报 500 错误，请帮忙查一下。", CreatedAt: time.Now().UTC()},
			},
		},
	}
	settingRepo := newMemSupportTicketAISettingRepo()
	svc := NewSupportTicketAIService(nil, ticketRepo, settingRepo, stubTicketAIEncryptor{}, &config.Config{})
	svc.skipURLValidationForTests = true
	svc.SetHTTPClient(sysServer.Client())

	_, err := svc.UpdateSettings(context.Background(), SupportTicketAISettingsInput{
		Enabled:                 true,
		AutoReplyOnCreate:       true,
		KeepOpenOnAIReply:       false,
		MaxAutoRepliesPerTicket: 2,
		ProviderMode:            SupportTicketAIModeSystemOne,
		SystemOneURL:            sysServer.URL,
		SystemOneModel:          "vllm-sr/mobius-1",
		SystemOneAPIKey:         ticketAIStrPtr("test-sys-key"),
	})
	require.NoError(t, err)

	// Draft mode: saves triage, does not insert message.
	draftRes, err := svc.GenerateReply(context.Background(), 101, false)
	require.NoError(t, err)
	require.Equal(t, "draft", draftRes.Mode)
	require.Equal(t, int32(2), atomic.LoadInt32(&callCount))
	require.Equal(t, "api_error", draftRes.Triage.Category)
	require.Equal(t, "upstream_outage", draftRes.Triage.RootCause)
	require.True(t, draftRes.Triage.NeedsHuman)
	require.Contains(t, draftRes.Reply, "自动排查结果")
	require.Contains(t, draftRes.Reply, "上游渠道波动")
	require.Empty(t, ticketRepo.savedReplies)

	// Send mode: saves assistant reply and keeps open because needs_human=true.
	atomic.StoreInt32(&callCount, 0)
	sendRes, err := svc.GenerateReply(context.Background(), 101, true)
	require.NoError(t, err)
	require.Equal(t, "send", sendRes.Mode)
	require.NotNil(t, sendRes.Detail)
	require.Equal(t, SupportTicketOpen, sendRes.Detail.Ticket.Status)
	require.Len(t, ticketRepo.savedReplies, 1)
	require.Equal(t, []bool{true}, ticketRepo.savedKeepOpen)
}

func TestSupportTicketAIOpenAIModeAndHybridFallback(t *testing.T) {
	var oaiFail atomic.Bool
	oaiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/v1/chat/completions", r.URL.Path)
		require.Equal(t, "Bearer test-oai-key", r.Header.Get("Authorization"))
		if oaiFail.Load() {
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte("upstream down"))
			return
		}
		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{
					"message": map[string]string{
						"content": `{"category":"billing","root_cause":"payment_pending_or_failed","urgency":"medium","language":"en","needs_human":true,"summary":"Pending top-up order","reply":"We checked your recent payment orders and flagged this ticket for our billing team."}`,
					},
				},
			},
		})
	}))
	defer oaiServer.Close()

	sysServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req systemOneRequest
		require.NoError(t, json.NewDecoder(r.Body).Decode(&req))
		w.Header().Set("Content-Type", "application/json")
		if _, isPass1 := req.Questions["category"]; isPass1 {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model": "vllm-sr/mobius-1",
				"answers": map[string]any{
					"category":      map[string]any{"type": "choice", "choice": "billing", "confidence": 0.96},
					"urgency":       map[string]any{"type": "choice", "choice": "medium", "confidence": 0.90},
					"language":      map[string]any{"type": "choice", "choice": "en", "confidence": 0.99},
					"primary_check": map[string]any{"type": "choice", "choice": "payments", "confidence": 0.94},
				},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model": "vllm-sr/mobius-1",
			"answers": map[string]any{
				"root_cause":  map[string]any{"type": "choice", "choice": "payment_pending_or_failed", "confidence": 0.93},
				"needs_human": map[string]any{"type": "choice", "choice": "yes", "confidence": 0.91},
			},
		})
	}))
	defer sysServer.Close()

	ticketRepo := &stubSupportTicketRepo{
		detail: &SupportTicketDetail{
			Ticket: SupportTicket{
				ID:        202,
				UserID:    88,
				Subject:   "Top-up not credited yet",
				Status:    SupportTicketOpen,
				CreatedAt: time.Now().UTC(),
			},
			Messages: []SupportTicketMessage{
				{ID: 1, Role: SupportTicketRoleUser, Body: "I paid $20 ten minutes ago and my balance is still $0.", CreatedAt: time.Now().UTC()},
			},
		},
	}
	settingRepo := newMemSupportTicketAISettingRepo()
	svc := NewSupportTicketAIService(nil, ticketRepo, settingRepo, stubTicketAIEncryptor{}, &config.Config{})
	svc.skipURLValidationForTests = true
	svc.SetHTTPClient(oaiServer.Client())

	// 1. OpenAI mode
	_, err := svc.UpdateSettings(context.Background(), SupportTicketAISettingsInput{
		Enabled:       true,
		ProviderMode:  SupportTicketAIModeOpenAI,
		OpenAIBaseURL: oaiServer.URL + "/v1",
		OpenAIModel:   "gpt-4o-mini",
		OpenAIAPIKey:  ticketAIStrPtr("test-oai-key"),
	})
	require.NoError(t, err)

	res, err := svc.GenerateReply(context.Background(), 202, false)
	require.NoError(t, err)
	require.Equal(t, "billing", res.Triage.Category)
	require.Equal(t, "payment_pending_or_failed", res.Triage.RootCause)
	require.True(t, res.Triage.NeedsHuman)
	require.Contains(t, res.Reply, "flagged this ticket for our billing team")

	// 2. Hybrid mode: both healthy
	_, err = svc.UpdateSettings(context.Background(), SupportTicketAISettingsInput{
		Enabled:         true,
		ProviderMode:    SupportTicketAIModeHybrid,
		SystemOneURL:    sysServer.URL,
		SystemOneModel:  "vllm-sr/mobius-1",
		SystemOneAPIKey: ticketAIStrPtr("test-sys-key"),
		OpenAIBaseURL:   oaiServer.URL + "/v1/chat/completions",
		OpenAIModel:     "gpt-4o-mini",
		OpenAIAPIKey:    ticketAIStrPtr("test-oai-key"),
	})
	require.NoError(t, err)

	hybridRes, err := svc.GenerateReply(context.Background(), 202, false)
	require.NoError(t, err)
	require.Equal(t, "vllm-sr/mobius-1 + gpt-4o-mini", hybridRes.Triage.Model)
	require.Contains(t, hybridRes.Reply, "billing team")

	// 3. Hybrid mode fallback when OpenAI fails -> returns deterministic SystemOne diagnostic reply
	oaiFail.Store(true)
	fallbackRes, err := svc.GenerateReply(context.Background(), 202, false)
	require.NoError(t, err)
	require.Contains(t, fallbackRes.Reply, "[Diagnostic Findings]")
	require.Contains(t, fallbackRes.Reply, "payment")

	// 4. TestConnection probe with override
	oaiFail.Store(false)
	testRes, err := svc.TestConnection(context.Background(), &SupportTicketAISettingsInput{
		ProviderMode:    SupportTicketAIModeHybrid,
		SystemOneURL:    sysServer.URL,
		SystemOneModel:  "vllm-sr/mobius-1",
		SystemOneAPIKey: ticketAIStrPtr("test-sys-key"),
		OpenAIBaseURL:   oaiServer.URL + "/v1",
		OpenAIModel:     "gpt-4o-mini",
		OpenAIAPIKey:    ticketAIStrPtr("test-oai-key"),
	})
	require.NoError(t, err)
	require.True(t, testRes.OK)
	require.NotNil(t, testRes.SystemOne)
	require.True(t, testRes.SystemOne.OK)
	require.NotNil(t, testRes.OpenAI)
	require.True(t, testRes.OpenAI.OK)
}

func TestSupportTicketAIAutoReplyGuards(t *testing.T) {
	sysServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req systemOneRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		if _, isPass1 := req.Questions["category"]; isPass1 {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model": "vllm-sr/mobius-1",
				"answers": map[string]any{
					"category":      map[string]any{"type": "choice", "choice": "general", "confidence": 0.9},
					"urgency":       map[string]any{"type": "choice", "choice": "low", "confidence": 0.9},
					"language":      map[string]any{"type": "choice", "choice": "en", "confidence": 0.9},
					"primary_check": map[string]any{"type": "choice", "choice": "all", "confidence": 0.9},
				},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model": "vllm-sr/mobius-1",
			"answers": map[string]any{
				"root_cause":  map[string]any{"type": "choice", "choice": "needs_more_info", "confidence": 0.9},
				"needs_human": map[string]any{"type": "choice", "choice": "no", "confidence": 0.9},
			},
		})
	}))
	defer sysServer.Close()

	ticketRepo := &stubSupportTicketRepo{
		detail: &SupportTicketDetail{
			Ticket: SupportTicket{ID: 303, UserID: 7, Subject: "Help", Status: SupportTicketOpen},
			Messages: []SupportTicketMessage{
				{ID: 1, Role: SupportTicketRoleUser, Body: "Hi", CreatedAt: time.Now().UTC()},
				{ID: 2, Role: SupportTicketRoleStaff, Body: "Human took over", CreatedAt: time.Now().UTC()},
				{ID: 3, Role: SupportTicketRoleUser, Body: "Thanks, one more thing", CreatedAt: time.Now().UTC()},
			},
		},
	}
	settingRepo := newMemSupportTicketAISettingRepo()
	svc := NewSupportTicketAIService(nil, ticketRepo, settingRepo, stubTicketAIEncryptor{}, &config.Config{})
	svc.skipURLValidationForTests = true
	svc.SetHTTPClient(sysServer.Client())

	_, err := svc.UpdateSettings(context.Background(), SupportTicketAISettingsInput{
		Enabled:                 true,
		AutoReplyOnCreate:       true,
		AutoReplyOnUserReply:    true,
		MaxAutoRepliesPerTicket: 1,
		ProviderMode:            SupportTicketAIModeSystemOne,
		SystemOneURL:            sysServer.URL,
		SystemOneModel:          "vllm-sr/mobius-1",
	})
	require.NoError(t, err)

	// Guard 1: human staff already replied -> auto-reply must NOT interrupt.
	require.NoError(t, svc.runAutoReply(context.Background(), 303, false))
	require.Empty(t, ticketRepo.savedReplies)

	// Guard 2: assistant already replied MaxAutoRepliesPerTicket times -> skip.
	ticketRepo.detail.Messages = []SupportTicketMessage{
		{ID: 1, Role: SupportTicketRoleUser, Body: "Hi", CreatedAt: time.Now().UTC()},
		{ID: 2, Role: SupportTicketRoleAssistant, Body: "AI replied once", CreatedAt: time.Now().UTC()},
		{ID: 3, Role: SupportTicketRoleUser, Body: "Follow up", CreatedAt: time.Now().UTC()},
	}
	require.NoError(t, svc.runAutoReply(context.Background(), 303, false))
	require.Empty(t, ticketRepo.savedReplies)

	// Guard 3: fresh user ticket -> auto-reply runs and saves 1 assistant reply.
	ticketRepo.detail.Messages = []SupportTicketMessage{
		{ID: 1, Role: SupportTicketRoleUser, Body: "Need help with API", CreatedAt: time.Now().UTC()},
	}
	require.NoError(t, svc.runAutoReply(context.Background(), 303, true))
	require.Len(t, ticketRepo.savedReplies, 1)
}

func TestSupportTicketAIDiagnosticSanitization(t *testing.T) {
	raw := "upstream https://secret-upstream.internal:8443/v1 failed from 10.20.30.40 using sk-live-1234567890abcdef and adm_sc_abcdef1234567890"
	clean := sanitizeDiagText(raw, 200)
	require.NotContains(t, clean, "secret-upstream.internal")
	require.NotContains(t, clean, "10.20.30.40")
	require.NotContains(t, clean, "sk-live-1234567890abcdef")
	require.NotContains(t, clean, "adm_sc_abcdef1234567890")
	require.Contains(t, clean, "[redacted-url]")
	require.Contains(t, clean, "[redacted-ip]")
	require.Contains(t, clean, "[redacted-key]")

	detail := &SupportTicketDetail{
		Ticket: SupportTicket{Subject: "500 error"},
		Messages: []SupportTicketMessage{
			{Role: SupportTicketRoleUser, Body: "Here is my trace id: req_9a8b7c6d5e4f3210 please inspect"},
		},
	}
	require.Equal(t, "req_9a8b7c6d5e4f3210", extractCandidateRequestID(detail))
}
