package web

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

const (
	seoHomePath          = "/home"
	seoMarketPath        = "/model-plaza"
	seoPlansPath         = "/plans"
	seoModelsPrefix      = "/models/"
	seoDocsPath          = "/docs"
	seoBlogPath          = "/blog"
	seoQuickstartPath    = "/quickstart"
	seoDownloadPath      = "/download"
	seoStatusPath        = "/status"
	seoSupportPath       = "/support"
	seoPartnersPath      = "/partners"
	seoTermsPath         = "/terms"
	seoPrivacyPath       = "/privacy"
	seoRefundPolicyPath  = "/refund-policy"
	seoTokushohoPath     = "/legal/tokushoho"
	seoLLMsPath          = "/llms.txt"
	seoLLMsFullPath      = "/llms-full.txt"
	seoDefaultOGImage    = "/og-default.png"
	seoDefaultOGWidth    = 1200
	seoDefaultOGHeight   = 630
	seoSettingsTTL       = 15 * time.Second
	seoBatchImageDocPath = "/docs/batch-image"
)

// knownSPARoutes mirrors every static route and alias in frontend/src/router/index.ts
// (with trailing slash trimmed, so "/" is ""). Dynamic routes are matched in isKnownSPARoute.
var knownSPARoutes = map[string]struct{}{
	"":                                {},
	"/index.html":                     {},
	"/setup":                          {},
	"/signin":                         {},
	"/signup":                         {},
	"/models":                         {},
	"/model-market":                   {},
	seoHomePath:                       {},
	seoDocsPath:                       {},
	seoBlogPath:                       {},
	seoQuickstartPath:                 {},
	seoDownloadPath:                   {},
	seoStatusPath:                     {},
	seoSupportPath:                    {},
	seoPartnersPath:                   {},
	"/resellers":                      {},
	"/agents":                         {},
	seoTermsPath:                      {},
	seoPrivacyPath:                    {},
	seoRefundPolicyPath:               {},
	"/login":                          {},
	"/register":                       {},
	"/email-verify":                   {},
	"/auth/callback":                  {},
	"/auth/oauth/callback":            {},
	"/auth/linuxdo/callback":          {},
	"/auth/wechat/callback":           {},
	"/auth/wechat/payment/callback":   {},
	"/auth/dingtalk/callback":         {},
	"/auth/dingtalk/email-completion": {},
	"/auth/oidc/callback":             {},
	"/forgot-password":                {},
	"/reset-password":                 {},
	"/key-usage":                      {},
	seoTokushohoPath:                  {},
	seoMarketPath:                     {},
	seoPlansPath:                      {},
	"/subscription-pricing":           {},
	"/dashboard":                      {},
	"/notifications":                  {},
	"/tickets":                        {},
	"/keys":                           {},
	"/playground":                     {},
	"/teams":                          {},
	"/batch-image":                    {},
	seoBatchImageDocPath:              {},
	"/usage":                          {},
	"/christmas":                      {},
	"/festival":                       {},
	"/reward-activities":              {},
	"/redeem":                         {},
	"/affiliate":                      {},
	"/available-channels":             {},
	"/settings/mcp":                   {},
	"/oauth/mcp/authorize":            {},
	"/profile":                        {},
	"/subscriptions":                  {},
	"/purchase":                       {},
	"/orders":                         {},
	"/payment/qrcode":                 {},
	"/payment/result":                 {},
	"/payment/stripe":                 {},
	"/payment/airwallex":              {},
	"/payment/stripe-popup":           {},
	"/monitor":                        {},
	"/admin":                          {},
	"/admin/dashboard":                {},
	"/admin/cluster":                  {},
	"/admin/ops":                      {},
	"/admin/audit-logs":               {},
	"/admin/users":                    {},
	"/admin/registration-sources":     {},
	"/admin/groups":                   {},
	"/admin/channels":                 {},
	"/admin/channels/pricing":         {},
	"/admin/channels/monitor":         {},
	"/admin/subscriptions":            {},
	"/admin/accounts":                 {},
	"/admin/plugins":                  {},
	"/admin/announcements":            {},
	"/admin/email-broadcasts":         {},
	"/admin/tickets":                  {},
	"/admin/proxies":                  {},
	"/admin/redeem":                   {},
	"/admin/promo-codes":              {},
	"/admin/docs":                     {},
	"/admin/blog":                     {},
	"/admin/festival":                 {},
	"/admin/festival/preview":         {},
	"/admin/reward-activities":        {},
	"/admin/settings":                 {},
	"/admin/risk-control":             {},
	"/admin/prompt-audit":             {},
	"/admin/usage":                    {},
	"/admin/affiliates":               {},
	"/admin/affiliates/invites":       {},
	"/admin/affiliates/rebates":       {},
	"/admin/affiliates/transfers":     {},
	"/admin/orders/dashboard":         {},
	"/admin/orders":                   {},
	"/admin/orders/disputes":          {},
	"/admin/orders/plans":             {},
	"/admin/orders/plans/prices":      {},
}

func isSingleSegmentPath(path, prefix string) bool {
	if !strings.HasPrefix(path, prefix) {
		return false
	}
	rest := strings.TrimPrefix(path, prefix)
	return rest != "" && !strings.Contains(rest, "/")
}

// isKnownSPARoute returns true when path corresponds to a real Vue Router route
// (excluding /docs/:slug and /blog/:slug which are validated against live snapshots).
func isKnownSPARoute(path string) bool {
	if _, ok := knownSPARoutes[path]; ok {
		return true
	}
	return isSingleSegmentPath(path, "/legal/") ||
		isSingleSegmentPath(path, "/teams/invite/") ||
		isSingleSegmentPath(path, "/custom/")
}

type PublicSEOSettings struct {
	SiteName          string
	SiteLogo          string
	FrontendURL       string
	APIBaseURL        string
	BackendMode       bool
	MarketPublic      bool
	CustomHome        bool
	SiteSubtitle      string
	SupportEmail      string
	SupportDiscordURL string
	StatusPageURL     string
}

// DocsIndex reads only publicly released documentation snapshots.
type DocsIndex interface {
	PublicMetadata(context.Context, string) (title, description string, found bool, err error)
	PublicSlugs(context.Context) ([]service.DocSlugEntry, error)
}

