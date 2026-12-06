package web

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

const seoTokensPerMillion = 1_000_000

// PublicModelOffer describes a single publicly visible group offer for a model.
type PublicModelOffer struct {
	GroupName       string
	RateMultiplier  float64
	BillingMode     string
	InputPrice      *float64 // Effective discounted USD per token.
	OutputPrice     *float64 // Effective discounted USD per token.
	CacheReadPrice  *float64 // Effective discounted USD per token.
	PerRequestPrice *float64 // Effective discounted USD per request / image / second.
	RequestTier     string
}

// PublicModelCatalogEntry summarizes a publicly listed model across non-exclusive active groups.
type PublicModelCatalogEntry struct {
	Name             string
	Platform         string
	BillingMode      string
	BaseInputPrice   *float64 // Official (or unmultiplied base) USD per token.
	InputPrice       *float64 // Lowest effective discounted USD per token.
	BaseOutputPrice  *float64 // Official (or unmultiplied base) USD per token.
	OutputPrice      *float64 // Lowest effective discounted USD per token.
	CacheReadPrice   *float64 // Lowest effective discounted USD per token.
	BaseRequestPrice *float64 // Unmultiplied base USD per request / image / second.
	PerRequestPrice  *float64 // Lowest effective discounted USD per request / image / second.
	Offers           []PublicModelOffer
}

// ModelCatalogIndex supplies publicly visible models for SSR, /models/:modelId, sitemap.xml, and /llms.txt.
// Implementations MUST only include non-exclusive public groups and return nil when model plaza requires auth.
type ModelCatalogIndex interface {
	PublicCatalog(context.Context) ([]PublicModelCatalogEntry, error)
}

type plazaGroupsCatalogIndex struct {
	load func(context.Context) ([]service.PlazaGroup, error)
}

// NewPlazaGroupsCatalogIndex adapts anonymous ModelPlazaService/Handler groups into a ModelCatalogIndex.
func NewPlazaGroupsCatalogIndex(load func(context.Context) ([]service.PlazaGroup, error)) ModelCatalogIndex {
	if load == nil {
		return nil
	}
	return &plazaGroupsCatalogIndex{load: load}
}

func (p *plazaGroupsCatalogIndex) PublicCatalog(ctx context.Context) ([]PublicModelCatalogEntry, error) {
	groups, err := p.load(ctx)
	if err != nil {
		return nil, err
	}
	return buildPublicModelCatalog(groups), nil
}

