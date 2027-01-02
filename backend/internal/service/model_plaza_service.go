package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
)

// PlazaOfficialPricing 模型广场展示用的官方参考价（USD per token），与计费同源：
// LiteLLM → 内置兜底价卡 → 模型策略。字段为 nil 表示该项缺失（0 视为未配置）。
type PlazaOfficialPricing struct {
	InputPrice         *float64
	OutputPrice        *float64
	CacheWritePrice    *float64 // 5m 缓存写入（= LiteLLM cache_creation）
	CacheWrite1hPrice  *float64 // 1h 缓存写入，仅计费会区分 5m/1h 时给出
	CacheWrite12hPrice *float64 // OpenAI 12h cache-write price
	CacheReadPrice     *float64
	// PerRequestPrice 非 token 模型的同单位官方参考价（如 DeepSeek 工具端点官方单价）。
	PerRequestPrice *float64
	// Intervals 官方长上下文阶梯（多档时给出），不受分组开关影响。
	Intervals []PricingInterval
}

// PlazaModel 模型广场中单个模型条目：按实收口径合成的展示定价 + 官方参考价。
type PlazaModel struct {
	Name            string
	Platform        string
	Pricing         *ChannelModelPricing
	OfficialPricing *PlazaOfficialPricing
	// FirstListedAt 是首次加入渠道模型目录的时间；历史未知时为零值。
	FirstListedAt time.Time
	// LongContextBasis 多档时的计价基准（整单 / 仅超出部分），单档为空。
	LongContextBasis ContextPricingBasis
	// TimePricing 计费会生效的分时倍率时段；无分时为 nil。
	TimePricing *TimePricingSchedule
}

// PlazaGroup 模型广场中以分组为顶层的条目。
//
// 与 AvailableGroupRef 相比多了 Description 与 Models；Models 来自该分组关联渠道的
// 支持模型（普通分组按分组平台隔离，Composite 分组展开关联渠道已配置的
// 具体平台），与「可用渠道」页口径一致。
type PlazaGroup struct {
	ID                 int64
	Name               string
	Description        string
	I18n               GroupI18n
	DisplayTags        []string
	CustomDisplayTags  []GroupDisplayTag
	Platform           string
	SubscriptionType   string
	RateMultiplier     float64
	PeakRateEnabled    bool
	PeakStart          string
	PeakEnd            string
	PeakRateMultiplier float64
	IsExclusive        bool
	// 图片按次实付倍率：ImageRateIndependent 为 true 时，图片计费模型的实付
	// = 档位价 × ImageRateMultiplier，不乘分组/用户专属倍率（与计费口径一致）。
	ImageRateIndependent bool
	ImageRateMultiplier  float64
	// 视频独立倍率与图片独立倍率分别配置，开启时覆盖分组/用户专属倍率。
	VideoRateIndependent bool
	VideoRateMultiplier  float64
	// 工具独立倍率：开启时 DeepSeek 工具端点实付倍率取 ToolRateMultiplier，
	// 否则共享分组/用户有效倍率（不含高峰倍率）。
	ToolRateIndependent bool
	ToolRateMultiplier  float64
	// LongContextPricingEnabled 分组是否按上下文长度应用阶梯价；关闭时模型展示的是最低档。
	LongContextPricingEnabled bool
	Models                    []PlazaModel
}

// ModelPlazaService 聚合模型广场数据。
//
// 模型枚举来自渠道配置；token 模型的展示单价与阶梯由 BillingService 的阶梯表
// 查询给出（与扣费走同一条解析链与计费函数），图片/按次模型沿用渠道/分组档位价。
type ModelPlazaService struct {
	channelRepo    ChannelRepository
	groupRepo      GroupRepository
	pricingService *PricingService
	billingService *BillingService
	resolver       *ModelPricingResolver
}

// NewModelPlazaService 创建模型广场服务。
func NewModelPlazaService(
	channelRepo ChannelRepository,
	groupRepo GroupRepository,
	pricingService *PricingService,
	billingService *BillingService,
	resolver *ModelPricingResolver,
) *ModelPlazaService {
	return &ModelPlazaService{
		channelRepo:    channelRepo,
		groupRepo:      groupRepo,
		pricingService: pricingService,
		billingService: billingService,
		resolver:       resolver,
	}
}

// ListGroups 返回模型广场数据：每个活跃分组附带其可用模型与定价。
//
// 模型枚举口径与 ListAvailable 一致（Active 渠道、SupportedModels ∪ 全局定价回落、
// 平台隔离），仅把顶层从渠道换成分组：
//   - 渠道按 lower(name) 排序后遍历，保证同名模型去重结果确定；
//   - 同分组同名模型「先见者胜」，仅当已存条目无定价而新条目有定价时升级替换；
//   - token 模型的单价与阶梯按实收口径合成（见 ResolveContextPricingSchedule），
//     图片计费模型的档位价按实收口径合成（见 plazaImageDisplayPricing）；
//   - 每个模型附带官方参考价（查不到为 nil）；
//   - 只返回 Models 非空的分组；分组按 RateMultiplier 升序（同倍率按名称），
//     组内模型按名称排序。
//
// 可见性过滤（专属分组）不在此层做，由 handler 按登录态裁剪。
func (s *ModelPlazaService) ListGroups(ctx context.Context) ([]PlazaGroup, error) {
	return s.listGroups(ctx, false)
}