// BlogIndex reads only publicly released article snapshots.
type BlogIndex interface {
	PublicMetadata(context.Context, string) (*service.BlogPublication, error)
	PublicSlugs(context.Context) ([]string, error)
}

// DocsContentIndex optionally supplies full public documentation bodies and navigation for SSR and llms.txt.
type DocsContentIndex interface {
	PublicPublication(context.Context, string) (*service.DocPublication, error)
	PublicNavigation(context.Context) (*service.DocNavigation, error)
}

// DocsLocalizedContentIndex optionally supplies locale-aware public documentation bodies and navigation for SSR.
type DocsLocalizedContentIndex interface {
	PublicPublicationForLocale(context.Context, string, string) (*service.DocPublication, error)
	PublicNavigationForLocale(context.Context, string) (*service.DocNavigation, error)
}

// DocsSitemapIndex optionally supplies published docs with locale and translation locales for sitemap.xml.
type DocsSitemapIndex interface {
	PublicSitemapEntries(context.Context) ([]service.DocSlugEntry, error)
}

// BlogSitemapIndex optionally supplies publication timestamps and translation links for sitemap.xml.
type BlogSitemapIndex interface {
	PublicSitemapEntries(context.Context) ([]service.BlogSitemapEntry, error)
}

// BlogContentIndex optionally supplies published blog markdown and recent summaries for SSR and llms.txt.
type BlogContentIndex interface {
	PublicPublication(context.Context, string) (*service.BlogPublication, error)
	PublicSummaries(context.Context, int) ([]service.BlogSummary, error)
}

type PublicSEO struct {
	load           func(context.Context) (PublicSEOSettings, error)
	docs           DocsIndex
	blog           BlogIndex
	models         ModelCatalogIndex
	fallbackURL    string
	mu             sync.Mutex
	settings       PublicSEOSettings
	settingsLoaded bool
	settingsExpiry time.Time
	modelsMu       sync.Mutex
	modelsCache    []PublicModelCatalogEntry
	modelsLoaded   bool
	modelsExpiry   time.Time
}

func NewPublicSEO(load func(context.Context) (PublicSEOSettings, error), fallbackURL string, docs DocsIndex, blog BlogIndex) *PublicSEO {
	return &PublicSEO{load: load, fallbackURL: seoSiteURL(fallbackURL), docs: docs, blog: blog}
}

// WithModels attaches a public model catalog index for /models/:modelId, SSR pricing tables, sitemap.xml, and /llms.txt.
func (s *PublicSEO) WithModels(models ModelCatalogIndex) *PublicSEO {
	s.models = models
	return s
}

func (s *PublicSEO) Invalidate() {
	s.mu.Lock()
	s.settingsExpiry = time.Time{}
	s.mu.Unlock()

	s.modelsMu.Lock()
	s.modelsExpiry = time.Time{}
	s.modelsLoaded = false
	s.modelsCache = nil
	s.modelsMu.Unlock()
}

func (s *PublicSEO) publicModels(ctx context.Context, settings PublicSEOSettings) ([]PublicModelCatalogEntry, error) {
	if !settings.MarketPublic || settings.BackendMode || s.models == nil {
		return nil, nil
	}
	s.modelsMu.Lock()
	defer s.modelsMu.Unlock()

	if time.Now().Before(s.modelsExpiry) && s.modelsLoaded {
		return s.modelsCache, nil
	}
	loadCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	catalog, err := s.models.PublicCatalog(loadCtx)
	if err != nil {
		return nil, err
	}
	s.modelsCache = catalog
	s.modelsLoaded = true
	s.modelsExpiry = time.Now().Add(seoSettingsTTL)
	return catalog, nil
}

func (s *PublicSEO) loadPublicDocNavigation(ctx context.Context, locale string) *service.DocNavigation {
	if s.docs == nil {
		return nil
	}
	if localizedDocs, ok := s.docs.(DocsLocalizedContentIndex); ok {
		nav, err := localizedDocs.PublicNavigationForLocale(ctx, locale)
		if err == nil && nav != nil {
			return nav
		}
	}
	if contentDocs, ok := s.docs.(DocsContentIndex); ok {
		nav, err := contentDocs.PublicNavigation(ctx)
		if err == nil && nav != nil {
			return nav
		}
	}
	return nil
}

func (s *PublicSEO) loadPublicDocSummaries(ctx context.Context) []service.DocSummary {
	if s.docs == nil {
		return nil
	}
	if nav := s.loadPublicDocNavigation(ctx, ""); nav != nil {
		return nav.Articles
	}
	slugs, err := s.docs.PublicSlugs(ctx)
	if err != nil {
		return nil
	}
	out := make([]service.DocSummary, 0, len(slugs))
	for _, entry := range slugs {
		out = append(out, service.DocSummary{Slug: entry.Slug, Title: entry.Slug})
	}
	return out
}

func (s *PublicSEO) loadPublicBlogSummaries(ctx context.Context, limit int) []service.BlogSummary {
	if s.blog == nil {
		return nil
	}
	if contentBlog, ok := s.blog.(BlogContentIndex); ok {
		items, err := contentBlog.PublicSummaries(ctx, limit)
		if err == nil {
			return items
		}
	}
	slugs, err := s.blog.PublicSlugs(ctx)
	if err != nil {
		return nil
	}
	if limit > 0 && len(slugs) > limit {
		slugs = slugs[:limit]
	}
	out := make([]service.BlogSummary, 0, len(slugs))
	for _, slug := range slugs {
		out = append(out, service.BlogSummary{BlogFields: service.BlogFields{Slug: slug, Title: slug}})
	}
	return out
}

