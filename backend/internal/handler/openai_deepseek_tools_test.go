//go:build unit

package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestDeepSeekToolsNonDeepSeekGroupReturns404(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewOpenAIGatewayHandler(
		&service.OpenAIGatewayService{},
		service.NewConcurrencyService(nil),
		&service.BillingCacheService{},
		&service.APIKeyService{},
		nil, nil, nil, nil, nil,
	)

	for _, tc := range []struct {
		name string
		path string
		fn   func(*gin.Context)
	}{
		{"search", service.DeepSeekToolsPathSearch, h.DeepSeekToolsSearch},
		{"fetch", service.DeepSeekToolsPathFetch, h.DeepSeekToolsFetch},
		{"asr", service.DeepSeekToolsPathASR, h.DeepSeekToolsASR},
		{"tts", service.DeepSeekToolsPathTTS, h.DeepSeekToolsTTS},
		{"ocr", service.DeepSeekToolsPathOCR, h.DeepSeekToolsOCR},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(`{"query":"hi"}`))
			groupID := int64(1)
			c.Set(string(middleware2.ContextKeyAPIKey), &service.APIKey{
				ID: 1, UserID: 2, GroupID: &groupID,
				Group: &service.Group{ID: groupID, Platform: service.PlatformOpenAI},
			})
			c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: 2, Concurrency: 5})
			tc.fn(c)
			require.Equal(t, http.StatusNotFound, rec.Code)
			require.Equal(t, "not_found_error", gjson.GetBytes(rec.Body.Bytes(), "error.type").String())
		})
	}
}

func TestDeepSeekToolsHandlerValidationAndErrorEnvelope(t *testing.T) {
	gin.SetMode(gin.TestMode)

	makeCtx := func(path, contentType, rawBody string) (*gin.Context, *httptest.ResponseRecorder) {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(rawBody))
		req.Header.Set("Content-Type", contentType)
		c.Request = req
		groupID := int64(42)
		c.Set(string(middleware2.ContextKeyAPIKey), &service.APIKey{
			ID:      7,
			UserID:  99,
			GroupID: &groupID,
			Group:   &service.Group{ID: groupID, Platform: service.PlatformDeepseek},
		})
		c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: 99, Concurrency: 5})
		return c, rec
	}

	h := NewOpenAIGatewayHandler(
		&service.OpenAIGatewayService{},
		service.NewConcurrencyService(nil),
		&service.BillingCacheService{},
		&service.APIKeyService{},
		nil, nil, nil, nil, nil,
	)

	t.Run("local deepSeekToolErrorResponse includes param:null and code while shared errorResponse is untouched", func(t *testing.T) {
		recTool := httptest.NewRecorder()
		cTool, _ := gin.CreateTestContext(recTool)
		h.deepSeekToolErrorResponse(cTool, http.StatusBadRequest, "invalid_request_error", "query is required")
		require.Equal(t, http.StatusBadRequest, recTool.Code)
		var toolBody map[string]map[string]any
		require.NoError(t, json.Unmarshal(recTool.Body.Bytes(), &toolBody))
		require.Equal(t, "invalid_request_error", toolBody["error"]["type"])
		require.Equal(t, "invalid_request_error", toolBody["error"]["code"])
		require.Equal(t, "query is required", toolBody["error"]["message"])
		_, hasParam := toolBody["error"]["param"]
		require.True(t, hasParam, "param key must be present")
		require.Nil(t, toolBody["error"]["param"])

		recShared := httptest.NewRecorder()
		cShared, _ := gin.CreateTestContext(recShared)
		h.errorResponse(cShared, http.StatusBadRequest, "invalid_request_error", "shared")
		var sharedBody map[string]map[string]any
		require.NoError(t, json.Unmarshal(recShared.Body.Bytes(), &sharedBody))
		_, sharedHasParam := sharedBody["error"]["param"]
		_, sharedHasCode := sharedBody["error"]["code"]
		require.False(t, sharedHasParam)
		require.False(t, sharedHasCode)
	})

	t.Run("search/fetch/asr/ocr/tts input validation", func(t *testing.T) {
		for _, tc := range []struct {
			name        string
			path        string
			contentType string
			body        string
			wantMsg     string
		}{
			{"text_missing_query", service.DeepSeekToolsPathSearch, "application/json", `{"type":"text"}`, "query is required"},
			{"default_missing_query", service.DeepSeekToolsPathSearch, "application/json", `{"count":5}`, "query is required"},
			{"image_to_image_missing_image", service.DeepSeekToolsPathSearch, "application/json", `{"type":"image_to_image"}`, "image is required for image_to_image search"},
			{"fetch_missing_url", service.DeepSeekToolsPathFetch, "application/json", `{"type":"image_to_image","image":{"url":"https://example.test/a.png"}}`, "url is required"},
			{"asr_requires_multipart", service.DeepSeekToolsPathASR, "application/json", `{}`, "Content-Type must be multipart/form-data with a boundary"},
			{"ocr_requires_multipart", service.DeepSeekToolsPathOCR, "multipart/form-data", `abc`, "Content-Type must be multipart/form-data with a boundary"},
			{"tts_requires_json", service.DeepSeekToolsPathTTS, "text/plain", `hello`, "Content-Type must be application/json"},
			{"tts_requires_single_text", service.DeepSeekToolsPathTTS, "application/json", `{"text":"a","TEXT":"b"}`, "text must occur exactly once"},
			{"tts_requires_nonempty_text", service.DeepSeekToolsPathTTS, "application/json", `{"text":"   "}`, "text is required and must not be empty"},
			{"tts_billable_char_cap", service.DeepSeekToolsPathTTS, "application/json", `{"text":"` + strings.Repeat("你", 5001) + `"}`, "text exceeds the 10,000 billable character limit"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				c, rec := makeCtx(tc.path, tc.contentType, tc.body)
				h.deepSeekTools(c, tc.path, service.DeepSeekToolsLabelSearch)
				require.Equal(t, http.StatusBadRequest, rec.Code)
				require.Equal(t, tc.wantMsg, gjson.GetBytes(rec.Body.Bytes(), "error.message").String())
				require.Equal(t, "invalid_request_error", gjson.GetBytes(rec.Body.Bytes(), "error.code").String())
				require.Equal(t, gjson.Null, gjson.GetBytes(rec.Body.Bytes(), "error.param").Type)
			})
		}
	})
}

