<template>
  <div class="model-plaza-content space-y-5">
    <UserPageHeader
      v-if="!embedded"
      flush
      :title="t('modelPlaza.title')"
      :description="t('modelPlaza.description')"
    />

    <!-- 全局价格说明(管理员配置,Markdown) -->
    <div
      v-if="descriptionHtml"
      class="plaza-description px-1 py-3 text-sm"
      v-html="descriptionHtml"
    ></div>

    <!-- 加载/错误/空 -->
    <div
      v-if="loading"
      class="min-h-[560px] space-y-4"
      role="status"
      :aria-label="t('common.loading')"
      data-testid="plaza-loading-skeleton"
    >
      <div class="grid grid-cols-1 gap-2 sm:grid-cols-[1fr_180px_130px_auto]">
        <div class="h-10 animate-pulse rounded-xl bg-elevated/70 motion-reduce:animate-none" />
        <div class="h-10 animate-pulse rounded-xl bg-elevated/70 motion-reduce:animate-none" />
        <div class="h-10 animate-pulse rounded-xl bg-elevated/70 motion-reduce:animate-none" />
        <div class="hidden h-10 w-24 animate-pulse rounded-xl bg-elevated/60 sm:block motion-reduce:animate-none" />
      </div>
      <div class="flex gap-2 border-b border-default pb-2">
        <div v-for="i in 5" :key="`tab-sk-${i}`" class="h-7 w-20 animate-pulse rounded-lg bg-elevated/60 motion-reduce:animate-none" />
      </div>
      <div v-for="i in 2" :key="`card-sk-${i}`" class="space-y-3 rounded-xl border border-default bg-default p-4">
        <div class="flex items-center justify-between gap-3">
          <div class="h-5 w-44 animate-pulse rounded bg-elevated/70 motion-reduce:animate-none" />
          <div class="h-5 w-16 animate-pulse rounded bg-elevated/60 motion-reduce:animate-none" />
        </div>
        <div class="space-y-2">
          <div v-for="r in 4" :key="`row-sk-${i}-${r}`" class="h-11 animate-pulse rounded-lg bg-elevated/50 motion-reduce:animate-none" />
        </div>
      </div>
    </div>

    <div
      v-else-if="error"
      role="alert"
      class="plaza-status plaza-status-error flex flex-col items-center gap-3 rounded-xl"
      data-testid="plaza-load-error"
    >
      <p>{{ t('modelPlaza.loadFailed') }}</p>
      <UButton
        type="button"
        color="neutral"
        variant="outline"
        icon="i-kubai-rotate-cw"
        class="max-sm:min-h-11"
        data-testid="plaza-retry-btn"
        @click="handleRetry"
      >
        {{ t('publicSite.performance.retry') }}
      </UButton>
    </div>

    <template v-else>
      <!-- 筛选区:搜索 + 分组 + 倍率 + 导出 CSV + 重置 / 下划线平台页签 / 分组快捷筛选条 -->
      <PlazaFilterBar
        :platforms="platforms"
        :groups="groupOptions"
        :rates="rates"
        :platform="selectedPlatform"
        :group-id="selectedGroupId"
        :rate="selectedRate"
        :search="searchQuery"
        :can-export-csv="exportableEntryCount > 0"
        @update:platform="selectedPlatform = $event"
        @update:group-id="selectedGroupId = $event"
        @update:rate="selectedRate = $event"
        @update:search="searchQuery = $event"
        @export-csv="exportCsv"
        @reset="resetFilters"
      />

      <!-- 分组分节的模型清单(按生效倍率升序) -->
      <div v-if="filteredGroups.length > 0" class="space-y-5">
        <PlazaGroupSection
          v-for="g in filteredGroups"
          :key="g.id"
          :group="g"
          model-details
          @select-model="openModelDetail($event, g.id)"
        />
      </div>
      <div
        v-else
        class="plaza-status flex flex-col items-center gap-3 rounded-xl"
        data-testid="plaza-empty-state"
      >
        <p>{{ hasActiveFilters ? t('modelPlaza.noSearchResult') : t('modelPlaza.empty') }}</p>
        <UButton
          v-if="hasActiveFilters"
          type="button"
          color="neutral"
          variant="outline"
          icon="i-kubai-rotate-ccw"
          class="max-sm:min-h-11"
          data-testid="plaza-clear-filters-btn"
          @click="resetFilters"
        >
          {{ t('modelPlaza.filters.clearFilters') }}
        </UButton>
      </div>

      <!-- 独立形态底部紧凑 SEO Provider Hub 导航条(不膨胀页头) -->
      <nav
        v-if="!embedded && platforms.length > 0"
        class="plaza-provider-hub-strip"
        data-testid="provider-hub-links"
        :aria-label="hubCopy.hubStripLabel"
      >
        <span class="plaza-provider-hub-label">{{ hubCopy.hubStripLabel }}:</span>
        <RouterLink
          v-for="p in platforms"
          :key="`hub-${p}`"
          :to="providerPricingPath(p, activeLocale)"
          class="plaza-provider-hub-link"
          @pointerenter="prefetchPath(providerPricingPath(p, activeLocale))"
          @focus="prefetchPath(providerPricingPath(p, activeLocale))"
        >
          {{ providerHubDisplayName(p, platformLabel(p)) }}
        </RouterLink>
        <RouterLink
          :to="providerPricingPath('claude-code', activeLocale)"
          class="plaza-provider-hub-link"
          @pointerenter="prefetchPath(providerPricingPath('claude-code', activeLocale))"
          @focus="prefetchPath(providerPricingPath('claude-code', activeLocale))"
        >
          Claude Code
        </RouterLink>
        <RouterLink
          :to="comparePath('openrouter', activeLocale)"
          class="plaza-provider-hub-link"
          @pointerenter="prefetchPath(comparePath('openrouter', activeLocale))"
          @focus="prefetchPath(comparePath('openrouter', activeLocale))"
        >
          vs OpenRouter
        </RouterLink>
        <RouterLink
          :to="guidePath('codex', activeLocale)"
          class="plaza-provider-hub-link"
          @pointerenter="prefetchPath(guidePath('codex', activeLocale))"
          @focus="prefetchPath(guidePath('codex', activeLocale))"
        >
          Codex CLI
        </RouterLink>
        <RouterLink
          :to="guidePath('opencode', activeLocale)"
          class="plaza-provider-hub-link"
          @pointerenter="prefetchPath(guidePath('opencode', activeLocale))"
          @focus="prefetchPath(guidePath('opencode', activeLocale))"
        >
          OpenCode
        </RouterLink>
        <span class="plaza-provider-hub-verified" data-testid="catalog-verified-date">
          {{ hubCopy.verifiedBadge(verifiedDate) }}
        </span>
      </nav>
    </template>

    <PlazaModelDetail
      v-if="selectedDetail"
      :model="selectedDetail.model"
      :groups="detailGroups"
      :initial-group-id="selectedDetail.groupId"
      @close="selectedDetail = null"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, getCurrentInstance, onBeforeUnmount, ref, unref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { marked } from 'marked'
