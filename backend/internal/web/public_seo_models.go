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
	GroupI18n       service.GroupI18n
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
				GroupI18n:       g.I18n,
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
			_ = b.WriteByte(c)
			continue
		}
		_ = b.WriteByte('%')
		_ = b.WriteByte(hex[c>>4])
		_ = b.WriteByte(hex[c&0x0F])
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

type seoModelCopy struct {
	titleWithSavings       string // fmt(modelName, savePct)
	titlePlain             string // fmt(modelName)
	descTokenWithOfficial  string // fmt(modelName, provider, inStr, outStr, savePct, baseIn, baseOut)
	descTokenWithSavings   string // fmt(modelName, provider, inStr, outStr, savePct)
	descTokenPlain         string // fmt(modelName, provider, inStr, outStr)
	descUnitWithSavings    string // fmt(modelName, provider, reqStr, unitText, savePct)
	descUnitPlain          string // fmt(modelName, provider, reqStr, unitText)
	descFallback           string // fmt(modelName, provider)
	h1Fmt                  string // fmt(modelName)
	pricingSummaryHeading  string
	modelIDLabel           string
	providerLabel          string
	billingUnitLabel       string
	billingUnitToken       string
	billingUnitImage       string
	billingUnitVideo       string
	billingUnitRequest     string
	unitSpecImage          string
	unitTextImage          string
	unitSpecVideo          string
	unitTextVideo          string
	unitSpecRequest        string
	unitTextRequest        string
	per1MTokens            string
	officialLabel          string
	inputPriceLabel        string
	outputPriceLabel       string
	cacheReadPriceLabel    string
	savingsLabel           string
	saveVsOfficialFmt      string // fmt(savePct)
	groupAvailabilityLabel string
	groupCountFmt          string // fmt(count)
	groupOffersHeading     string
	thGroup                string
	thRate                 string
	thInput1M              string
	thOutput1M             string
	thCacheRead1M          string
	standardGroupName      string
	quickUsageHeading      string
	claudeCodeHintFmt      string // fmt(origin)
	updatedNote            string
	navAriaLabel           string
	navAllModels           string
	navQuickstart          string
	navGetAPIKey           string
	navHomeFmt             string // fmt(siteName)
}

