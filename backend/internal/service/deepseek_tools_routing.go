package service

import (
	"context"
	"sort"
	"strings"
)

var deepSeekToolsDefaultRoutingModels = []string{
	"deepseek-v4.1-flash",
	"deepseek-chat",
	"deepseek-reasoner",
}

// PrepareDeepSeekToolsRouting selects real DeepSeek catalog models for account
// scheduling (preferring "flash" models) so standalone tool endpoints — which
// carry no required model parameter — decouple account selection from the
// tool billing label ("deepseek-tools-*").
func (s *OpenAIGatewayService) PrepareDeepSeekToolsRouting(ctx context.Context, key *APIKey, requestedModel string) (*APIKey, []string, error) {
	if s == nil || key == nil || key.Group == nil || key.Group.Platform != PlatformDeepseek {
		return nil, nil, ErrNoAvailableAccounts
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	if requestedModel = strings.TrimSpace(requestedModel); requestedModel != "" {
		// The scheduler still enforces each selected group's model allowlist.
		return key, []string{requestedModel}, nil
	}

	accounts, err := s.deepSeekToolCatalogAccounts(ctx, key.GroupID)
	if err != nil {
		return nil, nil, err
	}

	candidates := collectDeepSeekToolRoutingModels(accounts, key.Group)
	if len(candidates) == 0 {
		return nil, nil, ErrNoAvailableAccounts
	}
	return key, candidates, nil
}

func (s *OpenAIGatewayService) deepSeekToolCatalogAccounts(ctx context.Context, groupID *int64) ([]Account, error) {
	if s.schedulerSnapshot != nil {
		accounts, _, err := s.schedulerSnapshot.ListSchedulableAccounts(ctx, groupID, PlatformDeepseek, true)
		if err != nil {
			return nil, err
		}
		return accounts, nil
	}
	if s.accountRepo != nil {
		if groupID != nil {
			return s.accountRepo.ListSchedulableByGroupIDAndPlatform(ctx, *groupID, PlatformDeepseek)
		}
		return s.accountRepo.ListSchedulableByPlatform(ctx, PlatformDeepseek)
	}
	return nil, ErrNoAvailableAccounts
}

func collectDeepSeekToolRoutingModels(accounts []Account, group *Group) []string {
	if len(accounts) == 0 {
		return nil
	}
	seen := make(map[string]struct{})
	var candidates []string
	hasUnmapped := false
	for i := range accounts {
		acc := &accounts[i]
		if acc.Platform != PlatformDeepseek || !acc.IsSchedulable() {
			continue
		}
		mapping := acc.GetModelMapping()
		if len(mapping) == 0 {
			hasUnmapped = true
			continue
		}
		for model := range mapping {
			model = strings.TrimSpace(model)
			if model == "" || IsDeepSeekToolModelOrAlias(model) {
				continue
			}
			if _, exists := seen[model]; exists {
				continue
			}
			seen[model] = struct{}{}
			candidates = append(candidates, model)
		}
	}
	if hasUnmapped {
		if group != nil && group.ModelAllowlistEnabled() {
			for _, raw := range group.ModelAllowlist.Models {
				model := strings.TrimSpace(raw)
				if model == "" || strings.Contains(model, "*") || IsDeepSeekToolModelOrAlias(model) {
					continue
				}
				if _, exists := seen[model]; exists {
					continue
				}
				seen[model] = struct{}{}
				candidates = append(candidates, model)
			}
		}
		for _, model := range deepSeekToolsDefaultRoutingModels {
			if _, exists := seen[model]; exists {
				continue
			}
			seen[model] = struct{}{}
			candidates = append(candidates, model)
		}
	}

	sort.SliceStable(candidates, func(i, j int) bool {
		a, b := strings.TrimSpace(candidates[i]), strings.TrimSpace(candidates[j])
		aFlash := strings.Contains(strings.ToLower(a), "flash")
		bFlash := strings.Contains(strings.ToLower(b), "flash")
		if aFlash != bFlash {
			return aFlash
		}
		return a < b
	})

	if group == nil || !group.ModelAllowlistEnabled() {
		return candidates
	}
	allowed := make([]string, 0, len(candidates))
	for _, model := range candidates {
		if group.ModelAllowlist.Allows(model) {
			allowed = append(allowed, model)
		}
	}
	return allowed
}
