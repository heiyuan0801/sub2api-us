<template>
  <div class="space-y-1.5" :data-testid="`${testIdPrefix}-group`">
    <div class="flex flex-wrap items-center gap-1.5" role="group" :aria-label="groupLabel">
      <button
        v-for="preset in presets"
        :key="preset"
        type="button"
        :data-testid="`${testIdPrefix}-${preset}`"
        :aria-pressed="isPresetSelected(preset)"
        :class="[
          'rounded-lg border px-2.5 py-1 text-xs font-medium tabular-nums transition-colors',
          isPresetSelected(preset)
            ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-400 dark:bg-primary-900/30 dark:text-primary-300'
            : 'border-gray-200 bg-gray-50 text-gray-700 hover:border-gray-300 hover:bg-gray-100 dark:border-dark-600 dark:bg-dark-700 dark:text-gray-300 dark:hover:border-dark-500 dark:hover:bg-dark-600'
        ]"
        @click="selectPreset(preset)"
      >
        ${{ preset }}
      </button>
      <button
        type="button"
        :data-testid="`${testIdPrefix}-unlimited`"
        :aria-pressed="isUnlimitedSelected"
        :class="[
          'rounded-lg border px-2.5 py-1 text-xs font-medium transition-colors',
          isUnlimitedSelected
            ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-400 dark:bg-primary-900/30 dark:text-primary-300'
            : 'border-gray-200 bg-gray-50 text-gray-700 hover:border-gray-300 hover:bg-gray-100 dark:border-dark-600 dark:bg-dark-700 dark:text-gray-300 dark:hover:border-dark-500 dark:hover:bg-dark-600'
        ]"
        @click="selectUnlimited"
      >
        {{ copy.spendCap.unlimited }}
      </button>
    </div>
    <p
      v-if="showHelper"
      :data-testid="`${testIdPrefix}-helper`"
      class="text-xs text-gray-500 dark:text-gray-400"
    >
      {{ copy.spendCap.helperText }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { getGrowthCopy } from '@/features/overseas/growthCopy'

const props = withDefaults(defineProps<{
  modelValue: number | string | null
  presets?: number[]
  unlimitedValue?: number | null
  variant?: 'quota' | 'daily'
  showHelper?: boolean
  testIdPrefix?: string
}>(), {
  presets: () => [5, 20, 50, 100],
  unlimitedValue: null,
  variant: 'quota',
  showHelper: true,
  testIdPrefix: 'spend-cap-preset',
})

const emit = defineEmits<{
  'update:modelValue': [value: number | null]
}>()

const i18n = useI18n()
const copy = computed(() => getGrowthCopy(i18n.locale))
const groupLabel = computed(() =>
  props.variant === 'daily'
    ? copy.value.spendCap.dailyPresetsLabel
    : copy.value.spendCap.quickPresetsLabel
)

const parsedValue = computed<number | null>(() => {
  if (props.modelValue === null || props.modelValue === '') return null
  const num = Number(props.modelValue)
  return Number.isFinite(num) ? num : null
})

const isUnlimitedSelected = computed(() => parsedValue.value === null || parsedValue.value === 0)

function isPresetSelected(amount: number): boolean {
  return parsedValue.value === amount
}

function selectPreset(amount: number) {
  emit('update:modelValue', amount)
}

function selectUnlimited() {
  emit('update:modelValue', props.unlimitedValue)
}
</script>
