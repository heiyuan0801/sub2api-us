import { BILLING_MODE_IMAGE, BILLING_MODE_TOKEN, BILLING_MODE_VIDEO } from '@/constants/channel'
import type { UserPricingInterval } from '@/api/channels'
import type { ModelPlazaGroup, PlazaModel } from '@/api/modelPlaza'
import { getDeepSeekToolSpec, isDeepSeekToolModel } from '@/utils/deepseekTools'
import { formatScaled, resolveIntervalPrices } from '@/utils/pricing'

type GroupRate = Pick<ModelPlazaGroup, 'rate_multiplier' | 'user_rate_multiplier'> & {
  image_rate_independent?: boolean
  image_rate_multiplier?: number | null
  video_rate_independent?: boolean
  video_rate_multiplier?: number | null
  tool_rate_independent?: boolean
  tool_rate_multiplier?: number | null
}

export function groupRate(group: GroupRate) {
  return group.user_rate_multiplier ?? group.rate_multiplier
}

export function groupsForPlazaModel(groups: ModelPlazaGroup[], model: PlazaModel | null): ModelPlazaGroup[] {
  if (!model) return []
  return groups.flatMap(group => {
    const models = group.models.filter(item => item.platform === model.platform && item.name === model.name)
    return models.length ? [{ ...group, models }] : []
  })
}

export function modelRate(model: PlazaModel, group: GroupRate) {
  if (model.pricing?.billing_mode === BILLING_MODE_IMAGE && group.image_rate_independent) return group.image_rate_multiplier ?? 1
  if (model.pricing?.billing_mode === BILLING_MODE_VIDEO && group.video_rate_independent) return Math.max(0, group.video_rate_multiplier ?? 1)
  if (isDeepSeekToolModel(model.name) && group.tool_rate_independent) return Math.max(0, group.tool_rate_multiplier ?? 1)
  return groupRate(group)
}

export function catalogPrices(model: PlazaModel, group: ModelPlazaGroup) {
  const pricing = model.pricing
  const mode = pricing?.billing_mode || BILLING_MODE_TOKEN
  const currency = model.pricing_currency ?? pricing?.pricing_currency ?? 'USD'
  const rate = modelRate(model, group)
  const price = (value: number | null) => value == null ? null : value * rate
  const firstTier = [...(pricing?.intervals ?? [])].sort((a, b) => a.min_tokens - b.min_tokens)[0]
  const token = firstTier && pricing ? resolveIntervalPrices(firstTier, pricing) : pricing
  const requestTier = pricing?.intervals?.find(tier => tier.per_request_price != null)
  const base = {
    input: token?.input_price ?? null,
    output: token?.output_price ?? null,
    cache: token?.cache_read_price ?? null,
    request: requestTier?.per_request_price ?? pricing?.per_request_price ?? null,
  }
  return {
    mode,
    currency,
    base,
    input: price(base.input),
    output: price(base.output),
    cache: price(base.cache),
    request: price(base.request),
    officialRequest: model.official_pricing?.per_request_price ?? null,
    requestTierLabel: requestTier ? pricingTierLabel(requestTier) : null,
  }
}

export function unitPriceSuffixKey(mode: string, modelName?: string) {
  if (modelName) {
    const toolSpec = getDeepSeekToolSpec(modelName)
    if (toolSpec) return `modelPlaza.table.${toolSpec.unitKey}`
  }
  if (mode === BILLING_MODE_VIDEO) return 'availableChannels.pricing.unitPerSecond'
  return mode === BILLING_MODE_IMAGE ? 'modelPlaza.table.perUnitImage' : 'modelPlaza.table.perUnitRequest'
}

export function pricingTierLabel(tier: UserPricingInterval) {
  if (tier.tier_label) return tier.tier_label
  return tier.max_tokens == null ? `>${formatTokenCount(tier.min_tokens)}` : `≤${formatTokenCount(tier.max_tokens)}`
}

function formatTokenCount(tokens: number) {
  if (tokens >= 1_000_000) return `${Math.round(tokens / 10_000) / 100}M`
  if (tokens >= 1_000) return `${Math.round(tokens / 10) / 100}K`
  return String(tokens)
}

export function formatCatalogPrice(value: number | null, scale = 1, currency?: string | null) {
  return value == null ? '—' : formatScaled(value, scale, 2, currency)
}

export function computeSavingsPercent(basePrice: number | null, price: number | null): number | null {
  if (basePrice == null || price == null) return null
  if (!Number.isFinite(basePrice) || !Number.isFinite(price) || basePrice <= 0 || price >= basePrice) return null
  const percent = Math.round((1 - price / basePrice) * 100)
  return percent > 0 ? percent : null
}

export type ModelCapabilityId = 'streaming' | 'toolCalling' | 'promptCaching' | 'vision' | 'reasoning'