func (s *PublicSEO) snapshot(ctx context.Context) (PublicSEOSettings, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Only site settings are shared. Locales, route metadata and distinction
	// between public and authenticated documents are resolved per request.
	if time.Now().Before(s.settingsExpiry) {
		return s.settings, s.settingsLoaded
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	settings, err := s.load(ctx)
	if err != nil {
		// A temporary settings failure is noindex and retried quickly without
		// making every request wait on the same unavailable database.
		s.settings = PublicSEOSettings{FrontendURL: s.fallbackURL}
		s.settingsLoaded, s.settingsExpiry = false, time.Now().Add(time.Second)
		return s.settings, false
	}
	settings.FrontendURL = seoSiteURL(settings.FrontendURL)
	if settings.FrontendURL == "" {
		settings.FrontendURL = s.fallbackURL
	}
	settings.APIBaseURL = seoSiteURL(settings.APIBaseURL)
	if settings.SiteName = strings.TrimSpace(settings.SiteName); settings.SiteName == "" {
		settings.SiteName = "Sub2API"
	}
	s.settings, s.settingsExpiry = settings, time.Now().Add(seoSettingsTTL)
	s.settingsLoaded = true
	return settings, true
}

func (s *PublicSEO) PageMetadata(request *http.Request) (PageMetadata, bool) {
	settings, loaded := s.snapshot(request.Context())
	meta := PageMetadata{SiteURL: settings.FrontendURL, NoIndex: true}
	if !loaded || settings.BackendMode {
		return meta, true
	}
	// Unify preferred homepage: GET/HEAD / redirects 301 -> /home (preserving query string safely).
	if request.URL.Path == "/" && (request.Method == http.MethodGet || request.Method == http.MethodHead) {
		return PageMetadata{
			Status:      http.StatusMovedPermanently,
			RedirectURL: seoRootRedirectURL(request.URL.RawQuery),
			SiteURL:     settings.FrontendURL,
		}, true
	}
	// Language on public SEO routes is strictly URL-deterministic (never varies by Accept-Language).
	language, validQuery := seoRequestLanguage(request.URL.RawQuery)
	meta.Language = language.tag
	path := strings.TrimSuffix(request.URL.Path, "/")
	socialImage := settings.SiteLogo
	largeImage := false
	translated := false
	blogDetail := strings.HasPrefix(path, seoBlogPath+"/")
	docsDetail := strings.HasPrefix(path, seoDocsPath+"/") && path != seoBatchImageDocPath
	modelDetail := strings.HasPrefix(path, seoModelsPrefix)
	providerPricing := strings.HasPrefix(path, seoPricingPrefix)
	compareDetail := strings.HasPrefix(path, seoComparePrefix)
	guideDetail := strings.HasPrefix(path, seoGuidesPrefix)
	var blogPost *service.BlogPublication
	var docPost *service.DocPublication
	var matchedModel *PublicModelCatalogEntry
	var matchedProvider *seoProviderPricingHub
	var matchedCompare *seoComparePage
	var matchedGuide *seoToolGuidePage
	if !validQuery && !blogDetail && !docsDetail && !modelDetail && !providerPricing && !compareDetail && !guideDetail {
		if !isKnownSPARoute(path) {
			meta.Status = http.StatusNotFound
		}
		return meta, true
	}

	switch path {
	case "", seoHomePath:
		path = seoHomePath
		meta.Title, meta.Description = language.home.title, language.home.description
		translated = !settings.CustomHome
		if settings.CustomHome {
			meta.Title, meta.Description = "", strings.TrimSpace(settings.SiteSubtitle)
			meta.Language = ""
		}
	case "/model-market", seoMarketPath:
		if !settings.MarketPublic {
			return meta, true
		}
		path = seoMarketPath
		translated = true
		meta.Title, meta.Description = language.market.title, language.market.description
	case seoPlansPath, "/subscription-pricing":
		path = seoPlansPath
		translated = true
		meta.Title, meta.Description = language.plans.title, language.plans.description
	case seoQuickstartPath:
		translated = true
		meta.Title, meta.Description = language.quickstart.title, language.quickstart.description
	case seoDownloadPath:
		translated = true
		meta.Title, meta.Description = language.download.title, language.download.description
	case seoStatusPath:
		translated = true
		meta.Title, meta.Description = language.status.title, language.status.description
	case seoSupportPath:
		translated = true
		meta.Title, meta.Description = language.support.title, language.support.description
	case seoPartnersPath, "/resellers", "/agents":
		path = seoPartnersPath
		translated = true
		meta.Title, meta.Description = language.partners.title, language.partners.description
	case seoTermsPath:
		translated = true
		meta.Title, meta.Description = language.terms.title, language.terms.description
	case seoPrivacyPath:
		translated = true
		meta.Title, meta.Description = language.privacy.title, language.privacy.description
	case seoRefundPolicyPath:
		translated = true
		meta.Title, meta.Description = language.refundPolicy.title, language.refundPolicy.description
	case seoTokushohoPath:
		translated = true
		meta.Title, meta.Description = language.tokushoho.title, language.tokushoho.description
	case seoDocsPath:
		if s.docs == nil {
			return meta, true
		}
		translated = true
		meta.Title, meta.Description = language.docs.title, language.docs.description
	case seoBlogPath:
		if s.blog == nil {
			return meta, true
		}
		meta.Title, meta.Description = language.blog.title, language.blog.description
		socialImage = "/blog-assets/default-cover.webp"
		largeImage = true
	default:
		if !blogDetail && !docsDetail && !modelDetail && !providerPricing && !compareDetail && !guideDetail {
			if !isKnownSPARoute(path) {
				meta.Status = http.StatusNotFound
			}
			return meta, true
		}
		ctx, cancel := context.WithTimeout(request.Context(), 2*time.Second)
		defer cancel()
		var title, description string
		var public bool
		if compareDetail {
			rawComp := strings.TrimPrefix(path, seoComparePrefix)
			var catalog []PublicModelCatalogEntry
			if settings.MarketPublic && s.models != nil {
				if c, err := s.publicModels(ctx, settings); err == nil {
					catalog = c
				}
			}
			if compPage, ok := seoMatchCompareCompetitor(rawComp, catalog); ok {
				matchedCompare = compPage
				public = true
				path = seoComparePath(compPage.Competitor.Slug)
				translated = true
				title, description = seoComparePageCopy(*compPage, language)
			}
			if !public {
				meta.Status = http.StatusNotFound
			}
		} else if guideDetail {
			rawGuide := strings.TrimPrefix(path, seoGuidesPrefix)
			var catalog []PublicModelCatalogEntry
			if settings.MarketPublic && s.models != nil {
				if c, err := s.publicModels(ctx, settings); err == nil {
					catalog = c
				}
			}
			if guidePage, ok := seoMatchToolGuide(rawGuide, catalog); ok {
				matchedGuide = guidePage
				public = true
				path = seoGuidePath(guidePage.Guide.Slug)
				translated = true
				title, description = seoGuidePageCopy(*guidePage, language)
			}
			if !public {
				meta.Status = http.StatusNotFound
			}
		} else if providerPricing {
			if !settings.MarketPublic || s.models == nil {
				meta.Status = http.StatusNotFound
				return meta, true
			}
			rawProvider := strings.TrimPrefix(path, seoPricingPrefix)
			catalog, err := s.publicModels(ctx, settings)
			if err != nil {
				meta.Status = http.StatusServiceUnavailable
				return meta, true
			}
			if hub, ok := seoBuildProviderPricingHub(catalog, rawProvider); ok {
				matchedProvider = hub
				public = true
				path = seoProviderPricingPath(hub.Slug)
				translated = true
				title, description = seoProviderPricingPageCopy(*hub, language)
			}
			if !public {
				meta.Status = http.StatusNotFound
			}
		} else if modelDetail {
			if !settings.MarketPublic || s.models == nil {
				meta.Status = http.StatusNotFound
				return meta, true
			}
			rawModelID := strings.TrimPrefix(path, seoModelsPrefix)
			catalog, err := s.publicModels(ctx, settings)
			if err != nil {
				meta.Status = http.StatusServiceUnavailable
				return meta, true
			}
			if found, ok := seoMatchModel(catalog, rawModelID); ok {
				matchedModel = found
				public = true
				path = seoModelPath(found.Name)
				translated = true
				title, description = seoModelPageCopy(*found, language)
			}
			if !public {
				meta.Status = http.StatusNotFound
			}
		} else if blogDetail {
			if s.blog == nil {
				meta.Status = http.StatusNotFound
				return meta, true
			}
			slug := strings.TrimPrefix(path, seoBlogPath+"/")
			if !strings.Contains(slug, "/") {
				var err error
				if contentBlog, ok := s.blog.(BlogContentIndex); ok {
					blogPost, err = contentBlog.PublicPublication(ctx, slug)
				} else {
					blogPost, err = s.blog.PublicMetadata(ctx, slug)
				}
				if err != nil {
					meta.Status = http.StatusServiceUnavailable
					return meta, true
				}
			}
			if blogPost != nil {
				title, description, socialImage, public = blogPost.Title, blogPost.Description, blogPost.CoverImage, true
				path = seoBlogPath + "/" + url.PathEscape(blogPost.Slug)
			}
			if !public {
				meta.Status = http.StatusNotFound
			}
			if socialImage == "" {
				socialImage = "/blog-assets/default-cover.webp"
			}
			largeImage = true
		} else if docsDetail {
			if s.docs == nil {
				meta.Status = http.StatusNotFound
				return meta, true
			}
			slug := strings.TrimPrefix(path, seoDocsPath+"/")
			if !strings.Contains(slug, "/") {
				var err error
				switch docsProvider := s.docs.(type) {
				case DocsLocalizedContentIndex:
					docPost, err = docsProvider.PublicPublicationForLocale(ctx, slug, language.code)
				case DocsContentIndex:
					docPost, err = docsProvider.PublicPublication(ctx, slug)
				default:
					title, description, public, err = s.docs.PublicMetadata(ctx, slug)
					if err != nil {
						meta.Status = http.StatusServiceUnavailable
						return meta, true
					}
					if public {
						docBase := seoDocBaseURL(settings)
						title = service.ReplaceDocPlaceholderDomain(title, docBase)
						description = service.ReplaceDocPlaceholderDomain(description, docBase)
					}
				}
				if err != nil {
					meta.Status = http.StatusServiceUnavailable
					return meta, true
				}
				if docPost != nil {
					docPost = service.ApplyDocPlaceholderDomainToPublication(docPost, seoDocBaseURL(settings))
					public = true
					title = strings.TrimSpace(docPost.SEOTitle)
					if title == "" {
						title = docPost.Title
					}
					description = strings.TrimSpace(docPost.SEODescription)
					if description == "" {
						description = docPost.Description
					}
				}
			}
			if !public {
				meta.Status = http.StatusNotFound
			}
		}
		if !public || !validQuery {
			return meta, true
		}
		meta.Title, meta.Description = title, description
	}

	rawPageTitle := meta.Title
	meta.NoIndex = false
	meta.Title = seoTitledPage(meta.Title, settings.SiteName)
	meta.OpenGraph = &seoOpenGraph{SiteName: settings.SiteName, Locale: language.openGraph, Type: "website"}
	if meta.Language == "" {
		meta.OpenGraph.Locale = ""
	}
	if docsDetail || blogDetail {
		meta.OpenGraph.Locale = ""
		meta.OpenGraph.Type = "article"
	}
	if blogPost != nil {
		if lang, ok := seoLanguageForCode(blogPost.Locale); ok {
			language = lang
			meta.Language, meta.OpenGraph.Locale = lang.tag, lang.openGraph
		} else if strings.TrimSpace(blogPost.Locale) == "" && seoHasVietnameseChars(blogPost.Title+" "+blogPost.Description) {
			meta.Language, meta.OpenGraph.Locale = "vi", "vi_VN"
		}
	}
	if docsDetail {
		var docLang seoLanguage
		if docPost != nil && strings.TrimSpace(docPost.Locale) != "" {
			if lang, ok := seoLanguageForCode(strings.TrimSpace(docPost.Locale)); ok {
				docLang = lang
			}
		}
		if docLang.code == "" {
			docBody := meta.Description
			if docPost != nil && strings.TrimSpace(docPost.Markdown) != "" {
				docBody = docPost.Markdown
			}
			docLang = detectDocContentLanguage(rawPageTitle, docBody)
		}
		language = docLang
		meta.Language, meta.OpenGraph.Locale = docLang.tag, docLang.openGraph
	}
	resolvedImage := ""
	if !seoIsUnsupportedSocialImage(socialImage) {
		resolvedImage = seoImageURL(settings.FrontendURL, socialImage)
	}
	if resolvedImage == "" {
		resolvedImage = seoImageURL(settings.FrontendURL, seoDefaultOGImage)
		if resolvedImage != "" {
			meta.OpenGraph.ImageWidth = seoDefaultOGWidth
			meta.OpenGraph.ImageHeight = seoDefaultOGHeight
			largeImage = true
		}
	}
	meta.OpenGraph.Image = resolvedImage
	meta.OpenGraph.LargeImage = largeImage && meta.OpenGraph.Image != ""

	bodyCtx := seoBodyContext{
		settings:        settings,
		language:        language,
		path:            path,
		title:           rawPageTitle,
		desc:            meta.Description,
		model:           matchedModel,
		providerPricing: matchedProvider,
		comparePage:     matchedCompare,
		toolGuide:       matchedGuide,
		blogPost:        blogPost,
		docPost:         docPost,
	}
	if (path == seoHomePath || path == seoMarketPath) && settings.MarketPublic && s.models != nil {
		if catalog, err := s.publicModels(request.Context(), settings); err == nil {
			bodyCtx.models = catalog
		}
	}
	if path == seoBlogPath && s.blog != nil {
		ctx, cancel := context.WithTimeout(request.Context(), time.Second)
		bodyCtx.blogList = s.loadPublicBlogSummaries(ctx, 25)
		cancel()
	}
	if path == seoDocsPath && s.docs != nil {
		ctx, cancel := context.WithTimeout(request.Context(), time.Second)
		if nav := s.loadPublicDocNavigation(ctx, language.code); nav != nil {
			bodyCtx.docNav = nav
			bodyCtx.docList = nav.Articles
		} else {
			bodyCtx.docList = s.loadPublicDocSummaries(ctx)
		}
		cancel()
	}
	meta.BodyHTML = buildSEOSSRBody(bodyCtx)

	if settings.FrontendURL == "" {
		return meta, true
	}
	meta.RSSURL = settings.FrontendURL + BlogRSSPath
	variant := "en"
	if translated {
		variant = language.code
		meta.Alternates = seoAlternates(settings.FrontendURL, path)
	}
	if blogPost != nil && len(blogPost.Translations) > 0 {
		meta.Alternates = seoBlogAlternates(settings.FrontendURL, blogPost)
	}
	if docsDetail && docPost != nil {
		docLocales := seoDocPublishedLocales(docPost.OriginalLocale, docPost.AvailableLocales)
		if len(docLocales) > 1 {
			meta.Alternates = seoDocAlternates(settings.FrontendURL, path, docPost.OriginalLocale, docLocales)
			meta.Canonical = seoDocLocaleURL(settings.FrontendURL, path, language.code, docPost.OriginalLocale, docLocales)
		} else {
			meta.Canonical = seoPageURL(settings.FrontendURL, path, "en")
		}
	} else {
		meta.Canonical = seoPageURL(settings.FrontendURL, path, variant)
	}
	meta.Structured = seoJSONLD(settings, language, path, meta, blogPost, matchedModel, matchedProvider, matchedCompare, matchedGuide)
	return meta, true
}

func seoTitledPage(title, siteName string) string {
	if title == "" {
		return siteName
	}
	return title + " · " + siteName
}

type seoOpenGraph struct {
	LargeImage  bool
	SiteName    string
	Locale      string
	Type        string
	Image       string
	ImageWidth  int
	ImageHeight int
}

type seoAlternate struct {
	Lang string `xml:"hreflang,attr"`
	URL  string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
}

func seoAlternates(base, path string) []seoAlternate {
	result := make([]seoAlternate, 0, len(seoLanguages)+1)
	for _, lang := range seoLanguages {
		result = append(result, seoAlternate{Lang: lang.tag, URL: seoPageURL(base, path, lang.code), Rel: "alternate"})
	}
	return append(result, seoAlternate{Lang: "x-default", URL: seoPageURL(base, path, "en"), Rel: "alternate"})
}

func seoRequestLanguage(rawQuery string) (seoLanguage, bool) {
	query, err := url.ParseQuery(rawQuery)
	if err != nil {
		return seoLanguages[0], false
	}
	if len(query) == 0 {
		return seoLanguages[0], true
	}
	variants := query["lang"]
	if len(query) != 1 || len(variants) != 1 {
		return seoLanguages[0], false
	}
	return seoLanguageForCode(variants[0])
}

func seoLanguageForCode(code string) (seoLanguage, bool) {
	for _, lang := range seoLanguages {
		if code == lang.code {
			return lang, true
		}
	}
	return seoLanguages[0], false
}

// detectDocContentLanguage inspects a doc's actual title and body text to determine
// its true content language: Chinese (zh-Hans) when Han/CJK runes are present, else English (en).
func detectDocContentLanguage(title, body string) seoLanguage {
	for _, text := range []string{title, body} {
		for _, r := range text {
			if unicode.Is(unicode.Han, r) {
				if zh, ok := seoLanguageForCode("zh"); ok {
					return zh
				}
				break
			}
		}
	}
	return seoLanguages[0]
}

// seoDocBaseURL resolves the site base URL for documentation examples and cURL snippets,
// preferring api_base_url over frontend_url.
func seoDocBaseURL(settings PublicSEOSettings) string {
	return service.ResolveDocBaseURL(settings.APIBaseURL, settings.FrontendURL)
}

// seoRootRedirectURL builds a safe relative redirect from "/" to "/home",
// preserving valid query parameters without ever allowing open redirects or header injection.
func seoRootRedirectURL(rawQuery string) string {
	if rawQuery == "" {
		return seoHomePath
	}
	parsed, err := url.ParseQuery(rawQuery)
	if err != nil || len(parsed) == 0 {
		return seoHomePath
	}
	encoded := parsed.Encode()
	if encoded == "" {
		return seoHomePath
	}
	return seoHomePath + "?" + encoded
}

func seoBlogAlternates(base string, post *service.BlogPublication) []seoAlternate {
	return seoBlogLanguageAlternates(base, post.OriginalSlug, post.OriginalLocale, post.Translations)
}

func seoBlogLanguageAlternates(base, originalSlug, originalLocale string, translations []service.BlogLanguageLink) []seoAlternate {
	original := base + seoBlogPath + "/" + url.PathEscape(originalSlug)
	alternates := []seoAlternate{{Lang: "x-default", URL: original, Rel: "alternate"}}
	if lang, ok := seoLanguageForCode(originalLocale); ok {
		alternates = append(alternates, seoAlternate{Lang: lang.tag, URL: original, Rel: "alternate"})
	}
	for _, translation := range translations {
		if lang, ok := seoLanguageForCode(translation.Locale); ok {
			alternates = append(alternates, seoAlternate{
				Lang: lang.tag, URL: base + seoBlogPath + "/" + url.PathEscape(translation.Slug), Rel: "alternate",
			})
		}
	}
	return alternates
}

func seoDocPublishedLocales(originalLocale string, availableLocales []string) []string {
	out := make([]string, 0, len(availableLocales)+1)
	seen := make(map[string]bool, len(availableLocales)+1)
	add := func(code string) {
		code = strings.TrimSpace(code)
		if code == "" || seen[code] {
			return
		}
		if _, ok := seoLanguageForCode(code); !ok {
			return
		}
		seen[code] = true
		out = append(out, code)
	}
	add(originalLocale)
	for _, code := range availableLocales {
		add(code)
	}
	return out
}

func seoDocDefaultLocale(originalLocale string, publishedLocales []string) string {
	for _, code := range publishedLocales {
		if code == "en" {
			return "en"
		}
	}
	if orig := strings.TrimSpace(originalLocale); orig != "" {
		return orig
	}
	if len(publishedLocales) > 0 {
		return publishedLocales[0]
	}
	return "en"
}

func seoDocLocaleURL(base, path, locale, originalLocale string, publishedLocales []string) string {
	defaultLocale := seoDocDefaultLocale(originalLocale, publishedLocales)
	if locale == "" || locale == defaultLocale {
		return base + path
	}
	return base + path + "?lang=" + url.QueryEscape(locale)
}

func seoDocAlternates(base, path, originalLocale string, publishedLocales []string) []seoAlternate {
	if len(publishedLocales) <= 1 {
		return nil
	}
	alternates := make([]seoAlternate, 0, len(publishedLocales)+1)
	for _, code := range publishedLocales {
		if lang, ok := seoLanguageForCode(code); ok {
			alternates = append(alternates, seoAlternate{
				Lang: lang.tag,
				URL:  seoDocLocaleURL(base, path, code, originalLocale, publishedLocales),
				Rel:  "alternate",
			})
		}
	}
	alternates = append(alternates, seoAlternate{
		Lang: "x-default",
		URL:  base + path,
		Rel:  "alternate",
	})
	return alternates
}

func seoSiteURL(value string) string {
	value = strings.TrimSpace(value)
	if strings.ContainsRune(value, '\\') || strings.IndexFunc(value, unicode.IsControl) >= 0 {
		return ""
	}
	u, err := url.Parse(value)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" ||
		u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return ""
	}
	return strings.TrimRight(u.String(), "/")
}

