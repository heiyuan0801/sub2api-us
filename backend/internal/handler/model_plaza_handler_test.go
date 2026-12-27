//go:build unit

package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func plazaGroups() []service.PlazaGroup {
	return []service.PlazaGroup{
		{ID: 1, Name: "public-standard", Platform: "anthropic", SubscriptionType: "standard", RateMultiplier: 1, DisplayTags: []string{"recommended"}},
		{ID: 2, Name: "exclusive-a", Platform: "anthropic", IsExclusive: true, RateMultiplier: 0.5, DisplayTags: []string{"popular"}},
		{ID: 3, Name: "public-subscription", Platform: "openai", SubscriptionType: "subscription", RateMultiplier: 1},
		{ID: 4, Name: "exclusive-b", Platform: "openai", IsExclusive: true, RateMultiplier: 0.8},
	}
}

func TestFilterPlazaVisibleGroups_AnonymousSeesOnlyNonExclusive(t *testing.T) {
	// 匿名(allowedExclusive == nil):仅非专属分组;订阅型公开分组照常可见(橱窗语义)。
	visible := filterPlazaVisibleGroups(plazaGroups(), nil, false)
	require.Len(t, visible, 2)
	ids := []int64{visible[0].ID, visible[1].ID}
	require.ElementsMatch(t, []int64{1, 3}, ids)
	projected := toLocalizedModelPlazaGroups(visible, nil, "")
	require.Equal(t, []string{"recommended"}, projected[0].DisplayTags)
	require.Equal(t, []string{}, projected[1].DisplayTags)
}

func TestFilterPlazaVisibleGroups_AuthedSeesGrantedExclusive(t *testing.T) {
	// 登录:非专属 + 授权的专属;未授权的专属仍不可见。
	allowed := map[int64]struct{}{2: {}}
	visible := filterPlazaVisibleGroups(plazaGroups(), allowed, false)
	require.Len(t, visible, 3)
	ids := make([]int64, 0, len(visible))
	for _, g := range visible {
		ids = append(ids, g.ID)
	}
	require.ElementsMatch(t, []int64{1, 2, 3}, ids)
}

func TestFilterPlazaVisibleGroups_AuthedEmptySetSeesNoExclusive(t *testing.T) {
	// 登录但无任何专属授权(空集合,非 nil):与匿名同样只见非专属,
	// 但语义区分要保持——空集合不能被当作 nil 匿名分支。
	visible := filterPlazaVisibleGroups(plazaGroups(), map[int64]struct{}{}, false)
	require.Len(t, visible, 2)
}

func TestFilterPlazaVisibleGroups_RestrictedUserSeesOnlyGrantedPublic(t *testing.T) {
	// 开启公开分组限制后，公开分组也必须落在授权集合内，否则用户会在广场
	// 看到自己实际绑定不了的分组。
	allowed := map[int64]struct{}{1: {}, 2: {}}
	visible := filterPlazaVisibleGroups(plazaGroups(), allowed, true)
	ids := make([]int64, 0, len(visible))
	for _, g := range visible {
		ids = append(ids, g.ID)
	}
	// 3 是未授权的公开分组，受限后不可见；4 是未授权的专属分组，一贯不可见。
	require.ElementsMatch(t, []int64{1, 2}, ids)
}

func TestFilterPlazaVisibleGroups_RestrictionDoesNotAffectAnonymous(t *testing.T) {
	// 匿名没有用户记录，限制标志无从谈起，可见性必须与未受限时一致。
	visible := filterPlazaVisibleGroups(plazaGroups(), nil, true)
	ids := make([]int64, 0, len(visible))
	for _, g := range visible {
		ids = append(ids, g.ID)
	}
	require.ElementsMatch(t, []int64{1, 3}, ids)
}

