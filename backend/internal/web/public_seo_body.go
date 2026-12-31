package web

import (
	"bytes"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

const seoDefaultBlogCoverPath = "/blog-assets/default-cover.webp"

var seoBlogUploadedCoverPattern = regexp.MustCompile(`^/api/v1/blog/images/[\da-fA-F]{8}-[\da-fA-F]{4}-[\da-fA-F]{4}-[\da-fA-F]{4}-[\da-fA-F]{12}$`)

func seoBlogCoverPath(cover string) string {
	trimmed := strings.TrimSpace(cover)
	if seoBlogUploadedCoverPattern.MatchString(trimmed) {
		return trimmed
	}
	return seoDefaultBlogCoverPath
}

func seoLangSuffix(code string) string {
	if code == "" || code == "en" {
		return ""
	}
	return "?lang=" + url.QueryEscape(code)
}

func seoIsCJKLocale(code string) bool {
	switch code {
	case "zh", "zh-TW", "ja", "ko":
		return true
	default:
		return false
	}
}

func seoLocaleDisplayName(code string) string {
	switch code {
	case "en":
		return "English"
	case "zh":
		return "简体中文"
	case "zh-TW":
		return "繁體中文"
	case "ja":
		return "日本語"
	case "ko":
		return "한국어"
	case "es":
		return "Español"
	case "fr":
		return "Français"
	case "de":
		return "Deutsch"
	case "pt-BR":
		return "Português (Brasil)"
	default:
		return code
	}
}

func writeSSRSiteHeader(b *strings.Builder, siteName, langSuffix string) {
	if siteName == "" {
		siteName = "Sub2API"
	}
	_, _ = b.WriteString(`<header class="ssr-site-header"><div class="ssr-site-header-inner">`)
	_, _ = b.WriteString(`<a class="ssr-site-brand" href="`)
	_, _ = b.WriteString(html.EscapeString(seoHomePath + langSuffix))
	_, _ = b.WriteString(`"><span class="ssr-site-brand-mark" aria-hidden="true"></span><span>`)
	_, _ = b.WriteString(html.EscapeString(siteName))
	_, _ = b.WriteString(`</span></a></div></header>`)
}

func writeSSRDocsHeader(b *strings.Builder, siteName, docsLabel, categoriesLabel, langSuffix string) {
	if siteName == "" {
		siteName = "Sub2API"
	}
	_, _ = b.WriteString(`<header class="ssr-docs-header"><div class="ssr-docs-header-inner">`)
	_, _ = b.WriteString(`<a class="ssr-docs-brand" href="`)
	_, _ = b.WriteString(html.EscapeString(seoHomePath + langSuffix))
	_, _ = b.WriteString(`"><span class="ssr-docs-brand-mark" aria-hidden="true"></span><span class="ssr-docs-brand-name">`)
	_, _ = b.WriteString(html.EscapeString(siteName))
	_, _ = b.WriteString(`</span></a><span class="ssr-docs-sep" aria-hidden="true">/</span>`)
	_, _ = b.WriteString(`<a class="ssr-docs-section-link" href="`)
	_, _ = b.WriteString(html.EscapeString(seoDocsPath + langSuffix))
	_, _ = b.WriteString(`">`)
	_, _ = b.WriteString(html.EscapeString(docsLabel))
	_, _ = b.WriteString(`</a></div>`)
	_, _ = b.WriteString(`<div class="ssr-docs-subbar" aria-hidden="true"><span class="ssr-docs-subbar-pill">`)
	_, _ = b.WriteString(html.EscapeString(categoriesLabel))
	_, _ = b.WriteString(`</span></div></header>`)
}

// seoMarkdownRenderer renders Markdown in goldmark's default SAFE mode
// (NO html.WithUnsafe(): raw HTML tags and unsafe URLs like javascript: are omitted/blocked).
var seoMarkdownRenderer = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
)

func renderSafeMarkdownHTML(markdown string) string {
	trimmed := strings.TrimSpace(markdown)
	if trimmed == "" {
		return ""
	}
	var buf bytes.Buffer
	if err := seoMarkdownRenderer.Convert([]byte(trimmed), &buf); err != nil {
		return "<p>" + html.EscapeString(trimmed) + "</p>"
	}
	return buf.String()
}

type seoBodyContext struct {
	settings        PublicSEOSettings
	language        seoLanguage
	path            string
	title           string
	desc            string
	models          []PublicModelCatalogEntry
	model           *PublicModelCatalogEntry
	providerPricing *seoProviderPricingHub
	comparePage     *seoComparePage
	toolGuide       *seoToolGuidePage
	blogPost        *service.BlogPublication
	blogList        []service.BlogSummary
	docPost         *service.DocPublication
	docNav          *service.DocNavigation
	docList         []service.DocSummary
}

func buildSEOSSRBody(ctx seoBodyContext) string {
	switch {
	case ctx.path == seoHomePath:
		return renderSEOHomeBody(ctx)
	case ctx.path == seoMarketPath:
		return renderSEOModelPlazaBody(ctx)
	case strings.HasPrefix(ctx.path, seoPricingPrefix) && ctx.providerPricing != nil:
		return renderSEOProviderPricingBody(ctx)
	case strings.HasPrefix(ctx.path, seoComparePrefix) && ctx.comparePage != nil:
		return renderSEOCompareBody(ctx)
	case strings.HasPrefix(ctx.path, seoGuidesPrefix) && ctx.toolGuide != nil:
		return renderSEOToolGuideBody(ctx)
	case strings.HasPrefix(ctx.path, seoModelsPrefix) && ctx.model != nil:
		return renderSEOModelDetailBody(ctx)
	case strings.HasPrefix(ctx.path, seoBlogPath+"/") && ctx.blogPost != nil:
		return renderSEOBlogDetailBody(ctx)
	case strings.HasPrefix(ctx.path, seoDocsPath+"/"):
		return renderSEODocDetailBody(ctx)
	case ctx.path == seoQuickstartPath:
		return renderSEOQuickstartBody(ctx)
	case ctx.path == seoBlogPath:
		return renderSEOBlogIndexBody(ctx)
	case ctx.path == seoDocsPath:
		return renderSEODocsIndexBody(ctx)
	case ctx.path == seoStatusPath,
		ctx.path == seoDownloadPath,
		ctx.path == seoSupportPath,
		ctx.path == seoPartnersPath,
		ctx.path == seoTermsPath,
		ctx.path == seoPrivacyPath,
		ctx.path == seoRefundPolicyPath,
		ctx.path == seoTokushohoPath:
		return renderSEOPortalPageBody(ctx)
	default:
		return ""
	}
}

func renderSEOHomeBody(ctx seoBodyContext) string {
	ssr := ctx.language.ssr
	capHeading := ssr.capabilitiesHeading
	if capHeading == "" {
		capHeading = "Key Capabilities"
	}
	featuredHeading := ssr.featuredHeading
	if featuredHeading == "" {
		featuredHeading = "Featured AI Model API Pricing"
	}
	faqHeading := ssr.faqHeading
	if faqHeading == "" {
		faqHeading = "Frequently Asked Questions"
	}
	var b strings.Builder
	_, _ = b.WriteString(`<main data-ssr-seo="true">`)
	heading := ctx.title
	if heading == "" {
		heading = ctx.settings.SiteName
	}
	writeTag(&b, "h1", heading)
	if ctx.desc != "" {
		writeTag(&b, "p", ctx.desc)
	}

	_, _ = b.WriteString(`<section>`)
	writeTag(&b, "h2", capHeading)
	_, _ = b.WriteString(`<ul>`)
	benefits := []string{
		"Unified AI API gateway for Claude, GPT-6, DeepSeek, GLM, Kimi, MiniMax, and Gemini via OpenAI & Anthropic compatible endpoints",
		"Drop-in support for Claude Code, Cursor, Codex CLI, Cline / Roo Code, OpenCode, and official SDKs",
		"Discounted per-million-token pricing (30%–80% off official APIs) with transparent 1:1 USD pay-as-you-go billing",
		"Strict Zero Data Retention (ZDR LLM) — API prompts and completions are never stored or used for training",
	}
	for _, item := range benefits {
		writeTag(&b, "li", item)
	}
	_, _ = b.WriteString(`</ul></section>`)

	if ctx.settings.MarketPublic {
		_, _ = b.WriteString(`<section>`)
		writeTag(&b, "h2", featuredHeading)
		if len(ctx.models) > 0 {
			limit := len(ctx.models)
			if limit > 20 {
				limit = 20
			}
			writeModelsPricingTable(&b, ctx.models[:limit], ssr)
		}
		writeTag(&b, "p", seoCatalogScopeNote(ctx.models, ctx.language.code))
		_, _ = b.WriteString(`</section>`)
	}

	if !ctx.settings.CustomHome && len(ctx.language.faq) > 0 {
		_, _ = b.WriteString(`<section>`)
		writeTag(&b, "h2", faqHeading)
		_, _ = b.WriteString(`<dl>`)
		for _, item := range ctx.language.faq {
			writeTag(&b, "dt", item.question)
			writeTag(&b, "dd", item.answer)
		}
		_, _ = b.WriteString(`</dl></section>`)
	}

	writeSEOPublicNav(&b, ctx.settings.MarketPublic, ctx.settings.SiteName)
	_, _ = b.WriteString(`</main>`)
	return b.String()
}

