//go:build unit

package service

import (
	"context"
	"database/sql"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/enttest"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func TestListModelsForSubscriptionGroups_AggregatesChannelsGroupPricingAndCompositeRoutes(t *testing.T) {
	channels := []Channel{
		plazaPricedChannel(1, "ch-deepseek", []int64{99}, PlatformDeepseek, "deepseek-chat", "deepseek-v3-extra"),
		plazaPricedChannel(2, "ch-kimi", []int64{99}, PlatformKimi, "kimi-k2.5", "kimi-k3"),
		plazaPricedChannel(3, "ch-anthropic", []int64{20}, PlatformAnthropic, "claude-sonnet-4-5", "claude-opus-4-6"),
	}

	dsIn, dsOut := 2.8e-8, 4.2e-8
	gptIn, gptOut := 5e-7, 3e-6
	groups := []Group{
		{
			ID:               10,
			Name:             "OpenMo Go Composite",
			Platform:         PlatformComposite,
			SubscriptionType: SubscriptionTypeSubscription,
			Status:           StatusActive,
			RateMultiplier:   1.0,
			ModelPricing: []ChannelModelPricing{
				{
					Models:      []string{"deepseek-chat", "glm-*"},
					BillingMode: BillingModeToken,
					InputPrice:  &dsIn,
					OutputPrice: &dsOut,
				},
				{
					Models:      []string{"gpt-5.4"},
					BillingMode: BillingModeToken,
					InputPrice:  &gptIn,
					OutputPrice: &gptOut,
				},
			},
		},
		{
			ID:               20,
			Name:             "Claude Sub With Allowlist",
			Platform:         PlatformAnthropic,
			SubscriptionType: SubscriptionTypeSubscription,
			Status:           StatusActive,
			RateMultiplier:   0.8,
			ModelAllowlist: GroupModelAllowlist{
				Enabled: true,
				Models:  []string{"claude-sonnet-4-5", "claude-haiku-4-5"},
			},
		},
	}

	routesByGroup := map[int64][]CompositeRouteSummary{
		10: {
			// Prefix already covered by deepseek-chat in group.ModelPricing → must NOT expand deepseek-v3-extra.
			{PublicModel: "deepseek-", MatchType: CompositeRouteMatchPrefix, TargetPlatform: PlatformDeepseek},
			// Prefix NOT covered yet → expands kimi-k2.5 & kimi-k3 from active channels.
			{PublicModel: "kimi-", MatchType: CompositeRouteMatchPrefix, TargetPlatform: PlatformKimi},
			// Exact route alias → added with target platform.
			{PublicModel: "openmo-coder", MatchType: CompositeRouteMatchExact, TargetPlatform: PlatformOpenAI, UpstreamModel: "gpt-5.4"},
		},
	}

	svc := newPlazaService(channels, groups, nil)
	got, err := svc.ListModelsForSubscriptionGroups(context.Background(), []int64{10, 20, 10}, routesByGroup)
	require.NoError(t, err)

	// Group 10: deepseek-chat (group.ModelPricing), gpt-5.4 (group.ModelPricing),
	// kimi-k2.5 & kimi-k3 (prefix route expansion), openmo-coder (exact route).
	// Wildcard glm-* is excluded; deepseek-v3-extra is NOT expanded because deepseek-chat already covers deepseek-.
	g10 := got[10]
	names10 := make([]string, 0, len(g10))
	byName10 := make(map[string]PlazaModel, len(g10))
	for _, m := range g10 {
		names10 = append(names10, m.Name)
		byName10[m.Name] = m
	}
	require.Equal(t, []string{"deepseek-chat", "gpt-5.4", "kimi-k2.5", "kimi-k3", "openmo-coder"}, names10)
	require.Equal(t, PlatformDeepseek, byName10["deepseek-chat"].Platform)
	require.NotNil(t, byName10["deepseek-chat"].Pricing)
	require.InDelta(t, dsIn, *byName10["deepseek-chat"].Pricing.InputPrice, 1e-12)
	require.Equal(t, PlatformOpenAI, byName10["gpt-5.4"].Platform)
	require.InDelta(t, gptIn, *byName10["gpt-5.4"].Pricing.InputPrice, 1e-12)
	require.Equal(t, PlatformKimi, byName10["kimi-k2.5"].Platform)
	require.Equal(t, PlatformOpenAI, byName10["openmo-coder"].Platform)
	// Alias openmo-coder falls back to upstream gpt-5.4 pricing when its own pricing is absent.
	require.NotNil(t, byName10["openmo-coder"].Pricing)
	require.InDelta(t, gptIn, *byName10["openmo-coder"].Pricing.InputPrice, 1e-12)

	// Group 20: claude-opus-4-6 filtered out by allowlist; claude-sonnet-4-5 kept from channel;
	// claude-haiku-4-5 added from concrete allowlist entry.
	g20 := got[20]
	names20 := make([]string, 0, len(g20))
	for _, m := range g20 {
		names20 = append(names20, m.Name)
		require.Equal(t, PlatformAnthropic, m.Platform)
	}
	require.Equal(t, []string{"claude-haiku-4-5", "claude-sonnet-4-5"}, names20)
}