func TestModelPlazaHandler_NilSettingServiceFailsClosed404(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := &ModelPlazaHandler{} // settingService == nil → fail-closed
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/model-plaza", nil)

	h.Get(c)

	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestToModelPlazaGroupDTO_UserRateAndFieldWhitelist(t *testing.T) {
	g := service.PlazaGroup{
		ID: 2, Name: "vip", Description: "d", Platform: "anthropic",
		SubscriptionType: "standard", RateMultiplier: 1, IsExclusive: true,
		VideoRateIndependent: true, VideoRateMultiplier: 0.7,
		Models: []service.PlazaModel{{
			Name:     "claude-sonnet",
			Platform: "anthropic",
			Pricing: &service.ChannelModelPricing{
				BillingMode: service.BillingModeToken,
				InputPrice:  testPtr(3e-6),
			},
			OfficialPricing: &service.PlazaOfficialPricing{
				InputPrice:     testPtr(3e-6),
				CacheReadPrice: testPtr(3e-7),
			},
		}},
	}

	// 有专属倍率:user_rate_multiplier 序列化输出
	dto := toModelPlazaGroupDTO(&g, map[int64]float64{2: 0.5})
	raw, err := json.Marshal(dto)
	require.NoError(t, err)
	var decoded map[string]any
	require.NoError(t, json.Unmarshal(raw, &decoded))

	for _, key := range []string{
		"id", "name", "description", "platform", "subscription_type",
		"rate_multiplier", "user_rate_multiplier", "is_exclusive", "models",
		"peak_rate_enabled", "peak_start", "peak_end", "peak_rate_multiplier",
		"image_rate_independent", "image_rate_multiplier", "long_context_pricing_enabled",
		"video_rate_independent", "video_rate_multiplier",
	} {
		_, exists := decoded[key]
		require.Truef(t, exists, "plaza group DTO must expose %q", key)
	}
	require.InDelta(t, 0.5, decoded["user_rate_multiplier"].(float64), 1e-9)
	require.Equal(t, true, decoded["video_rate_independent"])
	require.Equal(t, 0.7, decoded["video_rate_multiplier"])

	// 模型条目:pricing + official_pricing 并存;official 缺失字段输出 null 而非省略
	models := decoded["models"].([]any)
	require.Len(t, models, 1)
	model := models[0].(map[string]any)
	require.Contains(t, model, "pricing")
	require.Contains(t, model, "official_pricing")
	official := model["official_pricing"].(map[string]any)
	require.Contains(t, official, "input_price")
	require.Contains(t, official, "cache_read_price")
	_, has1h := official["cache_write_1h_price"]
	require.False(t, has1h, "1h 缓存写价为 nil 时应 omitempty")
	_, hasOfficialIntervals := official["intervals"]
	require.False(t, hasOfficialIntervals, "官方无阶梯时 intervals 应 omitempty")
	_, hasBasis := model["long_context_basis"]
	require.False(t, hasBasis, "单档模型不输出 long_context_basis")
	_, hasTimePricing := model["time_pricing"]
	require.False(t, hasTimePricing, "无分时时不输出 time_pricing")

	// 无专属倍率:user_rate_multiplier 整个字段省略
	dtoNoRate := toModelPlazaGroupDTO(&g, nil)
	rawNoRate, err := json.Marshal(dtoNoRate)
	require.NoError(t, err)
	var decodedNoRate map[string]any
	require.NoError(t, json.Unmarshal(rawNoRate, &decodedNoRate))
	_, hasRate := decodedNoRate["user_rate_multiplier"]
	require.False(t, hasRate, "无专属倍率时 user_rate_multiplier 应 omitempty")
}

func TestToModelPlazaOfficialPricing_NilPassthrough(t *testing.T) {
	require.Nil(t, toModelPlazaOfficialPricing(nil))
}

func TestToModelPlazaGroupDTO_LongContextTiersAndBasis(t *testing.T) {
	maxTokens := 272000
	g := service.PlazaGroup{
		ID: 3, Name: "ladder", Platform: "openai", SubscriptionType: "standard", RateMultiplier: 1,
		LongContextPricingEnabled: true,
		Models: []service.PlazaModel{{
			Name:     "gpt-5.4",
			Platform: "openai",
			Pricing: &service.ChannelModelPricing{
				BillingMode: service.BillingModeToken,
				InputPrice:  testPtr(2.5e-6),
				Intervals: []service.PricingInterval{
					{MinTokens: 0, MaxTokens: &maxTokens, TierLabel: "≤272K", InputPrice: testPtr(2.5e-6)},
					{MinTokens: 272000, TierLabel: ">272K", InputPrice: testPtr(5e-6)},
				},
			},
			OfficialPricing: &service.PlazaOfficialPricing{
				InputPrice: testPtr(2.5e-6),
				Intervals: []service.PricingInterval{
					{MinTokens: 0, MaxTokens: &maxTokens, TierLabel: "≤272K", InputPrice: testPtr(2.5e-6)},
					{MinTokens: 272000, TierLabel: ">272K", InputPrice: testPtr(5e-6)},
				},
			},
			LongContextBasis: service.ContextPricingBasisWholeRequest,
		}},
	}

	raw, err := json.Marshal(toModelPlazaGroupDTO(&g, nil))
	require.NoError(t, err)
	var decoded map[string]any
	require.NoError(t, json.Unmarshal(raw, &decoded))
	require.Equal(t, true, decoded["long_context_pricing_enabled"])

	model := decoded["models"].([]any)[0].(map[string]any)
	require.Equal(t, "whole_request", model["long_context_basis"])

	pricing := model["pricing"].(map[string]any)
	paidTiers := pricing["intervals"].([]any)
	require.Len(t, paidTiers, 2)
	require.Equal(t, ">272K", paidTiers[1].(map[string]any)["tier_label"])

	official := model["official_pricing"].(map[string]any)
	officialTiers := official["intervals"].([]any)
	require.Len(t, officialTiers, 2)
	first := officialTiers[0].(map[string]any)
	require.Equal(t, "≤272K", first["tier_label"])
	require.InDelta(t, 272000, first["max_tokens"].(float64), 0)
	require.Contains(t, first, "cache_write_price", "区间 DTO 字段齐全（nil 输出 null）")
}

func testPtr(v float64) *float64 { return &v }

func TestToModelPlazaGroupDTO_TimePricing(t *testing.T) {
	g := service.PlazaGroup{
		ID: 4, Name: "cn", Platform: "deepseek", SubscriptionType: "standard", RateMultiplier: 1,
		Models: []service.PlazaModel{{
			Name:     "deepseek-chat",
			Platform: "deepseek",
			Pricing:  &service.ChannelModelPricing{BillingMode: service.BillingModeToken, InputPrice: testPtr(0.28e-6)},
			TimePricing: &service.TimePricingSchedule{Timezone: "Asia/Shanghai", Periods: []service.TimePricingPeriod{
				{StartTime: "00:30", EndTime: "08:30", Multiplier: 0.5},
			}},
		}, {
			Name:     "deepseek-reasoner",
			Platform: "deepseek",
			Pricing:  &service.ChannelModelPricing{BillingMode: service.BillingModeToken, InputPrice: testPtr(0.56e-6)},
			TimePricing: &service.TimePricingSchedule{Timezone: "Asia/Shanghai", WeekdaysOnly: true, Periods: []service.TimePricingPeriod{
				{StartTime: "00:30", EndTime: "08:30", Multiplier: 0.5},
			}},
		}},
	}
	raw, err := json.Marshal(toModelPlazaGroupDTO(&g, nil))
	require.NoError(t, err)
	var decoded map[string]any
	require.NoError(t, json.Unmarshal(raw, &decoded))
	model := decoded["models"].([]any)[0].(map[string]any)
	tp := model["time_pricing"].(map[string]any)
	require.Equal(t, "Asia/Shanghai", tp["timezone"])
	_, hasWeekdaysOnly := tp["weekdays_only"]
	require.False(t, hasWeekdaysOnly, "未开启仅工作日时字段省略")
	periods := tp["periods"].([]any)
	require.Len(t, periods, 1)
	first := periods[0].(map[string]any)
	require.Equal(t, "00:30", first["start_time"])
	require.Equal(t, "08:30", first["end_time"])
	require.InDelta(t, 0.5, first["multiplier"].(float64), 1e-12)

	weekdaysModel := decoded["models"].([]any)[1].(map[string]any)
	weekdaysTP := weekdaysModel["time_pricing"].(map[string]any)
	require.Equal(t, true, weekdaysTP["weekdays_only"])
}

func TestFilterPlazaVisibleGroups_SubscribedExclusiveGroup(t *testing.T) {
	groups := []service.PlazaGroup{
		{ID: 42, IsExclusive: true, SubscriptionType: "subscription"},
		{ID: 43, IsExclusive: true, SubscriptionType: "subscription"},
		{ID: 44, IsExclusive: true, SubscriptionType: "standard"},
	}
	require.Empty(t, filterPlazaVisibleGroups(groups, nil, false))
	for _, restricted := range []bool{false, true} {
		visible := filterPlazaVisibleGroups(groups, map[int64]struct{}{42: {}}, restricted)
		require.Len(t, visible, 1)
		require.Equal(t, int64(42), visible[0].ID)
	}
}

type plazaVarySettingRepo struct {
	service.SettingRepository
	requireAuth bool
}

func (r plazaVarySettingRepo) GetMultiple(context.Context, []string) (map[string]string, error) {
	settings := map[string]string{service.SettingKeyModelPlazaEnabled: "true"}
	if r.requireAuth {
		settings[service.SettingKeyModelPlazaRequireAuth] = "true"
	}
	return settings, nil
}

type plazaVaryChannelRepo struct{ service.ChannelRepository }

func (plazaVaryChannelRepo) ListAll(context.Context) ([]service.Channel, error) { return nil, nil }

type plazaVaryGroupRepo struct{ service.GroupRepository }

func (plazaVaryGroupRepo) ListActive(context.Context) ([]service.Group, error) { return nil, nil }

func TestModelPlazaHandler_VaryKeepsCORSOrigin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewModelPlazaHandler(
		service.NewModelPlazaService(plazaVaryChannelRepo{}, plazaVaryGroupRepo{}, nil, nil, nil),
		nil,
		service.NewSettingService(plazaVarySettingRepo{}, &config.Config{}),
		nil,
	)
	r := gin.New()
	r.Use(middleware.CORS(config.CORSConfig{AllowedOrigins: []string{"https://a.example", "https://b.example"}}))
	r.GET("/api/v1/model-plaza", h.Get)

	for _, origin := range []string{"https://a.example", "https://b.example"} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/model-plaza", nil)
		req.Header.Set("Origin", origin)
		req.Header.Set("Accept-Language", "en")
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		require.Equal(t, "private, no-store", w.Header().Get("Cache-Control"))
		require.Equal(t, origin, w.Header().Get("Access-Control-Allow-Origin"))
		// 共享缓存需同时按来源与语言区分，否则 A 来源的响应可能被复用给 B。
		require.Equal(t, []string{"Origin", "Accept-Language"}, w.Header().Values("Vary"))
	}
}

func TestModelPlazaPerformanceAccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name     string
		settings *service.SettingService
		query    string
		want     int
	}{
		{"disabled", nil, "?model=test&platform=openai", http.StatusNotFound},
		{"authentication required", service.NewSettingService(plazaVarySettingRepo{requireAuth: true}, &config.Config{}), "?model=test&platform=openai", http.StatusUnauthorized},
		{"missing platform", service.NewSettingService(plazaVarySettingRepo{}, &config.Config{}), "?model=test", http.StatusBadRequest},
		{"invalid range", service.NewSettingService(plazaVarySettingRepo{}, &config.Config{}), "?model=test&platform=openai&range=90d", http.StatusBadRequest},
		{"invalid group", service.NewSettingService(plazaVarySettingRepo{}, &config.Config{}), "?model=test&platform=openai&group_id=-1", http.StatusBadRequest},
		{"model not listed", service.NewSettingService(plazaVarySettingRepo{}, &config.Config{}), "?model=test&platform=openai", http.StatusNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := NewModelPlazaHandler(
				service.NewModelPlazaService(plazaVaryChannelRepo{}, plazaVaryGroupRepo{}, nil, nil, nil),
				nil,
				tc.settings,
				service.NewChannelMonitorV2Service(nil),
			)
			router := gin.New()
			router.GET("/api/v1/model-plaza/performance", h.Performance)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/model-plaza/performance"+tc.query, nil))
			require.Equal(t, tc.want, w.Code, w.Body.String())
			require.Equal(t, "private, no-store", w.Header().Get("Cache-Control"))
		})
	}
}

