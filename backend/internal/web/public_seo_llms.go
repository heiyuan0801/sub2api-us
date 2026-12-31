package web

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

const (
	llmsFullMaxBytes  = 1 << 20 // 1 MiB hard cap so large doc/blog databases cannot OOM responses.
	llmsFullBlogLimit = 50
)

// LLMsTxt serves an llmstxt.org-formatted Markdown overview of the public site for AI crawlers and agents.
func (s *PublicSEO) LLMsTxt(w http.ResponseWriter, request *http.Request) {
	settings, loaded := s.snapshot(request.Context())
	if !loaded || settings.BackendMode {
		http.NotFound(w, request)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	if request.Method == http.MethodHead {
		return
	}

	base := settings.FrontendURL
	link := func(path string) string {
		if base == "" {
			return path
		}
		return base + path
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", settings.SiteName)
	summary := strings.TrimSpace(settings.SiteSubtitle)
	if summary == "" {
		summary = seoLanguages[0].home.description
	}
	fmt.Fprintf(&b, "> %s\n\n", summary)

	_, _ = b.WriteString("## Key Pages\n\n")
	fmt.Fprintf(&b, "- [Complete Reference (llms-full.txt)](%s): Full single-file reference for LLMs & coding agents (setup snippets, full model pricing table, public docs, and published blog articles).\n", link(seoLLMsFullPath))
	fmt.Fprintf(&b, "- [Home](%s): %s\n", link(seoHomePath), seoLanguages[0].home.title)
	if settings.MarketPublic {
		fmt.Fprintf(&b, "- [AI Model Pricing & Comparison](%s): %s\n", link(seoMarketPath), seoLanguages[0].market.description)
	}
	fmt.Fprintf(&b, "- [Quickstart Guide](%s): %s\n", link(seoQuickstartPath), seoLanguages[0].quickstart.description)
	if s.docs != nil {
		fmt.Fprintf(&b, "- [API Documentation](%s): %s\n", link(seoDocsPath), seoLanguages[0].docs.description)
	}
	if s.blog != nil {
		fmt.Fprintf(&b, "- [Blog](%s): %s\n", link(seoBlogPath), seoLanguages[0].blog.description)
	}
	fmt.Fprintf(&b, "- [Service Status](%s): %s\n", link(seoStatusPath), seoLanguages[0].status.description)
	fmt.Fprintf(&b, "- [Partner & Reseller Program](%s): %s\n", link(seoPartnersPath), seoLanguages[0].partners.description)
	fmt.Fprintf(&b, "- [Support](%s): %s\n", link(seoSupportPath), seoLanguages[0].support.description)
	fmt.Fprintf(&b, "- [Privacy & Zero Data Retention](%s): %s\n", link(seoPrivacyPath), seoLanguages[0].privacy.description)
	fmt.Fprintf(&b, "- [Refund Policy](%s): %s\n", link(seoRefundPolicyPath), seoLanguages[0].refundPolicy.description)
	fmt.Fprintf(&b, "- [Customer Terms](%s): %s\n", link(seoTermsPath), seoLanguages[0].terms.description)
	fmt.Fprintf(&b, "- [Japan Tokushoho Disclosure](%s): %s\n", link(seoTokushohoPath), seoLanguages[0].tokushoho.description)
	_, _ = b.WriteString("\n")

	_, _ = b.WriteString("## Supported Coding Agents & SDKs\n\n")
	for _, tool := range seoQuickstartTools {
		fmt.Fprintf(&b, "- **%s**: %s\n", tool.name, tool.summary)
	}
	_, _ = b.WriteString("\n## Coding Tool Custom API Setup Guides\n\n")
	for _, g := range seoToolGuides {
		fmt.Fprintf(&b, "- [%s](%s): %s\n", g.PrimaryKeywordEN, link(seoGuidePath(g.Slug)), g.SummaryEN)
	}
	_, _ = b.WriteString("\n## AI API Gateway Comparisons & Alternatives\n\n")
	for _, c := range seoCompareCompetitors {
		fmt.Fprintf(&b, "- [%s vs %s (%s Alternatives)](%s): %s\n", settings.SiteName, c.Name, c.Name, link(seoComparePath(c.Slug)), c.TaglineEN)
	}
	_, _ = b.WriteString("\n")

	// Privacy guard: only include public models when Model Plaza is enabled AND does not require auth.
	if settings.MarketPublic && s.models != nil {
		ctx, cancel := context.WithTimeout(request.Context(), 2*time.Second)
		catalog, err := s.publicModels(ctx, settings)
		cancel()
		if err == nil && len(catalog) > 0 {
			if hubs := seoAllProviderPricingHubs(catalog); len(hubs) > 0 {
				_, _ = b.WriteString("## Provider Pricing Hubs\n\n")
				for _, hub := range hubs {
					line := fmt.Sprintf("- [%s API Pricing](%s) (%d models", hub.DisplayName, link(seoProviderPricingPath(hub.Slug)), hub.ModelCount)
					if hub.MaxSavings > 0 {
						line += fmt.Sprintf(", save up to %d%% vs official", hub.MaxSavings)
					}
					line += ")\n"
					_, _ = b.WriteString(line)
				}
				_ = b.WriteByte('\n')
			}
			_, _ = b.WriteString("## Public Models & Pricing\n\n")
			for _, m := range catalog {
				priceSummary := formatModelPricePair(m.InputPrice, m.OutputPrice, m.PerRequestPrice, m.BillingMode)
				line := fmt.Sprintf("- [%s](%s) (%s): %s", m.Name, link(seoModelPath(m.Name)), seoProviderDisplayName(m.Platform), priceSummary)
				if pct := seoModelSavingsPercent(m); pct > 0 {
					line += fmt.Sprintf(" — Save %d%% vs official", pct)
				}
				_, _ = b.WriteString(line)
				_ = b.WriteByte('\n')
			}
			fmt.Fprintf(&b, "\n> %s\n\n", seoCatalogScopeNote(catalog, "en"))
		}
	}

	if s.docs != nil {
		docBase := seoDocBaseURL(settings)
		ctx, cancel := context.WithTimeout(request.Context(), 2*time.Second)
		docs := s.loadPublicDocSummaries(ctx)
		cancel()
		if len(docs) > 0 {
			_, _ = b.WriteString("## Documentation\n\n")
			for _, doc := range docs {
				label := strings.TrimSpace(service.ReplaceDocPlaceholderDomain(doc.Title, docBase))
				if label == "" {
					label = doc.Slug
				}
				docLink := link(seoDocsPath + "/" + url.PathEscape(doc.Slug))
				desc := service.ReplaceDocPlaceholderDomain(doc.Description, docBase)
				if desc != "" {
					fmt.Fprintf(&b, "- [%s](%s): %s\n", label, docLink, desc)
				} else {
					fmt.Fprintf(&b, "- [%s](%s)\n", label, docLink)
				}
			}
			_, _ = b.WriteString("\n")
		}
	}

	if s.blog != nil {
		ctx, cancel := context.WithTimeout(request.Context(), 2*time.Second)
		posts := s.loadPublicBlogSummaries(ctx, 25)
		cancel()
		if len(posts) > 0 {
			_, _ = b.WriteString("## Blog\n\n")
			for _, post := range posts {
				label := strings.TrimSpace(post.Title)
				if label == "" {
					label = post.Slug
				}
				postLink := link(seoBlogPath + "/" + url.PathEscape(post.Slug))
				if post.Description != "" {
					fmt.Fprintf(&b, "- [%s](%s): %s\n", label, postLink, post.Description)
				} else {
					fmt.Fprintf(&b, "- [%s](%s)\n", label, postLink)
				}
			}
			_, _ = b.WriteString("\n")
		}
	}

	_, _ = w.Write([]byte(b.String()))
}

// LLMsFullTxt serves the companion single-file Markdown reference (/llms-full.txt) per llmstxt.org,
// containing quickstart configurations, public model pricing, trust/billing overview, and full
// public documentation and canonical blog Markdown bodies.
func (s *PublicSEO) LLMsFullTxt(w http.ResponseWriter, request *http.Request) {
	settings, loaded := s.snapshot(request.Context())
	if !loaded || settings.BackendMode {
		http.NotFound(w, request)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	if request.Method == http.MethodHead {
		return
	}

	base := settings.FrontendURL
	docBase := seoDocBaseURL(settings)
	origin := docBase
	if origin == "" {
		origin = base
	}
	if origin == "" {
		origin = "https://api.example.com"
	}
	link := func(path string) string {
		if base == "" {
			return path
		}
		return base + path
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# %s — Complete Reference (llms-full.txt)\n\n", settings.SiteName)
	summary := strings.TrimSpace(settings.SiteSubtitle)
	if summary == "" {
		summary = seoLanguages[0].home.description
	}
	fmt.Fprintf(&b, "> %s\n\n", summary)
	if base != "" {
		fmt.Fprintf(&b, "- **Canonical Site**: %s\n", base)
	}
	fmt.Fprintf(&b, "- **Compact Index**: [%s](%s)\n\n", link(seoLLMsPath), link(seoLLMsPath))

	writeLLMsFullQuickstart(&b, origin)

	_, _ = b.WriteString("## Coding Tool Custom API Setup Guides\n\n")
	for _, g := range seoToolGuides {
		fmt.Fprintf(&b, "- [%s](%s): %s\n", g.PrimaryKeywordEN, link(seoGuidePath(g.Slug)), g.SummaryEN)
	}
	_, _ = b.WriteString("\n## AI API Gateway Comparisons & Alternatives\n\n")
	for _, c := range seoCompareCompetitors {
		fmt.Fprintf(&b, "- [%s vs %s (%s Alternatives)](%s): %s\n", settings.SiteName, c.Name, c.Name, link(seoComparePath(c.Slug)), c.SummaryEN)
	}
	_, _ = b.WriteString("\n")

	// Privacy guard: only include public models when Model Plaza is enabled AND does not require auth.
	if settings.MarketPublic && s.models != nil {
		ctx, cancel := context.WithTimeout(request.Context(), 2*time.Second)
		catalog, err := s.publicModels(ctx, settings)
		cancel()
		if err == nil && len(catalog) > 0 {
			if hubs := seoAllProviderPricingHubs(catalog); len(hubs) > 0 {
				_, _ = b.WriteString("## Provider Pricing Hubs\n\n")
				for _, hub := range hubs {
					line := fmt.Sprintf("- [%s API Pricing](%s) (%d models", hub.DisplayName, link(seoProviderPricingPath(hub.Slug)), hub.ModelCount)
					if hub.MaxSavings > 0 {
						line += fmt.Sprintf(", save up to %d%% vs official", hub.MaxSavings)
					}
					line += ")\n"
					_, _ = b.WriteString(line)
				}
				_ = b.WriteByte('\n')
			}
			_, _ = b.WriteString("## Public Models & Pricing\n\n")
			_, _ = b.WriteString("| Model ID | Provider | Official Price | Discounted Price | Cache Read / 1M | Savings | Details |\n")
			_, _ = b.WriteString("| --- | --- | --- | --- | --- | --- | --- |\n")
			for _, m := range catalog {
				official := formatModelPricePair(m.BaseInputPrice, m.BaseOutputPrice, m.BaseRequestPrice, m.BillingMode)
				discounted := formatModelPricePair(m.InputPrice, m.OutputPrice, m.PerRequestPrice, m.BillingMode)
				cacheRead := formatCellUSDPer1M(m.CacheReadPrice)
				savings := "—"
				if pct := seoModelSavingsPercent(m); pct > 0 {
					savings = fmt.Sprintf("Save %d%%", pct)
				}
				modelURL := link(seoModelPath(m.Name))
				fmt.Fprintf(
					&b,
					"| `%s` | %s | %s | %s | %s | %s | [Pricing](%s) |\n",
					escapeLLMsMarkdownCell(m.Name),
					escapeLLMsMarkdownCell(seoProviderDisplayName(m.Platform)),
					escapeLLMsMarkdownCell(official),
					escapeLLMsMarkdownCell(discounted),
					escapeLLMsMarkdownCell(cacheRead),
					escapeLLMsMarkdownCell(savings),
					modelURL,
				)
			}
			fmt.Fprintf(&b, "\n> %s\n\n", seoCatalogScopeNote(catalog, "en"))
		}
	}

	writeLLMsFullPrivacyTrust(&b, settings, link)

	truncated := false
	if s.docs != nil {
		ctx, cancel := context.WithTimeout(request.Context(), 5*time.Second)
		docs := s.loadPublicDocSummaries(ctx)
		if len(docs) > 0 {
			contentDocs, hasContent := s.docs.(DocsContentIndex)
			_, _ = b.WriteString("## Public Documentation\n\n")
			for _, doc := range docs {
				var section strings.Builder
				title := strings.TrimSpace(doc.Title)
				desc := strings.TrimSpace(doc.Description)
				markdown := ""
				if hasContent {
					if pub, err := contentDocs.PublicPublication(ctx, doc.Slug); err == nil && pub != nil {
						if strings.TrimSpace(pub.Title) != "" {
							title = strings.TrimSpace(pub.Title)
						}
						if strings.TrimSpace(pub.Description) != "" {
							desc = strings.TrimSpace(pub.Description)
						}
						markdown = strings.TrimSpace(pub.Markdown)
					}
				}
				title = service.ReplaceDocPlaceholderDomain(title, docBase)
				desc = service.ReplaceDocPlaceholderDomain(desc, docBase)
				markdown = service.ReplaceDocPlaceholderDomain(markdown, docBase)
				if title == "" {
					title = doc.Slug
				}
				docURL := link(seoDocsPath + "/" + url.PathEscape(doc.Slug))
				fmt.Fprintf(&section, "### %s\n\n", title)
				fmt.Fprintf(&section, "- **URL**: %s\n", docURL)
				if desc != "" {
					fmt.Fprintf(&section, "- **Summary**: %s\n", desc)
				}
				_ = section.WriteByte('\n')
				if markdown != "" {
					_, _ = section.WriteString(markdown)
					_, _ = section.WriteString("\n\n")
				}
				if !appendLLMsBounded(&b, section.String(), llmsFullMaxBytes) {
					truncated = true
					break
				}
			}
		}
		cancel()
	}

	if !truncated && s.blog != nil {
		ctx, cancel := context.WithTimeout(request.Context(), 5*time.Second)
		posts := s.loadPublicBlogSummaries(ctx, llmsFullBlogLimit)
		if len(posts) > 0 {
			contentBlog, hasContent := s.blog.(BlogContentIndex)
			wroteHeading := false
			for _, post := range posts {
				var section strings.Builder
				title := strings.TrimSpace(post.Title)
				desc := strings.TrimSpace(post.Description)
				markdown := ""
				publishedAt := post.PublishedAt
				var updatedAt time.Time

				if hasContent {
					pub, err := contentBlog.PublicPublication(ctx, post.Slug)
					if err != nil || pub == nil {
						continue
					}
					// Only include canonical published posts in llms-full.txt (never duplicate translations).
					if pub.OriginalSlug != "" && pub.OriginalSlug != pub.Slug {
						continue
					}
					if strings.TrimSpace(pub.Title) != "" {
						title = strings.TrimSpace(pub.Title)
					}
					if strings.TrimSpace(pub.Description) != "" {
						desc = strings.TrimSpace(pub.Description)
					}
					markdown = strings.TrimSpace(pub.Markdown)
					if !pub.PublishedAt.IsZero() {
						publishedAt = pub.PublishedAt
					}
					updatedAt = pub.UpdatedAt
				}
				if title == "" {
					title = post.Slug
				}
				if !wroteHeading {
					_, _ = b.WriteString("## Published Blog Articles\n\n")
					wroteHeading = true
				}
				postURL := link(seoBlogPath + "/" + url.PathEscape(post.Slug))
				fmt.Fprintf(&section, "### %s\n\n", title)
				fmt.Fprintf(&section, "- **URL**: %s\n", postURL)
				if !publishedAt.IsZero() {
					fmt.Fprintf(&section, "- **Published**: %s\n", publishedAt.UTC().Format("2006-01-02"))
				}
				if !updatedAt.IsZero() && updatedAt.After(publishedAt) {
					fmt.Fprintf(&section, "- **Updated**: %s\n", updatedAt.UTC().Format("2006-01-02"))
				}
				if desc != "" {
					fmt.Fprintf(&section, "- **Summary**: %s\n", desc)
				}
				_ = section.WriteByte('\n')
				if markdown != "" {
					_, _ = section.WriteString(markdown)
					_, _ = section.WriteString("\n\n")
				}
				if !appendLLMsBounded(&b, section.String(), llmsFullMaxBytes) {
					truncated = true
					break
				}
			}
		}
		cancel()
	}

	if truncated {
		_, _ = b.WriteString("> _Output reached the 1 MiB response cap. Browse remaining entries at ")
		_, _ = b.WriteString(link(seoDocsPath))
		_, _ = b.WriteString(" and ")
		_, _ = b.WriteString(link(seoBlogPath))
		_, _ = b.WriteString("._\n")
	}

	_, _ = w.Write([]byte(b.String()))
}

func writeLLMsFullQuickstart(b *strings.Builder, origin string) {
	apiV1 := origin + "/v1"
	_, _ = b.WriteString("## Quickstart & AI Coding Tool Setup\n\n")
	fmt.Fprintf(b, "OpenAI-compatible Base URL: `%s`\n", apiV1)
	fmt.Fprintf(b, "Anthropic-compatible Base URL: `%s`\n\n", origin)
	_, _ = b.WriteString("> Note: Replace the example model IDs below with a model available in the public catalog or your assigned member groups after signing in.\n\n")

	_, _ = b.WriteString("### Claude Code\n\n```bash\n")
	fmt.Fprintf(b, "export ANTHROPIC_BASE_URL=\"%s\"\n", origin)
	_, _ = b.WriteString("export ANTHROPIC_AUTH_TOKEN=\"$API_KEY\"\n")
	_, _ = b.WriteString("claude\n```\n\n")

	_, _ = b.WriteString("### Codex CLI\n\n```toml\n# ~/.codex/config.toml\nmodel_provider = \"sub2api\"\n\n[model_providers.sub2api]\nname = \"Sub2API\"\n")
	fmt.Fprintf(b, "base_url = \"%s\"\n", apiV1)
	_, _ = b.WriteString("env_key = \"SUB2API_API_KEY\"\nwire_api = \"responses\"\n```\n\n```bash\nexport SUB2API_API_KEY=\"$API_KEY\"\ncodex\n```\n\n")

	_, _ = b.WriteString("### Cursor\n\n")
	fmt.Fprintf(b, "- Open **Cursor Settings -> Models -> OpenAI API Key**.\n- Enable **Override OpenAI Base URL**: `%s`\n- Set **OpenAI API Key**: `$API_KEY`\n\n", apiV1)

	_, _ = b.WriteString("### Cline / Roo Code\n\n")
	fmt.Fprintf(b, "- **API Provider**: `OpenAI Compatible` (or `Anthropic`)\n- **Base URL**: `%s` (for Anthropic provider use `%s`)\n- **API Key**: `$API_KEY`\n\n", apiV1, origin)

	_, _ = b.WriteString("### OpenCode\n\n```json\n{\n  \"provider\": {\n    \"sub2api\": {\n      \"options\": {\n")
	fmt.Fprintf(b, "        \"baseURL\": \"%s\",\n", apiV1)
	_, _ = b.WriteString("        \"apiKey\": \"$API_KEY\"\n      }\n    }\n  }\n}\n```\n\n")

	_, _ = b.WriteString("### OpenAI SDK\n\n```python\nfrom openai import OpenAI\n\nclient = OpenAI(\n")
	fmt.Fprintf(b, "    base_url=\"%s\",\n", apiV1)
	_, _ = b.WriteString("    api_key=\"$API_KEY\",\n)\nresp = client.chat.completions.create(\n    model=\"gpt-5.4\",\n    messages=[{\"role\": \"user\", \"content\": \"Hello\"}],\n)\n```\n\n")

	_, _ = b.WriteString("### Anthropic SDK\n\n```python\nimport anthropic\n\nclient = anthropic.Anthropic(\n")
	fmt.Fprintf(b, "    base_url=\"%s\",\n", origin)
	_, _ = b.WriteString("    api_key=\"$API_KEY\",\n)\nmsg = client.messages.create(\n    model=\"claude-sonnet-4-6\",\n    max_tokens=1024,\n    messages=[{\"role\": \"user\", \"content\": \"Hello\"}],\n)\n```\n\n")
}

func writeLLMsFullPrivacyTrust(b *strings.Builder, settings PublicSEOSettings, link func(string) string) {
	_, _ = b.WriteString("## Privacy, Billing & Trust\n\n")
	_, _ = b.WriteString("- **1:1 USD & USDT Billing**: Transparent pay-as-you-go credit billing in USD and USDT with discounted per-million-token pricing vs official APIs.\n")
	_, _ = b.WriteString("- **Zero Data Retention (ZDR)**: API prompts and model completions are never stored, logged, or used for model training; only minimal billing telemetry (token counts, latency, status codes) is recorded.\n")
	_, _ = b.WriteString("- **GDPR Data Export & Deletion**: Self-service JSON export (`GET /api/v1/user/gdpr/export`) and account deletion controls.\n")
	_, _ = b.WriteString("- **PDF Payment Receipts & Japanese 領収書**: Downloadable PDF payment receipts with tax/invoice details for expense reimbursement and accounting.\n")
	_, _ = b.WriteString("- **Stripe Auto Top-Up**: Optional threshold-based automatic balance top-up via Stripe to keep production agents online.\n")
	_, _ = b.WriteString("- **Team Workspaces**: Multi-member workspaces with role-based permissions, scoped team API keys, and shared usage accounting.\n\n")

	_, _ = b.WriteString("### Trust & Support Links\n\n")
	fmt.Fprintf(b, "- [Privacy & Zero Data Retention](%s)\n", link(seoPrivacyPath))
	fmt.Fprintf(b, "- [Refund Policy](%s)\n", link(seoRefundPolicyPath))
	fmt.Fprintf(b, "- [Customer Terms](%s)\n", link(seoTermsPath))
	fmt.Fprintf(b, "- [Japan Tokushoho Disclosure](%s)\n", link(seoTokushohoPath))
	fmt.Fprintf(b, "- [Service Status](%s)\n", link(seoStatusPath))
	if statusMonitor := seoSiteURL(settings.StatusPageURL); statusMonitor != "" {
		fmt.Fprintf(b, "- [Live Status Monitor](%s)\n", statusMonitor)
	}
	fmt.Fprintf(b, "- [Partner & Reseller Program](%s)\n", link(seoPartnersPath))
	fmt.Fprintf(b, "- [Support Center](%s)\n", link(seoSupportPath))
	if email := strings.TrimSpace(settings.SupportEmail); email != "" {
		fmt.Fprintf(b, "- **Support Email**: %s\n", email)
	}
	if discord := seoSiteURL(settings.SupportDiscordURL); discord != "" {
		fmt.Fprintf(b, "- **Discord Community**: %s\n", discord)
	}
	_, _ = b.WriteString("\n")
}

func escapeLLMsMarkdownCell(value string) string {
	s := strings.ReplaceAll(strings.TrimSpace(value), "|", `\|`)
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}

const llmsTruncationReserve = 256

func appendLLMsBounded(b *strings.Builder, chunk string, maxBytes int) bool {
	limit := maxBytes - llmsTruncationReserve
	if limit <= 0 {
		return false
	}
	if b.Len()+len(chunk) <= limit {
		_, _ = b.WriteString(chunk)
		return true
	}
	remaining := limit - b.Len()
	if remaining <= 0 {
		return false
	}
	// Truncate cleanly on a UTF-8 rune boundary when a single article is very large.
	cut := chunk[:remaining]
	for len(cut) > 0 && !utf8.ValidString(cut) {
		cut = cut[:len(cut)-1]
	}
	if cut != "" {
		_, _ = b.WriteString(cut)
		_, _ = b.WriteString("\n\n")
	}
	return false
}
