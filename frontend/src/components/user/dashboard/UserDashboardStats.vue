<template>
  <section class="signal-stats space-y-6 min-w-0" :aria-label="t('dashboard.title')">
    <!-- Joined 4-Column Hairline KPI Grid (kedaya studio style) -->
    <UPageGrid class="signal-summary-grid grid-cols-2 gap-3 sm:gap-4 lg:grid-cols-4 lg:gap-px">
      <!-- Balance -->
      <UPageCard
        v-if="!isSimple"
        icon="i-kubai-wallet"
        variant="subtle"
        :ui="statCardUi"
        class="signal-metric signal-metric--balance"
        :class="corner('balance')"
      >
        <template #title>
          <span class="inline-flex items-baseline gap-1">
            <span>{{ t('dashboard.balance') }}</span>
            <span class="signal-unit">USD</span>
          </span>
        </template>
        <div class="space-y-2">
          <p class="dashboard-stat-value truncate font-semibold tracking-[-0.025em] tabular-nums text-primary">
            ${{ formatBalance(balance) }}
          </p>
          <p
            v-if="showTrialCreditGroupsHint"
            data-testid="dashboard-trial-credit-groups-hint"
            :title="t('dashboard.trialCreditNotice.balanceTag', { amount: formatUsd(remainingTrialCredit), groups: trialCreditAllowedGroupsLabel })"
            class="line-clamp-2 rounded-md bg-success/10 px-2 py-1 text-[11px] font-medium leading-4 text-success ring-1 ring-inset ring-success/20"
          >
            {{ t('dashboard.trialCreditNotice.balanceTag', { amount: formatUsd(remainingTrialCredit), groups: trialCreditAllowedGroupsLabel }) }}
          </p>
          <div class="flex items-center justify-between gap-2 pt-0.5">
            <span class="truncate text-xs text-muted">{{ t('common.available') }}</span>
            <button
              type="button"
              class="inline-flex shrink-0 items-center gap-1 rounded-md border border-default bg-elevated/60 px-2 py-0.5 text-[11px] font-medium text-muted transition-colors hover:bg-elevated hover:text-highlighted"
              @click="navigateTo('/purchase')"
            >
              <span>{{ t('nav.recharge') }}</span>
              <span aria-hidden="true">→</span>
            </button>
          </div>
        </div>
      </UPageCard>

      <!-- Today Cost -->
      <UPageCard
        icon="i-kubai-currency-dollar"
        :title="t('dashboard.todayCost')"
        variant="subtle"
        :ui="statCardUi"
        class="signal-metric signal-metric--cost"
        :class="corner('cost')"
      >
        <div class="space-y-1.5">
          <p class="dashboard-stat-value truncate font-semibold tracking-[-0.025em] tabular-nums text-highlighted">
            <span :title="t('dashboard.actual')">${{ formatCost(stats?.today_actual_cost || 0) }}</span>
            <span class="text-xs font-normal text-muted" :title="t('dashboard.standard')"> / ${{ formatCost(stats?.today_cost || 0) }}</span>
          </p>
          <div class="flex items-center justify-between gap-2">
            <p class="truncate text-xs tabular-nums text-muted">
              <span>{{ t('common.total') }}: </span>
              <span class="font-medium text-highlighted" :title="t('dashboard.actual')">${{ formatCost(stats?.total_actual_cost || 0) }}</span>
              <span :title="t('dashboard.standard')"> / ${{ formatCost(stats?.total_cost || 0) }}</span>
            </p>
            <button
              type="button"
              class="inline-flex shrink-0 items-center gap-1 rounded-md border border-default bg-elevated/60 px-2 py-0.5 text-[11px] font-medium text-muted transition-colors hover:bg-elevated hover:text-highlighted"
              @click="navigateTo('/usage')"
            >
              <span>{{ t('common.view') }}</span>
              <span aria-hidden="true">→</span>
            </button>
          </div>
        </div>
      </UPageCard>

      <!-- Today Tokens -->
      <UPageCard
        icon="i-kubai-coins"
        :title="t('dashboard.todayTokens')"
        variant="subtle"
        :ui="statCardUi"
        class="signal-metric signal-metric--tokens"
        :class="corner('tokens')"
      >
        <div class="space-y-1.5">
          <p class="dashboard-stat-value truncate font-semibold tracking-[-0.025em] tabular-nums text-highlighted">
            {{ formatTokens(stats?.today_tokens || 0) }}
          </p>
          <p
            class="truncate text-xs tabular-nums text-muted"
            :title="`${t('dashboard.input')}: ${formatTokens(stats?.today_input_tokens || 0)} / ${t('dashboard.output')}: ${formatTokens(stats?.today_output_tokens || 0)} / ${t('dashboard.cache')}: ${formatTokens((stats?.today_cache_creation_tokens || 0) + (stats?.today_cache_read_tokens || 0))}`"
          >
            {{ t('dashboard.input') }}: {{ formatTokens(stats?.today_input_tokens || 0) }} / {{ t('dashboard.output') }}: {{ formatTokens(stats?.today_output_tokens || 0) }} / {{ t('dashboard.cache') }}: {{ formatTokens((stats?.today_cache_creation_tokens || 0) + (stats?.today_cache_read_tokens || 0)) }}
          </p>
        </div>
      </UPageCard>

      <!-- Today Requests -->
      <UPageCard
        icon="i-kubai-chart-column-increasing"
        :title="t('dashboard.todayRequests')"
        variant="subtle"
        :ui="statCardUi"
        class="signal-metric"
        :class="corner('requests')"
      >
        <div class="space-y-1.5">
          <p class="dashboard-stat-value truncate font-semibold tracking-[-0.025em] tabular-nums text-highlighted">
            {{ formatNumber(stats?.today_requests || 0) }}
          </p>
          <div class="flex items-center justify-between gap-2">
            <p class="truncate text-xs tabular-nums text-muted">
              {{ t('common.total') }}: <span class="font-medium text-highlighted">{{ formatNumber(stats?.total_requests || 0) }}</span>
            </p>
            <button
              type="button"
              class="inline-flex shrink-0 items-center gap-1 rounded-md border border-default bg-elevated/60 px-2 py-0.5 text-[11px] font-medium text-muted transition-colors hover:bg-elevated hover:text-highlighted"
              @click="navigateTo('/usage')"
            >
              <span>{{ t('common.view') }}</span>
              <span aria-hidden="true">→</span>
            </button>
          </div>
        </div>
      </UPageCard>

      <!-- Total Tokens -->
      <UPageCard
        icon="i-kubai-layers"
        :title="t('dashboard.totalTokens')"
        variant="subtle"
        :ui="statCardUi"
        class="signal-metric signal-metric--total"
        :class="corner('total')"
      >
        <div class="space-y-1.5">
          <p class="dashboard-stat-value truncate font-semibold tracking-[-0.025em] tabular-nums text-highlighted">
            {{ formatTokens(stats?.total_tokens || 0) }}
          </p>
          <p
            class="truncate text-xs tabular-nums text-muted"
            :title="`${t('dashboard.input')}: ${formatTokens(stats?.total_input_tokens || 0)} / ${t('dashboard.output')}: ${formatTokens(stats?.total_output_tokens || 0)} / ${t('dashboard.cache')}: ${formatTokens((stats?.total_cache_creation_tokens || 0) + (stats?.total_cache_read_tokens || 0))}`"
          >
            {{ t('dashboard.input') }}: {{ formatTokens(stats?.total_input_tokens || 0) }} / {{ t('dashboard.output') }}: {{ formatTokens(stats?.total_output_tokens || 0) }} / {{ t('dashboard.cache') }}: {{ formatTokens((stats?.total_cache_creation_tokens || 0) + (stats?.total_cache_read_tokens || 0)) }}
          </p>
        </div>
      </UPageCard>

      <!-- API Keys -->
      <UPageCard
        icon="i-kubai-key"
        :title="t('dashboard.apiKeys')"
        variant="subtle"
        :ui="statCardUi"
        class="signal-metric"
        :class="corner('keys')"
      >
        <div class="space-y-1.5">
          <div class="flex flex-wrap items-center gap-2">
            <p class="dashboard-stat-value truncate font-semibold tracking-[-0.025em] tabular-nums text-highlighted">
              {{ stats?.total_api_keys || 0 }}
            </p>
            <UBadge color="success" variant="subtle" size="sm" class="shrink-0 whitespace-nowrap tabular-nums">
              {{ stats?.active_api_keys || 0 }} {{ t('common.active') }}
            </UBadge>
          </div>
          <div class="flex items-center justify-end">
            <button
              type="button"
              class="inline-flex shrink-0 items-center gap-1 rounded-md border border-default bg-elevated/60 px-2 py-0.5 text-[11px] font-medium text-muted transition-colors hover:bg-elevated hover:text-highlighted"
              @click="navigateTo('/keys')"
            >
              <span>{{ t('common.view') }}</span>
              <span aria-hidden="true">→</span>
            </button>
          </div>
        </div>
      </UPageCard>

      <!-- Performance (RPM/TPM) -->
      <UPageCard
        icon="i-kubai-zap"
        :title="t('dashboard.performance')"
        variant="subtle"
        :ui="statCardUi"
        class="signal-reading"
        :class="corner('performance')"
      >
        <div class="space-y-1.5">
          <p class="dashboard-stat-value truncate font-semibold tracking-[-0.025em] tabular-nums text-highlighted">
            {{ formatTokens(stats?.rpm || 0) }} <span class="text-xs font-normal text-muted">RPM</span>
          </p>
          <p class="truncate text-xs tabular-nums text-muted">
            <span class="font-medium text-highlighted">{{ formatTokens(stats?.tpm || 0) }}</span> TPM
          </p>
        </div>
      </UPageCard>

      <!-- Avg Response Time -->
      <UPageCard
        icon="i-kubai-clock"
        :title="t('dashboard.avgResponse')"
        variant="subtle"
        :ui="statCardUi"
        class="signal-reading"
        :class="corner('response')"
      >
        <div class="space-y-1.5">
          <p class="dashboard-stat-value truncate font-semibold tracking-[-0.025em] tabular-nums text-highlighted">
            {{ formatDuration(stats?.average_duration_ms || 0) }}
          </p>
          <p class="truncate text-xs text-muted">{{ t('dashboard.averageTime') }}</p>
        </div>
      </UPageCard>
    </UPageGrid>

    <!-- Row 3: Per-platform breakdown -->
    <div v-if="!isSimple && platformCards.length > 0" class="rounded-xl border border-default bg-default p-5">
      <div class="mb-3.5 flex items-center justify-between">
        <h3 class="text-sm font-semibold text-highlighted">{{ t('dashboard.platformBreakdown') }}</h3>
        <span class="text-xs tabular-nums text-muted">
          {{ t('dashboard.platformCount', { count: platformCount }) }}
        </span>
      </div>
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <div
          v-for="item in platformCards"
          :key="item.platform"
          data-testid="platform-card"
          :data-platform="item.platform"
          :class="[
            'rounded-xl border p-3.5 transition-colors',
            item.isOther
              ? 'border-dashed border-default bg-elevated/40'
              : 'border-default bg-elevated/25'
          ]"
        >
          <div class="flex items-center justify-between gap-2">
            <span class="truncate text-sm font-semibold text-highlighted">
              {{ item.isOther ? t('dashboard.platformOther') : platformLabel(item.platform) }}
            </span>
            <span class="font-mono text-sm font-medium tabular-nums text-highlighted" :title="t('dashboard.actual')">
              ${{ formatCost(item.total_actual_cost) }}
            </span>
          </div>
          <div class="mt-2.5 space-y-1 text-xs">
            <div class="flex items-center justify-between gap-2">
              <span class="text-muted">{{ t('dashboard.todayCost') }}</span>
              <span class="font-mono tabular-nums text-highlighted">${{ formatCost(item.today_actual_cost) }}</span>
            </div>
            <div class="flex items-center justify-between gap-2">
              <span class="text-muted">{{ t('dashboard.requests') }}</span>
              <span class="font-mono tabular-nums text-muted">
                {{ item.total_requests > 0 ? formatNumber(item.total_requests) : '-' }}
              </span>
            </div>
            <div class="flex items-center justify-between gap-2">
              <span class="text-muted">{{ t('dashboard.tokens') }}</span>
              <span class="font-mono tabular-nums text-muted">
                {{ item.total_tokens > 0 ? formatTokens(item.total_tokens) : '-' }}
              </span>
            </div>
          </div>

          <!-- Quota 区：仅当 quota 配置存在、非 __other__ 且至少有一个窗口配了 limit 时显示 -->
          <div v-if="hasAnyLimit(item.quota) && !item.isOther" class="mt-3 space-y-1.5 border-t border-default pt-2.5">
            <p class="text-[10px] font-medium uppercase tracking-wider text-muted">
              {{ t('dashboard.platformQuota.title') }}
            </p>
            <template v-for="w in (['daily', 'weekly', 'monthly'] as const)" :key="w">
              <div v-if="quotaVal(item.quota, `${w}_limit_usd`) != null" class="space-y-1">
                <!-- limit=0：完全禁用 -->
                <template v-if="(quotaVal(item.quota, `${w}_limit_usd`) as number) === 0">
                  <div class="flex items-center justify-between text-xs">
                    <span class="text-muted">{{ t(`dashboard.platformQuota.${w}`) }}</span>
                    <span class="font-mono text-error">{{ t('dashboard.platformQuota.disabled') }}</span>
                  </div>
                  <div class="h-1.5 w-full overflow-hidden rounded-full bg-accented">
                    <div class="h-full w-full rounded-full bg-error" />
                  </div>
                </template>
                <!-- limit>0：正常用量进度条 -->
                <template v-else>
                  <div class="flex items-center justify-between text-xs">
                    <span class="text-muted">{{ t(`dashboard.platformQuota.${w}`) }}</span>
                    <span class="font-mono tabular-nums text-highlighted">
                      ${{ formatUsd((quotaVal(item.quota, `${w}_usage_usd`) as number) ?? 0) }} / ${{ formatUsd(quotaVal(item.quota, `${w}_limit_usd`) as number) }}
                    </span>
                  </div>
                  <div class="h-1.5 w-full overflow-hidden rounded-full bg-accented">
                    <div
                      class="h-full rounded-full transition-all"
                      :class="quotaBarClass(calcPercent((quotaVal(item.quota, `${w}_usage_usd`) as number) ?? 0, quotaVal(item.quota, `${w}_limit_usd`) as number))"
                      :style="{ width: calcPercent((quotaVal(item.quota, `${w}_usage_usd`) as number) ?? 0, quotaVal(item.quota, `${w}_limit_usd`) as number) + '%' }"
                    />
                  </div>
                  <p v-if="quotaVal(item.quota, `${w}_window_resets_at`)" class="text-[10px] tabular-nums text-muted">
                    {{ t('dashboard.platformQuota.resetsAt', { time: formatResetTime(quotaVal(item.quota, `${w}_window_resets_at`) as string) }) }}
                  </p>
                </template>
              </div>
            </template>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { routerKey } from 'vue-router'
