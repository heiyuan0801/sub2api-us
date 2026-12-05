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

            <div class="savings-field">
              <div class="savings-field-header">
                <label :for="modelSelectId">{{ copy.modelLabel }}</label>
                <span class="savings-rate-pill" data-testid="calculator-rate-pill">
                  {{ rateBadgeText }}
                </span>
              </div>
              <select
                :id="modelSelectId"
                v-model="selectedOptionId"
                data-testid="calculator-model-select"
                class="savings-select"
              >
                <option
                  v-for="option in modelOptions"
                  :key="option.id"
                  :value="option.id"
                >
                  {{ option.label }}
                </option>
              </select>
              <p v-if="selectedOption.priceSummary" class="savings-model-prices" data-testid="calculator-price-summary">
                {{ selectedOption.priceSummary }}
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

              <div class="savings-ticks" aria-hidden="true">
                <button
                  v-for="tick in SPEND_PRESETS"
                  :key="tick"
                  type="button"
                  class="savings-tick-btn"
                  :class="{ 'is-active': clampedSpend === tick }"
                  @click="monthlySpend = tick"
                >
                  ${{ tick.toLocaleString('en-US') }}
                </button>
              </div>
              <p class="savings-hint">{{ copy.spendHint }}</p>
            </div>

            <p class="savings-source-note" data-testid="calculator-source-note">
              {{ usingLiveCatalog ? copy.liveRatesNote : copy.sampleRatesNote }}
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
              <div class="savings-highlight-amount" data-testid="calculator-monthly-savings">
                ${{ formatUsd(monthlySavings) }}<span>{{ copy.perMonth }}</span>
              </div>
              <div class="savings-annual" data-testid="calculator-annual-savings">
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
              <div class="compare-item compare-item-accent">
                <dt>{{ copy.yourCostLabel }}</dt>
                <dd data-testid="calculator-your-cost">
                  ${{ formatUsd(yourMonthlyCost) }}<span>{{ copy.perMonth }}</span>
                </dd>
              </div>
            </dl>

            <p v-if="savingsPercent <= 0" class="savings-standard-note">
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
import { catalogPrices, computeSavingsPercent, modelRate } from '@/components/modelPlaza/catalogPricing'
import { formatTemplatePercent, getWave2Copy } from '@/features/overseas/playgroundCopy'
import { platformLabel } from '@/utils/platformColors'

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