func renderSEOModelPlazaBody(ctx seoBodyContext) string {
	shell := ctx.language.marketShell
	heading := shell.heading
	if heading == "" {
		heading = "Model Market"
	}
	subtitle := strings.TrimSpace(ctx.desc)
	if subtitle == "" {
		subtitle = shell.subtitle
	}
	if subtitle == "" {
		subtitle = "Compare models and pricing across available groups."
	}
	apiDocsLabel := shell.apiDocs
	if apiDocsLabel == "" {
		apiDocsLabel = "API docs"
	}
	siteName := ctx.settings.SiteName
	if siteName == "" {
		siteName = "Sub2API"
	}
	langSuffix := ""
	if ctx.language.code != "" && ctx.language.code != "en" {
		langSuffix = "?lang=" + url.QueryEscape(ctx.language.code)
	}

	var b strings.Builder
	_, _ = b.WriteString(`<main data-ssr-seo="true" data-ssr-shell="model-plaza">`)

	// Top header bar matching PublicSiteHeader.vue height (56px + 1px bottom border)
	_, _ = b.WriteString(`<header class="ssr-plaza-header"><div class="ssr-plaza-header-inner">`)
	_, _ = b.WriteString(`<a class="ssr-plaza-brand" href="`)
	_, _ = b.WriteString(html.EscapeString(seoHomePath + langSuffix))
	_, _ = b.WriteString(`"><span class="ssr-plaza-brand-mark" aria-hidden="true"></span><span>`)
	_, _ = b.WriteString(html.EscapeString(siteName))
	_, _ = b.WriteString(`</span></a></div></header>`)

	// Main catalog container matching ModelPlazaView.vue + PlazaCatalog.vue
	_, _ = b.WriteString(`<div class="model-catalog"><div class="catalog-page">`)
	_, _ = b.WriteString(`<header class="catalog-hero"><div class="catalog-intro"><div>`)
	writeTag(&b, "h1", heading)
	writeTag(&b, "p", subtitle)
	_, _ = b.WriteString(`</div><a class="market-guide" href="`)
	_, _ = b.WriteString(html.EscapeString(seoDocsPath + "/api" + langSuffix))
	_, _ = b.WriteString(`">`)
	_, _ = b.WriteString(html.EscapeString(apiDocsLabel))
	_, _ = b.WriteString(`</a></div>`)

	// Filter bar skeleton matching PlazaCatalog.vue loading state
	_, _ = b.WriteString(`<div class="catalog-discovery catalog-discovery-skeleton" aria-hidden="true">`)
	_, _ = b.WriteString(`<div class="catalog-search catalog-skeleton-box"></div>`)
	_, _ = b.WriteString(`<div class="catalog-facets">`)
	_, _ = b.WriteString(`<div class="catalog-facet-skeleton catalog-skeleton-box"></div>`)
	_, _ = b.WriteString(`<div class="catalog-facet-skeleton catalog-skeleton-box"></div>`)
	_, _ = b.WriteString(`<div class="catalog-facet-skeleton catalog-skeleton-box"></div>`)
	_, _ = b.WriteString(`</div></div>`)

	// Provider chips skeleton
	_, _ = b.WriteString(`<div class="provider-navigation provider-navigation-skeleton" aria-hidden="true">`)
	for i := 0; i < 4; i++ {
		_, _ = b.WriteString(`<span class="provider-chip-skeleton catalog-skeleton-box"></span>`)
	}
	_, _ = b.WriteString(`</div></header>`)

	// 3 Stat tiles skeleton
	_, _ = b.WriteString(`<div class="catalog-totals catalog-totals-skeleton" aria-hidden="true">`)
	for i := 0; i < 3; i++ {
		_, _ = b.WriteString(`<div class="catalog-stat catalog-stat-skeleton"><div class="catalog-skeleton-box ssr-stat-label"></div><div class="catalog-skeleton-box ssr-stat-value"></div></div>`)
	}
	_, _ = b.WriteString(`</div>`)

	// Results section skeleton (min-height: 560px)
	_, _ = b.WriteString(`<section class="market-results" aria-hidden="true">`)
	_, _ = b.WriteString(`<div class="catalog-toolbar catalog-toolbar-skeleton">`)
	_, _ = b.WriteString(`<div class="catalog-skeleton-box ssr-toolbar-title"></div>`)
	_, _ = b.WriteString(`<div class="summary-actions">`)
	_, _ = b.WriteString(`<div class="catalog-skeleton-box toolbar-sort-skeleton"></div>`)
	_, _ = b.WriteString(`<div class="catalog-skeleton-box toolbar-icon-skeleton"></div>`)
	_, _ = b.WriteString(`<div class="catalog-skeleton-box toolbar-btn-skeleton"></div>`)
	_, _ = b.WriteString(`<div class="catalog-skeleton-box toolbar-switch-skeleton"></div>`)
	_, _ = b.WriteString(`</div></div>`)
	_, _ = b.WriteString(`<div class="catalog-loading-shell"><div class="catalog-grid">`)
	for i := 0; i < 6; i++ {
		_, _ = b.WriteString(`<div class="catalog-card catalog-card-skeleton">`)
		_, _ = b.WriteString(`<div class="market-card-heading"><span class="catalog-skeleton-box card-brand-skeleton"></span><div class="ssr-card-title-group"><div class="catalog-skeleton-box ssr-card-title"></div><div class="catalog-skeleton-box ssr-card-sub"></div></div></div>`)
		_, _ = b.WriteString(`<div class="card-badges"><span class="catalog-skeleton-box card-badge-skeleton"></span><span class="catalog-skeleton-box card-badge-skeleton card-badge-skeleton-wide"></span></div>`)
		_, _ = b.WriteString(`<div class="catalog-skeleton-box card-desc-skeleton"></div>`)
		_, _ = b.WriteString(`<div class="market-metrics">`)
		for m := 0; m < 4; m++ {
			_, _ = b.WriteString(`<div class="ssr-metric-cell"><div class="catalog-skeleton-box ssr-metric-k"></div><div class="catalog-skeleton-box ssr-metric-v"></div></div>`)
		}
		_, _ = b.WriteString(`</div>`)
		_, _ = b.WriteString(`<div class="card-footer"><div class="catalog-skeleton-box ssr-footer-l"></div><div class="catalog-skeleton-box ssr-footer-r"></div></div>`)
		_, _ = b.WriteString(`</div>`)
	}
	_, _ = b.WriteString(`</div></div></section>`)

	// Semantic SSR model pricing table, scope note, and internal links below the skeleton
	_, _ = b.WriteString(`<section class="ssr-plaza-seo-content">`)
	if len(ctx.models) > 0 {
		publicModelsHeading := ctx.language.ssr.publicModelsHeading
		if publicModelsHeading == "" {
			publicModelsHeading = "Public AI Models & Pricing"
		}
		writeTag(&b, "h2", publicModelsHeading)
		_, _ = b.WriteString(`<div class="ssr-plaza-table-wrap">`)
		writeModelsPricingTable(&b, ctx.models, ctx.language.ssr)
		_, _ = b.WriteString(`</div>`)
	}
	writeTag(&b, "p", seoCatalogScopeNote(ctx.models, ctx.language.code))
	writeSEOPublicNav(&b, ctx.settings.MarketPublic, ctx.settings.SiteName)
	_, _ = b.WriteString(`</section>`)

	_, _ = b.WriteString(`</div></div></main>`)
	return b.String()
}

type seoModelDetailShellLabels struct {
	homeLabel         string
	pricingBreadcrumb string
	ctaPlayground     string
	ctaGetKey         string
	ctaQuickstart     string
}

