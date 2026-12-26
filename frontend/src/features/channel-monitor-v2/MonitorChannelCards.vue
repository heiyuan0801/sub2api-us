<template>
  <div class="channel-cards" :aria-label="t('channelMonitorV2.cards.aria')" :aria-busy="loading">
    <div v-if="!rows.length" class="monitor-empty-shell">
      <EmptyState
        :title="emptyDescription ? t('channelMonitorV2.matrix.emptyTitle') : t('channelMonitorV2.channels.emptyNoTrafficTitle')"
        :description="emptyDescription || t('channelMonitorV2.channels.emptyNoTrafficDesc')"
      />
    </div>

    <div
      v-else
      class="provider-sections-grid"
      :class="{ 'provider-sections-three': singleEntrySectionCount >= 3 }"
    >
      <section
        v-for="section in sections"
        :key="section.platform"
        class="provider-section"
        :class="section.entries.length > 1 ? 'provider-section-wide' : 'provider-section-single'"
      >
        <div class="provider-heading-row">
          <h2 class="provider-heading">
            <span class="provider-heading-icon">
              <ProviderIcon :provider="section.platform" :size="16" />
            </span>
            {{ providerLabel(section.platform) }}
            <span class="provider-count">{{ section.entries.length }}</span>
          </h2>
        </div>
        <div class="channel-grid" :class="{ 'channel-grid-single': section.entries.length === 1 }">
        <article
          v-for="entry in section.entries"
          :key="entry.key"
          class="channel-card"
          :class="`card-accent-${cardStatusState(entry)}`"
        >
          <header class="channel-heading">
            <span class="provider-icon" :class="providerBadgeClass(section.platform)">
              <ProviderIcon :provider="section.platform" :size="20" />
            </span>
            <div class="channel-name">
              <div class="channel-title-line">
                <h3>
                  <button
                    type="button"
                    :aria-label="t('channelMonitorV2.availability.inspect', { group: groupName(entry.row) })"
                    @click="emit('inspect', { row: entry.row })"
                  >
                    {{ groupName(entry.row) }}
                  </button>
                </h3>
                <span class="channel-state-pill" :class="`pill-${cardStatusState(entry)}`">
                  <i class="state-dot" aria-hidden="true" />
                  {{ cardStatusLabel(entry) }}
                </span>
              </div>
              <div v-if="!stale && entry.row.affected_models?.length" class="break-words text-xs text-amber-600">
                {{ t('channelMonitorV2.affectedModels', { models: entry.row.affected_models.join(', ') }) }}
              </div>
              <div v-if="!stale && entry.row.unrated_model_errors?.length" class="break-words text-xs text-amber-600">
                {{ t('channelMonitorV2.unratedErrors', { models: entry.row.unrated_model_errors.join(', ') }) }}
              </div>
              <div class="channel-tags">
                <span :class="providerBadgeClass(section.platform)">{{ providerLabel(section.platform) }}</span>
                <span v-if="entry.rate != null" class="rate-tag">{{ t('channelMonitorV2.channels.userRate', { value: formatRate(entry.rate) }) }}</span>
              </div>
            </div>
            <div class="channel-actions">
              <button
                v-if="entry.row.group_id"
                type="button"
                :title="t('channelMonitorV2.availability.filterGroup')"
                :aria-label="t('channelMonitorV2.availability.filterGroup')"
                @click="emit('select-group', entry.row)"
              >
                <Icon name="filter" size="xs" />
              </button>
              <button
                type="button"
                :aria-pressed="favoriteKeys.includes(entry.key)"
                :aria-label="t(favoriteKeys.includes(entry.key) ? 'channelMonitorV2.availability.unfavorite' : 'channelMonitorV2.availability.favorite')"
                @click="emit('toggle-favorite', entry.row)"
              >
                {{ favoriteKeys.includes(entry.key) ? '★' : '☆' }}
              </button>
            </div>
          </header>

          <dl class="channel-metrics">
            <div>
              <dt>{{ t('channelMonitorV2.availability.cacheRate') }}</dt>
              <dd>{{ cacheRate(entry.row.metrics, entry.hasData) }}</dd>
            </div>
            <div>
              <dt>{{ t('channelMonitorV2.cards.availability') }}</dt>
              <dd :class="stale || !entry.hasData ? 'tone-unknown' : `tone-${entry.row.health.success_rate ?? entry.row.health.error_rate}`">{{ availability(entry.row.metrics, entry.hasData) }}</dd>
            </div>
            <div :title="[t('channelMonitorV2.metrics.ttftHint'), latencyDetail(entry.row.metrics.ttft)].join(' ')">
              <dt>{{ t('channelMonitorV2.availability.ttft') }}</dt>
              <dd>{{ firstToken(entry.row.metrics, entry.hasData) }}</dd>
            </div>
          </dl>

          <div class="timeline">
            <div class="timeline-heading">
              <span>{{ t('channelMonitorV2.cards.intervals', { count: entry.slots.length }) }}</span>
              <span v-if="stale" class="timeline-stale-tag">{{ t('channelMonitorV2.availability.staleStatus') }}</span>
              <span v-else-if="refreshSeconds > 0">{{ t('channelMonitorV2.channels.refreshIn', { seconds: refreshSeconds }) }}</span>
            </div>
            <div
              v-if="entry.slots.length"
              class="timeline-track"
              :style="{ gridTemplateColumns: `repeat(${entry.slots.length}, minmax(0, 1fr))` }"
              role="slider"
              tabindex="0"
              :aria-label="t('channelMonitorV2.channels.timeline', { group: groupName(entry.row) })"
              :aria-describedby="`${componentId}-timeline-help`"
              :aria-valuemin="1"
              :aria-valuemax="entry.slots.length"
              :aria-valuenow="selectedIndex(entry) + 1"
              :aria-valuetext="entry.slots[selectedIndex(entry)]?.tooltip"
              @focus="activate(entry)"
              @blur="activeTimeline = null"
              @mouseleave="leaveTimeline"
              @keydown="navigateTimeline($event, entry)"
            >
              <span
                v-for="(slot, index) in entry.slots"
                :key="slot.start"
                class="timeline-bucket"
                :class="[`health-${slot.state}`, { 'bucket-selected': activeTimeline === entry.key && selectedIndex(entry) === index }]"
                aria-hidden="true"
                @mouseenter="activate(entry, index)"
                @click="inspectSlot(entry, slot)"
              ></span>
              <span v-if="activeTimeline === entry.key" class="bucket-tooltip" role="tooltip">{{ entry.slots[selectedIndex(entry)]?.tooltip }}</span>
            </div>
            <div class="timeline-axis"><span>{{ t('channelMonitorV2.cards.past') }}</span><span>{{ t('channelMonitorV2.cards.now') }}</span></div>
          </div>

          <details class="channel-history" :open="entry.history.length > 0 && entry.history.length <= 6">
            <summary>{{ t('channelMonitorV2.channels.history', { count: entry.history.length }) }}</summary>
            <div v-if="entry.history.length" class="history-list">
              <button
                v-for="slot in entry.history"
                :key="slot.start"
                type="button"
                :title="slot.tooltip"
                :aria-label="slot.tooltip"
                @click="inspectSlot(entry, slot)"
              >
                <span class="history-dot" :class="`health-${slot.state}`" aria-hidden="true"></span>
                <time :datetime="new Date(slot.start).toISOString()">{{ formatTime(slot.start) }}</time>
              </button>
            </div>
            <p v-else class="history-empty">{{ t('channelMonitorV2.channels.historyEmpty') }}</p>
          </details>
        </article>
        </div>
      </section>
    </div>
    <p :id="`${componentId}-timeline-help`" class="sr-only">{{ t('channelMonitorV2.availability.timelineHelp') }}</p>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import type { HealthState, LatencyMetric, MonitorCoverage, MonitorMatrixBucket, MonitorMatrixRow, MonitorMetric } from '@/api/channelMonitorV2'
