<script setup lang="ts">
import { useI18n } from 'vue-i18n'

const enabled = defineModel<boolean>({ default: false })
const { t } = useI18n()
</script>

<template>
  <UCheckbox
    v-model="enabled"
    data-testid="deepseek-temperature-compat"
    color="primary"
    size="md"
    :label="t('admin.accounts.deepSeekTemperatureCompat')"
    :description="t('admin.accounts.deepSeekTemperatureCompatHint')"
    :ui="{
      base: 'cursor-pointer',
      label: 'cursor-pointer text-sm font-medium text-highlighted',
      description: 'text-xs text-muted'
    }"
  />
</template>