func seoModelDetailShellCopy(code string) seoModelDetailShellLabels {
	switch code {
	case "zh":
		return seoModelDetailShellLabels{
			homeLabel:         "首页",
			pricingBreadcrumb: "AI 模型价格",
			ctaPlayground:     "在线体验",
			ctaGetKey:         "获取 API 密钥",
			ctaQuickstart:     "快速开始指南",
		}
	case "zh-TW":
		return seoModelDetailShellLabels{
			homeLabel:         "首頁",
			pricingBreadcrumb: "AI 模型定價",
			ctaPlayground:     "線上體驗",
			ctaGetKey:         "取得 API 金鑰",
			ctaQuickstart:     "快速開始指南",
		}
	case "ja":
		return seoModelDetailShellLabels{
			homeLabel:         "ホーム",
			pricingBreadcrumb: "AIモデル料金",
			ctaPlayground:     "Playgroundで試す",
			ctaGetKey:         "APIキーを取得",
			ctaQuickstart:     "クイックスタート",
		}
	case "ko":
		return seoModelDetailShellLabels{
			homeLabel:         "홈",
			pricingBreadcrumb: "AI 모델 요금",
			ctaPlayground:     "Playground에서 체험",
			ctaGetKey:         "API 키 발급",
			ctaQuickstart:     "빠른 시작 가이드",
		}
	default:
		return seoModelDetailShellLabels{
			homeLabel:         "Home",
			pricingBreadcrumb: "AI Model Pricing",
			ctaPlayground:     "Try in Playground",
			ctaGetKey:         "Get API Key",
			ctaQuickstart:     "Quickstart Guide",
		}
	}
}

func renderSEOModelDetailBody(ctx seoBodyContext) string {
	m := *ctx.model
	c := seoModelLocaleCopy(ctx.language.code)
	labels := seoModelDetailShellCopy(ctx.language.code)
	provider := seoProviderDisplayName(m.Platform)
	savePct := seoModelSavingsPercent(m)
	origin := seoDocBaseURL(ctx.settings)
	if origin == "" {
		origin = ctx.settings.FrontendURL
	}
	if origin == "" {
		origin = "https://api.example.com"
	}
	langSuffix := seoLangSuffix(ctx.language.code)
	siteName := ctx.settings.SiteName
	if siteName == "" {
		siteName = "Sub2API"
	}

	var b strings.Builder
	_, _ = b.WriteString(`<main data-ssr-seo="true" data-ssr-shell="model-detail">`)
	writeSSRSiteHeader(&b, siteName, langSuffix)

	_, _ = b.WriteString(`<div class="ssr-model-shell">`)
	// Breadcrumb matching ModelDetailView.vue
	_, _ = b.WriteString(`<nav class="ssr-model-breadcrumb" aria-label="Breadcrumb"><ol>`)
	_, _ = b.WriteString(`<li><a href="` + html.EscapeString(seoHomePath+langSuffix) + `">` + html.EscapeString(labels.homeLabel) + `</a></li>`)
	_, _ = b.WriteString(`<li class="ssr-crumb-sep" aria-hidden="true">/</li>`)
	_, _ = b.WriteString(`<li><a href="` + html.EscapeString(seoMarketPath+langSuffix) + `">` + html.EscapeString(labels.pricingBreadcrumb) + `</a></li>`)
	if providerSlug := seoNormalizeProviderSlug(m.Platform); providerSlug != "" {
		_, _ = b.WriteString(`<li class="ssr-crumb-sep" aria-hidden="true">/</li>`)
		_, _ = b.WriteString(`<li><a href="` + html.EscapeString(seoProviderPricingPath(providerSlug)+langSuffix) + `">` + html.EscapeString(seoProviderHubLabel(providerSlug)) + `</a></li>`)
	}
	_, _ = b.WriteString(`<li class="ssr-crumb-sep" aria-hidden="true">/</li>`)
	_, _ = b.WriteString(`<li aria-current="page" class="ssr-crumb-current">` + html.EscapeString(m.Name) + `</li>`)
	_, _ = b.WriteString(`</ol></nav>`)

	// Hero card matching ModelDetailView.vue
	_, _ = b.WriteString(`<header class="ssr-model-hero"><div class="ssr-model-hero-top">`)
	_, _ = b.WriteString(`<div class="ssr-model-brand" aria-hidden="true"></div>`)
	_, _ = b.WriteString(`<div class="ssr-model-hero-copy">`)
	_, _ = b.WriteString(`<div class="ssr-model-badges">`)
	_, _ = b.WriteString(`<span class="ssr-badge ssr-badge-provider">` + html.EscapeString(provider) + `</span>`)
	_, _ = b.WriteString(`<span class="ssr-badge ssr-badge-billing">` + html.EscapeString(seoLocalizedBillingUnit(m.BillingMode, c)) + `</span>`)
	if savePct > 0 {
		_, _ = b.WriteString(`<span class="ssr-badge ssr-badge-savings">` + html.EscapeString(fmt.Sprintf(c.saveVsOfficialFmt, savePct)) + `</span>`)
	}
	_, _ = b.WriteString(`</div>`)
	_, _ = b.WriteString(`<div class="ssr-model-title-row">`)
	writeTag(&b, "h1", fmt.Sprintf(c.h1Fmt, m.Name))
	_, _ = b.WriteString(`<code class="ssr-model-id-chip">` + html.EscapeString(m.Name) + `</code>`)
	_, _ = b.WriteString(`</div>`)
	if ctx.desc != "" {
		_, _ = b.WriteString(`<p class="ssr-model-subtitle">` + html.EscapeString(ctx.desc) + `</p>`)
	}
	_, _ = b.WriteString(`</div></div>`)
	_, _ = b.WriteString(`<div class="ssr-model-ctas">`)
	_, _ = b.WriteString(`<a class="ssr-cta ssr-cta-primary" href="/playground">` + html.EscapeString(labels.ctaPlayground) + `</a>`)
	_, _ = b.WriteString(`<a class="ssr-cta ssr-cta-secondary" href="/keys">` + html.EscapeString(labels.ctaGetKey) + `</a>`)
	_, _ = b.WriteString(`<a class="ssr-cta ssr-cta-outline" href="` + html.EscapeString(seoQuickstartPath+langSuffix) + `">` + html.EscapeString(labels.ctaQuickstart) + `</a>`)
	_, _ = b.WriteString(`</div></header>`)

	// Pricing summary cards section
	_, _ = b.WriteString(`<section class="ssr-model-card">`)
	writeTag(&b, "h2", c.pricingSummaryHeading)
	_, _ = b.WriteString(`<dl class="ssr-price-grid">`)
	writeDLTile(&b, c.modelIDLabel, m.Name)
	writeDLTile(&b, c.providerLabel, provider)
	writeDLTile(&b, c.billingUnitLabel, seoLocalizedBillingUnit(m.BillingMode, c))
	if inStr := seoFormatUSDPer1M(m.InputPrice); inStr != "" {
		val := "$" + inStr + " / " + c.per1MTokens
		if baseIn := seoFormatUSDPer1M(m.BaseInputPrice); baseIn != "" && baseIn != inStr {
			val += " (" + c.officialLabel + ": $" + baseIn + " / " + c.per1MTokens + ")"
		}
		writeDLTile(&b, c.inputPriceLabel, val)
	}
	if outStr := seoFormatUSDPer1M(m.OutputPrice); outStr != "" {
		val := "$" + outStr + " / " + c.per1MTokens
		if baseOut := seoFormatUSDPer1M(m.BaseOutputPrice); baseOut != "" && baseOut != outStr {
			val += " (" + c.officialLabel + ": $" + baseOut + " / " + c.per1MTokens + ")"
		}
		writeDLTile(&b, c.outputPriceLabel, val)
	}
	if cacheStr := seoFormatUSDPer1M(m.CacheReadPrice); cacheStr != "" {
		writeDLTile(&b, c.cacheReadPriceLabel, "$"+cacheStr+" / "+c.per1MTokens)
	}
	if reqStr := seoFormatUSDUnit(m.PerRequestPrice); reqStr != "" {
		specName, unitText := seoLocalizedUnitLabel(m.BillingMode, c)
		writeDLTile(&b, specName, "$"+reqStr+" / "+unitText)
	}
	if savePct > 0 {
		writeDLTile(&b, c.savingsLabel, fmt.Sprintf(c.saveVsOfficialFmt, savePct))
	}
	if len(m.Offers) > 0 {
		writeDLTile(&b, c.groupAvailabilityLabel, fmt.Sprintf(c.groupCountFmt, len(m.Offers)))
	}
	_, _ = b.WriteString(`</dl>`)

	if len(m.Offers) > 0 {
		_, _ = b.WriteString(`<div class="ssr-offers-wrap">`)
		writeTag(&b, "h2", c.groupOffersHeading)
		_, _ = b.WriteString(`<div class="ssr-table-scroll"><table><thead><tr>`)
		writeTag(&b, "th", c.thGroup)
		writeTag(&b, "th", c.thRate)
		writeTag(&b, "th", c.thInput1M)
		writeTag(&b, "th", c.thOutput1M)
		writeTag(&b, "th", c.thCacheRead1M)
		_, _ = b.WriteString(`</tr></thead><tbody>`)
		for _, offer := range m.Offers {
			_, _ = b.WriteString(`<tr>`)
			groupLabel := offer.GroupI18n.LocalizeName(ctx.language.code, offer.GroupName)
			if strings.TrimSpace(groupLabel) == "" {
				groupLabel = c.standardGroupName
			}
			writeTag(&b, "td", groupLabel)
			writeTag(&b, "td", fmt.Sprintf("%.2gx", offer.RateMultiplier))
			if reqStr := seoFormatUSDUnit(offer.PerRequestPrice); reqStr != "" && offer.InputPrice == nil && offer.OutputPrice == nil {
				_, unitText := seoLocalizedUnitLabel(offer.BillingMode, c)
				writeTag(&b, "td", "$"+reqStr+"/"+unitText)
				writeTag(&b, "td", "—")
				writeTag(&b, "td", "—")
			} else {
				writeTag(&b, "td", formatCellUSDPer1M(offer.InputPrice))
				writeTag(&b, "td", formatCellUSDPer1M(offer.OutputPrice))
				writeTag(&b, "td", formatCellUSDPer1M(offer.CacheReadPrice))
			}
			_, _ = b.WriteString(`</tr>`)
		}
		_, _ = b.WriteString(`</tbody></table></div></div>`)
	}
	_, _ = b.WriteString(`</section>`)

	_, _ = b.WriteString(`<section class="ssr-model-card">`)
	writeTag(&b, "h2", c.quickUsageHeading)
	snippet := fmt.Sprintf("curl %s/v1/chat/completions \\\n  -H \"Authorization: Bearer $API_KEY\" \\\n  -H \"Content-Type: application/json\" \\\n  -d '{\"model\":\"%s\",\"messages\":[{\"role\":\"user\",\"content\":\"Hello\"}]}'", origin, m.Name)
	_, _ = b.WriteString(`<div class="ssr-code-scroll"><pre><code>`)
	_, _ = b.WriteString(html.EscapeString(snippet))
	_, _ = b.WriteString(`</code></pre></div>`)
	writeTag(&b, "p", fmt.Sprintf(c.claudeCodeHintFmt, origin))
	writeTag(&b, "p", c.updatedNote)
	_, _ = b.WriteString(`</section>`)

	fmt.Fprintf(&b, `<nav class="ssr-shell-nav" aria-label="%s"><ul>`, html.EscapeString(c.navAriaLabel))
	if providerSlug := seoNormalizeProviderSlug(m.Platform); providerSlug != "" {
		pc := seoProviderPricingCopyFor(ctx.language.code)
		writeNavLink(&b, seoProviderPricingPath(providerSlug)+langSuffix, fmt.Sprintf(pc.providerHubLinkFmt, seoProviderHubLabel(providerSlug)))
	}
	writeNavLink(&b, seoMarketPath+langSuffix, c.navAllModels)
	writeNavLink(&b, seoQuickstartPath+langSuffix, c.navQuickstart)
	writeNavLink(&b, "/register", c.navGetAPIKey)
	writeNavLink(&b, seoHomePath+langSuffix, fmt.Sprintf(c.navHomeFmt, siteName))
	_, _ = b.WriteString(`</ul></nav></div></main>`)
	return b.String()
}

