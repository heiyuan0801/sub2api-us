<template>
  <AppLayout>
    <div class="signal-admin-dashboard flex min-w-0 flex-col gap-5 sm:gap-6">
      <PageHeader
        :title="t('admin.dashboard.title')"
        :description="t('admin.dashboard.description')"
      >
        <template #actions>
          <UButton
            color="neutral"
            variant="outline"
            size="sm"
            class="shadow-none"
            :disabled="loading || chartsLoading"
            @click="loadDashboardStats"
          >
            <template #leading>
              <Icon
                name="refresh"
                size="xs"
                :stroke-width="1.75"
                :class="{ 'animate-spin': loading || chartsLoading }"
              />
            </template>
            <span>{{ t('common.refresh') }}</span>
          </UButton>
        </template>
      </PageHeader>

      <!-- Loading State: joined 4-column hairline KPI skeleton -->
      <div v-if="loading" class="space-y-6">
        <div class="grid grid-cols-2 gap-3 sm:gap-4 lg:grid-cols-4 lg:gap-px">
          <div
            v-for="i in 8"
            :key="`kpi-sk-${i}`"
            class="h-32 rounded-xl bg-default p-4 ring-1 ring-default sm:p-5"
            :class="statCorner(i - 1, 8)"
          >
            <Skeleton class="mb-3 size-8 rounded-lg" />
            <Skeleton class="h-3 w-20" />
            <Skeleton class="mt-2.5 h-7 w-28" />
          </div>
        </div>

        <div class="grid grid-cols-1 gap-3 md:grid-cols-2">
          <Skeleton class="h-16 rounded-xl" />
          <Skeleton class="h-16 rounded-xl" />
        </div>

        <Skeleton class="h-12 rounded-xl" />
        <div class="grid grid-cols-1 gap-5 lg:grid-cols-2">
          <div
            v-for="i in 2"
            :key="`chart-sk-${i}`"
            class="rounded-xl border border-default bg-default p-5"
          >
            <Skeleton class="mb-4 h-4 w-36" />
            <Skeleton class="h-60 w-full rounded-lg" />
          </div>
        </div>
      </div>

      <template v-else-if="stats">
        <!-- Joined 2x4 Hairline Matte-Carbon KPI Grid -->
        <div class="grid grid-cols-2 gap-3 sm:gap-4 lg:grid-cols-4 lg:gap-px">
          <!-- 1. Total API Keys -->
          <div
            class="flex flex-col gap-2 rounded-xl bg-default p-3.5 ring-1 ring-default transition-colors duration-150 hover:bg-muted/65 dark:shadow-[inset_0_1px_0_rgb(255_255_255/0.035)] sm:p-5"
            :class="statCorner(0, 8)"
          >
            <div class="flex items-center justify-between gap-2">
              <span class="inline-flex items-center justify-center rounded-lg bg-elevated/80 p-2 text-toned ring-1 ring-inset ring-default">
                <Icon name="key" size="sm" :stroke-width="1.75" />
              </span>
            </div>
            <p class="truncate text-[11px] font-medium uppercase tracking-[0.02em] text-muted">
              {{ t('admin.dashboard.apiKeys') }}
            </p>
            <div class="flex min-w-0 flex-wrap items-center gap-1.5 sm:gap-2">
              <span class="truncate text-xl font-semibold leading-tight tracking-[-0.02em] tabular-nums text-highlighted sm:text-2xl">
                {{ formatNumber(stats.total_api_keys) }}
              </span>
              <UBadge color="success" variant="subtle" size="xs">
                {{ stats.active_api_keys }} {{ t('common.active') }}
              </UBadge>
            </div>
          </div>

          <!-- 2. Service Accounts -->
          <div
            class="flex flex-col gap-2 rounded-xl bg-default p-3.5 ring-1 ring-default transition-colors duration-150 hover:bg-muted/65 dark:shadow-[inset_0_1px_0_rgb(255_255_255/0.035)] sm:p-5"
            :class="statCorner(1, 8)"
          >
            <div class="flex items-center justify-between gap-2">
              <span
                class="inline-flex items-center justify-center rounded-lg p-2 ring-1 ring-inset"
                :class="
                  stats.error_accounts > 0
                    ? 'bg-error/10 text-error ring-error/25'
                    : 'bg-elevated/80 text-toned ring-default'
                "
              >
                <Icon name="server" size="sm" :stroke-width="1.75" />
              </span>
              <button
                type="button"
                class="inline-flex shrink-0 items-center gap-1 rounded-md px-2 py-0.5 text-[11px] font-medium text-muted ring-1 ring-inset ring-default transition-colors hover:bg-elevated hover:text-highlighted"
                @click="router.push('/admin/accounts')"
              >
                <span>{{ t('common.view') }}</span>
                <span aria-hidden="true">→</span>
              </button>
            </div>
            <p class="truncate text-[11px] font-medium uppercase tracking-[0.02em] text-muted">
              {{ t('admin.dashboard.accounts') }}
            </p>
            <div class="flex min-w-0 flex-wrap items-center gap-1.5 sm:gap-2">
              <span class="truncate text-xl font-semibold leading-tight tracking-[-0.02em] tabular-nums text-highlighted sm:text-2xl">
                {{ formatNumber(stats.total_accounts) }}
              </span>
              <UBadge color="success" variant="subtle" size="xs">
                {{ stats.normal_accounts }} {{ t('common.active') }}
              </UBadge>
              <UBadge v-if="stats.error_accounts > 0" color="error" variant="subtle" size="xs">
                {{ stats.error_accounts }} {{ t('common.error') }}
              </UBadge>
            </div>
          </div>

          <!-- 3. Today Requests -->
          <div
            class="flex flex-col gap-2 rounded-xl bg-default p-3.5 ring-1 ring-default transition-colors duration-150 hover:bg-muted/65 dark:shadow-[inset_0_1px_0_rgb(255_255_255/0.035)] sm:p-5"
            :class="statCorner(2, 8)"
          >
            <div class="flex items-center justify-between gap-2">
              <span class="inline-flex items-center justify-center rounded-lg bg-elevated/80 p-2 text-toned ring-1 ring-inset ring-default">
                <Icon name="chart" size="sm" :stroke-width="1.75" />
              </span>
              <button
                type="button"
                class="inline-flex shrink-0 items-center gap-1 rounded-md px-2 py-0.5 text-[11px] font-medium text-muted ring-1 ring-inset ring-default transition-colors hover:bg-elevated hover:text-highlighted"
                @click="router.push('/admin/usage')"
              >
                <span>{{ t('common.view') }}</span>
                <span aria-hidden="true">→</span>
              </button>
            </div>
            <p class="truncate text-[11px] font-medium uppercase tracking-[0.02em] text-muted">
              {{ t('admin.dashboard.todayRequests') }}
            </p>
            <div class="flex min-w-0 flex-wrap items-center gap-1.5 sm:gap-2">
              <span class="truncate text-xl font-semibold leading-tight tracking-[-0.02em] tabular-nums text-highlighted sm:text-2xl">
                {{ formatNumber(stats.today_requests) }}
              </span>
            </div>
            <p class="truncate text-xs leading-relaxed text-muted tabular-nums">
              {{ t('common.total') }}:
              <span class="font-medium text-highlighted">{{ formatNumber(stats.total_requests) }}</span>
            </p>
          </div>

          <!-- 4. Users -->
          <div
            class="flex flex-col gap-2 rounded-xl bg-default p-3.5 ring-1 ring-default transition-colors duration-150 hover:bg-muted/65 dark:shadow-[inset_0_1px_0_rgb(255_255_255/0.035)] sm:p-5"
            :class="statCorner(3, 8)"
          >
            <div class="flex items-center justify-between gap-2">
              <span class="inline-flex items-center justify-center rounded-lg bg-elevated/80 p-2 text-toned ring-1 ring-inset ring-default">
                <Icon name="userPlus" size="sm" :stroke-width="1.75" />
              </span>
              <button
                type="button"
                class="inline-flex shrink-0 items-center gap-1 rounded-md px-2 py-0.5 text-[11px] font-medium text-muted ring-1 ring-inset ring-default transition-colors hover:bg-elevated hover:text-highlighted"
                @click="router.push('/admin/users')"
              >
                <span>{{ t('common.view') }}</span>
                <span aria-hidden="true">→</span>
              </button>
            </div>
            <p class="truncate text-[11px] font-medium uppercase tracking-[0.02em] text-muted">
              {{ t('admin.dashboard.users') }}
            </p>
            <div class="flex min-w-0 flex-wrap items-center gap-1.5 sm:gap-2">
              <span class="truncate text-xl font-semibold leading-tight tracking-[-0.02em] tabular-nums text-highlighted sm:text-2xl">
                +{{ formatNumber(stats.today_new_users) }}
              </span>
            </div>
            <p class="truncate text-xs leading-relaxed text-muted tabular-nums">
              {{ t('common.total') }}:
              <span class="font-medium text-highlighted">{{ formatNumber(stats.total_users) }}</span>
            </p>
          </div>

          <!-- 5. Today Tokens -->
          <div
            class="flex flex-col gap-2 rounded-xl bg-default p-3.5 ring-1 ring-default transition-colors duration-150 hover:bg-muted/65 dark:shadow-[inset_0_1px_0_rgb(255_255_255/0.035)] sm:p-5"
            :class="statCorner(4, 8)"
          >
            <div>
              <span class="inline-flex items-center justify-center rounded-lg bg-elevated/80 p-2 text-toned ring-1 ring-inset ring-default">
                <Icon name="cube" size="sm" :stroke-width="1.75" />
              </span>
            </div>
            <p class="truncate text-[11px] font-medium uppercase tracking-[0.02em] text-muted">
              {{ t('admin.dashboard.todayTokens') }}
            </p>
            <span class="truncate text-xl font-semibold leading-tight tracking-[-0.02em] tabular-nums text-highlighted sm:text-2xl">
              {{ formatTokens(stats.today_tokens) }}
            </span>
            <p class="truncate text-xs leading-relaxed tabular-nums">
              <span
                class="font-medium text-emerald-600 dark:text-emerald-400"
                :title="t('admin.dashboard.actual')"
              >${{ formatCost(stats.today_actual_cost) }}</span>
              <span class="text-dimmed"> / </span>
              <span
                class="font-medium text-amber-600 dark:text-amber-400"
                :title="t('admin.dashboard.accountCost')"
              >${{ formatCost(stats.today_account_cost) }}</span>
              <span class="text-dimmed"> / </span>
              <span
                class="text-muted"
                :title="t('admin.dashboard.standard')"
              >${{ formatCost(stats.today_cost) }}</span>
            </p>
          </div>

          <!-- 6. Total Tokens -->
          <div
            class="flex flex-col gap-2 rounded-xl bg-default p-3.5 ring-1 ring-default transition-colors duration-150 hover:bg-muted/65 dark:shadow-[inset_0_1px_0_rgb(255_255_255/0.035)] sm:p-5"
            :class="statCorner(5, 8)"
          >
            <div>
              <span class="inline-flex items-center justify-center rounded-lg bg-elevated/80 p-2 text-toned ring-1 ring-inset ring-default">
                <Icon name="database" size="sm" :stroke-width="1.75" />
              </span>
            </div>
            <p class="truncate text-[11px] font-medium uppercase tracking-[0.02em] text-muted">
              {{ t('admin.dashboard.totalTokens') }}
            </p>
            <span class="truncate text-xl font-semibold leading-tight tracking-[-0.02em] tabular-nums text-highlighted sm:text-2xl">
              {{ formatTokens(stats.total_tokens) }}
            </span>
            <p class="truncate text-xs leading-relaxed tabular-nums">
              <span
                class="font-medium text-emerald-600 dark:text-emerald-400"
                :title="t('admin.dashboard.actual')"
              >${{ formatCost(stats.total_actual_cost) }}</span>
              <span class="text-dimmed"> / </span>
              <span
                class="font-medium text-amber-600 dark:text-amber-400"
                :title="t('admin.dashboard.accountCost')"
              >${{ formatCost(stats.total_account_cost) }}</span>
              <span class="text-dimmed"> / </span>
              <span
                class="text-muted"
                :title="t('admin.dashboard.standard')"
              >${{ formatCost(stats.total_cost) }}</span>
            </p>
          </div>

          <!-- 7. Performance (RPM/TPM) -->
          <div
            class="flex flex-col gap-2 rounded-xl bg-default p-3.5 ring-1 ring-default transition-colors duration-150 hover:bg-muted/65 dark:shadow-[inset_0_1px_0_rgb(255_255_255/0.035)] sm:p-5"
            :class="statCorner(6, 8)"
          >
            <div>
              <span class="inline-flex items-center justify-center rounded-lg bg-elevated/80 p-2 text-toned ring-1 ring-inset ring-default">
                <Icon name="bolt" size="sm" :stroke-width="1.75" />
              </span>
            </div>
            <p class="truncate text-[11px] font-medium uppercase tracking-[0.02em] text-muted">
              {{ t('admin.dashboard.performance') }}
            </p>
            <div class="flex items-baseline gap-1.5">
              <span class="truncate text-xl font-semibold leading-tight tracking-[-0.02em] tabular-nums text-highlighted sm:text-2xl">
                {{ formatTokens(stats.rpm) }}
              </span>
              <span class="text-xs font-medium text-muted">RPM</span>
            </div>
            <p class="truncate text-xs leading-relaxed text-muted tabular-nums">
              <span class="font-medium text-highlighted">{{ formatTokens(stats.tpm) }}</span>
              TPM
            </p>
          </div>

          <!-- 8. Avg Response Time -->
          <div
            class="flex flex-col gap-2 rounded-xl bg-default p-3.5 ring-1 ring-default transition-colors duration-150 hover:bg-muted/65 dark:shadow-[inset_0_1px_0_rgb(255_255_255/0.035)] sm:p-5"
            :class="statCorner(7, 8)"
          >
            <div>
              <span class="inline-flex items-center justify-center rounded-lg bg-elevated/80 p-2 text-toned ring-1 ring-inset ring-default">
                <Icon name="clock" size="sm" :stroke-width="1.75" />
              </span>
            </div>
            <p class="truncate text-[11px] font-medium uppercase tracking-[0.02em] text-muted">
              {{ t('admin.dashboard.avgResponse') }}
            </p>
            <span class="truncate text-xl font-semibold leading-tight tracking-[-0.02em] tabular-nums text-highlighted sm:text-2xl">
              {{ formatDuration(stats.average_duration_ms) }}
            </span>
            <p class="truncate text-xs leading-relaxed text-muted tabular-nums">
              <span class="font-medium text-highlighted">{{ stats.active_users }}</span>
              {{ t('admin.dashboard.activeUsers') }}
            </p>
          </div>
        </div>

        <!-- Quick Actions -->
        <section class="space-y-2.5">
          <h2 class="px-0.5 text-[11px] font-medium uppercase tracking-[0.04em] text-muted">
            {{ t('admin.dashboard.quickActions') }}
          </h2>
          <div class="grid grid-cols-1 gap-3 md:grid-cols-2">
            <button
              v-if="canUseBatchImage"
              type="button"
              class="group flex items-center gap-3 rounded-xl border border-default bg-default p-3.5 text-left transition-colors hover:bg-elevated/60"
              @click="router.push('/batch-image')"
            >
              <span class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-elevated/80 text-toned ring-1 ring-inset ring-default">
                <Icon name="sparkles" size="sm" :stroke-width="1.75" />
              </span>
              <span class="min-w-0 flex-1">
                <span class="block text-sm font-medium text-highlighted">
                  {{ t('admin.dashboard.batchImage') }}
                </span>
                <span class="block truncate text-xs text-muted">
                  {{ t('admin.dashboard.batchImageDesc') }}
                </span>
              </span>
              <Icon
                name="chevronRight"
                size="sm"
                class="shrink-0 text-muted transition-transform group-hover:translate-x-0.5 group-hover:text-highlighted"
              />
            </button>
            <button
              type="button"
              class="group flex items-center gap-3 rounded-xl border border-default bg-default p-3.5 text-left transition-colors hover:bg-elevated/60"
              @click="router.push('/admin/groups')"
            >
              <span class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-elevated/80 text-toned ring-1 ring-inset ring-default">
                <Icon name="grid" size="sm" :stroke-width="1.75" />
              </span>
              <span class="min-w-0 flex-1">
                <span class="block text-sm font-medium text-highlighted">
                  {{ t('admin.dashboard.groupPricing') }}
                </span>
                <span class="block truncate text-xs text-muted">
                  {{ t('admin.dashboard.groupPricingDesc') }}
                </span>
              </span>
              <Icon
                name="chevronRight"
                size="sm"
                class="shrink-0 text-muted transition-transform group-hover:translate-x-0.5 group-hover:text-highlighted"
              />
            </button>
          </div>
        </section>

        <!-- Charts Section -->
        <div class="space-y-5">
          <!-- Date Range & Granularity Toolbar -->
          <div class="rounded-xl border border-default bg-default px-4 py-3">
            <div class="flex flex-wrap items-center gap-3">
              <div class="flex items-center gap-2">
                <span class="text-xs font-medium text-muted">
                  {{ t('admin.dashboard.timeRange') }}:
                </span>
                <DateRangePicker
                  v-model:start-date="startDate"
                  v-model:end-date="endDate"
                  @change="onDateRangeChange"
                />
              </div>
              <div class="ml-auto flex items-center gap-2">
                <span class="text-xs font-medium text-muted">
                  {{ t('admin.dashboard.granularity') }}:
                </span>
                <div
                  class="inline-flex items-center rounded-lg bg-elevated/95 p-0.5 ring-1 ring-default"
                  role="group"
                  :aria-label="t('admin.dashboard.granularity')"
                >
                  <button
                    v-for="opt in granularityOptions"
                    :key="opt.value"
                    type="button"
                    class="rounded-md px-3 py-1 text-xs font-medium transition-colors"
                    :class="
                      granularity === opt.value
                        ? 'bg-default text-highlighted ring-1 ring-accented/70'
                        : 'text-muted hover:text-highlighted'
                    "
                    :aria-pressed="granularity === opt.value"
                    @click="setGranularity(opt.value)"
                  >
                    {{ opt.label }}
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- Charts Grid -->
          <div class="grid grid-cols-1 gap-5 lg:grid-cols-2">
            <ModelDistributionChart
              :model-stats="modelStats"
              :enable-ranking-view="true"
              :ranking-items="rankingItems"
              :ranking-total-actual-cost="rankingTotalActualCost"
              :ranking-total-requests="rankingTotalRequests"
              :ranking-total-tokens="rankingTotalTokens"
              :loading="chartsLoading"
              :ranking-loading="rankingLoading"
              :ranking-error="rankingError"
              :start-date="startDate"
              :end-date="endDate"
              @ranking-click="goToUserUsage"
            />
            <TokenUsageTrend :trend-data="trendData" :loading="chartsLoading" />
          </div>

          <!-- User Usage Trend (Full Width) -->
          <div class="rounded-xl border border-default bg-default p-4 sm:p-5">
            <div class="mb-4 flex items-center justify-between gap-3">
              <h3 class="text-sm font-semibold tracking-tight text-highlighted">
                {{ t('admin.dashboard.recentUsage') }} (Top 12)
              </h3>
              <div
                class="inline-flex items-center rounded-lg bg-elevated/95 p-0.5 ring-1 ring-default"
                role="group"
                :aria-label="t('admin.dashboard.recentUsage')"
              >
                <button
                  v-for="metric in (['tokens', 'actual_cost'] as const)"
                  :key="metric"
                  type="button"
                  class="rounded-md px-3 py-1 text-xs font-medium transition-colors"
                  :class="
                    userTrendMetric === metric
                      ? 'bg-default text-highlighted ring-1 ring-accented/70'
                      : 'text-muted hover:text-highlighted'
                  "
                  :aria-pressed="userTrendMetric === metric"
                  @click="setUserTrendMetric(metric)"
                >
                  {{ t(metric === 'tokens' ? 'admin.dashboard.tokens' : 'admin.dashboard.actualSpending') }}
                </button>
              </div>
            </div>
            <div class="h-64">
              <div v-if="userTrendLoading" class="flex h-full items-center justify-center">
                <LoadingSpinner size="md" />
              </div>
              <Line v-else-if="userTrendChartData" :data="userTrendChartData" :options="lineOptions" />
              <div
                v-else
                class="flex h-full items-center justify-center text-sm text-muted"
              >
                {{ t('admin.dashboard.noDataAvailable') }}
              </div>
            </div>
          </div>
        </div>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import UBadge from '@nuxt/ui/components/Badge.vue'
