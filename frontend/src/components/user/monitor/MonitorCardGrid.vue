<template>
  <div>
    <!-- Loading Skeleton -->
    <template v-if="loading && items.length === 0">
      <div
        v-if="viewMode === 'rows'"
        class="rounded-2xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] shadow-sm"
      >
        <div class="hidden rounded-t-2xl border-b border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)]/75 px-5 py-2.5 lg:block">
          <div class="h-3.5 w-1/3 animate-pulse rounded bg-[var(--app-surface-card)]"></div>
        </div>
        <div class="border-b border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)]/40 px-5 py-2.5">
          <div class="h-4 w-36 animate-pulse rounded bg-[var(--app-surface-card)]"></div>
        </div>
        <div class="divide-y divide-[var(--app-border-subtle)]/75">
          <div
            v-for="i in 6"
            :key="i"
            class="grid animate-pulse grid-cols-1 gap-3 px-5 py-3.5 lg:grid-cols-[minmax(132px,0.95fr)_minmax(196px,1.42fr)_88px_minmax(260px,2.85fr)_102px_88px] lg:items-center lg:gap-3.5"
          >
            <div class="h-4 w-28 rounded bg-[var(--app-surface-subtle)]"></div>
            <div class="h-4 w-32 rounded bg-[var(--app-surface-subtle)]"></div>
            <div class="h-5 w-16 rounded-full bg-[var(--app-surface-subtle)]"></div>
            <div class="h-[22px] w-full rounded bg-[var(--app-surface-subtle)]"></div>
            <div class="h-4 w-16 rounded bg-[var(--app-surface-subtle)] lg:ml-auto"></div>
            <div class="h-4 w-20 rounded bg-[var(--app-surface-subtle)] lg:ml-auto"></div>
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
          class="min-h-[268px] animate-pulse rounded-2xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] p-5"
        >
          <div class="flex items-start gap-3">
            <div class="h-9 w-9 rounded-xl bg-[var(--app-surface-subtle)]"></div>
            <div class="flex-1 space-y-2">
              <div class="h-4 w-2/3 rounded bg-[var(--app-surface-subtle)]"></div>
              <div class="h-3 w-1/2 rounded bg-[var(--app-surface-subtle)]"></div>
            </div>
            <div class="h-6 w-16 rounded-full bg-[var(--app-surface-subtle)]"></div>
          </div>
          <div class="mt-5 grid grid-cols-2 gap-2">
            <div class="h-16 rounded-xl bg-[var(--app-surface-subtle)]"></div>
            <div class="h-16 rounded-xl bg-[var(--app-surface-subtle)]"></div>
          </div>
          <div class="mt-6 h-6 w-full rounded bg-[var(--app-surface-subtle)]"></div>
        </div>
      </div>
    </template>

    <!-- Empty State (filtered vs truly empty) -->
    <div
      v-else-if="items.length === 0"
      class="rounded-2xl border border-dashed border-[var(--app-border-strong)] bg-[var(--app-surface-card)] px-6 py-10 text-center"
    >
      <template v-if="hasActiveFilters">
        <EmptyState
          :title="t('channelStatus.toolbar.noMatchTitle')"
          :description="t('channelStatus.toolbar.noMatchDescription')"
        />
        <button
          type="button"
          data-testid="reset-filters-btn"
          class="mt-3 inline-flex items-center gap-1.5 rounded-lg border border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)] px-3.5 py-1.5 text-xs font-medium text-[var(--app-text-primary)] transition-colors hover:border-[var(--app-border-strong)] hover:bg-[var(--app-surface-card)]"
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
      class="rounded-2xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] shadow-sm"
    >
      <!-- Desktop Column Header -->
      <div
        class="hidden rounded-t-2xl border-b border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)]/75 px-5 py-2.5 text-xs font-medium text-[var(--app-text-muted)] lg:grid lg:grid-cols-[minmax(132px,0.95fr)_minmax(196px,1.42fr)_88px_minmax(260px,2.85fr)_102px_88px] lg:items-center lg:gap-3.5"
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
        <!-- Platform Section Divider Bar -->
        <div
          class="flex flex-wrap items-center gap-2.5 border-b border-[var(--app-border-subtle)]/80 bg-[var(--app-surface-subtle)]/40 px-4 py-2.5 sm:px-5"
          :class="[
            groupIdx > 0 ? 'border-t border-[var(--app-border-subtle)]' : 'rounded-t-2xl lg:rounded-t-none',
          ]"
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
          <h2 class="text-[13px] font-semibold tracking-tight text-[var(--app-text-primary)]">
            {{ t('channelStatus.table.groupType', { provider: providerLabel(group.provider) }) }}
          </h2>
          <span class="text-xs tabular-nums text-[var(--app-text-muted)]">
            {{ t('channelStatus.table.groupSummary', { total: group.items.length, healthy: group.healthyCount }) }}
          </span>
          <span
            class="hidden h-px flex-1 bg-[var(--app-border-subtle)]/90 sm:block"
            aria-hidden="true"
          ></span>
        </div>

        <!-- Rows in Group -->
        <div>
          <MonitorCard
            v-for="item in group.items"
            :key="item.id"
            layout="row"
            :item="item"
            :window="window"
            :availability-value="resolveAvailability(item)"
            :countdown-seconds="countdownSeconds"
            @click="emit('cardClick', item)"
          />
        </div>
      </section>

      <!-- Table Footer & Legend -->
      <div
        class="flex flex-wrap items-center justify-between gap-2 rounded-b-2xl border-t border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)]/60 px-4 py-2.5 text-xs text-[var(--app-text-muted)] sm:px-5"
      >
        <div class="flex flex-wrap items-center gap-x-2.5 gap-y-1 tabular-nums">
          <span>
            {{ t('channelStatus.table.showingCount', { shown: items.length, total: totalCount ?? items.length }) }}
          </span>
          <span v-if="countdownSeconds > 0" class="hidden text-[var(--app-text-muted)]/75 sm:inline">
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
            <span class="h-2.5 w-1.5 rounded-[2px] bg-slate-200 dark:bg-dark-700" aria-hidden="true"></span>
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
        :countdown-seconds="countdownSeconds"
        @click="emit('cardClick', item)"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { UserMonitorView, UserMonitorDetail } from '@/api/channelMonitor'
import { STATUS_OPERATIONAL } from '@/constants/channelMonitor'
import {
  useChannelMonitorFormat,
  providerAccentBarClass,
  providerIconTintClass,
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
}>(), {
  viewMode: 'rows',
  totalCount: undefined,
  hasActiveFilters: false,
})

const emit = defineEmits<{
  (e: 'cardClick', item: UserMonitorView): void
  (e: 'resetFilters'): void
}>()

const { t } = useI18n()
const { providerLabel } = useChannelMonitorFormat()

interface ProviderGroup {
  key: string
  provider: string
  items: UserMonitorView[]
  healthyCount: number
}

const providerGroups = computed<ProviderGroup[]>(() => {
  const map = new Map<string, ProviderGroup>()
  for (const item of props.items) {
    const provider = item.provider || ''
    const key = provider || 'other'
    let group = map.get(key)
    if (!group) {
      group = { key, provider, items: [], healthyCount: 0 }
      map.set(key, group)
    }
    group.items.push(item)
    if (item.primary_status === STATUS_OPERATIONAL) {
      group.healthyCount += 1
    }
  }
  return Array.from(map.values())
})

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
