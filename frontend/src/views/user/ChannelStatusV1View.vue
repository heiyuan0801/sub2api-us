<template>
  <AppLayout>
    <MonitorHero
      :overall-status="overallStatus"
      :interval-seconds="DEFAULT_INTERVAL_SECONDS"
      :window="currentWindow"
      :loading="loading"
      :auto-refresh="autoRefresh"
      @update:window="handleWindowChange"
      @refresh="refresh()"
    />

    <!-- KPI Summary Strip -->
    <section
      v-if="items.length > 0"
      data-testid="monitor-kpi-strip"
      class="mb-4 grid grid-cols-2 gap-3 lg:grid-cols-4"
    >
      <!-- 1. Healthy Channels -->
      <div class="rounded-2xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] px-4 py-3 shadow-sm">
        <div class="flex items-center justify-between gap-2 text-xs font-medium text-[var(--app-text-muted)]">
          <span>{{ t('channelStatus.kpi.healthyChannels') }}</span>
          <button
            v-if="issueCount > 0"
            type="button"
            data-testid="kpi-issues-btn"
            class="inline-flex items-center gap-1 rounded-full bg-rose-50 px-2 py-0.5 text-[11px] font-semibold text-rose-700 ring-1 ring-inset ring-rose-200 transition-colors hover:bg-rose-100 dark:bg-rose-500/15 dark:text-rose-300 dark:ring-rose-500/30"
            @click="statusFilter = statusFilter === 'issues' ? 'all' : 'issues'"
          >
            <span class="h-1.5 w-1.5 rounded-full bg-rose-500" aria-hidden="true"></span>
            {{ t('channelStatus.kpi.issuesBadge', { n: issueCount }) }}
          </button>
        </div>
        <div class="mt-1.5 flex items-baseline gap-1.5">
          <span
            class="font-mono text-2xl font-bold tabular-nums leading-none"
            :class="issueCount === 0 ? 'text-emerald-600 dark:text-emerald-400' : 'text-[var(--app-text-primary)]'"
          >
            {{ healthyCount }}
          </span>
          <span class="font-mono text-sm tabular-nums text-[var(--app-text-muted)]">
            / {{ items.length }}
          </span>
        </div>
      </div>

      <!-- 2. Avg Availability for active window -->
      <div class="rounded-2xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] px-4 py-3 shadow-sm">
        <div class="text-xs font-medium text-[var(--app-text-muted)]">
          {{ t('channelStatus.kpi.avgAvailability', { window: activeWindowLabel }) }}
        </div>
        <div class="mt-1.5 flex items-baseline gap-0.5">
          <span
            class="font-mono text-2xl font-bold tabular-nums leading-none"
            :style="avgAvailabilityStyle"
          >
            {{ avgAvailabilityText }}
          </span>
          <span
            v-if="avgAvailabilityValue !== null"
            class="font-mono text-sm font-semibold leading-none"
            :style="avgAvailabilityStyle"
          >%</span>
        </div>
      </div>

      <!-- 3. Avg Dialog Latency & PING -->
      <div class="rounded-2xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] px-4 py-3 shadow-sm">
        <div class="text-xs font-medium text-[var(--app-text-muted)]">
          {{ t('channelStatus.kpi.avgLatency') }}
        </div>
        <div class="mt-1.5 flex flex-wrap items-baseline justify-between gap-1.5">
          <div class="flex items-baseline gap-1">
            <span
              class="font-mono text-2xl font-bold tabular-nums leading-none"
              :class="latencyToneClass(avgDialogLatencyMs, 'dialog')"
            >
              {{ avgDialogLatencyMs != null ? Math.round(avgDialogLatencyMs) : '-' }}
            </span>
            <span
              v-if="avgDialogLatencyMs != null"
              class="font-mono text-xs text-[var(--app-text-muted)]"
            >ms</span>
          </div>
          <span
            v-if="avgPingLatencyMs != null"
            class="font-mono text-[11px] tabular-nums text-[var(--app-text-muted)]"
          >
            {{ t('channelStatus.kpi.avgPingSub', { ms: Math.round(avgPingLatencyMs) }) }}
          </span>
        </div>
      </div>

      <!-- 4. Latest Probe Time -->
      <div class="rounded-2xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] px-4 py-3 shadow-sm">
        <div class="text-xs font-medium text-[var(--app-text-muted)]">
          {{ t('channelStatus.kpi.lastChecked') }}
        </div>
        <div class="mt-1.5 flex flex-wrap items-baseline justify-between gap-1.5">
          <span class="font-mono text-lg font-bold tabular-nums leading-none text-[var(--app-text-primary)] sm:text-xl">
            {{ latestProbeIso ? formatShortDateTime(latestProbeIso) : '-' }}
          </span>
          <span class="text-[11px] text-[var(--app-text-muted)]">
            {{ latestProbeIso ? formatRelativeTime(latestProbeIso) : t('channelStatus.kpi.noChecksYet') }}
          </span>
        </div>
      </div>
    </section>

    <!-- Filter, Search, Sort & View Mode Toolbar -->
    <section
      v-if="items.length > 0"
      data-testid="monitor-toolbar"
      class="mb-4 flex flex-wrap items-center justify-between gap-2.5 rounded-2xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] px-3.5 py-2.5 shadow-sm sm:px-4"
    >
      <!-- Left: Provider pills + Status segmented control -->
      <div class="flex flex-wrap items-center gap-2">
        <!-- Provider quick pills (when > 1 provider exists) -->
        <div
          v-if="providerOptions.length > 1"
          class="flex flex-wrap items-center gap-1.5"
        >
          <button
            type="button"
            data-testid="provider-filter-all"
            class="inline-flex h-7 items-center gap-1 rounded-full border px-2.5 text-xs font-medium transition-colors"
            :class="selectedProvider === 'all'
              ? 'border-[rgb(var(--primary-5))] bg-[rgb(var(--primary-6))]/10 text-[rgb(var(--primary-6))]'
              : 'border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)]/70 text-[var(--app-text-secondary)] hover:border-[var(--app-border-strong)] hover:text-[var(--app-text-primary)]'"
            @click="selectedProvider = 'all'"
          >
            {{ t('channelStatus.allProviders') }}
            <span class="tabular-nums opacity-75">{{ items.length }}</span>
          </button>
          <button
            v-for="opt in providerOptions"
            :key="opt.provider"
            type="button"
            :data-testid="`provider-filter-${opt.provider}`"
            class="inline-flex h-7 items-center gap-1.5 rounded-full border px-2.5 text-xs font-medium transition-colors"
            :class="selectedProvider === opt.provider
              ? 'border-[rgb(var(--primary-5))] bg-[rgb(var(--primary-6))]/10 text-[rgb(var(--primary-6))]'
              : 'border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)]/70 text-[var(--app-text-secondary)] hover:border-[var(--app-border-strong)] hover:text-[var(--app-text-primary)]'"
            @click="selectedProvider = opt.provider"
          >
            <ProviderIcon
              :provider="opt.provider"
              :size="13"
              :class="providerIconTintClass(opt.provider)"
            />
            <span>{{ providerLabel(opt.provider) }}</span>
            <span class="tabular-nums opacity-75">{{ opt.count }}</span>
          </button>
        </div>

        <!-- Status Filter -->
        <div
          class="inline-flex rounded-lg border border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)] p-0.5 text-xs"
          role="group"
        >
          <button
            type="button"
            data-testid="status-filter-all"
            class="rounded-md px-2.5 py-1 font-medium transition-colors"
            :class="statusFilter === 'all'
              ? 'bg-[var(--app-surface-card)] text-[var(--app-text-primary)] shadow-sm'
              : 'text-[var(--app-text-secondary)] hover:text-[var(--app-text-primary)]'"
            @click="statusFilter = 'all'"
          >
            {{ t('channelStatus.toolbar.allStatus') }}
          </button>
          <button
            type="button"
            data-testid="status-filter-issues"
            class="inline-flex items-center gap-1 rounded-md px-2.5 py-1 font-medium transition-colors"
            :class="statusFilter === 'issues'
              ? 'bg-[var(--app-surface-card)] text-rose-600 shadow-sm dark:text-rose-400'
              : 'text-[var(--app-text-secondary)] hover:text-[var(--app-text-primary)]'"
            @click="statusFilter = 'issues'"
          >
            {{ t('channelStatus.toolbar.issuesOnly') }}
            <span
              v-if="issueCount > 0"
              class="inline-flex min-w-[16px] items-center justify-center rounded-full bg-rose-100 px-1 text-[10px] font-semibold tabular-nums text-rose-700 dark:bg-rose-500/20 dark:text-rose-300"
            >
              {{ issueCount }}
            </span>
          </button>
        </div>
      </div>

      <!-- Right: Search + Sort + View Mode Switcher -->
      <div class="flex flex-1 flex-wrap items-center justify-end gap-2 sm:flex-initial">
        <!-- Search -->
        <div class="relative min-w-[180px] flex-1 sm:w-52 sm:flex-initial">
          <Icon
            name="search"
            size="xs"
            class="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 text-[var(--app-text-muted)]"
          />
          <input
            v-model.trim="searchQuery"
            type="text"
            data-testid="monitor-search-input"
            :placeholder="t('channelStatus.searchPlaceholder')"
            class="h-8 w-full rounded-lg border border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)]/60 pl-8 pr-7 text-xs text-[var(--app-text-primary)] placeholder:text-[var(--app-text-muted)] focus:border-[rgb(var(--primary-5))] focus:bg-[var(--app-surface-card)] focus:outline-none"
          />
          <button
            v-if="searchQuery"
            type="button"
            class="absolute right-2 top-1/2 -translate-y-1/2 text-[var(--app-text-muted)] hover:text-[var(--app-text-primary)]"
            :aria-label="t('common.clear')"
            @click="searchQuery = ''"
          >
            <Icon name="x" size="xs" />
          </button>
        </div>

        <!-- Sort Select -->
        <select
          v-model="sortBy"
          data-testid="monitor-sort-select"
          class="h-8 rounded-lg border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] px-2.5 text-xs font-medium text-[var(--app-text-secondary)] focus:border-[rgb(var(--primary-5))] focus:outline-none"
        >
          <option value="default">{{ t('channelStatus.toolbar.sortDefault') }}</option>
          <option value="issues_first">{{ t('channelStatus.toolbar.sortIssuesFirst') }}</option>
          <option value="latency_asc">{{ t('channelStatus.toolbar.sortLatencyAsc') }}</option>
          <option value="availability_desc">{{ t('channelStatus.toolbar.sortAvailabilityDesc') }}</option>
        </select>

        <!-- View Mode Switcher (Rows / Cards) -->
        <div
          class="inline-flex rounded-lg border border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)] p-0.5"
          role="group"
        >
          <button
            type="button"
            data-testid="view-mode-rows"
            class="inline-flex h-7 items-center gap-1 rounded-md px-2 text-xs font-medium transition-colors"
            :class="viewMode === 'rows'
              ? 'bg-[var(--app-surface-card)] text-[rgb(var(--primary-6))] shadow-sm'
              : 'text-[var(--app-text-secondary)] hover:text-[var(--app-text-primary)]'"
            :title="t('channelStatus.toolbar.viewRows')"
            :aria-pressed="viewMode === 'rows'"
            @click="setViewMode('rows')"
          >
            <Icon name="menu" size="xs" />
            <span class="hidden md:inline">{{ t('channelStatus.toolbar.viewRows') }}</span>
          </button>
          <button
            type="button"
            data-testid="view-mode-cards"
            class="inline-flex h-7 items-center gap-1 rounded-md px-2 text-xs font-medium transition-colors"
            :class="viewMode === 'cards'
              ? 'bg-[var(--app-surface-card)] text-[rgb(var(--primary-6))] shadow-sm'
              : 'text-[var(--app-text-secondary)] hover:text-[var(--app-text-primary)]'"
            :title="t('channelStatus.toolbar.viewCards')"
            :aria-pressed="viewMode === 'cards'"
            @click="setViewMode('cards')"
          >
            <Icon name="grid" size="xs" />
            <span class="hidden md:inline">{{ t('channelStatus.toolbar.viewCards') }}</span>
          </button>
        </div>
      </div>
    </section>

    <MonitorCardGrid
      :items="filteredItems"
      :total-count="items.length"
      :has-active-filters="hasActiveFilters"
      :window="currentWindow"
      :countdown-seconds="countdown"
      :loading="loading"
      :detail-cache="detailCache"
      :view-mode="viewMode"
      @card-click="openDetail"
      @reset-filters="resetFilters"
    />

    <MonitorDetailDialog
      :show="showDetail"
      :monitor-id="detailTarget?.id ?? null"
      :monitor="detailTarget"
      :title="detailTitle"
      @close="closeDetail"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onBeforeUnmount, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import {
  list as listChannelMonitorViews,
  status as fetchChannelMonitorDetail,
  type UserMonitorView,
  type UserMonitorDetail,
} from '@/api/channelMonitor'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import ProviderIcon from '@/components/user/monitor/ProviderIcon.vue'
import MonitorHero, {
  type MonitorWindow,
  type OverallStatus,
} from '@/components/user/monitor/MonitorHero.vue'
import MonitorCardGrid, {
  type MonitorViewMode,
} from '@/components/user/monitor/MonitorCardGrid.vue'
import MonitorDetailDialog from '@/components/user/MonitorDetailDialog.vue'
import {
  DEFAULT_INTERVAL_SECONDS,
  STATUS_OPERATIONAL,
  STATUS_DEGRADED,
  STATUS_FAILED,
  STATUS_ERROR,
} from '@/constants/channelMonitor'
import { useAutoRefresh } from '@/composables/useAutoRefresh'
import {
  useChannelMonitorFormat,
  hslForPct,
  latencyToneClass,
  formatShortDateTime,
  providerIconTintClass,
} from '@/composables/useChannelMonitorFormat'