import UButton from '@nuxt/ui/components/Button.vue'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import type {
  DashboardStats,
  TrendDataPoint,
  ModelStat,
  UserUsageTrendPoint,
  UserSpendingRankingItem
} from '@/types'
import AppLayout from '@/components/layout/AppLayout.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import { Skeleton } from '@/components/ui/skeleton'
import Icon from '@/components/icons/Icon.vue'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import ModelDistributionChart from '@/components/charts/ModelDistributionChart.vue'
import TokenUsageTrend from '@/components/charts/TokenUsageTrend.vue'
import { useBatchImageAccess } from '@/composables/useBatchImageAccess'
import { chartTooltipStyle, useChartTheme } from '@/utils/chartTheme'

import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Tooltip,
  Legend,
  Filler
} from 'chart.js'
import { Line } from 'vue-chartjs'

ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Tooltip,
  Legend,
  Filler
)

const { t } = useI18n()
const appStore = useAppStore()
const router = useRouter()
const chartTheme = useChartTheme()
const { canUseBatchImage, refreshBatchImageAccess } = useBatchImageAccess()
const stats = ref<DashboardStats | null>(null)
const loading = ref(false)
const chartsLoading = ref(false)
const userTrendLoading = ref(false)
const rankingLoading = ref(false)
const rankingError = ref(false)

