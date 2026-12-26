<template>
  <!-- ── Row Layout (Uptime Table Row, matching reference screenshot) ── -->
  <div
    v-if="layout === 'row'"
    role="button"
    tabindex="0"
    data-testid="monitor-row"
    class="group relative cursor-pointer border-b border-[var(--app-border-subtle)]/75 bg-[var(--app-surface-card)] px-4 py-3 transition-colors last:border-b-0 hover:bg-[var(--app-surface-subtle)]/55 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-[rgb(var(--primary-5))] sm:px-5"
    @click="emit('click')"
    @keydown.enter.self="emit('click')"
    @keydown.space.self.prevent="emit('click')"
  >
    <div
      class="grid grid-cols-1 gap-2.5 lg:grid-cols-[minmax(132px,0.95fr)_minmax(196px,1.42fr)_88px_minmax(260px,2.85fr)_102px_88px] lg:items-center lg:gap-3.5"
    >
      <!-- Col 1: Channel / Group name (+ mobile status badge) -->
      <div class="flex min-w-0 items-center justify-between gap-2 lg:block">
        <div class="min-w-0">
          <div
            class="truncate text-[13.5px] font-semibold leading-snug text-[var(--app-text-primary)] transition-colors group-hover:text-[rgb(var(--primary-6))]"
          >
            {{ item.name }}
          </div>
          <div
            v-if="item.group_name && item.group_name !== item.name"
            class="mt-0.5 truncate text-[11px] text-[var(--app-text-muted)]"
          >
            {{ item.group_name }}
          </div>
        </div>

        <!-- Mobile-only inline status pill -->
        <span
          class="inline-flex shrink-0 items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium lg:hidden"
          :class="statusBadgeClass(badgeStatus)"
        >
          <span
            class="h-1.5 w-1.5 shrink-0 rounded-full"
            :class="statusDotClass(badgeStatus)"
            aria-hidden="true"
          ></span>
          {{ t('channelStatus.shortStatus.' + health) }}
        </span>
      </div>

      <!-- Col 2: Test Model + Copy + Extra models badge -->
      <div class="flex min-w-0 flex-wrap items-center gap-1">
        <span
          class="truncate font-mono text-[12.5px] text-[var(--app-text-secondary)]"
          :title="formatMonitorModel(item.primary_model)"
        >
          {{ formatMonitorModel(item.primary_model) }}
        </span>
        <button
          v-if="canCopyModel"
          type="button"
          data-testid="copy-model-btn"
          class="inline-flex h-4 w-4 shrink-0 items-center justify-center rounded text-[var(--app-text-muted)] transition-all hover:bg-[var(--app-surface-subtle)] hover:text-[var(--app-text-primary)] focus-visible:opacity-100"
          :class="copied ? 'opacity-100 text-emerald-600 dark:text-emerald-400' : 'opacity-0 group-hover:opacity-100'"
          :title="copied ? t('monitorCommon.copiedModel') : t('monitorCommon.copyModel')"
          :aria-label="copied ? t('monitorCommon.copiedModel') : t('monitorCommon.copyModel')"
          @click.stop="copyModel"
        >
          <Icon :name="copied ? 'check' : 'copy'" size="xs" />
        </button>
        <span
          v-if="extraModelsTotal > 0"
          class="inline-flex shrink-0 items-center gap-1 rounded-full px-1.5 py-0.5 text-[10px] font-medium tabular-nums"
          :class="extraModelsIssueCount > 0
            ? 'bg-amber-50 text-amber-700 ring-1 ring-inset ring-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:ring-amber-500/30'
            : 'bg-[var(--app-surface-subtle)] text-[var(--app-text-muted)]'"
          :title="extraModelsTooltip"
        >
          <span
            v-if="extraModelsIssueCount > 0"
            class="h-1.5 w-1.5 rounded-full bg-amber-500"
            aria-hidden="true"
          ></span>
          +{{ extraModelsTotal }}
        </span>
        <span v-if="extraModelsIssueCount" class="basis-full truncate font-mono text-[11px] text-amber-600" :title="affectedModels">
          {{ affectedModels }}
        </span>
      </div>

      <!-- Col 3: Latest status pill (desktop) -->
      <div class="hidden items-center lg:flex">
        <span
          class="inline-flex items-center gap-1.5 whitespace-nowrap rounded-full px-2.5 py-0.5 text-xs font-medium"
          :class="statusBadgeClass(badgeStatus)"
        >
          <span
            class="h-1.5 w-1.5 shrink-0 rounded-full"
            :class="statusDotClass(badgeStatus)"
            aria-hidden="true"
          ></span>
          {{ t('channelStatus.shortStatus.' + health) }}
        </span>
      </div>

      <!-- Col 4: 60-Bar Heartbeat Strip -->
      <div class="min-w-0">
        <MonitorTimeline
          variant="strip"
          :buckets="item.timeline"
          :countdown-seconds="countdownSeconds"
          :show-header="false"
          :show-axis="false"
        />
      </div>

      <!-- Col 5: Availability % + Dialog Latency -->
      <div class="flex items-center justify-between gap-2 lg:block lg:text-right">
        <div class="flex items-baseline gap-2 lg:block">
          <div
            class="text-[13px] font-semibold tabular-nums leading-tight"
            :style="availabilityStyle"
          >
            {{ availabilityDisplay }}
          </div>
          <div
            class="font-mono text-[11px] tabular-nums leading-tight lg:mt-0.5"
            :class="latencyToneClass(item.primary_latency_ms, 'dialog')"
          >
            {{ primaryLatencyText }}
          </div>
        </div>
        <!-- Mobile-only timestamp -->
        <span
          class="font-mono text-[11px] tabular-nums text-[var(--app-text-muted)] lg:hidden"
          :title="formatRelativeTime(latestCheckedAt)"
        >
          {{ formatShortDateTime(latestCheckedAt) }}
        </span>
      </div>

      <!-- Col 6: Last Checked Timestamp (desktop) -->
      <div
        class="hidden whitespace-nowrap text-right font-mono text-xs tabular-nums text-[var(--app-text-muted)] lg:block"
        :title="formatRelativeTime(latestCheckedAt)"
      >
        {{ formatShortDateTime(latestCheckedAt) }}
      </div>
    </div>

    <!-- Optional quota snapshot strip in row layout -->
    <div
      v-if="quotaVisible"
      class="mt-2.5 border-t border-dashed border-[var(--app-border-subtle)] pt-2.5"
    >
      <MonitorQuotaView :snapshot="item.latest_quota" />
    </div>
  </div>

  <!-- ── Card Layout (Upgraded Card View) ── -->
  <article
    v-else
    role="button"
    tabindex="0"
    data-testid="monitor-card"
    class="group relative flex min-h-[268px] w-full cursor-pointer flex-col rounded-2xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] p-4 text-left shadow-sm transition-all duration-200 hover:-translate-y-0.5 hover:border-[var(--app-border-strong)] hover:shadow-md focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[rgb(var(--primary-5))] sm:p-5"
    @click="emit('click')"
    @keydown.enter.self="emit('click')"
    @keydown.space.self.prevent="emit('click')"
  >
    <!-- Top status accent line -->
    <span
      class="pointer-events-none absolute inset-x-4 top-0 h-[3px] rounded-b-full"
      :class="statusDotClass(badgeStatus)"
      aria-hidden="true"
    ></span>

    <!-- Header: icon + name/model + status chip -->
    <div class="flex items-start gap-3 pt-0.5">
      <span
        class="grid h-9 w-9 shrink-0 place-items-center rounded-xl ring-1 ring-black/5 dark:ring-white/10"
        :class="[providerGradient(item.provider), providerTintClass]"
      >
        <ProviderIcon :provider="item.provider" :size="20" />
      </span>
      <div class="min-w-0 flex-1">
        <div class="truncate text-sm font-semibold text-[var(--app-text-primary)] transition-colors group-hover:text-[rgb(var(--primary-6))] sm:text-base">
          {{ item.name }}
        </div>
        <div class="mt-1 flex flex-wrap items-center gap-1.5">
          <span
            class="inline-flex shrink-0 items-center rounded px-1.5 py-0.5 text-[10px] font-medium"
            :class="providerBadgeClass(item.provider)"
          >
            {{ providerLabel(item.provider) }}
          </span>
          <span
            v-if="item.group_name"
            class="inline-flex max-w-[130px] shrink-0 items-center truncate rounded bg-[var(--app-surface-subtle)] px-1.5 py-0.5 text-[10px] font-medium text-[var(--app-text-secondary)]"
          >
            {{ item.group_name }}
          </span>
        </div>
      </div>
      <span
        class="inline-flex shrink-0 items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-semibold"
        :class="statusBadgeClass(badgeStatus)"
      >
        <span
          class="h-1.5 w-1.5 shrink-0 rounded-full"
          :class="statusDotClass(badgeStatus)"
          aria-hidden="true"
        ></span>
        {{ t('channelStatus.shortStatus.' + health) }}
      </span>
    </div>

    <!-- Primary Model Bar (never squeezed by badges) -->
    <div class="mt-2.5 flex min-w-0 items-center gap-1.5 rounded-lg border border-[var(--app-border-subtle)]/80 bg-[var(--app-surface-subtle)]/55 px-2.5 py-1.5">
      <!-- 纯配额模式主模型是占位符 "quota"，展示层替换为本地化「配额」标签 -->
      <span
        class="min-w-0 flex-1 truncate font-mono text-xs font-medium text-[var(--app-text-secondary)]"
        :title="formatMonitorModel(item.primary_model)"
      >
        {{ formatMonitorModel(item.primary_model) }}
      </span>
      <button
        v-if="canCopyModel"
        type="button"
        data-testid="copy-model-btn"
        class="inline-flex h-5 w-5 shrink-0 items-center justify-center rounded text-[var(--app-text-muted)] transition-colors hover:bg-[var(--app-surface-card)] hover:text-[var(--app-text-primary)]"
        :class="copied ? 'text-emerald-600 dark:text-emerald-400' : 'opacity-70 hover:opacity-100'"
        :title="copied ? t('monitorCommon.copiedModel') : t('monitorCommon.copyModel')"
        :aria-label="copied ? t('monitorCommon.copiedModel') : t('monitorCommon.copyModel')"
        @click.stop="copyModel"
      >
        <Icon :name="copied ? 'check' : 'copy'" size="xs" />
      </button>
    </div>

    <!-- Metrics with semantic latency coloring -->
    <MonitorMetricPair
      primary-icon="bolt"
      :primary-label="t('monitorCommon.dialogLatency')"
      :primary-value="formatLatency(item.primary_latency_ms)"
      primary-unit="ms"
      :primary-tone-class="latencyToneClass(item.primary_latency_ms, 'dialog')"
      secondary-icon="globe"
      :secondary-label="t('monitorCommon.endpointPing')"
      :secondary-value="formatLatency(item.primary_ping_latency_ms)"
      secondary-unit="ms"
      :secondary-tone-class="latencyToneClass(item.primary_ping_latency_ms, 'ping')"
    />

    <!-- 配额模式：最新用量/余额快照（服务端已按系统开关剥离，此处 flag 为纵深防御） -->
    <MonitorQuotaView v-if="quotaVisible" :snapshot="item.latest_quota" class="mt-2.5" />

    <!-- Divider -->
    <div class="mt-4 border-t border-[var(--app-border-subtle)]"></div>

    <!-- Availability row -->
    <MonitorAvailabilityRow
      :window-label="availabilityLabel"
      :value="availabilityValue"
      :samples-label="extraModelsCountLabel"
    />

    <!-- Compact extra model status pills (prioritize unhealthy models) -->
    <div
      v-if="visibleExtraModels.length > 0"
      class="mt-2 flex flex-wrap items-center gap-1.5"
    >
      <span
        v-for="extra in visibleExtraModels"
        :key="extra.model"
        class="inline-flex max-w-full items-center gap-1 rounded-md border border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)]/70 px-1.5 py-0.5 font-mono text-[10px] text-[var(--app-text-secondary)]"
      >
        <span
          class="h-1.5 w-1.5 shrink-0 rounded-full"
          :class="statusDotClass(extra.status)"
          aria-hidden="true"
        ></span>
        <span class="max-w-[120px] truncate">{{ extra.model }}</span>
      </span>
      <span
        v-if="extraModelsOverflow > 0"
        class="rounded-md bg-[var(--app-surface-subtle)] px-1.5 py-0.5 text-[10px] font-medium text-[var(--app-text-muted)]"
      >
        +{{ extraModelsOverflow }}
      </span>
    </div>

    <!-- Timeline -->
    <div class="mt-auto">
      <MonitorTimeline
        variant="bar"
        :buckets="item.timeline"
        :countdown-seconds="countdownSeconds"
      />
    </div>
  </article>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { UserMonitorView } from '@/api/channelMonitor'
