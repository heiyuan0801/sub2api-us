package service

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFestivalPricingAndWindow(t *testing.T) {
	c := ChristmasPreset()
	require.False(t, c.Active(c.StartsAt))
	c.Enabled = true
	require.True(t, c.Active(c.StartsAt))
	require.False(t, c.Active(c.EndsAt))
	c.Ops = DefaultFestivalOptions()
	c.StartsAt = time.Now().Add(-time.Hour)
	c.EndsAt = time.Now().Add(time.Hour)
	require.NoError(t, c.Validate())
	raw, err := json.Marshal(c)
	require.NoError(t, err)
	repo := &paymentConfigSettingRepoStub{values: map[string]string{
		FestivalSettingKey: string(raw), SettingRechargeBonusTiers: `[{"min_amount":10,"bonus_percent":2}]`,
		SettingFirstRechargeBonusEnabled: "true", SettingFirstRechargeBonusAmount: "1",
	}}
	svc := &PaymentConfigService{settingRepo: repo}
	ctx := context.Background()
	daily, err := svc.GetPaymentConfig(ctx)
	require.NoError(t, err)
	require.True(t, daily.FirstRechargeBonusEnabled)
	require.Equal(t, 2.0, daily.RechargeBonusTiers[0].BonusPercent)
	cfg, err := svc.GetCheckoutConfig(ctx)
	require.NoError(t, err)
	require.False(t, cfg.FirstRechargeBonusEnabled)
	require.NotNil(t, cfg.festival)
	for cost, expected := range map[float64]float64{9: 0, 10: .5, 30: 3, 50: 7.5, 100: 20, 300: 75} {
		require.Equal(t, expected, quoteRechargeBonus(cfg, cost, "USD").Bonus)
	}
	c.EndsAt = time.Now().Add(-time.Minute)
	raw, err = json.Marshal(c)
	require.NoError(t, err)
	repo.values[FestivalSettingKey] = string(raw)
	restored, err := svc.GetCheckoutConfig(ctx)
	require.NoError(t, err)
	require.Equal(t, daily, restored)
}

func TestFestivalInvalidConfig(t *testing.T) {
	for _, change := range []func(*FestivalConfig){
		func(c *FestivalConfig) { c.Key = "../" },
		func(c *FestivalConfig) { c.EndsAt = c.StartsAt },
		func(c *FestivalConfig) { c.DailyCents = 0 },
		func(c *FestivalConfig) { c.DailyCents = c.TotalCents + 1 },
		func(c *FestivalConfig) { c.Activities.Wheel.Prizes[0].Weight = 0 },
		func(c *FestivalConfig) { c.Activities.CheckIn.MaxRewardCents = 1 },
		func(c *FestivalConfig) { c.Rewards.Signup.Invitee = -1 },
		func(c *FestivalConfig) { c.Tiers = append(c.Tiers, c.Tiers[0]) },
	} {
		c := ChristmasPreset()
		change(&c)
		require.Error(t, c.Validate())
	}
}

func TestFestivalAPICallConfig(t *testing.T) {
	require.Equal(t, 2, DefaultFestivalOptions().APICall)
	for raw, want := range map[string]int{
		`{"image":2,"video":3,"login":1}`:    2,
		`{"image":0,"video":3,"login":1}`:    3,
		`{"image":0,"video":0,"login":1}`:    0,
		`{"api_call":0,"image":2,"login":1}`: 0,
		`{"api_call":7,"login":1}`:           7,
	} {
		var o FestivalOptions
		require.NoError(t, json.Unmarshal([]byte(raw), &o))
		require.Equal(t, want, o.APICall)
		require.Equal(t, 1, o.Login)
		b, err := json.Marshal(o)
		require.NoError(t, err)
		require.NotContains(t, string(b), `"video":`)
		require.NotContains(t, string(b), `"image":`)
		var back FestivalOptions
		require.NoError(t, json.Unmarshal(b, &back))
		require.Equal(t, o, back)
	}
}

func TestFestivalShareValidation(t *testing.T) {
	c := ChristmasPreset()
	c.Ops.Social = nil
	require.NoError(t, c.Validate())
	require.False(t, c.Ops.Social.BoostEnabled || c.Ops.Social.CutEnabled)
	for _, change := range []func(*FestivalSocial){
		func(s *FestivalSocial) { s.BoostStars = 0 },
		func(s *FestivalSocial) { s.BoostLimit = 1001 },
		func(s *FestivalSocial) { s.HelpLimit = 0 },
		func(s *FestivalSocial) { s.CutMin = 0 },
		func(s *FestivalSocial) { s.CutMax = 200 },
		func(s *FestivalSocial) { s.CutMin = 40 },
		func(s *FestivalSocial) { s.CutCents = c.DailyCents + 1 },
	} {
		s := defaultFestivalSocial()
		s.BoostEnabled, s.CutEnabled = true, true
		c.Ops.Social = s
		require.NoError(t, c.Validate())
		change(s)
		require.Error(t, c.Validate())
	}
}
