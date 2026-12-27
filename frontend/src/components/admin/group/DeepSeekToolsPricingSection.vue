<template>
  <div
    class="mt-4 border-t border-default pt-4"
    :data-testid="`${mode}-deepseek-tools-section`"
  >
    <div class="mb-2.5 flex items-center gap-1">
      <h4 class="text-sm font-medium text-highlighted">
        {{ t('admin.groups.explicitPricing.deepseekToolsTitle') }}
      </h4>
      <HelpTooltip
        trigger="auto"
        :aria-label="t('admin.groups.explicitPricing.deepseekToolsTitle')"
        width-class="w-72"
      >
        {{ t('admin.groups.explicitPricing.deepseekToolsHint') }}
      </HelpTooltip>
    </div>

    <div class="mb-4">
      <label class="inline-flex cursor-pointer items-center gap-2 text-sm text-default">
        <input
          v-model="toolRateIndependent"
          type="checkbox"
          class="rounded border-default accent-primary"
          :data-testid="`${mode}-tool-rate-independent`"
        />
        <span>{{ t('admin.groups.explicitPricing.toolRateIndependent') }}</span>
      </label>
    </div>

    <div v-if="toolRateIndependent" class="mb-4">
      <label class="input-label">
        {{ t('admin.groups.explicitPricing.toolRateMultiplier') }}
      </label>
      <input
        v-model.number="toolRateMultiplier"
        type="number"
        step="0.0001"
        min="0"
        placeholder="1"
        class="input"
        :data-testid="`${mode}-tool-rate-multiplier`"
      />
    </div>

    <div class="grid grid-cols-1 gap-3 md:grid-cols-3">
      <div>
        <label class="input-label">
          {{ t('admin.groups.explicitPricing.deepseekSearchPricePer1k') }}
        </label>
        <input
          v-model.number="searchPricePer1k"
          type="number"
          step="0.000001"
          min="0"
          class="input"
          :placeholder="t('admin.groups.explicitPricing.deepseekSearchPricePlaceholder')"
          :data-testid="`${mode}-search-price`"
        />
      </div>
      <div>
        <label class="input-label">
          {{ t('admin.groups.explicitPricing.deepseekFetchPricePer1k') }}
        </label>
        <input
          v-model.number="fetchPricePer1k"
          type="number"
          step="0.000001"
          min="0"
          class="input"
          :placeholder="t('admin.groups.explicitPricing.deepseekFetchPricePlaceholder')"
          :data-testid="`${mode}-fetch-price`"
        />
      </div>
      <div>
        <label class="input-label">
          {{ t('admin.groups.explicitPricing.ocrPricePer1kPages') }}
        </label>
        <input
          v-model.number="ocrPricePer1kPages"
          type="number"
          step="0.000001"
          min="0"
          class="input"
          :placeholder="t('admin.groups.explicitPricing.ocrPricePlaceholder')"
          :data-testid="`${mode}-ocr-price`"
        />
      </div>
      <div>
        <label class="input-label">
          {{ t('admin.groups.explicitPricing.deepseekTtsPerMillionChars') }}
        </label>
        <input
          v-model.number="audioTtsPricePerMillionChars"
          type="number"
          step="0.000001"
          min="0"
          class="input"
          :placeholder="t('admin.groups.explicitPricing.deepseekTtsPlaceholder')"
          :data-testid="`${mode}-deepseek-tts-price`"
        />
      </div>
      <div>
        <label class="input-label">
          {{ t('admin.groups.explicitPricing.deepseekAsrPerHour') }}
        </label>
        <input
          v-model.number="audioSttPricePerHour"
          type="number"
          step="0.000001"
          min="0"
          class="input"
          :placeholder="t('admin.groups.explicitPricing.deepseekAsrPlaceholder')"
          :data-testid="`${mode}-deepseek-asr-price`"
        />
      </div>
    </div>

    <!-- Live effective unit price preview -->
    <div
      class="mt-3.5 rounded-lg border border-default bg-elevated/50 p-3 text-xs text-default"
      :data-testid="`${mode}-deepseek-tool-preview`"
    >
      <div class="mb-2 font-medium text-highlighted">
        {{
          t('admin.groups.explicitPricing.deepseekToolPreviewTitle', {
            multiplier: formatDeepSeekToolAmount(deepSeekToolPreview.multiplier),
          })
        }}
      </div>
      <div class="grid grid-cols-1 gap-1.5 sm:grid-cols-2 md:grid-cols-3">
        <div
          v-for="item in deepSeekToolPreview.items"
          :key="item.model"
          class="flex items-center justify-between gap-2 rounded-md border border-default/70 bg-default/60 px-2.5 py-1.5"
          :data-testid="`${mode}-deepseek-preview-${item.model}`"
        >
          <span class="min-w-0 truncate font-medium text-default">
            {{ deepSeekToolShortLabels[item.model] }}
            <span
              v-if="item.inheritedFromSearch"
              class="ml-1 text-[11px] font-normal text-muted"
            >
              ({{ t('admin.groups.explicitPricing.deepseekToolPreviewInherited') }})
            </span>
            <span
              v-else-if="item.isDefault"
              class="ml-1 text-[11px] font-normal text-muted"
            >
              ({{ t('admin.groups.explicitPricing.deepseekToolPreviewDefault') }})
            </span>
          </span>
          <span class="shrink-0 font-mono tabular-nums text-highlighted">
            {{ formatDeepSeekToolPreviewValue(item) }}
          </span>
        </div>
      </div>
    </div>

    <!-- Dedicated search/fetch provider settings -->
    <div class="mt-4 grid grid-cols-1 gap-3 border-t border-default/60 pt-4 md:grid-cols-2">
      <div>
        <label class="input-label">
          {{ t('admin.groups.explicitPricing.searchProviderBaseUrl') }}
        </label>
        <input
          v-model="searchProviderBaseUrl"
          type="text"
          class="input"
          :placeholder="t('admin.groups.explicitPricing.searchProviderBaseUrlPlaceholder')"
          :data-testid="`${mode}-search-provider-url`"
        />
      </div>
      <div>
        <label class="input-label">
          {{ t('admin.groups.explicitPricing.searchProviderApiKey') }}
        </label>
        <input
          v-model="searchProviderApiKey"
          type="password"
          autocomplete="new-password"
          class="input"
          :placeholder="t('admin.groups.explicitPricing.searchProviderApiKeyPlaceholder')"
          :data-testid="`${mode}-search-provider-key`"
        />
        <template v-if="mode === 'edit'">
          <p
            v-if="searchProviderKeyConfigured && !clearSearchProviderKey"
            class="mt-1.5 text-xs text-success"
            data-testid="edit-search-provider-key-configured"
          >
            {{ t('admin.groups.explicitPricing.searchProviderApiKeyConfigured') }}
          </p>
          <label class="mt-1.5 inline-flex cursor-pointer items-center gap-2 text-xs text-muted">
            <input
              v-model="clearSearchProviderKey"
              type="checkbox"
              class="rounded border-default accent-primary"
              data-testid="edit-search-provider-key-clear"
            />
            <span>{{ t('admin.groups.explicitPricing.searchProviderApiKeyClear') }}</span>
          </label>
        </template>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import HelpTooltip from '@/components/common/HelpTooltip.vue'
