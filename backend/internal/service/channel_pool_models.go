package service

import (
	"sort"
	"strings"
)

// CollectPoolModelsForPlatform extracts the deduplicated, sorted list of model
// names configured across non-disabled accounts in the pool for a given platform.
// It honors mixed-scheduling accounts (e.g. Antigravity accounts contributing
// Gemini or Claude models) and Ollama Cloud's extra.allowed_models list.
func CollectPoolModelsForPlatform(accounts []Account, platform string) ([]string, int) {
	normalizedPlatform := strings.ToLower(strings.TrimSpace(platform))
	modelSet := make(map[string]struct{})
	matchedAccounts := 0

	for i := range accounts {
		acc := &accounts[i]
		if acc.Status == StatusDisabled {
			continue
		}
		accPlatform := strings.ToLower(strings.TrimSpace(acc.Platform))
		isDirectPlatform := accPlatform == normalizedPlatform
		if !isDirectPlatform && !mixedListingAccountAllowed(normalizedPlatform, acc) {
			continue
		}
		matchedAccounts++

		addModel := func(raw string) {
			model := strings.TrimSpace(raw)
			if model == "" {
				return
			}
			if !isDirectPlatform && !mixedListingModelAllowed(normalizedPlatform, model) {
				return
			}
			modelSet[model] = struct{}{}
		}

		mapping := acc.GetModelMapping()
		if len(mapping) > 0 {
			for model := range mapping {
				addModel(model)
			}
		} else if acc.IsOllamaCloud() {
			for _, model := range ollamaCloudOutboundModelNames(acc) {
				addModel(model)
			}
		}

		// Also include any upstream-synced model metadata keys when an account
		// has not narrowed its model list via an explicit mapping.
		if len(mapping) == 0 && acc.Extra != nil {
			if metaMap, ok := acc.Extra["upstream_model_metadata"].(map[string]any); ok {
				for model := range metaMap {
					addModel(model)
				}
			}
		}
	}

	models := make([]string, 0, len(modelSet))
	for model := range modelSet {
		models = append(models, model)
	}
	sort.Strings(models)
	return models, matchedAccounts
}
