<template>
  <div class="provider-pricing-page min-h-screen flex flex-col overflow-x-hidden">
    <PublicSiteHeader />

    <main class="provider-pricing-main flex-1 min-w-0 w-full">
      <div class="provider-pricing-shell min-w-0 w-full">
        <!-- Breadcrumb -->
        <nav
          class="provider-breadcrumb min-w-0"
          data-testid="provider-pricing-breadcrumb"
          :aria-label="t('publicSite.modelPage.breadcrumbLabel')"
        >
          <ol>
            <li>
              <RouterLink
                :to="homePath"
                @pointerenter="prefetchPath(homePath)"
                @focus="prefetchPath(homePath)"
              >{{ t('publicSite.market.home') }}</RouterLink>
            </li>
            <li aria-hidden="true" class="crumb-sep"><UIcon name="i-kubai-chevron-right" class="size-3.5" aria-hidden="true" /></li>
            <li>
              <RouterLink
                :to="catalogPath"
                @pointerenter="prefetchPath(catalogPath)"
                @focus="prefetchPath(catalogPath)"
              >{{ t('publicSite.modelPage.breadcrumbPricing') }}</RouterLink>
            </li>
            <li aria-hidden="true" class="crumb-sep"><UIcon name="i-kubai-chevron-right" class="size-3.5" aria-hidden="true" /></li>
            <li aria-current="page" class="crumb-current">
              {{ providerDisplayName || requestedSlug }}
            </li>
          </ol>
        </nav>

        <!-- Loading Skeleton -->
        <div
          v-if="loading"
          data-testid="provider-pricing-loading"
          class="provider-loading-shell"
          role="status"
          aria-live="polite"
        >
          <span class="sr-only">{{ t('common.loading') }}</span>
          <div class="provider-card" aria-hidden="true">
            <div class="provider-skeleton-bar h-6 w-48 rounded-full" />
            <div class="provider-skeleton-bar mt-4 h-9 w-3/4 rounded-lg" />
            <div class="provider-skeleton-bar mt-3 h-4 w-full max-w-2xl rounded" />
          </div>
          <div class="provider-card min-h-[280px]" aria-hidden="true">
            <div class="provider-skeleton-bar h-6 w-56 rounded" />
            <div class="provider-skeleton-bar mt-5 h-44 w-full rounded-xl" />
          </div>
        </div>

        <!-- Load Error -->
        <section
          v-else-if="loadFailed"
          data-testid="provider-pricing-error"
          class="provider-state-card"
          role="alert"
        >
          <UIcon name="i-kubai-circle-alert" class="state-icon size-7" aria-hidden="true" />
          <h1>{{ t('publicSite.modelPage.loadErrorTitle') }}</h1>
          <p>{{ t('publicSite.modelPage.loadErrorDescription') }}</p>
          <div class="state-actions">
            <button type="button" class="cta-btn cta-primary" @click="loadCatalog(true)">
              {{ t('publicSite.performance.retry') }}
            </button>
            <RouterLink :to="catalogPath" class="cta-btn cta-outline">
              {{ t('publicSite.modelPage.backToCatalog') }}
            </RouterLink>
          </div>
        </section>

        <!-- Not Found -->
        <section
          v-else-if="!providerModels.length"
          data-testid="provider-pricing-not-found"
          class="provider-state-card"
        >
          <UIcon name="i-kubai-search-x" class="state-icon size-7" aria-hidden="true" />
          <h1>{{ copy.notFoundTitle }}</h1>
          <p>{{ copy.notFoundDesc(requestedSlug) }}</p>
          <div class="state-actions">
            <RouterLink :to="catalogPath" class="cta-btn cta-primary">
              {{ t('publicSite.modelPage.backToCatalog') }}
            </RouterLink>
            <RouterLink :to="homePath" class="cta-btn cta-outline">
              {{ t('publicSite.modelPage.backToHome') }}
            </RouterLink>
          </div>
        </section>

        <!-- Matched Provider Hub -->
        <template v-else>
          <!-- Hero -->
          <header class="provider-card provider-hero min-w-0 max-w-full">
            <div class="provider-hero-top min-w-0">
              <div class="provider-hero-brand">
                <PlatformIcon :platform="catalogPlatform as GroupPlatform" size="lg" aria-hidden="true" />
              </div>
              <div class="provider-hero-copy min-w-0">
                <div class="provider-badges">
                  <span class="badge-provider">{{ providerDisplayName }}</span>
                  <span class="badge-neutral">{{ copy.modelsBadge(providerModels.length) }}</span>
                  <span v-if="maxSavingsPercent > 0" class="badge-savings" data-testid="provider-max-savings">
                    {{ copy.saveUpToBadge(maxSavingsPercent) }}
                  </span>
                  <span class="badge-neutral" data-testid="provider-verified-date">
                    {{ copy.verifiedBadge(verifiedDate) }}
                  </span>
                </div>
                <h1 class="provider-title">{{ isClaudeCode ? claudeCodeCopy.h1 : copy.h1(providerDisplayName) }}</h1>
                <p class="provider-subtitle">{{ seoDescription }}</p>
              </div>
            </div>
            <div class="provider-ctas">
              <RouterLink to="/register" class="cta-btn cta-primary">
                {{ t('publicSite.modelPage.ctaGetKey') }}
              </RouterLink>
              <RouterLink :to="catalogPath" class="cta-btn cta-secondary">
                {{ t('publicSite.modelPage.backToCatalog') }}
              </RouterLink>
              <RouterLink :to="quickstartPath" class="cta-btn cta-outline">
                {{ t('publicSite.modelPage.ctaQuickstart') }}
              </RouterLink>
            </div>
          </header>

          <!-- Claude Code Subscription vs Pay-As-You-Go Comparison -->
          <section
            v-if="isClaudeCode"
            class="provider-card min-w-0 max-w-full"
            data-testid="claude-code-sub-vs-api"
          >
            <div class="section-header">
              <h2>{{ claudeCodeCopy.subVsApiHeading }}</h2>
              <p>{{ claudeCodeCopy.subVsApiSubtitle }}</p>
            </div>
            <div class="pricing-table-scroll w-full max-w-full overflow-x-auto">
              <table class="pricing-table">
                <thead>
                  <tr>
                    <th scope="col">{{ claudeCodeCopy.colPlan }}</th>
                    <th scope="col">{{ claudeCodeCopy.colMonthly }}</th>
                    <th scope="col">{{ claudeCodeCopy.colLimits }}</th>
                    <th scope="col">{{ claudeCodeCopy.colBestFor }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr>
                    <td class="strong">{{ claudeCodeCopy.proPlan }}</td>
                    <td class="muted">{{ claudeCodeCopy.proMonthly }}</td>
                    <td class="muted">{{ claudeCodeCopy.proLimits }}</td>
                    <td class="muted">{{ claudeCodeCopy.proBestFor }}</td>
                  </tr>
                  <tr>
                    <td class="strong">{{ claudeCodeCopy.maxPlan }}</td>
                    <td class="muted">{{ claudeCodeCopy.maxMonthly }}</td>
                    <td class="muted">{{ claudeCodeCopy.maxLimits }}</td>
                    <td class="muted">{{ claudeCodeCopy.maxBestFor }}</td>
                  </tr>
                  <tr class="claude-highlight-row">
                    <td class="strong">{{ claudeCodeCopy.gatewayPlan }}</td>
                    <td><span class="savings-pill">{{ claudeCodeCopy.gatewayMonthly(maxSavingsPercent) }}</span></td>
                    <td class="strong">{{ claudeCodeCopy.gatewayLimits }}</td>
                    <td class="strong">{{ claudeCodeCopy.gatewayBestFor }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </section>

          <!-- Pricing Comparison Table -->
          <section class="provider-card min-w-0 max-w-full" data-testid="provider-pricing-table">
            <div class="section-header">
              <h2>{{ copy.tableHeading }}</h2>
              <p>{{ copy.tableHint(providerDisplayName) }}</p>
            </div>
            <div class="pricing-table-scroll w-full max-w-full overflow-x-auto">
              <table class="pricing-table">
                <thead>
                  <tr>
                    <th scope="col">{{ copy.colModel }}</th>
                    <th scope="col" class="num">{{ copy.colOfficial }}</th>
                    <th scope="col" class="num">{{ copy.colGateway }}</th>
                    <th scope="col" class="num">{{ copy.colCacheRead }}</th>
                    <th scope="col" class="num">{{ copy.colSavings }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="row in providerModels" :key="row.name">
                    <td class="model-cell">
                      <RouterLink
                        :to="modelDetailPath(row.name)"
                        class="model-link"
                        @pointerenter="prefetchPath(modelDetailPath(row.name))"
                        @focus="prefetchPath(modelDetailPath(row.name))"
                      >
                        <span class="mono">{{ row.name }}</span>
                        <UIcon name="i-kubai-arrow-up-right" class="size-3.5 shrink-0" aria-hidden="true" />
                      </RouterLink>
                      <span class="group-sub">{{ row.groupName }} · {{ row.rate }}x</span>
                    </td>
                    <td class="num muted">
                      <template v-if="row.isToken">
                        {{ formatPair(row.officialInput, row.officialOutput) }}
                      </template>
                      <template v-else>
                        {{ formatUnit(row.baseRequest, row.mode) }}
                      </template>
                    </td>
                    <td class="num strong">
                      <template v-if="row.isToken">
                        {{ formatPair(row.input, row.output) }}
                      </template>
                      <template v-else>
                        {{ formatUnit(row.request, row.mode) }}
                      </template>
                    </td>
                    <td class="num">
                      {{ row.cache != null ? formatCatalogPrice(row.cache, 1_000_000) : '—' }}
                    </td>
                    <td class="num">
                      <span v-if="row.savingsPct > 0" class="savings-pill">
                        {{ copy.saveCell(row.savingsPct) }}
                      </span>
                      <span v-else class="muted">—</span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
            <p class="rates-footnote">{{ copy.ratesNote(verifiedDate) }}</p>
          </section>

          <!-- Monthly Workload Cost Calculator -->
          <section
            v-if="tokenModels.length"
            class="provider-card min-w-0 max-w-full"
            data-testid="provider-cost-calculator"
          >
            <div class="section-header">
              <h2>{{ copy.calcHeading }}</h2>
              <p>{{ copy.calcSubtitle }}</p>
            </div>
            <div class="calc-grid">
              <div class="calc-controls">
                <label class="calc-field">
                  <span>{{ copy.calcModelLabel }}</span>
                  <select v-model="calcModelName" class="calc-select" data-testid="calc-model-select">
                    <option v-for="m in tokenModels" :key="m.name" :value="m.name">
                      {{ m.name }}
                    </option>
                  </select>
                </label>
                <label class="calc-field">
                  <span>{{ copy.calcInputLabel }}: <strong>{{ calcInputMillions }}M</strong></span>
                  <input
                    v-model.number="calcInputMillions"
                    type="range"
                    min="1"
                    max="500"
                    step="1"
                    class="calc-range"
                    data-testid="calc-input-range"
                  />
                </label>
                <label class="calc-field">
                  <span>{{ copy.calcOutputLabel }}: <strong>{{ calcOutputMillions }}M</strong></span>
                  <input
                    v-model.number="calcOutputMillions"
                    type="range"
                    min="1"
                    max="200"
                    step="1"
                    class="calc-range"
                    data-testid="calc-output-range"
                  />
                </label>
                <label v-if="activeCalcModel?.cache != null" class="calc-field">
                  <span>{{ copy.calcCacheLabel }}: <strong>{{ calcCachePct }}%</strong></span>
                  <input
                    v-model.number="calcCachePct"
                    type="range"
                    min="0"
                    max="90"
                    step="5"
                    class="calc-range"
                  />
                </label>
              </div>
              <div class="calc-summary">
                <div class="calc-tile">
                  <span class="calc-tile-label">{{ copy.calcOfficialTotal }}</span>
                  <strong class="calc-tile-value muted" data-testid="calc-official-cost">
                    ${{ formatMoney(calcOfficialMonthly) }} <small>{{ copy.calcPerMonth }}</small>
                  </strong>
                </div>
                <div class="calc-tile calc-tile-accent">
                  <span class="calc-tile-label">{{ copy.calcGatewayTotal }}</span>
                  <strong class="calc-tile-value" data-testid="calc-gateway-cost">
                    ${{ formatMoney(calcGatewayMonthly) }} <small>{{ copy.calcPerMonth }}</small>
                  </strong>
                </div>
                <div v-if="calcMonthlySavings > 0" class="calc-tile calc-tile-savings">
                  <span class="calc-tile-label">{{ copy.calcMonthlySavings }}</span>
                  <strong class="calc-tile-value savings" data-testid="calc-monthly-savings">
                    ${{ formatMoney(calcMonthlySavings) }} <small>({{ calcSavingsPct }}%)</small>
                  </strong>
                </div>
                <p v-if="isClaudeCode" class="claude-verdict-note" data-testid="claude-code-verdict">
                  {{ claudeCodeVerdict }}
                </p>
              </div>
            </div>
          </section>

          <!-- Quick API Setup -->
          <section class="provider-card min-w-0 max-w-full" data-testid="provider-api-setup">
            <div class="section-header">
              <h2>{{ copy.setupHeading }}</h2>
              <p>{{ copy.setupSubtitle }}</p>
            </div>
            <div class="snippet-tabs" role="tablist">
              <button
                v-if="isClaudeCode || catalogPlatform === 'anthropic'"
                type="button"
                role="tab"
                :aria-selected="setupTab === 'claude-code'"
                :class="['snippet-tab', { active: setupTab === 'claude-code' }]"
                @click="setupTab = 'claude-code'"
              >{{ claudeCodeCopy.envTabLabel }}</button>
              <button
                type="button"
                role="tab"
                :aria-selected="setupTab === 'curl'"
                :class="['snippet-tab', { active: setupTab === 'curl' }]"
                @click="setupTab = 'curl'"
              >cURL</button>
              <button
                type="button"
                role="tab"
                :aria-selected="setupTab === 'python'"
                :class="['snippet-tab', { active: setupTab === 'python' }]"
                @click="setupTab = 'python'"
              >Python (OpenAI SDK)</button>
            </div>
            <div class="code-box">
              <div class="code-box-head">
                <span class="mono text-xs">{{ setupSnippetLabel }}</span>
                <button type="button" class="copy-btn" @click="copyCode(activeSnippet)">
                  <UIcon v-if="copied" name="i-kubai-check" class="size-3.5" aria-hidden="true" />
                  <UIcon v-else name="i-kubai-copy" class="size-3.5" aria-hidden="true" />
                  {{ copied ? copy.copied : copy.copySnippet }}
                </button>
              </div>
              <pre class="code-pre"><code>{{ activeSnippet }}</code></pre>
            </div>
          </section>

          <!-- Claude Code FAQ -->
          <section
            v-if="isClaudeCode"
            class="provider-card min-w-0 max-w-full"
            data-testid="claude-code-faq"
          >
            <div class="section-header">
              <h2>{{ claudeCodeCopy.faqHeading }}</h2>
            </div>
            <div class="faq-list">
              <article v-for="item in claudeCodeCopy.faqs" :key="item.q" class="faq-item">
                <h3>{{ item.q }}</h3>
                <p>{{ item.a }}</p>
              </article>
            </div>
          </section>

          <!-- Other Provider Pricing Hubs -->
          <section
            v-if="otherProviders.length"
            class="provider-card min-w-0 max-w-full"
            data-testid="other-provider-hubs"
          >
            <div class="section-header">
              <h2>{{ copy.otherHubsHeading }}</h2>
              <p>{{ copy.otherHubsSubtitle }}</p>
            </div>
            <div class="other-hubs-grid">
              <RouterLink
                v-for="hub in otherProviders"
                :key="hub.slug"
                :to="providerPricingPath(hub.slug, locale)"
                class="hub-card"
                @pointerenter="prefetchPath(providerPricingPath(hub.slug, locale))"
                @focus="prefetchPath(providerPricingPath(hub.slug, locale))"
              >
                <div class="hub-card-top">
                  <PlatformIcon :platform="providerCatalogPlatform(hub.slug) as GroupPlatform" size="sm" aria-hidden="true" />
                  <strong>{{ hub.displayName }}</strong>
                </div>
                <div class="hub-card-meta">
                  <span>{{ copy.modelsBadge(hub.modelCount) }}</span>
                  <span v-if="hub.maxSavings > 0" class="savings-pill">{{ copy.saveUpToBadge(hub.maxSavings) }}</span>
                </div>
              </RouterLink>
            </div>
          </section>

          <!-- Cross-Links: Comparisons & Coding Tool Guides -->
          <section class="provider-card min-w-0 max-w-full" data-testid="pricing-growth-crosslinks">
            <div class="section-header">
              <h2>{{ isZh ? '热门竞品替代与编程工具接入指南' : 'Comparisons & Coding Tool Setup Guides' }}</h2>
            </div>
            <div class="crosslinks-strip">
              <RouterLink
                v-if="canonicalSlug === 'deepseek'"
                to="/blog/cheapest-deepseek-api-providers-2026"
                class="crosslink-pill"
              >
                {{ isZh ? '最便宜 DeepSeek API 对比' : 'Cheapest DeepSeek API Comparison' }}
              </RouterLink>
              <RouterLink
                v-if="canonicalSlug === 'deepseek'"
                to="/blog/how-to-buy-deepseek-api-credits"
                class="crosslink-pill"
              >
                {{ isZh ? 'DeepSeek API 充值购买教程' : 'How to Buy DeepSeek API Credits' }}
              </RouterLink>
              <RouterLink :to="comparePath('openrouter', locale)" class="crosslink-pill">
                OpenRouter Alternatives
              </RouterLink>
              <RouterLink v-if="!isClaudeCode" :to="providerPricingPath('claude-code', locale)" class="crosslink-pill">
                Claude Code API Pricing
              </RouterLink>
              <RouterLink :to="guidePath('claude-code', locale)" class="crosslink-pill">
                Claude Code Custom API
              </RouterLink>
              <RouterLink :to="guidePath('codex', locale)" class="crosslink-pill">
                Codex Custom API
              </RouterLink>
              <RouterLink :to="guidePath('opencode', locale)" class="crosslink-pill">
                OpenCode API Provider
              </RouterLink>
              <RouterLink :to="guidePath('cline', locale)" class="crosslink-pill">
                Cline Custom API
              </RouterLink>
              <RouterLink :to="guidePath('roo-code', locale)" class="crosslink-pill">
                Roo Code Custom API
              </RouterLink>
            </div>
          </section>
        </template>
      </div>
    </main>

    <PublicSiteFooter />
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import PublicSiteHeader from '@/components/public/PublicSiteHeader.vue'
import PublicSiteFooter from '@/components/public/PublicSiteFooter.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import {
  catalogPrices,
  computeSavingsPercent,
  formatCatalogPrice,
  modelRate,
  unitPriceSuffixKey,
} from '@/components/modelPlaza/catalogPricing'
import { getModelPlaza, type ModelPlazaResponse } from '@/api/modelPlaza'
import { buildGatewayUrl } from '@/api/url'
import { BILLING_MODE_TOKEN } from '@/constants/channel'
import { isLocaleCode, localizedPublicPath } from '@/i18n/localeConfig'
import { useClipboard } from '@/composables/useClipboard'
import { prefetchPath } from '@/composables/useRoutePrefetch'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useOptionalPublicCacheStore } from '@/stores/publicCache'
import type { GroupPlatform } from '@/types'
import { platformLabel } from '@/utils/platformColors'
import { indexablePublicQuery, writePageHead } from '@/utils/publicSeo'
import {
  getClaudeCodePricingCopy,
  getProviderPricingCopy,
  normalizeProviderSlug,
  providerCatalogPlatform,
  providerHubDisplayName,
  providerPricingPath,
} from '@/utils/providerPricing'
import { comparePath, guidePath, isChineseLocale } from '@/data/seoGrowthHubs'

const { t, locale } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const authStore = useAuthStore()
const publicCache = useOptionalPublicCacheStore()
const { copyToClipboard } = useClipboard()

const initialCached = publicCache?.peekModelPlaza(locale.value) ?? null
const data = ref<ModelPlazaResponse | null>(initialCached)
const loading = ref(!initialCached)
const loadFailed = ref(false)
const setupTab = ref<'claude-code' | 'curl' | 'python'>('curl')
const copied = ref(false)
let copyTimer: ReturnType<typeof setTimeout> | undefined
let currentRequest: AbortController | undefined

const calcModelName = ref('')
const calcInputMillions = ref(20)
const calcOutputMillions = ref(5)
const calcCachePct = ref(30)

const viewer = computed(() => (authStore.isAuthenticated ? authStore.user?.id ?? true : null))
const settings = computed(() => appStore.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || appStore.siteName.trim() || 'Sub2API')
const copy = computed(() => getProviderPricingCopy(locale.value))
const claudeCodeCopy = computed(() => getClaudeCodePricingCopy(locale.value))
const isZh = computed(() => isChineseLocale(locale.value))
const verifiedDate = computed(() => new Date().toISOString().slice(0, 10))

const requestedSlug = computed(() => {
  const raw = route.params.provider
  return Array.isArray(raw) ? raw.join('/') : typeof raw === 'string' ? raw.trim() : ''
})
const canonicalSlug = computed(() => normalizeProviderSlug(requestedSlug.value))
const isClaudeCode = computed(() => canonicalSlug.value === 'claude-code')
const catalogPlatform = computed(() => providerCatalogPlatform(canonicalSlug.value))
const providerDisplayName = computed(() =>
  providerHubDisplayName(canonicalSlug.value, catalogPlatform.value ? platformLabel(catalogPlatform.value) : '')
)

watch(
  isClaudeCode,
  (active) => {
    if (active) {
      setupTab.value = 'claude-code'
      calcCachePct.value = 70
    } else if (setupTab.value === 'claude-code' && catalogPlatform.value !== 'anthropic') {
      setupTab.value = 'curl'
    }
  },
  { immediate: true },
)

const homePath = computed(() => localizedPublicPath('/home', locale.value))
const catalogPath = computed(() => localizedPublicPath('/model-plaza', locale.value))
const quickstartPath = computed(() => localizedPublicPath('/quickstart', locale.value))

function modelDetailPath(modelName: string) {
  return localizedPublicPath(`/models/${encodeURIComponent(modelName)}`, locale.value)
}

interface ProviderModelRow {
  name: string
  platform: string
  groupName: string
  rate: number
  mode: string
  isToken: boolean
  input: number | null
  output: number | null
  cache: number | null
  officialInput: number | null
  officialOutput: number | null
  officialCache: number | null
  request: number | null
  baseRequest: number | null
  savingsPct: number
}

const groups = computed(() => (data.value?.groups ?? []).filter((g) => !g.is_exclusive))

const providerModels = computed<ProviderModelRow[]>(() => {
  if (!catalogPlatform.value || !groups.value.length) return []
  const bestByModel = new Map<string, ProviderModelRow>()
  for (const group of groups.value) {
    for (const model of group.models) {
      if (normalizeProviderSlug(model.platform) !== catalogPlatform.value) continue
      const prices = catalogPrices(model, group)
      const rate = modelRate(model, group)
      const isToken = prices.mode === BILLING_MODE_TOKEN
      const officialInput = model.official_pricing?.input_price ?? prices.base.input
      const officialOutput = model.official_pricing?.output_price ?? prices.base.output
      const officialCache = model.official_pricing?.cache_read_price ?? prices.base.cache
      const savingsPct = isToken
        ? (computeSavingsPercent(officialInput, prices.input)
          ?? computeSavingsPercent(officialOutput, prices.output)
          ?? 0)
        : (computeSavingsPercent(prices.base.request, prices.request) ?? 0)
      const candidate: ProviderModelRow = {
        name: model.name,
        platform: model.platform,
        groupName: group.name,
        rate,
        mode: prices.mode,
        isToken,
        input: prices.input,
        output: prices.output,
        cache: prices.cache,
        officialInput,
        officialOutput,
        officialCache,
        request: prices.request,
        baseRequest: prices.base.request,
        savingsPct,
      }
      const existing = bestByModel.get(model.name)
      if (!existing || isCheaperRow(candidate, existing)) {
        bestByModel.set(model.name, candidate)
      }
    }
  }
  return [...bestByModel.values()].sort((a, b) => a.name.toLowerCase().localeCompare(b.name.toLowerCase()))
})

function isCheaperRow(a: ProviderModelRow, b: ProviderModelRow): boolean {
  const aKey = a.isToken ? (a.input ?? a.output ?? Number.POSITIVE_INFINITY) : (a.request ?? Number.POSITIVE_INFINITY)
  const bKey = b.isToken ? (b.input ?? b.output ?? Number.POSITIVE_INFINITY) : (b.request ?? Number.POSITIVE_INFINITY)
  if (aKey !== bKey) return aKey < bKey
  return a.rate < b.rate
}

const tokenModels = computed(() =>
  providerModels.value.filter((m) => m.isToken && (m.input != null || m.output != null))
)

watch(
  tokenModels,
  (list) => {
    if (!list.length) {
      calcModelName.value = ''
      return
    }
    if (!list.some((m) => m.name === calcModelName.value)) {
      const preferred = isClaudeCode.value
        ? list.find((m) => m.name === 'claude-sonnet-5-5') ?? list.find((m) => m.name.includes('sonnet'))
        : undefined
      calcModelName.value = preferred?.name ?? list[0].name
    }
  },
  { immediate: true },
)

const activeCalcModel = computed(() =>
  tokenModels.value.find((m) => m.name === calcModelName.value) ?? tokenModels.value[0] ?? null
)

function computeMonthlyCost(
  inputPerToken: number | null,
  outputPerToken: number | null,
  cachePerToken: number | null,
): number {
  const inM = Math.max(0, calcInputMillions.value)
  const outM = Math.max(0, calcOutputMillions.value)
  const cacheShare = cachePerToken != null ? Math.min(90, Math.max(0, calcCachePct.value)) / 100 : 0
  const uncachedIn = inM * (1 - cacheShare)
  const cachedIn = inM * cacheShare
  return (
    uncachedIn * (inputPerToken ?? 0) * 1_000_000
    + cachedIn * (cachePerToken ?? inputPerToken ?? 0) * 1_000_000
    + outM * (outputPerToken ?? 0) * 1_000_000
  )
}

const calcOfficialMonthly = computed(() => {
  const m = activeCalcModel.value
  if (!m) return 0
  return computeMonthlyCost(m.officialInput, m.officialOutput, m.officialCache)
})
const calcGatewayMonthly = computed(() => {
  const m = activeCalcModel.value
  if (!m) return 0
  return computeMonthlyCost(m.input, m.output, m.cache)
})
const calcMonthlySavings = computed(() => Math.max(0, calcOfficialMonthly.value - calcGatewayMonthly.value))
const calcSavingsPct = computed(() =>
  calcOfficialMonthly.value > 0
    ? Math.round((calcMonthlySavings.value / calcOfficialMonthly.value) * 100)
    : 0
)

const maxSavingsPercent = computed(() =>
  providerModels.value.reduce((max, row) => Math.max(max, row.savingsPct), 0)
)
const lowestInputPer1M = computed(() => {
  let min: number | null = null
  for (const row of providerModels.value) {
    if (row.input != null && row.input > 0 && (min == null || row.input < min)) {
      min = row.input
    }
  }
  if (min == null) return ''
  const scaled = Number((min * 1_000_000).toPrecision(12))
  return scaled >= 0.01 ? scaled.toFixed(2) : scaled.toFixed(4).replace(/0+$/, '').replace(/\.$/, '')
})

const seoTitle = computed(() => {
  if (isClaudeCode.value) {
    return claudeCodeCopy.value.title(maxSavingsPercent.value)
  }
  const p = providerDisplayName.value
  return maxSavingsPercent.value > 0
    ? copy.value.titleWithSavings(p, maxSavingsPercent.value)
    : copy.value.titlePlain(p)
})

const seoDescription = computed(() => {
  if (isClaudeCode.value) {
    return claudeCodeCopy.value.description(maxSavingsPercent.value, lowestInputPer1M.value)
  }
  const p = providerDisplayName.value
  const count = providerModels.value.length
  return maxSavingsPercent.value > 0 && lowestInputPer1M.value
    ? copy.value.descWithSavings(p, count, maxSavingsPercent.value, lowestInputPer1M.value)
    : copy.value.descPlain(p, count)
})

const claudeCodeVerdict = computed(() => {
  const cost = formatMoney(calcGatewayMonthly.value)
  if (calcGatewayMonthly.value < 20) return claudeCodeCopy.value.verdictUnderPro(cost)
  if (calcGatewayMonthly.value < 100) return claudeCodeCopy.value.verdictBetweenProAndMax(cost)
  return claudeCodeCopy.value.verdictAboveMax(cost)
})

const otherProviders = computed(() => {
  const map = new Map<string, { slug: string; displayName: string; models: Set<string>; maxSavings: number }>()
  for (const group of groups.value) {
    for (const model of group.models) {
      const slug = normalizeProviderSlug(model.platform)
      if (!slug || slug === canonicalSlug.value) continue
      const prices = catalogPrices(model, group)
      const isToken = prices.mode === BILLING_MODE_TOKEN
      const officialIn = model.official_pricing?.input_price ?? prices.base.input
      const pct = isToken
        ? (computeSavingsPercent(officialIn, prices.input) ?? 0)
        : (computeSavingsPercent(prices.base.request, prices.request) ?? 0)
      let entry = map.get(slug)
      if (!entry) {
        entry = {
          slug,
          displayName: providerHubDisplayName(slug, platformLabel(slug)),
          models: new Set(),
          maxSavings: 0,
        }
        map.set(slug, entry)
      }
      entry.models.add(model.name)
      if (pct > entry.maxSavings) entry.maxSavings = pct
    }
  }
  return [...map.values()]
    .map((item) => ({
      slug: item.slug,
      displayName: item.displayName,
      modelCount: item.models.size,
      maxSavings: item.maxSavings,
    }))
    .sort((a, b) => a.slug.localeCompare(b.slug))
})

const gatewayOrigin = computed(() => {
  const configured = settings.value?.api_base_url?.trim()
  if (configured) return configured.replace(/\/+$/, '')
  return buildGatewayUrl('').replace(/\/+$/, '')
})

const sampleModelName = computed(() => {
  if (isClaudeCode.value) {
    return providerModels.value.find((m) => m.name === 'claude-sonnet-5-5')?.name ?? providerModels.value[0]?.name ?? 'claude-sonnet-5-5'
  }
  return providerModels.value[0]?.name || 'model-id'
})

const setupSnippetLabel = computed(() => {
  if (setupTab.value === 'claude-code') return 'macOS/Linux & Windows PowerShell'
  if (setupTab.value === 'python') return 'openai_client.py'
  return 'POST /v1/chat/completions'
})

const activeSnippet = computed(() => {
  const base = gatewayOrigin.value
  const model = sampleModelName.value
  if (setupTab.value === 'claude-code') {
    return `# macOS / Linux
export ANTHROPIC_BASE_URL="${base}"
export ANTHROPIC_AUTH_TOKEN="sk-your-openmo-api-key"
export ANTHROPIC_MODEL="${model}"
claude

# Windows PowerShell
$env:ANTHROPIC_BASE_URL="${base}"
$env:ANTHROPIC_AUTH_TOKEN="sk-your-openmo-api-key"
$env:ANTHROPIC_MODEL="${model}"
claude`
  }
  if (setupTab.value === 'python') {
    return `from openai import OpenAI

client = OpenAI(
    api_key="YOUR_API_KEY",
    base_url="${base}/v1",
)

resp = client.chat.completions.create(
    model="${model}",
    messages=[{"role": "user", "content": "Hello!"}],
)
print(resp.choices[0].message.content)`
  }
  return `curl ${base}/v1/chat/completions \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{"model":"${model}","messages":[{"role":"user","content":"Hello!"}]}'`
})

function formatPair(input: number | null, output: number | null): string {
  const inStr = input != null ? formatCatalogPrice(input, 1_000_000) : '—'
  const outStr = output != null ? formatCatalogPrice(output, 1_000_000) : '—'
  return `${inStr} / ${outStr}`
}

function formatUnit(price: number | null, mode: string): string {
  if (price == null) return '—'
  return `${formatCatalogPrice(price, 1)}${t(unitPriceSuffixKey(mode))}`
}

function formatMoney(value: number): string {
  if (value >= 100) return value.toFixed(0)
  if (value >= 1) return value.toFixed(2)
  return value.toFixed(3)
}

async function copyCode(text: string) {
  if (!(await copyToClipboard(text))) return
  copied.value = true
  if (copyTimer) clearTimeout(copyTimer)
  copyTimer = setTimeout(() => {
    copied.value = false
  }, 2000)
}

async function loadCatalog(force = false) {
  currentRequest?.abort()
  const request = new AbortController()
  currentRequest = request
  const cached = !force ? (publicCache?.peekModelPlaza(locale.value) ?? null) : null
  if (cached) {
    data.value = cached
    loading.value = false
    loadFailed.value = false
  } else {
    loading.value = true
    loadFailed.value = false
  }
  try {
    const response = publicCache
      ? await publicCache.getModelPlaza({
          locale: locale.value,
          signal: request.signal,
          force,
          onUpdate: (fresh) => {
            if (!request.signal.aborted) {
              data.value = fresh
              loadFailed.value = false
            }
          },
        })
      : await getModelPlaza({ signal: request.signal })
    if (!request.signal.aborted) data.value = response
  } catch {
    if (!request.signal.aborted && !data.value) loadFailed.value = true
  } finally {
    if (!request.signal.aborted) loading.value = false
  }
}

watch(
  [locale, viewer],
  ([, account], previous) => {
    if (previous && previous[1] !== account) data.value = null
    void loadCatalog()
  },
  { immediate: true },
)

watch(
  [
    providerModels,
    loading,
    loadFailed,
    locale,
    siteName,
    () => appStore.siteLogo,
    () => appStore.cachedPublicSettings,
    () => appStore.backendModeEnabled,
    () => route.fullPath,
  ],
  ([models, busy, failed]) => {
    if (route.name !== 'ProviderPricing' || busy) return
    const currentSiteName = siteName.value
    const restricted =
      appStore.backendModeEnabled
      || settings.value?.model_plaza_require_auth === true
      || settings.value?.model_plaza_enabled === false

    if (models.length && canonicalSlug.value && !failed && !restricted && indexablePublicQuery(route.query)) {
      const activeLocale = isLocaleCode(locale.value) ? locale.value : undefined
      const urlLocale = isLocaleCode(route.query.lang) ? route.query.lang : undefined
      const origin = typeof window !== 'undefined' ? window.location.origin : ''
      const langSuffix = urlLocale && urlLocale !== 'en' ? `?lang=${encodeURIComponent(urlLocale)}` : ''
      writePageHead({
        title: `${seoTitle.value} · ${currentSiteName}`,
        description: seoDescription.value,
        siteName: currentSiteName,
        siteLogo: appStore.siteLogo,
        supportEmail: settings.value?.support_email,
        supportDiscordUrl: settings.value?.support_discord_url,
        path: `/pricing/${encodeURIComponent(canonicalSlug.value)}`,
        type: 'CollectionPage',
        locale: activeLocale,
        urlLocale,
        translated: true,
        providerPricing: {
          providerName: providerDisplayName.value,
          models: models.map((m) => ({
            name: m.name,
            url: `${origin}/models/${encodeURIComponent(m.name)}${langSuffix}`,
          })),
        },
        faqItems: isClaudeCode.value ? claudeCodeCopy.value.faqs : undefined,
        noIndex: false,
      })
      return
    }

    writePageHead({
      title: `${copy.value.notFoundTitle} · ${currentSiteName}`,
      siteName: currentSiteName,
      noIndex: true,
    })
  },
  { immediate: true, flush: 'post' },
)

onMounted(() => {
  if (!appStore.publicSettingsLoaded) {
    void appStore.fetchPublicSettings()
  }
})

onBeforeUnmount(() => {
  currentRequest?.abort()
  if (copyTimer) clearTimeout(copyTimer)
})
</script>

<style scoped>
.provider-pricing-page {
  --detail-bg: var(--app-page-bg);
  --detail-card: var(--ui-bg);
  --detail-ink: var(--ui-text-highlighted);
  --detail-text: var(--ui-text);
  --detail-muted: var(--ui-text-muted);
  --detail-border: var(--ui-border);
  --detail-border-muted: var(--ui-border-muted);
  --detail-border-accented: var(--ui-border-accented);
  --detail-subtle: var(--ui-bg-muted);
  --detail-elevated: var(--ui-bg-elevated);
  --detail-accent: var(--ui-primary);
  --detail-accent-soft: color-mix(in oklab, var(--ui-primary) 10%, var(--ui-bg));
  --detail-success: var(--ui-success);
  --detail-success-soft: color-mix(in oklab, var(--ui-success) 12%, transparent);
  background: var(--detail-bg);
  color: var(--detail-ink);
}

.provider-pricing-shell {
  max-width: 1180px;
  margin: 0 auto;
  padding: clamp(20px, 3.5vw, 40px) 20px 64px;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 20px;
}

.provider-breadcrumb ol {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin: 0;
  padding: 0;
  list-style: none;
  font-size: 13px;
  color: var(--detail-muted);
}

.provider-breadcrumb a {
  color: var(--detail-muted);
  text-decoration: none;
  transition: color 0.15s ease;
}

.provider-breadcrumb a:hover {
  color: var(--detail-accent);
}

.crumb-sep {
  display: inline-flex;
  align-items: center;
  opacity: 0.6;
}

.crumb-current {
  color: var(--detail-ink);
  font-weight: 500;
}

.provider-card,
.provider-state-card {
  border: 1px solid var(--detail-border);
  border-radius: var(--radius-card, 18px);
  background: var(--detail-card);
  box-shadow: none;
  padding: clamp(20px, 3vw, 32px);
}

.provider-state-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: 12px;
  padding: 48px 24px;
}