// ListAllActiveGroups 返回所有活跃分组（即使当前分组下尚无已定价模型，也以 models: [] 返回）。
// 供公开首页费用计算器（GET /api/v1/public/groups）使用，不依赖 model_plaza_enabled 开关。
// 可见性过滤（专属分组与受限公开分组）仍由 handler 按登录态裁剪。
func (s *ModelPlazaService) ListAllActiveGroups(ctx context.Context) ([]PlazaGroup, error) {
	return s.listGroups(ctx, true)
}

// CompositeRouteSummary carries the enabled composite routing rules needed
// to surface models exposed by a composite subscription group.
type CompositeRouteSummary struct {
	PublicModel    string
	MatchType      string
	TargetPlatform string
	UpstreamModel  string
}

// ListModelsForSubscriptionGroups resolves the concrete models and effective
// subscription deduction pricing for each requested active group ID.
//
// Unlike ListGroups (which only enumerates bound channels), subscription groups
// — especially composite subscription groups — may define models via:
//  1. Active channels bound to the group (same rules as Model Plaza);
//  2. Group-level ModelPricing overrides (concrete non-wildcard model names);
//  3. Enabled composite_model_routes (exact public models, or prefix expansion
//     from active channels when no explicit model with that prefix was added);
//  4. Concrete non-wildcard entries in an enabled group ModelAllowlist.
//
// When a group enables ModelAllowlist, all surfaced models are filtered by it.
func (s *ModelPlazaService) ListModelsForSubscriptionGroups(
	ctx context.Context,
	groupIDs []int64,
	routesByGroup map[int64][]CompositeRouteSummary,
) (map[int64][]PlazaModel, error) {
	out := make(map[int64][]PlazaModel, len(groupIDs))
	if s == nil || s.groupRepo == nil || len(groupIDs) == 0 {
		return out, nil
	}
	wanted := make(map[int64]bool, len(groupIDs))
	for _, id := range groupIDs {
		if id > 0 {
			wanted[id] = true
		}
	}
	if len(wanted) == 0 {
		return out, nil
	}

	var channels []Channel
	if s.channelRepo != nil {
		var err error
		channels, err = s.channelRepo.ListAll(ctx)
		if err != nil {
			return nil, fmt.Errorf("list channels: %w", err)
		}
	}
	groups, err := s.groupRepo.ListActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("list active groups: %w", err)
	}

	sort.SliceStable(channels, func(i, j int) bool {
		return strings.ToLower(channels[i].Name) < strings.ToLower(channels[j].Name)
	})

	groupEnt := make(map[int64]*Group, len(wanted))
	groupPlatforms := make(map[int64]string, len(groups))
	for i := range groups {
		g := &groups[i]
		if status := strings.TrimSpace(g.Status); status != "" && status != StatusActive {
			continue
		}
		groupPlatforms[g.ID] = g.Platform
		if wanted[g.ID] {
			groupEnt[g.ID] = g
			out[g.ID] = []PlazaModel{}
		}
	}
	if len(groupEnt) == 0 {
		return out, nil
	}

	type modelKey struct {
		platform  string
		nameLower string
	}
	type channelCatalogEntry struct {
		name          string
		platform      string
		pricing       *ChannelModelPricing
		firstListedAt time.Time
	}

	modelIdx := make(map[int64]map[modelKey]int, len(groupEnt))
	channelCatalogByPlatform := make(map[string][]channelCatalogEntry)
	channelCatalogSeen := make(map[modelKey]bool)

	upsertModel := func(gid int64, m PlazaModel) {
		g := groupEnt[gid]
		if g == nil || strings.TrimSpace(m.Name) == "" {
			return
		}
		if g.ModelAllowlistEnabled() && !g.ModelAllowlist.Allows(m.Name) {
			return
		}
		idx := modelIdx[gid]
		if idx == nil {
			idx = make(map[modelKey]int)
			modelIdx[gid] = idx
		}
		key := modelKey{platform: m.Platform, nameLower: strings.ToLower(m.Name)}
		if at, seen := idx[key]; seen {
			if out[gid][at].Pricing == nil && m.Pricing != nil {
				out[gid][at].Pricing = m.Pricing
			}
			if out[gid][at].FirstListedAt.IsZero() && !m.FirstListedAt.IsZero() {
				out[gid][at].FirstListedAt = m.FirstListedAt
			}
			return
		}
		idx[key] = len(out[gid])
		out[gid] = append(out[gid], m)
	}

	// Source 1: Bound active channels (+ global active-channel index for composite prefix routes).
	for i := range channels {
		ch := &channels[i]
		if ch.Status != StatusActive {
			continue
		}
		ch.normalizeBillingModelSource()
		supported := ch.SupportedModels()
		fillGlobalPricingFallback(s.pricingService, supported)

		for j := range supported {
			m := supported[j]
			firstListedAt := ch.ModelFirstListedAt[NormalizeModelListingKey(m.Platform, m.Name)]
			if isConcreteRequestPlatform(m.Platform) {
				catKey := modelKey{platform: m.Platform, nameLower: strings.ToLower(m.Name)}
				if !channelCatalogSeen[catKey] {
					channelCatalogSeen[catKey] = true
					channelCatalogByPlatform[m.Platform] = append(channelCatalogByPlatform[m.Platform], channelCatalogEntry{
						name:          m.Name,
						platform:      m.Platform,
						pricing:       m.Pricing,
						firstListedAt: firstListedAt,
					})
				}
			}
		}

		for _, gid := range ch.GroupIDs {
			g, ok := groupEnt[gid]
			if !ok {
				continue
			}
			for j := range supported {
				m := supported[j]
				if g.Platform == PlatformComposite {
					if !isConcreteRequestPlatform(m.Platform) {
						continue
					}
				} else if m.Platform != g.Platform {
					continue
				}
				if m.Platform == PlatformDeepseek && IsDeepSeekToolAlias(m.Name) {
					continue
				}
				if g.Platform == PlatformDeepseek && IsDeepSeekToolLabel(m.Name) && !g.IsDeepSeekToolEnabled(m.Name) {
					continue
				}
				firstListedAt := ch.ModelFirstListedAt[NormalizeModelListingKey(m.Platform, m.Name)]
				upsertModel(gid, PlazaModel{
					Name:          m.Name,
					Platform:      m.Platform,
					Pricing:       m.Pricing,
					FirstListedAt: firstListedAt,
				})
			}
		}
	}

	// Source 2: Group-level ModelPricing concrete model names.
	// Source 3: Enabled composite_model_routes (exact + fallback prefix expansion).
	// Source 4: Concrete non-wildcard entries from an enabled group ModelAllowlist.
	exactUpstreamAlias := make(map[int64]map[string]string)
	for gid, g := range groupEnt {
		routes := routesByGroup[gid]
		for i := range g.ModelPricing {
			entry := g.ModelPricing[i]
			for _, rawModel := range entry.Models {
				modelName := strings.TrimSpace(rawModel)
				if modelName == "" || strings.Contains(modelName, "*") {
					continue
				}
				platform := resolveSubscriptionModelPlatform(g, entry.Platform, modelName, routes)
				if g.Platform == PlatformDeepseek && IsDeepSeekToolLabel(modelName) && !g.IsDeepSeekToolEnabled(modelName) {
					continue
				}
				pricingCopy := entry
				upsertModel(gid, PlazaModel{
					Name:     modelName,
					Platform: platform,
					Pricing:  &pricingCopy,
				})
			}
		}

		if g.Platform == PlatformComposite {
			for _, route := range routes {
				publicModel := strings.TrimSpace(route.PublicModel)
				if publicModel == "" {
					continue
				}
				targetPlatform := strings.TrimSpace(route.TargetPlatform)
				matchType := strings.ToLower(strings.TrimSpace(route.MatchType))
				switch matchType {
				case "", CompositeRouteMatchExact:
					if strings.Contains(publicModel, "*") {
						continue
					}
					if targetPlatform == "" {
						targetPlatform = resolveSubscriptionModelPlatform(g, "", publicModel, nil)
					}
					if upstream := strings.TrimSpace(route.UpstreamModel); upstream != "" && !strings.EqualFold(upstream, publicModel) {
						if exactUpstreamAlias[gid] == nil {
							exactUpstreamAlias[gid] = make(map[string]string)
						}
						exactUpstreamAlias[gid][strings.ToLower(publicModel)] = upstream
					}
					upsertModel(gid, PlazaModel{
						Name:     publicModel,
						Platform: targetPlatform,
					})
					continue
				}
				if matchType == CompositeRouteMatchPrefix {
					prefix := strings.TrimSuffix(publicModel, "*")
					prefixLower := strings.ToLower(strings.TrimSpace(prefix))
					if prefixLower == "" {
						continue
					}
					alreadyCovered := false
					for _, existing := range out[gid] {
						if (targetPlatform == "" || existing.Platform == targetPlatform) &&
							strings.HasPrefix(strings.ToLower(existing.Name), prefixLower) {
							alreadyCovered = true
							break
						}
					}
					if alreadyCovered {
						continue
					}
					for _, entry := range channelCatalogByPlatform[targetPlatform] {
						if strings.HasPrefix(strings.ToLower(entry.name), prefixLower) {
							upsertModel(gid, PlazaModel{
								Name:          entry.name,
								Platform:      entry.platform,
								Pricing:       entry.pricing,
								FirstListedAt: entry.firstListedAt,
							})
						}
					}
				}
			}
		}

		if g.ModelAllowlistEnabled() {
			for _, rawModel := range g.ModelAllowlist.Models {
				modelName := strings.TrimSpace(rawModel)
				if modelName == "" || strings.Contains(modelName, "*") {
					continue
				}
				platform := resolveSubscriptionModelPlatform(g, "", modelName, routes)
				upsertModel(gid, PlazaModel{
					Name:     modelName,
					Platform: platform,
				})
			}
		}
	}

	pricingSnapshot := populateChannelCache(channels, groupPlatforms)
	officialMemo := make(map[string]*PlazaOfficialPricing)
	for gid, g := range groupEnt {
		models := out[gid]
		if len(models) == 0 {
			continue
		}
		sort.SliceStable(models, func(i, j int) bool {
			if models[i].Name != models[j].Name {
				return models[i].Name < models[j].Name
			}
			return models[i].Platform < models[j].Platform
		})
		aliases := exactUpstreamAlias[gid]
		for j := range models {
			if g != nil && g.Platform == PlatformDeepseek && IsDeepSeekToolLabel(models[j].Name) {
				models[j].Pricing = s.plazaDeepSeekToolDisplayPricing(pricingSnapshot, models[j].Name, g)
				models[j].OfficialPricing = deepSeekToolOfficialPricing(models[j].Name)
				continue
			}
			s.fillDisplayPricing(ctx, pricingSnapshot, &models[j], g)
			models[j].OfficialPricing = s.lookupOfficialPricing(ctx, models[j].Name, officialMemo)
			if upstream := aliases[strings.ToLower(models[j].Name)]; upstream != "" {
				if pricingNeedsFallback(models[j].Pricing) {
					aliasProbe := PlazaModel{Name: upstream, Platform: models[j].Platform}
					s.fillDisplayPricing(ctx, pricingSnapshot, &aliasProbe, g)
					if !pricingNeedsFallback(aliasProbe.Pricing) {
						models[j].Pricing = aliasProbe.Pricing
						models[j].LongContextBasis = aliasProbe.LongContextBasis
						models[j].TimePricing = aliasProbe.TimePricing
					}
				}
				if models[j].OfficialPricing == nil {
					models[j].OfficialPricing = s.lookupOfficialPricing(ctx, upstream, officialMemo)
				}
			}
		}
		out[gid] = models
	}

	return out, nil
}