type seoBlogShellLabels struct {
	mastheadLabel    string
	mastheadHeadline string
	subscribeRss     string
	coverStory       string
	readStory        string
	moreStories      string
	backToList       string
	publishedLabel   string
	updatedLabel     string
	otherLanguages   string
	allPosts         string
	docsLabel        string
	quickstartLabel  string
	homeFmt          string
}

func seoBlogShellCopy(code string) seoBlogShellLabels {
	switch code {
	case "zh":
		return seoBlogShellLabels{
			mastheadLabel:    "官方博客",
			mastheadHeadline: "工程日志与发布",
			subscribeRss:     "通过 RSS 订阅",
			coverStory:       "封面文章",
			readStory:        "阅读全文",
			moreStories:      "更多文章",
			backToList:       "返回博客列表",
			publishedLabel:   "发布时间",
			updatedLabel:     "更新于",
			otherLanguages:   "其他语言版本",
			allPosts:         "全部文章",
			docsLabel:        "API 文档",
			quickstartLabel:  "快速开始",
			homeFmt:          "%s 首页",
		}
	case "zh-TW":
		return seoBlogShellLabels{
			mastheadLabel:    "官方部落格",
			mastheadHeadline: "工程日誌與發佈",
			subscribeRss:     "透過 RSS 訂閱",
			coverStory:       "封面文章",
			readStory:        "閱讀全文",
			moreStories:      "更多文章",
			backToList:       "返回部落格列表",
			publishedLabel:   "發佈時間",
			updatedLabel:     "更新於",
			otherLanguages:   "其他語言版本",
			allPosts:         "全部文章",
			docsLabel:        "API 文件",
			quickstartLabel:  "快速開始",
			homeFmt:          "%s 首頁",
		}
	case "ja":
		return seoBlogShellLabels{
			mastheadLabel:    "公式ブログ",
			mastheadHeadline: "ノートとリリース",
			subscribeRss:     "RSSで購読",
			coverStory:       "カバーストーリー",
			readStory:        "記事を読む",
			moreStories:      "その他の記事",
			backToList:       "ブログ一覧へ戻る",
			publishedLabel:   "公開日",
			updatedLabel:     "更新日",
			otherLanguages:   "他の言語",
			allPosts:         "すべての記事",
			docsLabel:        "APIドキュメント",
			quickstartLabel:  "クイックスタート",
			homeFmt:          "%s ホーム",
		}
	default:
		return seoBlogShellLabels{
			mastheadLabel:    "The blog",
			mastheadHeadline: "Notes & releases.",
			subscribeRss:     "Subscribe with RSS",
			coverStory:       "Cover story",
			readStory:        "Read the story",
			moreStories:      "More stories",
			backToList:       "Back to blog",
			publishedLabel:   "Published",
			updatedLabel:     "Updated",
			otherLanguages:   "Other languages",
			allPosts:         "All Blog Posts",
			docsLabel:        "Documentation",
			quickstartLabel:  "Quickstart Guide",
			homeFmt:          "%s Home",
		}
	}
}

type seoBlogAlternateLink struct {
	code  string
	tag   string
	href  string
	label string
}

func collectSEOBlogAlternateLinks(post *service.BlogPublication) []seoBlogAlternateLink {
	if post == nil {
		return nil
	}
	seenSlugs := map[string]struct{}{
		strings.TrimSpace(post.Slug): {},
	}
	var out []seoBlogAlternateLink
	addLink := func(localeCode, slug string) {
		slug = strings.TrimSpace(slug)
		if slug == "" {
			return
		}
		if _, exists := seenSlugs[slug]; exists {
			return
		}
		seenSlugs[slug] = struct{}{}
		tag := localeCode
		if lang, ok := seoLanguageForCode(localeCode); ok {
			tag = lang.tag
		}
		href := seoBlogPath + "/" + url.PathEscape(slug) + seoLangSuffix(localeCode)
		out = append(out, seoBlogAlternateLink{
			code:  localeCode,
			tag:   tag,
			href:  href,
			label: seoLocaleDisplayName(localeCode),
		})
	}
	if post.OriginalSlug != "" {
		origLocale := strings.TrimSpace(post.OriginalLocale)
		if origLocale == "" {
			origLocale = "en"
		}
		addLink(origLocale, post.OriginalSlug)
	}
	for _, tr := range post.Translations {
		addLink(strings.TrimSpace(tr.Locale), tr.Slug)
	}
	return out
}

