<template>
  <fieldset class="mt-4 min-w-0 border-t border-default pt-4" data-testid="local-usdt-network-picker">
    <legend class="sr-only">{{ t('usdt.network') }}</legend>
    <p class="mb-2.5 text-sm font-medium text-highlighted">{{ t('usdt.network') }}</p>
    <div class="flex flex-wrap gap-2">
      <label
        v-for="chain in choices"
        :key="chain"
        class="inline-flex cursor-pointer items-center gap-2 rounded-xl border px-3 py-2 text-sm transition-colors"
        :class="chain === selected
          ? 'border-success/70 bg-success/[0.08] font-medium text-success'
          : 'border-default bg-default text-default hover:bg-muted/50'"
      >
        <input
          v-model="selected"
          type="radio"
          name="local-usdt-network"
          :value="chain"
          class="accent-emerald-600"
        />
        <span>{{ networkLabel(chain) }}</span>
      </label>
    </div>
    <p class="mt-2.5 text-xs leading-5 text-muted">
      {{ t('usdt.local.before') }}
    </p>
  </fieldset>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { networkLabel } from '@/api/usdt'

defineProps<{ choices: string[] }>()
const selected = defineModel<string>({ required: true })
const { t } = useI18n()
</script>