func seoIsUnsupportedSocialImage(value string) bool {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return true
	}
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "data:") {
		return true
	}
	clean := lower
	if idx := strings.IndexAny(clean, "?#"); idx >= 0 {
		clean = clean[:idx]
	}
	return strings.HasSuffix(clean, ".svg")
}

func seoImageURL(base, value string) string {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "/") && !strings.HasPrefix(value, "//") && base != "" {
		origin, err := url.Parse(base)
		if err != nil {
			return ""
		}
		origin.Path, origin.RawPath = "", ""
		return seoSiteURL(origin.String() + value)
	}
	return seoSiteURL(value)
}

func seoPageURL(base, path, language string) string {
	value := base + path
	if language != "en" {
		value += "?lang=" + url.QueryEscape(language)
	}
	return value
}

func seoPublisherLogo(siteURL, siteLogo, fallbackImage string) string {
	if !seoIsUnsupportedSocialImage(siteLogo) {
		if u := seoImageURL(siteURL, siteLogo); u != "" {
			return u
		}
	}
	if u := seoImageURL(siteURL, seoDefaultOGImage); u != "" {
		return u
	}
	return fallbackImage
}

func seoJSONLD(settings PublicSEOSettings, language seoLanguage, path string, meta PageMetadata, blogPost *service.BlogPublication, model *PublicModelCatalogEntry, providerPricing *seoProviderPricingHub, comparePage *seoComparePage, toolGuide *seoToolGuidePage) []byte {
	siteName := settings.SiteName
	siteURL := settings.FrontendURL
	siteID := siteURL + "/#website"
	orgID := siteURL + "/#organization"
	website := map[string]any{
		"@type": "WebSite", "@id": siteID, "url": siteURL + "/home", "name": siteName,
	}
	pageType := "WebPage"
	switch {
	case path == seoHomePath,
		path == seoQuickstartPath,
		path == seoDownloadPath,
		path == seoStatusPath,
		path == seoSupportPath,
		path == seoPartnersPath,
		path == seoTermsPath,
		path == seoPrivacyPath,
		path == seoRefundPolicyPath,
		path == seoTokushohoPath:
		pageType = "WebPage"
	case path == seoMarketPath, path == seoPlansPath, path == seoDocsPath, strings.HasPrefix(path, seoPricingPrefix):
		pageType = "CollectionPage"
	case path == seoBlogPath:
		pageType = "Blog"
	case strings.HasPrefix(path, seoDocsPath+"/"), strings.HasPrefix(path, seoGuidesPrefix):
		pageType = "TechArticle"
	case strings.HasPrefix(path, seoBlogPath+"/"):
		pageType = "BlogPosting"
	}
	page := map[string]any{
		"@type": pageType, "@id": meta.Canonical + "#webpage", "url": meta.Canonical, "name": meta.Title,
		"description": meta.Description, "isPartOf": map[string]string{"@id": siteID},
	}
	if pageType == "BlogPosting" {
		headline := meta.Title
		if blogPost != nil && blogPost.Title != "" {
			headline = blogPost.Title
		}
		page["headline"] = headline
		page["mainEntityOfPage"] = map[string]any{
			"@type": "WebPage",
			"@id":   meta.Canonical,
		}
		if blogPost != nil && !blogPost.PublishedAt.IsZero() {
			published := blogPost.PublishedAt.UTC().Format(time.RFC3339)
			page["datePublished"] = published
			modified := blogPost.UpdatedAt
			if modified.IsZero() {
				modified = blogPost.PublishedAt
			}
			page["dateModified"] = modified.UTC().Format(time.RFC3339)
		}
		page["author"] = map[string]any{
			"@type": "Organization",
			"name":  siteName,
			"url":   siteURL + "/home",
		}
		publisher := map[string]any{
			"@type": "Organization",
			"name":  siteName,
			"url":   siteURL + "/home",
		}
		if logo := seoPublisherLogo(siteURL, settings.SiteLogo, meta.OpenGraph.Image); logo != "" {
			publisher["logo"] = map[string]any{
				"@type": "ImageObject",
				"url":   logo,
			}
		}
		page["publisher"] = publisher
		if meta.OpenGraph != nil && meta.OpenGraph.Image != "" {
			page["image"] = meta.OpenGraph.Image
		}
	}
	if meta.Language != "" && (meta.OpenGraph.Type != "article" || meta.OpenGraph.Locale != "") {
		page["inLanguage"] = meta.Language
	}

	graph := []any{website, page}
	if model != nil {
		page["mainEntity"] = map[string]string{"@id": meta.Canonical + "#product"}
		graph = append(graph, seoModelProductJSONLD(settings, meta, *model))
	}
	if providerPricing != nil {
		page["mainEntity"] = map[string]string{"@id": meta.Canonical + "#pricing-list"}
		page["breadcrumb"] = map[string]string{"@id": meta.Canonical + "#breadcrumb"}
		graph = append(graph, seoProviderPricingJSONLD(settings, meta, *providerPricing)...)
	}
	if comparePage != nil {
		page["breadcrumb"] = map[string]string{"@id": meta.Canonical + "#breadcrumb"}
		graph = append(graph, seoCompareJSONLD(settings, meta, *comparePage)...)
	}
	if toolGuide != nil {
		page["mainEntity"] = map[string]string{"@id": meta.Canonical + "#howto"}
		page["breadcrumb"] = map[string]string{"@id": meta.Canonical + "#breadcrumb"}
		graph = append(graph, seoGuideJSONLD(settings, meta, *toolGuide)...)
	}
	if path == seoHomePath {
		website["publisher"] = map[string]string{"@id": orgID}
		org := map[string]any{
			"@type": "Organization",
			"@id":   orgID,
			"name":  siteName,
			"url":   siteURL + "/home",
		}
		if logo := seoPublisherLogo(siteURL, settings.SiteLogo, meta.OpenGraph.Image); logo != "" {
			org["logo"] = logo
		}
		if email := strings.TrimSpace(settings.SupportEmail); email != "" {
			org["email"] = email
			org["contactPoint"] = map[string]any{
				"@type":       "ContactPoint",
				"contactType": "customer support",
				"email":       email,
			}
		}
		if discord := seoSiteURL(settings.SupportDiscordURL); discord != "" {
			org["sameAs"] = []string{discord}
		}
		software := map[string]any{
			"@type":               "SoftwareApplication",
			"@id":                 siteURL + "/#software",
			"name":                siteName,
			"url":                 siteURL + "/home",
			"applicationCategory": "DeveloperApplication",
			"operatingSystem":     "Web, macOS, Linux, Windows",
			"description":         meta.Description,
			"provider":            map[string]string{"@id": orgID},
		}
		graph = append(graph, org, software)
		if !settings.CustomHome && len(language.faq) > 0 {
			entities := make([]map[string]any, 0, len(language.faq))
			for _, item := range language.faq {
				entities = append(entities, map[string]any{
					"@type": "Question",
					"name":  item.question,
					"acceptedAnswer": map[string]any{
						"@type": "Answer",
						"text":  item.answer,
					},
				})
			}
			faqPage := map[string]any{
				"@type":      "FAQPage",
				"@id":        meta.Canonical + "#faq",
				"url":        meta.Canonical,
				"mainEntity": entities,
			}
			if meta.Language != "" {
				faqPage["inLanguage"] = meta.Language
			}
			graph = append(graph, faqPage)
		}
	}
	value, _ := json.Marshal(map[string]any{"@context": "https://schema.org", "@graph": graph})
	return value
}

