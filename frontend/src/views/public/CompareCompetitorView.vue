<template>
  <div class="growth-hub-page min-h-screen flex flex-col overflow-x-hidden">
    <PublicSiteHeader />

    <main class="growth-hub-main flex-1 min-w-0 w-full">
      <div class="growth-hub-shell min-w-0 w-full">
        <!-- Breadcrumb -->
        <nav
          class="hub-breadcrumb min-w-0"
          data-testid="compare-breadcrumb"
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
              {{ spec ? `${siteName} vs ${spec.name}` : requestedSlug }}
            </li>
          </ol>
        </nav>

        <!-- Not Found -->
        <section
          v-if="!spec"
          data-testid="compare-not-found"
          class="hub-state-card"
        >
          <UIcon name="i-kubai-search-x" class="state-icon size-7" aria-hidden="true" />
          <h1>{{ isZh ? '未找到该对比页面' : 'Comparison page not found' }}</h1>
          <p>
            {{
              isZh
                ? `暂未收录「${requestedSlug}」的对比页面，请查看热门竞品替代方案或直接进入模型广场。`
                : `No comparison guide exists for "${requestedSlug}". Browse our active comparisons or full model catalog.`
            }}
          </p>
          <div class="state-actions">
            <RouterLink :to="comparePath('openrouter', locale)" class="cta-btn cta-primary">
              {{ isZh ? '查看 OpenRouter 替代对比' : 'OpenRouter Alternatives' }}
            </RouterLink>
            <RouterLink :to="catalogPath" class="cta-btn cta-outline">
              {{ t('publicSite.modelPage.backToCatalog') }}
            </RouterLink>
          </div>
        </section>

        <!-- Matched Comparison Page -->
        <template v-else>
          <!-- Hero + Disclosure -->
          <header class="hub-card hub-hero min-w-0 max-w-full" data-testid="compare-hero">
            <div class="hub-badges">
              <span class="badge-accent">{{ isZh ? '竞品替代对比' : 'Alternative Comparison' }}</span>
              <span class="badge-neutral" data-testid="compare-disclosure">
                {{
                  isZh
                    ? `由 ${siteName} 编制 · 价格核验于 ${verifiedDate}`
                    : `Published by ${siteName} · Rates verified ${verifiedDate}`
                }}
              </span>
            </div>
            <h1 class="hub-title">
              {{
                isZh
                  ? `${spec.name} 替代方案：${siteName} vs ${spec.name} 定价、模型与迁移对比`
                  : `${spec.name} Alternatives: ${siteName} vs ${spec.name} API Pricing & Comparison`
              }}
            </h1>
            <p class="hub-tagline">{{ isZh ? spec.taglineZh : spec.taglineEn }}</p>
            <p class="hub-summary">{{ isZh ? spec.summaryZh : spec.summaryEn }}</p>
            <div class="hub-ctas">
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

          <!-- Feature Comparison Matrix -->
          <section class="hub-card min-w-0 max-w-full" data-testid="compare-feature-matrix">
            <div class="section-header">
              <h2>{{ isZh ? `${siteName} vs ${spec.name} 核心能力对比` : `${siteName} vs ${spec.name}: Feature & Billing Matrix` }}</h2>
              <p>
                {{
                  isZh
                    ? '基于公开文档与实时模型目录整理，对比定价结构、协议兼容、隐私策略与支付方式。'
                    : 'Side-by-side comparison of billing structure, native protocol compatibility, privacy posture, and payment options.'
                }}
              </p>
            </div>
            <div class="hub-table-scroll w-full max-w-full overflow-x-auto">
              <table class="hub-table">
                <thead>
                  <tr>
                    <th scope="col">{{ isZh ? '对比维度' : 'Dimension' }}</th>
                    <th scope="col">{{ siteName }}</th>
                    <th scope="col">{{ spec.name }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="row in spec.rows" :key="row.feature">
                    <td class="strong">{{ isZh ? row.featureZh : row.feature }}</td>
                    <td class="accent-cell">{{ isZh ? row.openmoZh : row.openmo }}</td>
                    <td class="muted">{{ isZh ? row.competitorZh : row.competitor }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </section>

          <!-- Live Model Pricing Comparison Table -->
          <section
            v-if="liveModels.length"
            class="hub-card min-w-0 max-w-full"
            data-testid="compare-live-pricing"
          >
            <div class="section-header">
              <h2>{{ isZh ? '热门旗舰模型实时价格对比（每百万 Token）' : 'Live Frontier Model Pricing (USD per 1M Tokens)' }}</h2>
              <p>
                {{
                  isZh
                    ? `同步自 ${siteName} 实时公开模型目录（${verifiedDate}），同模型、同百万 Token 计费口径直比官方原价。`
                    : `Pulled live from the public ${siteName} catalog (${verifiedDate}), comparing identical model IDs per 1M tokens against official list rates.`
                }}
              </p>
            </div>
            <div class="hub-table-scroll w-full max-w-full overflow-x-auto">
              <table class="hub-table">
                <thead>
                  <tr>
                    <th scope="col">{{ isZh ? '模型' : 'Model' }}</th>
                    <th scope="col" class="num">{{ isZh ? '官方原价（入/出）' : 'Official List (In / Out)' }}</th>
                    <th scope="col" class="num">{{ siteName }} ({{ isZh ? '入/出' : 'In / Out' }})</th>
                    <th scope="col" class="num">{{ isZh ? '缓存读取 / 1M' : 'Cache Read / 1M' }}</th>
                    <th scope="col" class="num">{{ isZh ? '节省' : 'Savings' }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="row in liveModels" :key="row.name">
                    <td class="model-cell">
                      <RouterLink :to="modelDetailPath(row.name)" class="model-link">
                        <span class="mono">{{ row.name }}</span>
                        <UIcon name="i-kubai-arrow-up-right" class="size-3.5 shrink-0" aria-hidden="true" />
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

          <!-- Balanced Best-For Cards -->
          <section class="hub-card min-w-0 max-w-full" data-testid="compare-verdict">
            <div class="section-header">
              <h2>{{ isZh ? '如何选择：各自最适合什么场景？' : `Who Should Choose ${siteName} vs ${spec.name}?` }}</h2>
              <p>
                {{
                  isZh
                    ? '客观区分两种平台定位，帮助你按实际调用习惯做决定。'
                    : 'An honest breakdown of where each platform wins so you can pick the right fit.'
                }}
              </p>
            </div>
            <div class="verdict-grid">
              <div class="verdict-box verdict-primary">
                <h3>{{ isZh ? `更适合选择 ${siteName}` : `Choose ${siteName} when...` }}</h3>
                <ul>
                  <li v-for="item in (isZh ? spec.bestForOpenMoZh : spec.bestForOpenMoEn)" :key="item">
                    <UIcon name="i-kubai-check" class="verdict-check size-[15px]" aria-hidden="true" />
                    <span>{{ item }}</span>
                  </li>
                </ul>
              </div>
              <div class="verdict-box">
                <h3>{{ isZh ? `更适合继续使用 ${spec.name}` : `Choose ${spec.name} when...` }}</h3>
                <ul>
                  <li v-for="item in (isZh ? spec.bestForOtherZh : spec.bestForOtherEn)" :key="item">
                    <UIcon name="i-kubai-chevron-right" class="verdict-arrow size-[15px]" aria-hidden="true" />
                    <span>{{ item }}</span>
                  </li>
                </ul>
              </div>
            </div>
          </section>

          <!-- 3-Line Migration Guide -->
          <section class="hub-card min-w-0 max-w-full" data-testid="compare-migration">
            <div class="section-header">
              <h2>{{ isZh ? `从 ${spec.name} 3 行代码迁移到 ${siteName}` : `Migrate from ${spec.name} to ${siteName} in 3 Lines` }}</h2>
              <p>
                {{
                  isZh
                    ? '无需重写业务逻辑，仅替换 base_url、API Key 与标准模型名即可完成切换。'
                    : 'Keep your existing OpenAI or Anthropic SDK calls — just swap base_url, your API key, and the clean model ID.'
                }}
              </p>
            </div>
            <div class="snippet-tabs" role="tablist">
              <button
                type="button"
                role="tab"
                :aria-selected="snippetTab === 'python'"
                :class="['snippet-tab', { active: snippetTab === 'python' }]"
                @click="snippetTab = 'python'"
              >Python</button>
              <button
                type="button"
                role="tab"
                :aria-selected="snippetTab === 'node'"
                :class="['snippet-tab', { active: snippetTab === 'node' }]"
                @click="snippetTab = 'node'"
              >Node.js / TypeScript</button>
              <button
                type="button"
                role="tab"
                :aria-selected="snippetTab === 'curl'"
                :class="['snippet-tab', { active: snippetTab === 'curl' }]"
                @click="snippetTab = 'curl'"
              >cURL</button>
            </div>
            <div class="code-box">
              <div class="code-box-head">
                <span class="mono text-xs">{{ snippetFilename }}</span>
                <button type="button" class="copy-btn" @click="copyCode(activeSnippet)">
                  <UIcon v-if="copied" name="i-kubai-check" class="size-3.5" aria-hidden="true" />
                  <UIcon v-else name="i-kubai-copy" class="size-3.5" aria-hidden="true" />
                  {{ copied ? (isZh ? '已复制' : 'Copied') : (isZh ? '复制' : 'Copy') }}
                </button>
              </div>
              <pre class="code-pre"><code>{{ activeSnippet }}</code></pre>
            </div>
          </section>

          <!-- FAQ -->
          <section v-if="activeFaqs.length" class="hub-card min-w-0 max-w-full" data-testid="compare-faq">
            <div class="section-header">
              <h2>{{ isZh ? '常见迁移与计费问题' : 'Frequently Asked Questions' }}</h2>
            </div>
            <div class="faq-list">
              <article v-for="item in activeFaqs" :key="item.q" class="faq-item">
                <h3>{{ item.q }}</h3>
                <p>{{ item.a }}</p>
              </article>
            </div>
          </section>

          <!-- Cross-Links -->
          <section class="hub-card min-w-0 max-w-full" data-testid="compare-related-links">
            <div class="section-header">
              <h2>{{ isZh ? '更多竞品对比、定价中心与工具接入' : 'Explore More Comparisons, Pricing Hubs & Coding Guides' }}</h2>
            </div>
            <div class="related-grid">
              <RouterLink
                v-for="item in otherCompetitors"
                :key="item.slug"
                :to="comparePath(item.slug, locale)"
                class="related-card"
              >
                <span class="related-kind">{{ isZh ? '竞品对比' : 'Compare' }}</span>
                <strong>{{ siteName }} vs {{ item.name }}</strong>
              </RouterLink>
              <RouterLink :to="providerPricingPath('deepseek', locale)" class="related-card">
                <span class="related-kind">{{ isZh ? '定价中心' : 'Pricing Hub' }}</span>
                <strong>DeepSeek API Pricing</strong>
              </RouterLink>
              <RouterLink :to="providerPricingPath('claude-code', locale)" class="related-card">
                <span class="related-kind">{{ isZh ? '定价中心' : 'Pricing Hub' }}</span>
                <strong>Claude Code API Pricing</strong>
              </RouterLink>
              <RouterLink :to="guidePath('codex', locale)" class="related-card">
                <span class="related-kind">{{ isZh ? '编程工具' : 'Tool Guide' }}</span>
                <strong>Codex Custom API</strong>
              </RouterLink>
              <RouterLink :to="guidePath('opencode', locale)" class="related-card">
                <span class="related-kind">{{ isZh ? '编程工具' : 'Tool Guide' }}</span>
                <strong>OpenCode API Provider</strong>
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
  COMPARE_COMPETITORS,
  comparePath,
  findCompareCompetitor,
  guidePath,
  isChineseLocale,
} from '@/data/seoGrowthHubs'

const FEATURED_MODEL_IDS = [
  'gpt-6.3-astra',
  'claude-sonnet-5-5',
  'claude-opus-5-5',
  'deepseek-v4.1-flash',
  'deepseek-v4-pro',
  'glm-5.4',
  'kimi-k3.1-pro',
  'MiniMax-M4',
]

const { t, locale } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const publicCache = useOptionalPublicCacheStore()
const { copyToClipboard } = useClipboard()

const initialCached = publicCache?.peekModelPlaza(locale.value) ?? null
const data = ref<ModelPlazaResponse | null>(initialCached)
const snippetTab = ref<'python' | 'node' | 'curl'>('python')
const copied = ref(false)
let copyTimer: ReturnType<typeof setTimeout> | undefined
let currentRequest: AbortController | undefined

const isZh = computed(() => isChineseLocale(locale.value))
const settings = computed(() => appStore.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || appStore.siteName.trim() || 'OpenMo')
const verifiedDate = computed(() => new Date().toISOString().slice(0, 10))

const requestedSlug = computed(() => {
  const raw = route.params.competitor
  return Array.isArray(raw) ? raw.join('/') : typeof raw === 'string' ? raw.trim() : ''
})
const spec = computed(() => findCompareCompetitor(requestedSlug.value))
const otherCompetitors = computed(() =>
  COMPARE_COMPETITORS.filter((item) => item.slug !== spec.value?.slug)
)
const activeFaqs = computed(() => (spec.value ? (isZh.value ? spec.value.faqsZh : spec.value.faqsEn) : []))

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

interface CompareModelRow {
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

const liveModels = computed<CompareModelRow[]>(() => {
  const groups = (data.value?.groups ?? []).filter((g) => !g.is_exclusive)
  if (!groups.length) return []
  const bestByName = new Map<string, CompareModelRow>()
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
      const row: CompareModelRow = {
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
  const featured: CompareModelRow[] = []
  for (const name of FEATURED_MODEL_IDS) {
    const match = bestByName.get(name)
    if (match) featured.push(match)
  }
  if (featured.length >= 4) return featured
  const seen = new Set(featured.map((m) => m.name))
  for (const row of bestByName.values()) {
    if (seen.has(row.name)) continue
    featured.push(row)
    if (featured.length >= 8) break
  }
  return featured
})

const snippetFilename = computed(() => {
  if (snippetTab.value === 'node') return 'migrate.ts'
  if (snippetTab.value === 'curl') return 'POST /v1/chat/completions'
  return 'migrate.py'
})

const activeSnippet = computed(() => {
  const base = gatewayOrigin.value
  const oldUrl = spec.value?.migrationOldUrl || 'https://openrouter.ai/api/v1'
  const model = spec.value?.migrationSampleModel || 'claude-sonnet-5-5'
  if (snippetTab.value === 'node') {
    return `import OpenAI from "openai";

const client = new OpenAI({
  // Before: baseURL: "${oldUrl}"
  baseURL: "${base}/v1",
  apiKey: process.env.OPENMO_API_KEY,
});

const resp = await client.chat.completions.create({
  model: "${model}",
  messages: [{ role: "user", content: "Hello!" }],
});
console.log(resp.choices[0].message.content);`
  }
  if (snippetTab.value === 'curl') {
    return `curl ${base}/v1/chat/completions \\
  -H "Authorization: Bearer $OPENMO_API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{"model":"${model}","messages":[{"role":"user","content":"Hello!"}]}'`
  }
  return `from openai import OpenAI

client = OpenAI(
    # Before: base_url="${oldUrl}"
    base_url="${base}/v1",
    api_key="sk-your-openmo-api-key",
)

resp = client.chat.completions.create(
    model="${model}",
    messages=[{"role": "user", "content": "Hello!"}],
)
print(resp.choices[0].message.content)`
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
    // Live table is progressive enhancement; comparison matrix always renders.
  }
}

watch(
  [
    spec,
    locale,
    siteName,
    () => appStore.siteLogo,
    () => appStore.cachedPublicSettings,
    () => appStore.backendModeEnabled,
    () => route.fullPath,
  ],
  ([currentSpec]) => {
    if (route.name !== 'CompareCompetitor') return
    const currentSiteName = siteName.value
    if (!currentSpec || appStore.backendModeEnabled || !indexablePublicQuery(route.query)) {
      writePageHead({
        title: `${isZh.value ? '未找到对比页面' : 'Comparison not found'} · ${currentSiteName}`,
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
      ? `${currentSpec.name} 替代方案：${currentSiteName} vs ${currentSpec.name} 定价与迁移对比`
      : `${currentSpec.name} Alternatives — ${currentSiteName} vs ${currentSpec.name} API Pricing & Comparison`
    const description = isZh.value ? currentSpec.summaryZh : currentSpec.summaryEn
    writePageHead({
      title: `${title} · ${currentSiteName}`,
      description,
      siteName: currentSiteName,
      siteLogo: appStore.siteLogo,
      supportEmail: settings.value?.support_email,
      supportDiscordUrl: settings.value?.support_discord_url,
      path: `/compare/${encodeURIComponent(currentSpec.slug)}`,
      type: 'WebPage',
      locale: activeLocale,
      urlLocale,
      translated: true,
      faqItems: activeFaqs.value,
      breadcrumbItems: [
        { name: currentSiteName, item: `${origin}/home${langSuffix}` },
        { name: isZh.value ? '竞品对比' : 'Comparisons', item: `${origin}/compare/openrouter${langSuffix}` },
        { name: `${currentSiteName} vs ${currentSpec.name}`, item: `${origin}/compare/${encodeURIComponent(currentSpec.slug)}${langSuffix}` },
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
.growth-hub-page {
  --hub-bg: var(--app-page-bg);
  --hub-card: var(--ui-bg);
  --hub-ink: var(--ui-text-highlighted);
  --hub-text: var(--ui-text);
  --hub-muted: var(--ui-text-muted);
  --hub-border: var(--ui-border);
  --hub-border-muted: var(--ui-border-muted);
  --hub-border-accented: var(--ui-border-accented);
  --hub-subtle: var(--ui-bg-muted);
  --hub-elevated: var(--ui-bg-elevated);
  --hub-accent: var(--ui-primary);
  --hub-accent-soft: color-mix(in oklab, var(--ui-primary) 10%, var(--ui-bg));
  --hub-success: var(--ui-success);
  --hub-success-soft: color-mix(in oklab, var(--ui-success) 12%, transparent);
  background: var(--hub-bg);
  color: var(--hub-ink);
}

.growth-hub-shell {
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
  transition: color 0.15s ease;
}

.hub-breadcrumb a:hover {
  color: var(--hub-accent);
}

.crumb-sep {
  display: inline-flex;
  align-items: center;
  opacity: 0.6;
}

.crumb-current {
  color: var(--hub-ink);
  font-weight: 500;
}

.hub-card,
.hub-state-card {
  border: 1px solid var(--hub-border);
  border-radius: var(--radius-card, 18px);
  background: var(--hub-card);
  box-shadow: none;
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
  font-variant-numeric: tabular-nums;
}

.badge-accent {
  background: var(--hub-accent-soft);
  color: var(--hub-accent);
}

.badge-neutral {
  border: 1px solid var(--hub-border);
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

.hub-tagline {
  margin: 10px 0 0;
  font-size: 15px;
  font-weight: 600;
  color: var(--hub-accent);
}

.hub-summary {
  margin: 10px 0 0;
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
  border-radius: var(--radius-control, 10px);
  font-size: 14px;
  font-weight: 600;
  text-decoration: none;
  box-shadow: none;
  cursor: pointer;
  transition: background-color 0.15s ease, border-color 0.15s ease, color 0.15s ease, opacity 0.15s ease;
}

.cta-primary {
  background: var(--hub-accent);
  color: var(--ui-text-inverted);
}

.cta-primary:hover {
  opacity: 0.9;
}

.cta-secondary {
  border-color: color-mix(in oklab, var(--hub-accent) 36%, var(--hub-border));
  background: var(--hub-accent-soft);
  color: var(--hub-accent);
}

.cta-secondary:hover {
  border-color: var(--hub-accent);
  background: color-mix(in oklab, var(--ui-primary) 16%, var(--ui-bg));
}

.cta-outline {
  border-color: var(--hub-border-accented);
  background: var(--hub-card);
  color: var(--hub-ink);
}

.cta-outline:hover {
  background: var(--hub-elevated);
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

.hub-table-scroll {
  border: 1px solid var(--hub-border);
  border-radius: var(--radius-control, 12px);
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
  border-top: 1px solid var(--hub-border-muted);
  vertical-align: top;
}

.hub-table thead th {
  border-top: 0;
  border-bottom: 1px solid var(--hub-border);
  font-weight: 600;
}

.hub-table tbody tr:first-child td {
  border-top: 0;
}

.hub-table tbody tr:hover {
  background: color-mix(in oklab, var(--hub-elevated) 50%, transparent);
}

.hub-table .num {
  text-align: right;
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
}

.hub-table .strong {
  font-weight: 600;
  color: var(--hub-ink);
}

.hub-table .accent-cell {
  font-weight: 500;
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
  background: var(--hub-success-soft);
  color: var(--hub-success);
}

.verdict-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.verdict-box {
  padding: 18px 20px;
  border: 1px solid var(--hub-border);
  border-radius: var(--radius-control, 12px);
  background: var(--hub-subtle);
  box-shadow: none;
}

.verdict-primary {
  border-color: color-mix(in oklab, var(--hub-accent) 42%, var(--hub-border));
  background: var(--hub-accent-soft);
}

.verdict-box h3 {
  margin: 0 0 12px;
  font-size: 1rem;
  font-weight: 650;
}

.verdict-box ul {
  margin: 0;
  padding: 0;
  list-style: none;
  display: grid;
  gap: 10px;
  font-size: 13.5px;
  line-height: 1.55;
  color: var(--hub-text);
}

.verdict-box li {
  display: flex;
  align-items: flex-start;
  gap: 8px;
}

.verdict-check {
  flex: none;
  margin-top: 3px;
  color: var(--hub-success);
}

.verdict-arrow {
  flex: none;
  margin-top: 3px;
  color: var(--hub-muted);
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
  transition: background-color 0.15s ease, border-color 0.15s ease, color 0.15s ease;
}

.snippet-tab:hover {
  background: var(--hub-elevated);
  color: var(--hub-ink);
}

.snippet-tab.active {
  border-color: color-mix(in oklab, var(--hub-accent) 45%, var(--hub-border));
  background: var(--hub-accent-soft);
  color: var(--hub-accent);
}

.code-box {
  border: 1px solid var(--hub-border);
  border-radius: var(--radius-control, 12px);
  background: var(--hub-subtle);
  color: var(--hub-ink);
  overflow: hidden;
}

.code-box-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 10px 14px;
  border-bottom: 1px solid var(--hub-border);
  background: var(--hub-elevated);
  color: var(--hub-muted);
}

.copy-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  border-radius: 8px;
  border: 1px solid var(--hub-border-accented);
  background: var(--hub-card);
  color: var(--hub-text);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition: background-color 0.15s ease, color 0.15s ease, border-color 0.15s ease;
}

.copy-btn:hover {
  background: var(--hub-elevated);
  color: var(--hub-ink);
}

.code-pre {
  margin: 0;
  padding: 14px 16px;
  overflow-x: auto;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12.5px;
  line-height: 1.6;
}

.faq-list {
  display: grid;
  gap: 14px;
}

.faq-item {
  padding: 14px 16px;
  border: 1px solid var(--hub-border);
  border-radius: var(--radius-control, 12px);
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
  border-radius: var(--radius-control, 12px);
  background: var(--hub-subtle);
  color: var(--hub-ink);
  text-decoration: none;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.related-card:hover {
  border-color: var(--hub-border-accented);
  background: var(--hub-elevated);
}

.related-kind {
  font-size: 11px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--hub-accent);
}

@media (max-width: 760px) {
  .growth-hub-shell {
    padding: 18px 14px 48px;
  }
  .verdict-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