import EmptyState from '@/components/common/EmptyState.vue'
import Icon from '@/components/icons/Icon.vue'
import ProviderIcon from '@/components/user/monitor/ProviderIcon.vue'
import { useChannelMonitorFormat } from '@/composables/useChannelMonitorFormat'
import { formatLatencyPrivacy, formatMonitorMs, formatMonitorPercent, formatMonitorThroughput, formatMonitorTokensPerSecond, ttftDisplayState } from './monitorFormat'
import { monitorRowKey } from './monitorPreferences'

const props = withDefaults(defineProps<{
  rows: MonitorMatrixRow[]
  coverage: MonitorCoverage
  healthMode: 'overall' | 'success' | 'ttft' | 'cache'
  showThroughput?: boolean
  loading?: boolean
  emptyDescription?: string
  favoriteKeys?: string[]
  stale?: boolean
  groupRates?: Record<number, number>
  refreshSeconds?: number
}>(), { showThroughput: true, favoriteKeys: () => [], groupRates: () => ({}), refreshSeconds: 0 })
const emit = defineEmits<{
  'select-group': [row: MonitorMatrixRow]
  'toggle-favorite': [row: MonitorMatrixRow]
  inspect: [selection: { row: MonitorMatrixRow; bucketStart?: string; bucketEnd?: string }]
}>()
const { t, locale } = useI18n()
const { providerLabel, providerBadgeClass } = useChannelMonitorFormat()
const componentId = useId()
const activeTimeline = ref<string | null>(null)
const activeIndex = ref(0)