.state-icon {
  color: var(--detail-muted);
}

.state-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 8px;
}

.provider-hero-top {
  display: flex;
  align-items: flex-start;
  gap: 18px;
}

.provider-hero-brand {
  width: 60px;
  height: 60px;
  flex: none;
  display: grid;
  place-items: center;
  border: 1px solid var(--detail-border);
  border-radius: 16px;
  background: var(--detail-subtle);
}

.provider-hero-copy {
  flex: 1;
}

.provider-badges {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.badge-provider,
.badge-neutral,
.badge-savings {
  display: inline-flex;
  align-items: center;
  padding: 3px 10px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.badge-provider {
  background: var(--detail-accent-soft);
  color: var(--detail-accent);
}

.badge-neutral {
  border: 1px solid var(--detail-border);
  background: var(--detail-subtle);
  color: var(--detail-muted);
}

.badge-savings {
  background: var(--detail-success-soft);
  color: var(--detail-success);
}

.provider-title {
  margin: 12px 0 0;
  font-size: clamp(1.55rem, 3vw, 2.25rem);
  font-weight: 700;
  line-height: 1.2;
  letter-spacing: -0.03em;
}

.provider-subtitle {
  margin: 12px 0 0;
  max-width: 72ch;
  color: var(--detail-muted);
  font-size: 14.5px;
  line-height: 1.65;
}

.provider-ctas {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 22px;
  padding-top: 20px;
  border-top: 1px solid var(--detail-border);
}

.cta-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 42px;
  padding: 9px 18px;
  border: 1px solid transparent;
  border-radius: var(--radius-control, 10px);
  font-size: 14px;
  font-weight: 600;
  text-decoration: none;
  box-shadow: none;
  cursor: pointer;
  transition: background-color 0.15s ease, border-color 0.15s ease, color 0.15s ease, opacity 0.15s ease;
}

.cta-primary {
  background: var(--detail-accent);
  color: var(--ui-text-inverted);
}

.cta-primary:hover {
  opacity: 0.9;
}

.cta-secondary {
  border-color: color-mix(in oklab, var(--detail-accent) 36%, var(--detail-border));
  background: var(--detail-accent-soft);
  color: var(--detail-accent);
}

.cta-secondary:hover {
  border-color: var(--detail-accent);
  background: color-mix(in oklab, var(--ui-primary) 16%, var(--ui-bg));
}

.cta-outline {
  border-color: var(--detail-border-accented);
  background: var(--detail-card);
  color: var(--detail-ink);
}

.cta-outline:hover {
  background: var(--detail-elevated);
}

.section-header {
  margin-bottom: 18px;
}

.section-header h2 {
  margin: 0;
  font-size: 1.25rem;
  font-weight: 650;
  letter-spacing: -0.02em;
}

.section-header p {
  margin: 6px 0 0;
  color: var(--detail-muted);
  font-size: 13.5px;
}

.pricing-table-scroll {
  border: 1px solid var(--detail-border);
  border-radius: var(--radius-control, 12px);
}

.pricing-table {
  width: 100%;
  min-width: 600px;
  border-collapse: collapse;
  text-align: left;
  font-size: 13.5px;
}

.pricing-table thead {
  background: var(--detail-subtle);
  color: var(--detail-muted);
}

.pricing-table th,
.pricing-table td {
  padding: 12px 14px;
  border-top: 1px solid var(--detail-border-muted);
}

.pricing-table thead th {
  border-top: 0;
  border-bottom: 1px solid var(--detail-border);
  font-weight: 600;
}

.pricing-table tbody tr:first-child td {
  border-top: 0;
}

.pricing-table tbody tr:hover {
  background: color-mix(in oklab, var(--detail-elevated) 50%, transparent);
}

.pricing-table .num {
  text-align: right;
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
}

.pricing-table .muted {
  color: var(--detail-muted);
}

.pricing-table .strong {
  font-weight: 600;
  color: var(--detail-ink);
}

.model-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.model-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--detail-accent);
  font-weight: 600;
  text-decoration: none;
}