import { sanitizeMarkdownHtml } from '@/utils/sanitize'
import UserPageHeader from '@/components/user/UserPageHeader.vue'
import PlazaFilterBar, { type PlazaFilterGroupOption } from './PlazaFilterBar.vue'
import PlazaGroupSection from './PlazaGroupSection.vue'
import { groupRate, groupsForPlazaModel, modelRate } from './catalogPricing'
import { BILLING_MODE_TOKEN } from '@/constants/channel'
import { prefetchPath } from '@/composables/useRoutePrefetch'
import { platformLabel } from '@/utils/platformColors'
import { matchesDeepSeekToolQuery } from '@/utils/deepseekTools'
import { matchesVideoVendorQuery } from '@/utils/videoModels'
import { getProviderPricingCopy, providerHubDisplayName, providerPricingPath } from '@/utils/providerPricing'
import { comparePath, guidePath } from '@/data/seoGrowthHubs'
import type { ModelPlazaGroup, ModelPlazaResponse, PlazaModel } from '@/api/modelPlaza'

const PlazaModelDetail = defineAsyncComponent(() => import('./PlazaModelDetail.vue'))

const props = defineProps<{
  response: ModelPlazaResponse | null
  loading: boolean
  error?: boolean
  /** 后台内嵌形态(AppLayout 内):隐藏页头与公开 SEO 链接条。 */
  embedded?: boolean
}>()

