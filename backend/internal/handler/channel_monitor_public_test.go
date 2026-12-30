package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type publicMonitorSettingRepoStub struct {
	service.SettingRepository
	values map[string]string
}

func (s publicMonitorSettingRepoStub) GetValue(_ context.Context, key string) (string, error) {
	if v, ok := s.values[key]; ok {
		return v, nil
	}
	return "", service.ErrSettingNotFound
}

func (s publicMonitorSettingRepoStub) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := s.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

type publicChannelMonitorRepoStub struct {
	service.ChannelMonitorRepository
	monitors     []*service.ChannelMonitor
	latestByID   map[int64][]*service.ChannelMonitorLatest
	availByID    map[int64][]*service.ChannelMonitorAvailability
	historyByID  map[int64][]*service.ChannelMonitorHistoryEntry
	availWindows map[int][]*service.ChannelMonitorAvailability
}

func (s *publicChannelMonitorRepoStub) ListEnabled(_ context.Context) ([]*service.ChannelMonitor, error) {
	return s.monitors, nil
}

func (s *publicChannelMonitorRepoStub) GetByID(_ context.Context, id int64) (*service.ChannelMonitor, error) {
	for _, m := range s.monitors {
		if m.ID == id {
			return m, nil
		}
	}
	return nil, service.ErrChannelMonitorNotFound
}

func (s *publicChannelMonitorRepoStub) ListLatestForMonitorIDs(_ context.Context, _ []int64) (map[int64][]*service.ChannelMonitorLatest, error) {
	return s.latestByID, nil
}

func (s *publicChannelMonitorRepoStub) ComputeAvailabilityForMonitors(_ context.Context, _ []int64, _ int) (map[int64][]*service.ChannelMonitorAvailability, error) {
	return s.availByID, nil
}

func (s *publicChannelMonitorRepoStub) ListRecentHistoryForMonitors(_ context.Context, _ []int64, _ map[int64]string, _ int) (map[int64][]*service.ChannelMonitorHistoryEntry, error) {
	return s.historyByID, nil
}

func (s *publicChannelMonitorRepoStub) ListLatestPerModel(_ context.Context, monitorID int64) ([]*service.ChannelMonitorLatest, error) {
	return s.latestByID[monitorID], nil
}

func (s *publicChannelMonitorRepoStub) ComputeAvailability(_ context.Context, _ int64, windowDays int) ([]*service.ChannelMonitorAvailability, error) {
	return s.availWindows[windowDays], nil
}