var seoModelCopies = map[string]seoModelCopy{
	"en": {
		titleWithSavings:       "%s API Pricing — Save %d%% vs Official",
		titlePlain:             "%s API Pricing",
		descTokenWithOfficial:  "Compare %s (%s) API pricing: $%s/1M input and $%s/1M output tokens (Save %d%% vs official $%s/$%s). Unified OpenAI & Anthropic compatible gateway with Zero Data Retention.",
		descTokenWithSavings:   "Compare %s (%s) API pricing: $%s/1M input and $%s/1M output tokens (Save %d%% vs official). Unified OpenAI & Anthropic compatible gateway with Zero Data Retention.",
		descTokenPlain:         "Compare %s (%s) API pricing: $%s/1M input and $%s/1M output tokens. Unified OpenAI & Anthropic compatible gateway with Zero Data Retention.",
		descUnitWithSavings:    "Access %s (%s) API from $%s per %s (Save %d%% vs official). Unified AI API gateway with transparent pricing and Zero Data Retention.",
		descUnitPlain:          "Access %s (%s) API from $%s per %s via a unified AI API gateway with transparent pricing and Zero Data Retention.",
		descFallback:           "Access %s (%s) via a unified OpenAI & Anthropic compatible AI API gateway with transparent pricing, high reliability, and Zero Data Retention.",
		h1Fmt:                  "%s API Pricing & Gateway",
		pricingSummaryHeading:  "Pricing Summary",
		modelIDLabel:           "Model ID",
		providerLabel:          "Provider",
		billingUnitLabel:       "Billing Unit",
		billingUnitToken:       "Per 1M tokens",
		billingUnitImage:       "Per image",
		billingUnitVideo:       "Per second",
		billingUnitRequest:     "Per request",
		unitSpecImage:          "Per image",
		unitTextImage:          "image",
		unitSpecVideo:          "Per second",
		unitTextVideo:          "second",
		unitSpecRequest:        "Per request",
		unitTextRequest:        "request",
		per1MTokens:            "1M tokens",
		officialLabel:          "Official",
		inputPriceLabel:        "Input Price",
		outputPriceLabel:       "Output Price",
		cacheReadPriceLabel:    "Cache Read Price",
		savingsLabel:           "Savings",
		saveVsOfficialFmt:      "Save %d%% vs Official",
		groupAvailabilityLabel: "Group Availability",
		groupCountFmt:          "%d public group(s)",
		groupOffersHeading:     "Available Group Offers",
		thGroup:                "Group",
		thRate:                 "Rate",
		thInput1M:              "Input / 1M",
		thOutput1M:             "Output / 1M",
		thCacheRead1M:          "Cache Read / 1M",
		standardGroupName:      "Standard",
		quickUsageHeading:      "Quick Usage (cURL & Claude Code)",
		claudeCodeHintFmt:      "For Claude Code, set ANTHROPIC_BASE_URL=%s and ANTHROPIC_API_KEY=$API_KEY.",
		updatedNote:            "Pricing reflects live public group rates and updates automatically when channel multipliers or official prices change. Sign in to view any additional member or exclusive group offers.",
		navAriaLabel:           "Model navigation",
		navAllModels:           "All AI Models & Pricing",
		navQuickstart:          "Quickstart Guide",
		navGetAPIKey:           "Get API Key",
		navHomeFmt:             "%s Home",
	},
	"zh": {
		titleWithSavings:       "%s API 价格 — 较官方立省 %d%%",
		titlePlain:             "%s API 价格与接入",
		descTokenWithOfficial:  "查看 %s（%s）API 实时定价：输入 $%s/百万 Token，输出 $%s/百万 Token（较官方 $%s/$%s 立省 %d%%）。统一 OpenAI 与 Anthropic 兼容网关，支持零数据留存。",
		descTokenWithSavings:   "查看 %s（%s）API 实时定价：输入 $%s/百万 Token，输出 $%s/百万 Token（较官方立省 %d%%）。统一 OpenAI 与 Anthropic 兼容网关，支持零数据留存。",
		descTokenPlain:         "查看 %s（%s）API 实时定价：输入 $%s/百万 Token，输出 $%s/百万 Token。统一 OpenAI 与 Anthropic 兼容网关，支持零数据留存。",
		descUnitWithSavings:    "通过统一 AI API 网关调用 %s（%s），低至 $%s / %s（较官方立省 %d%%），计费透明且坚持零数据留存。",
		descUnitPlain:          "通过统一 AI API 网关调用 %s（%s），低至 $%s / %s，计费透明且坚持零数据留存。",
		descFallback:           "通过统一 OpenAI 与 Anthropic 兼容 AI API 网关调用 %s（%s），提供透明定价、高可用路由与零数据留存。",
		h1Fmt:                  "%s API 价格与统一网关接入",
		pricingSummaryHeading:  "价格概览",
		modelIDLabel:           "模型 ID",
		providerLabel:          "提供商",
		billingUnitLabel:       "计费方式",
		billingUnitToken:       "按百万 Token 计费",
		billingUnitImage:       "按张计费",
		billingUnitVideo:       "按秒计费",
		billingUnitRequest:     "按次计费",
		unitSpecImage:          "单张价格",
		unitTextImage:          "张",
		unitSpecVideo:          "每秒价格",
		unitTextVideo:          "秒",
		unitSpecRequest:        "单次价格",
		unitTextRequest:        "次",
		per1MTokens:            "百万 Token",
		officialLabel:          "官方",
		inputPriceLabel:        "输入价格",
		outputPriceLabel:       "输出价格",
		cacheReadPriceLabel:    "缓存读取价格",
		savingsLabel:           "节省比例",
		saveVsOfficialFmt:      "较官方立省 %d%%",
		groupAvailabilityLabel: "可用分组",
		groupCountFmt:          "%d 个公开分组可用",
		groupOffersHeading:     "可用分组报价",
		thGroup:                "分组",
		thRate:                 "倍率",
		thInput1M:              "输入 / 百万 Token",
		thOutput1M:             "输出 / 百万 Token",
		thCacheRead1M:          "缓存读取 / 百万 Token",
		standardGroupName:      "标准分组",
		quickUsageHeading:      "快速调用示例（cURL 与 Claude Code）",
		claudeCodeHintFmt:      "在 Claude Code 中使用：设置 ANTHROPIC_BASE_URL=%s 与 ANTHROPIC_API_KEY=$API_KEY。",
		updatedNote:            "以上价格基于当前公开分组实时倍率计算，渠道倍率或官方定价调整时将自动更新。登录后可查看账号所属专属分组及更多可用模型报价。",
		navAriaLabel:           "模型导航",
		navAllModels:           "全部 AI 模型与价格",
		navQuickstart:          "快速开始指南",
		navGetAPIKey:           "获取 API 密钥",
		navHomeFmt:             "%s 首页",
	},
	"zh-TW": {
		titleWithSavings:       "%s API 價格 — 較官方現省 %d%%",
		titlePlain:             "%s API 價格與串接",
		descTokenWithOfficial:  "查看 %s（%s）API 即時定價：輸入 $%s/百萬 Token，輸出 $%s/百萬 Token（較官方 $%s/$%s 現省 %d%%）。統一 OpenAI 與 Anthropic 相容閘道，支援零資料留存。",
		descTokenWithSavings:   "查看 %s（%s）API 即時定價：輸入 $%s/百萬 Token，輸出 $%s/百萬 Token（較官方現省 %d%%）。統一 OpenAI 與 Anthropic 相容閘道，支援零資料留存。",
		descTokenPlain:         "查看 %s（%s）API 即時定價：輸入 $%s/百萬 Token，輸出 $%s/百萬 Token。統一 OpenAI 與 Anthropic 相容閘道，支援零資料留存。",
		descUnitWithSavings:    "透過統一 AI API 閘道呼叫 %s（%s），低至 $%s / %s（較官方現省 %d%%），計費透明且堅持零資料留存。",
		descUnitPlain:          "透過統一 AI API 閘道呼叫 %s（%s），低至 $%s / %s，計費透明且堅持零資料留存。",
		descFallback:           "透過統一 OpenAI 與 Anthropic 相容 AI API 閘道呼叫 %s（%s），提供透明定價、高可用路由與零資料留存。",
		h1Fmt:                  "%s API 價格與統一閘道串接",
		pricingSummaryHeading:  "價格概覽",
		modelIDLabel:           "模型 ID",
		providerLabel:          "供應商",
		billingUnitLabel:       "計費方式",
		billingUnitToken:       "按百萬 Token 計費",
		billingUnitImage:       "按張計費",
		billingUnitVideo:       "按秒計費",
		billingUnitRequest:     "按次計費",
		unitSpecImage:          "單張價格",
		unitTextImage:          "張",
		unitSpecVideo:          "每秒價格",
		unitTextVideo:          "秒",
		unitSpecRequest:        "單次價格",
		unitTextRequest:        "次",
		per1MTokens:            "百萬 Token",
		officialLabel:          "官方",
		inputPriceLabel:        "輸入價格",
		outputPriceLabel:       "輸出價格",
		cacheReadPriceLabel:    "快取讀取價格",
		savingsLabel:           "節省幅度",
		saveVsOfficialFmt:      "較官方現省 %d%%",
		groupAvailabilityLabel: "可用群組",
		groupCountFmt:          "%d 個公開群組可用",
		groupOffersHeading:     "可用群組報價",
		thGroup:                "群組",
		thRate:                 "倍率",
		thInput1M:              "輸入 / 百萬 Token",
		thOutput1M:             "輸出 / 百萬 Token",
		thCacheRead1M:          "快取讀取 / 百萬 Token",
		standardGroupName:      "標準群組",
		quickUsageHeading:      "快速呼叫範例（cURL 與 Claude Code）",
		claudeCodeHintFmt:      "在 Claude Code 中使用：設定 ANTHROPIC_BASE_URL=%s 與 ANTHROPIC_API_KEY=$API_KEY。",
		updatedNote:            "以上價格依目前公開群組即時倍率計算，渠道倍率或官方定價變更時會自動更新。登入後可查看帳戶所屬專屬群組與更多模型報價。",
		navAriaLabel:           "模型導覽",
		navAllModels:           "所有 AI 模型與價格",
		navQuickstart:          "快速開始指南",
		navGetAPIKey:           "取得 API 金鑰",
		navHomeFmt:             "%s 首頁",
	},
	"ja": {
		titleWithSavings:       "%s API 料金 — 公式比 %d%% 割引",
		titlePlain:             "%s API 料金・接続ガイド",
		descTokenWithOfficial:  "%s（%s）のAPI料金を比較：入力 $%s/100万トークン、出力 $%s/100万トークン（公式 $%s/$%s より %d%% お得）。OpenAI・Anthropic互換統合ゲートウェイ、ゼロデータ保持対応。",
		descTokenWithSavings:   "%s（%s）のAPI料金を比較：入力 $%s/100万トークン、出力 $%s/100万トークン（公式より %d%% お得）。OpenAI・Anthropic互換統合ゲートウェイ、ゼロデータ保持対応。",
		descTokenPlain:         "%s（%s）のAPI料金を比較：入力 $%s/100万トークン、出力 $%s/100万トークン。OpenAI・Anthropic互換統合ゲートウェイ、ゼロデータ保持対応。",
		descUnitWithSavings:    "統合AI APIゲートウェイ経由で %s（%s）を $%s/%s から利用可能（公式比 %d%% 割引）。透明な料金体系とゼロデータ保持。",
		descUnitPlain:          "統合AI APIゲートウェイ経由で %s（%s）を $%s/%s から利用可能。透明な料金体系とゼロデータ保持。",
		descFallback:           "OpenAI・Anthropic互換の統合AI APIゲートウェイから %s（%s）を利用可能。透明な料金、高可用性、ゼロデータ保持。",
		h1Fmt:                  "%s API 料金と統合ゲートウェイ",
		pricingSummaryHeading:  "料金概要",
		modelIDLabel:           "モデル ID",
		providerLabel:          "プロバイダー",
		billingUnitLabel:       "課金単位",
		billingUnitToken:       "100万トークン単位",
		billingUnitImage:       "画像1枚あたり",
		billingUnitVideo:       "1秒あたり",
		billingUnitRequest:     "リクエスト単位",
		unitSpecImage:          "画像単価",
		unitTextImage:          "枚",
		unitSpecVideo:          "秒単価",
		unitTextVideo:          "秒",
		unitSpecRequest:        "リクエスト単価",
		unitTextRequest:        "回",
		per1MTokens:            "100万トークン",
		officialLabel:          "公式",
		inputPriceLabel:        "入力料金",
		outputPriceLabel:       "出力料金",
		cacheReadPriceLabel:    "キャッシュ読取料金",
		savingsLabel:           "割引率",
		saveVsOfficialFmt:      "公式比 %d%% 割引",
		groupAvailabilityLabel: "利用可能グループ",
		groupCountFmt:          "%d 件の公開グループで利用可能",
		groupOffersHeading:     "利用可能なグループ料金",
		thGroup:                "グループ",
		thRate:                 "倍率",
		thInput1M:              "入力 / 100万",
		thOutput1M:             "出力 / 100万",
		thCacheRead1M:          "キャッシュ / 100万",
		standardGroupName:      "標準",
		quickUsageHeading:      "クイック利用例（cURL・Claude Code）",
		claudeCodeHintFmt:      "Claude Code では ANTHROPIC_BASE_URL=%s と ANTHROPIC_API_KEY=$API_KEY を設定してください。",
		updatedNote:            "記載の料金は公開グループのリアルタイム倍率に基づいて自動更新されます。ログインすると会員・専用グループの追加モデルや料金も確認できます。",
		navAriaLabel:           "モデルナビゲーション",
		navAllModels:           "全AIモデルと料金一覧",
		navQuickstart:          "クイックスタートガイド",
		navGetAPIKey:           "APIキーを取得",
		navHomeFmt:             "%s ホーム",
	},
	"ko": {
		titleWithSavings:       "%s API 요금 — 공식 대비 %d%% 절약",
		titlePlain:             "%s API 요금 및 연동",
		descTokenWithOfficial:  "%s(%s) API 요금 비교: 입력 $%s/100만 토큰, 출력 $%s/100만 토큰(공식 $%s/$%s 대비 %d%% 절약). OpenAI·Anthropic 호환 통합 게이트웨이 및 제로 데이터 보존.",
		descTokenWithSavings:   "%s(%s) API 요금 비교: 입력 $%s/100만 토큰, 출력 $%s/100만 토큰(공식 대비 %d%% 절약). OpenAI·Anthropic 호환 통합 게이트웨이 및 제로 데이터 보존.",
		descTokenPlain:         "%s(%s) API 요금 비교: 입력 $%s/100만 토큰, 출력 $%s/100만 토큰. OpenAI·Anthropic 호환 통합 게이트웨이 및 제로 데이터 보존.",
		descUnitWithSavings:    "통합 AI API 게이트웨이에서 %s(%s)를 %s당 $%s부터 이용하세요(공식 대비 %d%% 절약). 투명한 요금제와 제로 데이터 보존.",
		descUnitPlain:          "통합 AI API 게이트웨이에서 %s(%s)를 %s당 $%s부터 이용하세요. 투명한 요금제와 제로 데이터 보존.",
		descFallback:           "OpenAI·Anthropic 호환 통합 AI API 게이트웨이에서 %s(%s)를 투명한 요금과 제로 데이터 보존으로 이용하세요.",
		h1Fmt:                  "%s API 요금 및 통합 게이트웨이",
		pricingSummaryHeading:  "요금 요약",
		modelIDLabel:           "모델 ID",
		providerLabel:          "제공업체",
		billingUnitLabel:       "과금 단위",
		billingUnitToken:       "100만 토큰당 과금",
		billingUnitImage:       "이미지당 과금",
		billingUnitVideo:       "초당 과금",
		billingUnitRequest:     "요청당 과금",
		unitSpecImage:          "이미지당 요금",
		unitTextImage:          "이미지",
		unitSpecVideo:          "초당 요금",
		unitTextVideo:          "초",
		unitSpecRequest:        "요청당 요금",
		unitTextRequest:        "요청",
		per1MTokens:            "100만 토큰",
		officialLabel:          "공식",
		inputPriceLabel:        "입력 요금",
		outputPriceLabel:       "출력 요금",
		cacheReadPriceLabel:    "캐시 읽기 요금",
		savingsLabel:           "절감률",
		saveVsOfficialFmt:      "공식 대비 %d%% 절약",
		groupAvailabilityLabel: "이용 가능 그룹",
		groupCountFmt:          "공개 그룹 %d개 이용 가능",
		groupOffersHeading:     "이용 가능한 그룹 요금",
		thGroup:                "그룹",
		thRate:                 "배율",
		thInput1M:              "입력 / 100만",
		thOutput1M:             "출력 / 100만",
		thCacheRead1M:          "캐시 / 100만",
		standardGroupName:      "표준",
		quickUsageHeading:      "빠른 사용 예제 (cURL & Claude Code)",
		claudeCodeHintFmt:      "Claude Code에서는 ANTHROPIC_BASE_URL=%s 및 ANTHROPIC_API_KEY=$API_KEY를 설정하세요.",
		updatedNote:            "요금은 공개 그룹의 실시간 배율을 기준으로 자동 업데이트됩니다. 로그인하면 멤버 전용 및 추가 그룹 요금도 확인할 수 있습니다.",
		navAriaLabel:           "모델 탐색",
		navAllModels:           "전체 AI 모델 및 요금",
		navQuickstart:          "빠른 시작 가이드",
		navGetAPIKey:           "API 키 발급",
		navHomeFmt:             "%s 홈",
	},
	"es": {
		titleWithSavings:       "Precios de API de %s — Ahorra %d%% frente a oficial",
		titlePlain:             "Precios de API de %s",
		descTokenWithOfficial:  "Compara precios de la API de %s (%s): $%s/1M tokens de entrada y $%s/1M de salida (Ahorra %d%% vs oficial $%s/$%s). Pasarela compatible con OpenAI y Anthropic con Cero Retención de Datos.",
		descTokenWithSavings:   "Compara precios de la API de %s (%s): $%s/1M tokens de entrada y $%s/1M de salida (Ahorra %d%% vs oficial). Pasarela compatible con OpenAI y Anthropic con Cero Retención de Datos.",
		descTokenPlain:         "Compara precios de la API de %s (%s): $%s/1M tokens de entrada y $%s/1M de salida. Pasarela compatible con OpenAI y Anthropic con Cero Retención de Datos.",
		descUnitWithSavings:    "Accede a la API de %s (%s) desde $%s por %s (Ahorra %d%% vs oficial). Pasarela API de IA unificada con precios transparentes y Cero Retención de Datos.",
		descUnitPlain:          "Accede a la API de %s (%s) desde $%s por %s mediante una pasarela API de IA unificada con precios transparentes y Cero Retención de Datos.",
		descFallback:           "Accede a %s (%s) a través de una pasarela API compatible con OpenAI y Anthropic con precios transparentes, alta fiabilidad y Cero Retención de Datos.",
		h1Fmt:                  "Precios de API y Pasarela para %s",
		pricingSummaryHeading:  "Resumen de precios",
		modelIDLabel:           "ID del modelo",
		providerLabel:          "Proveedor",
		billingUnitLabel:       "Unidad de facturación",
		billingUnitToken:       "Por 1M de tokens",
		billingUnitImage:       "Por imagen",
		billingUnitVideo:       "Por segundo",
		billingUnitRequest:     "Por solicitud",
		unitSpecImage:          "Por imagen",
		unitTextImage:          "imagen",
		unitSpecVideo:          "Por segundo",
		unitTextVideo:          "segundo",
		unitSpecRequest:        "Por solicitud",
		unitTextRequest:        "solicitud",
		per1MTokens:            "1M tokens",
		officialLabel:          "Oficial",
		inputPriceLabel:        "Precio de entrada",
		outputPriceLabel:       "Precio de salida",
		cacheReadPriceLabel:    "Lectura de caché",
		savingsLabel:           "Ahorro",
		saveVsOfficialFmt:      "Ahorra %d%% vs oficial",
		groupAvailabilityLabel: "Disponibilidad por grupo",
		groupCountFmt:          "%d grupo(s) público(s)",
		groupOffersHeading:     "Tarifas por grupo disponible",
		thGroup:                "Grupo",
		thRate:                 "Multiplicador",
		thInput1M:              "Entrada / 1M",
		thOutput1M:             "Salida / 1M",
		thCacheRead1M:          "Caché / 1M",
		standardGroupName:      "Estándar",
		quickUsageHeading:      "Uso rápido (cURL y Claude Code)",
		claudeCodeHintFmt:      "Para Claude Code, configura ANTHROPIC_BASE_URL=%s y ANTHROPIC_API_KEY=$API_KEY.",
		updatedNote:            "Los precios reflejan tarifas públicas en vivo y se actualizan automáticamente cuando cambian los multiplicadores o precios oficiales. Inicia sesión para ver grupos exclusivos adicionales.",
		navAriaLabel:           "Navegación del modelo",
		navAllModels:           "Todos los modelos y precios de IA",
		navQuickstart:          "Guía de inicio rápido",
		navGetAPIKey:           "Obtener clave API",
		navHomeFmt:             "Inicio de %s",
	},
	"fr": {
		titleWithSavings:       "Tarifs API %s — Économisez %d%% vs officiel",
		titlePlain:             "Tarifs API %s",
		descTokenWithOfficial:  "Comparez les tarifs API de %s (%s) : $%s/1M jetons en entrée et $%s/1M en sortie (Économisez %d%% vs officiel $%s/$%s). Passerelle compatible OpenAI & Anthropic avec Zéro Rétention de Données.",
		descTokenWithSavings:   "Comparez les tarifs API de %s (%s) : $%s/1M jetons en entrée et $%s/1M en sortie (Économisez %d%% vs officiel). Passerelle compatible OpenAI & Anthropic avec Zéro Rétention de Données.",
		descTokenPlain:         "Comparez les tarifs API de %s (%s) : $%s/1M jetons en entrée et $%s/1M en sortie. Passerelle compatible OpenAI & Anthropic avec Zéro Rétention de Données.",
		descUnitWithSavings:    "Accédez à l’API %s (%s) dès $%s par %s (Économisez %d%% vs officiel). Passerelle API IA unifiée avec tarifs transparents et Zéro Rétention de Données.",
		descUnitPlain:          "Accédez à l’API %s (%s) dès $%s par %s via une passerelle API IA unifiée avec tarifs transparents et Zéro Rétention de Données.",
		descFallback:           "Accédez à %s (%s) via une passerelle API IA compatible OpenAI et Anthropic avec tarification transparente, haute fiabilité et Zéro Rétention de Données.",
		h1Fmt:                  "Tarifs API et Passerelle %s",
		pricingSummaryHeading:  "Résumé des tarifs",
		modelIDLabel:           "ID du modèle",
		providerLabel:          "Fournisseur",
		billingUnitLabel:       "Unité de facturation",
		billingUnitToken:       "Par 1M de jetons",
		billingUnitImage:       "Par image",
		billingUnitVideo:       "Par seconde",
		billingUnitRequest:     "Par requête",
		unitSpecImage:          "Par image",
		unitTextImage:          "image",
		unitSpecVideo:          "Par seconde",
		unitTextVideo:          "seconde",
		unitSpecRequest:        "Par requête",
		unitTextRequest:        "requête",
		per1MTokens:            "1M jetons",
		officialLabel:          "Officiel",
		inputPriceLabel:        "Tarif d’entrée",
		outputPriceLabel:       "Tarif de sortie",
		cacheReadPriceLabel:    "Lecture du cache",
		savingsLabel:           "Économies",
		saveVsOfficialFmt:      "Économisez %d%% vs officiel",
		groupAvailabilityLabel: "Disponibilité des groupes",
		groupCountFmt:          "%d groupe(s) public(s)",
		groupOffersHeading:     "Offres par groupe disponible",
		thGroup:                "Groupe",
		thRate:                 "Taux",
		thInput1M:              "Entrée / 1M",
		thOutput1M:             "Sortie / 1M",
		thCacheRead1M:          "Cache / 1M",
		standardGroupName:      "Standard",
		quickUsageHeading:      "Démarrage rapide (cURL & Claude Code)",
		claudeCodeHintFmt:      "Pour Claude Code, définissez ANTHROPIC_BASE_URL=%s et ANTHROPIC_API_KEY=$API_KEY.",
		updatedNote:            "Les tarifs reflètent les groupes publics en direct et se mettent à jour automatiquement lors de tout changement officiel. Connectez-vous pour consulter les groupes membres ou exclusifs.",
		navAriaLabel:           "Navigation du modèle",
		navAllModels:           "Tous les modèles IA et tarifs",
		navQuickstart:          "Guide de démarrage rapide",
		navGetAPIKey:           "Obtenir une clé API",
		navHomeFmt:             "Accueil %s",
	},
	"de": {
		titleWithSavings:       "%s API-Preise — %d%% günstiger als offiziell",
		titlePlain:             "%s API-Preise",
		descTokenWithOfficial:  "Vergleichen Sie %s (%s) API-Preise: $%s/1 Mio. Input- und $%s/1 Mio. Output-Tokens (%d%% Ersparnis ggü. offiziell $%s/$%s). OpenAI- & Anthropic-kompatibles Gateway mit Zero Data Retention.",
		descTokenWithSavings:   "Vergleichen Sie %s (%s) API-Preise: $%s/1 Mio. Input- und $%s/1 Mio. Output-Tokens (%d%% Ersparnis ggü. offiziell). OpenAI- & Anthropic-kompatibles Gateway mit Zero Data Retention.",
		descTokenPlain:         "Vergleichen Sie %s (%s) API-Preise: $%s/1 Mio. Input- und $%s/1 Mio. Output-Tokens. OpenAI- & Anthropic-kompatibles Gateway mit Zero Data Retention.",
		descUnitWithSavings:    "Nutzen Sie die %s (%s) API ab $%s pro %s (%d%% günstiger als offiziell). Einheitliches KI-API-Gateway mit transparenten Preisen und Zero Data Retention.",
		descUnitPlain:          "Nutzen Sie die %s (%s) API ab $%s pro %s über ein einheitliches KI-API-Gateway mit transparenten Preisen und Zero Data Retention.",
		descFallback:           "Nutzen Sie %s (%s) über ein einheitliches OpenAI- & Anthropic-kompatibles KI-API-Gateway mit transparenten Preisen und Zero Data Retention.",
		h1Fmt:                  "%s API-Preise & Gateway",
		pricingSummaryHeading:  "Preisübersicht",
		modelIDLabel:           "Modell-ID",
		providerLabel:          "Anbieter",
		billingUnitLabel:       "Abrechnungseinheit",
		billingUnitToken:       "Pro 1 Mio. Tokens",
		billingUnitImage:       "Pro Bild",
		billingUnitVideo:       "Pro Sekunde",
		billingUnitRequest:     "Pro Anfrage",
		unitSpecImage:          "Pro Bild",
		unitTextImage:          "Bild",
		unitSpecVideo:          "Pro Sekunde",
		unitTextVideo:          "Sekunde",
		unitSpecRequest:        "Pro Anfrage",
		unitTextRequest:        "Anfrage",
		per1MTokens:            "1 Mio. Tokens",
		officialLabel:          "Offiziell",
		inputPriceLabel:        "Input-Preis",
		outputPriceLabel:       "Output-Preis",
		cacheReadPriceLabel:    "Cache-Lesepreis",
		savingsLabel:           "Ersparnis",
		saveVsOfficialFmt:      "%d%% günstiger als offiziell",
		groupAvailabilityLabel: "Gruppenverfügbarkeit",
		groupCountFmt:          "%d öffentliche Gruppe(n)",
		groupOffersHeading:     "Verfügbare Gruppenangebote",
		thGroup:                "Gruppe",
		thRate:                 "Faktor",
		thInput1M:              "Input / 1M",
		thOutput1M:             "Output / 1M",
		thCacheRead1M:          "Cache / 1M",
		standardGroupName:      "Standard",
		quickUsageHeading:      "Schnellstart (cURL & Claude Code)",
		claudeCodeHintFmt:      "Für Claude Code setzen Sie ANTHROPIC_BASE_URL=%s und ANTHROPIC_API_KEY=$API_KEY.",
		updatedNote:            "Die Preise entsprechen den aktuellen öffentlichen Gruppentarifen und werden bei Preisänderungen automatisch aktualisiert. Melden Sie sich an, um exklusive Gruppenangebote anzuzeigen.",
		navAriaLabel:           "Modellnavigation",
		navAllModels:           "Alle KI-Modelle & Preise",
		navQuickstart:          "Schnellstart-Anleitung",
		navGetAPIKey:           "API-Schlüssel erhalten",
		navHomeFmt:             "%s Startseite",
	},
	"pt-BR": {
		titleWithSavings:       "Preços da API %s — Economize %d%% vs oficial",
		titlePlain:             "Preços da API %s",
		descTokenWithOfficial:  "Compare os preços da API %s (%s): $%s/1M tokens de entrada e $%s/1M de saída (Economize %d%% vs oficial $%s/$%s). Gateway compatível com OpenAI e Anthropic com Zero Retenção de Dados.",
		descTokenWithSavings:   "Compare os preços da API %s (%s): $%s/1M tokens de entrada e $%s/1M de saída (Economize %d%% vs oficial). Gateway compatível com OpenAI e Anthropic com Zero Retenção de Dados.",
		descTokenPlain:         "Compare os preços da API %s (%s): $%s/1M tokens de entrada e $%s/1M de saída. Gateway compatível com OpenAI e Anthropic com Zero Retenção de Dados.",
		descUnitWithSavings:    "Acesse a API %s (%s) a partir de $%s por %s (Economize %d%% vs oficial). Gateway unificado de API de IA com preços transparentes e Zero Retenção de Dados.",
		descUnitPlain:          "Acesse a API %s (%s) a partir de $%s por %s via gateway unificado de API de IA com preços transparentes e Zero Retenção de Dados.",
		descFallback:           "Acesse %s (%s) por um gateway unificado de API de IA compatível com OpenAI e Anthropic com preços transparentes e Zero Retenção de Dados.",
		h1Fmt:                  "Preços da API e Gateway %s",
		pricingSummaryHeading:  "Resumo de preços",
		modelIDLabel:           "ID do modelo",
		providerLabel:          "Provedor",
		billingUnitLabel:       "Unidade de cobrança",
		billingUnitToken:       "Por 1M de tokens",
		billingUnitImage:       "Por imagem",
		billingUnitVideo:       "Por segundo",
		billingUnitRequest:     "Por requisição",
		unitSpecImage:          "Por imagem",
		unitTextImage:          "imagem",
		unitSpecVideo:          "Por segundo",
		unitTextVideo:          "segundo",
		unitSpecRequest:        "Por requisição",
		unitTextRequest:        "requisição",
		per1MTokens:            "1M tokens",
		officialLabel:          "Oficial",
		inputPriceLabel:        "Preço de entrada",
		outputPriceLabel:       "Preço de saída",
		cacheReadPriceLabel:    "Leitura de cache",
		savingsLabel:           "Economia",
		saveVsOfficialFmt:      "Economize %d%% vs oficial",
		groupAvailabilityLabel: "Disponibilidade por grupo",
		groupCountFmt:          "%d grupo(s) público(s)",
		groupOffersHeading:     "Ofertas por grupo disponível",
		thGroup:                "Grupo",
		thRate:                 "Multiplicador",
		thInput1M:              "Entrada / 1M",
		thOutput1M:             "Saída / 1M",
		thCacheRead1M:          "Cache / 1M",
		standardGroupName:      "Padrão",
		quickUsageHeading:      "Uso rápido (cURL e Claude Code)",
		claudeCodeHintFmt:      "No Claude Code, defina ANTHROPIC_BASE_URL=%s e ANTHROPIC_API_KEY=$API_KEY.",
		updatedNote:            "Os preços refletem as taxas públicas em tempo real e são atualizados automaticamente quando os multiplicadores ou preços oficiais mudam. Faça login para ver grupos exclusivos adicionais.",
		navAriaLabel:           "Navegação do modelo",
		navAllModels:           "Todos os modelos e preços de IA",
		navQuickstart:          "Guia de início rápido",
		navGetAPIKey:           "Obter chave de API",
		navHomeFmt:             "Início do %s",
	},
}

