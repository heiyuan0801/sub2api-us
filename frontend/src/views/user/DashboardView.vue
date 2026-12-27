<template>
  <AppLayout>
    <div class="space-y-6">
      <!-- Greeting Header -->
      <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div class="min-w-0 space-y-1">
          <div class="flex flex-wrap items-center gap-2">
            <h1 class="truncate text-xl font-semibold tracking-tight text-highlighted">
              {{ user?.username ? `${t('auth.welcomeBack')}, ${user.username}` : t('dashboard.title') }}
            </h1>
            <UBadge
              v-if="user?.id != null"
              color="primary"
              variant="subtle"
              size="sm"
              class="tabular-nums"
            >
              ID: {{ user.id }}
            </UBadge>
            <UBadge
              v-if="user?.email"
              color="neutral"
              variant="subtle"
              size="sm"
              class="max-w-[240px] truncate tabular-nums"
              :title="user.email"
            >
              {{ user.email }}
            </UBadge>
          </div>
          <p class="text-sm text-muted">
            {{ t('dashboard.welcomeMessage') }}
          </p>
        </div>
        <div class="flex shrink-0 flex-wrap items-center gap-2">
          <UButton
            to="/keys"
            color="neutral"
            variant="outline"
            size="sm"
            icon="i-kubai-key"
          >
            {{ t('dashboard.apiKeys') }}
          </UButton>
          <UButton
            type="button"
            color="neutral"
            variant="outline"
            size="sm"
            icon="i-kubai-rotate-cw"
            :loading="loading || loadingCharts"
            :disabled="loading || loadingCharts"
            @click="refreshAll"
          >
            {{ t('common.refresh') }}
          </UButton>
        </div>
      </div>

      <div v-if="loading && !stats" class="space-y-6">
        <!-- Joined 4-col Hairline KPI Skeletons -->
        <div class="grid grid-cols-2 gap-3 sm:gap-4 lg:grid-cols-4 lg:gap-px lg:overflow-hidden lg:rounded-lg lg:bg-default lg:ring-1 lg:ring-default">
          <div
            v-for="i in 8"
            :key="`kpi-sk-${i}`"
            class="flex flex-col gap-2.5 rounded-lg bg-default p-4 ring-1 ring-default lg:rounded-none lg:ring-0"
          >
            <div class="flex items-center gap-2">
              <Skeleton class="size-7 rounded-lg" />
              <Skeleton class="h-3.5 w-20" />
            </div>
            <Skeleton class="h-7 w-28" />
            <Skeleton class="h-3.5 w-24" />
          </div>
        </div>
        <!-- Charts Skeleton -->
        <div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
          <div v-for="i in 2" :key="`chart-sk-${i}`" class="rounded-xl border border-default bg-default p-5">
            <Skeleton class="mb-4 h-4 w-36" />
            <Skeleton class="h-48 w-full rounded-lg" />
          </div>
        </div>
      </div>

      <template v-else-if="stats">
        <UserDashboardStats :stats="stats" :balance="user?.balance || 0" :is-simple="authStore.isSimpleMode" :platform-quotas="platformQuotas" :trial-credit-status="trialCreditStatus" />
        <UserDashboardCharts v-model:startDate="startDate" v-model:endDate="endDate" v-model:granularity="granularity" :loading="loadingCharts" :trend="trendData" :models="modelStats" @dateRangeChange="loadCharts" @granularityChange="loadCharts" @refresh="refreshAll" />
        <div class="grid grid-cols-1 gap-6 lg:grid-cols-3">
          <div class="lg:col-span-2"><UserDashboardRecentUsage :data="recentUsage" :loading="loadingUsage" /></div>
          <div class="lg:col-span-1"><UserDashboardQuickActions /></div>
        </div>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { usageAPI, type UserDashboardStats as UserStatsType } from '@/api/usage'
import AppLayout from '@/components/layout/AppLayout.vue'
import { Skeleton } from '@/components/ui/skeleton'
import UserDashboardStats from '@/components/user/dashboard/UserDashboardStats.vue'
import UserDashboardCharts from '@/components/user/dashboard/UserDashboardCharts.vue'
import UserDashboardRecentUsage from '@/components/user/dashboard/UserDashboardRecentUsage.vue'
import UserDashboardQuickActions from '@/components/user/dashboard/UserDashboardQuickActions.vue'
import type { UsageLog, TrendDataPoint, ModelStat, PlatformQuotaItem, TrialCreditStatus } from '@/types'
import { getMyPlatformQuotas, getTrialCreditStatus } from '@/api/user'
import { formatDateLocalInput } from '@/utils/format'
import { clearConsoleViewCaches, getDashboardCache, setDashboardCache } from '@/utils/consoleViewCache'

const { t } = useI18n()
const authStore = useAuthStore()
const user = computed(() => authStore.user)
const viewerId = computed(() => authStore.user?.id ?? null)
const stats = ref<UserStatsType | null>(null)
const loading = ref(false)
const loadingUsage = ref(false)
const loadingCharts = ref(false)
const trendData = ref<TrendDataPoint[]>([])
const modelStats = ref<ModelStat[]>([])
const recentUsage = ref<UsageLog[]>([])
const platformQuotas = ref<PlatformQuotaItem[] | null>(null)
const trialCreditStatus = ref<TrialCreditStatus | null>(null)

const startDate = ref(formatDateLocalInput(new Date(Date.now() - 6 * 86400000)))
const endDate = ref(formatDateLocalInput(new Date()))
const granularity = ref('day')

const chartsKey = computed(() => `${startDate.value}|${endDate.value}|${granularity.value}`)
const recentKey = computed(() => `${startDate.value}|${endDate.value}`)

