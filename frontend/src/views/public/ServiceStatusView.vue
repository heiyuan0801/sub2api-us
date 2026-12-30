<template>
  <div class="status-page min-h-screen flex flex-col">
    <PublicSiteHeader />

    <main class="mx-auto w-full max-w-[1248px] flex-1 px-4 py-6 sm:px-6 lg:px-9 lg:py-8">
      <!-- Live Public Channel & Model Status Dashboard (Primary View) -->
      <section
        v-if="showPublicChannelSection || !channelLoaded"
        data-testid="public-channel-status-section"
        class="space-y-4"
        :aria-label="t('publicPortal.status.title')"
      >
        <!-- Compact Header Bar -->
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex min-w-0 flex-wrap items-center gap-2.5">
            <h1 class="text-xl font-semibold tracking-tight text-highlighted sm:text-2xl">
              {{ t('publicPortal.status.title') }}
            </h1>
            <span
              v-if="channelSummary.total > 0"
              data-testid="public-channel-overall-badge"
              class="status-pill"
              :class="channelOverallPillClass"
            >
              <span class="size-2 shrink-0 rounded-full bg-current" aria-hidden="true" />
              {{ t(`channelStatus.overall.${channelOverallStatus}`) }}
            </span>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <!-- Window Switcher (7d / 15d / 30d) -->
            <div
              v-if="channelItems.length > 0"
              class="inline-flex rounded-lg border border-default bg-muted p-0.5 text-xs"
              role="group"
            >
              <button
                v-for="win in MONITOR_WINDOWS"
                :key="win"
                type="button"
                :data-testid="`public-window-${win}`"
                class="rounded-md px-2.5 py-1 font-medium transition-colors"
                :class="currentWindow === win
                  ? 'bg-default text-highlighted ring-1 ring-inset ring-default'
                  : 'text-toned hover:text-highlighted'"
                @click="handleWindowChange(win)"
              >
                {{ t(`channelStatus.windowTab.${win}`) }}
              </button>
            </div>

            <a
              v-if="statusPageUrl"
              :href="statusPageUrl"
              target="_blank"
              rel="noopener noreferrer"
              data-testid="status-external-monitor-link"
              class="inline-flex h-8 items-center gap-1.5 rounded-lg border border-default bg-elevated px-3 text-xs font-medium text-highlighted transition-colors hover:border-primary hover:text-primary"
            >
              <span>{{ t('publicPortal.status.openExternalMonitor') }}</span>
              <UIcon name="i-kubai-arrow-up-right" class="size-3.5" aria-hidden="true" />
            </a>

            <UButton
              color="neutral"
              variant="outline"
              size="sm"
              icon="i-kubai-rotate-cw"
              data-testid="status-refresh-btn"
              :loading="channelLoading"
              :disabled="channelLoading"
              @click="handleRefreshAll"
            >
              {{ t('publicPortal.status.refresh') }}
            </UButton>
          </div>
        </div>

        <!-- KPI Summary Strip -->
        <div
          v-if="channelSummary.total > 0"
          data-testid="public-monitor-kpi-strip"
          class="grid grid-cols-2 gap-3 lg:grid-cols-4"
        >
          <div class="rounded-2xl border border-default bg-default px-4 py-3 shadow-none">
            <div class="flex items-center justify-between gap-2 text-xs font-medium text-muted">
              <span>{{ t('channelStatus.kpi.healthyChannels') }}</span>
              <button
                v-if="channelSummary.issues > 0"
                type="button"
                data-testid="public-kpi-issues-btn"
                class="inline-flex items-center gap-1 rounded-full bg-rose-50 px-2 py-0.5 text-[11px] font-semibold text-rose-700 ring-1 ring-inset ring-rose-200 transition-colors hover:bg-rose-100 dark:bg-rose-500/15 dark:text-rose-300 dark:ring-rose-500/30"
                @click="statusFilter = statusFilter === 'issues' ? 'all' : 'issues'"
              >
                <span class="h-1.5 w-1.5 rounded-full bg-rose-500" aria-hidden="true"></span>
                {{ t('channelStatus.kpi.issuesBadge', { n: channelSummary.issues }) }}
              </button>
            </div>
            <div class="mt-1.5 flex items-baseline gap-1.5">
              <span
                class="font-mono text-2xl font-bold tabular-nums leading-none"
                :class="channelOverallStatus === 'operational' ? 'text-emerald-600 dark:text-emerald-400' : 'text-highlighted'"
              >
                {{ channelSummary.healthy }}
              </span>
              <span class="font-mono text-sm tabular-nums text-muted">
                / {{ channelSummary.total }}
                <span v-if="channelSummary.unknown" class="ml-1">{{ t('channelStatus.kpi.unknownCount', { n: channelSummary.unknown }) }}</span>
              </span>
            </div>
          </div>

          <div class="rounded-2xl border border-default bg-default px-4 py-3 shadow-none">
            <div class="text-xs font-medium text-muted">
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

          <div class="rounded-2xl border border-default bg-default px-4 py-3 shadow-none">
            <div class="text-xs font-medium text-muted">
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
                  class="font-mono text-xs text-muted"
                >ms</span>
              </div>
              <span
                v-if="avgPingLatencyMs != null"
                class="font-mono text-[11px] tabular-nums text-muted"
              >
                {{ t('channelStatus.kpi.avgPingSub', { ms: Math.round(avgPingLatencyMs) }) }}
              </span>
            </div>
          </div>

          <div class="rounded-2xl border border-default bg-default px-4 py-3 shadow-none">
            <div class="text-xs font-medium text-muted">
              {{ t('channelStatus.kpi.lastChecked') }}
            </div>
            <div class="mt-1.5 flex flex-wrap items-baseline justify-between gap-1.5">
              <span class="font-mono text-lg font-bold tabular-nums leading-none text-highlighted sm:text-xl">
                {{ latestProbeIso ? formatShortDateTime(latestProbeIso) : '-' }}
              </span>
              <span class="text-[11px] text-muted">
                {{ latestProbeIso ? formatRelativeTime(latestProbeIso) : t('channelStatus.kpi.noChecksYet') }}
              </span>
            </div>
          </div>
        </div>

        <!-- Filter, Search, Sort & View Mode Toolbar -->
        <div
          v-if="channelItems.length > 0"
          data-testid="public-monitor-toolbar"
          class="flex flex-wrap items-center justify-between gap-2.5 rounded-2xl border border-default bg-default px-3.5 py-2.5 shadow-none sm:px-4"
        >
          <div class="flex flex-wrap items-center gap-2">
            <div
              v-if="providerOptions.length > 1"
              class="flex flex-wrap items-center gap-1.5"
            >
              <button
                type="button"
                data-testid="public-provider-filter-all"
                class="inline-flex h-7 items-center gap-1 rounded-full border px-2.5 text-xs font-medium transition-colors"
                :class="selectedProvider === 'all'
                  ? 'border-primary bg-primary/10 text-primary'
                  : 'border-default bg-muted/70 text-toned hover:border-accented hover:text-highlighted'"
                @click="selectedProvider = 'all'"
              >
                {{ t('channelStatus.allProviders') }}
                <span class="tabular-nums opacity-75">{{ channelItems.length }}</span>
              </button>
              <button
                v-for="opt in providerOptions"
                :key="opt.provider"
                type="button"
                :data-testid="`public-provider-filter-${opt.provider}`"
                class="inline-flex h-7 items-center gap-1.5 rounded-full border px-2.5 text-xs font-medium transition-colors"
                :class="selectedProvider === opt.provider
                  ? 'border-primary bg-primary/10 text-primary'
                  : 'border-default bg-muted/70 text-toned hover:border-accented hover:text-highlighted'"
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

            <div
              class="inline-flex rounded-lg border border-default bg-muted p-0.5 text-xs"
              role="group"
            >
              <button
                type="button"
                class="rounded-md px-2.5 py-1 font-medium transition-colors"
                :class="statusFilter === 'all'
                  ? 'bg-default text-highlighted ring-1 ring-inset ring-default'
                  : 'text-toned hover:text-highlighted'"
                @click="statusFilter = 'all'"
              >
                {{ t('channelStatus.toolbar.allStatus') }}
              </button>
              <button
                type="button"
                class="inline-flex items-center gap-1 rounded-md px-2.5 py-1 font-medium transition-colors"
                :class="statusFilter === 'issues'
                  ? 'bg-default text-rose-600 ring-1 ring-inset ring-default dark:text-rose-400'
                  : 'text-toned hover:text-highlighted'"
                @click="statusFilter = 'issues'"
              >
                {{ t('channelStatus.toolbar.issuesOnly') }}
                <span
                  v-if="channelSummary.issues > 0"
                  class="inline-flex min-w-[16px] items-center justify-center rounded-full bg-rose-100 px-1 text-[10px] font-semibold tabular-nums text-rose-700 dark:bg-rose-500/20 dark:text-rose-300"
                >
                  {{ channelSummary.issues }}
                </span>
              </button>
            </div>
          </div>

          <div class="flex flex-1 flex-wrap items-center justify-end gap-2 sm:flex-initial">
            <div class="relative min-w-[170px] flex-1 sm:w-48 sm:flex-initial">
              <Icon
                name="search"
                size="xs"
                class="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 text-muted"
              />
              <input
                v-model.trim="searchQuery"
                type="text"
                data-testid="public-monitor-search-input"
                :placeholder="t('channelStatus.searchPlaceholder')"
                class="h-8 w-full rounded-lg border border-default bg-muted/60 pl-8 pr-7 text-xs text-highlighted placeholder:text-muted focus:border-primary focus:bg-default focus:outline-none"
              />
              <button
                v-if="searchQuery"
                type="button"
                class="absolute right-2 top-1/2 -translate-y-1/2 text-muted hover:text-highlighted"
                :aria-label="t('common.clear')"
                @click="searchQuery = ''"
              >
                <Icon name="x" size="xs" />
              </button>
            </div>

            <select
              v-model="sortBy"
              data-testid="public-monitor-sort-select"
              class="h-8 rounded-lg border border-default bg-default px-2.5 text-xs font-medium text-toned focus:border-primary focus:outline-none"
            >
              <option value="issues_first">{{ t('channelStatus.toolbar.sortIssuesFirst') }}</option>
              <option value="default">{{ t('channelStatus.toolbar.sortDefault') }}</option>
              <option value="latency_asc">{{ t('channelStatus.toolbar.sortLatencyAsc') }}</option>
              <option value="availability_desc">{{ t('channelStatus.toolbar.sortAvailabilityDesc') }}</option>
            </select>

            <div
              class="inline-flex rounded-lg border border-default bg-muted p-0.5"
              role="group"
            >
              <button
                type="button"
                class="inline-flex h-7 items-center gap-1 rounded-md px-2 text-xs font-medium transition-colors"
                :class="viewMode === 'rows'
                  ? 'bg-default text-primary ring-1 ring-inset ring-default'
                  : 'text-toned hover:text-highlighted'"
                :title="t('channelStatus.toolbar.viewRows')"
                :aria-pressed="viewMode === 'rows'"
                @click="viewMode = 'rows'"
              >
                <Icon name="menu" size="xs" />
                <span class="hidden md:inline">{{ t('channelStatus.toolbar.viewRows') }}</span>
              </button>
              <button
                type="button"
                class="inline-flex h-7 items-center gap-1 rounded-md px-2 text-xs font-medium transition-colors"
                :class="viewMode === 'cards'
                  ? 'bg-default text-primary ring-1 ring-inset ring-default'
                  : 'text-toned hover:text-highlighted'"
                :title="t('channelStatus.toolbar.viewCards')"
                :aria-pressed="viewMode === 'cards'"
                @click="viewMode = 'cards'"
              >
                <Icon name="grid" size="xs" />
                <span class="hidden md:inline">{{ t('channelStatus.toolbar.viewCards') }}</span>
              </button>
            </div>
          </div>
        </div>

        <MonitorCardGrid
          :items="filteredChannelItems"
          :total-count="channelItems.length"
          :has-active-filters="hasActiveChannelFilters"
          :window="currentWindow"
          :countdown-seconds="0"
          :loading="channelLoading && !channelLoaded"
          :detail-cache="detailCache"
          :view-mode="viewMode"
          :group-rates="groupRates"
          @card-click="openDetail"
          @reset-filters="resetChannelFilters"
        />

        <MonitorDetailDialog
          :show="showDetail"
          :monitor-id="detailTarget?.id ?? null"
          :monitor="detailTarget"
          :now-ms="nowMs"
          :title="detailTitle"
          public-mode
          @close="closeDetail"
        />
      </section>

      <!-- Compact Readiness Fallback (only when no public channel monitors are configured) -->
      <section
        v-else
        data-testid="status-summary-card"
        class="status-hero"
        :class="`status-hero-${probeState}`"
      >
        <div class="status-hero-top">
          <div class="min-w-0 space-y-2">
            <div class="flex flex-wrap items-center gap-2">
              <h1 class="text-xl font-semibold tracking-tight text-highlighted sm:text-2xl">
                {{ stateCopy.title }}
              </h1>
              <span
                data-testid="status-badge"
                class="status-pill"
                :class="statePillClass"
              >
                <span
                  class="size-2 shrink-0 rounded-full bg-current"
                  :class="{ 'animate-pulse': probeState === 'checking' }"
                  aria-hidden="true"
                />
                {{ stateCopy.badge }}
              </span>
              <UBadge v-if="scopeBadgeLabel" size="sm" color="neutral" variant="outline" data-testid="status-scope-badge">
                {{ scopeBadgeLabel }}
              </UBadge>
            </div>
          </div>

          <div class="flex shrink-0 flex-wrap items-center gap-2">
            <a
              v-if="statusPageUrl"
              :href="statusPageUrl"
              target="_blank"
              rel="noopener noreferrer"
              data-testid="status-external-monitor-link"
              class="inline-flex h-8 items-center gap-1.5 rounded-lg border border-default bg-elevated px-3 text-xs font-medium text-highlighted transition-colors hover:border-primary hover:text-primary"
            >
              <span>{{ t('publicPortal.status.openExternalMonitor') }}</span>
              <UIcon name="i-kubai-arrow-up-right" class="size-3.5" aria-hidden="true" />
            </a>
            <UButton
              color="neutral"
              variant="outline"
              size="sm"
              icon="i-kubai-rotate-cw"
              data-testid="status-refresh-btn"
              :loading="probeState === 'checking' || channelLoading"
              :disabled="probeState === 'checking'"
              @click="handleRefreshAll"
            >
              {{
                probeState === 'checking'
                  ? t('publicPortal.status.checking')
                  : t('publicPortal.status.refresh')
              }}
            </UButton>
          </div>
        </div>

        <dl class="status-telemetry">
          <div class="status-telemetry-item">
            <dt>{{ t('publicPortal.status.probeTarget') }}</dt>
            <dd class="font-mono" data-testid="status-probe-target">
              {{ probedEndpoint || t('publicPortal.status.notAvailable') }}
            </dd>
          </div>
          <div class="status-telemetry-item">
            <dt>{{ t('publicPortal.status.httpStatus') }}</dt>
            <dd class="font-mono" data-testid="status-http-code">
              {{ httpStatus !== null ? String(httpStatus) : t('publicPortal.status.notAvailable') }}
            </dd>
          </div>
          <div class="status-telemetry-item">
            <dt>{{ t('publicPortal.status.latency') }}</dt>
            <dd class="font-mono">
              {{ latencyMs !== null ? `${latencyMs} ms` : t('publicPortal.status.notAvailable') }}
            </dd>
          </div>
          <div class="status-telemetry-item">
            <dt>{{ t('publicPortal.status.lastChecked') }}</dt>
            <dd>
              {{ lastCheckedDisplay || t('publicPortal.status.notAvailable') }}
            </dd>
          </div>
        </dl>
      </section>
    </main>

    <PublicSiteFooter />
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import PublicSiteHeader from '@/components/public/PublicSiteHeader.vue'
import PublicSiteFooter from '@/components/public/PublicSiteFooter.vue'
import Icon from '@/components/icons/Icon.vue'
import ProviderIcon from '@/components/user/monitor/ProviderIcon.vue'
import MonitorCardGrid, { type MonitorViewMode } from '@/components/user/monitor/MonitorCardGrid.vue'
import MonitorDetailDialog from '@/components/user/MonitorDetailDialog.vue'
import type { MonitorWindow, OverallStatus } from '@/components/user/monitor/MonitorHero.vue'
import {
  publicList as listPublicChannelMonitors,
  publicStatus as fetchPublicChannelMonitorDetail,
  type UserMonitorDetail,
  type UserMonitorView,
} from '@/api/channelMonitor'
import { getPublicGroups } from '@/api/modelPlaza'
import {
  useChannelMonitorFormat,
  hslForPct,
  latencyToneClass,
  formatShortDateTime,
  providerIconTintClass,
} from '@/composables/useChannelMonitorFormat'
import { channelHealth, currentChannel, hasItemIssue, summarizeChannels } from '@/utils/channelHealth'
import { isLocaleCode } from '@/i18n/localeConfig'
import { useAppStore } from '@/stores/app'
import { indexablePublicQuery, writePageHead } from '@/utils/publicSeo'
import { sanitizeUrl } from '@/utils/url'
import {
  runReadinessProbe,
  type ProbeSource,
  type ReadinessProbeState,
} from '@/utils/readinessProbe'