.model-link:hover {
  text-decoration: underline;
}

.group-sub {
  font-size: 12px;
  color: var(--detail-muted);
  font-variant-numeric: tabular-nums;
}

.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}

.savings-pill {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  background: var(--detail-success-soft);
  color: var(--detail-success);
}

.rates-footnote {
  margin: 14px 0 0;
  font-size: 12.5px;
  color: var(--detail-muted);
}

.calc-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.15fr) minmax(0, 0.85fr);
  gap: 20px;
  align-items: start;
}

.calc-controls {
  display: grid;
  gap: 14px;
}

.calc-field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 13px;
  color: var(--detail-muted);
}

.calc-field strong {
  color: var(--detail-ink);
  font-variant-numeric: tabular-nums;
}

.calc-select {
  width: 100%;
  padding: 9px 12px;
  border: 1px solid var(--app-control-border, var(--detail-border-accented));
  border-radius: var(--radius-control, 10px);
  background: var(--detail-card);
  color: var(--detail-ink);
  font-size: 13.5px;
  box-shadow: none;
}

.calc-range {
  width: 100%;
  accent-color: var(--detail-accent);
}

.calc-summary {
  display: grid;
  gap: 12px;
}

.calc-tile {
  padding: 14px 16px;
  border: 1px solid var(--detail-border);
  border-radius: var(--radius-control, 12px);
  background: var(--detail-subtle);
  box-shadow: none;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.calc-tile-accent {
  border-color: color-mix(in oklab, var(--detail-accent) 42%, var(--detail-border));
  background: var(--detail-accent-soft);
}

.calc-tile-savings {
  border-color: color-mix(in oklab, var(--detail-success) 32%, var(--detail-border));
  background: var(--detail-success-soft);
}

.calc-tile-label {
  font-size: 12px;
  color: var(--detail-muted);
}

.calc-tile-value {
  font-size: 1.35rem;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  color: var(--detail-ink);
}

.calc-tile-value.muted {
  color: var(--detail-muted);
  text-decoration: line-through;
}

.calc-tile-value.savings {
  color: var(--detail-success);
}

.calc-tile-value small {
  font-size: 0.78rem;
  font-weight: 500;
}

.snippet-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 12px;
}

