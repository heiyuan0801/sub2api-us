<template>
  <section
    id="savings-calculator"
    data-testid="gateway-savings-calculator"
    class="savings-band"
    aria-labelledby="savings-calculator-title"
  >
    <div class="savings-shell">
      <div class="savings-card">
        <div class="savings-grid">
          <!-- Left: Controls -->
          <div class="savings-controls">
            <span class="savings-eyebrow">{{ copy.eyebrow }}</span>
            <h2 id="savings-calculator-title" class="savings-title">{{ copy.title }}</h2>
            <p class="savings-subtitle">{{ copy.subtitle }}</p>

            <!-- Real Server Groups: Group-First Selector + Optional Scoped Model Selector -->
            <template v-if="hasLiveGroups">
              <div class="savings-field">
                <div class="savings-field-header">
                  <label :for="groupSelectId">{{ copy.groupLabel }}</label>
                  <span class="savings-rate-pill" data-testid="calculator-rate-pill">
                    {{ rateBadgeText }}
                  </span>
                </div>
                <select
                  :id="groupSelectId"
                  v-model="selectedGroupId"
                  data-testid="calculator-group-select"
                  class="savings-select"
                >
                  <option
                    v-for="group in liveGroupOptions"
                    :key="group.id"
                    :value="group.id"
                  >
                    {{ group.label }}
                  </option>
                </select>
                <p
                  v-if="selectedGroupOption?.description"
                  class="savings-group-desc"
                  data-testid="calculator-group-description"
                >
                  {{ selectedGroupOption.description }}
                </p>
              </div>

              <div v-if="selectedGroupModels.length > 0" class="savings-field">
                <div class="savings-field-header">
                  <label :for="modelSelectId">{{ copy.modelLabel }}</label>
                </div>
                <select
                  :id="modelSelectId"
                  v-model="selectedModelId"
                  data-testid="calculator-model-select"
                  class="savings-select"
                >
                  <option
                    v-for="option in selectedGroupModels"
                    :key="option.id"
                    :value="option.id"
                  >
                    {{ option.label }}
                  </option>
                </select>
                <p
                  v-if="selectedModelOption?.priceSummary"
                  class="savings-model-prices"
                  data-testid="calculator-price-summary"
                >
                  {{ selectedModelOption.priceSummary }}
                </p>
              </div>
            </template>

            <!-- Fallback Presets: ONLY when server genuinely has 0 active public groups -->
            <div v-else class="savings-field">
              <div class="savings-field-header">
                <label :for="modelSelectId">{{ copy.modelLabel }}</label>
                <span class="savings-rate-pill" data-testid="calculator-rate-pill">
                  {{ rateBadgeText }}
                </span>
              </div>
              <select
                :id="modelSelectId"
                v-model="selectedFallbackId"
                data-testid="calculator-model-select"
                class="savings-select"
              >
                <option
                  v-for="option in fallbackOptions"
                  :key="option.id"
                  :value="option.id"
                >
                  {{ option.label }}
                </option>
              </select>
              <p
                v-if="selectedFallbackOption.priceSummary"
                class="savings-model-prices"
                data-testid="calculator-price-summary"
              >
                {{ selectedFallbackOption.priceSummary }}
              </p>
            </div>

            <div class="savings-field">
              <div class="savings-field-header">
                <label :for="spendInputId">{{ copy.monthlySpendLabel }}</label>
                <div class="savings-number-wrap">
                  <span aria-hidden="true">$</span>
                  <input
                    :id="spendInputId"
                    v-model.number="monthlySpend"
                    type="number"
                    :min="MIN_SPEND"
                    :max="MAX_SPEND"
                    step="10"
                    data-testid="calculator-spend-number"
                    class="savings-number-input"
                    @blur="clampSpend"
                  />
                  <span class="savings-unit">{{ copy.perMonth }}</span>
                </div>
              </div>

              <input
                v-model.number="monthlySpend"
                type="range"
                :min="MIN_SPEND"
                :max="MAX_SPEND"
                step="10"
                :aria-label="copy.monthlySpendLabel"
                data-testid="calculator-spend-slider"
                class="savings-slider"
              />

              <div
                class="savings-ticks"
                role="group"
                :aria-label="copy.spendPresetsLabel"
              >
                <button
                  v-for="tick in SPEND_PRESETS"
                  :key="tick"
                  type="button"
                  class="savings-tick-btn"
                  :class="{ 'is-active': clampedSpend === tick }"
                  :aria-pressed="clampedSpend === tick"
                  @click="monthlySpend = tick"
                >
                  ${{ tick.toLocaleString('en-US') }}
                </button>
              </div>
              <p class="savings-hint">{{ copy.spendHint }}</p>
            </div>

            <p class="savings-source-note" :class="{ 'is-live': hasLiveGroups }" data-testid="calculator-source-note">
              <span v-if="hasLiveGroups" class="savings-live-dot" aria-hidden="true" />
              <span>{{ hasLiveGroups ? copy.liveRatesNote : copy.sampleRatesNote }}</span>
            </p>
          </div>

          <!-- Right: Instant Savings Breakdown -->
          <div class="savings-results">
            <div class="savings-highlight">
              <div class="savings-highlight-top">
                <span class="savings-highlight-label">{{ copy.monthlySavingsLabel }}</span>
                <span
                  v-if="savingsPercent > 0"
                  data-testid="calculator-save-badge"
                  class="savings-percent-badge"
                >
                  {{ saveBadgeText }}
                </span>
              </div>
              <div
                class="savings-highlight-amount"
                :class="{ 'is-neutral': !isDiscounted }"
                data-testid="calculator-monthly-savings"
              >
                ${{ formatUsd(monthlySavings) }}<span>{{ copy.perMonth }}</span>
              </div>
              <div
                class="savings-annual"
                :class="{ 'is-neutral': !isDiscounted }"
                data-testid="calculator-annual-savings"
              >
                <span>{{ copy.annualSavingsLabel }}</span>
                <strong>${{ formatUsd(annualSavings) }}{{ copy.perYear }}</strong>
              </div>
            </div>

            <dl class="savings-compare">
              <div class="compare-item">
                <dt>{{ copy.officialCostLabel }}</dt>
                <dd data-testid="calculator-official-cost" :class="{ 'is-struck': monthlySavings > 0 }">
                  ${{ formatUsd(clampedSpend) }}<span>{{ copy.perMonth }}</span>
                </dd>
              </div>
              <div class="compare-item" :class="{ 'compare-item-accent': isDiscounted }">
                <dt>{{ copy.yourCostLabel }}</dt>
                <dd data-testid="calculator-your-cost">
                  ${{ formatUsd(yourMonthlyCost) }}<span>{{ copy.perMonth }}</span>
                </dd>
              </div>
            </dl>

            <p v-if="isPremiumRate" class="savings-standard-note" data-testid="calculator-premium-note">
              {{ premiumRateNoteText }}
            </p>
            <p v-else-if="isStandardRate || monthlySavings <= 0" class="savings-standard-note" data-testid="calculator-standard-note">
              {{ copy.standardRateNote }}
            </p>

            <div class="savings-actions">
              <RouterLink
                :to="primaryCtaTarget"
                data-testid="calculator-cta-primary"
                class="savings-btn savings-btn-primary"
              >
                <span>{{ isAuthenticated ? copy.ctaDashboard : copy.ctaRegister }}</span>
                <ArrowRight :size="15" aria-hidden="true" />
              </RouterLink>
              <RouterLink
                to="/playground"
                data-testid="calculator-cta-playground"
                class="savings-btn savings-btn-secondary"
              >
                <Sparkles :size="15" aria-hidden="true" />
                <span>{{ copy.ctaPlayground }}</span>
              </RouterLink>
            </div>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ArrowRight, Sparkles } from '@lucide/vue'