const { t, locale } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const { providerLabel, formatRelativeTime } = useChannelMonitorFormat()

const MONITOR_WINDOWS: MonitorWindow[] = ['7d', '15d', '30d']
type StatusFilter = 'all' | 'issues'
type SortOption = 'default' | 'issues_first' | 'latency_asc' | 'availability_desc'

const probeState = ref<ReadinessProbeState>('checking')
const probeSource = ref<ProbeSource>('none')
const probedEndpoint = ref('')
const httpStatus = ref<number | null>(null)
const latencyMs = ref<number | null>(null)
const lastCheckedAt = ref<Date | null>(null)

// ── Public V1 Channel Monitors State ──
const channelSnapshot = ref<UserMonitorView[]>([])
const channelLoading = ref(false)
const channelLoaded = ref(false)
const currentWindow = ref<MonitorWindow>('7d')
const detailCache = reactive<Record<number, UserMonitorDetail>>({})
const groupRates = ref<Record<string, number>>({})
const selectedProvider = ref<string>('all')
const statusFilter = ref<StatusFilter>('all')
const searchQuery = ref('')
const sortBy = ref<SortOption>('issues_first')
const viewMode = ref<MonitorViewMode>('rows')
const showDetail = ref(false)
const selectedId = ref<number | null>(null)
const nowMs = ref(Date.now())
let clockOffset = 0
let clockTimer: ReturnType<typeof setInterval> | undefined
let channelController: AbortController | null = null