func renderSEOBlogDetailBody(ctx seoBodyContext) string {
	post := ctx.blogPost
	labels := seoBlogShellCopy(ctx.language.code)
	langSuffix := seoLangSuffix(ctx.language.code)
	siteName := ctx.settings.SiteName
	if siteName == "" {
		siteName = "Sub2API"
	}
	coverURL := seoBlogCoverPath(post.CoverImage)
	cjkClass := ""
	if seoIsCJKLocale(ctx.language.code) {
		cjkClass = " is-cjk"
	}

	var b strings.Builder
	_, _ = b.WriteString(`<main data-ssr-seo="true" data-ssr-shell="blog-post" data-ssr-preload-image="`)
	_, _ = b.WriteString(html.EscapeString(coverURL))
	_, _ = b.WriteString(`">`)
	writeSSRSiteHeader(&b, siteName, langSuffix)

	_, _ = b.WriteString(`<article>`)
	_, _ = b.WriteString(`<header class="ssr-blog-container ssr-blog-article-header">`)
	_, _ = b.WriteString(`<div class="ssr-blog-backbar"><a href="`)
	_, _ = b.WriteString(html.EscapeString(seoBlogPath + langSuffix))
	_, _ = b.WriteString(`">`)
	_, _ = b.WriteString(html.EscapeString(labels.backToList))
	_, _ = b.WriteString(`</a><span class="ssr-blog-backbar-site">`)
	_, _ = b.WriteString(html.EscapeString(siteName))
	_, _ = b.WriteString(`</span></div>`)
	_, _ = b.WriteString(`<h1 class="ssr-blog-article-h1` + cjkClass + `">`)
	_, _ = b.WriteString(html.EscapeString(post.Title))
	_, _ = b.WriteString(`</h1>`)

	if post.Description != "" || !post.PublishedAt.IsZero() {
		_, _ = b.WriteString(`<div class="ssr-blog-article-meta-grid">`)
		if post.Description != "" {
			_, _ = b.WriteString(`<p class="ssr-blog-excerpt">`)
			_, _ = b.WriteString(html.EscapeString(post.Description))
			_, _ = b.WriteString(`</p>`)
		}
		if !post.PublishedAt.IsZero() {
			ts := post.PublishedAt.UTC().Format(time.RFC3339)
			dateLabel := post.PublishedAt.UTC().Format("2006-01-02")
			_, _ = b.WriteString(`<p class="ssr-blog-meta"><time datetime="`)
			_, _ = b.WriteString(html.EscapeString(ts))
			_, _ = b.WriteString(`">`)
			_, _ = b.WriteString(html.EscapeString(dateLabel))
			_, _ = b.WriteString(`</time>`)
			if !post.UpdatedAt.IsZero() && post.UpdatedAt.After(post.PublishedAt) {
				uTS := post.UpdatedAt.UTC().Format(time.RFC3339)
				uLabel := post.UpdatedAt.UTC().Format("2006-01-02")
				fmt.Fprintf(&b, ` · %s <time datetime="%s">%s</time>`, html.EscapeString(labels.updatedLabel), html.EscapeString(uTS), html.EscapeString(uLabel))
			}
			_, _ = b.WriteString(`</p>`)
		}
		_, _ = b.WriteString(`</div>`)
	}
	_, _ = b.WriteString(`</header>`)

	// Panoramic hero cover image matching BlogArticleView.vue 1:1 geometry
	_, _ = b.WriteString(`<div class="ssr-blog-panoramic-wrap"><div class="ssr-blog-panoramic">`)
	fmt.Fprintf(&b, `<img src="%s" alt="%s" width="1440" height="560" loading="eager" decoding="sync" fetchpriority="high" class="ssr-cover-img">`,
		html.EscapeString(coverURL), html.EscapeString(post.Title))
	_, _ = b.WriteString(`</div></div>`)

	_, _ = b.WriteString(`<div class="ssr-blog-reading-column"><div class="ssr-blog-prose">`)
	if rendered := renderSafeMarkdownHTML(post.Markdown); rendered != "" {
		_, _ = b.WriteString(rendered)
	} else if post.Description != "" {
		writeTag(&b, "p", post.Description)
	}
	_, _ = b.WriteString(`</div></div>`)
	_, _ = b.WriteString(`</article>`)

	if alternates := collectSEOBlogAlternateLinks(post); len(alternates) > 0 {
		fmt.Fprintf(&b, `<nav class="ssr-blog-container ssr-blog-alternates" aria-label="%s"><span>%s</span><ul>`,
			html.EscapeString(labels.otherLanguages), html.EscapeString(labels.otherLanguages))
		for _, alt := range alternates {
			fmt.Fprintf(&b, `<li><a href="%s" hreflang="%s">%s</a></li>`,
				html.EscapeString(alt.href), html.EscapeString(alt.tag), html.EscapeString(alt.label))
		}
		_, _ = b.WriteString(`</ul></nav>`)
	}

	_, _ = b.WriteString(`<nav class="ssr-blog-container ssr-shell-nav" aria-label="Blog navigation"><ul>`)
	writeNavLink(&b, seoBlogPath+langSuffix, labels.allPosts)
	writeNavLink(&b, seoDocsPath+langSuffix, labels.docsLabel)
	writeNavLink(&b, seoQuickstartPath+langSuffix, labels.quickstartLabel)
	writeNavLink(&b, seoHomePath+langSuffix, fmt.Sprintf(labels.homeFmt, siteName))
	_, _ = b.WriteString(`</ul></nav></main>`)
	return b.String()
}

type seoDocsShellLabels struct {
	docsLabel       string
	categoriesLabel string
	quickstartLabel string
	blogLabel       string
	guidesHeading   string
	allDocsLabel    string
	updatedPrefix   string
	otherLanguages  string
	navAriaLabel    string
	homeFmt         string
}

func seoDocsShellCopy(code string) seoDocsShellLabels {
	switch code {
	case "zh":
		return seoDocsShellLabels{
			docsLabel:       "文档",
			categoriesLabel: "目录",
			quickstartLabel: "快速开始",
			blogLabel:       "博客",
			guidesHeading:   "文档指南",
			allDocsLabel:    "全部文档",
			updatedPrefix:   "更新于",
			otherLanguages:  "其他语言版本",
			navAriaLabel:    "文档导航",
			homeFmt:         "%s 首页",
		}
	case "zh-TW":
		return seoDocsShellLabels{
			docsLabel:       "文件",
			categoriesLabel: "目錄",
			quickstartLabel: "快速開始",
			blogLabel:       "部落格",
			guidesHeading:   "文件指南",
			allDocsLabel:    "全部文件",
			updatedPrefix:   "更新於",
			otherLanguages:  "其他語言版本",
			navAriaLabel:    "文件導覽",
			homeFmt:         "%s 首頁",
		}
	case "ja":
		return seoDocsShellLabels{
			docsLabel:       "ドキュメント",
			categoriesLabel: "カテゴリー",
			quickstartLabel: "クイックスタート",
			blogLabel:       "ブログ",
			guidesHeading:   "ドキュメントガイド",
			allDocsLabel:    "すべてのドキュメント",
			updatedPrefix:   "更新日",
			otherLanguages:  "他の言語",
			navAriaLabel:    "ドキュメントナビゲーション",
			homeFmt:         "%s ホーム",
		}
	default:
		return seoDocsShellLabels{
			docsLabel:       "Docs",
			categoriesLabel: "Categories",
			quickstartLabel: "Quickstart Guide",
			blogLabel:       "Blog",
			guidesHeading:   "Documentation Guides",
			allDocsLabel:    "All Documentation",
			updatedPrefix:   "Updated",
			otherLanguages:  "Other languages",
			navAriaLabel:    "Documentation navigation",
			homeFmt:         "%s Home",
		}
	}
}

func collectSEODocAlternateLinks(path string, post *service.DocPublication, currentLocale string) []seoBlogAlternateLink {
	if post == nil {
		return nil
	}
	publishedLocales := seoDocPublishedLocales(post.OriginalLocale, post.AvailableLocales)
	if len(publishedLocales) <= 1 {
		return nil
	}
	out := make([]seoBlogAlternateLink, 0, len(publishedLocales))
	for _, code := range publishedLocales {
		if code == currentLocale {
			continue
		}
		tag := code
		if lang, ok := seoLanguageForCode(code); ok {
			tag = lang.tag
		}
		href := seoDocLocaleURL("", path, code, post.OriginalLocale, publishedLocales)
		out = append(out, seoBlogAlternateLink{
			code:  code,
			tag:   tag,
			href:  href,
			label: seoLocaleDisplayName(code),
		})
	}
	return out
}