import type { ModelPlazaGroup } from '@/api/modelPlaza'
import { BILLING_MODE_TOKEN } from '@/constants/channel'
import { catalogPrices, computeSavingsPercent, groupRate, modelRate } from '@/components/modelPlaza/catalogPricing'
import { formatTemplatePercent, getWave2Copy } from '@/features/overseas/playgroundCopy'
import { platformLabel } from '@/utils/platformColors'

interface CalculatorGroupOption {
  id: string
  groupId: number
  name: string
  description: string
  platform: string
  label: string
  rate: number
  group: ModelPlazaGroup
}

interface CalculatorModelOption {
  id: string
  name: string
  platform: string
  label: string
  rate: number
  priceSummary: string
}

const MIN_SPEND = 20
const MAX_SPEND = 2000
const SPEND_PRESETS = [50, 200, 500, 1000, 2000]

interface FallbackPresetSeed {
  id: string
  name: string
  platform: string
  label: string
  rate: number
  baseIn: string
  baseOut: string
  effIn: string
  effOut: string
}

const FALLBACK_SEEDS: FallbackPresetSeed[] = [
  {
    id: 'fallback:claude-sonnet-4-6',
    name: 'claude-sonnet-4-6',
    platform: 'anthropic',
    label: 'Claude Sonnet 4.6 (Anthropic · 0.65x)',
    rate: 0.65,
    baseIn: '$3.00',
    baseOut: '$15.00',
    effIn: '$1.95',
    effOut: '$9.75',
  },
  {
    id: 'fallback:gpt-5',
    name: 'gpt-5',
    platform: 'openai',
    label: 'GPT-5 (OpenAI · 0.7x)',
    rate: 0.7,
    baseIn: '$1.25',
    baseOut: '$10.00',
    effIn: '$0.88',
    effOut: '$7.00',
  },
  {
    id: 'fallback:gemini-2.5-pro',
    name: 'gemini-2.5-pro',
    platform: 'gemini',
    label: 'Gemini 2.5 Pro (Gemini · 0.6x)',
    rate: 0.6,
    baseIn: '$1.25',
    baseOut: '$10.00',
    effIn: '$0.75',
    effOut: '$6.00',
  },
  {
    id: 'fallback:deepseek-v3.2',
    name: 'deepseek-r1',
    platform: 'deepseek',
    label: 'DeepSeek R1 / V3 (DeepSeek · 0.5x)',
    rate: 0.5,
    baseIn: '$0.55',
    baseOut: '$2.19',
    effIn: '$0.28',
    effOut: '$1.10',
  },
  {
    id: 'fallback:qwen3-coder',
    name: 'qwen3-coder-plus',
    platform: 'openai',
    label: 'Qwen3 Coder (Qwen · 0.55x)',
    rate: 0.55,
    baseIn: '$1.00',
    baseOut: '$5.00',
    effIn: '$0.55',
    effOut: '$2.75',
  },
  {
    id: 'fallback:kimi-k2',
    name: 'kimi-k2',
    platform: 'kimi',
    label: 'Kimi K2 (Moonshot · 0.55x)',
    rate: 0.55,
    baseIn: '$0.60',
    baseOut: '$2.50',
    effIn: '$0.33',
    effOut: '$1.38',
  },
  {
    id: 'fallback:glm-5',
    name: 'glm-5',
    platform: 'zhipu',
    label: 'GLM-5 (Zhipu · 0.55x)',
    rate: 0.55,
    baseIn: '$0.80',
    baseOut: '$3.20',
    effIn: '$0.44',
    effOut: '$1.76',
  },
  {
    id: 'fallback:minimax-m2',
    name: 'minimax-m2',
    platform: 'minimax',
    label: 'MiniMax M2 (MiniMax · 0.55x)',
    rate: 0.55,
    baseIn: '$0.50',
    baseOut: '$2.00',
    effIn: '$0.28',
    effOut: '$1.10',
  },
]

