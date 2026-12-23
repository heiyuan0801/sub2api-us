<template>
  <div
    :class="isStrip ? 'relative w-full' : 'relative mt-4 border-t border-[var(--app-border-subtle)] pt-3'"
    @mouseleave="hoveredIdx = null"
  >
    <div
      v-if="resolvedShowHeader"
      class="mb-2 flex justify-between text-[10px] font-semibold uppercase tracking-widest text-[var(--app-text-muted)]"
    >
      <span>{{ t('monitorCommon.history60pts', { n: length }) }}</span>
      <span class="tabular-nums">{{ t('monitorCommon.nextUpdateIn', { n: countdownSeconds }) }}</span>
    </div>

    <div
      v-if="maintenance"
      class="flex h-6 w-full items-center justify-center rounded border border-dashed border-[var(--app-border-strong)] text-[10px] uppercase tracking-widest text-[var(--app-text-muted)]"
    >
      {{ t('monitorCommon.maintenancePaused') }}
    </div>

    <div
      v-else
      class="relative flex w-full"
      :class="isStrip ? 'h-[22px] items-stretch gap-[2px] sm:gap-[3px]' : 'h-6 items-end gap-[2px]'"
      data-testid="monitor-timeline-bars"
    >
      <!-- Floating instant tooltip for hovered/focused bar -->
      <div
        v-if="activeBar"
        role="tooltip"
        data-testid="monitor-timeline-tooltip"
        class="pointer-events-none absolute bottom-full z-40 mb-2 w-max min-w-[176px] max-w-[240px] rounded-xl border border-[var(--app-border-strong)] bg-[var(--app-surface-card)] px-3 py-2 text-xs shadow-lg"
        :class="tooltipAlignClass"
        :style="tooltipInlineStyle"
      >
        <template v-if="activeBar.point">
          <div class="flex items-center justify-between gap-3">
            <span class="inline-flex items-center gap-1.5 font-semibold text-[var(--app-text-primary)]">
              <span
                class="h-2 w-2 shrink-0 rounded-full"
                :class="statusDotClass(activeBar.point.status)"
                aria-hidden="true"
              ></span>
              {{ statusLabel(activeBar.point.status) }}
            </span>
            <span class="font-mono text-[11px] tabular-nums text-[var(--app-text-muted)]">
              {{ formatShortDateTime(activeBar.point.checked_at) }}
            </span>
          </div>
          <div class="mt-1.5 flex items-center gap-3 font-mono text-[11px] tabular-nums">
            <span class="text-[var(--app-text-muted)]">
              {{ t('monitorCommon.dialogLatencyShort') }}
              <strong
                class="ml-1 font-semibold"
                :class="latencyToneClass(activeBar.point.latency_ms, 'dialog')"
              >
                {{ formatLatencyWithUnit(activeBar.point.latency_ms) }}
              </strong>
            </span>
            <span
              v-if="activeBar.point.ping_latency_ms != null"
              class="text-[var(--app-text-muted)]"
            >
              {{ t('monitorCommon.pingShort') }}
              <strong
                class="ml-1 font-semibold"
                :class="latencyToneClass(activeBar.point.ping_latency_ms, 'ping')"
              >
                {{ formatLatencyWithUnit(activeBar.point.ping_latency_ms) }}
              </strong>
            </span>
          </div>
          <div class="mt-1 text-[10px] text-[var(--app-text-muted)]">
            {{ formatRelativeTime(activeBar.point.checked_at) }}
          </div>
        </template>
        <template v-else>
          <div class="flex items-center gap-1.5 text-[var(--app-text-muted)]">
            <span class="h-2 w-2 shrink-0 rounded-full bg-slate-300 dark:bg-dark-500" aria-hidden="true"></span>
            <span>{{ t('monitorCommon.noRecord') }}</span>
          </div>
        </template>
      </div>

      <div
        v-for="(bar, idx) in displayBars"
        :key="idx"
        tabindex="0"
        class="min-w-0 flex-1 transition-all duration-150 focus-visible:outline-none"
        :class="[
          bar.colorClass,
          isStrip ? 'rounded-[3px]' : 'rounded-sm',
          hoveredIdx === idx
            ? 'scale-y-110 brightness-105 ring-1 ring-black/15 dark:ring-white/30'
            : 'opacity-95 hover:opacity-100',
        ]"
        :style="isStrip ? undefined : { height: bar.heightPct + '%' }"
        :aria-label="bar.ariaLabel"
        @mouseenter="hoveredIdx = idx"
        @focus="hoveredIdx = idx"
        @blur="hoveredIdx = null"
      ></div>
    </div>

    <div
      v-if="resolvedShowAxis"
      class="mt-1.5 flex justify-between text-[9px] uppercase tracking-widest text-[var(--app-text-muted)]"
    >
      <span>{{ t('monitorCommon.past') }}</span>
      <span>{{ t('monitorCommon.now') }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { MonitorTimelinePoint } from '@/api/channelMonitor'
import {
  useChannelMonitorFormat,
  formatShortDateTime,
  latencyToneClass,
} from '@/composables/useChannelMonitorFormat'

const props = withDefaults(defineProps<{
  buckets?: MonitorTimelinePoint[]
  countdownSeconds?: number
  length?: number
  maintenance?: boolean
  variant?: 'bar' | 'strip'
  showHeader?: boolean
  showAxis?: boolean
}>(), {
  buckets: () => [],
  countdownSeconds: 0,
  length: 60,
  maintenance: false,
  variant: 'bar',
  showHeader: undefined,
  showAxis: undefined,
})

const { t } = useI18n()
const { statusLabel, statusDotClass, formatLatency, formatRelativeTime } = useChannelMonitorFormat()

const hoveredIdx = ref<number | null>(null)

const isStrip = computed(() => props.variant === 'strip')
const resolvedShowHeader = computed(() =>
  props.showHeader !== undefined ? props.showHeader : !isStrip.value
)
const resolvedShowAxis = computed(() =>
  props.showAxis !== undefined ? props.showAxis : !isStrip.value
)

interface Bar {
  colorClass: string
  heightPct: number
  ariaLabel: string
  point: MonitorTimelinePoint | null
}

// 4 级高度 + 颜色双重编码（卡片视图）：长绿(正常) > 中黄(降级) > 短红(失败/错误) > 很短灰(无记录)。
const STATUS_HEIGHT: Record<string, number> = {
  operational: 100,
  degraded: 72,
  failed: 46,
  error: 46,
  empty: 24,
}

const STATUS_COLOR_STRIP: Record<string, string> = {
  operational: 'bg-emerald-500 dark:bg-emerald-500/90',
  degraded: 'bg-amber-400 dark:bg-amber-400/90',
  failed: 'bg-rose-500 dark:bg-rose-500/90',
  error: 'bg-rose-500 dark:bg-rose-500/90',
  empty: 'bg-slate-200/85 dark:bg-dark-700/75',
}

const STATUS_COLOR_BAR: Record<string, string> = {
  operational: 'bg-emerald-500 dark:bg-emerald-500/90',
  degraded: 'bg-amber-500 dark:bg-amber-400/90',
  failed: 'bg-rose-500 dark:bg-rose-500/90',
  error: 'bg-rose-500 dark:bg-rose-500/90',
  empty: 'bg-slate-200 dark:bg-dark-600',
}

function formatLatencyWithUnit(ms: number | null | undefined): string {
  if (ms == null || Number.isNaN(ms)) return t('monitorCommon.latencyEmpty')
  return `${Math.round(ms)} ms`
}

const displayBars = computed<Bar[]>(() => {
  // Real points come newest-first; convert to oldest-first so the rightmost
  // bar represents "now". Pad the left with empty placeholders to keep bar count stable.
  const real = [...(props.buckets ?? [])]
    .slice(0, props.length)
    .reverse()

  const palette = isStrip.value ? STATUS_COLOR_STRIP : STATUS_COLOR_BAR
  const padCount = Math.max(0, props.length - real.length)
  const bars: Bar[] = []

  for (let i = 0; i < padCount; i += 1) {
    bars.push({
      colorClass: palette.empty,
      heightPct: STATUS_HEIGHT.empty,
      ariaLabel: t('monitorCommon.noRecord'),
      point: null,
    })
  }

  for (const point of real) {
    const status = point.status as keyof typeof STATUS_HEIGHT
    const colorClass = palette[status] ?? palette.empty
    const heightPct = STATUS_HEIGHT[status] ?? STATUS_HEIGHT.empty
    const latency = formatLatency(point.latency_ms)
    const timeText = formatShortDateTime(point.checked_at)
    const label = statusLabel(point.status)
    bars.push({
      colorClass,
      heightPct,
      ariaLabel: `${timeText} · ${label} · ${latency}ms`,
      point,
    })
  }

  return bars
})

const activeBar = computed<Bar | null>(() => {
  if (hoveredIdx.value === null) return null
  return displayBars.value[hoveredIdx.value] ?? null
})

const tooltipAlignClass = computed(() => {
  if (hoveredIdx.value === null) return ''
  const total = displayBars.value.length || 1
  if (hoveredIdx.value < Math.min(10, Math.floor(total * 0.2))) return 'left-0'
  if (hoveredIdx.value >= total - Math.min(10, Math.floor(total * 0.2))) return 'right-0'
  return '-translate-x-1/2'
})

const tooltipInlineStyle = computed<Record<string, string> | undefined>(() => {
  if (hoveredIdx.value === null) return undefined
  const total = displayBars.value.length || 1
  const edge = Math.min(10, Math.floor(total * 0.2))
  if (hoveredIdx.value < edge || hoveredIdx.value >= total - edge) return undefined
  const pct = ((hoveredIdx.value + 0.5) / total) * 100
  return { left: `${pct.toFixed(2)}%` }
})
</script>