func resolveSubscriptionModelPlatform(g *Group, entryPlatform, modelName string, routes []CompositeRouteSummary) string {
	if g != nil && g.Platform != PlatformComposite && isConcreteRequestPlatform(g.Platform) {
		return g.Platform
	}
	if p := strings.TrimSpace(entryPlatform); isConcreteRequestPlatform(p) {
		return p
	}
	modelLower := strings.ToLower(strings.TrimSpace(modelName))
	var bestPrefixPlatform string
	bestPrefixLen := -1
	for _, route := range routes {
		target := strings.TrimSpace(route.TargetPlatform)
		if !isConcreteRequestPlatform(target) {
			continue
		}
		pubLower := strings.ToLower(strings.TrimSpace(route.PublicModel))
		if pubLower == "" {
			continue
		}
		matchType := strings.ToLower(strings.TrimSpace(route.MatchType))
		switch matchType {
		case "", CompositeRouteMatchExact:
			if pubLower == modelLower {
				return target
			}
		case CompositeRouteMatchPrefix:
			prefix := strings.TrimSuffix(pubLower, "*")
			if prefix != "" && strings.HasPrefix(modelLower, prefix) && len(prefix) > bestPrefixLen {
				bestPrefixLen = len(prefix)
				bestPrefixPlatform = target
			}
		}
	}
	if bestPrefixPlatform != "" {
		return bestPrefixPlatform
	}
	if detected, ok := DetectModelPlatform(modelName); ok {
		return detected
	}
	if g != nil {
		return g.Platform
	}
	return ""
}