.snippet-tab {
  padding: 6px 14px;
  border: 1px solid var(--detail-border);
  border-radius: 999px;
  background: var(--detail-subtle);
  color: var(--detail-muted);
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 0.15s ease, border-color 0.15s ease, color 0.15s ease;
}

.snippet-tab:hover {
  background: var(--detail-elevated);
  color: var(--detail-ink);
}

.snippet-tab.active {
  border-color: color-mix(in oklab, var(--detail-accent) 45%, var(--detail-border));
  background: var(--detail-accent-soft);
  color: var(--detail-accent);
}

.code-box {
  border: 1px solid var(--detail-border);
  border-radius: var(--radius-control, 12px);
  background: var(--detail-subtle);
  color: var(--detail-ink);
  overflow: hidden;
}

.code-box-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 10px 14px;
  border-bottom: 1px solid var(--detail-border);
  background: var(--detail-elevated);
  color: var(--detail-muted);
}

.copy-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  border-radius: 8px;
  border: 1px solid var(--detail-border-accented);
  background: var(--detail-card);
  color: var(--detail-text);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition: background-color 0.15s ease, color 0.15s ease, border-color 0.15s ease;
}

.copy-btn:hover {
  background: var(--detail-elevated);
  color: var(--detail-ink);
}

.code-pre {
  margin: 0;
  padding: 14px 16px;
  overflow-x: auto;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12.5px;
  line-height: 1.6;
}

