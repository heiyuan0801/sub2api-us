/**
 * Model Plaza API（公开端点，可匿名访问）
 * 以分组为中心的模型价目：分组信息 + 模型渠道定价 + LiteLLM 官方参考价。
 * 带 token 请求时后端会额外返回专属分组与用户专属倍率。
 */

import type { CustomGroupDisplayTag, GroupDisplayTag } from '@/constants/groupDisplayTags'
import { apiClient } from './client'
import type { UserPricingInterval, UserSupportedModelPricing } from './channels'

/** 官方参考价（USD per token，与计费目录同源；字段缺失 = 目录未覆盖）。 */
export interface PlazaOfficialPricing {
  input_price: number | null
  output_price: number | null
  /** 5m 缓存写入（= LiteLLM cache_creation）。 */
  cache_write_price: number | null
  /** 1h 缓存写入（LiteLLM cache_creation_above_1hr），多数模型缺失。 */
  cache_write_1h_price?: number | null
  cache_write_12h_price?: number | null
  cache_read_price: number | null
  /** 非 token 模型的同单位官方参考价（如 DeepSeek 工具端点官方单价）。 */
  per_request_price?: number | null
  /** 官方长上下文阶梯（多档模型才有），不受分组开关影响。 */
  intervals?: UserPricingInterval[]
  /** true 表示起步价来自该分组的自定义价卡，而不是官方目录价。 */
  custom?: boolean
  /** 参考价展示币种（'CNY' 表示人民币 1:1 直扣，其余为 'USD'）。 */
  pricing_currency?: 'USD' | 'CNY'
}

/**
 * 多档时的计价基准：
 * - whole_request：整单按所在档单价计价（目录阶梯、渠道区间）；
 * - marginal：仅超出阈值的部分按该档单价计价（平台旧规则）。
 */
export type PlazaLongContextBasis = 'whole_request' | 'marginal'

/** 分时倍率时段：配置时区当天 [start_time, end_time) 内整单实付乘 multiplier。 */
export interface PlazaTimePricingPeriod {
  start_time: string
  end_time: string
  multiplier: number
}

/** 计费会生效的分时倍率（仅倍率 ≠ 1 的时段，已按开始时间升序）。 */
export interface PlazaTimePricing {
  /** IANA 时区名，如 Asia/Shanghai。 */
  timezone: string
  /** true 时时段仅周一至周五生效，周末整天按标准价计费。 */
  weekdays_only?: boolean
  periods: PlazaTimePricingPeriod[]
}

export interface PlazaModel {
  name: string
  platform: string
  /** 实收口径的展示定价：档位可提供绝对单价或相对基础价倍率；均为标准时段价。 */
  pricing: UserSupportedModelPricing | null
  official_pricing: PlazaOfficialPricing | null
  /** 展示币种：'CNY'（国产人民币 1:1 直扣）或 'USD'。 */
  pricing_currency?: 'USD' | 'CNY'
  /** 仅多档模型返回。 */
  long_context_basis?: PlazaLongContextBasis
  /** 仅配置了分时倍率的模型返回。 */
  time_pricing?: PlazaTimePricing
}

