<template>
  <div>
    <!-- Loading Skeleton -->
    <template v-if="loading && items.length === 0">
      <div
        v-if="viewMode === 'rows'"
        class="rounded-2xl border border-default bg-default shadow-none"
      >
        <div class="hidden rounded-t-2xl border-b border-default bg-muted/75 px-5 py-2.5 lg:block">
          <div class="h-3.5 w-1/3 animate-pulse rounded bg-default"></div>
        </div>
        <div class="border-b border-default bg-muted/40 px-5 py-2.5">
          <div class="h-4 w-36 animate-pulse rounded bg-default"></div>
        </div>
        <div class="divide-y divide-default/75">
          <div
            v-for="i in 6"
            :key="i"
            class="grid animate-pulse grid-cols-1 gap-3 px-5 py-3.5 lg:grid-cols-[minmax(132px,0.95fr)_minmax(196px,1.42fr)_88px_minmax(260px,2.85fr)_102px_88px] lg:items-center lg:gap-3.5"
          >
            <div class="h-4 w-28 rounded bg-muted"></div>
            <div class="h-4 w-32 rounded bg-muted"></div>
            <div class="h-5 w-16 rounded-full bg-muted"></div>
            <div class="h-[22px] w-full rounded bg-muted"></div>
            <div class="h-4 w-16 rounded bg-muted lg:ml-auto"></div>
            <div class="h-4 w-20 rounded bg-muted lg:ml-auto"></div>
          </div>
        </div>
      </div>

      <div
        v-else
        class="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3 2xl:grid-cols-4"
      >
        <div
          v-for="i in 6"
          :key="i"
          class="min-h-[268px] animate-pulse rounded-2xl border border-default bg-default p-5"
        >
          <div class="flex items-start gap-3">
            <div class="h-9 w-9 rounded-xl bg-muted"></div>
            <div class="flex-1 space-y-2">
              <div class="h-4 w-2/3 rounded bg-muted"></div>
              <div class="h-3 w-1/2 rounded bg-muted"></div>
            </div>
            <div class="h-6 w-16 rounded-full bg-muted"></div>
          </div>
          <div class="mt-5 grid grid-cols-2 gap-2">
            <div class="h-16 rounded-xl bg-muted"></div>
            <div class="h-16 rounded-xl bg-muted"></div>
          </div>
          <div class="mt-6 h-6 w-full rounded bg-muted"></div>
        </div>
      </div>
    </template>

    <!-- Empty State (filtered vs truly empty) -->
    <div
      v-else-if="items.length === 0"
      class="rounded-2xl border border-dashed border-accented bg-default px-6 py-10 text-center"
    >
      <template v-if="hasActiveFilters">
        <EmptyState
          :title="t('channelStatus.toolbar.noMatchTitle')"
          :description="t('channelStatus.toolbar.noMatchDescription')"
        />
        <button
          type="button"
          data-testid="reset-filters-btn"
          class="mt-3 inline-flex items-center gap-1.5 rounded-lg border border-default bg-muted px-3.5 py-1.5 text-xs font-medium text-highlighted transition-colors hover:border-accented hover:bg-default"
          @click="emit('resetFilters')"
        >
          <Icon name="refresh" size="xs" />
          {{ t('channelStatus.toolbar.resetFilters') }}
        </button>
      </template>
      <EmptyState
        v-else
        :title="t('channelStatus.empty.title')"
        :description="t('channelStatus.empty.description')"
      />
    </div>

    <!-- Row-by-Row Platform-Grouped Status Table (default view, matching screenshot) -->
    <div
      v-else-if="viewMode === 'rows'"
      data-testid="monitor-row-table"
      class="rounded-2xl border border-default bg-default shadow-none"
    >
      <!-- Desktop Column Header -->
      <div
        class="hidden rounded-t-2xl border-b border-default bg-muted/75 px-5 py-2.5 text-xs font-medium text-muted lg:grid lg:grid-cols-[minmax(132px,0.95fr)_minmax(196px,1.42fr)_88px_minmax(260px,2.85fr)_102px_88px] lg:items-center lg:gap-3.5"
      >
        <div>{{ t('channelStatus.table.colGroup') }}</div>
        <div>{{ t('channelStatus.table.colModel') }}</div>
        <div>{{ t('channelStatus.table.colStatus') }}</div>
        <div>{{ t('channelStatus.table.colHeartbeat', { n: 60 }) }}</div>
        <div class="text-right">{{ t('channelStatus.table.colMetrics') }}</div>
        <div class="text-right">{{ t('channelStatus.table.colLastChecked') }}</div>
      </div>

      <!-- Platform Sections -->
      <section
        v-for="(group, groupIdx) in providerGroups"
        :key="group.key"
        :data-testid="`provider-group-${group.key}`"
      >
        <!-- Platform Section Divider Bar (collapsible with aggregated health & latency) -->
        <button
          type="button"
          :data-testid="`provider-group-toggle-${group.key}`"
          :aria-expanded="!isGroupCollapsed(group.key)"
          class="flex w-full flex-wrap items-center gap-2.5 border-b border-default/80 bg-muted/40 px-4 py-2.5 text-left transition-colors hover:bg-muted/70 sm:px-5"
          :class="[
            groupIdx > 0 ? 'border-t border-default' : 'rounded-t-2xl lg:rounded-t-none',
          ]"
          @click="toggleGroupCollapsed(group.key)"
        >
          <span
            class="h-4 w-1 shrink-0 rounded-full"
            :class="providerAccentBarClass(group.provider)"
            aria-hidden="true"
          ></span>
          <ProviderIcon
            v-if="group.provider"
            :provider="group.provider"
            :size="15"
            class="shrink-0"
            :class="providerIconTintClass(group.provider)"
          />
          <h2 class="text-[13px] font-semibold tracking-tight text-highlighted">
            {{ t('channelStatus.table.groupType', { provider: providerLabel(group.provider) }) }}
          </h2>
          <span class="text-xs tabular-nums text-muted">
            {{ t('channelStatus.table.groupSummary', { total: group.items.length, healthy: group.healthyCount }) }}
          </span>
          <span
            v-if="group.issueCount > 0"
            class="inline-flex items-center gap-1 rounded-full bg-rose-50 px-2 py-0.5 text-[10.5px] font-semibold text-rose-700 ring-1 ring-inset ring-rose-200 dark:bg-rose-500/15 dark:text-rose-300 dark:ring-rose-500/30"
          >
            <span class="h-1.5 w-1.5 rounded-full bg-rose-500" aria-hidden="true"></span>
            {{ t('channelStatus.kpi.issuesBadge', { n: group.issueCount }) }}
          </span>
          <span
            class="hidden h-px flex-1 bg-default/90 sm:block"
            aria-hidden="true"
          ></span>
          <span class="ml-auto flex items-center gap-2.5 text-xs tabular-nums sm:ml-0">
            <span
              v-if="group.avgAvailability != null"
              class="font-mono font-semibold"
              :style="sectionPctStyle(group.avgAvailability)"
            >
              {{ group.avgAvailability.toFixed(2) }}%
            </span>
            <span
              v-if="group.avgLatencyMs != null"
              class="hidden font-mono text-[11px] sm:inline"
              :class="latencyToneClass(group.avgLatencyMs, 'dialog')"
            >
              {{ Math.round(group.avgLatencyMs) }} ms
            </span>
            <Icon
              name="chevronDown"
              size="xs"
              class="text-muted transition-transform duration-150"
              :class="isGroupCollapsed(group.key) ? '-rotate-90' : ''"
            />
          </span>
        </button>

        <!-- Rows in Group -->
        <div v-show="!isGroupCollapsed(group.key)">
          <MonitorCard
            v-for="item in group.items"
            :key="item.id"
            layout="row"
            :item="item"
            :window="window"
            :availability-value="resolveAvailability(item)"
            :rate-multiplier="resolveGroupRate(item)"
            :countdown-seconds="countdownSeconds"
            @click="emit('cardClick', item)"
          />
        </div>
      </section>

      <!-- Table Footer & Legend -->
      <div
        class="flex flex-wrap items-center justify-between gap-2 rounded-b-2xl border-t border-default bg-muted/60 px-4 py-2.5 text-xs text-muted sm:px-5"
      >
        <div class="flex flex-wrap items-center gap-x-2.5 gap-y-1 tabular-nums">
          <span>
            {{ t('channelStatus.table.showingCount', { shown: items.length, total: totalCount ?? items.length }) }}
          </span>
          <button
            v-if="providerGroups.length > 1"
            type="button"
            data-testid="toggle-all-groups-btn"
            class="inline-flex items-center gap-1 rounded-md border border-default bg-default px-2 py-0.5 text-[11px] font-medium text-toned transition-colors hover:border-accented hover:text-highlighted"
            @click="toggleAllGroups"
          >
            {{ allGroupsCollapsed ? t('channelStatus.table.expandAll') : t('channelStatus.table.collapseAll') }}
          </button>
          <span v-if="countdownSeconds > 0" class="hidden text-muted/75 sm:inline">
            · {{ t('monitorCommon.nextUpdateIn', { n: countdownSeconds }) }}
          </span>
        </div>

        <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-[11px]">
          <span class="inline-flex items-center gap-1.5">
            <span class="h-2.5 w-1.5 rounded-[2px] bg-emerald-500" aria-hidden="true"></span>
            {{ t('channelStatus.table.legendOperational') }}
          </span>
          <span class="inline-flex items-center gap-1.5">
            <span class="h-2.5 w-1.5 rounded-[2px] bg-amber-400" aria-hidden="true"></span>
            {{ t('channelStatus.table.legendDegraded') }}
          </span>
          <span class="inline-flex items-center gap-1.5">
            <span class="h-2.5 w-1.5 rounded-[2px] bg-rose-500" aria-hidden="true"></span>
            {{ t('channelStatus.table.legendFailed') }}
          </span>
          <span class="inline-flex items-center gap-1.5">
            <span class="h-2.5 w-1.5 rounded-[2px] bg-accented" aria-hidden="true"></span>
            {{ t('channelStatus.table.legendEmpty') }}
          </span>
        </div>
      </div>
    </div>

    <!-- Card Grid View -->
    <div
      v-else
      data-testid="monitor-card-grid"
      class="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3 2xl:grid-cols-4"
    >
      <MonitorCard
        v-for="item in items"
        :key="item.id"
        layout="card"
        :item="item"
        :window="window"
        :availability-value="resolveAvailability(item)"
        :rate-multiplier="resolveGroupRate(item)"
        :countdown-seconds="countdownSeconds"
        @click="emit('cardClick', item)"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { UserMonitorView, UserMonitorDetail } from '@/api/channelMonitor'