const channelItems = computed(() => channelSnapshot.value.map(item => currentChannel(item, nowMs.value)))
const showPublicChannelSection = computed(() => channelItems.value.length > 0)
const channelSummary = computed(() => summarizeChannels(channelItems.value))
const channelOverallStatus = computed<OverallStatus>(() => channelSummary.value.overall)
const detailTarget = computed(() => channelItems.value.find(item => item.id === selectedId.value) ?? null)
const detailTitle = computed(() => detailTarget.value?.name || t('channelStatus.detailTitle'))

const channelOverallPillClass = computed(() => {
  switch (channelOverallStatus.value) {
    case 'operational':
      return 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-800/70 dark:bg-emerald-950/60 dark:text-emerald-300'
    case 'degraded':
      return 'border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-800/70 dark:bg-amber-950/60 dark:text-amber-300'
    case 'unavailable':
      return 'border-red-200 bg-red-50 text-red-700 dark:border-red-800/70 dark:bg-red-950/60 dark:text-red-300'
    default:
      return 'border-default bg-muted text-default'
  }
})

function statusSeverityRank(it: UserMonitorView): number {
  return { unavailable: 0, degraded: 1, unknown: 2, operational: 3 }[channelHealth(it)]
}

function resolveChannelAvailability(item: UserMonitorView): number | null {
  if (currentWindow.value === '7d') return item.availability_7d ?? null
  const detail = detailCache[item.id]
  if (!detail) return null
  const primary = detail.models.find(m => m.model === item.primary_model)
  if (!primary) return null
  return currentWindow.value === '15d' ? primary.availability_15d ?? null : primary.availability_30d ?? null
}

