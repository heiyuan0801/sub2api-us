<template>
  <div class="model-overview">
    <header class="overview-heading">
      <h3>{{ t('publicSite.modelDetail.overviewTitle') }}</h3>
      <p>{{ t('publicSite.modelDetail.overviewIntro') }}</p>
    </header>

    <div v-if="availableGroups.length" class="group-picker">
      <label :for="groupInputId" class="section-label">{{ t('publicSite.modelDetail.availableGroups') }}</label>
      <div class="group-field">
        <Select
          :id="groupInputId"
          :model-value="selectedGroup?.id"
          :options="groupOptions"
          :popup-container="popupContainer"
          data-testid="plaza-pricing-group"
          @update:model-value="selectGroup"
        />
        <GroupDisplayTags :tags="selectedGroup?.display_tags" :custom-tags="selectedGroup?.custom_display_tags" />
      </div>
    </div>

    <template v-if="selectedGroup && selectedModel && prices">
      <section class="price-summary" :aria-label="t('publicSite.modelDetail.pricingSummary')">
        <div class="price-heading">
          <h4>{{ t('publicSite.modelDetail.pricingSummary') }}</h4>
          <span class="billing-label">{{ billingLabel }}</span>
        </div>
        <dl v-if="selectedModel.pricing" class="price-columns" :class="{ 'single-price': prices.mode !== BILLING_MODE_TOKEN }">
          <template v-if="prices.mode === BILLING_MODE_TOKEN">
            <div v-for="item in tokenPrices" :key="item.key" class="price-item">
              <dt>{{ t(item.label) }}</dt>
              <dd>
                <PlazaPriceQuote :base-price="prices.base[item.key]" :price="prices[item.key]" :scale="1_000_000" :currency="prices.currency" />
                <span v-if="prices[item.key] != null" class="price-unit">{{ prices.currency === 'CNY' ? t('modelPlaza.table.unitPerMillionCny') : t('publicSite.modelDetail.perMillionTokens') }}</span>
              </dd>
            </div>
          </template>
          <div v-else class="price-item">
            <dt>
              {{ t(prices.mode === BILLING_MODE_VIDEO ? 'availableChannels.pricing.videoPrice' : 'publicSite.modelDetail.requestUnitPrice') }}<template v-if="prices.requestTierLabel"> · {{ prices.requestTierLabel }}</template>
            </dt>
            <dd>
              <PlazaPriceQuote :base-price="prices.officialRequest ?? prices.base.request" :price="prices.request" :currency="prices.currency" />
              <span v-if="prices.request != null" class="price-unit">{{ t(unitPriceSuffixKey(prices.mode, selectedModel.name)) }}</span>
            </dd>
          </div>
        </dl>
        <p v-else class="no-pricing">{{ t('publicSite.modelDetail.pricingUnavailable') }}</p>
        <p class="price-note">{{ t('publicSite.modelDetail.pricingSummaryHint') }}</p>
      </section>

      <section
        v-if="videoMeta"
        class="video-capabilities-card"
        data-testid="model-video-capabilities"
        :aria-label="t('modelPlaza.table.videoCapabilitiesTitle')"
      >
        <h4>{{ t('modelPlaza.table.videoCapabilitiesTitle') }}</h4>
        <dl class="video-capabilities-grid">
          <div v-if="videoMeta.durationRange" class="video-cap-item">
            <dt>{{ t('modelPlaza.table.videoDuration') }}</dt>
            <dd class="video-cap-value">{{ videoMeta.durationRange }}</dd>
          </div>
          <div v-if="videoMeta.resolutions.length" class="video-cap-item">
            <dt>{{ t('modelPlaza.table.videoResolutions') }}</dt>
            <dd class="video-cap-chips">
              <span v-for="res in videoMeta.resolutions" :key="res" class="video-res-chip">{{ res }}</span>
            </dd>
          </div>
          <div v-if="videoMeta.maxRefImages != null || videoMeta.refImagesNote" class="video-cap-item">
            <dt>{{ t('modelPlaza.table.videoRefImages') }}</dt>
            <dd>
              <span class="video-cap-value">
                {{ videoMeta.maxRefImages != null && videoMeta.maxRefImages > 0
                  ? t('modelPlaza.table.videoRefImagesLimit', { count: videoMeta.maxRefImages })
                  : t('modelPlaza.table.videoUnsupported') }}
              </span>
              <span v-if="videoMeta.refImagesNote" class="video-cap-note">{{ videoMeta.refImagesNote }}</span>
            </dd>
          </div>
          <div v-if="videoMeta.maxRefVideos != null || videoMeta.refVideosNote" class="video-cap-item">
            <dt>{{ t('modelPlaza.table.videoRefVideos') }}</dt>
            <dd>
              <span class="video-cap-value">
                {{ videoMeta.maxRefVideos != null && videoMeta.maxRefVideos > 0
                  ? t('modelPlaza.table.videoRefVideosLimit', { count: videoMeta.maxRefVideos })
                  : t('modelPlaza.table.videoUnsupported') }}
              </span>
              <span v-if="videoMeta.refVideosNote" class="video-cap-note">{{ videoMeta.refVideosNote }}</span>
            </dd>
          </div>
          <div v-if="videoMeta.maxRefAudios != null || videoMeta.refAudiosNote" class="video-cap-item">
            <dt>{{ t('modelPlaza.table.videoRefAudios') }}</dt>
            <dd>
              <span class="video-cap-value">
                {{ videoMeta.maxRefAudios != null && videoMeta.maxRefAudios > 0
                  ? t('modelPlaza.table.videoRefAudiosLimit', { count: videoMeta.maxRefAudios })
                  : t('modelPlaza.table.videoUnsupported') }}
              </span>
              <span v-if="videoMeta.refAudiosNote" class="video-cap-note">{{ videoMeta.refAudiosNote }}</span>
            </dd>
          </div>
          <div v-if="videoMeta.firstLastFrame != null || videoMeta.firstLastFrameNote" class="video-cap-item">
            <dt>{{ t('modelPlaza.table.videoFirstLastFrame') }}</dt>
            <dd>
              <span
                v-if="videoMeta.firstLastFrame != null"
                class="video-cap-badge"
                :class="videoMeta.firstLastFrame ? 'is-supported' : 'is-unsupported'"
              >
                {{ videoMeta.firstLastFrame ? t('modelPlaza.table.videoSupported') : t('modelPlaza.table.videoUnsupported') }}
              </span>
              <span v-if="videoMeta.firstLastFrameNote" class="video-cap-note">{{ videoMeta.firstLastFrameNote }}</span>
            </dd>
          </div>
          <div v-if="videoMeta.videoEditExtend != null || videoMeta.videoEditExtendNote" class="video-cap-item">
            <dt>{{ t('modelPlaza.table.videoEditExtend') }}</dt>
            <dd>
              <span
                v-if="videoMeta.videoEditExtend != null"
                class="video-cap-badge"
                :class="videoMeta.videoEditExtend ? 'is-supported' : 'is-unsupported'"
              >
                {{ videoMeta.videoEditExtend ? t('modelPlaza.table.videoSupported') : t('modelPlaza.table.videoUnsupported') }}
              </span>
              <span v-if="videoMeta.videoEditExtendNote" class="video-cap-note">{{ videoMeta.videoEditExtendNote }}</span>
            </dd>
          </div>
          <div v-if="videoMeta.refVideoBillingNote" class="video-cap-item video-cap-item--full">
            <dt>{{ t('modelPlaza.table.videoRefBilling') }}</dt>
            <dd class="video-cap-note">{{ videoMeta.refVideoBillingNote }}</dd>
          </div>
        </dl>
      </section>

      <section v-if="selectedGroup.description || selectedGroup.is_exclusive || selectedGroup.subscription_type === 'subscription'" class="group-information">
        <h4>{{ t('publicSite.modelDetail.groupInformation') }}</h4>
        <p v-if="selectedGroup.description" class="group-description">{{ selectedGroup.description }}</p>
        <div v-if="selectedGroup.is_exclusive || selectedGroup.subscription_type === 'subscription'" class="group-flags">
          <span v-if="selectedGroup.is_exclusive"><Icon name="lock" :size="13" aria-hidden="true" />{{ t('modelPlaza.badges.exclusive') }}</span>
          <span v-if="selectedGroup.subscription_type === 'subscription'"><Icon name="ticket" :size="13" aria-hidden="true" />{{ t('modelPlaza.badges.subscription') }}</span>
        </div>
      </section>

      <section class="full-pricing" :class="{ 'is-open': fullPricingOpen }">
        <UButton color="neutral" variant="ghost" class="pricing-toggle" :aria-expanded="fullPricingOpen" :aria-controls="pricingPanelId" @click="fullPricingOpen = !fullPricingOpen">
          <span><Icon name="filter" :size="17" aria-hidden="true" />{{ t('publicSite.modelDetail.fullPricing') }}</span>
          <span class="expand-icon"><Icon name="chevronDown" :size="17" class="details-chevron" aria-hidden="true" /></span>
        </UButton>
        <Transition name="pricing-expand">
          <div v-show="fullPricingOpen" :id="pricingPanelId" class="pricing-panel" :inert="!fullPricingOpen">
            <div class="pricing-panel-inner">
              <div class="full-pricing-content">
                <PlazaGroupSection :group="selectedGroup" prices-only />
              </div>
            </div>
          </div>
        </Transition>
      </section>
    </template>
    <p v-else class="empty-overview">{{ t('modelPlaza.detail.noModels') }}</p>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import GroupDisplayTags from '@/components/common/GroupDisplayTags.vue'