func buildPublicModelCatalog(groups []service.PlazaGroup) []PublicModelCatalogEntry {
	byName := make(map[string]*PublicModelCatalogEntry)
	order := make([]string, 0)

	for i := range groups {
		g := &groups[i]
		// Defense in depth: never expose exclusive groups in public SEO or llms.txt.
		if g.IsExclusive {
			continue
		}
		for j := range g.Models {
			m := &g.Models[j]
			name := strings.TrimSpace(m.Name)
			if name == "" {
				continue
			}

			mode := service.BillingModeToken
			if m.Pricing != nil && m.Pricing.BillingMode != "" {
				mode = m.Pricing.BillingMode
			}
			rate := seoPlazaModelRate(mode, g)
			baseIn, baseOut, baseCache, baseReq, reqTier := seoResolveBasePrices(m.Pricing)
			effIn := seoScalePtr(baseIn, rate)
			effOut := seoScalePtr(baseOut, rate)
			effCache := seoScalePtr(baseCache, rate)
			effReq := seoScalePtr(baseReq, rate)

			officialIn := baseIn
			officialOut := baseOut
			if m.OfficialPricing != nil {
				if m.OfficialPricing.InputPrice != nil && *m.OfficialPricing.InputPrice > 0 {
					officialIn = seoCloneFloatPtr(m.OfficialPricing.InputPrice)
				}
				if m.OfficialPricing.OutputPrice != nil && *m.OfficialPricing.OutputPrice > 0 {
					officialOut = seoCloneFloatPtr(m.OfficialPricing.OutputPrice)
				}
			}

			offer := PublicModelOffer{
				GroupName:       strings.TrimSpace(g.Name),
				RateMultiplier:  rate,
				BillingMode:     string(mode),
				InputPrice:      effIn,
				OutputPrice:     effOut,
				CacheReadPrice:  effCache,
				PerRequestPrice: effReq,
				RequestTier:     reqTier,
			}

			entry, ok := byName[name]
			if !ok {
				platform := strings.TrimSpace(m.Platform)
				if platform == "" {
					platform = strings.TrimSpace(g.Platform)
				}
				entry = &PublicModelCatalogEntry{
					Name:             name,
					Platform:         platform,
					BillingMode:      string(mode),
					BaseInputPrice:   officialIn,
					InputPrice:       effIn,
					BaseOutputPrice:  officialOut,
					OutputPrice:      effOut,
					CacheReadPrice:   effCache,
					BaseRequestPrice: baseReq,
					PerRequestPrice:  effReq,
					Offers:           []PublicModelOffer{offer},
				}
				byName[name] = entry
				order = append(order, name)
				continue
			}

			entry.Offers = append(entry.Offers, offer)
			if entry.Platform == "" && m.Platform != "" {
				entry.Platform = strings.TrimSpace(m.Platform)
			}
			if entry.BaseInputPrice == nil && officialIn != nil {
				entry.BaseInputPrice = officialIn
			}
			if entry.BaseOutputPrice == nil && officialOut != nil {
				entry.BaseOutputPrice = officialOut
			}
			if entry.BaseRequestPrice == nil && baseReq != nil {
				entry.BaseRequestPrice = baseReq
			}
			entry.InputPrice = seoMinPositivePtr(entry.InputPrice, effIn)
			entry.OutputPrice = seoMinPositivePtr(entry.OutputPrice, effOut)
			entry.CacheReadPrice = seoMinPositivePtr(entry.CacheReadPrice, effCache)
			entry.PerRequestPrice = seoMinPositivePtr(entry.PerRequestPrice, effReq)
		}
	}

	result := make([]PublicModelCatalogEntry, 0, len(order))
	for _, name := range order {
		entry := byName[name]
		sort.SliceStable(entry.Offers, func(i, j int) bool {
			if entry.Offers[i].RateMultiplier != entry.Offers[j].RateMultiplier {
				return entry.Offers[i].RateMultiplier < entry.Offers[j].RateMultiplier
			}
			return entry.Offers[i].GroupName < entry.Offers[j].GroupName
		})
		result = append(result, *entry)
	}

	sort.Slice(result, func(i, j int) bool {
		li, lj := strings.ToLower(result[i].Name), strings.ToLower(result[j].Name)
		if li != lj {
			return li < lj
		}
		return result[i].Name < result[j].Name
	})
	return result
}

func seoPlazaModelRate(mode service.BillingMode, g *service.PlazaGroup) float64 {
	if mode == service.BillingModeImage && g.ImageRateIndependent {
		return g.ImageRateMultiplier
	}
	if mode == service.BillingModeVideo && g.VideoRateIndependent {
		if g.VideoRateMultiplier < 0 {
			return 0
		}
		return g.VideoRateMultiplier
	}
	return g.RateMultiplier
}

func seoResolveBasePrices(p *service.ChannelModelPricing) (input, output, cacheRead, perRequest *float64, requestTier string) {
	if p == nil {
		return nil, nil, nil, nil, ""
	}
	input = seoCloneFloatPtr(p.InputPrice)
	output = seoCloneFloatPtr(p.OutputPrice)
	cacheRead = seoCloneFloatPtr(p.CacheReadPrice)
	perRequest = seoCloneFloatPtr(p.PerRequestPrice)

	if len(p.Intervals) > 0 {
		// Find first token tier (lowest MinTokens) matching frontend catalogPrices.
		first := p.Intervals[0]
		for _, iv := range p.Intervals[1:] {
			if iv.MinTokens < first.MinTokens {
				first = iv
			}
		}
		input = seoResolveIntervalPrice(first.InputPrice, first.InputMultiplier, p.InputPrice)
		output = seoResolveIntervalPrice(first.OutputPrice, first.OutputMultiplier, p.OutputPrice)
		cacheRead = seoResolveIntervalPrice(first.CacheReadPrice, first.CacheReadMultiplier, p.CacheReadPrice)

		for _, iv := range p.Intervals {
			if iv.PerRequestPrice != nil {
				perRequest = seoCloneFloatPtr(iv.PerRequestPrice)
				requestTier = strings.TrimSpace(iv.TierLabel)
				break
			}
		}
	}
	return input, output, cacheRead, perRequest, requestTier
}

