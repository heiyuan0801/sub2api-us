<template>
  <BaseDialog
    :show="show"
    :title="title"
    width="wide"
    @close="$emit('close')"
  >
    <div v-if="loading" class="py-10 text-center text-sm text-[var(--app-text-muted)]">
      {{ t('common.loading') }}
    </div>
    <div v-else-if="!detail" class="py-10 text-center text-sm text-[var(--app-text-muted)]">
      {{ t('channelStatus.detailLoadError') }}
    </div>
    <div v-else class="space-y-4">
      <!-- Channel metadata strip -->
      <div
        v-if="metaProvider || metaGroupName"
        class="flex flex-wrap items-center gap-2 text-xs"
      >
        <span
          v-if="metaProvider"
          class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 font-medium"
          :class="providerBadgeClass(metaProvider)"
        >
          <ProviderIcon :provider="metaProvider" :size="13" />
          {{ providerLabel(metaProvider) }}
        </span>
        <span
          v-if="metaGroupName"
          class="inline-flex items-center rounded-full border border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)] px-2.5 py-0.5 font-medium text-[var(--app-text-secondary)]"
        >
          {{ metaGroupName }}
        </span>
      </div>

      <!-- Summary Stat Tiles + SVG Latency Trend Chart (when monitor timeline snapshot is available) -->
      <template v-if="monitor && orderedTimeline.length > 0">
        <div
          data-testid="detail-latency-stats"
          class="grid grid-cols-2 gap-2.5 sm:grid-cols-4"
        >
          <div class="rounded-xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)]/60 px-3 py-2.5">
            <div class="text-[11px] text-[var(--app-text-muted)]">
              {{ t('channelStatus.detail.latestStatus') }}
            </div>
            <div class="mt-1.5">
              <span
                class="inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 text-xs font-medium"
                :class="statusBadgeClass(monitor.primary_status)"
              >
                <span
                  class="h-1.5 w-1.5 rounded-full"
                  :class="statusDotClass(monitor.primary_status)"
                  aria-hidden="true"
                ></span>
                {{ statusLabel(monitor.primary_status) }}
              </span>
            </div>
          </div>

          <div class="rounded-xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)]/60 px-3 py-2.5">
            <div class="text-[11px] text-[var(--app-text-muted)]">
              {{ t('channelStatus.detail.p50Latency') }}
            </div>
            <div
              class="mt-1 font-mono text-base font-bold tabular-nums"
              :class="latencyToneClass(p50DialogMs, 'dialog')"
            >
              {{ formatMsValue(p50DialogMs) }}
            </div>
          </div>

          <div class="rounded-xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)]/60 px-3 py-2.5">
            <div class="text-[11px] text-[var(--app-text-muted)]">
              {{ t('channelStatus.detail.p95Latency') }}
            </div>
            <div
              class="mt-1 font-mono text-base font-bold tabular-nums"
              :class="latencyToneClass(p95DialogMs, 'dialog')"
            >
              {{ formatMsValue(p95DialogMs) }}
            </div>
          </div>

          <div class="rounded-xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)]/60 px-3 py-2.5">
            <div class="text-[11px] text-[var(--app-text-muted)]">
              {{ t('channelStatus.detail.avgPing') }}
            </div>
            <div
              class="mt-1 font-mono text-base font-bold tabular-nums"
              :class="latencyToneClass(avgPingMs, 'ping')"
            >
              {{ formatMsValue(avgPingMs) }}
            </div>
          </div>
        </div>

        <!-- SVG Dual-Line Latency Trend Chart -->
        <div
          v-if="hasChartData"
          data-testid="detail-latency-chart"
          class="rounded-xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] p-3.5"
          @mouseleave="hoveredPointIdx = null"
        >
          <div class="mb-2 flex flex-wrap items-center justify-between gap-2 text-xs">
            <div class="flex items-center gap-3">
              <span class="font-semibold text-[var(--app-text-primary)]">
                {{ t('channelStatus.detail.trendTitle', { n: orderedTimeline.length }) }}
              </span>
              <span class="inline-flex items-center gap-1.5 text-[11px] text-[var(--app-text-muted)]">
                <span class="h-2 w-2 rounded-full bg-emerald-500" aria-hidden="true"></span>
                {{ t('monitorCommon.dialogLatencyShort') }}
              </span>
              <span
                v-if="hasPingSeries"
                class="inline-flex items-center gap-1.5 text-[11px] text-[var(--app-text-muted)]"
              >
                <span class="h-0.5 w-3 border-t-2 border-dashed border-sky-500" aria-hidden="true"></span>
                {{ t('monitorCommon.pingShort') }}
              </span>
            </div>

            <!-- Live hovered point readout -->
            <div
              v-if="hoveredPoint"
              class="flex items-center gap-2.5 font-mono text-[11px] tabular-nums text-[var(--app-text-secondary)]"
            >
              <span class="text-[var(--app-text-muted)]">
                {{ formatShortDateTime(hoveredPoint.checked_at) }}
              </span>
              <span class="inline-flex items-center gap-1 font-sans font-medium">
                <span
                  class="h-1.5 w-1.5 rounded-full"
                  :class="statusDotClass(hoveredPoint.status)"
                ></span>
                {{ statusLabel(hoveredPoint.status) }}
              </span>
              <span :class="latencyToneClass(hoveredPoint.latency_ms, 'dialog')">
                {{ formatMsValue(hoveredPoint.latency_ms) }}
              </span>
              <span
                v-if="hoveredPoint.ping_latency_ms != null"
                class="text-sky-600 dark:text-sky-400"
              >
                PING {{ Math.round(hoveredPoint.ping_latency_ms) }} ms
              </span>
            </div>
          </div>

          <svg
            :viewBox="`0 0 ${CHART_W} ${CHART_H}`"
            class="h-40 w-full overflow-visible"
            role="img"
            :aria-label="t('channelStatus.detail.trendTitle', { n: orderedTimeline.length })"
          >
            <defs>
              <linearGradient :id="areaGradientId" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stop-color="#10b981" stop-opacity="0.22" />
                <stop offset="100%" stop-color="#10b981" stop-opacity="0.01" />
              </linearGradient>
            </defs>

            <!-- Horizontal gridlines & Y-axis labels -->
            <g v-for="tick in yTicks" :key="tick.value">
              <line
                :x1="PAD_L"
                :x2="CHART_W - PAD_R"
                :y1="tick.y"
                :y2="tick.y"
                stroke="currentColor"
                class="text-[var(--app-border-subtle)]"
                stroke-dasharray="3 3"
                stroke-width="1"
              />
              <text
                :x="PAD_L - 6"
                :y="tick.y + 3"
                text-anchor="end"
                class="fill-[var(--app-text-muted)] font-mono text-[10px]"
              >
                {{ tick.label }}
              </text>
            </g>

            <!-- Dialog latency area segments -->
            <path
              v-for="(d, idx) in dialogAreaPaths"
              :key="`area-${idx}`"
              :d="d"
              :fill="`url(#${areaGradientId})`"
            />

            <!-- Endpoint ping dashed polyline segments -->
            <path
              v-for="(d, idx) in pingLinePaths"
              :key="`ping-${idx}`"
              :d="d"
              fill="none"
              stroke="#0ea5e9"
              stroke-width="1.5"
              stroke-dasharray="4 3"
              stroke-linecap="round"
              stroke-linejoin="round"
            />

            <!-- Dialog latency main polyline segments -->
            <path
              v-for="(d, idx) in dialogLinePaths"
              :key="`dialog-${idx}`"
              :d="d"
              fill="none"
              stroke="#10b981"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
            />

            <!-- Hover vertical guide -->
            <line
              v-if="hoveredCoords"
              :x1="hoveredCoords.x"
              :x2="hoveredCoords.x"
              :y1="PAD_T"
              :y2="CHART_H - PAD_B"
              stroke="currentColor"
              class="text-[var(--app-border-strong)]"
              stroke-dasharray="2 2"
              stroke-width="1"
            />

            <!-- Point markers (highlight anomalies + hovered point) -->
            <g v-for="(pt, idx) in chartPoints" :key="`pt-${idx}`">
              <circle
                v-if="pt.status !== 'operational' || hoveredPointIdx === idx"
                :cx="pt.x"
                :cy="pt.dialogY ?? (CHART_H - PAD_B)"
                :r="hoveredPointIdx === idx ? 4 : 3"
                :fill="pointMarkerColor(pt.status)"
                stroke="var(--app-surface-card)"
                stroke-width="1.5"
              />
              <circle
                v-if="hoveredPointIdx === idx && pt.pingY !== null"
                :cx="pt.x"
                :cy="pt.pingY"
                r="3.2"
                fill="#0ea5e9"
                stroke="var(--app-surface-card)"
                stroke-width="1.5"
              />
            </g>

            <!-- X-axis start/end time labels -->
            <text
              :x="PAD_L"
              :y="CHART_H - 4"
              text-anchor="start"
              class="fill-[var(--app-text-muted)] font-mono text-[10px]"
            >
              {{ formatShortDateTime(orderedTimeline[0]?.checked_at) }}
            </text>
            <text
              :x="CHART_W - PAD_R"
              :y="CHART_H - 4"
              text-anchor="end"
              class="fill-[var(--app-text-muted)] font-mono text-[10px]"
            >
              {{ formatShortDateTime(orderedTimeline[orderedTimeline.length - 1]?.checked_at) }}
            </text>

            <!-- Invisible interactive hover hit columns -->
            <rect
              v-for="(pt, idx) in chartPoints"
              :key="`hit-${idx}`"
              :x="pt.hitX"
              :y="PAD_T"
              :width="pt.hitW"
              :height="CHART_H - PAD_T - PAD_B"
              fill="transparent"
              class="cursor-crosshair"
              @mouseenter="hoveredPointIdx = idx"
            />
          </svg>
        </div>
      </template>

      <!-- Multi-Model Detail Table -->
      <div class="overflow-hidden rounded-xl border border-[var(--app-border-subtle)]">
        <div class="overflow-x-auto">
          <table class="w-full text-left text-sm">
            <thead class="border-b border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)]/75">
              <tr class="text-xs font-medium text-[var(--app-text-muted)]">
                <th class="px-3.5 py-2.5">{{ t('channelStatus.detailColumns.model') }}</th>
                <th class="px-3 py-2.5">{{ t('channelStatus.detailColumns.latestStatus') }}</th>
                <th class="px-3 py-2.5 text-right">{{ t('channelStatus.detailColumns.latestLatency') }}</th>
                <th class="px-3 py-2.5 text-right">{{ t('channelStatus.detailColumns.availability7d') }}</th>
                <th class="px-3 py-2.5 text-right">{{ t('channelStatus.detailColumns.availability15d') }}</th>
                <th class="px-3 py-2.5 text-right">{{ t('channelStatus.detailColumns.availability30d') }}</th>
                <th class="px-3.5 py-2.5 text-right">{{ t('channelStatus.detailColumns.avgLatency7d') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-[var(--app-border-subtle)]/75 bg-[var(--app-surface-card)]">
              <tr
                v-for="m in currentModels"
                :key="m.model"
                class="transition-colors hover:bg-[var(--app-surface-subtle)]/45"
              >
                <td class="px-3.5 py-2.5 font-mono text-xs font-medium text-[var(--app-text-primary)]">
                  <div class="flex items-center gap-1.5">
                    <span>{{ formatMonitorModel(m.model) }}</span>
                    <button
                      v-if="m.model && m.model !== 'quota'"
                      type="button"
                      class="inline-flex h-5 w-5 items-center justify-center rounded text-[var(--app-text-muted)] transition-colors hover:bg-[var(--app-surface-subtle)] hover:text-[var(--app-text-primary)]"
                      :title="copiedModel === m.model ? t('monitorCommon.copiedModel') : t('monitorCommon.copyModel')"
                      @click="copyModelId(m.model)"
                    >
                      <Icon
                        :name="copiedModel === m.model ? 'check' : 'copy'"
                        size="xs"
                        :class="copiedModel === m.model ? 'text-emerald-600 dark:text-emerald-400' : ''"
                      />
                    </button>
                  </div>
                </td>
                <td class="px-3 py-2.5">
                  <span
                    class="inline-flex items-center gap-1.5 whitespace-nowrap rounded-full px-2 py-0.5 text-[11px] font-medium"
                    :class="statusBadgeClass(m.latest_status)"
                  >
                    <span
                      class="h-1.5 w-1.5 rounded-full"
                      :class="statusDotClass(m.latest_status)"
                      aria-hidden="true"
                    ></span>
                    {{ statusLabel(m.latest_status) }}
                  </span>
                </td>
                <td
                  class="px-3 py-2.5 text-right font-mono text-xs tabular-nums"
                  :class="latencyToneClass(m.latest_latency_ms, 'dialog')"
                >
                  {{ formatLatency(m.latest_latency_ms) }}
                </td>
                <td
                  class="px-3 py-2.5 text-right font-mono text-xs font-semibold tabular-nums"
                  :style="pctStyle(m.availability_7d)"
                >
                  {{ formatPercent(m.availability_7d) }}
                </td>
                <td
                  class="px-3 py-2.5 text-right font-mono text-xs font-semibold tabular-nums"
                  :style="pctStyle(m.availability_15d)"
                >
                  {{ formatPercent(m.availability_15d) }}
                </td>
                <td
                  class="px-3 py-2.5 text-right font-mono text-xs font-semibold tabular-nums"
                  :style="pctStyle(m.availability_30d)"
                >
                  {{ formatPercent(m.availability_30d) }}
                </td>
                <td
                  class="px-3.5 py-2.5 text-right font-mono text-xs tabular-nums"
                  :class="latencyToneClass(m.avg_latency_7d_ms, 'dialog')"
                >
                  {{ formatLatency(m.avg_latency_7d_ms) }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <template #footer>
      <div class="flex justify-end">
        <button @click="$emit('close')" class="btn btn-secondary">
          {{ t('channelStatus.closeDetail') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import {
  status as fetchChannelMonitorDetail,
  type MonitorStatus,
  type MonitorTimelinePoint,
  type UserMonitorDetail,
  type UserMonitorView,
} from '@/api/channelMonitor'
import { currentStatus } from '@/utils/channelHealth'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import ProviderIcon from '@/components/user/monitor/ProviderIcon.vue'
import {
  useChannelMonitorFormat,
  formatShortDateTime,
  hslForPct,
  latencyToneClass,
} from '@/composables/useChannelMonitorFormat'

const props = defineProps<{
  show: boolean
  monitorId: number | null
  title: string
  monitor?: UserMonitorView | null
  nowMs?: number
}>()

defineEmits<{
  (e: 'close'): void
}>()

const { t } = useI18n()
const appStore = useAppStore()
const {
  statusLabel,
  statusBadgeClass,
  statusDotClass,
  providerLabel,
  providerBadgeClass,
  formatLatency,
  formatPercent,
  formatMonitorModel,
} = useChannelMonitorFormat()

const detail = ref<UserMonitorDetail | null>(null)
const currentModels = computed(() => (detail.value?.models ?? []).map(m => {
  const fresh = props.monitor
  const extra = fresh?.extra_models?.find(e => e.model === m.model)
  const latest = fresh?.primary_model === m.model
    ? { checked_at: fresh.primary_checked_at, status: fresh.primary_status, latency_ms: fresh.primary_latency_ms }
    : extra
  if (latest?.checked_at && (!m.latest_checked_at || Date.parse(latest.checked_at) >= Date.parse(m.latest_checked_at))) {
    return { ...m, latest_status: latest.status, latest_latency_ms: latest.latency_ms }
  }
  const status = currentStatus(m.latest_status, m.latest_checked_at, fresh?.valid_for_seconds, props.nowMs ?? Date.now())
  return { ...m, latest_status: status, latest_latency_ms: status ? m.latest_latency_ms : null }
}))
const loading = ref(false)
const hoveredPointIdx = ref<number | null>(null)
const copiedModel = ref<string | null>(null)
let copyTimer: number | null = null
let requestVersion = 0

// Chart SVG geometry constants
const CHART_W = 640
const CHART_H = 164
const PAD_L = 44
const PAD_R = 12
const PAD_T = 10
const PAD_B = 22
const areaGradientId = `monitor-latency-area-${Math.random().toString(36).slice(2, 8)}`

const metaProvider = computed(() => detail.value?.provider || props.monitor?.provider || '')
const metaGroupName = computed(() => detail.value?.group_name || props.monitor?.group_name || '')

// Timeline points in chronological order (oldest -> newest)
const orderedTimeline = computed<MonitorTimelinePoint[]>(() => {
  const list = props.monitor?.timeline ?? []
  return [...list].slice(0, 60).reverse()
})

function computePercentile(sortedAsc: number[], p: number): number | null {
  if (sortedAsc.length === 0) return null
  const idx = Math.min(
    sortedAsc.length - 1,
    Math.max(0, Math.ceil((p / 100) * sortedAsc.length) - 1),
  )
  return sortedAsc[idx]
}

const dialogSamplesSorted = computed(() =>
  orderedTimeline.value
    .map(pt => pt.latency_ms)
    .filter((v): v is number => v != null && !Number.isNaN(v))
    .sort((a, b) => a - b)
)

const p50DialogMs = computed(() => computePercentile(dialogSamplesSorted.value, 50))
const p95DialogMs = computed(() => computePercentile(dialogSamplesSorted.value, 95))

const avgPingMs = computed<number | null>(() => {
  const vals = orderedTimeline.value
    .map(pt => pt.ping_latency_ms)
    .filter((v): v is number => v != null && !Number.isNaN(v))
  if (vals.length === 0) return null
  return vals.reduce((sum, v) => sum + v, 0) / vals.length
})

const hasPingSeries = computed(() =>
  orderedTimeline.value.some(pt => pt.ping_latency_ms != null && !Number.isNaN(pt.ping_latency_ms))
)

const yMax = computed(() => {
  let maxVal = 0
  for (const pt of orderedTimeline.value) {
    if (pt.latency_ms != null && pt.latency_ms > maxVal) maxVal = pt.latency_ms
    if (pt.ping_latency_ms != null && pt.ping_latency_ms > maxVal) maxVal = pt.ping_latency_ms
  }
  if (maxVal <= 0) return 0
  // Round up cleanly for readable ticks
  const step = maxVal > 2000 ? 500 : maxVal > 500 ? 200 : 100
  return Math.ceil((maxVal * 1.12) / step) * step
})

const hasChartData = computed(() => orderedTimeline.value.length >= 2 && yMax.value > 0)

function toY(val: number): number {
  const plotH = CHART_H - PAD_T - PAD_B
  const ratio = Math.max(0, Math.min(1, val / (yMax.value || 1)))
  return PAD_T + plotH * (1 - ratio)
}

interface ChartPoint {
  x: number
  dialogY: number | null
  pingY: number | null
  status: MonitorStatus
  hitX: number
  hitW: number
}

const chartPoints = computed<ChartPoint[]>(() => {
  const pts = orderedTimeline.value
  const n = pts.length
  if (n === 0) return []
  const plotW = CHART_W - PAD_L - PAD_R
  const stepX = n > 1 ? plotW / (n - 1) : 0
  return pts.map((pt, idx) => {
    const x = n > 1 ? PAD_L + idx * stepX : PAD_L + plotW / 2
    const hitW = n > 1 ? stepX : plotW
    const hitX = n > 1 ? Math.max(PAD_L, x - stepX / 2) : PAD_L
    return {
      x,
      dialogY: pt.latency_ms != null && !Number.isNaN(pt.latency_ms) ? toY(pt.latency_ms) : null,
      pingY: pt.ping_latency_ms != null && !Number.isNaN(pt.ping_latency_ms) ? toY(pt.ping_latency_ms) : null,
      status: pt.status,
      hitX,
      hitW,
    }
  })
})

function buildLineSegments(selector: (pt: ChartPoint) => number | null): { lines: string[]; areas: string[] } {
  const lines: string[] = []
  const areas: string[] = []
  const baselineY = CHART_H - PAD_B
  let current: Array<{ x: number; y: number }> = []

  const flush = () => {
    if (current.length >= 2) {
      const linePath = current
        .map((p, i) => `${i === 0 ? 'M' : 'L'} ${p.x.toFixed(1)} ${p.y.toFixed(1)}`)
        .join(' ')
      lines.push(linePath)
      const first = current[0]
      const last = current[current.length - 1]
      areas.push(`${linePath} L ${last.x.toFixed(1)} ${baselineY.toFixed(1)} L ${first.x.toFixed(1)} ${baselineY.toFixed(1)} Z`)
    }
    current = []
  }

  for (const pt of chartPoints.value) {
    const y = selector(pt)
    if (y === null) {
      flush()
    } else {
      current.push({ x: pt.x, y })
    }
  }
  flush()
  return { lines, areas }
}

const dialogSegments = computed(() => buildLineSegments(pt => pt.dialogY))
const dialogLinePaths = computed(() => dialogSegments.value.lines)
const dialogAreaPaths = computed(() => dialogSegments.value.areas)
const pingLinePaths = computed(() => buildLineSegments(pt => pt.pingY).lines)

const yTicks = computed(() => {
  const max = yMax.value
  const mid = Math.round(max / 2)
  return [
    { value: max, y: toY(max), label: `${max}` },
    { value: mid, y: toY(mid), label: `${mid}` },
    { value: 0, y: toY(0), label: '0' },
  ]
})

const hoveredPoint = computed(() => {
  if (hoveredPointIdx.value === null) return null
  return orderedTimeline.value[hoveredPointIdx.value] ?? null
})

const hoveredCoords = computed(() => {
  if (hoveredPointIdx.value === null) return null
  return chartPoints.value[hoveredPointIdx.value] ?? null
})

function pointMarkerColor(status: MonitorStatus): string {
  switch (status) {
    case 'operational':
      return '#10b981'
    case 'degraded':
      return '#f59e0b'
    case 'failed':
    case 'error':
      return '#f43f5e'
    default:
      return '#94a3b8'
  }
}

function formatMsValue(ms: number | null | undefined): string {
  if (ms == null || Number.isNaN(ms)) return t('monitorCommon.latencyEmpty')
  return `${Math.round(ms)} ms`
}

function pctStyle(pct: number | null | undefined): Record<string, string> {
  const colour = hslForPct(pct)
  return colour ? { color: colour } : { color: 'var(--app-text-muted)' }
}

async function copyModelId(model: string) {
  try {
    await navigator.clipboard?.writeText(model)
  } catch {
    // Ignore clipboard unavailability
  }
  copiedModel.value = model
  if (copyTimer !== null) window.clearTimeout(copyTimer)
  copyTimer = window.setTimeout(() => {
    copiedModel.value = null
    copyTimer = null
  }, 1500)
}

async function load(id: number) {
  const version = ++requestVersion
  detail.value = null
  loading.value = true
  try {
    const result = await fetchChannelMonitorDetail(id)
    if (version === requestVersion) detail.value = result
  } catch (err: unknown) {
    if (version !== requestVersion) return
    appStore.showError(extractApiErrorMessage(err, t('channelStatus.detailLoadError')))
  } finally {
    if (version === requestVersion) loading.value = false
  }
}

watch(
  () => [props.show, props.monitorId] as const,
  ([show, id], _, onCleanup) => {
    onCleanup(() => { requestVersion++ })
    hoveredPointIdx.value = null
    if (!show) {
      detail.value = null
      return
    }
    if (id != null) void load(id)
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  if (copyTimer !== null) window.clearTimeout(copyTimer)
})
</script>
