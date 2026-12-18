//go:build unit

package admin

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestAffiliateFixedRewardsSettings(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{})
	rewards := service.AffiliateFixedRewards{
		Signup:      service.AffiliateRewardPair{Inviter: 0.29, Invitee: 2},
		Recharge:    service.AffiliateRewardPair{Inviter: 3, Invitee: 0.01},
		MinRecharge: 5, EveryRecharge: true,
	}
	rec := doUpdateSettings(t, h, map[string]any{"affiliate_enabled": true, "affiliate_fixed_rewards": rewards}, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	var result struct {
		Data struct {
			Rewards service.AffiliateFixedRewards `json:"affiliate_fixed_rewards"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &result))
	require.Equal(t, rewards, result.Data.Rewards)
	saved, err := json.Marshal(rewards)
	require.NoError(t, err)
	require.JSONEq(t, string(saved), repo.values[service.SettingKeyAffiliateFixedRewards])
	rec = doUpdateSettings(t, h, map[string]any{"site_name": "New name"}, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, string(saved), repo.values[service.SettingKeyAffiliateFixedRewards])
	for _, invalid := range []float64{-1, 0.001, 1000000.01} {
		rewards.Signup.Invitee = invalid
		rec = doUpdateSettings(t, h, map[string]any{"affiliate_fixed_rewards": rewards}, nil)
		require.Equal(t, http.StatusBadRequest, rec.Code)
		require.JSONEq(t, string(saved), repo.values[service.SettingKeyAffiliateFixedRewards])
	}
}