func TestReadDeepSeekToolBodyEnforcesLimits(t *testing.T) {
	gin.SetMode(gin.TestMode)

	for _, tc := range []struct {
		name        string
		path        string
		contentType string
		limit       int64
	}{
		{"search_48MiB", service.DeepSeekToolsPathSearch, "application/json", deepSeekSearchMaxBodyBytes},
		{"asr_9MiB", service.DeepSeekToolsPathASR, "multipart/form-data; boundary=b", deepSeekASRMaxBodyBytes},
		{"tts_64KiB", service.DeepSeekToolsPathTTS, "application/json", deepSeekTTSMaxBodyBytes},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			oversized := bytes.Repeat([]byte("a"), int(tc.limit)+1)
			c.Request = httptest.NewRequest(http.MethodPost, tc.path, bytes.NewReader(oversized))
			c.Request.Header.Set("Content-Type", tc.contentType)

			_, err := readDeepSeekToolBody(c, tc.path)
			require.Error(t, err)
			var maxErr *http.MaxBytesError
			require.ErrorAs(t, err, &maxErr)
			require.Equal(t, tc.limit, maxErr.Limit)
		})
	}
	require.Equal(t, int64(101<<20), deepSeekOCRMaxBodyBytes)
}

func TestBuildDeepSeekSearchAuditBodyExtractsQueryAndOriQuestionOnly(t *testing.T) {
	largeImage := strings.Repeat("A", 1<<20)
	bypassBody := []byte(`{"type":"image_to_image","query":"benign first","query":"second duplicate","QUERY":"uppercase variant","ORI_QUESTION":"upper ori","image":{"base64":"` + largeImage + `"}}`)
	auditBypass, hasBypass, err := buildDeepSeekSearchAuditBody(bypassBody)
	require.NoError(t, err)
	require.True(t, hasBypass)
	require.Less(t, len(auditBypass), 512, "audit payload must not include base64 image bytes")
	msgs := gjson.GetBytes(auditBypass, "messages").Array()
	require.Len(t, msgs, 4)
	require.Equal(t, "benign first", msgs[0].Get("content").String())
	require.Equal(t, "second duplicate", msgs[1].Get("content").String())
	require.Equal(t, "uppercase variant", msgs[2].Get("content").String())
	require.Equal(t, "upper ori", msgs[3].Get("content").String())
}