import Select, { type SelectRawValue } from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import type { ModelPlazaGroup, PlazaModel } from '@/api/modelPlaza'
import { BILLING_MODE_IMAGE, BILLING_MODE_TOKEN, BILLING_MODE_VIDEO } from '@/constants/channel'
import { isDeepSeekToolModel } from '@/utils/deepseekTools'
import { resolveVideoDisplayMetadata } from '@/utils/videoModels'
import PlazaGroupSection from './PlazaGroupSection.vue'
import { catalogPrices, groupsForPlazaModel, unitPriceSuffixKey } from './catalogPricing'
import PlazaPriceQuote from './PlazaPriceQuote.vue'

const props = defineProps<{ model: PlazaModel; groups: ModelPlazaGroup[]; popupContainer?: HTMLElement }>()
const { t, locale } = useI18n()
const groupId = defineModel<number>('groupId')
const pricingPanelId = useId()
const groupInputId = useId()
const fullPricingOpen = ref(false)
const availableGroups = computed(() => groupsForPlazaModel(props.groups, props.model))
const groupOptions = computed(() => availableGroups.value.map(group => ({ value: group.id, label: group.name })))
const selectedGroup = computed(() => availableGroups.value.find(group => group.id === groupId.value) ?? availableGroups.value[0])
watch(() => selectedGroup.value?.id, () => { fullPricingOpen.value = false })