const activeWindowLabel = computed(() => t(`channelStatus.windowTab.${currentWindow.value}`))

const avgAvailabilityValue = computed<number | null>(() => {
  const vals = channelItems.value
    .filter(it => it.check_mode !== 'quota')
    .map(resolveChannelAvailability)
    .filter((v): v is number => v !== null && !Number.isNaN(v))
  if (vals.length === 0) return null
  return vals.reduce((sum, v) => sum + v, 0) / vals.length
})

const avgAvailabilityText = computed(() =>
  avgAvailabilityValue.value === null ? '-' : avgAvailabilityValue.value.toFixed(2)
)

const avgAvailabilityStyle = computed(() => {
  const colour = hslForPct(avgAvailabilityValue.value)
  return colour ? { color: colour } : { color: 'var(--ui-text-muted)' }
})

const avgDialogLatencyMs = computed<number | null>(() => {
  const vals = channelItems.value
    .filter(it => it.check_mode !== 'quota')
    .filter(it => it.primary_status === 'operational' || it.primary_status === 'degraded')
    .map(it => it.primary_latency_ms)
    .filter((v): v is number => v != null && !Number.isNaN(v))
  if (vals.length === 0) return null
  return vals.reduce((sum, v) => sum + v, 0) / vals.length
})

const avgPingLatencyMs = computed<number | null>(() => {
  const vals = channelItems.value
    .filter(it => it.check_mode !== 'quota')
    .map(it => it.primary_ping_latency_ms)
    .filter((v): v is number => v != null && !Number.isNaN(v))
  if (vals.length === 0) return null
  return vals.reduce((sum, v) => sum + v, 0) / vals.length
})

