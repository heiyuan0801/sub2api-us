package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type stubBatchGroupAdminService struct {
	service.AdminService
	groups  []service.Group
	updated map[int64]service.GroupI18n
	failID  int64
}

func (s *stubBatchGroupAdminService) GetAllGroups(context.Context) ([]service.Group, error) {
	return s.groups, nil
}

func (s *stubBatchGroupAdminService) UpdateGroup(_ context.Context, id int64, input *service.UpdateGroupInput) (*service.Group, error) {
	if s.failID == id {
		return nil, errors.New("db write error")
	}
	if s.updated == nil {
		s.updated = make(map[int64]service.GroupI18n)
	}
	if input != nil && input.I18n != nil {
		s.updated[id] = *input.I18n
	}
	for i := range s.groups {
		if s.groups[i].ID == id {
			g := s.groups[i]
			if input != nil && input.I18n != nil {
				g.I18n = *input.I18n
			}
			return &g, nil
		}
	}
	return nil, errors.New("not found")
}

type stubGroupTransSettingsRepo struct {
	service.SettingRepository
	values map[string]string
}

func (r *stubGroupTransSettingsRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := r.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func newStubTranslationHTTPClient(handler func(prompt string) (string, int)) *http.Client {
	return &http.Client{
		Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
			raw, _ := io.ReadAll(req.Body)
			var body struct {
				Messages []struct {
					Content string `json:"content"`
				} `json:"messages"`
			}
			_ = json.Unmarshal(raw, &body)
			prompt := ""
			if len(body.Messages) > 0 {
				prompt = body.Messages[0].Content
			}
			content, status := handler(prompt)
			if status == 0 {
				status = http.StatusOK
			}
			respPayload, _ := json.Marshal(map[string]any{
				"choices": []map[string]any{
					{
						"finish_reason": "stop",
						"message":       map[string]string{"content": content},
					},
				},
			})
			return &http.Response{
				StatusCode: status,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(bytes.NewReader(respPayload)),
			}, nil
		}),
	}
}

func TestTranslateMissingGroupsAuthMergeAndPartialFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)

	adminSvc := &stubBatchGroupAdminService{
		groups: []service.Group{
			{
				ID:          1,
				Name:        "Standard",
				Description: "Pro pool",
				I18n: service.GroupI18n{
					"en": {Name: "Standard", Description: "Pro pool"},
					"ja": {Name: "スタンダード", Description: "プロプール"},
				},
			},
			{
				ID:          2,
				Name:        "Turbo",
				Description: "Low latency tier",
				I18n: service.GroupI18n{
					"en": {Name: "Manual Turbo Name", Description: ""},
				},
			},
			{
				ID:          3,
				Name:        "Failing Group",
				Description: "Will fail DB save",
			},
		},
		failID: 3,
	}

	transSvc := service.NewGroupTranslationService(&stubGroupTransSettingsRepo{}, nil, &config.Config{})
	transSvc.SetHTTPClient(newStubTranslationHTTPClient(func(prompt string) (string, int) {
		_, jsonPart, _ := strings.Cut(prompt, "\n\n")
		var in service.GroupTranslationInput
		_ = json.Unmarshal([]byte(jsonPart), &in)
		out := make(service.GroupI18n, len(in.Locales))
		for _, loc := range in.Locales {
			desc := ""
			if in.Description != "" {
				desc = loc + ":" + in.Description
			}
			out[loc] = service.GroupLocaleText{
				Name:        loc + ":" + in.Name,
				Description: desc,
			}
		}
		raw, _ := json.Marshal(out)
		return string(raw), http.StatusOK
	}))

	h := ProvideGroupHandler(adminSvc, nil, nil, &config.Config{}, transSvc)

	r := gin.New()
	r.POST("/api/v1/admin/groups/translate-batch", func(c *gin.Context) {
		if c.GetHeader("X-Test-JWT") == "1" {
			c.Set("auth_method", service.AuditAuthMethodJWT)
		}
		h.TranslateMissingGroups(c)
	})

	// 1. Non-JWT session is rejected with 403
	wForbidden := httptest.NewRecorder()
	r.ServeHTTP(wForbidden, httptest.NewRequest(http.MethodPost, "/api/v1/admin/groups/translate-batch", strings.NewReader(`{}`)))
	require.Equal(t, http.StatusForbidden, wForbidden.Code)

	// 2. Batch translate missing locales with overwrite=false:
	//    - Group 1 already has en & ja name+description -> skipped
	//    - Group 2 has en.Name (manual) but missing en.Description & ja -> translated, preserves manual en.Name!
	//    - Group 3 fails DB write -> recorded in errors without aborting batch!
	reqBatch := httptest.NewRequest(http.MethodPost, "/api/v1/admin/groups/translate-batch", strings.NewReader(`{"locales":["en","ja"],"overwrite":false}`))
	reqBatch.Header.Set("Content-Type", "application/json")
	reqBatch.Header.Set("X-Test-JWT", "1")
	wBatch := httptest.NewRecorder()
	r.ServeHTTP(wBatch, reqBatch)
	require.Equal(t, http.StatusOK, wBatch.Code)

	var resp struct {
		Data groupBatchTranslateResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(wBatch.Body.Bytes(), &resp))
	require.Equal(t, 3, resp.Data.Total)
	require.Equal(t, 1, resp.Data.Translated)
	require.Equal(t, 1, resp.Data.Skipped)
	require.Equal(t, 1, resp.Data.Failed)
	require.Len(t, resp.Data.Errors, 1)
	require.Equal(t, int64(3), resp.Data.Errors[0].GroupID)
	require.Equal(t, "Failing Group", resp.Data.Errors[0].GroupName)

	// Verify Group 2 preserved manual en.Name while filling missing en.Description and ja!
	g2I18n := adminSvc.updated[2]
	require.Equal(t, "Manual Turbo Name", g2I18n["en"].Name)
	require.Equal(t, "en:Low latency tier", g2I18n["en"].Description)
	require.Equal(t, "ja:Turbo", g2I18n["ja"].Name)
	require.Equal(t, "ja:Low latency tier", g2I18n["ja"].Description)

	// 3. overwrite=true with group_ids=[2] overwrites manual en.Name as well
	reqOverwrite := httptest.NewRequest(http.MethodPost, "/api/v1/admin/groups/translate-batch", strings.NewReader(`{"locales":["en"],"overwrite":true,"group_ids":[2]}`))
	reqOverwrite.Header.Set("Content-Type", "application/json")
	reqOverwrite.Header.Set("X-Test-JWT", "1")
	wOverwrite := httptest.NewRecorder()
	r.ServeHTTP(wOverwrite, reqOverwrite)
	require.Equal(t, http.StatusOK, wOverwrite.Code)

	var overwriteResp struct {
		Data groupBatchTranslateResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(wOverwrite.Body.Bytes(), &overwriteResp))
	require.Equal(t, 1, overwriteResp.Data.Total)
	require.Equal(t, 1, overwriteResp.Data.Translated)
	require.Equal(t, "en:Turbo", adminSvc.updated[2]["en"].Name)
}