const FALLBACK_OPTIONS: CalculatorModelOption[] = [
  {
    id: 'fallback:claude-sonnet-4-6',
    name: 'claude-sonnet-4-6',
    platform: 'anthropic',
    label: 'Claude Sonnet 4.6 (Anthropic · 0.65x)',
    rate: 0.65,
    priceSummary: 'Official $3.00 / $15.00 → $1.95 / $9.75 per 1M tokens',
  },
  {
    id: 'fallback:gpt-5',
    name: 'gpt-5',
    platform: 'openai',
    label: 'GPT-5 (OpenAI · 0.7x)',
    rate: 0.7,
    priceSummary: 'Official $1.25 / $10.00 → $0.88 / $7.00 per 1M tokens',
  },
  {
    id: 'fallback:gemini-2.5-pro',
    name: 'gemini-2.5-pro',
    platform: 'gemini',
    label: 'Gemini 2.5 Pro (Gemini · 0.6x)',
    rate: 0.6,
    priceSummary: 'Official $1.25 / $10.00 → $0.75 / $6.00 per 1M tokens',
  },
  {
    id: 'fallback:deepseek-v3.2',
    name: 'deepseek-v3.2',
    platform: 'deepseek',
    label: 'DeepSeek V3.2 (DeepSeek · 0.5x)',
    rate: 0.5,
    priceSummary: 'Official $0.28 / $0.42 → $0.14 / $0.21 per 1M tokens',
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
const modelSelectId = useId()
const spendInputId = useId()

const monthlySpend = ref(200)

function formatRate(rate: number): string {
  const rounded = Math.round(rate * 100) / 100
  return String(rounded)
}

function formatPricePerM(perToken: number | null): string | null {
  if (perToken == null || !Number.isFinite(perToken)) return null
  return `$${(perToken * 1_000_000).toFixed(2)}`
}

const liveOptions = computed<CalculatorModelOption[]>(() => {
  const bestByModel = new Map<string, CalculatorModelOption>()

  for (const group of props.groups) {
    for (const model of group.models) {
      const mode = model.pricing?.billing_mode || BILLING_MODE_TOKEN
      if (mode !== BILLING_MODE_TOKEN) continue
      const rate = modelRate(model, group)
      if (!Number.isFinite(rate) || rate <= 0) continue

      const key = `${model.platform}:${model.name}`
      const existing = bestByModel.get(key)
      if (existing && existing.rate <= rate) continue

      const prices = catalogPrices(model, group)
      const baseIn = formatPricePerM(prices.base.input)
      const baseOut = formatPricePerM(prices.base.output)
      const effIn = formatPricePerM(prices.input)
      const effOut = formatPricePerM(prices.output)
      const priceSummary = baseIn && baseOut && effIn && effOut
        ? `Official ${baseIn} / ${baseOut} → ${effIn} / ${effOut} per 1M tokens`
        : ''

      bestByModel.set(key, {
        id: key,
        name: model.name,
        platform: model.platform,
        label: `${model.name} (${platformLabel(model.platform)} · ${formatRate(rate)}x)`,
        rate,
        priceSummary,
      })
    }
  }

  return [...bestByModel.values()]
    .sort((a, b) => a.rate - b.rate || a.name.localeCompare(b.name))
    .slice(0, 40)
})

const usingLiveCatalog = computed(() => liveOptions.value.length > 0)
const modelOptions = computed(() => (usingLiveCatalog.value ? liveOptions.value : FALLBACK_OPTIONS))

const selectedOptionId = ref(modelOptions.value[0]?.id ?? '')

watch(modelOptions, (options) => {
  if (!options.some(option => option.id === selectedOptionId.value)) {
    selectedOptionId.value = options[0]?.id ?? ''
  }
}, { immediate: true })

const selectedOption = computed<CalculatorModelOption>(() =>
  modelOptions.value.find(option => option.id === selectedOptionId.value) ?? modelOptions.value[0]
)

const clampedSpend = computed(() => {
  const raw = Number(monthlySpend.value)
  if (!Number.isFinite(raw)) return MIN_SPEND
  return Math.min(MAX_SPEND, Math.max(MIN_SPEND, Math.round(raw)))
})

function clampSpend() {
  monthlySpend.value = clampedSpend.value
}

const yourMonthlyCost = computed(() => Math.round(clampedSpend.value * selectedOption.value.rate * 100) / 100)
const monthlySavings = computed(() => Math.max(0, Math.round((clampedSpend.value - yourMonthlyCost.value) * 100) / 100))
const annualSavings = computed(() => Math.round(monthlySavings.value * 12 * 100) / 100)
const savingsPercent = computed(() => computeSavingsPercent(clampedSpend.value, yourMonthlyCost.value) ?? 0)

const saveBadgeText = computed(() => formatTemplatePercent(copy.value.saveBadgeTemplate, savingsPercent.value))
const rateBadgeText = computed(() => copy.value.rateBadgeTemplate.replace('{rate}', formatRate(selectedOption.value.rate)))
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
  padding: 56px 0;
  border-top: 1px solid var(--gateway-line, hsl(var(--border)));
  background: var(--gateway-surface, hsl(var(--background)));
}
.savings-shell {
  width: min(calc(100% - 2 * var(--gateway-gutter, clamp(16px, 3vw, 40px))), var(--gateway-width, 1280px));
  margin-inline: auto;
}
.savings-card {
  border: 1px solid var(--gateway-line, hsl(var(--border)));
  border-radius: 22px;
  background: var(--gateway-soft, hsl(var(--card)));
  padding: clamp(22px, 3.2vw, 38px);
  box-shadow: 0 8px 30px rgb(15 23 42 / 5%);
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
  padding: 4px 11px;
  border-radius: 999px;
  background: rgb(22 163 74 / 12%);
  color: #15803d;
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0.02em;
}
:global(.dark) .savings-eyebrow {
  background: rgb(52 211 153 / 15%);
  color: #34d399;
}
.savings-title {
  margin: 0;
  color: var(--gateway-ink, hsl(var(--foreground)));
  font-size: clamp(22px, 2.6vw, 32px);
  font-weight: 700;
  letter-spacing: -0.025em;
  line-height: 1.2;
}
.savings-subtitle {
  margin: -6px 0 0;
  color: var(--gateway-muted, hsl(var(--muted-foreground)));
  font-size: 14.5px;
  line-height: 1.65;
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
  font-weight: 600;
  color: var(--gateway-ink, hsl(var(--foreground)));
}
.savings-rate-pill {
  padding: 2px 9px;
  border-radius: 999px;
  border: 1px solid var(--gateway-line, hsl(var(--border)));
  background: var(--gateway-surface, hsl(var(--background)));
  color: var(--gateway-muted, hsl(var(--muted-foreground)));
  font-size: 12px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.savings-select {
  width: 100%;
  min-height: 44px;
  border: 1px solid var(--gateway-line, hsl(var(--border)));
  border-radius: 12px;
  background: var(--gateway-surface, hsl(var(--background)));
  color: var(--gateway-ink, hsl(var(--foreground)));
  padding: 0 14px;
  font-size: 14px;
  font-weight: 500;
  outline: none;
  transition: border-color 0.15s;
}
.savings-select:focus {
  border-color: var(--gateway-accent, hsl(var(--primary)));
}
.savings-model-prices {
  margin: 0;
  color: var(--gateway-muted, hsl(var(--muted-foreground)));
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 12px;
}
.savings-number-wrap {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: 1px solid var(--gateway-line, hsl(var(--border)));
  border-radius: 10px;
  background: var(--gateway-surface, hsl(var(--background)));
  padding: 4px 10px;
  font-size: 13px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.savings-number-input {
  width: 68px;
  border: 0;
  background: transparent;
  color: var(--gateway-ink, hsl(var(--foreground)));
  font-size: 14px;
  font-weight: 700;
  text-align: right;
  outline: none;
}
.savings-unit {
  color: var(--gateway-muted, hsl(var(--muted-foreground)));
  font-weight: 500;
}
.savings-slider {
  width: 100%;
  accent-color: var(--gateway-accent, hsl(var(--primary)));
  cursor: pointer;
}
.savings-ticks {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.savings-tick-btn {
  border: 1px solid var(--gateway-line, hsl(var(--border)));
  border-radius: 999px;
  background: var(--gateway-surface, hsl(var(--background)));
  color: var(--gateway-muted, hsl(var(--muted-foreground)));
  padding: 3px 10px;
  font-size: 12px;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
  transition: border-color 0.15s, color 0.15s, background-color 0.15s;
}
.savings-tick-btn:hover,
.savings-tick-btn.is-active {
  border-color: var(--gateway-accent, hsl(var(--primary)));
  color: var(--gateway-ink, hsl(var(--foreground)));
}
.savings-hint,
.savings-source-note {
  margin: 0;
  color: var(--gateway-muted, hsl(var(--muted-foreground)));
  font-size: 12px;
  line-height: 1.5;
}
.savings-results {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 18px;
  min-width: 0;
  border: 1px solid var(--gateway-line, hsl(var(--border)));
  border-radius: 18px;
  background: var(--gateway-surface, hsl(var(--background)));
  padding: 24px;
}
.savings-highlight {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding-bottom: 18px;
  border-bottom: 1px solid var(--gateway-line, hsl(var(--border)));
}
.savings-highlight-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}
.savings-highlight-label {
  color: var(--gateway-muted, hsl(var(--muted-foreground)));
  font-size: 13px;
  font-weight: 600;
}
.savings-percent-badge {
  display: inline-flex;
  align-items: center;
  padding: 3px 10px;
  border-radius: 999px;
  background: rgb(22 163 74 / 14%);
  color: #15803d;
  font-size: 12px;
  font-weight: 700;
}
:global(.dark) .savings-percent-badge {
  background: rgb(52 211 153 / 18%);
  color: #34d399;
}
.savings-highlight-amount {
  color: #15803d;
  font-size: clamp(32px, 4vw, 44px);
  font-weight: 800;
  letter-spacing: -0.03em;
  line-height: 1.05;
  font-variant-numeric: tabular-nums;
}
:global(.dark) .savings-highlight-amount {
  color: #34d399;
}
.savings-highlight-amount span {
  margin-inline-start: 4px;
  color: var(--gateway-muted, hsl(var(--muted-foreground)));
  font-size: 16px;
  font-weight: 500;
}
.savings-annual {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  border-radius: 12px;
  background: rgb(22 163 74 / 8%);
  padding: 10px 14px;
  font-size: 13px;
  color: var(--gateway-muted, hsl(var(--muted-foreground)));
}
.savings-annual strong {
  color: var(--gateway-ink, hsl(var(--foreground)));
  font-size: 17px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}
.savings-compare {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
  margin: 0;
}
.compare-item {
  border: 1px solid var(--gateway-line, hsl(var(--border)));
  border-radius: 14px;
  padding: 14px 16px;
}
.compare-item-accent {
  border-color: rgb(22 163 74 / 35%);
}
.compare-item dt {
  color: var(--gateway-muted, hsl(var(--muted-foreground)));
  font-size: 12px;
  font-weight: 500;
}
.compare-item dd {
  margin: 6px 0 0;
  color: var(--gateway-ink, hsl(var(--foreground)));
  font-size: 22px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}
.compare-item dd.is-struck {
  color: var(--gateway-muted, hsl(var(--muted-foreground)));
  text-decoration: line-through;
}
.compare-item dd span {
  font-size: 12px;
  font-weight: 500;
  color: var(--gateway-muted, hsl(var(--muted-foreground)));
}
.savings-standard-note {
  margin: 0;
  color: var(--gateway-muted, hsl(var(--muted-foreground)));
  font-size: 12px;
  line-height: 1.5;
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
  min-height: 44px;
  border-radius: 999px;
  padding: 0 18px;
  font-size: 14px;
  font-weight: 600;
  text-decoration: none;
  transition: transform 0.15s ease, opacity 0.15s ease, border-color 0.15s ease;
}
.savings-btn:hover {
  transform: translateY(-1px);
}
.savings-btn-primary {
  background: var(--gateway-accent, hsl(var(--primary)));
  color: hsl(var(--primary-foreground));
}
.savings-btn-secondary {
  border: 1px solid var(--gateway-line, hsl(var(--border)));
  background: var(--gateway-soft, hsl(var(--card)));
  color: var(--gateway-ink, hsl(var(--foreground)));
}
.savings-btn-secondary:hover {
  border-color: var(--gateway-accent, hsl(var(--primary)));
}
</style>