func seoModelLocaleCopy(langCode string) seoModelCopy {
	if c, ok := seoModelCopies[langCode]; ok {
		return c
	}
	return seoModelCopies["en"]
}

func seoLocalizedUnitLabel(billingMode string, c seoModelCopy) (specName, unitText string) {
	switch billingMode {
	case string(service.BillingModeImage):
		return c.unitSpecImage, c.unitTextImage
	case string(service.BillingModeVideo):
		return c.unitSpecVideo, c.unitTextVideo
	default:
		return c.unitSpecRequest, c.unitTextRequest
	}
}

func seoLocalizedBillingUnit(billingMode string, c seoModelCopy) string {
	switch billingMode {
	case string(service.BillingModeImage):
		return c.billingUnitImage
	case string(service.BillingModeVideo):
		return c.billingUnitVideo
	case string(service.BillingModePerRequest):
		return c.billingUnitRequest
	default:
		return c.billingUnitToken
	}
}

func seoCatalogMissingFlagshipFamilies(models []PublicModelCatalogEntry) []string {
	var hasClaude, hasGPT, hasGemini bool
	for _, m := range models {
		name := strings.ToLower(m.Name)
		platform := strings.ToLower(m.Platform)
		if platform == "anthropic" || strings.Contains(name, "claude") {
			hasClaude = true
		}
		if platform == "openai" || strings.Contains(name, "gpt") {
			hasGPT = true
		}
		if platform == "gemini" || strings.Contains(name, "gemini") {
			hasGemini = true
		}
	}
	var missing []string
	if !hasClaude {
		missing = append(missing, "Claude")
	}
	if !hasGPT {
		missing = append(missing, "GPT")
	}
	if !hasGemini {
		missing = append(missing, "Gemini")
	}
	return missing
}