import type { PlatformDashboardStats, UserDashboardStats as UserStatsType } from '@/api/usage'
import type { PlatformQuotaItem, TrialCreditStatus } from '@/types'

const statCardUi = {
  root: 'bg-default transition-colors duration-150 hover:bg-muted/65 dark:shadow-[inset_0_1px_0_rgb(255_255_255/0.035)]',
  container: 'gap-y-2 p-3.5 sm:p-5 content-start',
  wrapper: 'flex-none items-start',
  leading: 'mb-0 inline-flex items-center justify-center rounded-lg bg-elevated/80 p-1.5 text-toned ring-1 ring-inset ring-default',
  leadingIcon: 'size-4 text-toned',
  title: 'font-medium tracking-[0.02em] text-muted text-[11px] uppercase',
}

function statCorners(index: number, count: number, columns = 4): string {
  const column = index % columns
  const hasLeft = column > 0
  const hasRight = column < columns - 1 && index + 1 < count
  const hasAbove = index >= columns
  const hasBelow = index + columns < count
  return [
    'lg:rounded-none',
    !hasLeft && !hasAbove && 'lg:rounded-tl-lg',
    !hasRight && !hasAbove && 'lg:rounded-tr-lg',
    !hasLeft && !hasBelow && 'lg:rounded-bl-lg',
    !hasRight && !hasBelow && 'lg:rounded-br-lg',
  ].filter(Boolean).join(' ')
}

