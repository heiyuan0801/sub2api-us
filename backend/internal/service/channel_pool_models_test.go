//go:build unit

package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCollectPoolModelsForPlatform(t *testing.T) {
	t.Run("collects deduplicated sorted models from active accounts and skips disabled", func(t *testing.T) {
		accounts := []Account{
			{
				ID:       1,
				Platform: PlatformAnthropic,
				Status:   StatusActive,
				Credentials: map[string]any{
					"model_mapping": map[string]any{
						"claude-opus-4-7":   "claude-opus-4-7",
						"claude-fable-5":    "claude-fable-5",
						"claude-sonnet-5-5": "claude-sonnet-5-5",
					},
				},
			},
			{
				ID:       2,
				Platform: PlatformAnthropic,
				Status:   StatusError, // transiently errored accounts are still part of the pool
				Credentials: map[string]any{
					"model_mapping": map[string]any{
						"claude-fable-5":   "claude-fable-5",
						"claude-haiku-4-5": "claude-haiku-4-5",
					},
				},
			},
			{
				ID:       3,
				Platform: PlatformAnthropic,
				Status:   StatusDisabled,
				Credentials: map[string]any{
					"model_mapping": map[string]any{
						"claude-disabled-only": "claude-disabled-only",
					},
				},
			},
			{
				ID:       4,
				Platform: PlatformOpenAI,
				Status:   StatusActive,
				Credentials: map[string]any{
					"model_mapping": map[string]any{
						"gpt-5": "gpt-5",
					},
				},
			},
		}

		models, matched := CollectPoolModelsForPlatform(accounts, PlatformAnthropic)
		require.Equal(t, 2, matched)
		require.Equal(t, []string{
			"claude-fable-5",
			"claude-haiku-4-5",
			"claude-opus-4-7",
			"claude-sonnet-5-5",
		}, models)
	})

	t.Run("includes ollama_cloud extra.allowed_models and upstream metadata", func(t *testing.T) {
		accounts := []Account{
			{
				ID:       10,
				Platform: PlatformOllamaCloud,
				Status:   StatusActive,
				Extra: map[string]any{
					OllamaCloudAllowedModelsExtraKey: []any{"qwen3-coder:480b", "deepseek-v3.1:671b"},
				},
			},
			{
				ID:       11,
				Platform: PlatformOllamaCloud,
				Status:   StatusActive,
				Extra: map[string]any{
					"upstream_model_metadata": map[string]any{
						"llama4:scout": map[string]any{"context_window": 131072},
					},
				},
			},
		}

		models, matched := CollectPoolModelsForPlatform(accounts, PlatformOllamaCloud)
		require.Equal(t, 2, matched)
		require.Equal(t, []string{
			"deepseek-v3.1:671b",
			"llama4:scout",
			"qwen3-coder:480b",
		}, models)
	})

	t.Run("filters mixed-scheduling antigravity models to target platform", func(t *testing.T) {
		accounts := []Account{
			{
				ID:       20,
				Platform: PlatformAntigravity,
				Status:   StatusActive,
				Extra:    map[string]any{"mixed_scheduling": true},
				Credentials: map[string]any{
					"model_mapping": map[string]any{
						"gemini-2.5-pro":   "gemini-2.5-pro",
						"claude-sonnet-4":  "claude-sonnet-4",
					},
				},
			},
		}

		geminiModels, matched := CollectPoolModelsForPlatform(accounts, PlatformGemini)
		require.Equal(t, 1, matched)
		require.Contains(t, geminiModels, "gemini-2.5-pro")
		require.NotContains(t, geminiModels, "claude-sonnet-4")
	})
}