func seoResolveIntervalPrice(absolute, multiplier, fallback *float64) *float64 {
	if absolute != nil {
		return seoCloneFloatPtr(absolute)
	}
	if fallback == nil {
		return nil
	}
	m := 1.0
	if multiplier != nil {
		m = *multiplier
	}
	v := *fallback * m
	return &v
}

func seoCloneFloatPtr(v *float64) *float64 {
	if v == nil || math.IsNaN(*v) || math.IsInf(*v, 0) {
		return nil
	}
	c := *v
	return &c
}

func seoScalePtr(v *float64, factor float64) *float64 {
	if v == nil || math.IsNaN(*v) || math.IsInf(*v, 0) || math.IsNaN(factor) || math.IsInf(factor, 0) {
		return nil
	}
	scaled := *v * factor
	return &scaled
}

func seoMinPositivePtr(a, b *float64) *float64 {
	if b == nil {
		return a
	}
	if a == nil {
		return seoCloneFloatPtr(b)
	}
	if *b < *a {
		return seoCloneFloatPtr(b)
	}
	return a
}

// seoEncodeModelID matches JavaScript's encodeURIComponent(name) byte-for-byte
// so canonical URLs, sitemaps, SSR links, and frontend RouterLinks are identical.
func seoEncodeModelID(name string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	b.Grow(len(name))
	for i := 0; i < len(name); i++ {
		c := name[i]
		if (c >= 'A' && c <= 'Z') ||
			(c >= 'a' && c <= 'z') ||
			(c >= '0' && c <= '9') ||
			c == '-' || c == '_' || c == '.' || c == '!' || c == '~' || c == '*' || c == '\'' || c == '(' || c == ')' {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&0x0F])
	}
	return b.String()
}

func seoModelPath(name string) string {
	return seoModelsPrefix + seoEncodeModelID(name)
}

func seoMatchModel(catalog []PublicModelCatalogEntry, rawID string) (*PublicModelCatalogEntry, bool) {
	trimmed := strings.TrimSpace(rawID)
	if trimmed == "" || len(catalog) == 0 {
		return nil, false
	}
	for i := range catalog {
		if catalog[i].Name == trimmed {
			return &catalog[i], true
		}
	}
	for i := range catalog {
		if strings.EqualFold(catalog[i].Name, trimmed) {
			return &catalog[i], true
		}
	}
	return nil, false
}

func seoSavingsPercent(basePrice, price *float64) int {
	if basePrice == nil || price == nil {
		return 0
	}
	b, p := *basePrice, *price
	if math.IsNaN(b) || math.IsInf(b, 0) || math.IsNaN(p) || math.IsInf(p, 0) || b <= 0 || p >= b {
		return 0
	}
	pct := int(math.Round((1 - p/b) * 100))
	if pct > 0 {
		return pct
	}
	return 0
}

func seoModelSavingsPercent(m PublicModelCatalogEntry) int {
	if pct := seoSavingsPercent(m.BaseInputPrice, m.InputPrice); pct > 0 {
		return pct
	}
	if pct := seoSavingsPercent(m.BaseOutputPrice, m.OutputPrice); pct > 0 {
		return pct
	}
	return seoSavingsPercent(m.BaseRequestPrice, m.PerRequestPrice)
}