const IMAGE_MODEL_RE = /(?:^|[-_/])(dall-?e|gpt-image|imagen|flux|midjourney|stable-diffusion|grok-imagine-image|ideogram|seedream|recraft)(?:$|[-_/.])/i
const VIDEO_MODEL_RE = /(?:^|[-_/])(sora|veo|kling|runway|minimax-video|minimax-h3|hailuo|grok-imagine-video|seedance|vidu|happywan|wan|pixverse|magi2(?:\.\d+)?|muse-video|gemini-omni)(?:$|[-_/.])|视频超分/i
const EMBEDDING_MODEL_RE = /(?:embed|bge-|e5-|rerank)/i
const AUDIO_ONLY_MODEL_RE = /(?:^|[-_/])(whisper|tts|gpt-4o-mini-tts|eleven)(?:$|[-_/.])/i
const NO_TOOL_CALLING_RE = /(?:^|[-_/])(o1-preview|o1-mini|text-davinci|gpt-3\.5-turbo-instruct)(?:$|[-_/.])/i
const VISION_MODEL_RE = /(?:claude-(?:3|4|sonnet|opus|haiku)|gpt-4o|gpt-4-turbo|gpt-4-vision|gpt-4\.1|gpt-4\.5|gpt-5|gpt-6|chatgpt-4o|\bo3\b|\bo4\b|o3-|o4-|gemini-(?:1\.5|2|3|pro|flash)|grok-(?:2-vision|3|4|vision)|-vl\b|vision|glm-4v|glm-4\.5v|kimi-k2\.5|pixtral|llama-4)/i
const REASONING_MODEL_RE = /(?:(?:^|[-_/])(?:o1|o3|o4)(?:$|[-_.])|gpt-5|gpt-6|codex|claude-3[.-]7|claude-(?:4|5)|claude-(?:sonnet|opus|haiku)-(?:4|5)|gemini-2[.-]5|gemini-3|deepseek-r1|deepseek-reasoner|deepseek-v3\.2|deepseek-v4|grok-3-mini|grok-4|grok-build|qwq|qwen-?3|kimi-k2|glm-4\.[567]|glm-5|minimax-m[123]|thinking|reasoner)/i
const DEFAULT_CACHING_FAMILY_RE = /(?:claude-3[.-][57]|claude-(?:4|5)|claude-(?:sonnet|opus|haiku)-(?:4|5)|gpt-4o|gpt-4\.1|gpt-4\.5|gpt-5|gpt-6|(?:^|[-_/])(?:o1|o3|o4)(?:$|[-_.])|gemini-(?:2|3)|deepseek|grok-(?:3|4)|kimi)/i

function collectMatchingModels(model: PlazaModel, groups?: ModelPlazaGroup[]): PlazaModel[] {
  const candidates: PlazaModel[] = [model]
  if (!groups?.length) return candidates
  for (const group of groups) {
    for (const item of group.models) {
      if (item.name === model.name && item.platform === model.platform) {
        candidates.push(item)
      }
    }
  }
  return candidates
}

function hasPositiveCachePrice(models: PlazaModel[]): { hasMetadata: boolean; supported: boolean } {
  let hasMetadata = false
  for (const item of models) {
    if (item.pricing) {
      hasMetadata = true
      if ((item.pricing.cache_read_price ?? 0) > 0 || (item.pricing.cache_write_price ?? 0) > 0) {
        return { hasMetadata: true, supported: true }
      }
      for (const tier of item.pricing.intervals ?? []) {
        if ((tier.cache_read_price ?? 0) > 0 || (tier.cache_write_price ?? 0) > 0) {
          return { hasMetadata: true, supported: true }
        }
      }
    }
    if (item.official_pricing) {
      hasMetadata = true
      if (
        (item.official_pricing.cache_read_price ?? 0) > 0
        || (item.official_pricing.cache_write_price ?? 0) > 0
      ) {
        return { hasMetadata: true, supported: true }
      }
      for (const tier of item.official_pricing.intervals ?? []) {
        if ((tier.cache_read_price ?? 0) > 0 || (tier.cache_write_price ?? 0) > 0) {
          return { hasMetadata: true, supported: true }
        }
      }
    }
  }
  return { hasMetadata, supported: false }
}

function hasPositiveImageInputPrice(models: PlazaModel[]): boolean {
  return models.some(item => (item.pricing?.image_input_price ?? 0) > 0)
}

export function inferModelCapabilities(
  model: PlazaModel,
  groups?: ModelPlazaGroup[],
): ModelCapabilityId[] {
  const candidates = collectMatchingModels(model, groups)
  const billingMode = candidates.find(item => item.pricing?.billing_mode)?.pricing?.billing_mode
    || BILLING_MODE_TOKEN
  const name = model.name.trim()

  const isNonChat = billingMode === BILLING_MODE_IMAGE
    || billingMode === BILLING_MODE_VIDEO
    || isDeepSeekToolModel(name)
    || IMAGE_MODEL_RE.test(name)
    || VIDEO_MODEL_RE.test(name)
    || EMBEDDING_MODEL_RE.test(name)
    || AUDIO_ONLY_MODEL_RE.test(name)

  const capabilities: ModelCapabilityId[] = []
  if (isNonChat) {
    if (hasPositiveImageInputPrice(candidates)) {
      capabilities.push('vision')
    }
    return capabilities
  }

  capabilities.push('streaming')

  if (!NO_TOOL_CALLING_RE.test(name)) {
    capabilities.push('toolCalling')
  }

  const cacheInfo = hasPositiveCachePrice(candidates)
  if (cacheInfo.supported || (!cacheInfo.hasMetadata && DEFAULT_CACHING_FAMILY_RE.test(name))) {
    capabilities.push('promptCaching')
  }

  const isO1NonMini = /(?:^|[-_/])o1(?:$|[-_.])/i.test(name) && !/o1-mini/i.test(name)
  if (hasPositiveImageInputPrice(candidates) || VISION_MODEL_RE.test(name) || isO1NonMini) {
    capabilities.push('vision')
  }

  if (REASONING_MODEL_RE.test(name)) {
    capabilities.push('reasoning')
  }

  return capabilities
}
