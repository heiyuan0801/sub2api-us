<template>
  <div class="guide-hub-page min-h-screen flex flex-col overflow-x-hidden">
    <PublicSiteHeader />

    <main class="guide-hub-main flex-1 min-w-0 w-full">
      <div class="guide-hub-shell min-w-0 w-full">
        <!-- Breadcrumb -->
        <nav
          class="hub-breadcrumb min-w-0"
          data-testid="guide-breadcrumb"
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
            <li aria-hidden="true" class="crumb-sep"><ChevronRight :size="14" /></li>
            <li>
              <RouterLink
                :to="quickstartPath"
                @pointerenter="prefetchPath(quickstartPath)"
                @focus="prefetchPath(quickstartPath)"
              >{{ t('publicPortal.nav.quickstart') }}</RouterLink>
            </li>
            <li aria-hidden="true" class="crumb-sep"><ChevronRight :size="14" /></li>
            <li aria-current="page" class="crumb-current">
              {{ guide ? guide.name : requestedSlug }}
            </li>
          </ol>
        </nav>

        <!-- Not Found -->
        <section
          v-if="!guide"
          data-testid="guide-not-found"
          class="hub-state-card"
        >
          <SearchX :size="28" class="state-icon" aria-hidden="true" />
          <h1>{{ isZh ? '未找到该工具配置指南' : 'Tool setup guide not found' }}</h1>
          <p>
            {{
              isZh
                ? `暂未收录「${requestedSlug}」的配置指南，请查看 Codex CLI、OpenCode、Claude Code 或快速入门文档。`
                : `No setup guide exists for "${requestedSlug}". Browse our coding tool guides or Quickstart page.`
            }}
          </p>
          <div class="state-actions">
            <RouterLink :to="guidePath('codex', locale)" class="cta-btn cta-primary">
              Codex CLI Guide
            </RouterLink>
            <RouterLink :to="quickstartPath" class="cta-btn cta-outline">
              {{ t('publicSite.modelPage.ctaQuickstart') }}
            </RouterLink>
          </div>
        </section>

        <!-- Matched Tool Guide -->
        <template v-else>
          <!-- Hero -->
          <header class="hub-card min-w-0 max-w-full" data-testid="guide-hero">
            <div class="hub-badges">
              <span class="badge-accent">{{ guide.primaryKeywordEn }}</span>
              <span class="badge-neutral">
                {{ isZh ? `实测可用 · ${verifiedDate}` : `Verified ${verifiedDate}` }}
              </span>
            </div>
            <h1 class="hub-title">
              {{
                isZh
                  ? `${guide.name} 接入 ${siteName} 自定义 API 完整指南`
                  : `${guide.name} Custom API Setup with ${siteName}`
              }}
            </h1>
            <p class="hub-summary">{{ isZh ? guide.summaryZh : guide.summaryEn }}</p>
            <div class="hub-ctas">
              <RouterLink to="/register" class="cta-btn cta-primary">
                {{ t('publicSite.modelPage.ctaGetKey') }}
              </RouterLink>
              <RouterLink :to="catalogPath" class="cta-btn cta-secondary">
                {{ t('publicSite.modelPage.backToCatalog') }}
              </RouterLink>
              <RouterLink
                v-if="guide.slug === 'claude-code'"
                :to="providerPricingPath('claude-code', locale)"
                class="cta-btn cta-outline"
              >
                {{ isZh ? 'Claude Code 成本计算器' : 'Claude Code Pricing Calculator' }}
              </RouterLink>
              <RouterLink v-else :to="quickstartPath" class="cta-btn cta-outline">
                {{ t('publicSite.modelPage.ctaQuickstart') }}
              </RouterLink>
            </div>
          </header>

          <!-- Configuration & Environment Snippets -->
          <section class="hub-card min-w-0 max-w-full" data-testid="guide-config-snippet">
            <div class="section-header">
              <h2>{{ isZh ? '一键复制配置与环境变量' : 'Copy-Paste Configuration & Environment' }}</h2>
              <p>
                {{
                  isZh
                    ? `网关端点已自动填入 ${gatewayOrigin}，仅需替换你的 OpenMo API Key。`
                    : `Pre-filled with your gateway origin (${gatewayOrigin}). Replace the placeholder with your API key from /keys.`
                }}
              </p>
            </div>
            <div class="snippet-tabs" role="tablist">
              <button
                type="button"
                role="tab"
                :aria-selected="activeTab === 'config'"
                :class="['snippet-tab', { active: activeTab === 'config' }]"
                @click="activeTab = 'config'"
              >{{ guide.configLabel }}</button>
              <button
                type="button"
                role="tab"
                :aria-selected="activeTab === 'env'"
                :class="['snippet-tab', { active: activeTab === 'env' }]"
                @click="activeTab = 'env'"
              >{{ guide.envLabel }}</button>
            </div>
            <div class="code-box">
              <div class="code-box-head">
                <span class="mono text-xs">{{ activeTab === 'config' ? guide.configLabel : guide.envLabel }}</span>
                <button type="button" class="copy-btn" @click="copyCode(activeSnippet)">
                  <Check v-if="copied" :size="14" aria-hidden="true" />
                  <Copy v-else :size="14" aria-hidden="true" />
                  {{ copied ? (isZh ? '已复制' : 'Copied') : (isZh ? '复制' : 'Copy') }}
                </button>
              </div>
              <pre class="code-pre"><code>{{ activeSnippet }}</code></pre>
            </div>
          </section>

          <!-- Step-by-Step Setup -->
          <section class="hub-card min-w-0 max-w-full" data-testid="guide-steps">
            <div class="section-header">
              <h2>{{ isZh ? '4 步完成接入' : 'Step-by-Step Setup' }}</h2>
            </div>
            <ol class="steps-list">
              <li v-for="(step, idx) in (isZh ? guide.stepsZh : guide.stepsEn)" :key="step" class="step-item">
                <span class="step-num">{{ idx + 1 }}</span>
                <span>{{ step }}</span>
              </li>
            </ol>
          </section>

          <!-- Recommended Models Live Pricing -->
          <section
            v-if="recommendedRows.length"
            class="hub-card min-w-0 max-w-full"
            data-testid="guide-recommended-models"
          >
            <div class="section-header">
              <h2>{{ isZh ? `${guide.name} 推荐编程模型实时价格` : `Recommended Models & Live Rates for ${guide.name}` }}</h2>
              <p>
                {{
                  isZh
                    ? '实时同步模型广场单价（每百万 Token），点击任意模型查看全部分组费率与延迟数据。'
                    : 'Live USD per 1M tokens synced from the public Model Plaza. Click any model for full group offers and telemetry.'
                }}
              </p>
            </div>
            <div class="hub-table-scroll w-full max-w-full overflow-x-auto">
              <table class="hub-table">
                <thead>
                  <tr>
                    <th scope="col">{{ isZh ? '模型' : 'Model' }}</th>
                    <th scope="col" class="num">{{ isZh ? '官方原价（入/出）' : 'Official (In / Out)' }}</th>
                    <th scope="col" class="num">{{ siteName }} ({{ isZh ? '入/出' : 'In / Out' }})</th>
                    <th scope="col" class="num">{{ isZh ? '缓存读 / 1M' : 'Cache Read / 1M' }}</th>
                    <th scope="col" class="num">{{ isZh ? '节省' : 'Savings' }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="row in recommendedRows" :key="row.name">
                    <td class="model-cell">
                      <RouterLink :to="modelDetailPath(row.name)" class="model-link">
                        <span class="mono">{{ row.name }}</span>
                        <ArrowUpRight :size="14" aria-hidden="true" />
                      </RouterLink>
                      <span class="group-sub">{{ row.groupName }} · {{ row.rate }}x</span>
                    </td>
                    <td class="num muted">{{ formatPair(row.officialInput, row.officialOutput) }}</td>
                    <td class="num strong">{{ formatPair(row.input, row.output) }}</td>
                    <td class="num">{{ row.cache != null ? formatCatalogPrice(row.cache, 1_000_000) : '—' }}</td>
                    <td class="num">
                      <span v-if="row.savingsPct > 0" class="savings-pill">
                        {{ isZh ? `省 ${row.savingsPct}%` : `Save ${row.savingsPct}%` }}
                      </span>
                      <span v-else class="muted">—</span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </section>

          <!-- FAQ -->
          <section v-if="activeFaqs.length" class="hub-card min-w-0 max-w-full" data-testid="guide-faq">
            <div class="section-header">
              <h2>{{ isZh ? '常见问题' : 'Troubleshooting & FAQ' }}</h2>
            </div>
            <div class="faq-list">
              <article v-for="item in activeFaqs" :key="item.q" class="faq-item">
                <h3>{{ item.q }}</h3>
                <p>{{ item.a }}</p>
              </article>
            </div>
          </section>

          <!-- Cross-Links -->
          <section class="hub-card min-w-0 max-w-full" data-testid="guide-related-links">
            <div class="section-header">
              <h2>{{ isZh ? '其他编程工具指南与定价中心' : 'More Coding Tool Guides & Pricing Hubs' }}</h2>
            </div>
            <div class="related-grid">
              <RouterLink
                v-for="item in otherGuides"
                :key="item.slug"
                :to="guidePath(item.slug, locale)"
                class="related-card"
              >
                <span class="related-kind">{{ isZh ? '工具指南' : 'Tool Guide' }}</span>
                <strong>{{ item.name }}</strong>
              </RouterLink>
              <RouterLink :to="providerPricingPath('claude-code', locale)" class="related-card">
                <span class="related-kind">{{ isZh ? '定价中心' : 'Pricing Hub' }}</span>
                <strong>Claude Code API Pricing</strong>
              </RouterLink>
              <RouterLink :to="providerPricingPath('deepseek', locale)" class="related-card">
                <span class="related-kind">{{ isZh ? '定价中心' : 'Pricing Hub' }}</span>
                <strong>DeepSeek API Pricing</strong>
              </RouterLink>
              <RouterLink :to="comparePath('openrouter', locale)" class="related-card">
                <span class="related-kind">{{ isZh ? '竞品对比' : 'Compare' }}</span>
                <strong>OpenRouter Alternatives</strong>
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
import { ArrowUpRight, Check, ChevronRight, Copy, SearchX } from '@lucide/vue'
import PublicSiteHeader from '@/components/public/PublicSiteHeader.vue'
import PublicSiteFooter from '@/components/public/PublicSiteFooter.vue'
import {
  catalogPrices,
  computeSavingsPercent,
  formatCatalogPrice,
  modelRate,
} from '@/components/modelPlaza/catalogPricing'
import { getModelPlaza, type ModelPlazaResponse } from '@/api/modelPlaza'
import { buildGatewayUrl } from '@/api/url'
import { BILLING_MODE_TOKEN } from '@/constants/channel'
import { isLocaleCode, localizedPublicPath } from '@/i18n/localeConfig'
import { useClipboard } from '@/composables/useClipboard'
import { prefetchPath } from '@/composables/useRoutePrefetch'
import { useAppStore } from '@/stores/app'
import { useOptionalPublicCacheStore } from '@/stores/publicCache'
import { indexablePublicQuery, writePageHead } from '@/utils/publicSeo'
import { providerPricingPath } from '@/utils/providerPricing'
import {
  TOOL_GUIDES,
  comparePath,
  findToolGuide,
  guidePath,
  isChineseLocale,
} from '@/data/seoGrowthHubs'

const { t, locale } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const publicCache = useOptionalPublicCacheStore()
const { copyToClipboard } = useClipboard()

const initialCached = publicCache?.peekModelPlaza(locale.value) ?? null
const data = ref<ModelPlazaResponse | null>(initialCached)
const activeTab = ref<'config' | 'env'>('config')
const copied = ref(false)
let copyTimer: ReturnType<typeof setTimeout> | undefined
let currentRequest: AbortController | undefined

const isZh = computed(() => isChineseLocale(locale.value))
const settings = computed(() => appStore.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || appStore.siteName.trim() || 'OpenMo')
const verifiedDate = computed(() => new Date().toISOString().slice(0, 10))

const requestedSlug = computed(() => {
  const raw = route.params.tool
  return Array.isArray(raw) ? raw.join('/') : typeof raw === 'string' ? raw.trim() : ''
})
const guide = computed(() => findToolGuide(requestedSlug.value))
const otherGuides = computed(() => TOOL_GUIDES.filter((item) => item.slug !== guide.value?.slug))
const activeFaqs = computed(() => (guide.value ? (isZh.value ? guide.value.faqsZh : guide.value.faqsEn) : []))

const homePath = computed(() => localizedPublicPath('/home', locale.value))
const catalogPath = computed(() => localizedPublicPath('/model-plaza', locale.value))
const quickstartPath = computed(() => localizedPublicPath('/quickstart', locale.value))

function modelDetailPath(modelName: string) {
  return localizedPublicPath(`/models/${encodeURIComponent(modelName)}`, locale.value)
}

const gatewayOrigin = computed(() => {
  const configured = settings.value?.api_base_url?.trim()
  if (configured) return configured.replace(/\/+$/, '')
  return buildGatewayUrl('').replace(/\/+$/, '')
})

const activeSnippet = computed(() => {
  if (!guide.value) return ''
  return activeTab.value === 'config'
    ? guide.value.configSnippet(gatewayOrigin.value)
    : guide.value.envSnippet(gatewayOrigin.value)
})

interface GuideModelRow {
  name: string
  groupName: string
  rate: number
  input: number | null
  output: number | null
  cache: number | null
  officialInput: number | null
  officialOutput: number | null
  savingsPct: number
}

const recommendedRows = computed<GuideModelRow[]>(() => {
  if (!guide.value) return []
  const groups = (data.value?.groups ?? []).filter((g) => !g.is_exclusive)
  if (!groups.length) return []
  const bestByName = new Map<string, GuideModelRow>()
  for (const group of groups) {
    for (const model of group.models) {
      const prices = catalogPrices(model, group)
      if (prices.mode !== BILLING_MODE_TOKEN || (prices.input == null && prices.output == null)) continue
      const rate = modelRate(model, group)
      const officialInput = model.official_pricing?.input_price ?? prices.base.input
      const officialOutput = model.official_pricing?.output_price ?? prices.base.output
      const savingsPct =
        computeSavingsPercent(officialInput, prices.input)
        ?? computeSavingsPercent(officialOutput, prices.output)
        ?? 0
      const row: GuideModelRow = {
        name: model.name,
        groupName: group.name,
        rate,
        input: prices.input,
        output: prices.output,
        cache: prices.cache,
        officialInput,
        officialOutput,
        savingsPct,
      }
      const existing = bestByName.get(model.name)
      const rowPrice = row.input ?? row.output ?? Number.POSITIVE_INFINITY
      const existingPrice = existing ? (existing.input ?? existing.output ?? Number.POSITIVE_INFINITY) : Number.POSITIVE_INFINITY
      if (!existing || rowPrice < existingPrice) {
        bestByName.set(model.name, row)
      }
    }
  }
  const matched: GuideModelRow[] = []
  for (const rec of guide.value.recommendedModels) {
    const exact = bestByName.get(rec)
    if (exact) matched.push(exact)
  }
  return matched
})

function formatPair(input: number | null, output: number | null): string {
  const inStr = input != null ? formatCatalogPrice(input, 1_000_000) : '—'
  const outStr = output != null ? formatCatalogPrice(output, 1_000_000) : '—'
  return `${inStr} / ${outStr}`
}

async function copyCode(text: string) {
  if (!(await copyToClipboard(text))) return
  copied.value = true
  if (copyTimer) clearTimeout(copyTimer)
  copyTimer = setTimeout(() => {
    copied.value = false
  }, 2000)
}

async function loadCatalog() {
  currentRequest?.abort()
  const request = new AbortController()
  currentRequest = request
  try {
    const response = publicCache
      ? await publicCache.getModelPlaza({
          locale: locale.value,
          signal: request.signal,
          onUpdate: (fresh) => {
            if (!request.signal.aborted) data.value = fresh
          },
        })
      : await getModelPlaza({ signal: request.signal })
    if (!request.signal.aborted) data.value = response
  } catch {
    // Progressive enhancement: config snippet & steps render without catalog.
  }
}

watch(
  () => guide.value?.slug,
  () => {
    activeTab.value = 'config'
  },
)

watch(
  [
    guide,
    locale,
    siteName,
    () => appStore.siteLogo,
    () => appStore.cachedPublicSettings,
    () => appStore.backendModeEnabled,
    () => route.fullPath,
  ],
  ([currentGuide]) => {
    if (route.name !== 'ToolGuide') return
    const currentSiteName = siteName.value
    if (!currentGuide || appStore.backendModeEnabled || !indexablePublicQuery(route.query)) {
      writePageHead({
        title: `${isZh.value ? '未找到工具指南' : 'Tool guide not found'} · ${currentSiteName}`,
        siteName: currentSiteName,
        noIndex: true,
      })
      return
    }
    const activeLocale = isLocaleCode(locale.value) ? locale.value : undefined
    const urlLocale = isLocaleCode(route.query.lang) ? route.query.lang : undefined
    const origin = typeof window !== 'undefined' ? window.location.origin : ''
    const langSuffix = urlLocale && urlLocale !== 'en' ? `?lang=${encodeURIComponent(urlLocale)}` : ''
    const title = isZh.value
      ? `${currentGuide.name} 自定义 API 配置指南 — 接入 ${currentSiteName}`
      : `${currentGuide.primaryKeywordEn} — Setup Guide with ${currentSiteName}`
    const description = isZh.value ? currentGuide.summaryZh : currentGuide.summaryEn
    writePageHead({
      title: `${title} · ${currentSiteName}`,
      headline: title,
      description,
      siteName: currentSiteName,
      siteLogo: appStore.siteLogo,
      supportEmail: settings.value?.support_email,
      supportDiscordUrl: settings.value?.support_discord_url,
      path: `/guides/${encodeURIComponent(currentGuide.slug)}`,
      type: 'TechArticle',
      locale: activeLocale,
      urlLocale,
      translated: true,
      faqItems: activeFaqs.value,
      breadcrumbItems: [
        { name: currentSiteName, item: `${origin}/home${langSuffix}` },
        { name: isZh.value ? '快速接入指南' : 'Coding Tool Guides', item: `${origin}/quickstart${langSuffix}` },
        { name: currentGuide.name, item: `${origin}/guides/${encodeURIComponent(currentGuide.slug)}${langSuffix}` },
      ],
      noIndex: false,
    })
  },
  { immediate: true, flush: 'post' },
)

onMounted(() => {
  if (!appStore.publicSettingsLoaded) {
    void appStore.fetchPublicSettings()
  }
  void loadCatalog()
})

onBeforeUnmount(() => {
  currentRequest?.abort()
  if (copyTimer) clearTimeout(copyTimer)
})
</script>

<style scoped>
.guide-hub-page {
  --hub-bg: var(--app-surface-canvas, #f2f5fa);
  --hub-card: var(--app-surface-card, #ffffff);
  --hub-ink: var(--app-text-primary, #1d2129);
  --hub-muted: var(--app-text-secondary, #4e5969);
  --hub-border: var(--app-border-subtle, #e5e8ef);
  --hub-subtle: var(--app-surface-subtle, #f7f8fa);
  --hub-accent: #165dff;
  --hub-accent-soft: #e8f3ff;
  --hub-success: #15803d;
  background: var(--hub-bg);
  color: var(--hub-ink);
}

:global(.dark) .guide-hub-page {
  --hub-bg: #101520;
  --hub-card: #171f2e;
  --hub-ink: #edf2fa;
  --hub-muted: #9aa7bd;
  --hub-border: #253147;
  --hub-subtle: #1e283a;
  --hub-accent: #4080ff;
  --hub-accent-soft: #182a4a;
  --hub-success: #34d399;
}

.guide-hub-shell {
  max-width: 1180px;
  margin: 0 auto;
  padding: clamp(20px, 3.5vw, 40px) 20px 64px;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 20px;
}

.hub-breadcrumb ol {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin: 0;
  padding: 0;
  list-style: none;
  font-size: 13px;
  color: var(--hub-muted);
}

.hub-breadcrumb a {
  color: var(--hub-muted);
  text-decoration: none;
}

.hub-breadcrumb a:hover {
  color: var(--hub-accent);
}

.crumb-current {
  color: var(--hub-ink);
  font-weight: 500;
}

.hub-card,
.hub-state-card {
  border: 1px solid var(--hub-border);
  border-radius: 20px;
  background: var(--hub-card);
  padding: clamp(20px, 3vw, 32px);
}

.hub-state-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: 12px;
  padding: 48px 24px;
}

.state-icon {
  color: var(--hub-muted);
}

.state-actions,
.hub-ctas {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.hub-ctas {
  margin-top: 22px;
  padding-top: 20px;
  border-top: 1px solid var(--hub-border);
}

.hub-badges {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.badge-accent,
.badge-neutral {
  display: inline-flex;
  align-items: center;
  padding: 3px 10px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 600;
}

.badge-accent {
  background: var(--hub-accent-soft);
  color: var(--hub-accent);
}

.badge-neutral {
  background: var(--hub-subtle);
  color: var(--hub-muted);
}

.hub-title {
  margin: 12px 0 0;
  font-size: clamp(1.55rem, 3vw, 2.2rem);
  font-weight: 700;
  line-height: 1.2;
  letter-spacing: -0.03em;
}

.hub-summary {
  margin: 12px 0 0;
  max-width: 76ch;
  color: var(--hub-muted);
  font-size: 14.5px;
  line-height: 1.65;
}

.cta-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 42px;
  padding: 9px 18px;
  border: 1px solid transparent;
  border-radius: 10px;
  font-size: 14px;
  font-weight: 600;
  text-decoration: none;
  cursor: pointer;
}

.cta-primary {
  background: var(--hub-accent);
  color: #ffffff;
}

.cta-secondary {
  border-color: var(--hub-accent);
  background: var(--hub-accent-soft);
  color: var(--hub-accent);
}

.cta-outline {
  border-color: var(--hub-border);
  background: var(--hub-card);
  color: var(--hub-ink);
}

.section-header {
  margin-bottom: 16px;
}

.section-header h2 {
  margin: 0;
  font-size: 1.25rem;
  font-weight: 650;
  letter-spacing: -0.02em;
}

.section-header p {
  margin: 6px 0 0;
  color: var(--hub-muted);
  font-size: 13.5px;
}

.snippet-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 12px;
}

.snippet-tab {
  padding: 6px 14px;
  border: 1px solid var(--hub-border);
  border-radius: 999px;
  background: var(--hub-subtle);
  color: var(--hub-muted);
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
}

.snippet-tab.active {
  border-color: var(--hub-accent);
  background: var(--hub-accent-soft);
  color: var(--hub-accent);
}

.code-box {
  border-radius: 14px;
  background: #0f1624;
  color: #e2e8f0;
  overflow: hidden;
}

.code-box-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 14px;
  border-bottom: 1px solid rgb(255 255 255 / 10%);
  color: #94a3b8;
}

.copy-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  border-radius: 8px;
  border: 1px solid rgb(255 255 255 / 14%);
  background: rgb(255 255 255 / 6%);
  color: #e2e8f0;
  font-size: 12px;
  cursor: pointer;
}

.code-pre {
  margin: 0;
  padding: 14px 16px;
  overflow-x: auto;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12.5px;
  line-height: 1.6;
}

.steps-list {
  margin: 0;
  padding: 0;
  list-style: none;
  display: grid;
  gap: 12px;
}

.step-item {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 12px 14px;
  border: 1px solid var(--hub-border);
  border-radius: 12px;
  background: var(--hub-subtle);
  font-size: 14px;
  line-height: 1.55;
}

.step-num {
  width: 24px;
  height: 24px;
  flex: none;
  border-radius: 999px;
  background: var(--hub-accent);
  color: #ffffff;
  font-size: 12px;
  font-weight: 700;
  display: grid;
  place-items: center;
}

.hub-table-scroll {
  border: 1px solid var(--hub-border);
  border-radius: 14px;
}

.hub-table {
  width: 100%;
  min-width: 600px;
  border-collapse: collapse;
  text-align: left;
  font-size: 13.5px;
}

.hub-table thead {
  background: var(--hub-subtle);
  color: var(--hub-muted);
}

.hub-table th,
.hub-table td {
  padding: 12px 14px;
  border-top: 1px solid var(--hub-border);
}

.hub-table thead th {
  border-top: 0;
  font-weight: 600;
}

.hub-table .num {
  text-align: right;
  white-space: nowrap;
}

.hub-table .strong {
  font-weight: 600;
  color: var(--hub-ink);
}

.hub-table .muted {
  color: var(--hub-muted);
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
  color: var(--hub-accent);
  font-weight: 600;
  text-decoration: none;
}

.model-link:hover {
  text-decoration: underline;
}

.group-sub {
  font-size: 12px;
  color: var(--hub-muted);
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
  background: rgb(22 163 74 / 14%);
  color: var(--hub-success);
}

.faq-list {
  display: grid;
  gap: 14px;
}

.faq-item {
  padding: 14px 16px;
  border: 1px solid var(--hub-border);
  border-radius: 12px;
  background: var(--hub-subtle);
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
  color: var(--hub-muted);
}

.related-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 12px;
}

.related-card {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 14px 16px;
  border: 1px solid var(--hub-border);
  border-radius: 14px;
  background: var(--hub-subtle);
  color: var(--hub-ink);
  text-decoration: none;
  transition: border-color 0.15s ease;
}

.related-card:hover {
  border-color: var(--hub-accent);
}

.related-kind {
  font-size: 11px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--hub-accent);
}

@media (max-width: 760px) {
  .guide-hub-shell {
    padding: 18px 14px 48px;
  }
}
</style>