import {
  DEEPSEEK_TOOL_SPECS,
  computeDeepSeekToolPreviews,
  formatDeepSeekToolAmount,
  type DeepSeekToolPreviewItem,
} from '@/utils/deepseekTools'

const props = defineProps<{
  mode: 'create' | 'edit'
  rateMultiplier: number | string | null | undefined
  searchProviderKeyConfigured?: boolean
}>()

const toolRateIndependent = defineModel<boolean>('toolRateIndependent', { required: true })
const toolRateMultiplier = defineModel<number>('toolRateMultiplier', { required: true })
const searchPricePer1k = defineModel<number | null>('searchPricePer1k', { required: true })
const fetchPricePer1k = defineModel<number | null>('fetchPricePer1k', { required: true })
const ocrPricePer1kPages = defineModel<number | null>('ocrPricePer1kPages', { required: true })
const audioTtsPricePerMillionChars = defineModel<number | null>('audioTtsPricePerMillionChars', {
  required: true,
})
const audioSttPricePerHour = defineModel<number | null>('audioSttPricePerHour', { required: true })
const searchProviderBaseUrl = defineModel<string>('searchProviderBaseUrl', { required: true })
const searchProviderApiKey = defineModel<string>('searchProviderApiKey', { required: true })
const clearSearchProviderKey = defineModel<boolean>('clearSearchProviderKey', { default: false })

const { t } = useI18n()

const deepSeekToolShortLabels: Record<DeepSeekToolPreviewItem['model'], string> = {
  'deepseek-tools-search': 'Search',
  'deepseek-tools-fetch': 'Fetch',
  'deepseek-tools-ocr': 'OCR',
  'deepseek-tools-tts': 'TTS',
  'deepseek-tools-asr': 'ASR',
}

const deepSeekToolPreview = computed(() =>
  computeDeepSeekToolPreviews({
    rate_multiplier: props.rateMultiplier,
    tool_rate_independent: toolRateIndependent.value,
    tool_rate_multiplier: toolRateMultiplier.value,
    search_price_per_1k: searchPricePer1k.value,
    fetch_price_per_1k: fetchPricePer1k.value,
    ocr_price_per_1k_pages: ocrPricePer1kPages.value,
    audio_tts_price_per_million_chars: audioTtsPricePerMillionChars.value,
    audio_stt_price_per_hour: audioSttPricePerHour.value,
  }),
)

function formatDeepSeekToolPreviewValue(item: DeepSeekToolPreviewItem): string {
  if (item.isFree) {
    return t('admin.groups.explicitPricing.deepseekToolPreviewFree')
  }
  const unit = t(`modelPlaza.table.${DEEPSEEK_TOOL_SPECS[item.model].unitKey}`)
  return `${formatDeepSeekToolAmount(item.effectiveUnitPrice)} ${unit}`
}
</script>
