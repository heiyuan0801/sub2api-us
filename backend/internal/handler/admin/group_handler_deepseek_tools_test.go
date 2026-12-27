//go:build unit

package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type deepSeekGroupAdminStub struct {
	*stubAdminService
	returnedGroup *service.Group
}

func (s *deepSeekGroupAdminStub) CreateGroup(ctx context.Context, input *service.CreateGroupInput) (*service.Group, error) {
	_, _ = s.stubAdminService.CreateGroup(ctx, input)
	return s.returnedGroup, nil
}

func (s *deepSeekGroupAdminStub) UpdateGroup(ctx context.Context, id int64, input *service.UpdateGroupInput) (*service.Group, error) {
	_, _ = s.stubAdminService.UpdateGroup(ctx, id, input)
	return s.returnedGroup, nil
}

func TestGroupHandler_DeepSeekToolsTriStateAndSecretMasking(t *testing.T) {
	gin.SetMode(gin.TestMode)
	baseURL := "https://search.example.com"
	secretKey := "sk-super-secret-search-key"
	price := 6.5
	returned := &service.Group{
		ID:                    200,
		Name:                  "ds-tools",
		Platform:              service.PlatformDeepseek,
		Status:                service.StatusActive,
		RateMultiplier:        1.5,
		ToolRateIndependent:   true,
		ToolRateMultiplier:    0.75,
		SearchPricePer1k:      &price,
		SearchProviderBaseURL: &baseURL,
		SearchProviderAPIKey:  &secretKey,
	}
	svc := &deepSeekGroupAdminStub{
		stubAdminService: newStubAdminService(),
		returnedGroup:    returned,
	}
	h := NewGroupHandler(svc, nil, nil)
	r := gin.New()
	r.POST("/groups", h.Create)
	r.PUT("/groups/:id", h.Update)

	// Create passes all tool pricing & search provider fields and NEVER leaks search_provider_api_key in response.
	createBody := `{
		"name": "ds-tools",
		"platform": "deepseek",
		"rate_multiplier": 1.5,
		"tool_rate_independent": true,
		"tool_rate_multiplier": 0.75,
		"search_price_per_1k": 6.5,
		"fetch_price_per_1k": 0,
		"ocr_price_per_1k_pages": 2.0,
		"audio_tts_price_per_million_chars": 240,
		"audio_stt_price_per_hour": 0.6,
		"search_provider_base_url": "https://search.example.com",
		"search_provider_api_key": "sk-super-secret-search-key"
	}`
	req := httptest.NewRequest(http.MethodPost, "/groups", bytes.NewBufferString(createBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	require.Len(t, svc.createdGroups, 1)
	created := svc.createdGroups[0]
	require.True(t, created.ToolRateIndependent)
	require.NotNil(t, created.ToolRateMultiplier)
	require.InDelta(t, 0.75, *created.ToolRateMultiplier, 1e-12)
	require.NotNil(t, created.SearchPricePer1k)
	require.InDelta(t, 6.5, *created.SearchPricePer1k, 1e-12)
	require.NotNil(t, created.FetchPricePer1k)
	require.Zero(t, *created.FetchPricePer1k)
	require.NotNil(t, created.OCRPricePer1kPages)
	require.InDelta(t, 2.0, *created.OCRPricePer1kPages, 1e-12)
	require.NotNil(t, created.AudioTTSPricePerMillionChars)
	require.InDelta(t, 240.0, *created.AudioTTSPricePerMillionChars, 1e-12)
	require.NotNil(t, created.AudioSTTPricePerHour)
	require.InDelta(t, 0.6, *created.AudioSTTPricePerHour, 1e-12)
	require.NotNil(t, created.SearchProviderBaseURL)
	require.Equal(t, "https://search.example.com", *created.SearchProviderBaseURL)
	require.NotNil(t, created.SearchProviderAPIKey)
	require.Equal(t, "sk-super-secret-search-key", *created.SearchProviderAPIKey)

	// Response body MUST expose search_provider_api_key_set=true and MUST NOT contain raw secret or search_provider_api_key field.
	require.NotContains(t, w.Body.String(), "sk-super-secret-search-key")
	var createResp struct {
		Data map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &createResp))
	require.Equal(t, true, createResp.Data["search_provider_api_key_set"])
	require.Equal(t, "https://search.example.com", createResp.Data["search_provider_base_url"])
	_, leakedField := createResp.Data["search_provider_api_key"]
	require.False(t, leakedField)

	// Update tri-state: omitted vs null vs -1 vs 0 vs number.
	updateBody := `{
		"search_price_per_1k": null,
		"fetch_price_per_1k": -1,
		"ocr_price_per_1k_pages": 0,
		"audio_tts_price_per_million_chars": 150
	}`
	req2 := httptest.NewRequest(http.MethodPut, "/groups/200", bytes.NewBufferString(updateBody))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	require.Equal(t, http.StatusOK, w2.Code, w2.Body.String())

	require.Len(t, svc.updatedGroups, 1)
	upd := svc.updatedGroups[0]
	require.True(t, upd.SearchPricePer1kSet)
	require.Nil(t, upd.SearchPricePer1k)
	require.True(t, upd.FetchPricePer1kSet)
	require.NotNil(t, upd.FetchPricePer1k)
	require.InDelta(t, -1.0, *upd.FetchPricePer1k, 1e-12)
	require.True(t, upd.OCRPricePer1kPagesSet)
	require.NotNil(t, upd.OCRPricePer1kPages)
	require.Zero(t, *upd.OCRPricePer1kPages)
	require.True(t, upd.AudioTTSPricePerMillionCharsSet)
	require.NotNil(t, upd.AudioTTSPricePerMillionChars)
	require.InDelta(t, 150.0, *upd.AudioTTSPricePerMillionChars, 1e-12)
	require.False(t, upd.AudioSTTPricePerHourSet, "omitted field must have Set=false")
	require.Nil(t, upd.AudioSTTPricePerHour)
	require.Nil(t, upd.SearchProviderBaseURL)
	require.Nil(t, upd.SearchProviderAPIKey)
	require.NotContains(t, w2.Body.String(), "sk-super-secret-search-key")
}