import {
  useChannelMonitorFormat,
  providerGradient,
  providerIconTintClass,
  hslForPct,
  latencyToneClass,
  formatShortDateTime,
} from '@/composables/useChannelMonitorFormat'
import { isChannelMonitorQuotaVisible } from '@/utils/featureFlags'
import { channelHealth, probeHealth } from '@/utils/channelHealth'
import Icon from '@/components/icons/Icon.vue'
import ProviderIcon from './ProviderIcon.vue'
import MonitorMetricPair from './MonitorMetricPair.vue'
import MonitorAvailabilityRow from './MonitorAvailabilityRow.vue'
import MonitorTimeline from './MonitorTimeline.vue'
import MonitorQuotaView from '@/components/common/MonitorQuotaView.vue'

const props = withDefaults(defineProps<{
  item: UserMonitorView
  window: '7d' | '15d' | '30d'
  availabilityValue: number | null
  countdownSeconds: number
  layout?: 'row' | 'card'
}>(), {
  layout: 'card',
})

const emit = defineEmits<{
  (e: 'click'): void
}>()

const { t } = useI18n()
const {
  statusBadgeClass,
  statusDotClass,
  providerLabel,
  providerBadgeClass,
  formatLatency,
  formatMonitorModel,
  formatRelativeTime,
} = useChannelMonitorFormat()