const props = withDefaults(defineProps<{
  groups?: ModelPlazaGroup[]
  startPath?: string
  isAuthenticated?: boolean
}>(), {
  groups: () => [],
  startPath: '/register',
  isAuthenticated: false,
})

const i18n = useI18n()
const copy = computed(() => getWave2Copy(i18n.locale).calculator)
const groupSelectId = useId()
const modelSelectId = useId()
const spendInputId = useId()

const monthlySpend = ref(200)

function formatPriceSummary(baseIn: string, baseOut: string, effIn: string, effOut: string): string {
  return copy.value.priceSummaryTemplate
    .replace('{baseIn}', baseIn)
    .replace('{baseOut}', baseOut)
    .replace('{effIn}', effIn)
    .replace('{effOut}', effOut)
}

const fallbackOptions = computed<CalculatorModelOption[]>(() =>
  FALLBACK_SEEDS.map(seed => ({
    id: seed.id,
    name: seed.name,
    platform: seed.platform,
    label: seed.label,
    rate: seed.rate,
    priceSummary: formatPriceSummary(seed.baseIn, seed.baseOut, seed.effIn, seed.effOut),
  })),
)

function formatRate(rate: number): string {
  const rounded = Math.round(rate * 100) / 100
  return String(rounded)
}

function formatPricePerM(perToken: number | null): string | null {
  if (perToken == null || !Number.isFinite(perToken)) return null
  return `$${(perToken * 1_000_000).toFixed(2)}`
}