func (s *ModelPlazaService) listGroups(ctx context.Context, includeEmpty bool) ([]PlazaGroup, error) {
	if s == nil || s.groupRepo == nil {
		return []PlazaGroup{}, nil
	}
	var channels []Channel
	if s.channelRepo != nil {
		var err error
		channels, err = s.channelRepo.ListAll(ctx)
		if err != nil {
			return nil, fmt.Errorf("list channels: %w", err)
		}
	}
	groups, err := s.groupRepo.ListActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("list active groups: %w", err)
	}

	sort.SliceStable(channels, func(i, j int) bool {
		return strings.ToLower(channels[i].Name) < strings.ToLower(channels[j].Name)
	})

	byGroup := make(map[int64]*PlazaGroup, len(groups))
	groupEnt := make(map[int64]*Group, len(groups))
	groupPlatforms := make(map[int64]string, len(groups))
	order := make([]int64, 0, len(groups))
	for i := range groups {
		g := &groups[i]
		// 防御性校验：即使自定义或测试 repository 返回了非 active 分组也一律过滤。
		if status := strings.TrimSpace(g.Status); status != "" && status != StatusActive {
			continue
		}
		byGroup[g.ID] = &PlazaGroup{
			ID:                        g.ID,
			Name:                      g.Name,
			Description:               g.Description,
			I18n:                      g.I18n,
			DisplayTags:               g.DisplayTags,
			CustomDisplayTags:         g.CustomDisplayTags,
			Platform:                  g.Platform,
			SubscriptionType:          g.SubscriptionType,
			RateMultiplier:            g.RateMultiplier,
			PeakRateEnabled:           g.PeakRateEnabled,
			PeakStart:                 g.PeakStart,
			PeakEnd:                   g.PeakEnd,
			PeakRateMultiplier:        g.PeakRateMultiplier,
			IsExclusive:               g.IsExclusive,
			ImageRateIndependent:      g.ImageRateIndependent,
			ImageRateMultiplier:       g.ImageRateMultiplier,
			VideoRateIndependent:      g.VideoRateIndependent,
			VideoRateMultiplier:       g.VideoRateMultiplier,
			ToolRateIndependent:       g.ToolRateIndependent,
			ToolRateMultiplier:        g.ToolRateMultiplier,
			LongContextPricingEnabled: g.LongContextPricingEnabled,
			Models:                    []PlazaModel{},
		}
		groupEnt[g.ID] = g
		groupPlatforms[g.ID] = g.Platform
		order = append(order, g.ID)
	}

	type modelKey struct {
		platform string
		name     string
	}
	// modelIdx[groupID][platform+modelName] = index into byGroup[groupID].Models
	modelIdx := make(map[int64]map[modelKey]int, len(groups))
	boundActiveChannel := make(map[int64]bool, len(groups))
	for i := range channels {
		ch := &channels[i]
		if ch.Status != StatusActive {
			continue
		}
		ch.normalizeBillingModelSource()
		supported := ch.SupportedModels()
		fillGlobalPricingFallback(s.pricingService, supported)

		for _, gid := range ch.GroupIDs {
			pg, ok := byGroup[gid]
			if !ok {
				continue
			}
			boundActiveChannel[gid] = true
			idx := modelIdx[gid]
			if idx == nil {
				idx = make(map[modelKey]int, len(supported))
				modelIdx[gid] = idx
			}
			for j := range supported {
				m := supported[j]
				if pg.Platform == PlatformComposite {
					if !isConcreteRequestPlatform(m.Platform) {
						continue
					}
				} else if m.Platform != pg.Platform {
					continue
				}
				if m.Platform == PlatformDeepseek && IsDeepSeekToolAlias(m.Name) {
					continue
				}
				if g := groupEnt[gid]; g != nil && g.Platform == PlatformDeepseek && IsDeepSeekToolLabel(m.Name) && !g.IsDeepSeekToolEnabled(m.Name) {
					continue
				}
				key := modelKey{platform: m.Platform, name: m.Name}
				firstListedAt := ch.ModelFirstListedAt[NormalizeModelListingKey(m.Platform, m.Name)]
				if at, seen := idx[key]; seen {
					// 先见者胜；仅当已存条目无定价而新条目有定价时升级。
					if pg.Models[at].Pricing == nil && m.Pricing != nil {
						pg.Models[at].Pricing = m.Pricing
					}
					if pg.Models[at].FirstListedAt.IsZero() {
						pg.Models[at].FirstListedAt = firstListedAt
					}
					continue
				}
				idx[key] = len(pg.Models)
				pg.Models = append(pg.Models, PlazaModel{
					Name:          m.Name,
					Platform:      m.Platform,
					Pricing:       m.Pricing,
					FirstListedAt: firstListedAt,
				})
			}
		}
	}

	// Use the channel definitions fetched for this response for both enumeration
	// and quoting. The gateway cache can still hold the previous revision.
	pricingSnapshot := populateChannelCache(channels, groupPlatforms)
	officialMemo := make(map[string]*PlazaOfficialPricing)
	out := make([]PlazaGroup, 0, len(order))
	for _, gid := range order {
		pg := byGroup[gid]
		g := groupEnt[gid]
		if len(pg.Models) > 0 || boundActiveChannel[gid] {
			appendDeepSeekToolPlazaModels(pg, g)
		}
		if !includeEmpty && len(pg.Models) == 0 {
			continue
		}
		if len(pg.Models) > 0 {
			sort.SliceStable(pg.Models, func(i, j int) bool {
				if pg.Models[i].Name != pg.Models[j].Name {
					return pg.Models[i].Name < pg.Models[j].Name
				}
				return pg.Models[i].Platform < pg.Models[j].Platform
			})
			for j := range pg.Models {
				if g != nil && g.Platform == PlatformDeepseek && IsDeepSeekToolLabel(pg.Models[j].Name) {
					pg.Models[j].Pricing = s.plazaDeepSeekToolDisplayPricing(pricingSnapshot, pg.Models[j].Name, g)
					pg.Models[j].OfficialPricing = deepSeekToolOfficialPricing(pg.Models[j].Name)
					continue
				}
				s.fillDisplayPricing(ctx, pricingSnapshot, &pg.Models[j], g)
				pg.Models[j].OfficialPricing = s.lookupOfficialPricing(ctx, pg.Models[j].Name, officialMemo)
			}
		}
		out = append(out, *pg)
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].RateMultiplier != out[j].RateMultiplier {
			return out[i].RateMultiplier < out[j].RateMultiplier
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// PlazaModelListing 是首页新模型入口需要的最小投影。
type PlazaModelListing struct {
	Name          string
	Platform      string
	FirstListedAt time.Time
}

// LatestPlazaModels 只从已裁剪可见性的分组中选取最近加入的模型。
// 历史未知时间不参与排名；同一平台/模型在多个分组中只展示一次。
func LatestPlazaModels(visible []PlazaGroup) []PlazaModelListing {
	byModel := make(map[ModelListingKey]PlazaModelListing)
	for _, group := range visible {
		for _, model := range group.Models {
			if model.FirstListedAt.IsZero() || strings.TrimSpace(model.Name) == "" {
				continue
			}
			key := NormalizeModelListingKey(model.Platform, model.Name)
			listing := PlazaModelListing{
				Name: model.Name, Platform: model.Platform, FirstListedAt: model.FirstListedAt,
			}
			if previous, ok := byModel[key]; !ok || listing.Name < previous.Name {
				byModel[key] = listing
			}
		}
	}
	latest := make([]PlazaModelListing, 0, len(byModel))
	for _, model := range byModel {
		latest = append(latest, model)
	}
	sort.Slice(latest, func(i, j int) bool {
		if !latest[i].FirstListedAt.Equal(latest[j].FirstListedAt) {
			return latest[i].FirstListedAt.After(latest[j].FirstListedAt)
		}
		if latest[i].Name != latest[j].Name {
			return latest[i].Name < latest[j].Name
		}
		return latest[i].Platform < latest[j].Platform
	})
	const latestModelLimit = 8
	if len(latest) > latestModelLimit {
		latest = latest[:latestModelLimit]
	}
	return latest
}

// resolveDisplayPricing resolves the channel's configured billing name while
// leaving the public model ID intact. Upstream and response modes use the
// configured mapping as the quote because the actual response is unavailable.
func (s *ModelPlazaService) resolveDisplayPricing(snapshot *channelCache, m *PlazaModel, g *Group) (string, *ResolvedPricing) {
	resolve := func(model string) *ResolvedPricing {
		return s.resolver.resolve(PricingInput{Model: model, Group: g}, func() *ChannelModelPricing {
			return lookupNormalizedChannelPricing(model, func(name string) *ChannelModelPricing {
				return lookupPricingAcrossPlatforms(snapshot, g.ID, m.Platform, name)
			})
		})
	}
	mapped := lookupMappingAcrossPlatforms(snapshot, g.ID, m.Platform, strings.ToLower(m.Name))
	if _, wildcard := splitWildcardSuffix(mapped); mapped == "" || wildcard || mapped == m.Name {
		return m.Name, resolve(m.Name)
	}
	if snapshot.channelByGroupID[g.ID].BillingModelSource == BillingModelSourceRequested {
		requested := resolve(m.Name)
		if requested.channelPricing != nil || (g.Platform != PlatformComposite && requested.BasePricing != nil) {
			return m.Name, requested
		}
		return mapped, resolve(mapped)
	}
	target := resolve(mapped)
	if target.channelPricing == nil && target.BasePricing == nil {
		requested := resolve(m.Name)
		if requested.channelPricing != nil || requested.BasePricing != nil {
			return m.Name, requested
		}
	}
	return mapped, target
}

// fillDisplayPricing derives the quoted rates from the same configured card and
// token calculation. A group model card takes priority over group image defaults.
func (s *ModelPlazaService) fillDisplayPricing(ctx context.Context, snapshot *channelCache, m *PlazaModel, g *Group) {
	if s.billingService == nil || s.resolver == nil {
		if groupPricing := matchGroupModelPricing(g, m.Name); groupPricing != nil {
			m.Pricing = groupPricing
			if groupPricing.BillingMode == BillingModeImage || groupPricing.BillingMode == BillingModePerRequest {
				return
			}
		}
		m.Pricing = plazaImageDisplayPricing(m.Pricing, g)
		return
	}

	billingModel, resolved := s.resolveDisplayPricing(snapshot, m, g)
	m.Pricing = resolved.channelPricing
	if resolved.channelPricing != nil && resolved.Mode != BillingModeToken {
		if resolved.Source == PricingSourceChannel {
			m.Pricing = plazaImageDisplayPricing(m.Pricing, g)
		}
		return
	}
	sched, err := s.billingService.ResolveContextPricingSchedule(ctx, s.resolver, ContextPricingScheduleInput{
		Model:    billingModel,
		Group:    g,
		Platform: m.Platform,
		resolved: resolved,
	})
	if err == nil && sched != nil && len(sched.Tiers) > 0 {
		m.Pricing = plazaPricingFromSchedule(m.Pricing, sched)
		if resolved.BasePricing != nil {
			if m.Pricing.ImageInputPrice == nil {
				m.Pricing.ImageInputPrice = nonZeroPtr(resolved.BasePricing.ImageInputPricePerToken)
			}
			if m.Pricing.ImageOutputPrice == nil {
				m.Pricing.ImageOutputPrice = nonZeroPtr(resolved.BasePricing.ImageOutputPricePerToken)
			}
		}
		if len(sched.Tiers) > 1 {
			m.LongContextBasis = sched.Basis
		}
		m.TimePricing = sched.TimePricing
		return
	}
	if s.pricingService != nil && pricingNeedsFallback(m.Pricing) {
		if lp := s.pricingService.GetModelPricing(billingModel); lp != nil {
			m.Pricing = plazaImageDisplayPricing(synthesizePricingFromLiteLLM(lp, m.Pricing), g)
			return
		}
	}
}

// plazaPricingFromSchedule 把阶梯表压成展示用的 ChannelModelPricing：
// 平价取首档单价，多档时 Intervals 逐档给出绝对单价；图片/按次字段沿用原始定价。
func plazaPricingFromSchedule(raw *ChannelModelPricing, sched *ContextPricingSchedule) *ChannelModelPricing {
	out := &ChannelModelPricing{BillingMode: BillingModeToken}
	if raw != nil {
		out.ImageInputPrice = raw.ImageInputPrice
		out.ImageOutputPrice = raw.ImageOutputPrice
		out.PerRequestPrice = raw.PerRequestPrice
		out.ReasoningEffortMultipliers = reasoningEffortMultipliersFromPricing(raw)
		out.VideoMetadata = raw.VideoMetadata.Clone()
	}
	first := sched.Tiers[0]
	out.InputPrice = first.Input
	out.OutputPrice = first.Output
	out.CacheWritePrice = first.CacheWrite
	out.CacheWrite1hPrice = first.CacheWrite1h
	out.CacheWrite12hPrice = first.CacheWrite12h
	out.CacheReadPrice = first.CacheRead
	if len(sched.Tiers) > 1 {
		out.Intervals = plazaIntervalsFromTiers(sched.Tiers)
	}
	return out
}

func plazaIntervalsFromTiers(tiers []ContextPricingTier) []PricingInterval {
	intervals := make([]PricingInterval, 0, len(tiers))
	for i, t := range tiers {
		intervals = append(intervals, PricingInterval{
			MinTokens:          t.MinTokens,
			MaxTokens:          t.MaxTokens,
			TierLabel:          t.Label,
			InputPrice:         t.Input,
			OutputPrice:        t.Output,
			CacheWritePrice:    t.CacheWrite,
			CacheWrite1hPrice:  t.CacheWrite1h,
			CacheWrite12hPrice: t.CacheWrite12h,
			CacheReadPrice:     t.CacheRead,
			SortOrder:          i,
		})
	}
	return intervals
}

// plazaImageDisplayPricing 为图片计费模型合成展示定价，使档位价与实收口径一致：
//   - 1K/2K/4K 单价 = 分组图片价 > 渠道同档位价 > 渠道默认按次价；
//   - 8K 仅在分组图片价或渠道 8K 档位价显式配置时展示（不回落到渠道默认按次价）；
//   - 无价的档不展示；分组未配任何图片价或定价非图片模式时原样返回。
//
// 返回克隆，不修改入参（渠道定价指针指向缓存共享数据）。
func plazaImageDisplayPricing(p *ChannelModelPricing, g *Group) *ChannelModelPricing {
	if p == nil || g == nil || p.BillingMode != BillingModeImage {
		return p
	}
	if g.ImagePrice1K == nil && g.ImagePrice2K == nil && g.ImagePrice4K == nil && g.ImagePrice8K == nil {
		return p
	}
	channelExplicitTierPrice := func(label string) *float64 {
		for i := range p.Intervals {
			if p.Intervals[i].TierLabel == label && p.Intervals[i].PerRequestPrice != nil {
				return p.Intervals[i].PerRequestPrice
			}
		}
		return nil
	}
	channelTierPrice := func(label string) *float64 {
		if explicit := channelExplicitTierPrice(label); explicit != nil {
			return explicit
		}
		return p.PerRequestPrice
	}
	tiers := []struct {
		label            string
		groupPrice       *float64
		fallbackToPerReq bool
	}{
		{"1K", g.ImagePrice1K, true},
		{"2K", g.ImagePrice2K, true},
		{"4K", g.ImagePrice4K, true},
		{"8K", g.ImagePrice8K, false},
	}
	clone := *p
	clone.Intervals = make([]PricingInterval, 0, len(tiers))
	for i, t := range tiers {
		price := t.groupPrice
		if price == nil {
			if t.fallbackToPerReq {
				price = channelTierPrice(t.label)
			} else {
				price = channelExplicitTierPrice(t.label)
			}
		}
		if price == nil {
			continue
		}
		v := *price
		clone.Intervals = append(clone.Intervals, PricingInterval{
			TierLabel:       t.label,
			PerRequestPrice: &v,
			SortOrder:       i,
		})
	}
	return &clone
}

// lookupOfficialPricing 查询模型的官方参考价（与计费同源：LiteLLM → 内置兜底 → 模型策略），
// 带 memo 避免同名模型重复解析。官方阶梯按无分组、无渠道的口径查阶梯表。
// billingService 为 nil（测试场景）或查不到时返回 nil。
func (s *ModelPlazaService) lookupOfficialPricing(ctx context.Context, modelName string, memo map[string]*PlazaOfficialPricing) *PlazaOfficialPricing {
	if s.billingService == nil {
		return nil
	}
	if cached, ok := memo[modelName]; ok {
		return cached
	}
	var result *PlazaOfficialPricing
	if mp, err := s.billingService.GetModelPricing(modelName); err == nil && mp != nil {
		result = &PlazaOfficialPricing{
			InputPrice:      nonZeroPtr(mp.InputPricePerToken),
			OutputPrice:     nonZeroPtr(mp.OutputPricePerToken),
			CacheWritePrice: nonZeroPtr(mp.CacheCreationPricePerToken),
			CacheReadPrice:  nonZeroPtr(mp.CacheReadPricePerToken),
		}
		// 计费只在支持 5m/1h 分档时使用 1h 价，其余情况 1h 价对用户无意义。
		if mp.SupportsCacheBreakdown {
			result.CacheWrite1hPrice = nonZeroPtr(mp.CacheCreation1hPrice)
		}
		result.CacheWrite12hPrice = mp.CacheCreation12hPricePerToken
		if s.resolver != nil {
			sched, schedErr := s.billingService.ResolveContextPricingSchedule(ctx, s.resolver, ContextPricingScheduleInput{Model: modelName})
			if schedErr == nil && sched != nil && len(sched.Tiers) > 1 {
				result.Intervals = plazaIntervalsFromTiers(sched.Tiers)
			}
		}
		if result.InputPrice == nil && result.OutputPrice == nil && result.CacheWritePrice == nil &&
			result.CacheWrite1hPrice == nil && result.CacheWrite12hPrice == nil && result.CacheReadPrice == nil && len(result.Intervals) == 0 {
			result = nil
		}
	}
	memo[modelName] = result
	return result
}

func appendDeepSeekToolPlazaModels(pg *PlazaGroup, g *Group) {
	if pg == nil || g == nil || g.Platform != PlatformDeepseek {
		return
	}
	existing := make(map[string]struct{}, len(pg.Models))
	for i := range pg.Models {
		existing[strings.ToLower(strings.TrimSpace(pg.Models[i].Name))] = struct{}{}
	}
	for _, toolModel := range DeepSeekToolCatalogOrder {
		if !g.IsDeepSeekToolEnabled(toolModel) {
			continue
		}
		if _, ok := existing[toolModel]; ok {
			continue
		}
		pg.Models = append(pg.Models, PlazaModel{
			Name:     toolModel,
			Platform: PlatformDeepseek,
		})
	}
}

func (s *ModelPlazaService) plazaDeepSeekToolDisplayPricing(snapshot *channelCache, modelName string, g *Group) *ChannelModelPricing {
	var lookupChannel func(target string) (*ChannelModelPricing, *float64)
	if snapshot != nil && g != nil && g.ID > 0 {
		lookupChannel = func(target string) (*ChannelModelPricing, *float64) {
			chPricing := lookupNormalizedChannelPricing(target, func(name string) *ChannelModelPricing {
				return lookupPricingAcrossPlatforms(snapshot, g.ID, PlatformDeepseek, name)
			})
			return exactChannelPerRequestPricingEntry(chPricing, target)
		}
	}
	unitPrice, _, ok := resolveDeepSeekToolUnitPriceWithChannelLookup(g, modelName, false, lookupChannel)
	if !ok {
		return nil
	}
	p := unitPrice
	return &ChannelModelPricing{
		BillingMode:     BillingModePerRequest,
		PerRequestPrice: &p,
	}
}

func deepSeekToolOfficialPricing(modelName string) *PlazaOfficialPricing {
	unitPrice, ok := DeepSeekToolOfficialUnitPrice(modelName)
	if !ok {
		return nil
	}
	p := unitPrice
	return &PlazaOfficialPricing{
		PerRequestPrice: &p,
	}
}
