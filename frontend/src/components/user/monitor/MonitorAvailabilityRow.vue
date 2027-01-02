<template>
  <div class="mt-3 flex items-end justify-between gap-2">
    <div class="text-[11px] uppercase tracking-widest text-muted">
      {{ windowLabel }}
    </div>
    <div class="flex items-baseline gap-0.5">
      <span
        class="text-2xl font-bold tabular-nums leading-none sm:text-[26px]"
        :style="colorStyle"
      >
        {{ displayValue }}
      </span>
      <span
        v-if="hasNumericValue"
        class="text-sm font-semibold leading-none"
        :style="colorStyle"
      >%</span>
    </div>
  </div>
  <div
    v-if="availability24h !== undefined || samplesLabel"
    class="mt-1 flex flex-wrap items-baseline gap-x-2 text-[11px] tabular-nums text-muted"
  >
    <span v-if="availability24h !== undefined" class="inline-flex items-baseline gap-1.5">
      {{ t('channelStatus.last24h') }}
      <span class="font-semibold text-toned">
        {{ formatPercent(availability24h) }}
      </span>
    </span>
    <span v-if="samplesLabel" class="ml-auto text-[11px] text-muted">{{ samplesLabel }}</span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { hslForPct, useChannelMonitorFormat } from '@/composables/useChannelMonitorFormat'

const props = defineProps<{
  windowLabel: string
  value: number | null
  availability24h?: number | null
  samplesLabel?: string
}>()

const { t } = useI18n()
const { formatPercent } = useChannelMonitorFormat()

const hasNumericValue = computed(
  () => props.value !== null && !Number.isNaN(props.value)
)

const displayValue = computed(() => {
  if (!hasNumericValue.value) return t('monitorCommon.latencyEmpty')
  return (props.value as number).toFixed(2)
})

const colorStyle = computed(() => {
  const colour = hslForPct(props.value)
  return colour ? { color: colour } : { color: 'var(--ui-text-muted)' }
})
</script>