func seoProviderDisplayName(platform string) string {
	switch strings.ToLower(strings.TrimSpace(platform)) {
	case "anthropic":
		return "Anthropic"
	case "openai":
		return "OpenAI"
	case "gemini":
		return "Google Gemini"
	case "antigravity":
		return "Antigravity"
	case "deepseek":
		return "DeepSeek"
	case "xai", "grok":
		return "xAI"
	case "qwen":
		return "Qwen"
	case "":
		return "AI Provider"
	default:
		p := strings.TrimSpace(platform)
		return strings.ToUpper(p[:1]) + p[1:]
	}
}

func seoFormatScaledAmount(value float64, scale float64) string {
	scaled := value * scale
	if math.IsNaN(scaled) || math.IsInf(scaled, 0) {
		return ""
	}
	s := strconv.FormatFloat(scaled, 'f', 6, 64)
	s = strings.TrimRight(s, "0")
	if strings.HasSuffix(s, ".") {
		s += "00"
	} else if dot := strings.IndexByte(s, '.'); dot >= 0 {
		if len(s)-dot-1 < 2 {
			s += strings.Repeat("0", 2-(len(s)-dot-1))
		}
	} else {
		s += ".00"
	}
	return s
}

func seoFormatUSDPer1M(perToken *float64) string {
	if perToken == nil {
		return ""
	}
	return seoFormatScaledAmount(*perToken, seoTokensPerMillion)
}

func seoFormatUSDUnit(value *float64) string {
	if value == nil {
		return ""
	}
	return seoFormatScaledAmount(*value, 1)
}

func seoUnitLabel(billingMode string) (specName, unitText string) {
	switch billingMode {
	case string(service.BillingModeImage):
		return "Per image", "image"
	case string(service.BillingModeVideo):
		return "Per second", "second"
	default:
		return "Per request", "request"
	}
}

func seoModelPageCopy(m PublicModelCatalogEntry) (title, description string) {
	savePct := seoModelSavingsPercent(m)
	if savePct > 0 {
		title = fmt.Sprintf("%s API Pricing — Save %d%% vs Official", m.Name, savePct)
	} else {
		title = fmt.Sprintf("%s API Pricing", m.Name)
	}

	provider := seoProviderDisplayName(m.Platform)
	inStr := seoFormatUSDPer1M(m.InputPrice)
	outStr := seoFormatUSDPer1M(m.OutputPrice)
	reqStr := seoFormatUSDUnit(m.PerRequestPrice)

	switch {
	case inStr != "" && outStr != "":
		if savePct > 0 {
			baseIn := seoFormatUSDPer1M(m.BaseInputPrice)
			baseOut := seoFormatUSDPer1M(m.BaseOutputPrice)
			if baseIn != "" && baseOut != "" {
				description = fmt.Sprintf(
					"Compare %s (%s) API pricing: $%s/1M input and $%s/1M output tokens (Save %d%% vs official $%s/$%s). Unified OpenAI & Anthropic compatible gateway with Zero Data Retention.",
					m.Name, provider, inStr, outStr, savePct, baseIn, baseOut,
				)
			} else {
				description = fmt.Sprintf(
					"Compare %s (%s) API pricing: $%s/1M input and $%s/1M output tokens (Save %d%% vs official). Unified OpenAI & Anthropic compatible gateway with Zero Data Retention.",
					m.Name, provider, inStr, outStr, savePct,
				)
			}
		} else {
			description = fmt.Sprintf(
				"Compare %s (%s) API pricing: $%s/1M input and $%s/1M output tokens. Unified OpenAI & Anthropic compatible gateway with Zero Data Retention.",
				m.Name, provider, inStr, outStr,
			)
		}
	case reqStr != "":
		_, unitText := seoUnitLabel(m.BillingMode)
		if savePct > 0 {
			description = fmt.Sprintf(
				"Access %s (%s) API from $%s per %s (Save %d%% vs official). Unified AI API gateway with transparent pricing and Zero Data Retention.",
				m.Name, provider, reqStr, unitText, savePct,
			)
		} else {
			description = fmt.Sprintf(
				"Access %s (%s) API from $%s per %s via a unified AI API gateway with transparent pricing and Zero Data Retention.",
				m.Name, provider, reqStr, unitText,
			)
		}
	default:
		description = fmt.Sprintf(
			"Access %s (%s) via a unified OpenAI & Anthropic compatible AI API gateway with transparent pricing, high reliability, and Zero Data Retention.",
			m.Name, provider,
		)
	}
	return title, description
}