import { channelHealth, hasItemIssue } from '@/utils/channelHealth'
import {
  useChannelMonitorFormat,
  providerAccentBarClass,
  providerIconTintClass,
  hslForPct,
  latencyToneClass,
} from '@/composables/useChannelMonitorFormat'
import EmptyState from '@/components/common/EmptyState.vue'
import Icon from '@/components/icons/Icon.vue'
import ProviderIcon from './ProviderIcon.vue'
import MonitorCard from './MonitorCard.vue'

export type MonitorViewMode = 'rows' | 'cards'

const props = withDefaults(defineProps<{
  items: UserMonitorView[]
  window: '7d' | '15d' | '30d'
  countdownSeconds: number
  loading: boolean
  detailCache: Record<number, UserMonitorDetail>
  viewMode?: MonitorViewMode
  totalCount?: number
  hasActiveFilters?: boolean
  groupRates?: Record<string, number>
}>(), {
  viewMode: 'rows',
  totalCount: undefined,
  hasActiveFilters: false,
  groupRates: undefined,
})

const emit = defineEmits<{
  (e: 'cardClick', item: UserMonitorView): void
  (e: 'resetFilters'): void
}>()

const { t } = useI18n()
const { providerLabel } = useChannelMonitorFormat()

const collapsedKeys = ref<Set<string>>(new Set())

