package web

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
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

	b.WriteString("## Key Pages\n\n")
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
	fmt.Fprintf(&b, "- [Support](%s): %s\n", link(seoSupportPath), seoLanguages[0].support.description)
	fmt.Fprintf(&b, "- [Privacy & Zero Data Retention](%s): %s\n", link(seoPrivacyPath), seoLanguages[0].privacy.description)
	fmt.Fprintf(&b, "- [Refund Policy](%s): %s\n", link(seoRefundPolicyPath), seoLanguages[0].refundPolicy.description)
	fmt.Fprintf(&b, "- [Customer Terms](%s): %s\n", link(seoTermsPath), seoLanguages[0].terms.description)
	fmt.Fprintf(&b, "- [Japan Tokushoho Disclosure](%s): %s\n", link(seoTokushohoPath), seoLanguages[0].tokushoho.description)
	b.WriteString("\n")

	b.WriteString("## Supported Coding Agents & SDKs\n\n")
	for _, tool := range seoQuickstartTools {
		fmt.Fprintf(&b, "- **%s**: %s\n", tool.name, tool.summary)
	}
	b.WriteString("\n")

	// Privacy guard: only include public models when Model Plaza is enabled AND does not require auth.
	if settings.MarketPublic && s.models != nil {
		ctx, cancel := context.WithTimeout(request.Context(), 2*time.Second)
		catalog, err := s.publicModels(ctx, settings)
		cancel()
		if err == nil && len(catalog) > 0 {
			b.WriteString("## Public Models & Pricing\n\n")
			for _, m := range catalog {
				priceSummary := formatModelPricePair(m.InputPrice, m.OutputPrice, m.PerRequestPrice, m.BillingMode)
				line := fmt.Sprintf("- [%s](%s) (%s): %s", m.Name, link(seoModelPath(m.Name)), seoProviderDisplayName(m.Platform), priceSummary)
				if pct := seoModelSavingsPercent(m); pct > 0 {
					line += fmt.Sprintf(" — Save %d%% vs official", pct)
				}
				b.WriteString(line)
				b.WriteByte('\n')
			}
			b.WriteString("\n")
		}
	}

	if s.docs != nil {
		ctx, cancel := context.WithTimeout(request.Context(), 2*time.Second)
		docs := s.loadPublicDocSummaries(ctx)
		cancel()
		if len(docs) > 0 {
			b.WriteString("## Documentation\n\n")
			for _, doc := range docs {
				label := strings.TrimSpace(doc.Title)
				if label == "" {
					label = doc.Slug
				}
				docLink := link(seoDocsPath + "/" + url.PathEscape(doc.Slug))
				if doc.Description != "" {
					fmt.Fprintf(&b, "- [%s](%s): %s\n", label, docLink, doc.Description)
				} else {
					fmt.Fprintf(&b, "- [%s](%s)\n", label, docLink)
				}
			}
			b.WriteString("\n")
		}
	}

	if s.blog != nil {
		ctx, cancel := context.WithTimeout(request.Context(), 2*time.Second)
		posts := s.loadPublicBlogSummaries(ctx, 25)
		cancel()
		if len(posts) > 0 {
			b.WriteString("## Blog\n\n")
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
			b.WriteString("\n")
		}
	}

	_, _ = w.Write([]byte(b.String()))
}