const emit = defineEmits<{
  retry: []
}>()

const i18n = useI18n()
const { t } = i18n
const activeLocale = computed(() => unref(i18n.locale) || 'en')
const instance = getCurrentInstance()

function tryUseRoute() {
  try {
    return useRoute()
  } catch {
    return null
  }
}
const route = tryUseRoute()

const hubCopy = computed(() => getProviderPricingCopy(activeLocale.value))
const verifiedDate = computed(() => new Date().toISOString().slice(0, 10))

const initialSearch = typeof route?.query?.search === 'string' ? route.query.search : ''
const selectedPlatform = ref<string>('all')
const selectedGroupId = ref<number | 'all'>('all')
const selectedRate = ref<number | 'all'>('all')
const searchQuery = ref(initialSearch)
const debouncedSearchQuery = ref(initialSearch)
const selectedDetail = ref<{ model: PlazaModel; groupId: number } | null>(null)

const SEARCH_DEBOUNCE_MS = 120
let searchDebounceTimer: ReturnType<typeof setTimeout> | null = null

function clearSearchDebounceTimer() {
  if (searchDebounceTimer !== null) {
    clearTimeout(searchDebounceTimer)
    searchDebounceTimer = null
  }
}

watch(
  () => route?.query?.search,
  (value) => {
    const next = typeof value === 'string' ? value : ''
    if (next !== searchQuery.value) {
      clearSearchDebounceTimer()
      searchQuery.value = next
      debouncedSearchQuery.value = next
    }
  }
)

watch(searchQuery, (value) => {
  clearSearchDebounceTimer()
  if (value.trim() === '') {
    debouncedSearchQuery.value = ''
    return
  }
  searchDebounceTimer = setTimeout(() => {
    searchDebounceTimer = null
    debouncedSearchQuery.value = value
  }, SEARCH_DEBOUNCE_MS)
})

onBeforeUnmount(clearSearchDebounceTimer)

const hasActiveFilters = computed(
  () =>
    searchQuery.value.trim() !== '' ||
    selectedPlatform.value !== 'all' ||
    selectedGroupId.value !== 'all' ||
    selectedRate.value !== 'all'
)

function resetFilters() {
  clearSearchDebounceTimer()
  selectedPlatform.value = 'all'
  selectedGroupId.value = 'all'
  selectedRate.value = 'all'
  searchQuery.value = ''
  debouncedSearchQuery.value = ''
}

function handleRetry() {
  emit('retry')
  if (!instance?.vnode.props?.onRetry && typeof window !== 'undefined') {
    window.location.reload()
  }
}

const descriptionHtml = computed(() => {
  const md = props.response?.description?.trim()
  if (!md) return ''
  return sanitizeMarkdownHtml(marked.parse(md) as string)
})

const effectiveRate = groupRate

const allGroups = computed(() => props.response?.groups ?? [])

const sortedAllGroups = computed(() =>
  [...allGroups.value].sort(
    (a, b) => effectiveRate(a) - effectiveRate(b) || a.name.trim().localeCompare(b.name.trim())
  )
)

function groupPlatforms(g: ModelPlazaGroup): string[] {
  if (g.platform === 'composite') {
    return [...new Set(g.models.map((m) => m.platform).filter(Boolean))]
  }
  return g.platform ? [g.platform] : []
}

const platforms = computed(() =>
  [...new Set(allGroups.value.flatMap((g) => groupPlatforms(g)).filter(Boolean))].sort()
)

const groupOptions = computed<PlazaFilterGroupOption[]>(() =>
  sortedAllGroups.value.map((g) => {
    const concretePlatforms = groupPlatforms(g)
    const modelCount =
      selectedPlatform.value !== 'all' && g.platform === 'composite'
        ? g.models.filter((m) => m.platform === selectedPlatform.value).length
        : g.models.length
    return {
      id: g.id,
      name: g.name,
      platform: g.platform,
      platforms: concretePlatforms,
      rate: effectiveRate(g),
      modelCount,
    }
  })
)