export interface ModelPlazaGroup {
  display_tags?: GroupDisplayTag[] | null
  custom_display_tags?: CustomGroupDisplayTag[] | null
  id: number
  name: string
  description: string
  platform: string
  /** 'standard' | 'subscription' */
  subscription_type: string
  rate_multiplier: number
  /** 登录且管理员为该用户配了专属倍率时返回；生效倍率 = user_rate ?? rate_multiplier。 */
  user_rate_multiplier?: number
  peak_rate_enabled: boolean
  peak_start: string
  peak_end: string
  peak_rate_multiplier: number
  is_exclusive: boolean
  /** 生图独立倍率：true 时图片计费模型的实付倍率取 image_rate_multiplier，不取分组/专属倍率。 */
  image_rate_independent: boolean
  image_rate_multiplier: number
  /** 视频独立倍率开启时，覆盖视频模型的分组/用户专属倍率。 */
  video_rate_independent: boolean
  video_rate_multiplier: number
  /** 工具端点独立倍率：true 时 DeepSeek 工具端点的实付倍率取 tool_rate_multiplier，不取分组/专属倍率。 */
  tool_rate_independent?: boolean
  tool_rate_multiplier?: number
  /** 分组是否启用长上下文阶梯计费；false 时实付列只展示最低档，官方阶梯仅供参考。 */
  long_context_pricing_enabled: boolean
  /** 分组统一展示币种：全组模型均按人民币 1:1 直扣时为 'CNY'，否则为 'USD'。 */
  pricing_currency?: 'USD' | 'CNY'
  models: PlazaModel[]
}

/** 当前访问者可见的新上架模型，按首次上架时间倒序排列。 */
export interface PlazaLatestModel {
  name: string
  platform: string
  first_listed_at: string
}

export interface ModelPlazaResponse {
  /** 管理员配置的全局价格说明（Markdown）。 */
  description: string
  groups: ModelPlazaGroup[]
  /** 最多 8 项；旧版本后端可能不返回此字段。 */
  latest_models?: PlazaLatestModel[]
}

export interface PublicGroupsResponse {
  groups: ModelPlazaGroup[]
}

/** 获取模型广场数据。开关未启用时后端返回 404。 */
export async function getModelPlaza(options?: { signal?: AbortSignal }): Promise<ModelPlazaResponse> {
  const { data } = await apiClient.get<ModelPlazaResponse>('/model-plaza', {
    signal: options?.signal
  })
  return data
}

/** 获取公开分组列表与实时倍率（不受 model_plaza_enabled 开关限制，支持可选登录态返回用户专属倍率）。 */
export async function getPublicGroups(options?: { signal?: AbortSignal }): Promise<PublicGroupsResponse> {
  const { data } = await apiClient.get<PublicGroupsResponse>('/public/groups', {
    signal: options?.signal,
  })
  return {
    groups: Array.isArray(data?.groups) ? data.groups : [],
  }
}

export type PlazaPerformanceRange = '24h' | '7d' | '30d'

export interface PlazaPerformanceMetrics {
  tps: number | null
  avg_ttft_ms: number | null
  avg_latency_ms: number | null
  success_rate: number | null
  failures: number | null
  incident_count: number
}

export interface PlazaPerformanceBucket {
  bucket_start: string
  success_rate: number | null
  failures: number | null
  abnormal?: boolean
}

export interface PlazaPerformancePoint extends PlazaPerformanceBucket {
  avg_ttft_ms: number | null
  avg_latency_ms?: number | null
  ttft_status?: 'healthy' | 'warning' | 'critical' | 'unknown'
}

export interface PlazaPerformanceGroup {
  id: number
  name: string
  metrics: PlazaPerformanceMetrics
  buckets: PlazaPerformanceBucket[]
}

export interface PlazaPerformanceResponse {
  range: PlazaPerformanceRange
  bucket_seconds: number
  summary: PlazaPerformanceMetrics
  groups: PlazaPerformanceGroup[]
  trend: PlazaPerformancePoint[]
}

export async function getModelPlazaPerformance(
  filter: { model: string; platform: string; range: PlazaPerformanceRange; groupId?: number },
  options?: { signal?: AbortSignal },
): Promise<PlazaPerformanceResponse> {
  const { data } = await apiClient.get<PlazaPerformanceResponse>('/model-plaza/performance', {
    params: { model: filter.model, platform: filter.platform, range: filter.range, group_id: filter.groupId },
    signal: options?.signal,
  })
  return data
}

export const modelPlazaAPI = { getModelPlaza, getPublicGroups, getModelPlazaPerformance }

export default modelPlazaAPI