// seoCatalogScopeNote produces a truthful scope note clarifying that the anonymous public catalog
// only shows publicly visible non-exclusive groups and that additional flagship models (such as
// Claude, GPT, and Gemini) may require signing in or assigned member groups.
func seoCatalogScopeNote(models []PublicModelCatalogEntry, langCode string) string {
	missing := seoCatalogMissingFlagshipFamilies(models)
	if langCode == "zh" {
		if len(missing) > 0 {
			return fmt.Sprintf("说明：以上公开目录仅展示无需登录即可查看的非专属分组模型。更多旗舰模型（如 %s）可能需要登录后通过所属会员或专属分组查看实时价格与权限。", strings.Join(missing, "、"))
		}
		return "说明：以上公开目录仅展示公开可见的非专属分组模型，登录后可查看账号所属专属分组及更多模型报价。"
	}
	if len(missing) > 0 {
		return fmt.Sprintf("Note: The anonymous public catalog shows models from publicly visible non-exclusive groups. Additional flagship models (such as %s) may require signing in or assigned member groups if not currently listed above.", strings.Join(missing, ", "))
	}
	return "Note: This public catalog lists models from publicly visible non-exclusive groups; additional flagship models or exclusive group rates may require signing in with an assigned member group."
}

func seoModelPageCopy(m PublicModelCatalogEntry, lang seoLanguage) (title, description string) {
	c := seoModelLocaleCopy(lang.code)
	savePct := seoModelSavingsPercent(m)
	if savePct > 0 {
		title = fmt.Sprintf(c.titleWithSavings, m.Name, savePct)
	} else {
		title = fmt.Sprintf(c.titlePlain, m.Name)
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
				if lang.code == "zh" || lang.code == "zh-TW" || lang.code == "ja" || lang.code == "ko" {
					description = fmt.Sprintf(c.descTokenWithOfficial, m.Name, provider, inStr, outStr, baseIn, baseOut, savePct)
				} else {
					description = fmt.Sprintf(c.descTokenWithOfficial, m.Name, provider, inStr, outStr, savePct, baseIn, baseOut)
				}
			} else {
				description = fmt.Sprintf(c.descTokenWithSavings, m.Name, provider, inStr, outStr, savePct)
			}
		} else {
			description = fmt.Sprintf(c.descTokenPlain, m.Name, provider, inStr, outStr)
		}
	case reqStr != "":
		_, unitText := seoLocalizedUnitLabel(m.BillingMode, c)
		if savePct > 0 {
			if lang.code == "ko" {
				description = fmt.Sprintf(c.descUnitWithSavings, m.Name, provider, unitText, reqStr, savePct)
			} else {
				description = fmt.Sprintf(c.descUnitWithSavings, m.Name, provider, reqStr, unitText, savePct)
			}
		} else {
			if lang.code == "ko" {
				description = fmt.Sprintf(c.descUnitPlain, m.Name, provider, unitText, reqStr)
			} else {
				description = fmt.Sprintf(c.descUnitPlain, m.Name, provider, reqStr, unitText)
			}
		}
	default:
		description = fmt.Sprintf(c.descFallback, m.Name, provider)
	}
	return title, description
}