type publicGroupsSettingRepoStub struct {
	service.SettingRepository
	values map[string]string
}

func (r publicGroupsSettingRepoStub) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, key := range keys {
		if v, ok := r.values[key]; ok {
			out[key] = v
		}
	}
	return out, nil
}

type publicGroupsChannelRepoStub struct {
	service.ChannelRepository
	channels []service.Channel
}

func (r publicGroupsChannelRepoStub) ListAll(context.Context) ([]service.Channel, error) {
	return r.channels, nil
}

type publicGroupsGroupRepoStub struct {
	service.GroupRepository
	groups []service.Group
}

func (r publicGroupsGroupRepoStub) ListActive(context.Context) ([]service.Group, error) {
	return r.groups, nil
}

type publicGroupsUserRepoStub struct {
	service.UserRepository
	users map[int64]*service.User
}

func (r publicGroupsUserRepoStub) GetByID(_ context.Context, id int64) (*service.User, error) {
	u, ok := r.users[id]
	if !ok {
		return nil, service.ErrUserNotFound
	}
	return u, nil
}

type publicGroupsUserSubRepoStub struct {
	service.UserSubscriptionRepository
	subs map[int64][]service.UserSubscription
}

func (r publicGroupsUserSubRepoStub) ListActiveByUserID(_ context.Context, userID int64) ([]service.UserSubscription, error) {
	return r.subs[userID], nil
}