interface FusedPlatformCard {
  platform: string
  total_actual_cost: number
  today_actual_cost: number
  total_requests: number
  total_tokens: number
  isOther?: boolean
  quota?: PlatformQuotaItem
}

const props = defineProps<{
  stats: UserStatsType
  balance: number
  isSimple: boolean
  platformQuotas?: PlatformQuotaItem[] | null
  trialCreditStatus?: TrialCreditStatus | null
}>()
const { t } = useI18n()
const router = inject(routerKey, null)

const tiles = computed(() => [...(props.isSimple ? [] : ['balance']), 'cost', 'tokens', 'requests', 'total', 'keys', 'performance', 'response'])
const corner = (tile: string) => statCorners(tiles.value.indexOf(tile), tiles.value.length)

const remainingTrialCredit = computed(() => {
  const raw = props.trialCreditStatus?.remaining_trial_balance ?? 0
  if (!Number.isFinite(raw) || raw <= 0 || props.balance <= 0) return 0
  return Math.min(raw, props.balance)
})

const trialCreditAllowedGroupsLabel = computed(() =>
  (props.trialCreditStatus?.allowed_groups ?? [])
    .map((group) => group.name?.trim())
    .filter((name): name is string => Boolean(name))
    .join(', '),
)

const showTrialCreditGroupsHint = computed(
  () => remainingTrialCredit.value > 0 && trialCreditAllowedGroupsLabel.value.length > 0,
)