func TestGroupTranslationHandlersTimeoutReturns504AndBoundedBatch(t *testing.T) {
	gin.SetMode(gin.TestMode)

	origTimeout := syncTranslationHTTPTimeout
	syncTranslationHTTPTimeout = 30 * time.Millisecond
	t.Cleanup(func() { syncTranslationHTTPTimeout = origTimeout })

	adminSvc := &stubBatchGroupAdminService{
		groups: []service.Group{
			{ID: 1, Name: "Standard", Description: "Pro pool"},
		},
	}

	transSvc := service.NewGroupTranslationService(&stubGroupTransSettingsRepo{}, nil, &config.Config{})
	transSvc.SetHTTPClient(&http.Client{
		Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
			<-req.Context().Done()
			return nil, req.Context().Err()
		}),
	})

	h := ProvideGroupHandler(adminSvc, nil, nil, &config.Config{}, transSvc)
	r := gin.New()
	r.POST("/api/v1/admin/groups/translate", func(c *gin.Context) {
		c.Set("auth_method", service.AuditAuthMethodJWT)
		h.TranslateGroupText(c)
	})
	r.POST("/api/v1/admin/groups/translate-batch", func(c *gin.Context) {
		c.Set("auth_method", service.AuditAuthMethodJWT)
		h.TranslateMissingGroups(c)
	})

	// 1. Single group translation returns clean HTTP 504 JSON
	wSingle := httptest.NewRecorder()
	reqSingle := httptest.NewRequest(http.MethodPost, "/api/v1/admin/groups/translate", strings.NewReader(`{"name":"Standard","description":"Pro pool","locales":["en","ja"]}`))
	reqSingle.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wSingle, reqSingle)
	require.Equal(t, http.StatusGatewayTimeout, wSingle.Code)
	require.Contains(t, wSingle.Body.String(), `"reason":"TRANSLATION_UPSTREAM_TIMEOUT"`)
	require.Contains(t, wSingle.Body.String(), "timed out")

	// 2. Batch endpoint bounds timeout cleanly and records user-friendly timeout error per group
	wBatch := httptest.NewRecorder()
	reqBatch := httptest.NewRequest(http.MethodPost, "/api/v1/admin/groups/translate-batch", strings.NewReader(`{"locales":["en","ja"],"overwrite":false}`))
	reqBatch.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wBatch, reqBatch)
	require.Equal(t, http.StatusOK, wBatch.Code)
	var batchResp struct {
		Data groupBatchTranslateResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(wBatch.Body.Bytes(), &batchResp))
	require.Equal(t, 1, batchResp.Data.Total)
	require.Equal(t, 1, batchResp.Data.Failed)
	require.Len(t, batchResp.Data.Errors, 1)
	require.Contains(t, batchResp.Data.Errors[0].Error, "timed out")
}