.other-hubs-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(210px, 1fr));
  gap: 12px;
}

.hub-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 14px 16px;
  border: 1px solid var(--detail-border);
  border-radius: var(--radius-control, 12px);
  background: var(--detail-subtle);
  color: var(--detail-ink);
  text-decoration: none;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.hub-card:hover {
  border-color: var(--detail-border-accented);
  background: var(--detail-elevated);
}

.hub-card-top {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
}

.hub-card-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  color: var(--detail-muted);
}

.provider-skeleton-bar {
  background: var(--detail-elevated);
}

.claude-highlight-row {
  background: var(--detail-accent-soft);
}

.claude-verdict-note {
  margin: 0;
  padding: 10px 12px;
  border-radius: var(--radius-control, 10px);
  border: 1px solid var(--detail-border);
  background: var(--detail-subtle);
  font-size: 12.5px;
  line-height: 1.55;
  color: var(--detail-ink);
}

.faq-list {
  display: grid;
  gap: 12px;
}

.faq-item {
  padding: 14px 16px;
  border: 1px solid var(--detail-border);
  border-radius: var(--radius-control, 12px);
  background: var(--detail-subtle);
}

.faq-item h3 {
  margin: 0 0 6px;
  font-size: 0.95rem;
  font-weight: 650;
}

.faq-item p {
  margin: 0;
  font-size: 13.5px;
  line-height: 1.6;
  color: var(--detail-muted);
}

.crosslinks-strip {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.crosslink-pill {
  display: inline-flex;
  align-items: center;
  padding: 6px 13px;
  border-radius: 999px;
  border: 1px solid var(--detail-border);
  background: var(--detail-subtle);
  color: var(--detail-accent);
  font-size: 13px;
  font-weight: 500;
  text-decoration: none;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.crosslink-pill:hover {
  border-color: color-mix(in oklab, var(--detail-accent) 45%, var(--detail-border));
  background: var(--detail-accent-soft);
}

@media (max-width: 760px) {
  .provider-pricing-shell {
    padding: 18px 14px 48px;
  }
  .provider-hero-top {
    flex-direction: column;
    gap: 12px;
  }
  .calc-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
