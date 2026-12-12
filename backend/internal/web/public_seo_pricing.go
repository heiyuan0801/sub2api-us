package web

import (
	"fmt"
	"html"
	"net/url"
	"sort"
	"strings"
	"time"
)

const seoPricingPrefix = "/pricing/"

type seoProviderHubLink struct {
	Slug        string
	DisplayName string
	ModelCount  int
	MaxSavings  int
}

type seoProviderPricingHub struct {
	Slug           string
	DisplayName    string
	Models         []PublicModelCatalogEntry
	MaxSavings     int
	LowestInput    *float64
	LowestOutput   *float64
	OtherProviders []seoProviderHubLink
}

func seoNormalizeProviderSlug(raw string) string {
	decoded, err := url.PathUnescape(strings.TrimSpace(raw))
	if err != nil {
		decoded = strings.TrimSpace(raw)
	}
	slug := strings.ToLower(strings.Trim(decoded, "/"))
	switch slug {
	case "claude":
		return "anthropic"
	case "gpt":
		return "openai"
	case "glm":
		return "zhipu"
	case "moonshot":
		return "kimi"
	case "google":
		return "gemini"
	case "xai":
		return "grok"
	case "dashscope", "happywan":
		return "qwen"
	default:
		return slug
	}
}

func seoProviderPricingPath(platform string) string {
	slug := seoNormalizeProviderSlug(platform)
	if slug == "" {
		return seoMarketPath
	}
	return seoPricingPrefix + url.PathEscape(slug)
}

func seoProviderHubLabel(platform string) string {
	switch seoNormalizeProviderSlug(platform) {
	case "anthropic":
		return "Anthropic Claude"
	case "openai":
		return "OpenAI"
	case "deepseek":
		return "DeepSeek"
	case "zhipu":
		return "Zhipu GLM"
	case "kimi":
		return "Kimi"
	case "minimax":
		return "MiniMax"
	case "gemini":
		return "Google Gemini"
	case "grok":
		return "xAI Grok"
	case "qwen":
		return "Qwen"
	default:
		return seoProviderDisplayName(platform)
	}
}

func seoAllProviderPricingHubs(catalog []PublicModelCatalogEntry) []seoProviderHubLink {
	bySlug := make(map[string]*seoProviderHubLink)
	for _, m := range catalog {
		slug := seoNormalizeProviderSlug(m.Platform)
		if slug == "" {
			continue
		}
		link, ok := bySlug[slug]
		if !ok {
			link = &seoProviderHubLink{
				Slug:        slug,
				DisplayName: seoProviderHubLabel(slug),
			}
			bySlug[slug] = link
		}
		link.ModelCount++
		if pct := seoModelSavingsPercent(m); pct > link.MaxSavings {
			link.MaxSavings = pct
		}
	}
	out := make([]seoProviderHubLink, 0, len(bySlug))
	for _, item := range bySlug {
		out = append(out, *item)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Slug < out[j].Slug
	})
	return out
}

func seoBuildProviderPricingHub(catalog []PublicModelCatalogEntry, rawSlug string) (*seoProviderPricingHub, bool) {
	target := seoNormalizeProviderSlug(rawSlug)
	if target == "" || strings.Contains(target, "/") {
		return nil, false
	}
	var models []PublicModelCatalogEntry
	hub := &seoProviderPricingHub{
		Slug:        target,
		DisplayName: seoProviderHubLabel(target),
	}
	for _, m := range catalog {
		if seoNormalizeProviderSlug(m.Platform) != target {
			continue
		}
		models = append(models, m)
		if pct := seoModelSavingsPercent(m); pct > hub.MaxSavings {
			hub.MaxSavings = pct
		}
		if m.InputPrice != nil && *m.InputPrice > 0 {
			if hub.LowestInput == nil || *m.InputPrice < *hub.LowestInput {
				hub.LowestInput = seoCloneFloatPtr(m.InputPrice)
			}
		}
		if m.OutputPrice != nil && *m.OutputPrice > 0 {
			if hub.LowestOutput == nil || *m.OutputPrice < *hub.LowestOutput {
				hub.LowestOutput = seoCloneFloatPtr(m.OutputPrice)
			}
		}
	}
	if len(models) == 0 {
		return nil, false
	}
	sort.Slice(models, func(i, j int) bool {
		return strings.ToLower(models[i].Name) < strings.ToLower(models[j].Name)
	})
	hub.Models = models
	for _, sibling := range seoAllProviderPricingHubs(catalog) {
		if sibling.Slug != target {
			hub.OtherProviders = append(hub.OtherProviders, sibling)
		}
	}
	return hub, true
}