const VIEW_MODE_STORAGE_KEY = 'channel-status-view-mode'

type StatusFilter = 'all' | 'issues'
type SortOption = 'default' | 'issues_first' | 'latency_asc' | 'availability_desc'

function readStoredViewMode(): MonitorViewMode {
  try {
    const raw = localStorage.getItem(VIEW_MODE_STORAGE_KEY)
    if (raw === 'rows' || raw === 'cards') return raw
  } catch {
    // Ignore storage access errors
  }
  return 'rows'
}

const { t } = useI18n()
const appStore = useAppStore()
const { providerLabel, formatRelativeTime } = useChannelMonitorFormat()

// ── State ──
const items = ref<UserMonitorView[]>([])
const loading = ref(false)
const currentWindow = ref<MonitorWindow>('7d')
const detailCache = reactive<Record<number, UserMonitorDetail>>({})
const showDetail = ref(false)
const detailTarget = ref<UserMonitorView | null>(null)

// ── Filter / Sort / View State ──
const selectedProvider = ref<string>('all')
const statusFilter = ref<StatusFilter>('all')
const searchQuery = ref('')
const sortBy = ref<SortOption>('default')
const viewMode = ref<MonitorViewMode>(readStoredViewMode())

function setViewMode(mode: MonitorViewMode) {
  viewMode.value = mode
  try {
    localStorage.setItem(VIEW_MODE_STORAGE_KEY, mode)
  } catch {
    // Ignore storage access errors
  }
}

