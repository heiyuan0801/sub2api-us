<template>
  <section class="mb-4 rounded-2xl border border-default bg-default px-4 py-3.5 shadow-none sm:px-5 sm:py-4">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="min-w-0 space-y-1">
        <div class="flex flex-wrap items-center gap-2">
          <h1 class="text-lg font-semibold tracking-tight text-highlighted sm:text-xl">
            {{ t('nav.channelStatus') }}
          </h1>
          <UBadge size="sm" variant="subtle" color="primary">{{ t('channelMonitorV2.settings.modeV1') }}</UBadge>
          <span
            class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-semibold"
            :class="overallChipClass"
          >
            <span
              class="mr-1.5 h-1.5 w-1.5 rounded-full"
              :class="overallDotClass"
              aria-hidden="true"
            ></span>
            {{ overallLabel }}
          </span>
        </div>
        <p class="hidden text-xs text-muted sm:block">
          {{ t('channelStatus.description') }}
        </p>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <div
          role="tablist"
          class="inline-flex rounded-lg border border-default bg-muted p-0.5 text-xs"
        >
          <button
            v-for="opt in windowOptions"
            :key="opt.value"
            type="button"
            role="tab"
            :aria-selected="window === opt.value"
            class="rounded-md px-3 py-1 transition-colors"
            :class="window === opt.value
              ? 'bg-default font-semibold text-primary ring-1 ring-inset ring-default'
              : 'text-toned hover:text-highlighted'"
            @click="emit('update:window', opt.value)"
          >
            {{ opt.label }}
          </button>
        </div>

        <button
          type="button"
          class="inline-flex h-8 items-center gap-1.5 rounded-lg border px-2.5 text-xs font-medium transition-colors"
          :class="sortByAvailability
            ? 'border-primary/40 bg-primary/10 text-primary'
            : 'border-default bg-default text-toned hover:border-accented hover:text-highlighted'"
          :aria-pressed="sortByAvailability"
          :title="sortByAvailability ? t('channelStatus.defaultOrder') : t('channelStatus.sortBy24h')"
          @click="emit('update:sortByAvailability', !sortByAvailability)"
        >
          <Icon :name="sortByAvailability ? 'arrowDown' : 'sort'" size="sm" />
          {{ t('channelStatus.sortBy24h') }}
        </button>

        <button
          type="button"
          class="inline-flex h-8 items-center justify-center gap-1.5 rounded-lg border border-default bg-default px-2.5 text-xs font-medium text-toned transition-colors hover:border-accented hover:text-highlighted disabled:opacity-50"
          :disabled="loading"
          :title="t('common.refresh')"
          :aria-label="t('common.refresh')"
          @click="emit('refresh')"
        >
          <Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" />
          <span class="hidden sm:inline">{{ t('common.refresh') }}</span>
        </button>

        <AutoRefreshButton
          v-if="autoRefresh"
          :enabled="autoRefresh.enabled.value"
          :interval-seconds="autoRefresh.intervalSeconds.value"
          :countdown="autoRefresh.countdown.value"
          :intervals="autoRefresh.intervals"
          @update:enabled="autoRefresh.setEnabled"
          @update:interval="autoRefresh.setInterval"
        />

        <router-link
          v-if="isAdmin"
          to="/admin/channels/monitor"
          class="inline-flex h-8 shrink-0 items-center gap-1.5 rounded-lg border border-default bg-default px-2.5 text-xs font-medium text-toned transition-colors hover:border-accented hover:text-highlighted"
          :title="t('channelStatus.adminSettings')"
        >
          <Icon name="cog" size="sm" aria-hidden="true" />
          <span class="hidden md:inline">{{ t('channelStatus.adminSettings') }}</span>
        </router-link>

        <WebsiteStatusLink />
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { getActivePinia } from 'pinia'
import Icon from '@/components/icons/Icon.vue'
import AutoRefreshButton from '@/components/common/AutoRefreshButton.vue'
import WebsiteStatusLink from './WebsiteStatusLink.vue'
import { useAuthStore } from '@/stores/auth'
import type { OverallStatus } from '@/utils/channelHealth'

export type MonitorWindow = '7d' | '15d' | '30d'
export type { OverallStatus }

const props = defineProps<{
  overallStatus: OverallStatus
  intervalSeconds: number
  window: MonitorWindow
  sortByAvailability: boolean
  loading: boolean
  autoRefresh?: {
    enabled: { value: boolean }
    intervalSeconds: { value: number }
    countdown: { value: number }
    intervals: readonly number[]
    setEnabled: (v: boolean) => void
    setInterval: (v: number) => void
  }
}>()

const emit = defineEmits<{
  (e: 'update:sortByAvailability', value: boolean): void
  (e: 'update:window', value: MonitorWindow): void
  (e: 'refresh'): void
}>()

const { t } = useI18n()

const isAdmin = computed(() => {
  if (!getActivePinia()) return false
  try {
    return useAuthStore().isAdmin
  } catch {
    return false
  }
})

const windowOptions = computed<{ value: MonitorWindow; label: string }[]>(() => [
  { value: '7d', label: t('channelStatus.windowTab.7d') },
  { value: '15d', label: t('channelStatus.windowTab.15d') },
  { value: '30d', label: t('channelStatus.windowTab.30d') },
])

const overallLabel = computed(() => t(`channelStatus.overall.${props.overallStatus}`))

const overallChipClass = computed(() => {
  switch (props.overallStatus) {
    case 'unknown':
      return 'border border-default text-muted'
    case 'operational':
      return 'border border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-800/60 dark:bg-emerald-500/15 dark:text-emerald-300'
    case 'unavailable':
      return 'border border-rose-200 bg-rose-50 text-rose-700 dark:border-rose-800/60 dark:bg-rose-500/15 dark:text-rose-300'
    case 'degraded':
    default:
      return 'border border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-800/60 dark:bg-amber-500/15 dark:text-amber-300'
  }
})

const overallDotClass = computed(() => {
  switch (props.overallStatus) {
    case 'unknown':
      return 'bg-dimmed'
    case 'operational':
      return 'bg-emerald-500'
    case 'unavailable':
      return 'bg-rose-500 animate-pulse'
    case 'degraded':
    default:
      return 'bg-amber-500 animate-pulse'
  }
})
</script>