function selectGroup(value: SelectRawValue) {
  if (typeof value === 'number') groupId.value = value
}

// Each group's matching model carries its own price, intervals and timed rules.
const selectedModel = computed(() => selectedGroup.value?.models[0])
const prices = computed(() => selectedGroup.value && selectedModel.value ? catalogPrices(selectedModel.value, selectedGroup.value) : null)
const videoMeta = computed(() => {
  const m = selectedModel.value
  if (!m) return undefined
  const isVideo =
    m.platform === 'video' ||
    selectedGroup.value?.platform === 'video' ||
    m.pricing?.billing_mode === BILLING_MODE_VIDEO ||
    Boolean(m.pricing?.video_metadata)
  if (!isVideo) return undefined
  return resolveVideoDisplayMetadata(m.name, m.pricing?.video_metadata, String(locale.value || 'zh'))
})
const tokenPrices = [
  { key: 'input', label: 'publicSite.market.input' },
  { key: 'output', label: 'publicSite.market.output' },
  { key: 'cache', label: 'publicSite.market.cache' },
] as const
const billingLabel = computed(() => {
  if (selectedModel.value && isDeepSeekToolModel(selectedModel.value.name)) {
    return t('modelPlaza.table.perTool')
  }
  switch (prices.value?.mode) {
    case BILLING_MODE_IMAGE: return t('publicSite.models.imageBilling')
    case BILLING_MODE_VIDEO: return t('publicSite.models.videoBilling')
    case BILLING_MODE_TOKEN: return t('publicSite.models.tokenBilling')
    default: return t('publicSite.models.requestBilling')
  }
})
</script>