const health = computed(() => channelHealth(props.item))
const badgeStatus = computed(() => {
  const state = health.value
  if (state === 'unavailable') return 'failed'
  if (state === 'unknown') return ''
  return state
})
const copied = ref(false)
let copyTimer: number | null = null

const canCopyModel = computed(() =>
  Boolean(props.item.primary_model) && props.item.primary_model !== 'quota'
)

async function copyModel() {
  if (!canCopyModel.value) return
  try {
    await navigator.clipboard?.writeText(props.item.primary_model)
  } catch {
    // Clipboard API may be unavailable in restricted contexts; ignore gracefully.
  }
  copied.value = true
  if (copyTimer !== null) window.clearTimeout(copyTimer)
  copyTimer = window.setTimeout(() => {
    copied.value = false
    copyTimer = null
  }, 1500)
}

onBeforeUnmount(() => {
  if (copyTimer !== null) window.clearTimeout(copyTimer)
})

const providerTintClass = computed(() => providerIconTintClass(props.item.provider))

const quotaVisible = computed(
  () => isChannelMonitorQuotaVisible() && !!props.item.latest_quota
)

const latestCheckedAt = computed(() => props.item.timeline?.[0]?.checked_at ?? null)

const availabilityDisplay = computed(() => {
  if (props.availabilityValue === null || Number.isNaN(props.availabilityValue)) {
    return t('monitorCommon.latencyEmpty')
  }
  return `${props.availabilityValue.toFixed(2)}%`
})