const latestProbeIso = computed<string | null>(() => {
  let latestTs = 0
  let latestIso: string | null = null
  for (const it of channelItems.value) {
    for (const iso of [it.primary_checked_at ?? it.timeline?.[0]?.checked_at, ...(it.extra_models ?? []).map(m => m.checked_at)]) {
      if (iso && Date.parse(iso) > latestTs) {
        latestTs = Date.parse(iso)
        latestIso = iso
      }
    }
  }
  return latestIso
})

const providerOptions = computed(() => {
  const counts = new Map<string, number>()
  for (const it of channelItems.value) {
    if (!it.provider) continue
    counts.set(it.provider, (counts.get(it.provider) ?? 0) + 1)
  }
  return Array.from(counts.entries()).map(([provider, count]) => ({ provider, count }))
})

const hasActiveChannelFilters = computed(() =>
  selectedProvider.value !== 'all' ||
  statusFilter.value !== 'all' ||
  searchQuery.value.length > 0
)

function resetChannelFilters() {
  selectedProvider.value = 'all'
  statusFilter.value = 'all'
  searchQuery.value = ''
}

const filteredChannelItems = computed<UserMonitorView[]>(() => {
  const query = searchQuery.value.toLowerCase()
  const matched = channelItems.value.filter(it => {
    if (selectedProvider.value !== 'all' && it.provider !== selectedProvider.value) return false
    if (statusFilter.value === 'issues' && !hasItemIssue(it)) return false
    if (query) {
      const haystacks = [
        it.name || '',
        it.group_name || '',
        it.primary_model || '',
        it.provider || '',
        providerLabel(it.provider || ''),
        ...(it.extra_models ?? []).map(m => m.model),
      ]
      if (!haystacks.some(s => s.toLowerCase().includes(query))) return false
    }
    return true
  })

  if (sortBy.value === 'default') return matched
  const sorted = [...matched]
  if (sortBy.value === 'issues_first') {
    sorted.sort((a, b) => statusSeverityRank(a) - statusSeverityRank(b))
  } else if (sortBy.value === 'latency_asc') {
    sorted.sort((a, b) => (a.primary_latency_ms ?? Number.POSITIVE_INFINITY) - (b.primary_latency_ms ?? Number.POSITIVE_INFINITY))
  } else if (sortBy.value === 'availability_desc') {
    sorted.sort((a, b) => (resolveChannelAvailability(b) ?? -1) - (resolveChannelAvailability(a) ?? -1))
  }
  return sorted
})