func renderSEODocDetailBody(ctx seoBodyContext) string {
	docBase := seoDocBaseURL(ctx.settings)
	isZH := ctx.language.code == "zh"
	labels := seoDocsShellCopy(ctx.language.code)
	langSuffix := seoLangSuffix(ctx.language.code)
	siteName := ctx.settings.SiteName
	if siteName == "" {
		siteName = "Sub2API"
	}

	var b strings.Builder
	_, _ = b.WriteString(`<main data-ssr-seo="true" data-ssr-shell="docs-detail">`)
	writeSSRDocsHeader(&b, siteName, labels.docsLabel, labels.categoriesLabel, langSuffix)

	_, _ = b.WriteString(`<div class="ssr-docs-grid">`)
	_, _ = b.WriteString(`<aside class="ssr-docs-left" aria-hidden="true"><div class="ssr-docs-nav-skel"><span></span><span></span><span></span><span></span></div></aside>`)
	_, _ = b.WriteString(`<div class="ssr-docs-main"><article>`)
	_, _ = b.WriteString(`<div class="ssr-docs-crumb"><a href="` + html.EscapeString(seoDocsPath+langSuffix) + `">` + html.EscapeString(labels.docsLabel) + `</a></div>`)

	title := ctx.title
	if ctx.docPost != nil && strings.TrimSpace(ctx.docPost.Title) != "" {
		title = ctx.docPost.Title
	}
	title = service.ReplaceDocPlaceholderDomain(title, docBase)
	writeTag(&b, "h1", title)

	leadDesc := ""
	if ctx.docPost != nil && strings.TrimSpace(ctx.docPost.Description) != "" {
		leadDesc = service.ReplaceDocPlaceholderDomain(ctx.docPost.Description, docBase)
	} else if strings.TrimSpace(ctx.desc) != "" {
		leadDesc = service.ReplaceDocPlaceholderDomain(ctx.desc, docBase)
	}
	if leadDesc != "" {
		_, _ = b.WriteString(`<p class="ssr-docs-lead">` + html.EscapeString(leadDesc) + `</p>`)
	}

	if ctx.docPost != nil && !ctx.docPost.PublishedAt.IsZero() {
		ts := ctx.docPost.PublishedAt.UTC().Format(time.RFC3339)
		dateLabel := ctx.docPost.PublishedAt.UTC().Format("2006-01-02")
		fmt.Fprintf(&b, `<p class="ssr-docs-meta">%s <time datetime="%s">%s</time></p>`, html.EscapeString(labels.updatedPrefix), html.EscapeString(ts), html.EscapeString(dateLabel))
	}

	_, _ = b.WriteString(`<div class="ssr-docs-divider"></div><div class="docs-markdown">`)
	if ctx.docPost != nil && strings.TrimSpace(ctx.docPost.Markdown) != "" {
		md := service.ReplaceDocPlaceholderDomain(ctx.docPost.Markdown, docBase)
		_, _ = b.WriteString(renderSafeMarkdownHTML(md))
	} else if leadDesc != "" {
		writeTag(&b, "p", leadDesc)
	}
	_, _ = b.WriteString(`</div></article>`)

	if alternates := collectSEODocAlternateLinks(ctx.path, ctx.docPost, ctx.language.code); len(alternates) > 0 {
		fmt.Fprintf(&b, `<nav class="ssr-docs-alternates" data-ssr-doc-alternates aria-label="%s"><span>%s</span><ul>`,
			html.EscapeString(labels.otherLanguages), html.EscapeString(labels.otherLanguages))
		for _, alt := range alternates {
			fmt.Fprintf(&b, `<li><a href="%s" hreflang="%s">%s</a></li>`,
				html.EscapeString(alt.href), html.EscapeString(alt.tag), html.EscapeString(alt.label))
		}
		_, _ = b.WriteString(`</ul></nav>`)
	}

	if isZH {
		_, _ = b.WriteString(`<nav class="ssr-shell-nav" aria-label="文档导航"><ul>`)
		writeNavLink(&b, seoDocsPath+"?lang=zh", "全部文档")
		writeNavLink(&b, seoQuickstartPath+"?lang=zh", "快速开始指南")
		writeNavLink(&b, seoHomePath+"?lang=zh", siteName+" 首页")
	} else {
		fmt.Fprintf(&b, `<nav class="ssr-shell-nav" aria-label="%s"><ul>`, html.EscapeString(labels.navAriaLabel))
		writeNavLink(&b, seoDocsPath+langSuffix, labels.allDocsLabel)
		writeNavLink(&b, seoQuickstartPath+langSuffix, labels.quickstartLabel)
		writeNavLink(&b, seoHomePath+langSuffix, fmt.Sprintf(labels.homeFmt, siteName))
	}
	_, _ = b.WriteString(`</ul></nav></div>`)
	_, _ = b.WriteString(`<aside class="ssr-docs-right" aria-hidden="true"></aside>`)
	_, _ = b.WriteString(`</div></main>`)
	return b.String()
}

type seoCodingTool struct {
	name    string
	summary string
}

var seoQuickstartTools = []seoCodingTool{
	{
		name:    "Claude Code",
		summary: "Point ANTHROPIC_BASE_URL to the gateway and authenticate with your API key for Anthropic Messages API compatibility and prompt caching.",
	},
	{
		name:    "Codex CLI",
		summary: "Configure the OpenAI Responses API base URL and API key to run Codex CLI coding workflows through the unified gateway.",
	},
	{
		name:    "Cursor",
		summary: "Override the OpenAI base URL in Cursor settings with your gateway endpoint and scoped API key to access Claude, GPT, and Gemini models.",
	},
	{
		name:    "Cline / Roo Code",
		summary: "Select OpenAI Compatible or Anthropic provider in Cline or Roo Code and enter the gateway base URL and API key.",
	},
	{
		name:    "OpenCode",
		summary: "Configure your custom provider endpoint in OpenCode with OpenAI-compatible or Anthropic-compatible gateway credentials.",
	},
	{
		name:    "OpenAI & Anthropic SDKs",
		summary: "Drop-in replacement for official Python, TypeScript, and Go SDKs by setting base_url and api_key with zero code changes.",
	},
}

func renderSEOQuickstartBody(ctx seoBodyContext) string {
	var b strings.Builder
	_, _ = b.WriteString(`<main data-ssr-seo="true">`)
	writeTag(&b, "h1", ctx.title)
	if ctx.desc != "" {
		writeTag(&b, "p", ctx.desc)
	}
	for _, tool := range seoQuickstartTools {
		_, _ = b.WriteString(`<section>`)
		writeTag(&b, "h2", tool.name)
		writeTag(&b, "p", tool.summary)
		_, _ = b.WriteString(`</section>`)
	}
	writeSEOPublicNav(&b, ctx.settings.MarketPublic, ctx.settings.SiteName)
	_, _ = b.WriteString(`</main>`)
	return b.String()
}

func selectSSRBlogLeadIndex(items []service.BlogSummary, langCode string) int {
	if len(items) == 0 {
		return -1
	}
	if langCode != "" {
		for i, item := range items {
			loc := strings.TrimSpace(item.Locale)
			if loc == langCode || (langCode == "en" && loc == "") {
				return i
			}
		}
	}
	return 0
}