// Chart data
const trendData = ref<TrendDataPoint[]>([])
const modelStats = ref<ModelStat[]>([])
const userTrend = ref<UserUsageTrendPoint[]>([])
const userTrendMetric = ref<'tokens' | 'actual_cost'>('tokens')
const rankingItems = ref<UserSpendingRankingItem[]>([])
const rankingTotalActualCost = ref(0)
const rankingTotalRequests = ref(0)
const rankingTotalTokens = ref(0)
let chartLoadSeq = 0
let usersTrendLoadSeq = 0
let rankingLoadSeq = 0
const rankingLimit = 12

const statCorner = (index: number, count: number, columns = 4): string => {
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
  ]
    .filter(Boolean)
    .join(' ')
}

// Helper function to format date in local timezone
const formatLocalDate = (date: Date): string => {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`
}

const getLast24HoursRangeDates = (): { start: string; end: string } => {
  const end = new Date()
  const start = new Date(end.getTime() - 24 * 60 * 60 * 1000)
  return {
    start: formatLocalDate(start),
    end: formatLocalDate(end)
  }
}

// Date range
const granularity = ref<'day' | 'hour'>('hour')
const defaultRange = getLast24HoursRangeDates()
const startDate = ref(defaultRange.start)
const endDate = ref(defaultRange.end)

const granularityOptions = computed<Array<{ value: 'day' | 'hour'; label: string }>>(() => [
  { value: 'day', label: t('admin.dashboard.day') },
  { value: 'hour', label: t('admin.dashboard.hour') }
])

const setGranularity = (value: 'day' | 'hour') => {
  if (granularity.value === value) return
  granularity.value = value
  loadChartData()
}

// Line chart options (for user trend chart)
const lineOptions = computed(() => {
  const theme = chartTheme.value
  return {
    responsive: true,
    maintainAspectRatio: false,
    interaction: {
      intersect: false,
      mode: 'index' as const
    },
    plugins: {
      legend: {
        position: 'top' as const,
        labels: {
          color: theme.text,
          usePointStyle: true,
          pointStyle: 'circle',
          padding: 15,
          font: {
            size: 11
          }
        }
      },
      tooltip: {
        ...chartTooltipStyle(theme),
        itemSort: (a: any, b: any) => {
          const aValue = typeof a?.raw === 'number' ? a.raw : Number(a?.parsed?.y ?? 0)
          const bValue = typeof b?.raw === 'number' ? b.raw : Number(b?.parsed?.y ?? 0)
          return bValue - aValue
        },
        callbacks: {
          label: (context: any) => {
            return `${context.dataset.label}: ${formatUserTrendValue(Number(context.raw))}`
          }
        }
      }
    },
    scales: {
      x: {
        grid: {
          color: theme.grid
        },
        ticks: {
          color: theme.text,
          font: {
            size: 10
          }
        }
      },
      y: {
        grid: {
          color: theme.grid
        },
        ticks: {
          color: theme.text,
          font: {
            size: 10
          },
          callback: (value: string | number) => formatUserTrendValue(Number(value))
        }
      }
    }
  }
})

// User trend chart data
const userTrendChartData = computed(() => {
  if (!userTrend.value?.length) return null

  const getDisplayName = (point: UserUsageTrendPoint): string => {
    const username = point.username?.trim()
    if (username) {
      return username
    }

    const email = point.email?.trim()
    if (email) {
      return email
    }

    return t('admin.redeem.userPrefix', { id: point.user_id })
  }

  const userGroups = new Map<number, { name: string; data: Map<string, number> }>()
  const allDates = new Set<string>()

  userTrend.value.forEach((point) => {
    allDates.add(point.date)
    const key = point.user_id
    if (!userGroups.has(key)) {
      userGroups.set(key, { name: getDisplayName(point), data: new Map() })
    }
    userGroups.get(key)!.data.set(point.date, userTrendMetric.value === 'tokens' ? point.tokens : point.actual_cost)
  })

  const sortedDates = Array.from(allDates).sort()
  const colors = chartTheme.value.categorical

  const datasets = Array.from(userGroups.values()).map((group, idx) => ({
    label: group.name,
    data: sortedDates.map((date) => group.data.get(date) || 0),
    borderColor: colors[idx % colors.length],
    backgroundColor: `${colors[idx % colors.length]}20`,
    fill: false,
    tension: 0.3
  }))

  return {
    labels: sortedDates,
    datasets
  }
})

// Format helpers
const formatUserTrendValue = (value: number): string =>
  userTrendMetric.value === 'tokens' ? formatTokens(value) : `$${formatCost(value)}`

const formatTokens = (value: number | undefined): string => {
  if (value === undefined || value === null) return '0'
  if (value >= 1_000_000_000) {
    return `${(value / 1_000_000_000).toFixed(2)}B`
  } else if (value >= 1_000_000) {
    return `${(value / 1_000_000).toFixed(2)}M`
  } else if (value >= 1_000) {
    return `${(value / 1_000).toFixed(2)}K`
  }
  return value.toLocaleString()
}

const toFiniteNumber = (value: unknown): number => {
  const numberValue = Number(value)
  return Number.isFinite(numberValue) ? numberValue : 0
}

const formatNumber = (value: number | null | undefined): string => {
  return toFiniteNumber(value).toLocaleString()
}

const formatCost = (value: number | null | undefined): string => {
  const safeValue = toFiniteNumber(value)
  if (safeValue >= 1000) {
    return (safeValue / 1000).toFixed(2) + 'K'
  } else if (safeValue >= 1) {
    return safeValue.toFixed(2)
  } else if (safeValue >= 0.01) {
    return safeValue.toFixed(3)
  }
  return safeValue.toFixed(4)
}

const formatDuration = (ms: number): string => {
  if (ms >= 1000) {
    return `${(ms / 1000).toFixed(2)}s`
  }
  return `${Math.round(ms)}ms`
}

const goToUserUsage = (item: UserSpendingRankingItem) => {
  void router.push({
    path: '/admin/usage',
    query: {
      user_id: String(item.user_id),
      start_date: startDate.value,
      end_date: endDate.value
    }
  })
}

const onDateRangeChange = (range: {
  startDate: string
  endDate: string
  preset: string | null
}) => {
  const start = new Date(range.startDate)
  const end = new Date(range.endDate)
  const daysDiff = Math.ceil((end.getTime() - start.getTime()) / (1000 * 60 * 60 * 24))

  if (daysDiff <= 1) {
    granularity.value = 'hour'
  } else {
    granularity.value = 'day'
  }

  loadChartData()
}

const loadDashboardSnapshot = async (includeStats: boolean) => {
  const currentSeq = ++chartLoadSeq
  if (includeStats && !stats.value) {
    loading.value = true
  }
  chartsLoading.value = true
  try {
    const response = await adminAPI.dashboard.getSnapshotV2({
      start_date: startDate.value,
      end_date: endDate.value,
      granularity: granularity.value,
      include_stats: includeStats,
      include_trend: true,
      include_model_stats: true,
      include_group_stats: false,
      include_users_trend: false
    })
    if (currentSeq !== chartLoadSeq) return
    if (includeStats && response.stats) {
      stats.value = response.stats
    }
    trendData.value = response.trend || []
    modelStats.value = response.models || []
  } catch (error) {
    if (currentSeq !== chartLoadSeq) return
    appStore.showError(t('admin.dashboard.failedToLoad'))
    console.error('Error loading dashboard snapshot:', error)
  } finally {
    if (currentSeq === chartLoadSeq) {
      loading.value = false
      chartsLoading.value = false
    }
  }
}

const setUserTrendMetric = (metric: 'tokens' | 'actual_cost') => {
  if (userTrendMetric.value === metric) return
  userTrendMetric.value = metric
  userTrend.value = []
  loadUsersTrend()
}

const loadUsersTrend = async () => {
  const currentSeq = ++usersTrendLoadSeq
  userTrendLoading.value = true
  try {
    const response = await adminAPI.dashboard.getUserUsageTrend({
      start_date: startDate.value,
      end_date: endDate.value,
      granularity: granularity.value,
      limit: 12,
      metric: userTrendMetric.value
    })
    if (currentSeq !== usersTrendLoadSeq) return
    userTrend.value = response.trend || []
  } catch (error) {
    if (currentSeq !== usersTrendLoadSeq) return
    console.error('Error loading users trend:', error)
    userTrend.value = []
  } finally {
    if (currentSeq === usersTrendLoadSeq) {
      userTrendLoading.value = false
    }
  }
}

const loadUserSpendingRanking = async () => {
  const currentSeq = ++rankingLoadSeq
  rankingLoading.value = true
  rankingError.value = false
  try {
    const response = await adminAPI.dashboard.getUserSpendingRanking({
      start_date: startDate.value,
      end_date: endDate.value,
      limit: rankingLimit
    })
    if (currentSeq !== rankingLoadSeq) return
    rankingItems.value = response.ranking || []
    rankingTotalActualCost.value = response.total_actual_cost || 0
    rankingTotalRequests.value = response.total_requests || 0
    rankingTotalTokens.value = response.total_tokens || 0
  } catch (error) {
    if (currentSeq !== rankingLoadSeq) return
    console.error('Error loading user spending ranking:', error)
    rankingItems.value = []
    rankingTotalActualCost.value = 0
    rankingTotalRequests.value = 0
    rankingTotalTokens.value = 0
    rankingError.value = true
  } finally {
    if (currentSeq === rankingLoadSeq) {
      rankingLoading.value = false
    }
  }
}

const loadDashboardStats = async () => {
  await Promise.all([
    loadDashboardSnapshot(true),
    loadUsersTrend(),
    loadUserSpendingRanking()
  ])
}

const loadChartData = async () => {
  await Promise.all([
    loadDashboardSnapshot(false),
    loadUsersTrend(),
    loadUserSpendingRanking()
  ])
}

onMounted(() => {
  void refreshBatchImageAccess()
  loadDashboardStats()
})
</script>
