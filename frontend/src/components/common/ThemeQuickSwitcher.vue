<template>
  <div class="flex items-center justify-between gap-3 px-2.5 py-2">
    <span class="text-xs font-medium text-muted">
      {{ t('themeConfig.theme') }}
    </span>
    <div
      class="inline-flex items-center gap-0.5 rounded-full border border-default bg-elevated p-0.5"
      role="radiogroup"
      :aria-label="t('themeConfig.theme')"
    >
      <button
        v-for="option in options"
        :key="option.value"
        type="button"
        role="radio"
        :aria-checked="themeStore.mode === option.value"
        :aria-label="option.label"
        :title="option.label"
        class="inline-flex size-6 items-center justify-center rounded-full transition-colors focus-visible:outline-2 focus-visible:outline-primary"
        :class="
          themeStore.mode === option.value
            ? 'bg-default text-highlighted ring-1 ring-default'
            : 'text-muted hover:text-highlighted'
        "
        @click.stop="themeStore.setMode(option.value)"
      >
        <UIcon :name="option.icon" class="size-3.5" aria-hidden="true" />
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useThemeStore, type ThemeMode } from '@/stores/theme'

const { t } = useI18n()
const themeStore = useThemeStore()

const options = computed<Array<{ value: ThemeMode; label: string; icon: string }>>(() => [
  { value: 'system', label: t('themeConfig.modes.system'), icon: 'i-kubai-monitor' },
  { value: 'light', label: t('themeConfig.modes.light'), icon: 'i-kubai-sun' },
  { value: 'dark', label: t('themeConfig.modes.dark'), icon: 'i-kubai-moon' }
])
</script>
