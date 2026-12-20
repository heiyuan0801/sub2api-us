//go:build unit

package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/enttest"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

type publicPlansSettingRepoStub struct {
	service.SettingRepository
	values map[string]string
}

func (s publicPlansSettingRepoStub) GetValue(_ context.Context, key string) (string, error) {
	if v, ok := s.values[key]; ok {
		return v, nil
	}
	return "", service.ErrSettingNotFound
}

func (s publicPlansSettingRepoStub) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := s.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

func TestPaymentPublicPlans_AnonymousAuthenticatedAndDisabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx := context.Background()

	db, err := sql.Open("sqlite", "file:payment_public_plans_handler?mode=memory&cache=shared")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = db.Exec("PRAGMA foreign_keys = ON")
	require.NoError(t, err)

	drv := entsql.OpenDB(dialect.SQLite, db)
	client := enttest.NewClient(t, enttest.WithOptions(dbent.Driver(drv)))
	t.Cleanup(func() { _ = client.Close() })

	vipUser, err := client.User.Create().
		SetEmail("vip-plans@example.com").
		SetPasswordHash("hash").
		SetUsername("vip-plans").
		Save(ctx)
	require.NoError(t, err)

	windowLimit := 15.0
	monthlyLimit := 100.0
	origPrice := 29.0
	subGroup, err := client.Group.Create().
		SetName("OpenMo Go Pool").
		SetDescription("Multi-model composite subscription pool").
		SetI18n(domain.GroupI18n{
			"zh": {Name: "OpenMo Go 聚合池", Description: "多模型聚合订阅池"},
		}).
		SetPlatform(service.PlatformComposite).
		SetSubscriptionType(service.SubscriptionTypeSubscription).
		SetStatus(service.StatusActive).
		SetRateMultiplier(1.0).
		SetWindowHours(5).
		SetWindowLimitUsd(windowLimit).
		SetMonthlyLimitUsd(monthlyLimit).
		SetAllowBalanceOverflow(true).
		Save(ctx)
	require.NoError(t, err)

	_, err = client.CompositeModelRoute.Create().
		SetGroupID(subGroup.ID).
		SetPublicModel("deepseek-chat").
		SetMatchType(service.CompositeRouteMatchExact).
		SetTargetPlatform(service.PlatformDeepseek).
		SetPriority(10).
		SetEnabled(true).
		Save(ctx)
	require.NoError(t, err)

	_, err = client.SubscriptionPlan.Create().
		SetGroupID(subGroup.ID).
		SetName("OpenMo Go Pro").
		SetDescription("Best for daily coding").
		SetPrice(19.99).
		SetOriginalPrice(origPrice).
		SetCurrency("USD").
		SetValidityDays(30).
		SetValidityUnit("month").
		SetFeatures("5h burst $15\nMonthly $100").
		SetWaffoProductID("waffo_secret_prod_001").
		SetForSale(true).
		SetSortOrder(1).
		SetDisplayTags([]string{"recommended"}).
		SetVisibilityScope("all").
		Save(ctx)
	require.NoError(t, err)

	_, err = client.SubscriptionPlan.Create().
		SetGroupID(subGroup.ID).
		SetName("VIP Secret Plan").
		SetPrice(9.99).
		SetCurrency("USD").
		SetValidityDays(30).
		SetValidityUnit("month").
		SetForSale(true).
		SetSortOrder(2).
		SetVisibilityScope("users").
		SetVisibilityUserIds([]int64{vipUser.ID}).
		Save(ctx)
	require.NoError(t, err)

	settingRepo := publicPlansSettingRepoStub{
		values: map[string]string{
			service.SettingPaymentEnabled:           "true",
			service.SettingKeySubscriptionEnabled:   "true",
			service.SettingSubscriptionUSDToCNYRate: "7.2",
		},
	}
	settingSvc := service.NewSettingService(settingRepo, &config.Config{})
	configSvc := service.NewPaymentConfigService(client, settingRepo, nil)

	dsIn, dsOut := 2.8e-8, 4.2e-8
	gptIn, gptOut := 5e-7, 3e-6
	groupRepo := publicGroupsGroupRepoStub{
		groups: []service.Group{
			{
				ID:               subGroup.ID,
				Name:             subGroup.Name,
				Description:      *subGroup.Description,
				Platform:         service.PlatformComposite,
				SubscriptionType: service.SubscriptionTypeSubscription,
				Status:           service.StatusActive,
				RateMultiplier:   1.0,
				ModelPricing: []service.ChannelModelPricing{
					{
						Models:      []string{"deepseek-chat"},
						BillingMode: service.BillingModeToken,
						InputPrice:  &dsIn,
						OutputPrice: &dsOut,
					},
					{
						Models:      []string{"gpt-5.4"},
						BillingMode: service.BillingModeToken,
						InputPrice:  &gptIn,
						OutputPrice: &gptOut,
					},
				},
			},
		},
	}
	plazaSvc := service.NewModelPlazaService(publicGroupsChannelRepoStub{}, groupRepo, nil, nil, nil)
	h := ProvidePaymentHandler(nil, configSvc, plazaSvc, settingSvc)

	t.Run("anonymous sees only public plan with localized group info, included models, and no waffo_product_id leak", func(t *testing.T) {
		r := gin.New()
		r.GET("/api/v1/public/subscription-plans", h.GetPublicPlans)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/public/subscription-plans", nil)
		req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
		r.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		require.Equal(t, "private, no-store", w.Header().Get("Cache-Control"))
		require.Contains(t, w.Header().Values("Vary"), "Accept-Language")
		require.NotContains(t, w.Body.String(), "waffo_secret_prod_001")
		require.NotContains(t, w.Body.String(), "waffo_product_id")

		var resp struct {
			Code int `json:"code"`
			Data struct {
				SubscriptionEnabled      bool                     `json:"subscription_enabled"`
				PaymentEnabled           bool                     `json:"payment_enabled"`
				SubscriptionUSDToCNYRate float64                  `json:"subscription_usd_to_cny_rate"`
				Plans                    []publicSubscriptionPlan `json:"plans"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		require.Equal(t, 0, resp.Code)
		require.True(t, resp.Data.SubscriptionEnabled)
		require.True(t, resp.Data.PaymentEnabled)
		require.InDelta(t, 7.2, resp.Data.SubscriptionUSDToCNYRate, 1e-9)
		require.Len(t, resp.Data.Plans, 1)

		plan := resp.Data.Plans[0]
		require.Equal(t, "OpenMo Go Pro", plan.Name)
		require.Equal(t, "OpenMo Go 聚合池", plan.GroupName)
		require.Equal(t, "多模型聚合订阅池", plan.GroupDescription)
		require.True(t, plan.WaffoRecurring)
		require.True(t, plan.AllowBalanceOverflow)
		require.Equal(t, 5, plan.WindowHours)
		require.NotNil(t, plan.WindowLimitUSD)
		require.InDelta(t, 15.0, *plan.WindowLimitUSD, 1e-9)
		require.Equal(t, []string{"5h burst $15", "Monthly $100"}, plan.Features)
		require.Equal(t, []string{"recommended"}, plan.DisplayTags)
		require.Len(t, plan.Models, 2)
		require.Equal(t, "deepseek-chat", plan.Models[0].Name)
		require.Equal(t, service.PlatformDeepseek, plan.Models[0].Platform)
		require.NotNil(t, plan.Models[0].Pricing)
		require.InDelta(t, dsIn, *plan.Models[0].Pricing.InputPrice, 1e-12)
		require.Equal(t, "gpt-5.4", plan.Models[1].Name)
		require.Equal(t, service.PlatformOpenAI, plan.Models[1].Platform)
	})

	t.Run("authenticated targeted user also sees VIP plan", func(t *testing.T) {
		r := gin.New()
		r.GET("/api/v1/public/subscription-plans", func(c *gin.Context) {
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: vipUser.ID})
			h.GetPublicPlans(c)
		})

		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/public/subscription-plans", nil))
		require.Equal(t, http.StatusOK, w.Code)

		var resp struct {
			Data struct {
				Plans []publicSubscriptionPlan `json:"plans"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		require.Len(t, resp.Data.Plans, 2)
		require.Equal(t, "VIP Secret Plan", resp.Data.Plans[1].Name)
	})

	t.Run("returns empty list when subscription feature is disabled", func(t *testing.T) {
		disabledSettingSvc := service.NewSettingService(publicPlansSettingRepoStub{
			values: map[string]string{
				service.SettingPaymentEnabled:         "true",
				service.SettingKeySubscriptionEnabled: "false",
			},
		}, &config.Config{})
		disabledHandler := ProvidePaymentHandler(nil, configSvc, plazaSvc, disabledSettingSvc)

		r := gin.New()
		r.GET("/api/v1/public/subscription-plans", disabledHandler.GetPublicPlans)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/public/subscription-plans", nil))
		require.Equal(t, http.StatusOK, w.Code)

		var resp struct {
			Data struct {
				SubscriptionEnabled bool                     `json:"subscription_enabled"`
				Plans               []publicSubscriptionPlan `json:"plans"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		require.False(t, resp.Data.SubscriptionEnabled)
		require.Empty(t, resp.Data.Plans)
	})
}