func TestNormalizeInboundEndpointDeepSeekTools(t *testing.T) {
	for raw, want := range map[string]string{
		"/v1/tools/search": EndpointDeepSeekToolsSearch,
		"/tools/search":    EndpointDeepSeekToolsSearch,
		"/v1/tools/fetch":  EndpointDeepSeekToolsFetch,
		"/tools/fetch":     EndpointDeepSeekToolsFetch,
		"/v1/tools/asr":    EndpointDeepSeekToolsASR,
		"/tools/asr":       EndpointDeepSeekToolsASR,
		"/v1/tools/tts":    EndpointDeepSeekToolsTTS,
		"/tools/tts":       EndpointDeepSeekToolsTTS,
		"/v1/tools/ocr":    EndpointDeepSeekToolsOCR,
		"/tools/ocr":       EndpointDeepSeekToolsOCR,
	} {
		require.Equal(t, want, NormalizeInboundEndpoint(raw), raw)
	}
}

func TestLogDeepSeekToolsRoutingFailure(t *testing.T) {
	groupID := int64(42)
	apiKey := &service.APIKey{ID: 7, Key: "secret-never-logged", GroupID: &groupID}
	core, logs := observer.New(zap.DebugLevel)
	logDeepSeekToolsRoutingFailure(zap.New(core), context.Background(), apiKey, false, service.ErrNoAvailableAccounts)
	entries := logs.FilterMessage("deepseek_tools.routing_prepare_failed").All()
	require.Len(t, entries, 1)
	require.Equal(t, zapcore.WarnLevel, entries[0].Level)
	require.Equal(t, "no_available_accounts", entries[0].ContextMap()["reason"])
	require.NotContains(t, entries[0].Message, apiKey.Key)

	core2, logs2 := observer.New(zap.DebugLevel)
	logDeepSeekToolsRoutingFailure(zap.New(core2), context.Background(), apiKey, true, errors.New("boom"))
	entries2 := logs2.FilterMessage("deepseek_tools.routing_prepare_failed").All()
	require.Len(t, entries2, 1)
	require.Equal(t, "routing_failed", entries2[0].ContextMap()["reason"])
}

func TestAvailableChannelsFiltersDeepSeekToolAliases(t *testing.T) {
	filtered := toUserSupportedModels([]service.SupportedModel{
		{Name: "deepseek-v4.1-flash", Platform: service.PlatformDeepseek},
		{Name: "deepseek-search", Platform: service.PlatformDeepseek},
		{Name: "deepseek-fetch", Platform: service.PlatformDeepseek},
		{Name: "deepseek-ocr", Platform: service.PlatformDeepseek},
		{Name: "deepseek-tts", Platform: service.PlatformDeepseek},
		{Name: "deepseek-asr", Platform: service.PlatformDeepseek},
	}, map[string]struct{}{service.PlatformDeepseek: {}})
	require.Len(t, filtered, 1)
	require.Equal(t, "deepseek-v4.1-flash", filtered[0].Name)
}

func TestDeepSeekTools_RejectsDisabledToolOnDeepSeekGroup(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := &OpenAIGatewayHandler{}
	cases := []struct {
		name    string
		enabled []string
		path    string
		label   string
	}{
		{
			name:    "empty_enabled_list_blocks_search",
			enabled: []string{},
			path:    service.DeepSeekToolsPathSearch,
			label:   service.DeepSeekToolsLabelSearch,
		},
		{
			name:    "fetch_only_blocks_search",
			enabled: []string{service.DeepSeekToolsLabelFetch},
			path:    service.DeepSeekToolsPathSearch,
			label:   service.DeepSeekToolsLabelSearch,
		},
		{
			name:    "search_only_blocks_ocr",
			enabled: []string{service.DeepSeekToolsLabelSearch},
			path:    service.DeepSeekToolsPathOCR,
			label:   service.DeepSeekToolsLabelOCR,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(`{"query":"hello"}`))
			c.Request.Header.Set("Content-Type", "application/json")
			c.Set(string(middleware2.ContextKeyAPIKey), &service.APIKey{
				ID: 1,
				Group: &service.Group{
					ID:                   7,
					Platform:             service.PlatformDeepseek,
					EnabledDeepSeekTools: tc.enabled,
				},
			})

			h.deepSeekTools(c, tc.path, tc.label)

			require.Equal(t, http.StatusForbidden, rec.Code)
			require.Equal(t, "permission_error", gjson.GetBytes(rec.Body.Bytes(), "error.type").String())
			require.Contains(t, gjson.GetBytes(rec.Body.Bytes(), "error.message").String(), tc.label)
		})
	}
}