func renderSEOBlogIndexBody(ctx seoBodyContext) string {
	labels := seoBlogShellCopy(ctx.language.code)
	langSuffix := seoLangSuffix(ctx.language.code)
	siteName := ctx.settings.SiteName
	if siteName == "" {
		siteName = "Sub2API"
	}
	cjkClass := ""
	if seoIsCJKLocale(ctx.language.code) {
		cjkClass = " is-cjk"
	}

	leadIdx := selectSSRBlogLeadIndex(ctx.blogList, ctx.language.code)
	var lead *service.BlogSummary
	var rest []service.BlogSummary
	leadCoverURL := ""
	if leadIdx >= 0 {
		lead = &ctx.blogList[leadIdx]
		leadCoverURL = seoBlogCoverPath(lead.CoverImage)
		rest = make([]service.BlogSummary, 0, len(ctx.blogList)-1)
		for i, item := range ctx.blogList {
			if i != leadIdx {
				rest = append(rest, item)
			}
		}
	}

	var b strings.Builder
	_, _ = b.WriteString(`<main data-ssr-seo="true" data-ssr-shell="blog"`)
	if leadCoverURL != "" {
		_, _ = b.WriteString(` data-ssr-preload-image="`)
		_, _ = b.WriteString(html.EscapeString(leadCoverURL))
		_, _ = b.WriteString(`"`)
	}
	_, _ = b.WriteString(`>`)
	writeSSRSiteHeader(&b, siteName, langSuffix)

	// Editorial Masthead matching BlogIndexView.vue 1:1
	_, _ = b.WriteString(`<header class="ssr-blog-container ssr-blog-masthead">`)
	_, _ = b.WriteString(`<div class="ssr-blog-eyebrow"><span>` + html.EscapeString(siteName) + `</span><span>` + html.EscapeString(labels.mastheadLabel) + `</span>`)
	if lead != nil && !lead.PublishedAt.IsZero() {
		_, _ = b.WriteString(`<span class="ssr-blog-eyebrow-date"><time datetime="` + html.EscapeString(lead.PublishedAt.UTC().Format(time.RFC3339)) + `">` + html.EscapeString(lead.PublishedAt.UTC().Format("2006-01-02")) + `</time></span>`)
	}
	_, _ = b.WriteString(`</div>`)
	_, _ = b.WriteString(`<div class="ssr-blog-masthead-rule"><h1 class="ssr-blog-masthead-h1` + cjkClass + `">`)
	_, _ = b.WriteString(html.EscapeString(labels.mastheadHeadline))
	_, _ = b.WriteString(`</h1></div>`)
	_, _ = b.WriteString(`<div class="ssr-blog-masthead-sub">`)
	if ctx.desc != "" {
		_, _ = b.WriteString(`<p>` + html.EscapeString(ctx.desc) + `</p>`)
	}
	_, _ = b.WriteString(`<a class="ssr-blog-rss-link" href="/blog/rss.xml">` + html.EscapeString(labels.subscribeRss) + `</a>`)
	_, _ = b.WriteString(`</div></header>`)

	if lead != nil {
		leadTitle := strings.TrimSpace(lead.Title)
		if leadTitle == "" {
			leadTitle = lead.Slug
		}
		leadHref := seoBlogPath + "/" + url.PathEscape(lead.Slug)
		_, _ = b.WriteString(`<section class="ssr-blog-container ssr-blog-lead">`)
		_, _ = b.WriteString(`<a class="ssr-blog-lead-link" href="` + html.EscapeString(leadHref) + `">`)
		_, _ = b.WriteString(`<div class="ssr-blog-lead-cover">`)
		fmt.Fprintf(&b, `<img src="%s" alt="%s" width="1200" height="750" loading="eager" decoding="sync" fetchpriority="high" class="ssr-cover-img">`,
			html.EscapeString(leadCoverURL), html.EscapeString(leadTitle))
		_, _ = b.WriteString(`</div>`)
		_, _ = b.WriteString(`<div class="ssr-blog-lead-copy">`)
		_, _ = b.WriteString(`<span class="ssr-blog-kicker">` + html.EscapeString(labels.coverStory) + `</span>`)
		writeTag(&b, "h2", leadTitle)
		if lead.Description != "" {
			_, _ = b.WriteString(`<p class="ssr-blog-lead-desc">` + html.EscapeString(lead.Description) + `</p>`)
		}
		if !lead.PublishedAt.IsZero() {
			_, _ = b.WriteString(`<div class="ssr-blog-lead-date"><time datetime="` + html.EscapeString(lead.PublishedAt.UTC().Format(time.RFC3339)) + `">` + html.EscapeString(lead.PublishedAt.UTC().Format("2006-01-02")) + `</time></div>`)
		}
		_, _ = b.WriteString(`<span class="ssr-blog-read-more">` + html.EscapeString(labels.readStory) + ` →</span>`)
		_, _ = b.WriteString(`</div></a></section>`)
	}

	if len(rest) > 0 {
		_, _ = b.WriteString(`<section class="ssr-blog-container ssr-blog-more">`)
		_, _ = b.WriteString(`<div class="ssr-blog-section-rule"><span>` + html.EscapeString(labels.moreStories) + `</span></div>`)
		_, _ = b.WriteString(`<ul class="ssr-blog-grid">`)
		for _, item := range rest {
			label := strings.TrimSpace(item.Title)
			if label == "" {
				label = item.Slug
			}
			href := seoBlogPath + "/" + url.PathEscape(item.Slug)
			_, _ = b.WriteString(`<li class="ssr-blog-card"><a href="` + html.EscapeString(href) + `">`)
			if !item.PublishedAt.IsZero() {
				_, _ = b.WriteString(`<time datetime="` + html.EscapeString(item.PublishedAt.UTC().Format(time.RFC3339)) + `">` + html.EscapeString(item.PublishedAt.UTC().Format("2006-01-02")) + `</time>`)
			}
			writeTag(&b, "h3", label)
			if item.Description != "" {
				writeTag(&b, "p", item.Description)
			}
			_, _ = b.WriteString(`</a></li>`)
		}
		_, _ = b.WriteString(`</ul></section>`)
	}

	_, _ = b.WriteString(`<div class="ssr-blog-container ssr-shell-footer-nav">`)
	writeSEOPublicNav(&b, ctx.settings.MarketPublic, siteName)
	_, _ = b.WriteString(`</div></main>`)
	return b.String()
}

func renderSEODocsIndexBody(ctx seoBodyContext) string {
	labels := seoDocsShellCopy(ctx.language.code)
	langSuffix := seoLangSuffix(ctx.language.code)
	siteName := ctx.settings.SiteName
	if siteName == "" {
		siteName = "Sub2API"
	}
	heading := strings.TrimSpace(ctx.title)
	if heading == "" {
		heading = ctx.language.docs.title
	}
	if heading == "" {
		heading = "API Documentation"
	}
	desc := strings.TrimSpace(ctx.desc)
	if desc == "" {
		desc = ctx.language.docs.description
	}

	var b strings.Builder
	_, _ = b.WriteString(`<main data-ssr-seo="true" data-ssr-shell="docs">`)
	writeSSRDocsHeader(&b, siteName, labels.docsLabel, labels.categoriesLabel, langSuffix)

	_, _ = b.WriteString(`<div class="ssr-docs-grid">`)
	_, _ = b.WriteString(`<aside class="ssr-docs-left" aria-hidden="true"><div class="ssr-docs-nav-skel"><span></span><span></span><span></span><span></span></div></aside>`)
	_, _ = b.WriteString(`<div class="ssr-docs-main"><section class="ssr-docs-directory">`)
	_, _ = b.WriteString(`<header class="ssr-docs-hero">`)
	_, _ = b.WriteString(`<div class="ssr-docs-eyebrow">` + html.EscapeString(siteName) + `</div>`)
	writeTag(&b, "h1", heading)
	if desc != "" {
		_, _ = b.WriteString(`<p class="ssr-docs-lead">` + html.EscapeString(desc) + `</p>`)
	}
	_, _ = b.WriteString(`<div class="ssr-docs-actions">`)
	_, _ = b.WriteString(`<a class="ssr-docs-btn-outline" href="` + html.EscapeString(seoQuickstartPath+langSuffix) + `">` + html.EscapeString(labels.quickstartLabel) + `</a>`)
	_, _ = b.WriteString(`<a class="ssr-docs-btn-ghost" href="` + html.EscapeString(seoBlogPath+langSuffix) + `">` + html.EscapeString(labels.blogLabel) + `</a>`)
	_, _ = b.WriteString(`</div></header>`)

	docBase := seoDocBaseURL(ctx.settings)
	writeDocCards := func(headingText string, items []service.DocSummary) {
		if len(items) == 0 {
			return
		}
		_, _ = b.WriteString(`<section class="ssr-docs-section">`)
		writeTag(&b, "h2", headingText)
		_, _ = b.WriteString(`<div class="ssr-docs-cards">`)
		for _, item := range items {
			label := strings.TrimSpace(service.ReplaceDocPlaceholderDomain(item.Title, docBase))
			if label == "" {
				label = item.Slug
			}
			_, _ = b.WriteString(`<a class="ssr-docs-card" href="`)
			_, _ = b.WriteString(html.EscapeString(seoDocsPath + "/" + url.PathEscape(item.Slug) + langSuffix))
			_, _ = b.WriteString(`">`)
			writeTag(&b, "h3", label)
			if itemDesc := service.ReplaceDocPlaceholderDomain(item.Description, docBase); itemDesc != "" {
				writeTag(&b, "p", itemDesc)
			}
			_, _ = b.WriteString(`</a>`)
		}
		_, _ = b.WriteString(`</div></section>`)
	}

	if ctx.docNav != nil && len(ctx.docNav.Categories) > 0 && len(ctx.docNav.Articles) > 0 {
		byCat := make(map[int64][]service.DocSummary, len(ctx.docNav.Categories))
		for _, item := range ctx.docNav.Articles {
			byCat[item.CategoryID] = append(byCat[item.CategoryID], item)
		}
		renderedAny := false
		for _, cat := range ctx.docNav.Categories {
			items := byCat[cat.ID]
			if len(items) == 0 {
				continue
			}
			catName := strings.TrimSpace(cat.Name)
			if catName == "" {
				catName = labels.guidesHeading
			}
			writeDocCards(catName, items)
			renderedAny = true
		}
		if !renderedAny {
			writeDocCards(labels.guidesHeading, ctx.docNav.Articles)
		}
	} else if len(ctx.docList) > 0 {
		writeDocCards(labels.guidesHeading, ctx.docList)
	}
	_, _ = b.WriteString(`<div class="ssr-shell-footer-nav">`)
	writeSEOPublicNav(&b, ctx.settings.MarketPublic, siteName)
	_, _ = b.WriteString(`</div></section></div>`)
	_, _ = b.WriteString(`<aside class="ssr-docs-right" aria-hidden="true"></aside>`)
	_, _ = b.WriteString(`</div></main>`)
	return b.String()
}