function formatGroupLabel(group: ModelPlazaGroup, rate: number): string {
  const name = group.name?.trim() || `Group #${group.id}`
  const platformText = group.platform ? platformLabel(group.platform) : ''
  const rateText = `${formatRate(rate)}x`
  if (platformText && name.toLowerCase() !== platformText.toLowerCase()) {
    return `${name} (${platformText} · ${rateText})`
  }
  return `${name} (${rateText})`
}

const liveGroupOptions = computed<CalculatorGroupOption[]>(() => {
  const items: CalculatorGroupOption[] = []

  for (const group of props.groups) {
    const rate = groupRate(group)
    if (!Number.isFinite(rate) || rate <= 0) continue

    const name = group.name?.trim() || `Group #${group.id}`
    items.push({
      id: String(group.id),
      groupId: group.id,
      name,
      description: group.description?.trim() || '',
      platform: group.platform || '',
      label: formatGroupLabel(group, rate),
      rate,
      group,
    })
  }

  return items.sort((a, b) => a.rate - b.rate || a.name.localeCompare(b.name) || a.groupId - b.groupId)
})

const hasLiveGroups = computed(() => liveGroupOptions.value.length > 0)

function pickDefaultGroupId(options: CalculatorGroupOption[]): string {
  if (options.length === 0) return ''
  const bestDiscount = options.find(option => option.rate < 1)
  return (bestDiscount ?? options[0]).id
}

const selectedGroupId = ref(pickDefaultGroupId(liveGroupOptions.value))

watch(liveGroupOptions, (options) => {
  if (!options.some(option => option.id === selectedGroupId.value)) {
    selectedGroupId.value = pickDefaultGroupId(options)
  }
}, { immediate: true })

const selectedGroupOption = computed<CalculatorGroupOption | null>(() => {
  if (!hasLiveGroups.value) return null
  return liveGroupOptions.value.find(option => option.id === selectedGroupId.value) ?? liveGroupOptions.value[0] ?? null
})