type seoProviderPricingLocaleCopy struct {
	titleWithSavingsFmt string // provider, maxSavings
	titlePlainFmt       string // provider
	descWithSavingsFmt  string // provider, count, maxSavings, lowestIn
	descPlainFmt        string // provider, count
	h1Fmt               string // provider
	tableHeading        string
	colModel            string
	colOfficial         string
	colGateway          string
	colCacheRead        string
	colSavings          string
	updatedBadgeFmt     string // YYYY-MM-DD
	modelsBadgeFmt      string // count
	saveUpToBadgeFmt    string // maxSavings
	otherHubsHeading    string
	providerHubLinkFmt  string // provider
	allHubsHeading      string
}

var seoProviderPricingCopyByLang = map[string]seoProviderPricingLocaleCopy{
	"en": {
		titleWithSavingsFmt: "%s API Pricing — Compare Token Costs & Save up to %d%%",
		titlePlainFmt:       "%s API Pricing — Compare Live Token Costs & Models",
		descWithSavingsFmt:  "Compare live %s API pricing across %d models — save up to %d%% vs official rates (input from $%s/1M tokens). Estimate monthly workload costs and connect via OpenAI & Anthropic compatible API.",
		descPlainFmt:        "Compare live %s API input, output, and cache token pricing across %d available models with transparent official rate references and quick API setup.",
		h1Fmt:               "%s API Pricing & Token Cost Comparison",
		tableHeading:        "Available Models & Official vs Gateway Rates",
		colModel:            "Model",
		colOfficial:         "Official (In / Out per 1M)",
		colGateway:          "Gateway (In / Out per 1M)",
		colCacheRead:        "Cache Read / 1M",
		colSavings:          "Savings",
		updatedBadgeFmt:     "Verified %s",
		modelsBadgeFmt:      "%d models",
		saveUpToBadgeFmt:    "Save up to %d%%",
		otherHubsHeading:    "Other Provider Pricing Hubs",
		providerHubLinkFmt:  "All %s API Pricing",
		allHubsHeading:      "Provider Pricing Hubs",
	},
	"zh": {
		titleWithSavingsFmt: "%s API 价格 — 对比 Token 单价，最高比官方省 %d%%",
		titlePlainFmt:       "%s API 价格 — 实时 Token 单价与可用模型对比",
		descWithSavingsFmt:  "对比 %s 全部 %d 个公开模型实时 API 定价，最高较官方立省 %d%%（输入低至 $%s/百万 Token）。内置月度用量成本计算器与 OpenAI/Anthropic 兼容接入示例。",
		descPlainFmt:        "实时对比 %s 全部 %d 个可用模型的输入、输出与缓存 Token 价格，附官方原价参考与快速 API 接入步骤。",
		h1Fmt:               "%s API 定价中心与 Token 成本对比",
		tableHeading:        "可用模型与官方 / 网关单价对比",
		colModel:            "模型",
		colOfficial:         "官方原价（输入 / 输出 百万 Token）",
		colGateway:          "网关实价（输入 / 输出 百万 Token）",
		colCacheRead:        "缓存读取 / 1M",
		colSavings:          "节省比例",
		updatedBadgeFmt:     "实时同步 %s",
		modelsBadgeFmt:      "%d 个模型",
		saveUpToBadgeFmt:    "最高省 %d%%",
		otherHubsHeading:    "其他模型厂商定价中心",
		providerHubLinkFmt:  "查看 %s 全部模型定价",
		allHubsHeading:      "按厂商查看 API 定价",
	},
	"zh-TW": {
		titleWithSavingsFmt: "%s API 價格 — 對比 Token 單價，最高較官方省 %d%%",
		titlePlainFmt:       "%s API 價格 — 即時 Token 單價與可用模型對比",
		descWithSavingsFmt:  "對比 %s 全部 %d 個公開模型即時 API 定價，最高較官方省 %d%%（輸入低至 $%s/百萬 Token），附月度成本計算器與統一 API 接入指南。",
		descPlainFmt:        "即時對比 %s 全部 %d 個可用模型的輸入、輸出與快取 Token 價格，附官方原價參考與快速 API 接入步驟。",
		h1Fmt:               "%s API 定價中心與 Token 成本對比",
		tableHeading:        "可用模型與官方 / 閘道單價對比",
		colModel:            "模型",
		colOfficial:         "官方原價（輸入 / 輸出 百萬 Token）",
		colGateway:          "閘道實價（輸入 / 輸出 百萬 Token）",
		colCacheRead:        "快取讀取 / 1M",
		colSavings:          "節省比例",
		updatedBadgeFmt:     "即時同步 %s",
		modelsBadgeFmt:      "%d 個模型",
		saveUpToBadgeFmt:    "最高省 %d%%",
		otherHubsHeading:    "其他模型廠商定價中心",
		providerHubLinkFmt:  "查看 %s 全部模型定價",
		allHubsHeading:      "依廠商查看 API 定價",
	},
	"ja": {
		titleWithSavingsFmt: "%s API 料金 — トークン単価比較・公式比最大 %d%% オフ",
		titlePlainFmt:       "%s API 料金 — リアルタイム トークン単価と対応モデル比較",
		descWithSavingsFmt:  "%s の公開 %d モデルの API 料金を公式単価と比較。最大 %d%% 節約（入力 $%s/1M トークン〜）。月額コスト試算と OpenAI/Anthropic 互換エンドポイント対応。",
		descPlainFmt:        "%s の利用可能な %d モデルの入力・出力・キャッシュトークン単価をリアルタイム比較。公式料金との比較とクイックセットアップを提供。",
		h1Fmt:               "%s API 料金・トークン単価比較",
		tableHeading:        "利用可能モデルと公式 / ゲートウェイ単価比較",
		colModel:            "モデル",
		colOfficial:         "公式単価（入力 / 出力 1M）",
		colGateway:          "ゲートウェイ単価（入力 / 出力 1M）",
		colCacheRead:        "キャッシュ読取 / 1M",
		colSavings:          "割引率",
		updatedBadgeFmt:     "更新日 %s",
		modelsBadgeFmt:      "%d モデル",
		saveUpToBadgeFmt:    "最大 %d%% オフ",
		otherHubsHeading:    "他のプロバイダー料金ハブ",
		providerHubLinkFmt:  "%s API 料金一覧を見る",
		allHubsHeading:      "プロバイダー別 API 料金",
	},
	"ko": {
		titleWithSavingsFmt: "%s API 가격 — 토큰 단가 비교 및 공식 대비 최대 %d%% 절감",
		titlePlainFmt:       "%s API 가격 — 실시간 토큰 단가 및 모델 비교",
		descWithSavingsFmt:  "%s 공개 모델 %d개의 실시간 API 토큰 가격을 공식 요금과 비교하세요. 최대 %d%% 절감(입력 $%s/1M 토큰부터), 월간 비용 계산기와 OpenAI/Anthropic 호환 게이트웨이 제공.",
		descPlainFmt:        "%s 사용 가능한 모델 %d개의 입력·출력·캐시 토큰 가격을 실시간으로 비교하고 공식 단가 및 API 연동 방법을 확인하세요.",
		h1Fmt:               "%s API 가격 및 토큰 비용 비교",
		tableHeading:        "지원 모델 및 공식 vs 게이트웨이 단가",
		colModel:            "모델",
		colOfficial:         "공식 단가 (입력 / 출력 1M)",
		colGateway:          "게이트웨이 단가 (입력 / 출력 1M)",
		colCacheRead:        "캐시 읽기 / 1M",
		colSavings:          "절감률",
		updatedBadgeFmt:     "기준일 %s",
		modelsBadgeFmt:      "모델 %d개",
		saveUpToBadgeFmt:    "최대 %d%% 절감",
		otherHubsHeading:    "다른 제공업체 가격 허브",
		providerHubLinkFmt:  "%s 전체 API 가격 보기",
		allHubsHeading:      "제공업체별 API 가격",
	},
	"es": {
		titleWithSavingsFmt: "Precios de la API de %s — Compara costos por token y ahorra hasta %d%%",
		titlePlainFmt:       "Precios de la API de %s — Compara tarifas por token y modelos",
		descWithSavingsFmt:  "Compara precios en vivo de la API de %s en %d modelos y ahorra hasta %d%% frente a tarifas oficiales (entrada desde $%s/1M tokens). Incluye calculadora de costos mensuales y acceso OpenAI/Anthropic.",
		descPlainFmt:        "Compara precios de entrada, salida y caché de la API de %s en %d modelos disponibles con referencia oficial y configuración rápida.",
		h1Fmt:               "Precios de la API de %s y comparación de costos",
		tableHeading:        "Modelos disponibles y tarifas oficiales vs gateway",
		colModel:            "Modelo",
		colOfficial:         "Oficial (Entrada / Salida por 1M)",
		colGateway:          "Gateway (Entrada / Salida por 1M)",
		colCacheRead:        "Lectura caché / 1M",
		colSavings:          "Ahorro",
		updatedBadgeFmt:     "Verificado %s",
		modelsBadgeFmt:      "%d modelos",
		saveUpToBadgeFmt:    "Ahorra hasta %d%%",
		otherHubsHeading:    "Otros centros de precios",
		providerHubLinkFmt:  "Todos los precios de %s",
		allHubsHeading:      "Precios por proveedor",
	},
	"fr": {
		titleWithSavingsFmt: "Tarifs API %s — Comparez les prix par token et économisez jusqu'à %d%%",
		titlePlainFmt:       "Tarifs API %s — Comparez les prix par token et modèles",
		descWithSavingsFmt:  "Comparez les tarifs en direct de l'API %s sur %d modèles — économisez jusqu'à %d%% par rapport aux prix officiels (entrée dès $%s/1M tokens), avec calculateur mensuel et zéro rétention.",
		descPlainFmt:        "Comparez les tarifs d'entrée, de sortie et de cache de l'API %s sur %d modèles disponibles avec référence officielle et intégration rapide.",
		h1Fmt:               "Tarifs API %s et comparaison des coûts par token",
		tableHeading:        "Modèles disponibles : tarifs officiels vs passerelle",
		colModel:            "Modèle",
		colOfficial:         "Officiel (Entrée / Sortie / 1M)",
		colGateway:          "Passerelle (Entrée / Sortie / 1M)",
		colCacheRead:        "Lecture cache / 1M",
		colSavings:          "Économie",
		updatedBadgeFmt:     "Vérifié le %s",
		modelsBadgeFmt:      "%d modèles",
		saveUpToBadgeFmt:    "Jusqu'à -%d%%",
		otherHubsHeading:    "Autres grilles tarifaires",
		providerHubLinkFmt:  "Tous les tarifs API %s",
		allHubsHeading:      "Tarifs API par fournisseur",
	},
	"de": {
		titleWithSavingsFmt: "%s API Preise & Kosten — Token-Tarife vergleichen & bis zu %d%% sparen",
		titlePlainFmt:       "%s API Preise & Kosten — Aktuelle Token-Tarife im Vergleich",
		descWithSavingsFmt:  "Vergleichen Sie aktuelle %s API Kosten für %d Modelle und sparen Sie bis zu %d%% gegenüber offiziellen Preisen (Input ab $%s/1M Token). Inkl. Monatskosten-Rechner & Zero Data Retention.",
		descPlainFmt:        "Vergleichen Sie Input-, Output- und Cache-Token-Preise der %s API für %d verfügbare Modelle mit offiziellen Referenzpreisen und schneller API-Anbindung.",
		h1Fmt:               "%s API Preise & Token-Kosten im Vergleich",
		tableHeading:        "Verfügbare Modelle: Offizielle vs. Gateway-Preise",
		colModel:            "Modell",
		colOfficial:         "Offiziell (Input / Output je 1M)",
		colGateway:          "Gateway (Input / Output je 1M)",
		colCacheRead:        "Cache Read / 1M",
		colSavings:          "Ersparnis",
		updatedBadgeFmt:     "Stand %s",
		modelsBadgeFmt:      "%d Modelle",
		saveUpToBadgeFmt:    "Bis zu %d%% sparen",
		otherHubsHeading:    "Weitere Anbieter-Preisübersichten",
		providerHubLinkFmt:  "Alle %s API Preise",
		allHubsHeading:      "API-Preise nach Anbieter",
	},
	"pt-BR": {
		titleWithSavingsFmt: "Preços da API %s — Compare Custos por Token e Economize até %d%%",
		titlePlainFmt:       "Preços da API %s — Compare Valor por Token e Modelos Disponíveis",
		descWithSavingsFmt:  "Compare preços e custo real da API %s em %d modelos — economize até %d%% sobre o valor oficial (entrada a partir de $%s/1M tokens). Inclui calculadora mensal e gateway compatível com OpenAI e Anthropic.",
		descPlainFmt:        "Compare preços de entrada, saída e cache da API %s em %d modelos disponíveis com referência oficial e configuração rápida em minutos.",
		h1Fmt:               "Preços e Custos da API %s por Token",
		tableHeading:        "Modelos disponíveis: preço oficial vs gateway",
		colModel:            "Modelo",
		colOfficial:         "Oficial (Entrada / Saída por 1M)",
		colGateway:          "Gateway (Entrada / Saída por 1M)",
		colCacheRead:        "Leitura cache / 1M",
		colSavings:          "Economia",
		updatedBadgeFmt:     "Atualizado em %s",
		modelsBadgeFmt:      "%d modelos",
		saveUpToBadgeFmt:    "Economize até %d%%",
		otherHubsHeading:    "Outros hubs de preços por provedor",
		providerHubLinkFmt:  "Todos os preços da API %s",
		allHubsHeading:      "Preços da API por provedor",
	},
}

