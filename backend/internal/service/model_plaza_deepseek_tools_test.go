//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestListPlazaGroups_DeepSeekEmitsFiveToolsAndFiltersShortAliases(t *testing.T) {
	searchOverride := 8.0
	freeFetch := 0.0
	ocrOverride := 2.5
	channels := []Channel{{
		ID: 1, Name: "ds-ch", Status: StatusActive, GroupIDs: []int64{10},
		ModelPricing: []ChannelModelPricing{
			{
				Platform: PlatformDeepseek,
				Models:   []string{"deepseek-chat", "deepseek-search", "deepseek-fetch", "deepseek-ocr", "deepseek-tts", "deepseek-asr"},
				BillingMode: BillingModeToken,
				InputPrice:  testPtrFloat64(0.28e-6),
				OutputPrice: testPtrFloat64(0.42e-6),
			},
			{
				Platform:        PlatformDeepseek,
				Models:          []string{DeepSeekToolsLabelTTS},
				BillingMode:     BillingModePerRequest,
				PerRequestPrice: testPtrFloat64(180.0),
			},
		},
	}}
	groups := []Group{{
		ID:                  10,
		Name:                "ds-main",
		Platform:            PlatformDeepseek,
		RateMultiplier:      2.0,
		ToolRateIndependent: true,
		ToolRateMultiplier:  0.8,
		SearchPricePer1k:    &searchOverride,
		FetchPricePer1k:     &freeFetch,
		OCRPricePer1kPages:  &ocrOverride,
	}}

	svc := newPlazaServiceWithBilling(channels, groups, map[int64]string{10: PlatformDeepseek}, nil)
	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, out, 1)

	pg := out[0]
	require.True(t, pg.ToolRateIndependent)
	require.InDelta(t, 0.8, pg.ToolRateMultiplier, 1e-12)

	byName := plazaModelsByName(pg.Models)
	// Non-official short aliases must never surface in Model Plaza.
	for _, alias := range []string{"deepseek-search", "deepseek-fetch", "deepseek-ocr", "deepseek-tts", "deepseek-asr"} {
		_, exists := byName[alias]
		require.Falsef(t, exists, "short alias %q must be filtered out", alias)
	}
	require.Contains(t, byName, "deepseek-chat")

	// All 5 canonical deepseek-tools-* entries must be emitted with exact unit prices & official reference.
	want := []struct {
		label         string
		unitPrice     float64
		officialPrice float64
	}{
		{label: DeepSeekToolsLabelSearch, unitPrice: 0.008, officialPrice: 0.005},
		{label: DeepSeekToolsLabelFetch, unitPrice: 0.0, officialPrice: 0.005},
		{label: DeepSeekToolsLabelOCR, unitPrice: 0.0025, officialPrice: 0.0015},
		{label: DeepSeekToolsLabelTTS, unitPrice: 180.0, officialPrice: 300.0},
		{label: DeepSeekToolsLabelASR, unitPrice: 0.78, officialPrice: 0.78},
	}
	for _, tc := range want {
		m, ok := byName[tc.label]
		require.Truef(t, ok, "missing DeepSeek tool %s in Model Plaza", tc.label)
		require.Equal(t, PlatformDeepseek, m.Platform)
		require.NotNil(t, m.Pricing)
		require.Equal(t, BillingModePerRequest, m.Pricing.BillingMode)
		require.NotNil(t, m.Pricing.PerRequestPrice)
		require.InDelta(t, tc.unitPrice, *m.Pricing.PerRequestPrice, 1e-12, "unit price mismatch for %s", tc.label)

		require.NotNil(t, m.OfficialPricing)
		require.NotNil(t, m.OfficialPricing.PerRequestPrice)
		require.InDelta(t, tc.officialPrice, *m.OfficialPricing.PerRequestPrice, 1e-12, "official price mismatch for %s", tc.label)
		require.Nil(t, m.OfficialPricing.InputPrice, "tool official pricing must not leak token prices")
	}
}

func TestListPlazaGroups_NonDeepSeekGroupDoesNotEmitDeepSeekTools(t *testing.T) {
	channels := []Channel{
		plazaPricedChannel(1, "openai-ch", []int64{10}, PlatformOpenAI, "gpt-5"),
	}
	groups := []Group{{ID: 10, Name: "openai", Platform: PlatformOpenAI, RateMultiplier: 1}}
	svc := newPlazaServiceWithBilling(channels, groups, map[int64]string{10: PlatformOpenAI}, nil)

	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, out, 1)
	require.Len(t, out[0].Models, 1)
	require.Equal(t, "gpt-5", out[0].Models[0].Name)
}

