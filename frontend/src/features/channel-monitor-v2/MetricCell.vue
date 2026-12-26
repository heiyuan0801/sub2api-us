<template>
  <div
    class="stat-card monitor-kpi-card min-w-0 !min-h-0 !rounded-2xl border border-default bg-default !p-3 shadow-none ring-1 ring-gray-900/5 transition-colors hover:border-accented dark:ring-white/5 sm:!min-h-[5.75rem] sm:!rounded-3xl sm:!p-4"
    :title="title || undefined"
  >
    <div class="flex min-w-0 flex-1 flex-col justify-between gap-1 sm:gap-1.5">
      <div class="flex items-center justify-between gap-2">
        <span class="stat-label truncate text-[11px] font-semibold tracking-wide text-muted">
          {{ label }}
        </span>
        <span
          v-if="resolvedState"
          class="inline-flex size-2 shrink-0 rounded-full"
          :class="dotClass"
          aria-hidden="true"
        />
      </div>

      <strong
        class="stat-value block overflow-visible text-lg font-semibold tabular-nums leading-tight tracking-tight !text-clip !whitespace-normal sm:text-2xl"
        :class="stateClass"
      >
        {{ value }}
      </strong>

      <div
        v-if="detailParts.length > 1"
        class="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-[11px] leading-snug text-muted"
      >
        <span
          v-for="(part, index) in detailParts"
          :key="`${index}:${part}`"
          class="whitespace-nowrap tabular-nums"
        >{{ part }}</span>
      </div>
      <small
        v-else-if="detail"
        class="block text-[11px] leading-snug text-muted"
      >{{ detail }}</small>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { HealthState } from '@/api/channelMonitorV2'

const props = defineProps<{
  label: string
  value: string
  detail: string
  state?: HealthState
  /** Exact numeric tooltip (e.g. uncompacted RPM/TPM). */
  title?: string
}>()

/** Split "AVG 475ms · P90 800ms" into chips so nothing is ellipsized. */
const detailParts = computed(() => {
  const raw = (props.detail || '').trim()
  if (!raw || raw === '-') return []
  return raw
    .split(/\s*[·|]\s*/)
    .map((part) => part.trim())
    .filter(Boolean)
})

const missingValue = computed(() => {
  const value = (props.value || '').trim()
  return value === '' || value === '-' || value === '—'
})

const resolvedState = computed(() => (missingValue.value ? undefined : props.state))

const stateClass = computed(() => {
  if (!resolvedState.value) {
    return missingValue.value ? 'text-gray-500 dark:text-dark-400' : 'text-highlighted'
  }
  if (resolvedState.value === 'healthy') return 'text-emerald-600 dark:text-emerald-400'
  if (resolvedState.value === 'warning') return 'text-amber-600 dark:text-amber-400'
  if (resolvedState.value === 'critical') return 'text-red-600 dark:text-red-400'
  return 'text-gray-500 dark:text-dark-400'
})

const dotClass = computed(() => {
  if (resolvedState.value === 'healthy') return 'bg-emerald-500'
  if (resolvedState.value === 'warning') return 'bg-amber-500'
  if (resolvedState.value === 'critical') return 'bg-red-500'
  return 'bg-neutral-400 dark:bg-neutral-500'
})
</script>