const selectedGroupModels = computed<CalculatorModelOption[]>(() => {
  const selected = selectedGroupOption.value
  const group = selected?.group
  if (!group || !Array.isArray(group.models) || group.models.length === 0) return []

  const seen = new Set<string>()
  const items: CalculatorModelOption[] = []

  for (const model of group.models) {
    const mode = model.pricing?.billing_mode || BILLING_MODE_TOKEN
    if (mode !== BILLING_MODE_TOKEN) continue

    const rate = modelRate(model, group)
    if (!Number.isFinite(rate) || rate <= 0) continue

    const prices = catalogPrices(model, group)
    const rawBaseIn = prices.base.input ?? model.official_pricing?.input_price ?? null
    const rawBaseOut = prices.base.output ?? model.official_pricing?.output_price ?? null
    const rawEffIn = prices.input ?? (rawBaseIn != null ? rawBaseIn * rate : null)
    const rawEffOut = prices.output ?? (rawBaseOut != null ? rawBaseOut * rate : null)

    const baseIn = formatPricePerM(rawBaseIn)
    const baseOut = formatPricePerM(rawBaseOut)
    const effIn = formatPricePerM(rawEffIn)
    const effOut = formatPricePerM(rawEffOut)
    if (!baseIn || !baseOut || !effIn || !effOut) continue

    const key = `${model.platform}:${model.name}`
    if (seen.has(key)) continue
    seen.add(key)

    const showPlatformInModelLabel = Boolean(model.platform && model.platform !== group.platform)
    const label = showPlatformInModelLabel
      ? `${model.name} (${platformLabel(model.platform)})`
      : model.name

    items.push({
      id: key,
      name: model.name,
      platform: model.platform,
      label,
      rate,
      priceSummary: formatPriceSummary(baseIn, baseOut, effIn, effOut),
    })
  }

  return items.sort((a, b) => a.name.localeCompare(b.name))
})

const selectedModelId = ref(selectedGroupModels.value[0]?.id ?? '')

watch(selectedGroupModels, (models) => {
  if (!models.some(option => option.id === selectedModelId.value)) {
    selectedModelId.value = models[0]?.id ?? ''
  }
}, { immediate: true })

const selectedModelOption = computed<CalculatorModelOption | null>(() => {
  if (selectedGroupModels.value.length === 0) return null
  return selectedGroupModels.value.find(option => option.id === selectedModelId.value) ?? selectedGroupModels.value[0] ?? null
})

const selectedFallbackId = ref(FALLBACK_SEEDS[0].id)
const selectedFallbackOption = computed<CalculatorModelOption>(() =>
  fallbackOptions.value.find(option => option.id === selectedFallbackId.value) ?? fallbackOptions.value[0]
)

const activeRate = computed<number>(() => {
  if (hasLiveGroups.value) {
    return selectedModelOption.value?.rate ?? selectedGroupOption.value?.rate ?? 1
  }
  return selectedFallbackOption.value.rate
})

const clampedSpend = computed(() => {
  const raw = Number(monthlySpend.value)
  if (!Number.isFinite(raw)) return MIN_SPEND
  return Math.min(MAX_SPEND, Math.max(MIN_SPEND, Math.round(raw)))
})

function clampSpend() {
  monthlySpend.value = clampedSpend.value
}

const yourMonthlyCost = computed(() => Math.round(clampedSpend.value * activeRate.value * 100) / 100)
const monthlySavings = computed(() => Math.max(0, Math.round((clampedSpend.value - yourMonthlyCost.value) * 100) / 100))
const annualSavings = computed(() => Math.round(monthlySavings.value * 12 * 100) / 100)
const savingsPercent = computed(() => computeSavingsPercent(clampedSpend.value, yourMonthlyCost.value) ?? 0)
const isDiscounted = computed(() => activeRate.value < 1 - 0.0001 && monthlySavings.value > 0)
const isStandardRate = computed(() => Math.abs(activeRate.value - 1) <= 0.0001)
const isPremiumRate = computed(() => activeRate.value > 1 + 0.0001)

const saveBadgeText = computed(() => formatTemplatePercent(copy.value.saveBadgeTemplate, savingsPercent.value))
const rateBadgeText = computed(() => copy.value.rateBadgeTemplate.replace('{rate}', formatRate(activeRate.value)))
const premiumRateNoteText = computed(() =>
  copy.value.premiumRateNoteTemplate.replace('{rate}', formatRate(activeRate.value))
)
const primaryCtaTarget = computed(() => props.startPath || '/register')