/** 全量生效倍率;冲突维度点击时由 FilterBar 自动放宽。 */
const rates = computed(() =>
  [...new Set(allGroups.value.map(effectiveRate))].sort((a, b) => a - b)
)

const detailGroups = computed(() =>
  groupsForPlazaModel(allGroups.value, selectedDetail.value?.model ?? null)
)

/** 数据刷新后清理失效筛选项与详情弹窗状态。 */
watch(allGroups, () => {
  if (selectedPlatform.value !== 'all' && !platforms.value.includes(selectedPlatform.value)) {
    selectedPlatform.value = 'all'
  }
  if (selectedGroupId.value !== 'all' && !allGroups.value.some((g) => g.id === selectedGroupId.value)) {
    selectedGroupId.value = 'all'
  }
  if (selectedDetail.value && !detailGroups.value.length) {
    selectedDetail.value = null
  }
})

watch(rates, (list) => {
  if (selectedRate.value !== 'all' && !list.includes(selectedRate.value)) {
    selectedRate.value = 'all'
  }
})

const filteredGroups = computed(() => {
  let groups = sortedAllGroups.value

  if (selectedPlatform.value !== 'all') {
    const targetPlatform = selectedPlatform.value
    groups = groups
      .filter((g) => g.platform === targetPlatform || g.models.some((m) => m.platform === targetPlatform))
      .map((g) =>
        g.platform === targetPlatform
          ? g
          : { ...g, models: g.models.filter((m) => m.platform === targetPlatform) }
      )
      .filter((g) => g.models.length > 0)
  }

  if (selectedGroupId.value !== 'all') {
    groups = groups.filter((g) => g.id === selectedGroupId.value)
  }

  if (selectedRate.value !== 'all') {
    groups = groups.filter((g) => effectiveRate(g) === selectedRate.value)
  }

  // 模型搜索:支持多关键词匹配模型名/分组名/平台名,分组内只留命中模型,整组无命中则隐藏。
  const terms = debouncedSearchQuery.value.toLowerCase().trim().split(/\s+/).filter(Boolean)
  if (terms.length > 0) {
    groups = groups
      .map((g) => ({
        ...g,
        models: g.models.filter((m) => {
          const fields = [m.name, g.name, m.platform, platformLabel(m.platform)].map((v) =>
            v.toLowerCase()
          )
          return terms.every((term) =>
            fields.some((field) => field.includes(term)) ||
            matchesDeepSeekToolQuery(m.name, term) ||
            matchesVideoVendorQuery(m.name, term)
          )
        }),
      }))
      .filter((g) => g.models.length > 0)
  }

  return groups
})

const exportableEntryCount = computed(() =>
  filteredGroups.value.reduce((sum, g) => sum + g.models.length, 0)
)

function openModelDetail(model: PlazaModel, groupId: number) {
  selectedDetail.value = { model, groupId }
}

/** Export source prices with explicit units and the applicable rate, preserving all pricing details. */
function exportCsv() {
  const entries = filteredGroups.value.flatMap((group) =>
    group.models.map((model) => ({ group, model }))
  )
  if (!entries.length) return

  const cell = (value: unknown) => {
    let text = value == null ? '' : String(value)
    // eslint-disable-next-line no-control-regex -- CSV formula detection also skips leading ASCII control characters.
    if (/^[\s\u0000-\u001f]*[=+@-]/.test(text)) text = `'${text}`
    return `"${text.replace(/"/g, '""')}"`
  }

  const columns = [
    t('publicSite.models.csv.provider'),
    t('publicSite.models.csv.model'),
    t('publicSite.models.csv.group'),
    t('publicSite.models.csv.billingMode'),
    t('publicSite.models.csv.effectiveRate'),
    t('publicSite.models.csv.inputPrice'),
    t('publicSite.models.csv.outputPrice'),
    t('publicSite.models.csv.cacheWritePrice'),
    t('publicSite.models.csv.cacheReadPrice'),
    t('publicSite.models.csv.requestPrice'),
    t('publicSite.models.csv.pricing'),
    t('publicSite.models.csv.longContextBasis'),
    t('publicSite.models.csv.timePricing'),
    t('publicSite.models.csv.peakPricing'),
    t('publicSite.models.csv.officialPricing'),
  ]

  const rows = entries.map(({ group, model }) => [
    model.platform,
    model.name,
    group.name,
    model.pricing?.billing_mode || BILLING_MODE_TOKEN,
    modelRate(model, group),
    model.pricing?.input_price,
    model.pricing?.output_price,
    model.pricing?.cache_write_price,
    model.pricing?.cache_read_price,
    model.pricing?.per_request_price,
    JSON.stringify(model.pricing),
    model.long_context_basis ?? '',
    JSON.stringify(model.time_pricing ?? null),
    JSON.stringify({
      enabled: group.peak_rate_enabled,
      start: group.peak_start,
      end: group.peak_end,
      multiplier: group.peak_rate_multiplier,
    }),
    JSON.stringify(model.official_pricing),
  ])

  const blob = new Blob(
    ['\uFEFF', [columns, ...rows].map((row) => row.map(cell).join(',')).join('\r\n')],
    { type: 'text/csv;charset=utf-8' }
  )
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = 'model-pricing.csv'
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
}
</script>