type publicGroupsUserRateRepoStub struct {
	service.UserGroupRateRepository
	rates map[int64]map[int64]float64
}

func (r publicGroupsUserRateRepoStub) GetByUserID(_ context.Context, userID int64) (map[int64]float64, error) {
	return r.rates[userID], nil
}

func newPublicGroupsTestHandler() *ModelPlazaHandler {
	groupRepo := publicGroupsGroupRepoStub{
		groups: []service.Group{
			{
				ID:                   1,
				Name:                 "Claude Direct",
				Description:          "Direct Anthropic route",
				I18n:                 service.GroupI18n{"zh": {Name: "Claude 直连", Description: "Anthropic 直连线路"}},
				Platform:             service.PlatformAnthropic,
				SubscriptionType:     "standard",
				RateMultiplier:       0.6,
				Status:               service.StatusActive,
				ImageRateIndependent: true,
				ImageRateMultiplier:  0.8,
				VideoRateIndependent: true,
				VideoRateMultiplier:  0.75,
			},
			{
				ID:               2,
				Name:             "OpenAI No Models Yet",
				Description:      "Active public group without channel models yet",
				Platform:         service.PlatformOpenAI,
				SubscriptionType: "standard",
				RateMultiplier:   0.8,
				Status:           service.StatusActive,
			},
			{
				ID:               3,
				Name:             "VIP Exclusive",
				Description:      "Private exclusive group",
				Platform:         service.PlatformAnthropic,
				SubscriptionType: "standard",
				RateMultiplier:   0.4,
				IsExclusive:      true,
				Status:           service.StatusActive,
			},
			{
				ID:               4,
				Name:             "Hidden Exclusive",
				Description:      "Ungranted exclusive group",
				Platform:         service.PlatformOpenAI,
				SubscriptionType: "standard",
				RateMultiplier:   0.3,
				IsExclusive:      true,
				Status:           service.StatusActive,
			},
			{
				ID:               5,
				Name:             "Disabled Public Group",
				Description:      "Should never be returned even if repo returned it",
				Platform:         service.PlatformOpenAI,
				SubscriptionType: "standard",
				RateMultiplier:   0.5,
				IsExclusive:      false,
				Status:           service.StatusDisabled,
			},
		},
	}
	channelRepo := publicGroupsChannelRepoStub{
		channels: []service.Channel{
			{
				ID:       10,
				Name:     "anthropic-main",
				Status:   service.StatusActive,
				GroupIDs: []int64{1, 3},
				ModelPricing: []service.ChannelModelPricing{
					{
						Platform:    service.PlatformAnthropic,
						Models:      []string{"claude-sonnet-4-5"},
						BillingMode: service.BillingModeToken,
						InputPrice:  testPtr(3e-6),
						OutputPrice: testPtr(15e-6),
					},
				},
			},
		},
	}
	settingSvc := service.NewSettingService(publicGroupsSettingRepoStub{
		values: map[string]string{
			service.SettingKeyModelPlazaEnabled:     "false",
			service.SettingKeyModelPlazaRequireAuth: "true",
		},
	}, &config.Config{})
	apiKeySvc := service.NewAPIKeyService(
		nil,
		publicGroupsUserRepoStub{
			users: map[int64]*service.User{
				7:  {ID: 7, AllowedGroups: []int64{3}, RestrictPublicGroups: false},
				8:  {ID: 8, AllowedGroups: []int64{1, 3}, RestrictPublicGroups: true},
				99: {ID: 99, AllowedGroups: nil, RestrictPublicGroups: false},
			},
		},
		groupRepo,
		publicGroupsUserSubRepoStub{subs: map[int64][]service.UserSubscription{}},
		publicGroupsUserRateRepoStub{
			rates: map[int64]map[int64]float64{
				7: {1: 0.45, 3: 0.35},
				8: {1: 0.5},
			},
		},
		nil,
		&config.Config{},
	)
	plazaSvc := service.NewModelPlazaService(channelRepo, groupRepo, nil, nil, nil)
	return NewModelPlazaHandler(plazaSvc, apiKeySvc, settingSvc, nil)
}