function hydrateFromCache(targetUserId: number | null): {
  hasStats: boolean
  hasCharts: boolean
  hasRecent: boolean
} {
  const cached = getDashboardCache(targetUserId)
  if (!cached) {
    return { hasStats: false, hasCharts: false, hasRecent: false }
  }
  if (cached.stats) {
    stats.value = cached.stats
  }
  const hasCharts = cached.chartsKey === chartsKey.value
  if (hasCharts) {
    trendData.value = cached.trendData
    modelStats.value = cached.modelStats
  }
  const hasRecent = cached.recentKey === recentKey.value
  if (hasRecent) {
    recentUsage.value = cached.recentUsage
  }
  if (cached.platformQuotas !== null) {
    platformQuotas.value = cached.platformQuotas
  }
  return {
    hasStats: Boolean(cached.stats),
    hasCharts,
    hasRecent,
  }
}

const initialCache = hydrateFromCache(viewerId.value)

const fetchStats = async (background = false) => {
  const requestUserId = viewerId.value
  if (!background || !stats.value) {
    loading.value = true
  }

  // Refresh user balance/profile in parallel without blocking dashboard stats.
  void authStore.refreshUser().catch((error) => {
    console.warn('Failed to refresh user on dashboard:', error)
  })

  try {
    const nextStats = await usageAPI.getDashboardStats()
    if (viewerId.value !== requestUserId) return
    stats.value = nextStats
    setDashboardCache(requestUserId, { stats: nextStats })
  } catch (error) {
    console.error('Failed to load dashboard stats:', error)
  } finally {
    if (viewerId.value === requestUserId) {
      loading.value = false
    }
  }
}

const fetchCharts = async (background = false) => {
  const requestUserId = viewerId.value
  const requestKey = chartsKey.value
  if (!background) {
    loadingCharts.value = true
  }
  try {
    const res = await Promise.all([
      usageAPI.getDashboardTrend({ start_date: startDate.value, end_date: endDate.value, granularity: granularity.value as any }),
      usageAPI.getDashboardModels({ start_date: startDate.value, end_date: endDate.value }),
    ])
    if (viewerId.value !== requestUserId || chartsKey.value !== requestKey) return
    const nextTrend = res[0].trend || []
    const nextModels = res[1].models || []
    trendData.value = nextTrend
    modelStats.value = nextModels
    setDashboardCache(requestUserId, {
      chartsKey: requestKey,
      trendData: nextTrend,
      modelStats: nextModels,
    })
  } catch (error) {
    console.error('Failed to load charts:', error)
  } finally {
    if (viewerId.value === requestUserId && chartsKey.value === requestKey) {
      loadingCharts.value = false
    }
  }
}

const loadCharts = () => fetchCharts(false)

const fetchRecent = async (background = false) => {
  const requestUserId = viewerId.value
  const requestKey = recentKey.value
  if (!background) {
    loadingUsage.value = true
  }
  try {
    const res = await usageAPI.getByDateRange(startDate.value, endDate.value)
    if (viewerId.value !== requestUserId || recentKey.value !== requestKey) return
    const nextRecent = res.items.slice(0, 5)
    recentUsage.value = nextRecent
    setDashboardCache(requestUserId, {
      recentKey: requestKey,
      recentUsage: nextRecent,
    })
  } catch (error) {
    console.error('Failed to load recent usage:', error)
  } finally {
    if (viewerId.value === requestUserId && recentKey.value === requestKey) {
      loadingUsage.value = false
    }
  }
}

const loadPlatformQuotas = async () => {
  const requestUserId = viewerId.value
  try {
    const data = await getMyPlatformQuotas()
    if (viewerId.value !== requestUserId) return
    const nextQuotas = data.platform_quotas ?? []
    platformQuotas.value = nextQuotas
    setDashboardCache(requestUserId, { platformQuotas: nextQuotas })
  } catch (error) {
    console.warn('Failed to load platform quotas:', error)
    if (viewerId.value === requestUserId && platformQuotas.value === null) {
      platformQuotas.value = []
    }
  }
}

const loadTrialCreditStatus = async () => {
  if (typeof getTrialCreditStatus !== 'function') return
  const requestUserId = viewerId.value
  try {
    const status = await getTrialCreditStatus()
    if (viewerId.value !== requestUserId) return
    trialCreditStatus.value = status
  } catch {
    // Ignore when trial credit status endpoint is unavailable
  }
}

const runRefresh = (opts: { statsBackground?: boolean; chartsBackground?: boolean; recentBackground?: boolean } = {}) => {
  void fetchStats(opts.statsBackground === true)
  void fetchCharts(opts.chartsBackground === true)
  void fetchRecent(opts.recentBackground === true)
  void loadPlatformQuotas()
  void loadTrialCreditStatus()
}

const refreshAll = () => {
  runRefresh()
}

watch(viewerId, (nextId, prevId) => {
  if (nextId === prevId) return
  stats.value = null
  trendData.value = []
  modelStats.value = []
  recentUsage.value = []
  platformQuotas.value = null
  trialCreditStatus.value = null
  if (!nextId) {
    clearConsoleViewCaches()
    return
  }
  const hydrated = hydrateFromCache(nextId)
  runRefresh({
    statsBackground: hydrated.hasStats,
    chartsBackground: hydrated.hasCharts,
    recentBackground: hydrated.hasRecent,
  })
})

onMounted(() => {
  runRefresh({
    statsBackground: initialCache.hasStats,
    chartsBackground: initialCache.hasCharts,
    recentBackground: initialCache.hasRecent,
  })
})
</script>