type seoSitemapEntry struct {
	URL        string         `xml:"loc"`
	LastMod    string         `xml:"lastmod,omitempty"`
	Alternates []seoAlternate `xml:"xhtml:link"`
}

func (s *PublicSEO) Sitemap(w http.ResponseWriter, request *http.Request) {
	settings, loaded := s.snapshot(request.Context())
	sitemap := struct {
		XMLName xml.Name          `xml:"urlset"`
		XMLNS   string            `xml:"xmlns,attr"`
		XHTML   string            `xml:"xmlns:xhtml,attr"`
		Entries []seoSitemapEntry `xml:"url"`
	}{
		XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9",
		XHTML: "http://www.w3.org/1999/xhtml",
	}
	if loaded && !settings.BackendMode && settings.FrontendURL != "" {
		paths := []string{seoHomePath}
		if settings.MarketPublic {
			paths = append(paths, seoMarketPath)
		}
		paths = append(paths,
			seoPlansPath,
			seoQuickstartPath,
			seoDownloadPath,
			seoStatusPath,
			seoSupportPath,
			seoPartnersPath,
			seoTermsPath,
			seoPrivacyPath,
			seoRefundPolicyPath,
			seoTokushohoPath,
		)
		paths = append(paths, seoAllComparePaths()...)
		paths = append(paths, seoAllGuidePaths()...)
		for _, path := range paths {
			if path == seoHomePath && settings.CustomHome {
				sitemap.Entries = append(sitemap.Entries, seoSitemapEntry{URL: settings.FrontendURL + path})
				continue
			}
			alternates := seoAlternates(settings.FrontendURL, path)
			for _, lang := range seoLanguages {
				sitemap.Entries = append(sitemap.Entries, seoSitemapEntry{
					URL: seoPageURL(settings.FrontendURL, path, lang.code), Alternates: alternates,
				})
			}
		}
		if settings.MarketPublic && s.models != nil {
			ctx, cancel := context.WithTimeout(request.Context(), 2*time.Second)
			defer cancel()
			catalog, err := s.publicModels(ctx, settings)
			if err != nil {
				http.Error(w, "Sitemap temporarily unavailable", http.StatusServiceUnavailable)
				return
			}
			for _, hub := range seoAllProviderPricingHubs(catalog) {
				hubPath := seoProviderPricingPath(hub.Slug)
				alternates := seoAlternates(settings.FrontendURL, hubPath)
				for _, lang := range seoLanguages {
					sitemap.Entries = append(sitemap.Entries, seoSitemapEntry{
						URL:        seoPageURL(settings.FrontendURL, hubPath, lang.code),
						Alternates: alternates,
					})
				}
			}
			for _, m := range catalog {
				modelPath := seoModelPath(m.Name)
				sitemap.Entries = append(sitemap.Entries, seoSitemapEntry{
					URL:        settings.FrontendURL + modelPath,
					Alternates: seoAlternates(settings.FrontendURL, modelPath),
				})
			}
		}
		if s.docs != nil {
			ctx, cancel := context.WithTimeout(request.Context(), 2*time.Second)
			defer cancel()
			var docs []service.DocSlugEntry
			var err error
			if richDocs, ok := s.docs.(DocsSitemapIndex); ok {
				docs, err = richDocs.PublicSitemapEntries(ctx)
			} else {
				docs, err = s.docs.PublicSlugs(ctx)
			}
			if err != nil {
				http.Error(w, "Sitemap temporarily unavailable", http.StatusServiceUnavailable)
				return
			}
			docsIndexAlternates := seoAlternates(settings.FrontendURL, seoDocsPath)
			for _, lang := range seoLanguages {
				sitemap.Entries = append(sitemap.Entries, seoSitemapEntry{
					URL:        seoPageURL(settings.FrontendURL, seoDocsPath, lang.code),
					Alternates: docsIndexAlternates,
				})
			}
			for _, doc := range docs {
				docPath := seoDocsPath + "/" + url.PathEscape(doc.Slug)
				lastMod := ""
				if !doc.UpdatedAt.IsZero() {
					lastMod = doc.UpdatedAt.UTC().Format(time.RFC3339)
				}
				publishedLocales := seoDocPublishedLocales(doc.Locale, doc.TranslatedLocales)
				if len(publishedLocales) > 1 {
					alternates := seoDocAlternates(settings.FrontendURL, docPath, doc.Locale, publishedLocales)
					for _, loc := range publishedLocales {
						sitemap.Entries = append(sitemap.Entries, seoSitemapEntry{
							URL:        seoDocLocaleURL(settings.FrontendURL, docPath, loc, doc.Locale, publishedLocales),
							LastMod:    lastMod,
							Alternates: alternates,
						})
					}
					continue
				}
				sitemap.Entries = append(sitemap.Entries, seoSitemapEntry{
					URL:     settings.FrontendURL + docPath,
					LastMod: lastMod,
				})
			}
		}
		if s.blog != nil {
			ctx, cancel := context.WithTimeout(request.Context(), 2*time.Second)
			defer cancel()
			base := settings.FrontendURL + seoBlogPath
			if richBlog, ok := s.blog.(BlogSitemapIndex); ok {
				entries, err := richBlog.PublicSitemapEntries(ctx)
				if err != nil {
					http.Error(w, "Sitemap temporarily unavailable", http.StatusServiceUnavailable)
					return
				}
				sitemap.Entries = append(sitemap.Entries, seoSitemapEntry{URL: base})
				for _, item := range entries {
					entry := seoSitemapEntry{URL: base + "/" + url.PathEscape(item.Slug)}
					if !item.UpdatedAt.IsZero() {
						entry.LastMod = item.UpdatedAt.UTC().Format(time.RFC3339)
					}
					if len(item.Translations) > 0 {
						entry.Alternates = seoBlogLanguageAlternates(settings.FrontendURL, item.OriginalSlug, item.OriginalLocale, item.Translations)
					}
					sitemap.Entries = append(sitemap.Entries, entry)
				}
			} else {
				slugs, err := s.blog.PublicSlugs(ctx)
				if err != nil {
					http.Error(w, "Sitemap temporarily unavailable", http.StatusServiceUnavailable)
					return
				}
				sitemap.Entries = append(sitemap.Entries, seoSitemapEntry{URL: base})
				for _, slug := range slugs {
					sitemap.Entries = append(sitemap.Entries, seoSitemapEntry{URL: base + "/" + url.PathEscape(slug)})
				}
			}
		}
	}
	// Clear HTML nonce CSP on pure XML so browser built-in XML tree viewers
	// (e.g. Chromium XMLViewer) can render formatted XML instead of raw text nodes.
	w.Header().Del("Content-Security-Policy")
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	if request.Method == http.MethodHead {
		return
	}
	_, _ = fmt.Fprint(w, xml.Header)
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	_ = enc.Encode(sitemap)
	_, _ = fmt.Fprint(w, "\n")
}

