package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPublicSEOPricingAndMultilingualSSRParity(t *testing.T) {
	seo := NewPublicSEO(func(context.Context) (PublicSEOSettings, error) {
		return PublicSEOSettings{
			SiteName:     "OpenMo",
			FrontendURL:  "https://openmo.dev",
			MarketPublic: true,
		}, nil
	}, "https://openmo.dev", nil, nil)

	cases := []struct {
		name        string
		target      string
		wantLang    string
		wantOGLoc   string
		wantDesc    string
		wantHeading string
	}{
		{
			name:        "model-plaza EN",
			target:      "/model-plaza",
			wantLang:    "en",
			wantOGLoc:   "en_US",
			wantDesc:    "Compare live unified AI API input, output, and cache token prices across public models — transparent 1:1 USD pay-as-you-go rates, real-time discounts, and Zero Data Retention.",
			wantHeading: "Model Market",
		},
		{
			name:        "model-market alias EN",
			target:      "/model-market",
			wantLang:    "en",
			wantOGLoc:   "en_US",
			wantDesc:    "Compare live unified AI API input, output, and cache token prices across public models — transparent 1:1 USD pay-as-you-go rates, real-time discounts, and Zero Data Retention.",
			wantHeading: "Model Market",
		},
		{
			name:        "model-plaza ZH",
			target:      "/model-plaza?lang=zh",
			wantLang:    "zh-Hans",
			wantOGLoc:   "zh_CN",
			wantDesc:    "实时对比公开模型的统一 AI API 输入、输出与缓存 Token 单价，公开透明 1:1 美元按量计费与折扣倍率。",
			wantHeading: "模型市场",
		},
		{
			name:        "model-market alias ZH",
			target:      "/model-market?lang=zh",
			wantLang:    "zh-Hans",
			wantOGLoc:   "zh_CN",
			wantDesc:    "实时对比公开模型的统一 AI API 输入、输出与缓存 Token 单价，公开透明 1:1 美元按量计费与折扣倍率。",
			wantHeading: "模型市场",
		},
		{
			name:        "model-plaza JA",
			target:      "/model-plaza?lang=ja",
			wantLang:    "ja",
			wantOGLoc:   "ja_JP",
			wantDesc:    "公開 AI モデルの入力・出力・キャッシュトークン単価を比較できます。ログインするとアカウントのグループで利用可能なモデルとレートを確認できます。",
			wantHeading: "モデルマーケット",
		},
		{
			name:        "model-plaza FR",
			target:      "/model-plaza?lang=fr",
			wantLang:    "fr",
			wantOGLoc:   "fr_FR",
			wantDesc:    "Comparez les tarifs des jetons d’entrée, de sortie et de cache des modèles d’IA publics. Connectez-vous pour voir les modèles et tarifs disponibles pour votre compte.",
			wantHeading: "Catalogue des modèles",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.target, nil)
			meta, ok := seo.PageMetadata(req)
			require.True(t, ok)
			require.False(t, meta.NoIndex)
			require.Equal(t, tc.wantLang, meta.Language)
			require.Equal(t, tc.wantDesc, meta.Description)
			require.NotNil(t, meta.OpenGraph)
			require.Equal(t, tc.wantOGLoc, meta.OpenGraph.Locale)

			// Verify JSON-LD CollectionPage carries identical description
			var doc struct {
				Graph []map[string]any `json:"@graph"`
			}
			require.NoError(t, json.Unmarshal(meta.Structured, &doc))
			require.GreaterOrEqual(t, len(doc.Graph), 2)
			require.Equal(t, "CollectionPage", doc.Graph[1]["@type"])
			require.Equal(t, tc.wantDesc, doc.Graph[1]["description"])

			// Verify SSR shell hero heading & subtitle match meta description 1:1
			require.Contains(t, meta.BodyHTML, `data-ssr-shell="model-plaza"`)
			require.Contains(t, meta.BodyHTML, `<h1>`+tc.wantHeading+`</h1>`)
			require.Contains(t, meta.BodyHTML, `<p>`+tc.wantDesc+`</p>`)
		})
	}
}

func TestPublicSEOLanguagesNoStaleMarketClaimsAndCompleteSSRCopy(t *testing.T) {
	require.Len(t, seoLanguages, 9)

	staleSubstrings := []string{
		"Claude",
		"GPT",
		"Gemini",
	}

	for _, lang := range seoLanguages {
		t.Run(lang.code, func(t *testing.T) {
			require.NotEmpty(t, lang.market.title)
			require.NotEmpty(t, lang.market.description)
			for _, forbidden := range staleSubstrings {
				require.NotContains(t, lang.market.description, forbidden, "market.description for %s must not claim live %s quotes", lang.code, forbidden)
			}

			// Verify localized SSR headings & table headers exist for every locale
			require.NotEmpty(t, lang.ssr.capabilitiesHeading)
			require.NotEmpty(t, lang.ssr.featuredHeading)
			require.NotEmpty(t, lang.ssr.faqHeading)
			require.NotEmpty(t, lang.ssr.publicModelsHeading)
			require.NotEmpty(t, lang.ssr.colModel)
			require.NotEmpty(t, lang.ssr.colProvider)
			require.NotEmpty(t, lang.ssr.colOfficialPrice)
			require.NotEmpty(t, lang.ssr.colDiscountedPrice)
			require.NotEmpty(t, lang.ssr.colSavings)
			if lang.code != "en" {
				require.NotEqual(t, "Key Capabilities", lang.ssr.capabilitiesHeading)
				require.NotEqual(t, "Public AI Models & Pricing", lang.ssr.publicModelsHeading)
			}
		})
	}
}

func TestPublicSEOHomeJapaneseLocalization(t *testing.T) {
	seo := NewPublicSEO(func(context.Context) (PublicSEOSettings, error) {
		return PublicSEOSettings{
			SiteName:     "OpenMo",
			FrontendURL:  "https://openmo.dev",
			MarketPublic: true,
		}, nil
	}, "https://openmo.dev", nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/home?lang=ja", nil)
	meta, ok := seo.PageMetadata(req)
	require.True(t, ok)
	require.False(t, meta.NoIndex)
	require.Equal(t, "ja", meta.Language)
	require.NotNil(t, meta.OpenGraph)
	require.Equal(t, "ja_JP", meta.OpenGraph.Locale)
	require.True(t, strings.Contains(meta.Title, "統合AI APIゲートウェイ"))
	require.Equal(t, "https://openmo.dev/home?lang=ja", meta.Canonical)
}
