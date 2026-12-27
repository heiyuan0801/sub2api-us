//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type deepSeekToolsRoutingAccountRepoStub struct {
	AccountRepository
	accounts []Account
}

func (r *deepSeekToolsRoutingAccountRepoStub) ListSchedulableByGroupIDAndPlatform(_ context.Context, _ int64, platform string) ([]Account, error) {
	out := make([]Account, 0, len(r.accounts))
	for _, acc := range r.accounts {
		if acc.Platform == platform {
			out = append(out, acc)
		}
	}
	return out, nil
}

func (r *deepSeekToolsRoutingAccountRepoStub) ListSchedulableByGroupID(_ context.Context, _ int64) ([]Account, error) {
	return append([]Account(nil), r.accounts...), nil
}

func deepSeekToolsRoutingTestAccount(id int64, platform string, models ...string) Account {
	mapping := make(map[string]any, len(models))
	for _, model := range models {
		mapping[model] = model
	}
	return Account{
		ID:          id,
		Platform:    platform,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{"model_mapping": mapping},
	}
}

func TestPrepareDeepSeekToolsRoutingPrefersFlashFiltersAliasesAndAllowlist(t *testing.T) {
	groupID := int64(2)
	group := &Group{
		ID:       groupID,
		Platform: PlatformDeepseek,
		Status:   StatusActive,
		ModelAllowlist: GroupModelAllowlist{
			Enabled: true,
			Models:  []string{"deepseek-v4.1-flash", "deepseek-v4.1-pro"},
		},
	}
	repo := &deepSeekToolsRoutingAccountRepoStub{
		accounts: []Account{
			deepSeekToolsRoutingTestAccount(11, PlatformOpenAI, "deepseek-v4-flash"),
			deepSeekToolsRoutingTestAccount(12, PlatformDeepseek,
				"deepseek-v4.1-pro",
				"deepseek-v4.1-flash",
				"excluded-flash",
				"deepseek-search",
				"deepseek-fetch",
				"deepseek-ocr",
				"deepseek-tts",
				"deepseek-asr",
				DeepSeekToolsLabelSearch,
			),
		},
	}
	svc := &OpenAIGatewayService{accountRepo: repo}
	key := &APIKey{ID: 7, GroupID: &groupID, Group: group}

	prepared, models, err := svc.PrepareDeepSeekToolsRouting(context.Background(), key, "")
	require.NoError(t, err)
	require.Same(t, key, prepared)
	require.Equal(t, []string{"deepseek-v4.1-flash", "deepseek-v4.1-pro"}, models)

	// Explicit requested model bypasses catalog scan.
	_, explicit, err := svc.PrepareDeepSeekToolsRouting(context.Background(), key, "  deepseek-chat  ")
	require.NoError(t, err)
	require.Equal(t, []string{"deepseek-chat"}, explicit)

	// Non-DeepSeek group is rejected.
	openAIKey := &APIKey{ID: 8, GroupID: &groupID, Group: &Group{ID: groupID, Platform: PlatformOpenAI}}
	_, _, err = svc.PrepareDeepSeekToolsRouting(context.Background(), openAIKey, "")
	require.ErrorIs(t, err, ErrNoAvailableAccounts)
}

func TestGetAvailableModelsFiltersDeepSeekToolAliasesAndLabels(t *testing.T) {
	groupID := int64(42)
	repo := &deepSeekToolsRoutingAccountRepoStub{
		accounts: []Account{
			deepSeekToolsRoutingTestAccount(1, PlatformDeepseek,
				"deepseek-v4.1-flash",
				"deepseek-chat",
				"deepseek-search",
				"deepseek-fetch",
				"deepseek-ocr",
				"deepseek-tts",
				"deepseek-asr",
				DeepSeekToolsLabelSearch,
				DeepSeekToolsLabelFetch,
				DeepSeekToolsLabelOCR,
				DeepSeekToolsLabelTTS,
				DeepSeekToolsLabelASR,
			),
		},
	}
	gw := &GatewayService{accountRepo: repo}
	models := gw.GetAvailableModels(context.Background(), &groupID, PlatformDeepseek)
	require.Equal(t, []string{"deepseek-chat", "deepseek-v4.1-flash"}, models)
}