func seoProviderPricingCopyFor(langCode string) seoProviderPricingLocaleCopy {
	if c, ok := seoProviderPricingCopyByLang[langCode]; ok {
		return c
	}
	return seoProviderPricingCopyByLang["en"]
}

func seoProviderPricingPageCopy(hub seoProviderPricingHub, lang seoLanguage) (string, string) {
	c := seoProviderPricingCopyFor(lang.code)
	lowestIn := seoFormatUSDPer1M(hub.LowestInput)
	var title, desc string
	if hub.MaxSavings > 0 {
		title = fmt.Sprintf(c.titleWithSavingsFmt, hub.DisplayName, hub.MaxSavings)
	} else {
		title = fmt.Sprintf(c.titlePlainFmt, hub.DisplayName)
	}
	if hub.MaxSavings > 0 && lowestIn != "" {
		desc = fmt.Sprintf(c.descWithSavingsFmt, hub.DisplayName, len(hub.Models), hub.MaxSavings, lowestIn)
	} else {
		desc = fmt.Sprintf(c.descPlainFmt, hub.DisplayName, len(hub.Models))
	}
	return title, desc
}

func seoProviderPricingJSONLD(settings PublicSEOSettings, meta PageMetadata, hub seoProviderPricingHub) []any {
	items := make([]map[string]any, 0, len(hub.Models))
	for i, m := range hub.Models {
		modelURL := settings.FrontendURL + seoModelPath(m.Name)
		if lang := seoLangSuffixFromCanonical(meta.Canonical); lang != "" {
			modelURL += lang
		}
		items = append(items, map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"name":     m.Name + " API",
			"url":      modelURL,
		})
	}
	langSuffix := seoLangSuffixFromCanonical(meta.Canonical)
	itemList := map[string]any{
		"@type":           "ItemList",
		"@id":             meta.Canonical + "#pricing-list",
		"name":            hub.DisplayName + " API Models",
		"numberOfItems":   len(items),
		"itemListElement": items,
	}
	breadcrumbs := map[string]any{
		"@type": "BreadcrumbList",
		"@id":   meta.Canonical + "#breadcrumb",
		"itemListElement": []map[string]any{
			{
				"@type":    "ListItem",
				"position": 1,
				"name":     settings.SiteName,
				"item":     settings.FrontendURL + seoHomePath + langSuffix,
			},
			{
				"@type":    "ListItem",
				"position": 2,
				"name":     "AI Model Pricing",
				"item":     settings.FrontendURL + seoMarketPath + langSuffix,
			},
			{
				"@type":    "ListItem",
				"position": 3,
				"name":     hub.DisplayName + " API Pricing",
				"item":     meta.Canonical,
			},
		},
	}
	return []any{itemList, breadcrumbs}
}