async function loadPublicChannels() {
  channelController?.abort()
  const ctrl = new AbortController()
  channelController = ctrl
  channelLoading.value = true
  try {
    const res = await listPublicChannelMonitors({ signal: ctrl.signal })
    if (ctrl.signal.aborted || channelController !== ctrl) return
    const serverTime = Date.parse(res.server_time ?? '')
    clockOffset = Number.isFinite(serverTime) ? serverTime - Date.now() : 0
    nowMs.value = Date.now() + clockOffset
    channelSnapshot.value = res.items || []
    if (selectedProvider.value !== 'all' && !channelItems.value.some(it => it.provider === selectedProvider.value)) {
      selectedProvider.value = 'all'
    }
    if (currentWindow.value !== '7d') {
      await ensureDetailsForWindow(true)
    }
  } catch {
    channelSnapshot.value = []
  } finally {
    if (channelController === ctrl) {
      channelLoading.value = false
      channelLoaded.value = true
      channelController = null
    }
  }
  if (channelItems.value.length === 0) {
    await checkReadiness()
  }
}

async function loadPublicGroupRates() {
  try {
    const res = await getPublicGroups()
    const next: Record<string, number> = {}
    for (const g of res.groups ?? []) {
      const rate = g.user_rate_multiplier ?? g.rate_multiplier
      const key = g.name?.trim().toLowerCase()
      if (key && typeof rate === 'number' && Number.isFinite(rate) && rate > 0) {
        next[key] = rate
      }
    }
    groupRates.value = next
  } catch {
    // Rate badges are optional; ignore errors silently.
  }
}