func TestPublicGroups_AnonymousWorksWhenPlazaDisabledAndIncludesEmptyGroups(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newPublicGroupsTestHandler()
	r := gin.New()
	r.GET("/api/v1/model-plaza", h.Get)
	r.GET("/api/v1/public/groups", h.GetPublicGroups)

	// Model Plaza itself remains disabled (404).
	plazaRec := httptest.NewRecorder()
	r.ServeHTTP(plazaRec, httptest.NewRequest(http.MethodGet, "/api/v1/model-plaza", nil))
	require.Equal(t, http.StatusNotFound, plazaRec.Code)

	// Public groups works even with model_plaza_enabled=false & model_plaza_require_auth=true.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/public/groups", nil)
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Equal(t, "private, no-store", w.Header().Get("Cache-Control"))
	require.Contains(t, w.Header().Values("Vary"), "Accept-Language")

	var resp struct {
		Code int `json:"code"`
		Data struct {
			Groups []map[string]any `json:"groups"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 0, resp.Code)
	// Anonymous sees ONLY active non-exclusive groups (1 and 2); exclusive (3, 4) and disabled (5) are hidden.
	require.Len(t, resp.Data.Groups, 2)

	first := resp.Data.Groups[0]
	require.EqualValues(t, 1, first["id"])
	require.Equal(t, "Claude 直连", first["name"])
	require.Equal(t, "Anthropic 直连线路", first["description"])
	require.Equal(t, "anthropic", first["platform"])
	require.Equal(t, "standard", first["subscription_type"])
	require.InDelta(t, 0.6, first["rate_multiplier"].(float64), 1e-9)
	require.Equal(t, true, first["image_rate_independent"])
	require.InDelta(t, 0.8, first["image_rate_multiplier"].(float64), 1e-9)
	require.Equal(t, true, first["video_rate_independent"])
	require.InDelta(t, 0.75, first["video_rate_multiplier"].(float64), 1e-9)
	_, hasUserRate := first["user_rate_multiplier"]
	require.False(t, hasUserRate, "anonymous caller must not receive user_rate_multiplier")
	modelsFirst, ok := first["models"].([]any)
	require.True(t, ok)
	require.Len(t, modelsFirst, 1)

	second := resp.Data.Groups[1]
	require.EqualValues(t, 2, second["id"])
	require.Equal(t, "OpenAI No Models Yet", second["name"])
	require.InDelta(t, 0.8, second["rate_multiplier"].(float64), 1e-9)
	modelsSecond, ok := second["models"].([]any)
	require.True(t, ok, "empty models must serialize as [] instead of null")
	require.Empty(t, modelsSecond)
}

func TestPublicGroups_AuthenticatedGetsAllowedGroupsAndUserRates(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newPublicGroupsTestHandler()

	// Normal authenticated user: sees public active groups (1, 2) + granted exclusive (3); never sees ungranted (4) or disabled (5).
	r := gin.New()
	r.GET("/api/v1/public/groups", func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 7})
		h.GetPublicGroups(c)
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/public/groups", nil)
	req.Header.Set("Accept-Language", "en-US")
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var resp struct {
		Data struct {
			Groups []map[string]any `json:"groups"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Len(t, resp.Data.Groups, 3)

	// Sorted by rate_multiplier asc: group 3 (0.4), group 1 (0.6), group 2 (0.8).
	require.EqualValues(t, 3, resp.Data.Groups[0]["id"])
	require.InDelta(t, 0.35, resp.Data.Groups[0]["user_rate_multiplier"].(float64), 1e-9)

	require.EqualValues(t, 1, resp.Data.Groups[1]["id"])
	require.Equal(t, "Claude Direct", resp.Data.Groups[1]["name"])
	require.InDelta(t, 0.45, resp.Data.Groups[1]["user_rate_multiplier"].(float64), 1e-9)

	require.EqualValues(t, 2, resp.Data.Groups[2]["id"])
	_, hasRateOnGroup2 := resp.Data.Groups[2]["user_rate_multiplier"]
	require.False(t, hasRateOnGroup2)

	// Restricted authenticated user (user 8): only sees explicitly allowed groups (1 and 3); public group 2 is hidden.
	rRestricted := gin.New()
	rRestricted.GET("/api/v1/public/groups", func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 8})
		h.GetPublicGroups(c)
	})
	wRestricted := httptest.NewRecorder()
	rRestricted.ServeHTTP(wRestricted, httptest.NewRequest(http.MethodGet, "/api/v1/public/groups", nil))
	require.Equal(t, http.StatusOK, wRestricted.Code)
	var respRestricted struct {
		Data struct {
			Groups []map[string]any `json:"groups"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(wRestricted.Body.Bytes(), &respRestricted))
	require.Len(t, respRestricted.Data.Groups, 2)
	ids := []int64{int64(respRestricted.Data.Groups[0]["id"].(float64)), int64(respRestricted.Data.Groups[1]["id"].(float64))}
	require.ElementsMatch(t, []int64{1, 3}, ids)
}

func TestToModelPlazaGroupDTO_DeepSeekToolFieldsAndOfficialPerRequestPrice(t *testing.T) {
	g := service.PlazaGroup{
		ID: 9, Name: "deepseek-pro", Platform: service.PlatformDeepseek,
		SubscriptionType:    service.SubscriptionTypeStandard,
		RateMultiplier:      1.5,
		ToolRateIndependent: true,
		ToolRateMultiplier:  0.75,
		Models: []service.PlazaModel{
			{
				Name:     service.DeepSeekToolsLabelSearch,
				Platform: service.PlatformDeepseek,
				Pricing: &service.ChannelModelPricing{
					BillingMode:     service.BillingModePerRequest,
					PerRequestPrice: testPtr(0.008),
				},
				OfficialPricing: &service.PlazaOfficialPricing{
					PerRequestPrice: testPtr(0.005),
				},
			},
			{
				Name:     "deepseek-chat",
				Platform: service.PlatformDeepseek,
				Pricing: &service.ChannelModelPricing{
					BillingMode: service.BillingModeToken,
					InputPrice:  testPtr(0.28e-6),
				},
				OfficialPricing: &service.PlazaOfficialPricing{
					InputPrice: testPtr(0.28e-6),
				},
			},
		},
	}

	raw, err := json.Marshal(toModelPlazaGroupDTO(&g, nil))
	require.NoError(t, err)
	var decoded map[string]any
	require.NoError(t, json.Unmarshal(raw, &decoded))

	require.Equal(t, true, decoded["tool_rate_independent"])
	require.InDelta(t, 0.75, decoded["tool_rate_multiplier"].(float64), 1e-9)

	models := decoded["models"].([]any)
	require.Len(t, models, 2)

	tool := models[0].(map[string]any)
	require.Equal(t, service.DeepSeekToolsLabelSearch, tool["name"])
	toolPricing := tool["pricing"].(map[string]any)
	require.Equal(t, string(service.BillingModePerRequest), toolPricing["billing_mode"])
	require.InDelta(t, 0.008, toolPricing["per_request_price"].(float64), 1e-12)
	toolOfficial := tool["official_pricing"].(map[string]any)
	require.InDelta(t, 0.005, toolOfficial["per_request_price"].(float64), 1e-12)

	chat := models[1].(map[string]any)
	chatOfficial := chat["official_pricing"].(map[string]any)
	_, hasPerReq := chatOfficial["per_request_price"]
	require.False(t, hasPerReq, "token model official_pricing must omit per_request_price")
}