func TestListPlazaGroups_CompositeGroupFiltersDeepSeekShortAliasesWithoutAddingStandaloneTools(t *testing.T) {
	channels := []Channel{{
		ID: 1, Name: "comp-ch", Status: StatusActive, GroupIDs: []int64{20},
		ModelPricing: []ChannelModelPricing{{
			Platform:    PlatformDeepseek,
			Models:      []string{"deepseek-chat", "deepseek-search", "deepseek-ocr"},
			BillingMode: BillingModeToken,
			InputPrice:  testPtrFloat64(0.28e-6),
		}},
	}}
	groups := []Group{{ID: 20, Name: "comp", Platform: PlatformComposite, RateMultiplier: 1}}
	svc := newPlazaServiceWithBilling(channels, groups, map[int64]string{20: PlatformComposite}, nil)

	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, out, 1)
	byName := plazaModelsByName(out[0].Models)
	require.Contains(t, byName, "deepseek-chat")
	require.NotContains(t, byName, "deepseek-search")
	require.NotContains(t, byName, "deepseek-ocr")
	require.NotContains(t, byName, DeepSeekToolsLabelSearch)
}

func TestListPlazaGroups_DeepSeekPerGroupToolEnablementFiltering(t *testing.T) {
	// Shared active channel bound to 3 DeepSeek groups, including an explicit
	// per_request pricing card for deepseek-tools-tts and deepseek-tools-search.
	channels := []Channel{{
		ID: 1, Name: "ds-shared", Status: StatusActive, GroupIDs: []int64{10, 11, 12},
		ModelPricing: []ChannelModelPricing{
			{
				Platform:    PlatformDeepseek,
				Models:      []string{"deepseek-chat"},
				BillingMode: BillingModeToken,
				InputPrice:  testPtrFloat64(0.28e-6),
				OutputPrice: testPtrFloat64(0.42e-6),
			},
			{
				Platform:        PlatformDeepseek,
				Models:          []string{DeepSeekToolsLabelSearch, DeepSeekToolsLabelTTS},
				BillingMode:     BillingModePerRequest,
				PerRequestPrice: testPtrFloat64(0.005),
			},
		},
	}}
	groups := []Group{
		{
			ID:                   10,
			Name:                 "ds-search-only",
			Platform:             PlatformDeepseek,
			RateMultiplier:       0.35,
			EnabledDeepSeekTools: []string{DeepSeekToolsLabelSearch, DeepSeekToolsLabelFetch},
		},
		{
			ID:                   11,
			Name:                 "ds-tools-disabled",
			Platform:             PlatformDeepseek,
			RateMultiplier:       0.20,
			EnabledDeepSeekTools: []string{}, // explicit empty slice -> all disabled
		},
		{
			ID:                   12,
			Name:                 "ds-default-all",
			Platform:             PlatformDeepseek,
			RateMultiplier:       0.45,
			EnabledDeepSeekTools: nil, // nil -> legacy default all 5 enabled
		},
	}

	svc := newPlazaServiceWithBilling(channels, groups, map[int64]string{
		10: PlatformDeepseek,
		11: PlatformDeepseek,
		12: PlatformDeepseek,
	}, nil)

	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, out, 3)

	byGroupID := make(map[int64]PlazaGroup, len(out))
	for _, pg := range out {
		byGroupID[pg.ID] = pg
	}

	// Group 10: only search + fetch (plus deepseek-chat); tts/ocr/asr must NOT leak from shared channel.
	g10 := plazaModelsByName(byGroupID[10].Models)
	require.Contains(t, g10, "deepseek-chat")
	require.Contains(t, g10, DeepSeekToolsLabelSearch)
	require.Contains(t, g10, DeepSeekToolsLabelFetch)
	require.NotContains(t, g10, DeepSeekToolsLabelOCR)
	require.NotContains(t, g10, DeepSeekToolsLabelTTS)
	require.NotContains(t, g10, DeepSeekToolsLabelASR)

	// Group 11: all 5 tools disabled (even though channel has pricing cards for search & tts).
	g11 := plazaModelsByName(byGroupID[11].Models)
	require.Contains(t, g11, "deepseek-chat")
	for _, toolModel := range DeepSeekToolCatalogOrder {
		require.NotContains(t, g11, toolModel, "disabled group must not expose %s", toolModel)
	}

	// Group 12: nil EnabledDeepSeekTools keeps legacy default of all 5 tools.
	g12 := plazaModelsByName(byGroupID[12].Models)
	require.Contains(t, g12, "deepseek-chat")
	for _, toolModel := range DeepSeekToolCatalogOrder {
		require.Contains(t, g12, toolModel, "default nil group must expose %s", toolModel)
	}
}