func renderSEOPortalPageBody(ctx seoBodyContext) string {
	var b strings.Builder
	_, _ = b.WriteString(`<main data-ssr-seo="true">`)
	writeTag(&b, "h1", ctx.title)
	if ctx.desc != "" {
		writeTag(&b, "p", ctx.desc)
	}

	var highlights []string
	switch ctx.path {
	case seoDownloadPath:
		highlights = []string{
			"Official OpenMo desktop installers for macOS (Apple Silicon & Intel), Windows, and Linux directly from GitHub Releases",
			"SHA-256 verification digests and checksum files alongside release notes",
			"Public release channel without requiring login to download",
		}
	case seoStatusPath:
		highlights = []string{
			"Live API gateway health, ingress readiness, and inference endpoint latency checks",
			"Real-time channel and model availability tracking across supported AI providers",
		}
	case seoSupportPath:
		highlights = []string{
			"Include your Request ID for fast technical and billing troubleshooting",
		}
		if email := strings.TrimSpace(ctx.settings.SupportEmail); email != "" {
			highlights = append(highlights, "Support email: "+email)
		}
		if discord := seoSiteURL(ctx.settings.SupportDiscordURL); discord != "" {
			highlights = append(highlights, "Community support: "+discord)
		}
	case seoPartnersPath:
		highlights = []string{
			"Partner tracks for API resellers, relay operators, developer communities, AI SaaS studios, and system integrators",
			"Unified native OpenAI, Anthropic, and Gemini compatibility with live channel monitoring and Zero Data Retention (ZDR)",
			"1-on-1 commercial alignment and direct engineering ticket onboarding tailored to your workflow",
		}
		if email := strings.TrimSpace(ctx.settings.SupportEmail); email != "" {
			highlights = append(highlights, "Partner business inquiries: "+email)
		}
	case seoPrivacyPath:
		highlights = []string{
			"Strict Zero Data Retention (ZDR): API prompts and model completions are not logged or used for training",
			"Minimal billing metadata only (token counts, timestamps, status codes) with GDPR data export and deletion controls",
		}
	case seoRefundPolicyPath:
		highlights = []string{
			"Transparent refund eligibility for unused prepaid API credits",
			"Self-service refund requests processed back to the original payment method",
		}
	case seoTermsPath:
		highlights = []string{
			"Product Usage Rules & Acceptable Use: lawful commercial and developer API usage, strict prohibition of illegal content, abuse, DDoS, rate-limit circumvention, and compliance with upstream AI model policies",
			"Billing, Prepaid Credits & Refunds: transparent real-time per-token and per-request metering, PCI-compliant payment processing with downloadable receipts, and unused credit refund rules under /refund-policy",
			"Privacy & Zero Data Retention (ZDR): pass-through API gateway architecture that never persists inference prompts or completions and never trains on customer payloads (/privacy)",
			"Disclaimers & Limitation of Liability: AS-IS / AS-AVAILABLE service delivery, user verification of probabilistic AI outputs, upstream/force-majeure disclaimers, and aggregate liability cap",
			"User Breach, Enforcement & Indemnification: immediate key revocation, throttling, or account termination without refund for violations, fraud, or bad-faith chargebacks, with full user accountability",
			"Full legal documents available including Terms of Service, Acceptable Use Policy, Supported Regions & Compliance, and API & Billing Service-Specific Terms",
		}
	case seoTokushohoPath:
		highlights = []string{
			"Statutory commercial disclosure under Japan's Specified Commercial Transactions Act (Tokushoho)",
			"Covers operator information, service fees, payment methods, delivery timing, and refund rules",
		}
	}
	if len(highlights) > 0 {
		_, _ = b.WriteString(`<section><ul>`)
		for _, item := range highlights {
			writeTag(&b, "li", item)
		}
		_, _ = b.WriteString(`</ul></section>`)
	}

	writeSEOPublicNav(&b, ctx.settings.MarketPublic, ctx.settings.SiteName)
	_, _ = b.WriteString(`</main>`)
	return b.String()
}

func writeModelsPricingTable(b *strings.Builder, models []PublicModelCatalogEntry, ssr seoSSRCopy) {
	colModel := ssr.colModel
	if colModel == "" {
		colModel = "Model"
	}
	colProvider := ssr.colProvider
	if colProvider == "" {
		colProvider = "Provider"
	}
	colOfficial := ssr.colOfficialPrice
	if colOfficial == "" {
		colOfficial = "Official Price"
	}
	colDiscounted := ssr.colDiscountedPrice
	if colDiscounted == "" {
		colDiscounted = "Discounted Price"
	}
	colSavings := ssr.colSavings
	if colSavings == "" {
		colSavings = "Savings"
	}
	if hubs := seoAllProviderPricingHubs(models); len(hubs) > 0 {
		_, _ = b.WriteString(`<nav aria-label="Provider Pricing Hubs"><ul>`)
		for _, hub := range hubs {
			writeNavLink(b, seoProviderPricingPath(hub.Slug), hub.DisplayName+" API Pricing")
		}
		writeNavLink(b, seoComparePath("openrouter"), "OpenRouter Alternatives")
		writeNavLink(b, seoGuidePath("codex"), "Codex Custom API Guide")
		writeNavLink(b, seoGuidePath("opencode"), "OpenCode API Provider Guide")
		_, _ = b.WriteString(`</ul></nav>`)
	}
	_, _ = b.WriteString(`<table><thead><tr>`)
	writeTag(b, "th", colModel)
	writeTag(b, "th", colProvider)
	writeTag(b, "th", colOfficial)
	writeTag(b, "th", colDiscounted)
	writeTag(b, "th", colSavings)
	_, _ = b.WriteString(`</tr></thead><tbody>`)
	for _, m := range models {
		_, _ = b.WriteString(`<tr><td><a href="`)
		_, _ = b.WriteString(html.EscapeString(seoModelPath(m.Name)))
		_, _ = b.WriteString(`">`)
		_, _ = b.WriteString(html.EscapeString(m.Name))
		_, _ = b.WriteString(`</a></td>`)
		writeTag(b, "td", seoProviderDisplayName(m.Platform))
		writeTag(b, "td", formatModelPricePair(m.BaseInputPrice, m.BaseOutputPrice, m.BaseRequestPrice, m.BillingMode))
		writeTag(b, "td", formatModelPricePair(m.InputPrice, m.OutputPrice, m.PerRequestPrice, m.BillingMode))
		if pct := seoModelSavingsPercent(m); pct > 0 {
			writeTag(b, "td", fmt.Sprintf("Save %d%%", pct))
		} else {
			writeTag(b, "td", "—")
		}
		_, _ = b.WriteString(`</tr>`)
	}
	_, _ = b.WriteString(`</tbody></table>`)
}

func formatModelPricePair(in, out, req *float64, billingMode string) string {
	inStr := seoFormatUSDPer1M(in)
	outStr := seoFormatUSDPer1M(out)
	if inStr != "" || outStr != "" {
		if inStr == "" {
			inStr = "—"
		} else {
			inStr = "$" + inStr
		}
		if outStr == "" {
			outStr = "—"
		} else {
			outStr = "$" + outStr
		}
		return inStr + " / " + outStr + " per 1M"
	}
	if reqStr := seoFormatUSDUnit(req); reqStr != "" {
		_, unitText := seoUnitLabel(billingMode)
		return "$" + reqStr + " / " + unitText
	}
	return "—"
}

func formatCellUSDPer1M(perToken *float64) string {
	if s := seoFormatUSDPer1M(perToken); s != "" {
		return "$" + s
	}
	return "—"
}

func writeSEOPublicNav(b *strings.Builder, marketPublic bool, siteName string) {
	_, _ = b.WriteString(`<nav aria-label="Public navigation"><ul>`)
	writeNavLink(b, seoHomePath, siteName+" Home")
	if marketPublic {
		writeNavLink(b, seoMarketPath, "AI Model Pricing")
	}
	writeNavLink(b, seoQuickstartPath, "Quickstart Guide")
	writeNavLink(b, seoDownloadPath, "Download")
	writeNavLink(b, seoDocsPath, "API Documentation")
	writeNavLink(b, seoBlogPath, "Blog")
	writeNavLink(b, seoStatusPath, "Service Status")
	writeNavLink(b, seoPartnersPath, "Partners & Resellers")
	writeNavLink(b, seoSupportPath, "Support")
	writeNavLink(b, seoPrivacyPath, "Privacy & Zero Data Retention")
	writeNavLink(b, seoRefundPolicyPath, "Refund Policy")
	writeNavLink(b, seoTermsPath, "Terms of Service")
	writeNavLink(b, seoTokushohoPath, "Japan Tokushoho Disclosure")
	_, _ = b.WriteString(`</ul></nav>`)
}

func writeTag(b *strings.Builder, tag, text string) {
	_ = b.WriteByte('<')
	_, _ = b.WriteString(tag)
	_ = b.WriteByte('>')
	_, _ = b.WriteString(html.EscapeString(text))
	_, _ = b.WriteString("</")
	_, _ = b.WriteString(tag)
	_ = b.WriteByte('>')
}

func writeDLTile(b *strings.Builder, term, value string) {
	_, _ = b.WriteString(`<div class="ssr-price-tile">`)
	writeTag(b, "dt", term)
	writeTag(b, "dd", value)
	_, _ = b.WriteString(`</div>`)
}

func writeNavLink(b *strings.Builder, href, label string) {
	_, _ = b.WriteString(`<li><a href="`)
	_, _ = b.WriteString(html.EscapeString(href))
	_, _ = b.WriteString(`">`)
	_, _ = b.WriteString(html.EscapeString(label))
	_, _ = b.WriteString(`</a></li>`)
}