<style scoped>
@reference "../../style.css";

.model-plaza-content {
  min-width: 0;
  color: var(--signal-text, var(--ui-text));
}

.model-plaza-content :deep(.plaza-group) {
  content-visibility: auto;
  contain-intrinsic-size: auto 320px;
}

.plaza-status {
  padding: 32px 20px;
  border: 1px dashed var(--signal-line, var(--ui-border));
  color: var(--signal-muted, var(--ui-text-muted));
  text-align: center;
  font-size: 14px;
}

.plaza-status-error {
  border-style: solid;
  border-color: color-mix(in oklab, var(--ui-error) 35%, transparent);
  background: color-mix(in oklab, var(--ui-error) 6%, transparent);
  color: var(--ui-error);
}

.plaza-description {
  border-bottom: 1px solid var(--signal-line, var(--ui-border));
  line-height: 1.7;
  overflow-wrap: anywhere;
}

.plaza-description :deep(h1),
.plaza-description :deep(h2),
.plaza-description :deep(h3) {
  @apply mb-2 mt-3 font-semibold text-highlighted first:mt-0;
}

.plaza-description :deep(p) {
  @apply mb-2 text-default last:mb-0;
}

.plaza-description :deep(a) {
  @apply text-primary-600 underline underline-offset-4 hover:text-primary-700 dark:text-primary-300;
}

.plaza-description :deep(ul) {
  @apply mb-2 list-disc pl-5;
}

.plaza-description :deep(ol) {
  @apply mb-2 list-decimal pl-5;
}

.plaza-description :deep(li) {
  @apply mb-0.5 text-default;
}

.plaza-description :deep(code) {
  @apply rounded bg-muted px-1.5 py-0.5 font-mono text-xs;
}

.plaza-description :deep(blockquote) {
  @apply my-2 border-l-4 border-default pl-3 text-muted;
}

.plaza-provider-hub-strip {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 8px;
  padding-top: 14px;
  border-top: 1px solid var(--signal-line, var(--ui-border));
  font-size: 12px;
  color: var(--signal-muted, var(--ui-text-muted));
}

.plaza-provider-hub-label {
  font-weight: 500;
}

.plaza-provider-hub-link {
  display: inline-flex;
  align-items: center;
  padding: 2px 9px;
  border: 1px solid var(--signal-line, var(--ui-border));
  border-radius: 999px;
  background: var(--signal-surface, var(--ui-bg));
  color: var(--signal-text, var(--ui-text));
  font-weight: 500;
  text-decoration: none;
  transition: border-color 140ms ease, color 140ms ease, background-color 140ms ease;
}

@media (hover: hover) and (pointer: fine) {
  .plaza-provider-hub-link:hover {
    border-color: var(--signal-accent, var(--ui-primary));
    background: var(--signal-accent-soft, color-mix(in oklab, var(--ui-primary) 10%, transparent));
    color: var(--signal-accent, var(--ui-primary));
  }
}

.plaza-provider-hub-verified {
  margin-left: auto;
  font-size: 11.5px;
  color: var(--signal-muted, var(--ui-text-muted));
}
</style>