function formatUsd(value: number): string {
  const isWhole = Math.abs(value - Math.round(value)) < 0.005
  return value.toLocaleString('en-US', {
    minimumFractionDigits: isWhole ? 0 : 2,
    maximumFractionDigits: isWhole ? 0 : 2,
  })
}
</script>

<style scoped>
.savings-band {
  padding: 80px 0;
  border-top: 1px solid #e4e4e7;
  background: #ffffff;
}
html.dark .savings-band {
  border-top-color: rgb(255 255 255 / 8%);
  background: #09090b;
}
.savings-shell {
  width: min(calc(100% - 2 * clamp(16px, 3vw, 32px)), 1280px);
  margin-inline: auto;
}
.savings-card {
  border: 1px solid #e4e4e7;
  border-radius: 16px;
  background: #fafafa;
  padding: clamp(22px, 3.2vw, 38px);
}
html.dark .savings-card {
  border-color: rgb(255 255 255 / 10%);
  background: #111114;
}
.savings-grid {
  display: grid;
  gap: 28px;
  align-items: stretch;
}
@media (min-width: 960px) {
  .savings-grid {
    grid-template-columns: minmax(0, 1.12fr) minmax(0, 0.88fr);
    gap: 36px;
  }
}
.savings-controls {
  display: flex;
  flex-direction: column;
  gap: 18px;
  min-width: 0;
}
.savings-eyebrow {
  display: inline-flex;
  align-self: flex-start;
  padding: 3px 10px;
  border: 1px solid rgb(16 185 129 / 25%);
  border-radius: 999px;
  background: rgb(16 185 129 / 8%);
  color: #047857;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}
html.dark .savings-eyebrow {
  border-color: rgb(52 211 153 / 24%);
  background: rgb(52 211 153 / 10%);
  color: #34d399;
}
.savings-title {
  margin: 0;
  color: #09090b;
  font-size: clamp(24px, 2.8vw, 32px);
  font-weight: 600;
  letter-spacing: -0.03em;
  line-height: 1.15;
}
html.dark .savings-title {
  color: #fafafa;
}
.savings-subtitle {
  margin: -6px 0 0;
  color: #52525b;
  font-size: 14.5px;
  line-height: 1.6;
}
html.dark .savings-subtitle {
  color: #a1a1aa;
}
.savings-field {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.savings-field-header {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 13px;
  font-weight: 500;
  color: #09090b;
}
html.dark .savings-field-header {
  color: #fafafa;
}
.savings-rate-pill {
  padding: 2px 9px;
  border-radius: 999px;
  border: 1px solid #e4e4e7;
  background: #ffffff;
  color: #52525b;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 11.5px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
html.dark .savings-rate-pill {
  border-color: rgb(255 255 255 / 12%);
  background: #09090b;
  color: #a1a1aa;
}
.savings-select {
  width: 100%;
  min-height: 42px;
  border: 1px solid #e4e4e7;
  border-radius: 10px;
  background: #ffffff;
  color: #09090b;
  padding: 0 12px;
  font-size: 13.5px;
  font-weight: 500;
  outline: none;
  transition: border-color 0.15s ease;
}
.savings-select:focus {
  border-color: #09090b;
}
html.dark .savings-select {
  border-color: rgb(255 255 255 / 12%);
  background: #09090b;
  color: #fafafa;
}
html.dark .savings-select:focus {
  border-color: rgb(255 255 255 / 35%);
}
.savings-group-desc {
  margin: 0;
  color: #52525b;
  font-size: 12px;
  line-height: 1.5;
}
html.dark .savings-group-desc {
  color: #a1a1aa;
}
.savings-model-prices {
  margin: 0;
  color: #52525b;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 11.5px;
  font-variant-numeric: tabular-nums;
}
html.dark .savings-model-prices {
  color: #a1a1aa;
}
.savings-number-wrap {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: 1px solid #e4e4e7;
  border-radius: 8px;
  background: #ffffff;
  padding: 4px 10px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 13px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
html.dark .savings-number-wrap {
  border-color: rgb(255 255 255 / 12%);
  background: #09090b;
}
.savings-number-input {
  width: 68px;
  border: 0;
  background: transparent;
  color: #09090b;
  font-size: 13.5px;
  font-weight: 700;
  text-align: right;
  outline: none;
}
html.dark .savings-number-input {
  color: #fafafa;
}
.savings-unit {
  color: #52525b;
  font-family: inherit;
  font-weight: 500;
}
html.dark .savings-unit {
  color: #a1a1aa;
}
.savings-slider {
  width: 100%;
  accent-color: #09090b;
  cursor: pointer;
}
html.dark .savings-slider {
  accent-color: #34d399;
}
.savings-ticks {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.savings-tick-btn {
  border: 1px solid #e4e4e7;
  border-radius: 8px;
  background: #ffffff;
  color: #52525b;
  padding: 3px 10px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 11.5px;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
  cursor: pointer;
  transition: border-color 0.15s ease, color 0.15s ease, background-color 0.15s ease;
}
.savings-tick-btn:focus-visible {
  outline: 2px solid #09090b;
  outline-offset: 2px;
}
.savings-tick-btn:hover,
.savings-tick-btn.is-active {
  border-color: #09090b;
  background: #09090b;
  color: #ffffff;
}
html.dark .savings-tick-btn {
  border-color: rgb(255 255 255 / 10%);
  background: #09090b;
  color: #a1a1aa;
}
html.dark .savings-tick-btn:focus-visible {
  outline-color: #fafafa;
}
html.dark .savings-tick-btn:hover,
html.dark .savings-tick-btn.is-active {
  border-color: #fafafa;
  background: #fafafa;
  color: #09090b;
}
.savings-hint,
.savings-source-note {
  margin: 0;
  color: #52525b;
  font-size: 12px;
  line-height: 1.5;
}
.savings-source-note {
  display: inline-flex;
  align-items: center;
  gap: 7px;
}
.savings-source-note.is-live {
  color: #52525b;
}
html.dark .savings-source-note.is-live {
  color: #a1a1aa;
}
.savings-live-dot {
  width: 7px;
  height: 7px;
  border-radius: 999px;
  background: #10b981;
  flex-shrink: 0;
}
html.dark .savings-hint,
html.dark .savings-source-note {
  color: #a1a1aa;
}
.savings-results {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 18px;
  min-width: 0;
  border: 1px solid #e4e4e7;
  border-radius: 14px;
  background: #ffffff;
  padding: 24px;
}
html.dark .savings-results {
  border-color: rgb(255 255 255 / 10%);
  background: #09090b;
}
.savings-highlight {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding-bottom: 18px;
  border-bottom: 1px solid #e4e4e7;
}
html.dark .savings-highlight {
  border-bottom-color: rgb(255 255 255 / 8%);
}
.savings-highlight-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}
.savings-highlight-label {
  color: #52525b;
  font-size: 13px;
  font-weight: 500;
}
html.dark .savings-highlight-label {
  color: #a1a1aa;
}
.savings-percent-badge {
  display: inline-flex;
  align-items: center;
  padding: 2px 9px;
  border: 1px solid rgb(16 185 129 / 25%);
  border-radius: 999px;
  background: rgb(16 185 129 / 10%);
  color: #047857;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 11.5px;
  font-weight: 600;
}
html.dark .savings-percent-badge {
  border-color: rgb(52 211 153 / 24%);
  background: rgb(52 211 153 / 12%);
  color: #34d399;
}
.savings-highlight-amount {
  color: #047857;
  font-size: clamp(32px, 4vw, 44px);
  font-weight: 700;
  letter-spacing: -0.04em;
  line-height: 1.05;
  font-variant-numeric: tabular-nums;
}
html.dark .savings-highlight-amount {
  color: #34d399;
}
.savings-highlight-amount.is-neutral {
  color: #3f3f46;
}
html.dark .savings-highlight-amount.is-neutral {
  color: #a1a1aa;
}
.savings-highlight-amount span {
  margin-inline-start: 4px;
  color: #52525b;
  font-size: 15px;
  font-weight: 500;
  letter-spacing: 0;
}
html.dark .savings-highlight-amount span {
  color: #a1a1aa;
}
.savings-annual {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  border: 1px solid rgb(16 185 129 / 20%);
  border-radius: 10px;
  background: rgb(16 185 129 / 6%);
  padding: 10px 14px;
  font-size: 13px;
  color: #52525b;
}
html.dark .savings-annual {
  border-color: rgb(52 211 153 / 20%);
  background: rgb(52 211 153 / 7%);
  color: #a1a1aa;
}
.savings-annual.is-neutral {
  border-color: #e4e4e7;
  background: #fafafa;
}
html.dark .savings-annual.is-neutral {
  border-color: rgb(255 255 255 / 9%);
  background: #111114;
}
.savings-annual strong {
  color: #09090b;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 16px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}
html.dark .savings-annual strong {
  color: #fafafa;
}
.savings-compare {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
  margin: 0;
}
.compare-item {
  border: 1px solid #e4e4e7;
  border-radius: 10px;
  background: #fafafa;
  padding: 12px 14px;
}
html.dark .compare-item {
  border-color: rgb(255 255 255 / 9%);
  background: #111114;
}
.compare-item-accent {
  border-color: rgb(16 185 129 / 35%);
}
html.dark .compare-item-accent {
  border-color: rgb(52 211 153 / 30%);
}
.compare-item dt {
  color: #52525b;
  font-size: 12px;
  font-weight: 500;
}
html.dark .compare-item dt {
  color: #a1a1aa;
}
.compare-item dd {
  margin: 6px 0 0;
  color: #09090b;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 20px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}
html.dark .compare-item dd {
  color: #fafafa;
}
.compare-item dd.is-struck {
  color: #52525b;
  text-decoration: line-through;
}
html.dark .compare-item dd.is-struck {
  color: #a1a1aa;
}
.compare-item dd span {
  font-family: inherit;
  font-size: 11.5px;
  font-weight: 500;
  color: #52525b;
}
html.dark .compare-item dd span {
  color: #a1a1aa;
}
.savings-standard-note {
  margin: 0;
  color: #52525b;
  font-size: 12px;
  line-height: 1.5;
}
html.dark .savings-standard-note {
  color: #a1a1aa;
}
.savings-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}
.savings-btn {
  display: inline-flex;
  flex: 1 1 160px;
  align-items: center;
  justify-content: center;
  gap: 7px;
  min-height: 40px;
  border-radius: 10px;
  padding: 0 16px;
  font-size: 13.5px;
  font-weight: 500;
  text-decoration: none;
  transition: background-color 0.15s ease, border-color 0.15s ease, color 0.15s ease;
}
.savings-btn-primary {
  background: #09090b;
  color: #ffffff;
}
.savings-btn-primary:hover {
  background: #27272a;
}
html.dark .savings-btn-primary {
  background: #ffffff;
  color: #09090b;
}
html.dark .savings-btn-primary:hover {
  background: #e4e4e7;
}
.savings-btn-secondary {
  border: 1px solid #e4e4e7;
  background: #ffffff;
  color: #09090b;
}
.savings-btn-secondary:hover {
  border-color: #a1a1aa;
  background: #fafafa;
}
html.dark .savings-btn-secondary {
  border-color: rgb(255 255 255 / 12%);
  background: #111114;
  color: #fafafa;
}
html.dark .savings-btn-secondary:hover {
  border-color: rgb(255 255 255 / 24%);
  background: rgb(255 255 255 / 5%);
}
</style>