<style scoped>
.model-overview { min-width: 0; max-width: 100%; color: var(--detail-ink, var(--ui-text-highlighted)); }
.overview-heading { margin-bottom: 25px; }
.overview-heading h3 { margin: 0; font-size: 1.5rem; line-height: 1.25; font-weight: 650; letter-spacing: -.045em; }
.overview-heading p { margin-top: 8px; color: var(--detail-muted, var(--ui-text-muted)); font-size: .82rem; line-height: 1.7; }
.group-picker { display: grid; gap: 6px; min-width: 0; margin-bottom: 22px; }
.section-label { color: var(--detail-muted, var(--ui-text-muted)); font-size: .78rem; font-weight: 550; }
.group-field { display: grid; justify-items: start; gap: 8px; min-width: 0; width: min(100%, 26rem); max-width: 100%; }
.price-heading { display: flex; align-items: center; flex-wrap: wrap; gap: 10px; margin-bottom: 12px; }
.price-heading h4, .group-information h4 { font-size: .83rem; font-weight: 600; }
.billing-label { padding: 3px 8px; border-radius: 7px; background: var(--detail-accent-soft, color-mix(in oklab, var(--ui-primary) 11%, var(--ui-bg))); color: var(--detail-muted, var(--ui-text-muted)); font-size: .67rem; }
.price-columns { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; }
.price-item { min-width: 0; padding: 24px 21px 22px; border: 1px solid var(--detail-border, var(--ui-border)); border-radius: calc(var(--ui-radius) * 3); background: var(--detail-card, var(--ui-bg)); box-shadow: none; }
.price-item dt { margin-bottom: 22px; color: var(--detail-muted); font-size: .74rem; }
.price-item dd { display: flex; flex-direction: column; gap: 10px; }
.price-item :deep(.quote-value) { font-size: clamp(1.65rem, 3vw, 2.25rem); line-height: 1.15; font-weight: 550; letter-spacing: -.055em; font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.price-item .price-unit { color: var(--detail-muted); font-size: .69rem; }
.single-price { grid-template-columns: minmax(0, 1fr); }
.single-price .price-item { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); align-items: center; }
.single-price .price-item dt { margin: 0; }
.single-price .price-item dd { text-align: right; }
.price-note { margin-top: 12px; color: var(--detail-muted); font-size: .71rem; line-height: 1.8; }
.no-pricing { padding: 32px 22px; border: 1px solid var(--detail-border); border-radius: 22px; background: var(--detail-card); color: var(--detail-muted); font-size: .88rem; }
.video-capabilities-card { margin-top: 20px; padding: 18px 20px; border: 1px solid var(--detail-border, var(--ui-border)); border-radius: 18px; background: var(--detail-card, var(--ui-bg)); }
.video-capabilities-card h4 { margin: 0 0 12px; font-size: .83rem; font-weight: 600; }
.video-capabilities-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px 16px; }
.video-cap-item { min-width: 0; display: flex; flex-direction: column; gap: 4px; }
.video-cap-item--full { grid-column: 1 / -1; padding-top: 8px; border-top: 1px solid var(--detail-border, var(--ui-border)); }
.video-cap-item dt { font-size: .72rem; color: var(--detail-muted, var(--ui-text-muted)); }
.video-cap-item dd { margin: 0; display: flex; flex-wrap: wrap; align-items: center; gap: 6px; font-size: .78rem; }
.video-cap-value { font-weight: 600; color: var(--detail-ink, var(--ui-text-highlighted)); }
.video-cap-note { font-size: .72rem; color: var(--detail-muted, var(--ui-text-muted)); line-height: 1.5; }
.video-cap-chips { display: flex; flex-wrap: wrap; gap: 5px; }
.video-res-chip { padding: 2px 7px; border-radius: 6px; background: var(--detail-subtle, var(--ui-bg-elevated)); font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: .72rem; font-weight: 600; }
.video-cap-badge { padding: 2px 8px; border-radius: 999px; font-size: .7rem; font-weight: 600; }
.video-cap-badge.is-supported { background: color-mix(in oklab, #10b981 14%, transparent); color: #059669; }
.video-cap-badge.is-unsupported { background: var(--detail-subtle, var(--ui-bg-elevated)); color: var(--detail-muted, var(--ui-text-muted)); }
.group-information { margin-top: 22px; padding: 20px 22px; border-radius: 18px; background: var(--detail-accent-soft); }
.group-description { margin-top: 8px; font-size: .78rem; line-height: 1.9; color: var(--detail-muted); white-space: pre-line; overflow-wrap: anywhere; }
.group-flags { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 12px; }
.group-flags span { display: inline-flex; align-items: center; gap: 5px; padding: 4px 9px; border-radius: 20px; background: var(--detail-card); font-size: .69rem; }
.full-pricing { margin-top: 16px; border: 1px solid var(--detail-border); border-radius: 20px; background: var(--detail-card); }
.pricing-toggle { display: flex; justify-content: space-between; align-items: center; gap: 12px; width: 100%; height: auto; min-height: 56px; padding: 10px 20px; border-radius: inherit; color: var(--detail-ink); font-weight: 550; text-align: left; }
.pricing-toggle > span { display: flex; align-items: center; gap: 9px; min-width: 0; white-space: normal; }
.expand-icon { flex: none; justify-content: center; width: 30px; height: 30px; border-radius: 50%; background: var(--detail-subtle); transition: background-color 180ms; }
.pricing-toggle:hover .expand-icon { background: var(--detail-accent-soft); }
.details-chevron { transition: transform 260ms cubic-bezier(.22, 1, .36, 1); }
.is-open .details-chevron { transform: rotate(180deg); }
.pricing-panel { display: grid; grid-template-rows: 1fr; }
.pricing-panel-inner { min-height: 0; overflow: hidden; }
.pricing-expand-enter-active, .pricing-expand-leave-active { transition: grid-template-rows 320ms cubic-bezier(.22, 1, .36, 1), opacity 220ms ease; }
.pricing-expand-enter-from, .pricing-expand-leave-to { grid-template-rows: 0fr; opacity: 0; }
.full-pricing-content { max-width: 100%; overflow-x: auto; padding: 0 15px 15px; }
.full-pricing-content :deep(section) { border-radius: 13px; border-color: var(--detail-border); background: var(--detail-card); box-shadow: none; }
.full-pricing-content :deep(.plaza-pricing-table) { --plaza-accent: var(--detail-ink) !important; --pz-bg: transparent; --pz-bg-hover: var(--detail-subtle); }
.empty-overview { padding: 36px 22px; border-radius: 22px; background: var(--detail-accent-soft); color: var(--detail-muted); font-size: .86rem; }
.pricing-toggle:focus-visible { outline: 2px solid var(--detail-ink); outline-offset: 3px; }
@media (max-width: 600px) {
  .overview-heading h3 { font-size: 1.4rem; }
  .video-capabilities-grid { grid-template-columns: minmax(0, 1fr); }
  .price-columns { gap: 9px; grid-template-columns: minmax(0, 1fr); }
  .price-item { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1.2fr); gap: 8px; align-items: center; padding: 14px; border-radius: 14px; }
  .price-item dt { margin-bottom: 0; }
  .price-item dd { gap: 4px; text-align: right; }
  .price-item :deep(.quote-value) { font-size: clamp(1.2rem, 5vw, 1.7rem); }
  .group-information { padding: 18px; }
  .pricing-toggle { padding-inline: 17px; }
  .full-pricing-content { padding: 0 8px 8px; }
}
@media (prefers-reduced-motion: reduce) {
  .details-chevron, .expand-icon, .pricing-expand-enter-active, .pricing-expand-leave-active { transition: none; }
}
</style>