interface TimelineSlot { start: number; end: number; hasData: boolean; state: HealthState; tooltip: string }
interface CardEntry { key: string; row: MonitorMatrixRow; rate?: number; hasData: boolean; slots: TimelineSlot[]; history: TimelineSlot[] }

const bucketStep = computed(() => Math.max(60, Number(props.coverage.bucket_seconds) || 60) * 1000)
const rangeStart = computed(() => Date.parse(props.coverage.requested_start))
const rangeEnd = computed(() => Date.parse(props.coverage.requested_end || props.coverage.data_through))
const bucketStarts = computed(() => {
  const start = rangeStart.value
  const end = rangeEnd.value
  if (!Number.isFinite(start) || !Number.isFinite(end) || end <= start) return []
  const step = bucketStep.value
  const last = (Math.ceil(end / step) - 1) * step
  const first = Math.max(Math.floor(start / step) * step, last - 29 * step)
  return Array.from({ length: Math.round((last - first) / step) + 1 }, (_, index) => first + index * step)
})

const sections = computed(() => {
  const byPlatform = new Map<string, CardEntry[]>()
  for (const row of props.rows) {
    const buckets = new Map(row.buckets.map(bucket => [Date.parse(bucket.bucket_start), bucket]))
    const slots = bucketStarts.value.map(start => buildSlot(start, buckets.get(start)))
    const rate = row.group_id == null ? undefined : props.groupRates[row.group_id]
    const entry: CardEntry = {
      key: monitorRowKey(row), row, slots, rate: Number.isFinite(rate) ? rate : undefined,
      hasData: row.metrics.has_data ?? (row.metrics.request_count > 0 || slots.some(slot => slot.hasData)),
      history: slots.filter(slot => slot.hasData).reverse(),
    }
    const entries = byPlatform.get(row.platform)
    if (entries) entries.push(entry)
    else byPlatform.set(row.platform, [entry])
  }
  return [...byPlatform].map(([platform, entries]) => ({ platform, entries }))
})

const singleEntrySectionCount = computed(() =>
  sections.value.filter(section => section.entries.length === 1).length
)

function cardStatusState(entry: CardEntry): HealthState {
  if (props.stale || !entry.hasData) return 'unknown'
  return entry.row.health.overall || 'unknown'
}

function cardStatusLabel(entry: CardEntry): string {
  if (props.stale) return t('channelMonitorV2.availability.staleStatus')
  if (!entry.hasData) return t('channelMonitorV2.availability.noData')
  const state = entry.row.health.overall
  if (state === 'healthy') return t('channelMonitorV2.availability.healthy')
  if (state === 'warning') return t('channelMonitorV2.availability.warning')
  if (state === 'critical') return t('channelMonitorV2.availability.critical')
  return t('channelMonitorV2.availability.insufficient')
}

function groupName(row: MonitorMatrixRow) {
  const group = row.group_name || t('channelMonitorV2.cards.nameFallback', { id: row.group_id })
  return row.model ? `${row.model} · ${group}` : group
}

function availability(metric: MonitorMetric, hasData: boolean) {
  return hasData ? formatMonitorPercent(metric.success_rate ?? 1 - metric.error_rate, locale.value) : '—'
}

function cacheRate(metric: MonitorMetric, hasData: boolean) {
  return hasData && metric.cache_rate_available !== false ? formatMonitorPercent(metric.cache_rate, locale.value) : '—'
}

function firstToken(metric: MonitorMetric, hasData: boolean) {
  return hasData && metric.ttft.p50_ms != null ? formatMonitorMs(metric.ttft.p50_ms) : '—'
}

