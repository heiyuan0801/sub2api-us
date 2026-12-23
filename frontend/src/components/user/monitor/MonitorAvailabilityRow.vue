<template>
  <div class="mt-3 flex items-end justify-between gap-2">
    <div class="text-[11px] uppercase tracking-widest text-[var(--app-text-muted)]">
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
    v-if="samplesLabel"
    class="mt-1 text-right text-[11px] text-[var(--app-text-muted)]"
  >
    {{ samplesLabel }}
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { hslForPct } from '@/composables/useChannelMonitorFormat'

const props = defineProps<{
  windowLabel: string
  value: number | null
  samplesLabel?: string
}>()

const { t } = useI18n()

const hasNumericValue = computed(
  () => props.value !== null && !Number.isNaN(props.value)
)

const displayValue = computed(() => {
  if (!hasNumericValue.value) return t('monitorCommon.latencyEmpty')
  return (props.value as number).toFixed(2)
})

const colorStyle = computed(() => {
  const colour = hslForPct(props.value)
  return colour ? { color: colour } : { color: 'rgb(156 163 175)' }
})
</script>