async function loadPublicDetail(id: number, force = false) {
  if (!force && detailCache[id]) return
  try {
    detailCache[id] = await fetchPublicChannelMonitorDetail(id)
  } catch {
    // Ignore optional window detail failures.
  }
}

async function ensureDetailsForWindow(force = false) {
  if (currentWindow.value === '7d') return
  await Promise.all(channelItems.value.map(it => loadPublicDetail(it.id, force)))
}

async function handleWindowChange(win: MonitorWindow) {
  currentWindow.value = win
  await ensureDetailsForWindow()
}

function openDetail(item: UserMonitorView) {
  selectedId.value = item.id
  showDetail.value = true
}

function closeDetail() {
  showDetail.value = false
  selectedId.value = null
}

function handleRefreshAll() {
  void loadPublicChannels()
}

const siteName = computed(() => appStore.cachedPublicSettings?.site_name || appStore.siteName || 'Sub2API')
const statusPageUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.status_page_url ?? ''))

const lastCheckedDisplay = computed(() => {
  if (!lastCheckedAt.value) return ''
  try {
    return lastCheckedAt.value.toLocaleString(locale.value)
  } catch {
    return lastCheckedAt.value.toISOString()
  }
})

const scopeBadgeLabel = computed(() => {
  if (probeSource.value === 'haIngress') return t('publicPortal.status.scopeBadges.haIngress')
  if (probeSource.value === 'nodeStatus') return t('publicPortal.status.scopeBadges.nodeStatus')
  return ''
})

const statePillClass = computed(() => {
  switch (probeState.value) {
    case 'ready':
      return 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-800/70 dark:bg-emerald-950/60 dark:text-emerald-300'
    case 'notReady':
    case 'unreachable':
      return 'border-red-200 bg-red-50 text-red-700 dark:border-red-800/70 dark:bg-red-950/60 dark:text-red-300'
    case 'timeout':
      return 'border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-800/70 dark:bg-amber-950/60 dark:text-amber-300'
    default:
      return 'border-default bg-muted text-default'
  }
})

const stateCopy = computed(() => {
  if (probeState.value === 'ready') {
    const key = probeSource.value === 'haIngress' ? 'readyIngress' : 'readyNode'
    return {
      badge: t('publicPortal.status.states.ready.badge'),
      title: t(`publicPortal.status.states.${key}.title`),
    }
  }
  if (probeState.value === 'notReady') {
    const key = probeSource.value === 'haIngress' ? 'notReadyIngress' : 'notReadyNode'
    return {
      badge: t('publicPortal.status.states.notReady.badge'),
      title: t(`publicPortal.status.states.${key}.title`),
    }
  }
  return {
    badge: t(`publicPortal.status.states.${probeState.value}.badge`),
    title: t(`publicPortal.status.states.${probeState.value}.title`),
  }
})

let probeController: AbortController | null = null
let probeSeq = 0