func seoModelProductJSONLD(settings PublicSEOSettings, meta PageMetadata, m PublicModelCatalogEntry) map[string]any {
	product := map[string]any{
		"@type":       "Product",
		"@id":         meta.Canonical + "#product",
		"name":        m.Name + " API",
		"sku":         m.Name,
		"category":    "AI Model API",
		"description": meta.Description,
		"url":         meta.Canonical,
		"brand": map[string]any{
			"@type": "Brand",
			"name":  seoProviderDisplayName(m.Platform),
		},
	}

	var specs []map[string]any
	primaryPrice := ""

	isUnitMode := m.BillingMode == string(service.BillingModeImage) ||
		m.BillingMode == string(service.BillingModeVideo) ||
		m.BillingMode == string(service.BillingModePerRequest)

	if isUnitMode && m.PerRequestPrice != nil && *m.PerRequestPrice > 0 {
		priceStr := seoFormatUSDUnit(m.PerRequestPrice)
		specName, unitText := seoUnitLabel(m.BillingMode)
		primaryPrice = priceStr
		specs = append(specs, map[string]any{
			"@type":         "UnitPriceSpecification",
			"name":          specName,
			"price":         priceStr,
			"priceCurrency": "USD",
			"unitText":      unitText,
		})
	} else {
		if m.InputPrice != nil && *m.InputPrice > 0 {
			priceStr := seoFormatUSDPer1M(m.InputPrice)
			primaryPrice = priceStr
			specs = append(specs, map[string]any{
				"@type":         "UnitPriceSpecification",
				"name":          "Input tokens",
				"price":         priceStr,
				"priceCurrency": "USD",
				"unitText":      "1M tokens",
			})
		}
		if m.OutputPrice != nil && *m.OutputPrice > 0 {
			priceStr := seoFormatUSDPer1M(m.OutputPrice)
			if primaryPrice == "" {
				primaryPrice = priceStr
			}
			specs = append(specs, map[string]any{
				"@type":         "UnitPriceSpecification",
				"name":          "Output tokens",
				"price":         priceStr,
				"priceCurrency": "USD",
				"unitText":      "1M tokens",
			})
		}
		if m.CacheReadPrice != nil && *m.CacheReadPrice > 0 {
			priceStr := seoFormatUSDPer1M(m.CacheReadPrice)
			specs = append(specs, map[string]any{
				"@type":         "UnitPriceSpecification",
				"name":          "Cache read tokens",
				"price":         priceStr,
				"priceCurrency": "USD",
				"unitText":      "1M tokens",
			})
		}
		if primaryPrice == "" && m.PerRequestPrice != nil && *m.PerRequestPrice > 0 {
			priceStr := seoFormatUSDUnit(m.PerRequestPrice)
			specName, unitText := seoUnitLabel(m.BillingMode)
			primaryPrice = priceStr
			specs = append(specs, map[string]any{
				"@type":         "UnitPriceSpecification",
				"name":          specName,
				"price":         priceStr,
				"priceCurrency": "USD",
				"unitText":      unitText,
			})
		}
	}

	if primaryPrice != "" {
		offer := map[string]any{
			"@type":         "Offer",
			"url":           meta.Canonical,
			"priceCurrency": "USD",
			"price":         primaryPrice,
			"availability":  "https://schema.org/InStock",
			"seller": map[string]any{
				"@type": "Organization",
				"name":  settings.SiteName,
				"url":   settings.FrontendURL + "/home",
			},
		}
		if len(specs) > 0 {
			offer["priceSpecification"] = specs
		}
		product["offers"] = offer
	}

	return product
}