const availabilityStyle = computed(() => {
  const colour = hslForPct(props.availabilityValue)
  return colour ? { color: colour } : { color: 'var(--app-text-muted)' }
})

const primaryLatencyText = computed(() => {
  if (props.item.primary_latency_ms == null || Number.isNaN(props.item.primary_latency_ms)) {
    return t('monitorCommon.latencyEmpty')
  }
  return `${Math.round(props.item.primary_latency_ms)} ms`
})

const availabilityLabel = computed(() => {
  const win = t(`channelStatus.windowTab.${props.window}`)
  return `${t('monitorCommon.availabilityPrefix')} · ${win}`
})

const extraModelsTotal = computed(() => props.item.extra_models?.length ?? 0)

const extraIssues = computed(() =>
  (props.item.extra_models ?? []).filter(m => m.status && m.status !== 'operational')
)
const extraModelsIssueCount = computed(() => extraIssues.value.length)
const affectedModels = computed(() => extraIssues.value.map(m => m.model).join(', '))

const extraModelsCountLabel = computed(() => {
  if (extraModelsTotal.value === 0) return undefined
  return t('monitorCommon.extraModelsCount', { n: extraModelsTotal.value })
})

const extraModelsTooltip = computed(() => {
  if (extraModelsIssueCount.value > 0) {
    return t('monitorCommon.extraModelIssues', { n: extraModelsIssueCount.value })
  }
  return t('monitorCommon.extraModelsCount', { n: extraModelsTotal.value })
})

const sortedExtraModels = computed(() => {
  const list = [...(props.item.extra_models ?? [])]
  return list.sort((a, b) => {
    const rank = { unavailable: 0, degraded: 1, unknown: 2, operational: 3 }
    return rank[probeHealth(a.status)] - rank[probeHealth(b.status)]
  })
})

const visibleExtraModels = computed(() => sortedExtraModels.value.slice(0, 3))
const extraModelsOverflow = computed(() =>
  Math.max(0, sortedExtraModels.value.length - visibleExtraModels.value.length)
)
</script>