let abortController: AbortController | null = null

const autoRefresh = useAutoRefresh({
  storageKey: 'channel-status-auto-refresh',
  intervals: [30, 60, 120] as const,
  defaultInterval: DEFAULT_INTERVAL_SECONDS,
  defaultEnabled: true,
  onRefresh: () => refresh(true),
  shouldPause: () => document.hidden || loading.value,
})
const countdown = autoRefresh.countdown

// ── Helpers ──
function hasItemIssue(it: UserMonitorView): boolean {
  if (it.primary_status !== STATUS_OPERATIONAL) return true
  return (it.extra_models ?? []).some(m => m.status !== STATUS_OPERATIONAL)
}

function statusSeverityRank(it: UserMonitorView): number {
  if (it.primary_status === STATUS_FAILED || it.primary_status === STATUS_ERROR) return 0
  if (it.primary_status === STATUS_DEGRADED) return 1
  if (hasItemIssue(it)) return 2
  if (it.primary_status === STATUS_OPERATIONAL) return 3
  return 2
}

function resolveItemAvailability(item: UserMonitorView): number | null {
  if (currentWindow.value === '7d') {
    return item.availability_7d ?? null
  }
  const detail = detailCache[item.id]
  if (!detail) return null
  const primary = detail.models.find(m => m.model === item.primary_model)
  if (!primary) return null
  return currentWindow.value === '15d'
    ? primary.availability_15d ?? null
    : primary.availability_30d ?? null
}

