<template>
  <AppLayout>
    <div class="space-y-6">
      <!-- Greeting Header -->
      <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div class="min-w-0 space-y-1.5">
          <div class="flex flex-wrap items-center gap-2">
            <span class="text-xl leading-none" aria-hidden="true">👋</span>
            <h1 class="truncate text-xl font-semibold tracking-tight text-foreground">
              {{ user?.username ? `${t('auth.welcomeBack')}, ${user.username}` : t('dashboard.title') }}
            </h1>
            <ATag
              v-if="user?.id != null"
              size="small"
              color="arcoblue"
              bordered
              class="tabular-nums"
            >
              ID: {{ user.id }}
            </ATag>
            <ATag
              v-if="user?.email"
              size="small"
              bordered
              class="max-w-[240px] truncate tabular-nums"
              :title="user.email"
            >
              {{ user.email }}
            </ATag>
          </div>
          <p class="text-sm text-muted-foreground">
            {{ t('dashboard.welcomeMessage') }}
          </p>
        </div>
        <div class="flex shrink-0 flex-wrap items-center gap-2">
          <Button as-child variant="outline" size="sm">
            <router-link to="/keys">
              <Icon name="key" size="xs" :stroke-width="1.75" />
              <span>{{ t('dashboard.apiKeys') }}</span>
            </router-link>
          </Button>
          <Button
            type="button"
            variant="outline"
            size="sm"
            :disabled="loading || loadingCharts"
            @click="refreshAll"
          >
            <Icon name="refresh" size="xs" :stroke-width="1.75" :class="loading || loadingCharts ? 'animate-spin' : ''" />
            <span>{{ t('common.refresh') }}</span>
          </Button>
        </div>
      </div>

      <div v-if="loading && !stats" class="space-y-6">
        <!-- Row 1 KPI Skeletons -->
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <div
            v-for="i in 4"
            :key="`kpi-r1-${i}`"
            class="flex flex-col justify-between rounded-2xl border border-border/80 bg-card p-5"
          >
            <div class="flex items-center justify-between gap-2">
              <Skeleton class="h-3.5 w-20" />
              <Skeleton class="size-9 rounded-full" />
            </div>
            <Skeleton class="mt-3 h-7 w-28" />
            <div class="mt-3 flex items-center justify-between gap-2">
              <Skeleton class="h-3.5 w-24" />
              <Skeleton class="h-5 w-14 rounded-full" />
            </div>
          </div>
        </div>
        <!-- Row 2 Compact Horizontal Skeletons -->
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <div
            v-for="i in 4"
            :key="`kpi-r2-${i}`"
            class="flex items-center gap-3.5 rounded-2xl border border-border/80 bg-card p-4"
          >
            <Skeleton class="size-10 shrink-0 rounded-full" />
            <div class="min-w-0 flex-1 space-y-1.5">
              <Skeleton class="h-3 w-20" />
              <Skeleton class="h-5 w-24" />
              <Skeleton class="h-3 w-32" />
            </div>
          </div>
        </div>
        <!-- Charts Skeleton -->
        <div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
          <div v-for="i in 2" :key="`chart-sk-${i}`" class="rounded-2xl border border-border/80 bg-card p-5">
            <Skeleton class="mb-4 h-4 w-36" />
            <Skeleton class="h-48 w-full rounded-xl" />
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
import ATag from '@arco-design/web-vue/es/tag'
import '@arco-design/web-vue/es/tag/style/css.js'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import { Button } from '@/components/ui/button'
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
