<template>
  <div class="w-28" data-testid="usage-cache-rate">
    <UPopover
      v-if="breakdown"
      v-model:open="open"
      :content="{ side: 'bottom', align: 'start', sideOffset: 6 }"
      :ui="{ content: 'z-[60] p-0' }"
    >
      <button
        type="button"
        class="w-full rounded-md px-1 py-1 text-left transition-colors hover:bg-elevated/70 focus-visible:outline-2 focus-visible:outline-primary"
        :aria-label="t('usage.cacheDetails.open', { rate: breakdown.percent.toFixed(1) })"
      >
        <span class="flex items-center justify-between gap-2">
          <strong class="text-sm tabular-nums" :class="breakdown.read > 0 ? 'text-primary' : 'text-muted'">{{ breakdown.percent.toFixed(1) }}%</strong>
          <Icon name="infoCircle" size="sm" class="h-3.5 w-3.5 text-muted" aria-hidden="true" />
        </span>
        <span class="mt-1.5 flex h-1.5 overflow-hidden rounded-full bg-accented" aria-hidden="true">
          <span class="bg-primary" :style="{ width: `${breakdown.read / breakdown.total * 100}%` }" />
          <span class="bg-warning" :style="{ width: `${breakdown.write / breakdown.total * 100}%` }" />
          <span class="bg-dimmed/60" :style="{ width: `${breakdown.input / breakdown.total * 100}%` }" />
        </span>
      </button>

      <template #content>
        <div
          class="w-80 max-w-[calc(100vw-2rem)] p-4 text-default"
          :aria-label="t('usage.cacheDetails.title')"
        >
          <div class="flex items-center justify-between gap-3">
            <h4 class="text-sm font-semibold text-highlighted">{{ t('usage.cacheDetails.title') }}</h4>
            <UButton
              type="button"
              color="neutral"
              variant="ghost"
              size="xs"
              icon="i-kubai-x"
              :aria-label="t('common.close')"
              @click="open = false"
            />
          </div>
          <dl class="mt-3 space-y-2.5 text-xs">
            <div class="flex justify-between gap-4"><dt class="text-primary">{{ t('usage.cacheDetails.read') }}</dt><dd class="tabular-nums text-highlighted">{{ number(breakdown.read) }}</dd></div>
            <div class="flex justify-between gap-4"><dt class="text-warning">{{ t('usage.cacheDetails.write') }}</dt><dd class="tabular-nums text-highlighted">{{ number(breakdown.write) }}</dd></div>
            <div class="flex justify-between gap-4"><dt class="text-muted">{{ t('usage.cacheDetails.uncached') }}</dt><dd class="tabular-nums text-highlighted">{{ number(breakdown.input) }}</dd></div>
            <div class="flex justify-between gap-4 border-t border-default pt-2"><dt class="text-default">{{ t('usage.cacheDetails.totalInput') }}</dt><dd class="tabular-nums font-medium text-highlighted">{{ number(breakdown.total) }}</dd></div>
          </dl>
          <p class="mt-3 border-t border-default pt-3 text-xs leading-relaxed text-muted">{{ t('usage.cacheDetails.formula') }}</p>
        </div>
      </template>
    </UPopover>
    <span v-else class="px-1 text-muted" :title="t('usage.cacheDetails.unavailable')">—</span>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { usageCacheBreakdown, type UsageCacheRateRow } from '@/utils/usageCacheRate'

const props = defineProps<{ row: UsageCacheRateRow }>()
const { t, locale } = useI18n()
const open = ref(false)
const breakdown = computed(() => usageCacheBreakdown(props.row))
const number = (value: number) => new Intl.NumberFormat(locale.value).format(value)
watch(() => props.row, () => { open.value = false })
</script>
