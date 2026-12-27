<template>
  <span class="plaza-price-quote">
    <span v-if="showComparison" class="quote-original">
      {{ t('publicSite.market.originalPrice') }}
      <span :class="{ 'quote-discounted-original': discounted }">{{ original }}</span>
    </span>
    <span class="quote-current">
      <span v-if="showComparison" class="quote-label">{{ t(discounted ? 'publicSite.market.discountedPrice' : 'publicSite.market.appliedPrice') }}</span>
      <strong class="quote-value">{{ current }}</strong>
      <span
        v-if="savingsPercent != null"
        class="quote-savings"
        data-testid="quote-savings-badge"
      >
        {{ savingsBadgeText }}
      </span>
    </span>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatSavePercent } from '@/features/overseas/growthCopy'
import { computeSavingsPercent, formatCatalogPrice } from './catalogPricing'

const props = withDefaults(defineProps<{
  basePrice: number | null
  price: number | null
  scale?: number
  currency?: string | null
}>(), { scale: 1, currency: undefined })
const i18n = useI18n()
const { t } = i18n
const original = computed(() => formatCatalogPrice(props.basePrice, props.scale, props.currency))
const current = computed(() => formatCatalogPrice(props.price, props.scale, props.currency))
const showComparison = computed(() => props.basePrice != null && props.price != null && original.value !== current.value)
const discounted = computed(() => props.basePrice != null && props.price != null && props.price < props.basePrice)
const savingsPercent = computed(() =>
  showComparison.value && discounted.value
    ? computeSavingsPercent(props.basePrice, props.price)
    : null
)
const savingsBadgeText = computed(() =>
  savingsPercent.value != null
    ? formatSavePercent(i18n.locale, savingsPercent.value)
    : ''
)
</script>

<style scoped>
.plaza-price-quote { display: inline-block; max-width: 100%; vertical-align: baseline; font-variant-numeric: tabular-nums; }
.quote-original, .quote-label {
  color: var(--detail-muted, var(--muted, var(--ui-text-muted)));
  font-family: var(--font-sans, inherit);
  font-size: 11px;
  font-weight: 500;
  letter-spacing: normal;
  line-height: 1.4;
}
.quote-original { display: block; margin-bottom: 3px; }
.quote-discounted-original { text-decoration: line-through; }
.quote-current { display: inline-flex; flex-wrap: wrap; align-items: baseline; gap: 3px 5px; }
.quote-value { font-weight: inherit; font-variant-numeric: tabular-nums; }
.quote-savings {
  display: inline-flex;
  align-items: center;
  padding: 1px 6px;
  border-radius: 999px;
  background: color-mix(in oklab, var(--detail-success, var(--ui-success)) 13%, transparent);
  color: var(--detail-success, var(--ui-success));
  font-family: var(--font-sans, inherit);
  font-size: 10.5px;
  font-weight: 600;
  letter-spacing: normal;
  line-height: 1.45;
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
}
</style>