// ── KPI & Status Computeds ──
const healthyCount = computed(() =>
  items.value.filter(it => it.primary_status === STATUS_OPERATIONAL).length
)

const issueCount = computed(() =>
  items.value.filter(it => hasItemIssue(it)).length
)

const overallStatus = computed<OverallStatus>(() => {
  if (items.value.length === 0) return 'operational'
  if (healthyCount.value === 0) return 'unavailable'
  for (const it of items.value) {
    if (it.primary_status !== STATUS_OPERATIONAL) return 'degraded'
  }
  return 'operational'
})

const activeWindowLabel = computed(() => t(`channelStatus.windowTab.${currentWindow.value}`))

const avgAvailabilityValue = computed<number | null>(() => {
  const vals = items.value
    .map(resolveItemAvailability)
    .filter((v): v is number => v !== null && !Number.isNaN(v))
  if (vals.length === 0) return null
  return vals.reduce((sum, v) => sum + v, 0) / vals.length
})

const avgAvailabilityText = computed(() => {
  if (avgAvailabilityValue.value === null) return '-'
  return avgAvailabilityValue.value.toFixed(2)
})

const avgAvailabilityStyle = computed(() => {
  const colour = hslForPct(avgAvailabilityValue.value)
  return colour ? { color: colour } : { color: 'var(--app-text-muted)' }
})