func TestListPublicPlansForSale_VisibilityAndCompositeRoutes(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:public_plans_visibility?mode=memory&cache=shared")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = db.Exec("PRAGMA foreign_keys = ON")
	require.NoError(t, err)

	drv := entsql.OpenDB(dialect.SQLite, db)
	client := enttest.NewClient(t, enttest.WithOptions(dbent.Driver(drv)))
	t.Cleanup(func() { _ = client.Close() })

	user1, err := client.User.Create().
		SetEmail("vip@example.com").
		SetPasswordHash("hash").
		SetUsername("vip").
		Save(ctx)
	require.NoError(t, err)

	activeGroup, err := client.Group.Create().
		SetName("Composite Sub").
		SetDescription("Multi-model subscription").
		SetPlatform(PlatformComposite).
		SetSubscriptionType(SubscriptionTypeSubscription).
		SetStatus(StatusActive).
		SetRateMultiplier(1.0).
		Save(ctx)
	require.NoError(t, err)

	disabledGroup, err := client.Group.Create().
		SetName("Disabled Sub").
		SetPlatform(PlatformOpenAI).
		SetSubscriptionType(SubscriptionTypeSubscription).
		SetStatus(StatusDisabled).
		SetRateMultiplier(1.0).
		Save(ctx)
	require.NoError(t, err)

	// Public plan visible to everyone.
	publicPlan, err := client.SubscriptionPlan.Create().
		SetGroupID(activeGroup.ID).
		SetName("Public Pro").
		SetPrice(19.99).
		SetValidityDays(30).
		SetValidityUnit("month").
		SetForSale(true).
		SetSortOrder(1).
		SetVisibilityScope("all").
		Save(ctx)
	require.NoError(t, err)

	// Draft plan (not for sale).
	_, err = client.SubscriptionPlan.Create().
		SetGroupID(activeGroup.ID).
		SetName("Draft Plan").
		SetPrice(9.99).
		SetValidityDays(30).
		SetValidityUnit("month").
		SetForSale(false).
		SetSortOrder(2).
		SetVisibilityScope("all").
		Save(ctx)
	require.NoError(t, err)

	// User-targeted plan (hidden from anonymous, visible to user1).
	vipPlan, err := client.SubscriptionPlan.Create().
		SetGroupID(activeGroup.ID).
		SetName("VIP Plan").
		SetPrice(49.99).
		SetValidityDays(30).
		SetValidityUnit("month").
		SetForSale(true).
		SetSortOrder(3).
		SetVisibilityScope("users").
		SetVisibilityUserIds([]int64{user1.ID}).
		Save(ctx)
	require.NoError(t, err)

	// Group-targeted plan (hidden from anonymous).
	_, err = client.SubscriptionPlan.Create().
		SetGroupID(activeGroup.ID).
		SetName("Group Restricted").
		SetPrice(29.99).
		SetValidityDays(30).
		SetValidityUnit("month").
		SetForSale(true).
		SetSortOrder(4).
		SetVisibilityScope("groups").
		SetVisibilityGroupIds([]int64{activeGroup.ID}).
		Save(ctx)
	require.NoError(t, err)

	// For-sale plan on a disabled group (hidden from everyone).
	_, err = client.SubscriptionPlan.Create().
		SetGroupID(disabledGroup.ID).
		SetName("Disabled Group Plan").
		SetPrice(15.00).
		SetValidityDays(30).
		SetValidityUnit("month").
		SetForSale(true).
		SetSortOrder(5).
		SetVisibilityScope("all").
		Save(ctx)
	require.NoError(t, err)

	// Composite routes: 2 enabled (priority 20 and 10) + 1 disabled.
	_, err = client.CompositeModelRoute.Create().
		SetGroupID(activeGroup.ID).
		SetPublicModel("gpt-").
		SetMatchType(CompositeRouteMatchPrefix).
		SetTargetPlatform(PlatformOpenAI).
		SetPriority(20).
		SetEnabled(true).
		Save(ctx)
	require.NoError(t, err)
	_, err = client.CompositeModelRoute.Create().
		SetGroupID(activeGroup.ID).
		SetPublicModel("deepseek-chat").
		SetMatchType(CompositeRouteMatchExact).
		SetTargetPlatform(PlatformDeepseek).
		SetPriority(10).
		SetEnabled(true).
		Save(ctx)
	require.NoError(t, err)
	_, err = client.CompositeModelRoute.Create().
		SetGroupID(activeGroup.ID).
		SetPublicModel("disabled-model").
		SetMatchType(CompositeRouteMatchExact).
		SetTargetPlatform(PlatformOpenAI).
		SetPriority(5).
		SetEnabled(false).
		Save(ctx)
	require.NoError(t, err)

	cfgSvc := NewPaymentConfigService(client, nil, nil)

	// Anonymous sees ONLY publicPlan.
	guestPlans, err := cfgSvc.ListPublicPlansForSale(ctx, 0)
	require.NoError(t, err)
	require.Len(t, guestPlans, 1)
	require.Equal(t, publicPlan.ID, guestPlans[0].ID)

	// Targeted user1 sees publicPlan + vipPlan.
	userPlans, err := cfgSvc.ListPublicPlansForSale(ctx, user1.ID)
	require.NoError(t, err)
	require.Len(t, userPlans, 2)
	require.Equal(t, []int64{publicPlan.ID, vipPlan.ID}, []int64{userPlans[0].ID, userPlans[1].ID})

	// GroupInfoMap includes description.
	infoMap := cfgSvc.GetGroupInfoMap(ctx, guestPlans)
	require.Equal(t, "Multi-model subscription", infoMap[activeGroup.ID].Description)

	// Enabled composite routes sorted by priority asc; disabled excluded.
	routesMap, err := cfgSvc.ListEnabledCompositeRoutesByGroupIDs(ctx, []int64{activeGroup.ID, activeGroup.ID})
	require.NoError(t, err)
	require.Len(t, routesMap[activeGroup.ID], 2)
	require.Equal(t, "deepseek-chat", routesMap[activeGroup.ID][0].PublicModel)
	require.Equal(t, "gpt-", routesMap[activeGroup.ID][1].PublicModel)
}