const navigateTo = (path: string) => {
  void router?.push(path)
}

const PLATFORM_LABELS: Record<string, string> = {
  anthropic: 'Claude',
  openai: 'OpenAI',
  gemini: 'Gemini',
  antigravity: 'Antigravity',
  grok: 'Grok',
  kimi: 'Kimi',
  zhipu: 'Zhipu GLM',
  deepseek: 'DeepSeek',
  minimax: 'MiniMax',
  typesafe: 'TypeSafe / Jev',
}

const platformLabel = (p: string) => PLATFORM_LABELS[p] ?? p

// 处理"各平台之和 < 总值"的差值：后端按平台聚合时过滤了无法归属平台的行
// （group 与 account 都缺 platform）。这里把差值作为"其他"卡片显式展示，
// 避免 Row 1 总值与 Row 3 平台拆分加总对不上、用户困惑。
const OTHER_THRESHOLD = 0.0001
const platformCards = computed<FusedPlatformCard[]>(() => {
  // 建立 by_platform Map
  const byPlat = new Map<string, PlatformDashboardStats>()
  for (const item of props.stats?.by_platform ?? []) byPlat.set(item.platform, item)

  // 建立 quota Map。三档全空的记录不产生卡片，挂到卡片上也不渲染配额区。
  const byQuota = new Map<string, PlatformQuotaItem>()
  for (const q of props.platformQuotas ?? []) byQuota.set(q.platform, q)

  // 卡片集合 = 有用量的平台 ∪ 至少配置了一档限额的平台。
  // 三档全空的限额记录等价于不限额，不单独产生卡片。
  // 后端 by_platform / quota 接口均不会返回 platform='__other__'，
  // 无需显式排除；__other__ 由下方差值补差逻辑单独追加。
  const platforms = new Set<string>(byPlat.keys())
  for (const [platform, q] of byQuota) {
    if (hasAnyLimit(q)) platforms.add(platform)
  }

  const PLATFORM_ORDER = ['anthropic', 'openai', 'gemini', 'antigravity', 'grok', 'typesafe', 'video']
  const cards: FusedPlatformCard[] = []

  for (const p of platforms) {
    const stat = byPlat.get(p)
    cards.push({
      platform: p,
      total_actual_cost: stat?.total_actual_cost ?? 0,
      today_actual_cost: stat?.today_actual_cost ?? 0,
      total_requests: stat?.total_requests ?? 0,
      total_tokens: stat?.total_tokens ?? 0,
      quota: byQuota.get(p),
    })
  }

  // 排序：按 PLATFORM_ORDER，未知平台按名称排序
  cards.sort((a, b) => {
    const ai = PLATFORM_ORDER.indexOf(a.platform)
    const bi = PLATFORM_ORDER.indexOf(b.platform)
    if (ai === -1 && bi === -1) return a.platform.localeCompare(b.platform)
    if (ai === -1) return 1
    if (bi === -1) return -1
    return ai - bi
  })

  // __other__ 补差逻辑：只对 by_platform 有 usage 数据的总和计算
  const total = props.stats?.total_actual_cost ?? 0
  const today = props.stats?.today_actual_cost ?? 0
  const sumTotal = cards.reduce((s, c) => s + c.total_actual_cost, 0)
  const sumToday = cards.reduce((s, c) => s + c.today_actual_cost, 0)
  const diffTotal = Math.max(0, total - sumTotal)
  const diffToday = Math.max(0, today - sumToday)

  if (diffTotal > OTHER_THRESHOLD || diffToday > OTHER_THRESHOLD) {
    cards.push({
      platform: '__other__',
      total_actual_cost: diffTotal,
      today_actual_cost: diffToday,
      total_requests: 0,
      total_tokens: 0,
      isOther: true,
    })
  }

  return cards
})