const avgDialogLatencyMs = computed<number | null>(() => {
  const vals = items.value
    .map(it => it.primary_latency_ms)
    .filter((v): v is number => v != null && !Number.isNaN(v))
  if (vals.length === 0) return null
  return vals.reduce((sum, v) => sum + v, 0) / vals.length
})

const avgPingLatencyMs = computed<number | null>(() => {
  const vals = items.value
    .map(it => it.primary_ping_latency_ms)
    .filter((v): v is number => v != null && !Number.isNaN(v))
  if (vals.length === 0) return null
  return vals.reduce((sum, v) => sum + v, 0) / vals.length
})

const latestProbeIso = computed<string | null>(() => {
  let latestTs = 0
  let latestIso: string | null = null
  for (const it of items.value) {
    const iso = it.timeline?.[0]?.checked_at
    if (!iso) continue
    const ts = Date.parse(iso)
    if (!Number.isNaN(ts) && ts > latestTs) {
      latestTs = ts
      latestIso = iso
    }
  }
  return latestIso
})

// ── Filter & Sort Computeds ──
const providerOptions = computed(() => {
  const counts = new Map<string, number>()
  for (const it of items.value) {
    if (!it.provider) continue
    counts.set(it.provider, (counts.get(it.provider) ?? 0) + 1)
  }
  return Array.from(counts.entries()).map(([provider, count]) => ({ provider, count }))
})

const hasActiveFilters = computed(() =>
  selectedProvider.value !== 'all' ||
  statusFilter.value !== 'all' ||
  searchQuery.value.length > 0
)

function resetFilters() {
  selectedProvider.value = 'all'
  statusFilter.value = 'all'
  searchQuery.value = ''
}