function isGroupCollapsed(key: string): boolean {
  return collapsedKeys.value.has(key)
}

function toggleGroupCollapsed(key: string) {
  const next = new Set(collapsedKeys.value)
  if (next.has(key)) next.delete(key)
  else next.add(key)
  collapsedKeys.value = next
}

interface ProviderGroup {
  key: string
  provider: string
  items: UserMonitorView[]
  healthyCount: number
  issueCount: number
  avgAvailability: number | null
  avgLatencyMs: number | null
}

const providerGroups = computed<ProviderGroup[]>(() => {
  const map = new Map<string, ProviderGroup>()
  for (const item of props.items) {
    const provider = item.provider || ''
    const key = provider || 'other'
    let group = map.get(key)
    if (!group) {
      group = {
        key,
        provider,
        items: [],
        healthyCount: 0,
        issueCount: 0,
        avgAvailability: null,
        avgLatencyMs: null,
      }
      map.set(key, group)
    }
    group.items.push(item)
    if (channelHealth(item) === 'operational') {
      group.healthyCount += 1
    }
    if (hasItemIssue(item)) {
      group.issueCount += 1
    }
  }
  const groups = Array.from(map.values())
  for (const group of groups) {
    const avails = group.items
      .filter(it => it.check_mode !== 'quota')
      .map(resolveAvailability)
      .filter((v): v is number => v !== null && !Number.isNaN(v))
    if (avails.length > 0) {
      group.avgAvailability = avails.reduce((sum, v) => sum + v, 0) / avails.length
    }
    const lats = group.items
      .filter(it => it.check_mode !== 'quota')
      .filter(it => it.primary_status === 'operational' || it.primary_status === 'degraded')
      .map(it => it.primary_latency_ms)
      .filter((v): v is number => v != null && !Number.isNaN(v))
    if (lats.length > 0) {
      group.avgLatencyMs = lats.reduce((sum, v) => sum + v, 0) / lats.length
    }
  }
  return groups
})

const allGroupsCollapsed = computed(
  () => providerGroups.value.length > 0 && providerGroups.value.every(g => collapsedKeys.value.has(g.key))
)

function toggleAllGroups() {
  if (allGroupsCollapsed.value) {
    collapsedKeys.value = new Set()
  } else {
    collapsedKeys.value = new Set(providerGroups.value.map(g => g.key))
  }
}

function sectionPctStyle(pct: number | null): Record<string, string> {
  const colour = hslForPct(pct)
  return colour ? { color: colour } : { color: 'var(--ui-text-muted)' }
}

function resolveGroupRate(item: UserMonitorView): number | null {
  if (!props.groupRates) return null
  for (const candidate of [item.group_name, item.name]) {
    const key = candidate?.trim().toLowerCase()
    if (key && key in props.groupRates) {
      return props.groupRates[key]
    }
  }
  return null
}

function resolveAvailability(item: UserMonitorView): number | null {
  if (props.window === '7d') {
    return item.availability_7d ?? null
  }
  const detail = props.detailCache[item.id]
  if (!detail) return null
  const primary = detail.models.find(m => m.model === item.primary_model)
  if (!primary) return null
  return props.window === '15d' ? primary.availability_15d ?? null : primary.availability_30d ?? null
}
</script>