function latencyDetail(metric: LatencyMetric) {
  const detail = formatLatencyPrivacy(metric.p50_ms, metric.p90_ms, metric.avg_ms, metric.p95_ms)
  return detail === '-' ? '—' : detail
}

function formatRate(value: number) {
  return new Intl.NumberFormat(locale.value || undefined, { minimumFractionDigits: 2, maximumFractionDigits: 4 }).format(value)
}

function formatTime(value: number, includeDate = false) {
  return new Intl.DateTimeFormat(locale.value || undefined, {
    ...(includeDate ? { month: '2-digit', day: '2-digit' } : {}),
    hour: '2-digit', minute: '2-digit', hourCycle: 'h23',
  }).format(value)
}

function bucketState(bucket: MonitorMatrixBucket): HealthState {
  if (props.healthMode === 'success') return bucket.health.success_rate ?? bucket.health.error_rate
  if (props.healthMode === 'ttft') return ttftDisplayState(bucket.health.ttft, bucket.metrics.ttft) ?? 'unknown'
  if (props.healthMode === 'cache') return bucket.metrics.cache_rate_available === false ? 'unknown' : bucket.health.cache ?? 'unknown'
  return bucket.health.overall
}

function buildSlot(bucketStart: number, bucket?: MonitorMatrixBucket): TimelineSlot {
  const start = Math.max(bucketStart, rangeStart.value)
  const end = Math.min(bucketStart + bucketStep.value, rangeEnd.value)
  const time = `${formatTime(start, true)} – ${formatTime(end, true)}`
  if (!bucket || bucket.metrics.has_data === false) {
    return { start, end, hasData: false, state: 'unknown', tooltip: t('channelMonitorV2.cards.noDataAt', { time }) }
  }
  const state = bucketState(bucket)
  const metrics = bucket.metrics
  const lines = [
    time,
    t(`channelMonitorV2.cards.${state}`),
    t('channelMonitorV2.cards.availabilityValue', { value: availability(metrics, true) }),
    t('channelMonitorV2.metrics.cacheRateValue', { value: cacheRate(metrics, true) }),
    t('channelMonitorV2.metrics.ttftValue', { value: latencyDetail(metrics.ttft) }),
  ]
  if (props.showThroughput) {
    lines.push(t('channelMonitorV2.metrics.tpsValue', { value: formatMonitorTokensPerSecond(metrics.tpm) }))
    lines.push(t('channelMonitorV2.metrics.rpmValue', { value: formatMonitorThroughput(metrics.rpm) }))
  }
  return { start, end, hasData: true, state, tooltip: lines.join('\n') }
}

function selectedIndex(entry: CardEntry) {
  return activeTimeline.value === entry.key ? Math.min(activeIndex.value, entry.slots.length - 1) : entry.slots.length - 1
}

function activate(entry: CardEntry, index = selectedIndex(entry)) {
  activeIndex.value = index
  activeTimeline.value = entry.key
}

function leaveTimeline(event: MouseEvent) {
  if (document.activeElement !== event.currentTarget) activeTimeline.value = null
}

function inspectSlot(entry: CardEntry, slot: TimelineSlot) {
  emit('inspect', { row: entry.row, bucketStart: new Date(slot.start).toISOString(), bucketEnd: new Date(slot.end).toISOString() })
}

function navigateTimeline(event: KeyboardEvent, entry: CardEntry) {
  const current = selectedIndex(entry)
  const last = entry.slots.length - 1
  switch (event.key) {
    case 'ArrowRight': activate(entry, Math.min(last, current + 1)); break
    case 'ArrowLeft': activate(entry, Math.max(0, current - 1)); break
    case 'Home': activate(entry, 0); break
    case 'End': activate(entry, last); break
    case 'Enter':
    case ' ': inspectSlot(entry, entry.slots[current]); break
    case 'Escape': activeTimeline.value = null; break
    default: return
  }
  event.preventDefault()
}
</script>