func seoLangSuffixFromCanonical(canonical string) string {
	idx := strings.Index(canonical, "?lang=")
	if idx < 0 {
		return ""
	}
	return canonical[idx:]
}

func renderSEOProviderPricingBody(ctx seoBodyContext) string {
	hub := ctx.providerPricing
	if hub == nil {
		return ""
	}
	siteName := ctx.settings.SiteName
	if siteName == "" {
		siteName = "Sub2API"
	}
	origin := ctx.settings.FrontendURL
	if origin == "" {
		origin = "https://api.example.com"
	}
	langSuffix := seoLangSuffix(ctx.language.code)
	c := seoProviderPricingCopyFor(ctx.language.code)
	mc := seoModelLocaleCopy(ctx.language.code)
	labels := seoModelDetailShellCopy(ctx.language.code)
	today := time.Now().UTC().Format("2006-01-02")

	var b strings.Builder
	b.WriteString(`<main data-ssr-seo="true" data-ssr-shell="model-detail" data-ssr-page="provider-pricing">`)
	writeSSRSiteHeader(&b, siteName, langSuffix)

	b.WriteString(`<div class="ssr-model-shell">`)
	b.WriteString(`<nav class="ssr-model-breadcrumb" aria-label="Breadcrumb"><ol>`)
	b.WriteString(`<li><a href="` + html.EscapeString(seoHomePath+langSuffix) + `">` + html.EscapeString(labels.homeLabel) + `</a></li>`)
	b.WriteString(`<li class="ssr-crumb-sep" aria-hidden="true">/</li>`)
	b.WriteString(`<li><a href="` + html.EscapeString(seoMarketPath+langSuffix) + `">` + html.EscapeString(labels.pricingBreadcrumb) + `</a></li>`)
	b.WriteString(`<li class="ssr-crumb-sep" aria-hidden="true">/</li>`)
	b.WriteString(`<li aria-current="page" class="ssr-crumb-current">` + html.EscapeString(hub.DisplayName) + `</li>`)
	b.WriteString(`</ol></nav>`)

	b.WriteString(`<header class="ssr-model-hero"><div class="ssr-model-hero-top">`)
	b.WriteString(`<div class="ssr-model-brand" aria-hidden="true"></div>`)
	b.WriteString(`<div class="ssr-model-hero-copy">`)
	b.WriteString(`<div class="ssr-model-badges">`)
	b.WriteString(`<span class="ssr-badge ssr-badge-provider">` + html.EscapeString(hub.DisplayName) + `</span>`)
	b.WriteString(`<span class="ssr-badge ssr-badge-billing">` + html.EscapeString(fmt.Sprintf(c.modelsBadgeFmt, len(hub.Models))) + `</span>`)
	if hub.MaxSavings > 0 {
		b.WriteString(`<span class="ssr-badge ssr-badge-savings">` + html.EscapeString(fmt.Sprintf(c.saveUpToBadgeFmt, hub.MaxSavings)) + `</span>`)
	}
	b.WriteString(`<span class="ssr-badge ssr-badge-billing">` + html.EscapeString(fmt.Sprintf(c.updatedBadgeFmt, today)) + `</span>`)
	b.WriteString(`</div>`)
	b.WriteString(`<div class="ssr-model-title-row">`)
	writeTag(&b, "h1", fmt.Sprintf(c.h1Fmt, hub.DisplayName))
	b.WriteString(`</div>`)
	if ctx.desc != "" {
		b.WriteString(`<p class="ssr-model-subtitle">` + html.EscapeString(ctx.desc) + `</p>`)
	}
	b.WriteString(`</div></div>`)
	b.WriteString(`<div class="ssr-model-ctas">`)
	b.WriteString(`<a class="ssr-cta ssr-cta-primary" href="/register">` + html.EscapeString(mc.navGetAPIKey) + `</a>`)
	b.WriteString(`<a class="ssr-cta ssr-cta-secondary" href="` + html.EscapeString(seoMarketPath+langSuffix) + `">` + html.EscapeString(mc.navAllModels) + `</a>`)
	b.WriteString(`<a class="ssr-cta ssr-cta-outline" href="` + html.EscapeString(seoQuickstartPath+langSuffix) + `">` + html.EscapeString(labels.ctaQuickstart) + `</a>`)
	b.WriteString(`</div></header>`)

	b.WriteString(`<section class="ssr-model-card">`)
	writeTag(&b, "h2", c.tableHeading)
	b.WriteString(`<div class="ssr-table-scroll"><table><thead><tr>`)
	writeTag(&b, "th", c.colModel)
	writeTag(&b, "th", c.colOfficial)
	writeTag(&b, "th", c.colGateway)
	writeTag(&b, "th", c.colCacheRead)
	writeTag(&b, "th", c.colSavings)
	b.WriteString(`</tr></thead><tbody>`)
	for _, m := range hub.Models {
		b.WriteString(`<tr><td><a href="` + html.EscapeString(seoModelPath(m.Name)+langSuffix) + `">` + html.EscapeString(m.Name) + `</a></td>`)
		writeTag(&b, "td", formatModelPricePair(m.BaseInputPrice, m.BaseOutputPrice, m.BaseRequestPrice, m.BillingMode))
		writeTag(&b, "td", formatModelPricePair(m.InputPrice, m.OutputPrice, m.PerRequestPrice, m.BillingMode))
		writeTag(&b, "td", formatCellUSDPer1M(m.CacheReadPrice))
		if pct := seoModelSavingsPercent(m); pct > 0 {
			writeTag(&b, "td", fmt.Sprintf(mc.saveVsOfficialFmt, pct))
		} else {
			writeTag(&b, "td", "—")
		}
		b.WriteString(`</tr>`)
	}
	b.WriteString(`</tbody></table></div>`)
	b.WriteString(`</section>`)

	sampleModel := hub.Models[0].Name
	b.WriteString(`<section class="ssr-model-card">`)
	writeTag(&b, "h2", mc.quickUsageHeading)
	snippet := fmt.Sprintf("curl %s/v1/chat/completions \\\n  -H \"Authorization: Bearer $API_KEY\" \\\n  -H \"Content-Type: application/json\" \\\n  -d '{\"model\":\"%s\",\"messages\":[{\"role\":\"user\",\"content\":\"Hello\"}]}'", origin, sampleModel)
	b.WriteString(`<div class="ssr-code-scroll"><pre><code>`)
	b.WriteString(html.EscapeString(snippet))
	b.WriteString(`</code></pre></div>`)
	writeTag(&b, "p", fmt.Sprintf(mc.claudeCodeHintFmt, origin))
	writeTag(&b, "p", mc.updatedNote)
	b.WriteString(`</section>`)

	if len(hub.OtherProviders) > 0 {
		b.WriteString(`<section class="ssr-model-card">`)
		writeTag(&b, "h2", c.otherHubsHeading)
		b.WriteString(`<nav class="ssr-shell-nav" aria-label="` + html.EscapeString(c.otherHubsHeading) + `"><ul>`)
		for _, other := range hub.OtherProviders {
			label := other.DisplayName
			if other.MaxSavings > 0 {
				label = fmt.Sprintf("%s (%s)", other.DisplayName, fmt.Sprintf(c.saveUpToBadgeFmt, other.MaxSavings))
			}
			writeNavLink(&b, seoProviderPricingPath(other.Slug)+langSuffix, label)
		}
		b.WriteString(`</ul></nav></section>`)
	}

	fmt.Fprintf(&b, `<nav class="ssr-shell-nav" aria-label="%s"><ul>`, html.EscapeString(mc.navAriaLabel))
	writeNavLink(&b, seoMarketPath+langSuffix, mc.navAllModels)
	writeNavLink(&b, seoQuickstartPath+langSuffix, mc.navQuickstart)
	writeNavLink(&b, "/register", mc.navGetAPIKey)
	writeNavLink(&b, seoHomePath+langSuffix, fmt.Sprintf(mc.navHomeFmt, siteName))
	b.WriteString(`</ul></nav></div></main>`)
	return b.String()
}