const filteredItems = computed<UserMonitorView[]>(() => {
  const query = searchQuery.value.toLowerCase()
  const matched = items.value.filter(it => {
    if (selectedProvider.value !== 'all' && it.provider !== selectedProvider.value) {
      return false
    }
    if (statusFilter.value === 'issues' && !hasItemIssue(it)) {
      return false
    }
    if (query) {
      const haystacks = [
        it.name || '',
        it.group_name || '',
        it.primary_model || '',
        it.provider || '',
        providerLabel(it.provider || ''),
        ...(it.extra_models ?? []).map(m => m.model),
      ]
      const hit = haystacks.some(s => s.toLowerCase().includes(query))
      if (!hit) return false
    }
    return true
  })

  if (sortBy.value === 'default') return matched

  const sorted = [...matched]
  if (sortBy.value === 'issues_first') {
    sorted.sort((a, b) => statusSeverityRank(a) - statusSeverityRank(b))
  } else if (sortBy.value === 'latency_asc') {
    sorted.sort((a, b) => {
      const la = a.primary_latency_ms ?? Number.POSITIVE_INFINITY
      const lb = b.primary_latency_ms ?? Number.POSITIVE_INFINITY
      return la - lb
    })
  } else if (sortBy.value === 'availability_desc') {
    sorted.sort((a, b) => {
      const aa = resolveItemAvailability(a) ?? -1
      const ab = resolveItemAvailability(b) ?? -1
      return ab - aa
    })
  }
  return sorted
})

const detailTitle = computed(() => {
  return detailTarget.value?.name || t('channelStatus.detailTitle')
})

// ── Loaders ──
async function reload(silent = false) {
  if (abortController) abortController.abort()
  const ctrl = new AbortController()
  abortController = ctrl
  if (!silent) loading.value = true
  try {
    const res = await listChannelMonitorViews({ signal: ctrl.signal })
    if (ctrl.signal.aborted || abortController !== ctrl) return
    items.value = res.items || []
    // Keep detailTarget synced with fresh list snapshot if dialog is open
    if (detailTarget.value) {
      const fresh = items.value.find(it => it.id === detailTarget.value?.id)
      if (fresh) detailTarget.value = fresh
    }
    // Reset provider filter if the selected provider no longer exists
    if (
      selectedProvider.value !== 'all' &&
      !items.value.some(it => it.provider === selectedProvider.value)
    ) {
      selectedProvider.value = 'all'
    }
  } catch (err: unknown) {
    const e = err as { name?: string; code?: string }
    if (e?.name === 'AbortError' || e?.code === 'ERR_CANCELED') return
    appStore.showError(extractApiErrorMessage(err, t('channelStatus.loadError')))
  } finally {
    if (abortController === ctrl) {
      if (!silent) loading.value = false
      autoRefresh.resetCountdown()
      abortController = null
    }
  }
}

async function refresh(silent = false) {
  await reload(silent)
  // After base reload, refresh any cached detail records so non-7d availability
  // values stay in sync without forcing the user to switch tabs again.
  if (currentWindow.value !== '7d') {
    await Promise.all(items.value.map(it => loadDetail(it.id, true)))
  }
}

async function loadDetail(id: number, force = false) {
  if (!force && detailCache[id]) return
  try {
    detailCache[id] = await fetchChannelMonitorDetail(id)
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('channelStatus.detailLoadError')))
  }
}

async function ensureDetailsForWindow() {
  if (currentWindow.value === '7d') return
  await Promise.all(items.value.map(it => loadDetail(it.id)))
}

// ── Handlers ──
async function handleWindowChange(value: MonitorWindow) {
  currentWindow.value = value
  await ensureDetailsForWindow()
}

function openDetail(row: UserMonitorView) {
  detailTarget.value = row
  showDetail.value = true
}

function closeDetail() {
  showDetail.value = false
  detailTarget.value = null
}

watch(items, () => {
  void ensureDetailsForWindow()
})

watch(
  () => appStore.cachedPublicSettings?.channel_monitor_enabled,
  (enabled) => {
    if (enabled === false) autoRefresh.stop()
    else if (autoRefresh.enabled.value) autoRefresh.start()
  },
)

onMounted(() => {
  void reload(false)
  if (appStore.cachedPublicSettings?.channel_monitor_enabled !== false) {
    autoRefresh.setEnabled(autoRefresh.enabled.value)
  }
})

onBeforeUnmount(() => {
  if (abortController) abortController.abort()
})
</script>