// 标题右侧的平台计数 = 实际渲染的平台卡片数，不含"其他"差额卡。
const platformCount = computed(() => platformCards.value.filter((c) => !c.isOther).length)

// Quota helpers

type QuotaWindow = 'daily' | 'weekly' | 'monthly'
type QuotaField = `${QuotaWindow}_limit_usd` | `${QuotaWindow}_usage_usd` | `${QuotaWindow}_window_resets_at`

function quotaVal(q: PlatformQuotaItem | undefined, key: QuotaField): PlatformQuotaItem[QuotaField] {
  return q?.[key]
}

function hasAnyLimit(q: PlatformQuotaItem | undefined): boolean {
  if (!q) return false
  return q.daily_limit_usd != null || q.weekly_limit_usd != null || q.monthly_limit_usd != null
}

function calcPercent(usage: number, limit: number): number {
  if (!limit || limit <= 0) return 0
  return Math.min(100, Math.max(0, Math.round((usage / limit) * 100)))
}

function quotaBarClass(p: number): string {
  if (p >= 95) return 'bg-error'
  if (p >= 75) return 'bg-warning'
  return 'bg-primary'
}

// 与 formatBalance 一致使用 Intl.NumberFormat 做半偶舍入，避免 toFixed 在不同 JS 引擎
// 下偶发截断而非四舍五入（与后端展示精度不一致）。
const usdFormatter = new Intl.NumberFormat('en-US', {
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
})
function formatUsd(n: number): string {
  if (!Number.isFinite(n)) return '0.00'
  return usdFormatter.format(n)
}