async function checkReadiness() {
  probeController?.abort()
  const controller = new AbortController()
  probeController = controller
  const seq = ++probeSeq

  probeState.value = 'checking'
  probeSource.value = 'none'
  probedEndpoint.value = 'GET /ingress-ready'
  httpStatus.value = null
  latencyMs.value = null

  const result = await runReadinessProbe(controller.signal)
  if (!result || seq !== probeSeq) return

  probeSource.value = result.source
  probedEndpoint.value = result.endpoint
  httpStatus.value = result.httpStatus
  latencyMs.value = result.latencyMs
  lastCheckedAt.value = result.checkedAt
  probeState.value = result.state
}

watch(
  [() => locale.value, siteName, () => appStore.siteLogo, () => appStore.backendModeEnabled, () => route.fullPath],
  () => {
    const activeLocale = isLocaleCode(locale.value) ? locale.value : undefined
    const urlLocale = isLocaleCode(route.query.lang) ? route.query.lang : undefined
    writePageHead({
      title: `${t('seo.status.title')} · ${siteName.value}`,
      description: t('seo.status.description'),
      siteName: siteName.value,
      siteLogo: appStore.siteLogo,
      supportEmail: appStore.cachedPublicSettings?.support_email,
      supportDiscordUrl: appStore.cachedPublicSettings?.support_discord_url,
      path: '/status',
      type: 'WebPage',
      locale: activeLocale,
      urlLocale,
      translated: true,
      noIndex: appStore.backendModeEnabled || !indexablePublicQuery(route.query),
    })
  },
  { immediate: true }
)

watch(
  () => locale.value,
  (nextLocale, prevLocale) => {
    if (!nextLocale || nextLocale === prevLocale) return
    for (const key of Object.keys(detailCache)) {
      delete detailCache[Number(key)]
    }
    void loadPublicChannels()
    void loadPublicGroupRates()
  }
)

onMounted(() => {
  if (!appStore.publicSettingsLoaded) {
    void appStore.fetchPublicSettings()
  }
  clockTimer = setInterval(() => { nowMs.value = Date.now() + clockOffset }, 5000)
  void loadPublicChannels()
  void loadPublicGroupRates()
})

onBeforeUnmount(() => {
  probeSeq++
  probeController?.abort()
  channelController?.abort()
  clearInterval(clockTimer)
})
</script>

<style scoped>
.status-page {
  background: var(--app-page-bg);
  color: var(--ui-text-highlighted);
}
.status-hero {
  border: 1px solid var(--ui-border);
  border-top-width: 3px;
  border-radius: 14px;
  background: var(--ui-bg);
  box-shadow: none;
  overflow: hidden;
}
.status-hero-ready { border-top-color: var(--ui-success); }
.status-hero-notReady,
.status-hero-unreachable { border-top-color: var(--ui-error); }
.status-hero-timeout { border-top-color: var(--ui-warning); }
.status-hero-unobserved,
.status-hero-checking { border-top-color: var(--ui-primary); }

.status-hero-top {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 1.25rem 1.5rem;
}
.status-pill {
  display: inline-flex;
  align-items: center;
  gap: .4rem;
  border: 1px solid transparent;
  border-radius: 999px;
  padding: .15rem .65rem;
  font-size: .75rem;
  font-weight: 600;
}
.status-telemetry {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  border-top: 1px solid var(--ui-border);
  background: var(--ui-bg-muted);
}
@media (min-width: 768px) {
  .status-telemetry { grid-template-columns: repeat(4, minmax(0, 1fr)); }
}
.status-telemetry-item {
  min-width: 0;
  padding: .85rem 1.25rem;
  border-right: 1px solid var(--ui-border);
  border-bottom: 1px solid var(--ui-border);
}
.status-telemetry-item:nth-child(2n) { border-right-color: transparent; }
@media (min-width: 768px) {
  .status-telemetry-item {
    padding: .9rem 1.5rem;
    border-bottom: 0;
    border-right-color: var(--ui-border);
  }
  .status-telemetry-item:nth-child(2n) { border-right-color: var(--ui-border); }
  .status-telemetry-item:last-child { border-right-color: transparent; }
}
.status-telemetry-item dt {
  font-size: .72rem;
  font-weight: 500;
  color: var(--ui-text-muted);
}
.status-telemetry-item dd {
  margin-top: .25rem;
  font-size: .8125rem;
  font-weight: 600;
  color: var(--ui-text-highlighted);
  overflow-wrap: anywhere;
  font-variant-numeric: tabular-nums;
}
</style>
