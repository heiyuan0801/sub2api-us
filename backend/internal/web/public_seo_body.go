package web

import (
	"bytes"
	"fmt"
	"html"
	"net/url"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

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
	settings PublicSEOSettings
	language seoLanguage
	path     string
	title    string
	desc     string
	models   []PublicModelCatalogEntry
	model    *PublicModelCatalogEntry
	blogPost *service.BlogPublication
	blogList []service.BlogSummary
	docPost  *service.DocPublication
	docList  []service.DocSummary
}

func buildSEOSSRBody(ctx seoBodyContext) string {
	switch {
	case ctx.path == seoHomePath:
		return renderSEOHomeBody(ctx)
	case ctx.path == seoMarketPath:
		return renderSEOModelPlazaBody(ctx)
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
		ctx.path == seoSupportPath,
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
	var b strings.Builder
	b.WriteString(`<main data-ssr-seo="true">`)
	heading := ctx.title
	if heading == "" {
		heading = ctx.settings.SiteName
	}
	writeTag(&b, "h1", heading)
	if ctx.desc != "" {
		writeTag(&b, "p", ctx.desc)
	}

	b.WriteString(`<section><h2>Key Capabilities</h2><ul>`)
	benefits := []string{
		"Unified OpenAI, Anthropic, and Gemini compatible API gateway for Claude, GPT, and Gemini models",
		"Drop-in support for Claude Code, Cursor, Codex CLI, Cline / Roo Code, OpenCode, and official SDKs",
		"Discounted per-million-token pricing vs official APIs with transparent per-request usage accounting",
		"Strict Zero Data Retention (ZDR) — API prompts and completions are never stored or used for training",
	}
	for _, item := range benefits {
		writeTag(&b, "li", item)
	}
	b.WriteString(`</ul></section>`)

	if ctx.settings.MarketPublic {
		b.WriteString(`<section><h2>Featured AI Model API Pricing</h2>`)
		if len(ctx.models) > 0 {
			limit := len(ctx.models)
			if limit > 20 {
				limit = 20
			}
			writeModelsPricingTable(&b, ctx.models[:limit])
		}
		writeTag(&b, "p", seoCatalogScopeNote(ctx.models, ctx.language.code))
		b.WriteString(`</section>`)
	}

	if !ctx.settings.CustomHome && len(ctx.language.faq) > 0 {
		b.WriteString(`<section><h2>Frequently Asked Questions</h2><dl>`)
		for _, item := range ctx.language.faq {
			writeTag(&b, "dt", item.question)
			writeTag(&b, "dd", item.answer)
		}
		b.WriteString(`</dl></section>`)
	}

	writeSEOPublicNav(&b, ctx.settings.MarketPublic, ctx.settings.SiteName)
	b.WriteString(`</main>`)
	return b.String()
}

func renderSEOModelPlazaBody(ctx seoBodyContext) string {
	var b strings.Builder
	b.WriteString(`<main data-ssr-seo="true">`)
	writeTag(&b, "h1", ctx.title)
	if ctx.desc != "" {
		writeTag(&b, "p", ctx.desc)
	}
	if len(ctx.models) > 0 {
		b.WriteString(`<section><h2>Public AI Models &amp; Pricing</h2>`)
		writeModelsPricingTable(&b, ctx.models)
		writeTag(&b, "p", seoCatalogScopeNote(ctx.models, ctx.language.code))
		b.WriteString(`</section>`)
	} else {
		b.WriteString(`<section>`)
		writeTag(&b, "p", seoCatalogScopeNote(ctx.models, ctx.language.code))
		b.WriteString(`</section>`)
	}
	writeSEOPublicNav(&b, ctx.settings.MarketPublic, ctx.settings.SiteName)
	b.WriteString(`</main>`)
	return b.String()
}

func renderSEOModelDetailBody(ctx seoBodyContext) string {
	m := *ctx.model
	c := seoModelLocaleCopy(ctx.language.code)
	provider := seoProviderDisplayName(m.Platform)
	savePct := seoModelSavingsPercent(m)
	origin := seoDocBaseURL(ctx.settings)
	if origin == "" {
		origin = ctx.settings.FrontendURL
	}
	if origin == "" {
		origin = "https://api.example.com"
	}

	var b strings.Builder
	b.WriteString(`<main data-ssr-seo="true">`)
	writeTag(&b, "h1", fmt.Sprintf(c.h1Fmt, m.Name))
	if ctx.desc != "" {
		writeTag(&b, "p", ctx.desc)
	}

	b.WriteString(`<section>`)
	writeTag(&b, "h2", c.pricingSummaryHeading)
	b.WriteString(`<dl>`)
	writeDL(&b, c.modelIDLabel, m.Name)
	writeDL(&b, c.providerLabel, provider)
	writeDL(&b, c.billingUnitLabel, seoLocalizedBillingUnit(m.BillingMode, c))
	if inStr := seoFormatUSDPer1M(m.InputPrice); inStr != "" {
		val := "$" + inStr + " / " + c.per1MTokens
		if baseIn := seoFormatUSDPer1M(m.BaseInputPrice); baseIn != "" && baseIn != inStr {
			val += " (" + c.officialLabel + ": $" + baseIn + " / " + c.per1MTokens + ")"
		}
		writeDL(&b, c.inputPriceLabel, val)
	}
	if outStr := seoFormatUSDPer1M(m.OutputPrice); outStr != "" {
		val := "$" + outStr + " / " + c.per1MTokens
		if baseOut := seoFormatUSDPer1M(m.BaseOutputPrice); baseOut != "" && baseOut != outStr {
			val += " (" + c.officialLabel + ": $" + baseOut + " / " + c.per1MTokens + ")"
		}
		writeDL(&b, c.outputPriceLabel, val)
	}
	if cacheStr := seoFormatUSDPer1M(m.CacheReadPrice); cacheStr != "" {
		writeDL(&b, c.cacheReadPriceLabel, "$"+cacheStr+" / "+c.per1MTokens)
	}
	if reqStr := seoFormatUSDUnit(m.PerRequestPrice); reqStr != "" {
		specName, unitText := seoLocalizedUnitLabel(m.BillingMode, c)
		writeDL(&b, specName, "$"+reqStr+" / "+unitText)
	}
	if savePct > 0 {
		writeDL(&b, c.savingsLabel, fmt.Sprintf(c.saveVsOfficialFmt, savePct))
	}
	if len(m.Offers) > 0 {
		writeDL(&b, c.groupAvailabilityLabel, fmt.Sprintf(c.groupCountFmt, len(m.Offers)))
	}
	b.WriteString(`</dl></section>`)

	if len(m.Offers) > 0 {
		b.WriteString(`<section>`)
		writeTag(&b, "h2", c.groupOffersHeading)
		b.WriteString(`<table><thead><tr>`)
		writeTag(&b, "th", c.thGroup)
		writeTag(&b, "th", c.thRate)
		writeTag(&b, "th", c.thInput1M)
		writeTag(&b, "th", c.thOutput1M)
		writeTag(&b, "th", c.thCacheRead1M)
		b.WriteString(`</tr></thead><tbody>`)
		for _, offer := range m.Offers {
			b.WriteString(`<tr>`)
			groupLabel := offer.GroupName
			if groupLabel == "" {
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
			b.WriteString(`</tr>`)
		}
		b.WriteString(`</tbody></table></section>`)
	}

	b.WriteString(`<section>`)
	writeTag(&b, "h2", c.quickUsageHeading)
	snippet := fmt.Sprintf("curl %s/v1/chat/completions \\\n  -H \"Authorization: Bearer $API_KEY\" \\\n  -H \"Content-Type: application/json\" \\\n  -d '{\"model\":\"%s\",\"messages\":[{\"role\":\"user\",\"content\":\"Hello\"}]}'", origin, m.Name)
	b.WriteString(`<pre><code>`)
	b.WriteString(html.EscapeString(snippet))
	b.WriteString(`</code></pre>`)
	writeTag(&b, "p", fmt.Sprintf(c.claudeCodeHintFmt, origin))
	writeTag(&b, "p", c.updatedNote)
	b.WriteString(`</section>`)

	fmt.Fprintf(&b, `<nav aria-label="%s"><ul>`, html.EscapeString(c.navAriaLabel))
	langSuffix := ""
	if ctx.language.code != "" && ctx.language.code != "en" {
		langSuffix = "?lang=" + url.QueryEscape(ctx.language.code)
	}
	writeNavLink(&b, seoMarketPath+langSuffix, c.navAllModels)
	writeNavLink(&b, seoQuickstartPath+langSuffix, c.navQuickstart)
	writeNavLink(&b, "/register", c.navGetAPIKey)
	writeNavLink(&b, seoHomePath+langSuffix, fmt.Sprintf(c.navHomeFmt, ctx.settings.SiteName))
	b.WriteString(`</ul></nav></main>`)
	return b.String()
}

func renderSEOBlogDetailBody(ctx seoBodyContext) string {
	post := ctx.blogPost
	var b strings.Builder
	b.WriteString(`<main data-ssr-seo="true"><article>`)
	writeTag(&b, "h1", post.Title)
	if !post.PublishedAt.IsZero() {
		ts := post.PublishedAt.UTC().Format(time.RFC3339)
		dateLabel := post.PublishedAt.UTC().Format("2006-01-02")
		fmt.Fprintf(&b, `<p><time datetime="%s">%s</time>`, html.EscapeString(ts), html.EscapeString(dateLabel))
		if !post.UpdatedAt.IsZero() && post.UpdatedAt.After(post.PublishedAt) {
			uTS := post.UpdatedAt.UTC().Format(time.RFC3339)
			uLabel := post.UpdatedAt.UTC().Format("2006-01-02")
			fmt.Fprintf(&b, ` · Updated <time datetime="%s">%s</time>`, html.EscapeString(uTS), html.EscapeString(uLabel))
		}
		b.WriteString(`</p>`)
	}
	if rendered := renderSafeMarkdownHTML(post.Markdown); rendered != "" {
		b.WriteString(rendered)
	} else if post.Description != "" {
		writeTag(&b, "p", post.Description)
	}
	b.WriteString(`</article><nav aria-label="Blog navigation"><ul>`)
	writeNavLink(&b, seoBlogPath, "All Blog Posts")
	writeNavLink(&b, seoHomePath, ctx.settings.SiteName+" Home")
	b.WriteString(`</ul></nav></main>`)
	return b.String()
}

func renderSEODocDetailBody(ctx seoBodyContext) string {
	docBase := seoDocBaseURL(ctx.settings)
	isZH := ctx.language.code == "zh"

	var b strings.Builder
	b.WriteString(`<main data-ssr-seo="true"><article>`)
	title := ctx.title
	if ctx.docPost != nil && strings.TrimSpace(ctx.docPost.Title) != "" {
		title = ctx.docPost.Title
	}
	title = service.ReplaceDocPlaceholderDomain(title, docBase)
	writeTag(&b, "h1", title)
	if ctx.docPost != nil && !ctx.docPost.PublishedAt.IsZero() {
		ts := ctx.docPost.PublishedAt.UTC().Format(time.RFC3339)
		dateLabel := ctx.docPost.PublishedAt.UTC().Format("2006-01-02")
		updatedPrefix := "Updated"
		if isZH {
			updatedPrefix = "更新于"
		}
		fmt.Fprintf(&b, `<p>%s <time datetime="%s">%s</time></p>`, updatedPrefix, html.EscapeString(ts), html.EscapeString(dateLabel))
	}
	if ctx.docPost != nil && strings.TrimSpace(ctx.docPost.Markdown) != "" {
		md := service.ReplaceDocPlaceholderDomain(ctx.docPost.Markdown, docBase)
		b.WriteString(renderSafeMarkdownHTML(md))
	} else if ctx.desc != "" {
		writeTag(&b, "p", service.ReplaceDocPlaceholderDomain(ctx.desc, docBase))
	}
	if isZH {
		b.WriteString(`</article><nav aria-label="文档导航"><ul>`)
		writeNavLink(&b, seoDocsPath, "全部文档")
		writeNavLink(&b, seoQuickstartPath+"?lang=zh", "快速开始指南")
		writeNavLink(&b, seoHomePath+"?lang=zh", ctx.settings.SiteName+" 首页")
	} else {
		b.WriteString(`</article><nav aria-label="Documentation navigation"><ul>`)
		writeNavLink(&b, seoDocsPath, "All Documentation")
		writeNavLink(&b, seoQuickstartPath, "Quickstart Guide")
		writeNavLink(&b, seoHomePath, ctx.settings.SiteName+" Home")
	}
	b.WriteString(`</ul></nav></main>`)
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
	b.WriteString(`<main data-ssr-seo="true">`)
	writeTag(&b, "h1", ctx.title)
	if ctx.desc != "" {
		writeTag(&b, "p", ctx.desc)
	}
	for _, tool := range seoQuickstartTools {
		b.WriteString(`<section>`)
		writeTag(&b, "h2", tool.name)
		writeTag(&b, "p", tool.summary)
		b.WriteString(`</section>`)
	}
	writeSEOPublicNav(&b, ctx.settings.MarketPublic, ctx.settings.SiteName)
	b.WriteString(`</main>`)
	return b.String()
}

func renderSEOBlogIndexBody(ctx seoBodyContext) string {
	var b strings.Builder
	b.WriteString(`<main data-ssr-seo="true">`)
	writeTag(&b, "h1", ctx.title)
	if ctx.desc != "" {
		writeTag(&b, "p", ctx.desc)
	}
	if len(ctx.blogList) > 0 {
		b.WriteString(`<section><h2>Published Articles</h2><ul>`)
		for _, item := range ctx.blogList {
			b.WriteString(`<li><a href="`)
			b.WriteString(html.EscapeString(seoBlogPath + "/" + url.PathEscape(item.Slug)))
			b.WriteString(`">`)
			label := strings.TrimSpace(item.Title)
			if label == "" {
				label = item.Slug
			}
			b.WriteString(html.EscapeString(label))
			b.WriteString(`</a>`)
			if item.Description != "" {
				b.WriteString(` — `)
				b.WriteString(html.EscapeString(item.Description))
			}
			b.WriteString(`</li>`)
		}
		b.WriteString(`</ul></section>`)
	}
	writeSEOPublicNav(&b, ctx.settings.MarketPublic, ctx.settings.SiteName)
	b.WriteString(`</main>`)
	return b.String()
}

func renderSEODocsIndexBody(ctx seoBodyContext) string {
	var b strings.Builder
	b.WriteString(`<main data-ssr-seo="true">`)
	writeTag(&b, "h1", ctx.title)
	if ctx.desc != "" {
		writeTag(&b, "p", ctx.desc)
	}
	if len(ctx.docList) > 0 {
		docBase := seoDocBaseURL(ctx.settings)
		b.WriteString(`<section><h2>Documentation Guides</h2><ul>`)
		for _, item := range ctx.docList {
			b.WriteString(`<li><a href="`)
			b.WriteString(html.EscapeString(seoDocsPath + "/" + url.PathEscape(item.Slug)))
			b.WriteString(`">`)
			label := strings.TrimSpace(service.ReplaceDocPlaceholderDomain(item.Title, docBase))
			if label == "" {
				label = item.Slug
			}
			b.WriteString(html.EscapeString(label))
			b.WriteString(`</a>`)
			if desc := service.ReplaceDocPlaceholderDomain(item.Description, docBase); desc != "" {
				b.WriteString(` — `)
				b.WriteString(html.EscapeString(desc))
			}
			b.WriteString(`</li>`)
		}
		b.WriteString(`</ul></section>`)
	}
	writeSEOPublicNav(&b, ctx.settings.MarketPublic, ctx.settings.SiteName)
	b.WriteString(`</main>`)
	return b.String()
}

func renderSEOPortalPageBody(ctx seoBodyContext) string {
	var b strings.Builder
	b.WriteString(`<main data-ssr-seo="true">`)
	writeTag(&b, "h1", ctx.title)
	if ctx.desc != "" {
		writeTag(&b, "p", ctx.desc)
	}

	var highlights []string
	switch ctx.path {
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
			"Customer Terms of Service, acceptable use policies, and API gateway legal agreements",
		}
	case seoTokushohoPath:
		highlights = []string{
			"Statutory commercial disclosure under Japan's Specified Commercial Transactions Act (Tokushoho)",
			"Covers operator information, service fees, payment methods, delivery timing, and refund rules",
		}
	}
	if len(highlights) > 0 {
		b.WriteString(`<section><ul>`)
		for _, item := range highlights {
			writeTag(&b, "li", item)
		}
		b.WriteString(`</ul></section>`)
	}

	writeSEOPublicNav(&b, ctx.settings.MarketPublic, ctx.settings.SiteName)
	b.WriteString(`</main>`)
	return b.String()
}

func writeModelsPricingTable(b *strings.Builder, models []PublicModelCatalogEntry) {
	b.WriteString(`<table><thead><tr><th>Model</th><th>Provider</th><th>Official Price</th><th>Discounted Price</th><th>Savings</th></tr></thead><tbody>`)
	for _, m := range models {
		b.WriteString(`<tr><td><a href="`)
		b.WriteString(html.EscapeString(seoModelPath(m.Name)))
		b.WriteString(`">`)
		b.WriteString(html.EscapeString(m.Name))
		b.WriteString(`</a></td>`)
		writeTag(b, "td", seoProviderDisplayName(m.Platform))
		writeTag(b, "td", formatModelPricePair(m.BaseInputPrice, m.BaseOutputPrice, m.BaseRequestPrice, m.BillingMode))
		writeTag(b, "td", formatModelPricePair(m.InputPrice, m.OutputPrice, m.PerRequestPrice, m.BillingMode))
		if pct := seoModelSavingsPercent(m); pct > 0 {
			writeTag(b, "td", fmt.Sprintf("Save %d%%", pct))
		} else {
			writeTag(b, "td", "—")
		}
		b.WriteString(`</tr>`)
	}
	b.WriteString(`</tbody></table>`)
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
	b.WriteString(`<nav aria-label="Public navigation"><ul>`)
	writeNavLink(b, seoHomePath, siteName+" Home")
	if marketPublic {
		writeNavLink(b, seoMarketPath, "AI Model Pricing")
	}
	writeNavLink(b, seoQuickstartPath, "Quickstart Guide")
	writeNavLink(b, seoDocsPath, "API Documentation")
	writeNavLink(b, seoBlogPath, "Blog")
	writeNavLink(b, seoStatusPath, "Service Status")
	writeNavLink(b, seoSupportPath, "Support")
	writeNavLink(b, seoPrivacyPath, "Privacy & Zero Data Retention")
	writeNavLink(b, seoRefundPolicyPath, "Refund Policy")
	writeNavLink(b, seoTermsPath, "Terms of Service")
	writeNavLink(b, seoTokushohoPath, "Japan Tokushoho Disclosure")
	b.WriteString(`</ul></nav>`)
}

func writeTag(b *strings.Builder, tag, text string) {
	b.WriteByte('<')
	b.WriteString(tag)
	b.WriteByte('>')
	b.WriteString(html.EscapeString(text))
	b.WriteString("</")
	b.WriteString(tag)
	b.WriteByte('>')
}

func writeDL(b *strings.Builder, term, value string) {
	writeTag(b, "dt", term)
	writeTag(b, "dd", value)
}

func writeNavLink(b *strings.Builder, href, label string) {
	b.WriteString(`<li><a href="`)
	b.WriteString(html.EscapeString(href))
	b.WriteString(`">`)
	b.WriteString(html.EscapeString(label))
	b.WriteString(`</a></li>`)
}