func (s *PublicSEO) Robots(w http.ResponseWriter, request *http.Request) {
	settings, loaded := s.snapshot(request.Context())
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	if request.Method == http.MethodHead {
		return
	}
	// Crawl HTML marked noindex so search engines can observe the directive.
	// Vite assets and the public docs catalog remain accessible for rendering.
	_, _ = fmt.Fprint(w, "User-agent: *\nAllow: /\n")
	if loaded && !settings.BackendMode && settings.FrontendURL != "" {
		_, _ = fmt.Fprintf(w, "Sitemap: %s/sitemap.xml\n", settings.FrontendURL)
	}
}

// seoHasVietnameseChars detects Vietnamese-specific diacritic runes (đ/ă/ơ/ư and
// stacked Vietnamese tone combinations) for standalone non-localized blog posts.
func seoHasVietnameseChars(text string) bool {
	hits := 0
	for _, r := range text {
		switch {
		case r == 'đ' || r == 'Đ' || r == 'ă' || r == 'Ă' || r == 'ơ' || r == 'Ơ' || r == 'ư' || r == 'Ư':
			hits++
		case r >= 0x1EA0 && r <= 0x1EF9: // Latin Extended Additional (Vietnamese stacked vowels)
			hits++
		}
		if hits >= 2 {
			return true
		}
	}
	return false
}