<style scoped>
.channel-cards { container-type: inline-size; min-width: 0; }
.monitor-empty-shell {
  border: 1px dashed var(--app-border-strong);
  border-radius: 14px;
  background: var(--app-surface-card);
  padding: 2rem 1rem;
}
.provider-sections-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 1.25rem;
  align-items: start;
}
.provider-section { min-width: 0; }
.provider-section-wide { grid-column: 1 / -1; }
.provider-heading-row { display: flex; align-items: center; justify-content: space-between; margin: 0 0 .65rem .1rem; }
.provider-heading {
  display: inline-flex;
  align-items: center;
  gap: .5rem;
  color: var(--app-text-secondary);
  font-size: .8125rem;
  font-weight: 650;
  letter-spacing: .02em;
}
.provider-heading-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--app-text-muted);
}
.provider-count {
  padding: .08rem .45rem;
  border: 1px solid var(--app-border-subtle);
  border-radius: 999px;
  background: var(--app-surface-card);
  color: var(--app-text-secondary);
  font-size: .7rem;
  font-variant-numeric: tabular-nums;
}
.channel-grid { display: grid; grid-template-columns: minmax(0, 1fr); gap: .875rem; }
.channel-card {
  min-width: 0;
  padding: .95rem 1rem;
  border: 1px solid var(--app-border-subtle);
  border-top-width: 2.5px;
  border-radius: 12px;
  background: var(--app-surface-card);
  box-shadow: 0 1px 2px rgb(15 23 42 / 4%);
  transition: border-color .16s ease, box-shadow .16s ease;
}
.channel-card:hover {
  border-color: var(--app-border-strong);
  box-shadow: 0 6px 18px rgb(15 23 42 / 7%);
}
.card-accent-healthy { border-top-color: #00b42a; }
.card-accent-warning { border-top-color: #ff7d00; }
.card-accent-critical { border-top-color: #f53f3f; }
.card-accent-unknown { border-top-color: var(--app-border-strong); }

.channel-heading { display: flex; align-items: flex-start; gap: .65rem; min-width: 0; }
.provider-icon { display: grid; flex: none; place-items: center; width: 2.25rem; height: 2.25rem; border-radius: 8px; }
.channel-name { flex: 1; min-width: 0; }
.channel-title-line { display: flex; flex-wrap: wrap; align-items: center; gap: .35rem .5rem; }
.channel-name h3 { color: var(--app-text-primary); font-size: .95rem; font-weight: 650; line-height: 1.35; overflow-wrap: anywhere; }
.channel-name button { text-align: left; }
.channel-name button:hover { color: rgb(var(--primary-6)); text-decoration: underline; text-underline-offset: 3px; }
.channel-state-pill {
  display: inline-flex;
  align-items: center;
  gap: .3rem;
  padding: .08rem .45rem;
  border-radius: 999px;
  font-size: .6875rem;
  font-weight: 600;
  white-space: nowrap;
}
.state-dot { width: .35rem; height: .35rem; border-radius: 50%; background: currentColor; }
.pill-healthy { background: rgb(0 180 42 / 10%); color: #009a29; }
.pill-warning { background: rgb(255 125 0 / 12%); color: #d25f00; }
.pill-critical { background: rgb(245 63 63 / 11%); color: #cb2634; }
.pill-unknown { background: var(--app-surface-subtle); color: var(--app-text-muted); }
.dark .pill-healthy { background: rgb(0 180 42 / 18%); color: #4cd263; }
.dark .pill-warning { background: rgb(255 125 0 / 20%); color: #ffb657; }
.dark .pill-critical { background: rgb(245 63 63 / 20%); color: #fb7185; }

.channel-tags { display: flex; flex-wrap: wrap; gap: .3rem; margin-top: .28rem; font-size: .6875rem; }
.channel-tags > span { border-radius: 4px; padding: .12rem .38rem; }
.rate-tag { background: var(--app-surface-subtle); color: var(--app-text-secondary); border: 1px solid var(--app-border-subtle); font-variant-numeric: tabular-nums; }
.channel-actions { display: flex; flex: none; gap: .15rem; color: var(--app-text-muted); }
.channel-actions button { display: grid; width: 1.6rem; height: 1.6rem; place-items: center; border-radius: 6px; transition: background-color .15s, color .15s; }
.channel-actions button:hover { background: var(--app-surface-subtle); color: var(--app-text-primary); }
.channel-actions [aria-pressed="true"] { color: #d97706; }
.dark .channel-actions [aria-pressed="true"] { color: #fbbf24; }
.channel-card button:focus-visible, .channel-card summary:focus-visible, .timeline-track:focus-visible { outline: 2px solid rgb(var(--primary-6)); outline-offset: 2px; }

.channel-metrics {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: .5rem;
  margin-top: .75rem;
  padding: .65rem .7rem;
  border-radius: 8px;
  border: 1px solid var(--app-border-subtle);
  background: var(--app-surface-subtle);
}
.channel-metrics dt { color: var(--app-text-muted); font-size: .6875rem; font-weight: 500; }
.channel-metrics dd {
  margin-top: .2rem;
  color: var(--app-text-primary);
  font: 650 clamp(.875rem, 1.35vw, 1.05rem) / 1.3 ui-monospace, SFMono-Regular, Menlo, monospace;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
.tone-healthy { color: #009a29; }
.tone-warning { color: #d25f00; }
.tone-critical { color: #cb2634; }
.tone-unknown { color: var(--app-text-muted); }
.dark .tone-healthy { color: #4cd263; }
.dark .tone-warning { color: #ffb657; }
.dark .tone-critical { color: #fb7185; }

.timeline { margin-top: .75rem; }
.timeline-heading, .timeline-axis { display: flex; flex-wrap: wrap; justify-content: space-between; gap: .2rem .5rem; color: var(--app-text-muted); font-size: .6875rem; }
.timeline-heading { font-weight: 500; }
.timeline-stale-tag { color: #d25f00; font-weight: 600; }
.dark .timeline-stale-tag { color: #ffb657; }
.timeline-axis { margin-top: .22rem; }
.timeline-track { position: relative; display: grid; align-items: end; gap: 2px; height: 1.5rem; margin-top: .32rem; border-radius: 3px; }
.timeline-bucket { height: 100%; border-radius: 2px; cursor: pointer; transition: opacity .12s; }
.timeline-bucket:hover { opacity: .85; }
.health-healthy { background: #00b42a; }
.health-warning { background: #ff9a2e; }
.health-critical { background: #f53f3f; }
.health-unknown { background: #cfd6e3; }
.dark .health-unknown { background: #334155; }
.timeline-bucket.health-warning { height: 68%; }
.timeline-bucket.health-critical { height: 45%; }
.timeline-bucket.health-unknown { height: 24%; }
.bucket-selected { outline: 1.5px solid rgb(var(--primary-6)); outline-offset: 1px; }
.bucket-tooltip {
  position: absolute;
  z-index: 10;
  inset-inline: 0;
  bottom: calc(100% + .5rem);
  width: max-content;
  max-width: 100%;
  padding: .55rem .65rem;
  border: 1px solid var(--app-border-strong);
  border-radius: 8px;
  background: var(--app-surface-elevated);
  color: var(--app-text-primary);
  box-shadow: 0 8px 24px rgb(15 23 42 / 16%);
  font-size: .72rem;
  line-height: 1.55;
  white-space: pre-line;
  overflow-wrap: anywhere;
  pointer-events: none;
}

.channel-history {
  margin-top: .7rem;
  padding-top: .55rem;
  border-top: 1px solid var(--app-border-subtle);
  color: var(--app-text-muted);
  font-size: .72rem;
}
.channel-history summary { width: fit-content; cursor: pointer; font-weight: 500; user-select: none; }
.channel-history summary:hover { color: var(--app-text-primary); }
.history-list { display: flex; flex-wrap: wrap; gap: .3rem; max-height: 5rem; margin-top: .4rem; overflow: auto; padding: .1rem 0; }
.history-list button {
  display: inline-flex;
  align-items: center;
  gap: .3rem;
  padding: .15rem .42rem;
  border: 1px solid var(--app-border-subtle);
  border-radius: 999px;
  background: var(--app-surface-subtle);
  color: var(--app-text-secondary);
  font-variant-numeric: tabular-nums;
  transition: border-color .15s, color .15s;
}
.history-list button:hover { border-color: rgb(var(--primary-6)); color: var(--app-text-primary); }
.history-dot { width: .35rem; height: .35rem; border-radius: 50%; }
.history-empty { margin-top: .35rem; }

@container (min-width: 680px) {
  .provider-sections-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .channel-grid:not(.channel-grid-single) { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@container (min-width: 980px) {
  .channel-grid:not(.channel-grid-single) { grid-template-columns: repeat(3, minmax(0, 1fr)); }
}
@container (min-width: 1220px) {
  .provider-sections-grid.provider-sections-three { grid-template-columns: repeat(3, minmax(0, 1fr)); }
  .channel-grid:not(.channel-grid-single) { grid-template-columns: repeat(4, minmax(0, 1fr)); }
}
</style>