function formatResetTime(iso: string | null | undefined): string {
  if (!iso) return ''
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleString(undefined, {
    month: 'numeric',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })
}

const formatBalance = (b: number) =>
  new Intl.NumberFormat('en-US', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2
  }).format(b)

const formatNumber = (n: number) => n.toLocaleString()
const formatCost = (c: number) => c.toFixed(4)
const formatTokens = (t: number) => {
  if (t >= 1_000_000) return `${(t / 1_000_000).toFixed(1)}M`
  if (t >= 1000) return `${(t / 1000).toFixed(1)}K`
  return t.toString()
}
const formatDuration = (ms: number) => ms >= 1000 ? `${(ms / 1000).toFixed(2)}s` : `${ms.toFixed(0)}ms`
</script>

<style scoped>
.signal-summary-grid > * {
  position: relative;
  --metric-ink: var(--ui-text-toned);
  min-width: 0;
  overflow-wrap: anywhere;
  font-variant-numeric: tabular-nums;
}
.signal-summary-grid > .signal-metric--balance {
  --metric-ink: var(--ui-primary);
  background: color-mix(in oklab, var(--ui-primary) 5%, var(--ui-bg));
}
.signal-summary-grid > .signal-metric--cost { --metric-ink: var(--ui-warning); }
.signal-summary-grid > :is(.signal-metric--tokens, .signal-metric--total) { --metric-ink: var(--ui-info); }
.signal-summary-grid > .signal-reading { --metric-ink: var(--ui-success); }
.signal-summary-grid :deep([data-slot='wrapper']) {
  flex-direction: row;
  align-items: center;
  gap: 0.5rem;
}
.signal-summary-grid :deep([data-slot='leading']) {
  flex: none;
  margin: 0;
  background: color-mix(in oklab, var(--metric-ink) 9%, transparent);
  --tw-ring-color: color-mix(in oklab, var(--metric-ink) 14%, transparent);
}
.signal-summary-grid :deep([data-slot='leadingIcon']) {
  color: var(--metric-ink);
}
.signal-summary-grid :deep(.dashboard-stat-value) {
  font-size: clamp(1.25rem, 2vw, 1.625rem);
}
.signal-unit {
  color: var(--ui-text-muted);
  font-size: 0.6875rem;
  font-weight: 500;
}
</style>