func TestChannelMonitorPublicEndpoints_SanitizedAndModeGated(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Now().UTC().Truncate(time.Second)
	lat := 620
	ping := 42
	bal := 99.5
	quota := &domain.MonitorQuotaSnapshot{
		Source:   "cn_balance",
		Success:  true,
		Balance:  &bal,
		Currency: "USD",
	}

	repo := &publicChannelMonitorRepoStub{
		monitors: []*service.ChannelMonitor{
			{
				ID:              11,
				Name:            "DeepSeek Official API",
				Provider:        "deepseek",
				GroupName:       "DeepSeek Official API",
				Endpoint:        "https://secret-internal.example/v1",
				APIKey:          "sk-secret-value",
				PrimaryModel:    "deepseek-v4.1-flash",
				ExtraModels:     []string{"deepseek-v4-pro"},
				CheckMode:       "probe",
				Enabled:         true,
				IntervalSeconds: 600,
			},
		},
		latestByID: map[int64][]*service.ChannelMonitorLatest{
			11: {
				{
					Model:         "deepseek-v4.1-flash",
					Status:        "operational",
					LatencyMs:     &lat,
					PingLatencyMs: &ping,
					Quota:         quota,
					CheckedAt:     now,
				},
			},
		},
		availByID: map[int64][]*service.ChannelMonitorAvailability{
			11: {
				{Model: "deepseek-v4.1-flash", WindowDays: 7, TotalChecks: 100, OperationalChecks: 99, AvailabilityPct: 99.0, AvgLatencyMs: &lat},
			},
		},
		historyByID: map[int64][]*service.ChannelMonitorHistoryEntry{
			11: {
				{Status: "operational", LatencyMs: &lat, PingLatencyMs: &ping, CheckedAt: now},
			},
		},
		availWindows: map[int][]*service.ChannelMonitorAvailability{
			7:  {{Model: "deepseek-v4.1-flash", WindowDays: 7, TotalChecks: 100, OperationalChecks: 99, AvailabilityPct: 99.0, AvgLatencyMs: &lat}},
			15: {{Model: "deepseek-v4.1-flash", WindowDays: 15, TotalChecks: 200, OperationalChecks: 199, AvailabilityPct: 99.5, AvgLatencyMs: &lat}},
			30: {{Model: "deepseek-v4.1-flash", WindowDays: 30, TotalChecks: 400, OperationalChecks: 398, AvailabilityPct: 99.5, AvgLatencyMs: &lat}},
		},
	}
	monSvc := service.NewChannelMonitorService(repo, nil)

	// V1 enabled + show_quota=true: public endpoint must still strip quota & secrets.
	settingsV1 := service.NewSettingService(publicMonitorSettingRepoStub{
		values: map[string]string{
			service.SettingKeyChannelMonitorEnabled:   "true",
			service.SettingKeyChannelMonitorMode:      service.ChannelMonitorModeV1,
			service.SettingKeyChannelMonitorShowQuota: "true",
		},
	}, &config.Config{})
	hV1 := NewChannelMonitorUserHandler(monSvc, settingsV1)

	r := gin.New()
	r.GET("/api/v1/public/channel-monitors", hV1.PublicList)
	r.GET("/api/v1/public/channel-monitors/:id/status", hV1.PublicStatus)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/public/channel-monitors", nil))
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "public, max-age=15", w.Header().Get("Cache-Control"))
	body := w.Body.String()
	require.NotContains(t, body, "secret-internal")
	require.NotContains(t, body, "sk-secret-value")
	require.NotContains(t, body, "latest_quota")

	var listResp struct {
		Data struct {
			Items []channelMonitorUserListItem `json:"items"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &listResp))
	require.Len(t, listResp.Data.Items, 1)
	require.Equal(t, "DeepSeek Official API", listResp.Data.Items[0].Name)
	require.Nil(t, listResp.Data.Items[0].LatestQuota)
	require.InDelta(t, 99.0, listResp.Data.Items[0].Availability7d, 0.001)

	wDetail := httptest.NewRecorder()
	r.ServeHTTP(wDetail, httptest.NewRequest(http.MethodGet, "/api/v1/public/channel-monitors/11/status", nil))
	require.Equal(t, http.StatusOK, wDetail.Code)
	require.Equal(t, "public, max-age=15", wDetail.Header().Get("Cache-Control"))
	var detailResp struct {
		Data channelMonitorUserDetailResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(wDetail.Body.Bytes(), &detailResp))
	require.Equal(t, int64(11), detailResp.Data.ID)
	require.NotEmpty(t, detailResp.Data.Models)
	require.InDelta(t, 99.5, detailResp.Data.Models[0].Availability30d, 0.001)

	// V2 mode: V1 public endpoints fail-closed with empty list / 404.
	settingsV2 := service.NewSettingService(publicMonitorSettingRepoStub{
		values: map[string]string{
			service.SettingKeyChannelMonitorEnabled: "true",
			service.SettingKeyChannelMonitorMode:    service.ChannelMonitorModeV2,
		},
	}, &config.Config{})
	hV2 := NewChannelMonitorUserHandler(monSvc, settingsV2)
	rV2 := gin.New()
	rV2.GET("/api/v1/public/channel-monitors", hV2.PublicList)
	rV2.GET("/api/v1/public/channel-monitors/:id/status", hV2.PublicStatus)

	wV2List := httptest.NewRecorder()
	rV2.ServeHTTP(wV2List, httptest.NewRequest(http.MethodGet, "/api/v1/public/channel-monitors", nil))
	require.Equal(t, http.StatusOK, wV2List.Code)
	var listV2 struct {
		Data struct {
			Items []channelMonitorUserListItem `json:"items"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(wV2List.Body.Bytes(), &listV2))
	require.Empty(t, listV2.Data.Items)

	wV2Detail := httptest.NewRecorder()
	rV2.ServeHTTP(wV2Detail, httptest.NewRequest(http.MethodGet, "/api/v1/public/channel-monitors/11/status", nil))
	require.Equal(t, http.StatusNotFound, wV2Detail.Code)
}

type stubMonitorGroupReader struct {
	groups []service.Group
}

func (s stubMonitorGroupReader) ListActive(context.Context) ([]service.Group, error) {
	return s.groups, nil
}