func seoModelProductJSONLD(settings PublicSEOSettings, meta PageMetadata, m PublicModelCatalogEntry) map[string]any {
	productImage := ""
	if meta.OpenGraph != nil && strings.TrimSpace(meta.OpenGraph.Image) != "" {
		productImage = meta.OpenGraph.Image
	} else {
		productImage = seoImageURL(settings.FrontendURL, seoDefaultOGImage)
	}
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
	if productImage != "" {
		product["image"] = productImage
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
			"hasMerchantReturnPolicy": map[string]any{
				"@type":                "MerchantReturnPolicy",
				"applicableCountry":    "US",
				"returnPolicyCategory": "https://schema.org/MerchantReturnNotPermitted",
				"merchantReturnLink":   settings.FrontendURL + seoRefundPolicyPath,
			},
			"shippingDetails": map[string]any{
				"@type": "OfferShippingDetails",
				"shippingRate": map[string]any{
					"@type":    "MonetaryAmount",
					"value":    "0.00",
					"currency": "USD",
				},
				"shippingDestination": map[string]any{
					"@type":          "DefinedRegion",
					"addressCountry": "US",
				},
				"deliveryTime": map[string]any{
					"@type": "ShippingDeliveryTime",
					"handlingTime": map[string]any{
						"@type":    "QuantitativeValue",
						"minValue": 0,
						"maxValue": 0,
						"unitCode": "DAY",
					},
					"transitTime": map[string]any{
						"@type":    "QuantitativeValue",
						"minValue": 0,
						"maxValue": 0,
						"unitCode": "DAY",
					},
				},
			},
		}
		if len(specs) > 0 {
			offer["priceSpecification"] = specs
		}
		product["offers"] = offer
	}

	return product
}