func TestChannelMonitorUserHandler_LocalizesGroupNames(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Now().UTC()
	lat := 900

	repo := &publicChannelMonitorRepoStub{
		monitors: []*service.ChannelMonitor{
			{
				ID:           1,
				Name:         "中国大模型",
				Provider:     "openai",
				PrimaryModel: "deepseek-v4.1-flash",
				GroupName:    "中国大模型",
				Enabled:      true,
				CheckMode:    service.MonitorCheckModeProbe,
			},
			{
				ID:           2,
				Name:         "DeepSeek Official API",
				Provider:     "deepseek",
				PrimaryModel: "deepseek-v4.1-flash",
				GroupName:    "DeepSeek Official API",
				Enabled:      true,
				CheckMode:    service.MonitorCheckModeProbe,
			},
			{
				ID:           3,
				Name:         "Custom Edge Probe",
				Provider:     "deepseek",
				PrimaryModel: "deepseek-v4.1-flash",
				GroupName:    "DeepSeek 自部署",
				Enabled:      true,
				CheckMode:    service.MonitorCheckModeProbe,
			},
		},
		latestByID: map[int64][]*service.ChannelMonitorLatest{
			1: {{Model: "deepseek-v4.1-flash", Status: "operational", LatencyMs: &lat, CheckedAt: now}},
			2: {{Model: "deepseek-v4.1-flash", Status: "operational", LatencyMs: &lat, CheckedAt: now}},
			3: {{Model: "deepseek-v4.1-flash", Status: "operational", LatencyMs: &lat, CheckedAt: now}},
		},
		availByID:   map[int64][]*service.ChannelMonitorAvailability{},
		historyByID: map[int64][]*service.ChannelMonitorHistoryEntry{},
		availWindows: map[int][]*service.ChannelMonitorAvailability{
			7:  {{Model: "deepseek-v4.1-flash", WindowDays: 7, TotalChecks: 10, OperationalChecks: 10, AvailabilityPct: 100}},
			15: {{Model: "deepseek-v4.1-flash", WindowDays: 15, TotalChecks: 10, OperationalChecks: 10, AvailabilityPct: 100}},
			30: {{Model: "deepseek-v4.1-flash", WindowDays: 30, TotalChecks: 10, OperationalChecks: 10, AvailabilityPct: 100}},
		},
	}

	monSvc := service.NewChannelMonitorService(repo, nil)
	monSvc.SetGroupReader(stubMonitorGroupReader{
		groups: []service.Group{
			{
				ID:   12,
				Name: "中国大模型",
				I18n: domain.GroupI18n{
					"en": {Name: "Chinese AI Models"},
					"zh": {Name: "中国 AI 模型"},
					"ja": {Name: "中国AIモデル"},
				},
			},
			{
				ID:   2,
				Name: "DeepSeek Official API",
				I18n: domain.GroupI18n{
					"en": {Name: "DeepSeek Official API"},
					"zh": {Name: "DeepSeek 官方 API"},
				},
			},
			{
				ID:   11,
				Name: "DeepSeek 自部署  ", // trailing spaces in DB
				I18n: domain.GroupI18n{
					"en": {Name: "DeepSeek Self-Deployment"},
					"zh": {Name: "DeepSeek 自部署"},
				},
			},
		},
	})

	settingsV1 := service.NewSettingService(publicMonitorSettingRepoStub{
		values: map[string]string{
			service.SettingKeyChannelMonitorEnabled: "true",
			service.SettingKeyChannelMonitorMode:    service.ChannelMonitorModeV1,
		},
	}, &config.Config{})
	h := NewChannelMonitorUserHandler(monSvc, settingsV1)

	r := gin.New()
	r.GET("/api/v1/public/channel-monitors", h.PublicList)
	r.GET("/api/v1/public/channel-monitors/:id/status", h.PublicStatus)
	r.GET("/api/v1/channel-monitors", h.List)

	// 1) English Accept-Language localizes Chinese group names & preserves custom monitor title
	reqEn := httptest.NewRequest(http.MethodGet, "/api/v1/public/channel-monitors", nil)
	reqEn.Header.Set("Accept-Language", "en")
	wEn := httptest.NewRecorder()
	r.ServeHTTP(wEn, reqEn)
	require.Equal(t, http.StatusOK, wEn.Code)
	require.Contains(t, wEn.Header().Values("Vary"), "Accept-Language")

	var listEn struct {
		Data struct {
			Items []channelMonitorUserListItem `json:"items"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(wEn.Body.Bytes(), &listEn))
	require.Len(t, listEn.Data.Items, 3)
	require.Equal(t, "Chinese AI Models", listEn.Data.Items[0].Name)
	require.Equal(t, "Chinese AI Models", listEn.Data.Items[0].GroupName)
	require.Equal(t, "DeepSeek Official API", listEn.Data.Items[1].Name)
	require.Equal(t, "Custom Edge Probe", listEn.Data.Items[2].Name)
	require.Equal(t, "DeepSeek Self-Deployment", listEn.Data.Items[2].GroupName)

	// 2) Chinese Accept-Language localizes English group name on authenticated List too
	reqZh := httptest.NewRequest(http.MethodGet, "/api/v1/channel-monitors", nil)
	reqZh.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
	wZh := httptest.NewRecorder()
	r.ServeHTTP(wZh, reqZh)
	require.Equal(t, http.StatusOK, wZh.Code)
	var listZh struct {
		Data struct {
			Items []channelMonitorUserListItem `json:"items"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(wZh.Body.Bytes(), &listZh))
	require.Equal(t, "中国 AI 模型", listZh.Data.Items[0].Name)
	require.Equal(t, "DeepSeek 官方 API", listZh.Data.Items[1].Name)

	// 3) Query ?lang=ja overrides and localizes detail endpoint too
	wJa := httptest.NewRecorder()
	r.ServeHTTP(wJa, httptest.NewRequest(http.MethodGet, "/api/v1/public/channel-monitors/1/status?lang=ja", nil))
	require.Equal(t, http.StatusOK, wJa.Code)
	var detJa struct {
		Data channelMonitorUserDetailResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(wJa.Body.Bytes(), &detJa))
	require.Equal(t, "中国AIモデル", detJa.Data.Name)
	require.Equal(t, "中国AIモデル", detJa.Data.GroupName)
}
