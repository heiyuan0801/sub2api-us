<template>
  <div class="model-detail-page min-h-screen flex flex-col overflow-x-hidden">
    <PublicSiteHeader />

    <main class="model-detail-main flex-1 min-w-0 w-full">
      <div class="model-detail-shell min-w-0 w-full">
        <!-- Breadcrumb -->
        <nav
          class="model-breadcrumb min-w-0"
          data-testid="model-detail-breadcrumb"
          :aria-label="t('publicSite.modelPage.breadcrumbLabel')"
        >
          <ol>
            <li>
              <RouterLink
                :to="homePath"
                @pointerenter="prefetchPath(homePath)"
                @focus="prefetchPath(homePath)"
              >{{ t('publicSite.market.home') }}</RouterLink>
            </li>
            <li aria-hidden="true" class="crumb-sep"><UIcon name="i-kubai-chevron-right" class="size-3.5" aria-hidden="true" /></li>
            <li>
              <RouterLink
                :to="catalogPath"
                @pointerenter="prefetchPath(catalogPath)"
                @focus="prefetchPath(catalogPath)"
              >{{ t('publicSite.modelPage.breadcrumbPricing') }}</RouterLink>
            </li>
            <template v-if="matchedModel && providerHubPath">
              <li aria-hidden="true" class="crumb-sep"><UIcon name="i-kubai-chevron-right" class="size-3.5" aria-hidden="true" /></li>
              <li>
                <RouterLink
                  :to="providerHubPath"
                  data-testid="model-detail-provider-hub-link"
                  @pointerenter="prefetchPath(providerHubPath)"
                  @focus="prefetchPath(providerHubPath)"
                >{{ providerHubLabel }}</RouterLink>
              </li>
            </template>
            <li aria-hidden="true" class="crumb-sep"><UIcon name="i-kubai-chevron-right" class="size-3.5" aria-hidden="true" /></li>
            <li aria-current="page" class="crumb-current">
              {{ matchedModel?.name || requestedModelId }}
            </li>
          </ol>
        </nav>

        <!-- Loading State (reserves hero + pricing card heights for zero CLS) -->
        <div
          v-if="loading"
          data-testid="model-detail-loading"
          class="model-loading-shell"
          role="status"
          aria-live="polite"
        >
          <span class="sr-only">{{ t('common.loading') }}</span>
          <div class="model-hero-card" aria-hidden="true">
            <div class="model-hero-top">
              <div class="model-hero-brand model-skeleton-pulse" />
              <div class="model-hero-copy space-y-3">
                <div class="flex flex-wrap gap-2">
                  <span class="model-skeleton-bar h-6 w-24 rounded-full" />
                  <span class="model-skeleton-bar h-6 w-28 rounded-full" />
                  <span class="model-skeleton-bar h-6 w-32 rounded-full" />
                </div>
                <div class="model-skeleton-bar h-9 w-3/4 rounded-lg" />
                <div class="model-skeleton-bar h-4 w-full max-w-xl rounded" />
                <div class="model-skeleton-bar h-4 w-4/5 max-w-lg rounded" />
              </div>
            </div>
            <div class="model-hero-ctas">
              <span class="model-skeleton-bar h-[42px] w-40 rounded-[10px]" />
              <span class="model-skeleton-bar h-[42px] w-32 rounded-[10px]" />
              <span class="model-skeleton-bar h-[42px] w-36 rounded-[10px]" />
            </div>
          </div>
          <div class="model-section-card model-pricing-skeleton" aria-hidden="true">
            <div class="model-skeleton-bar mb-5 h-6 w-48 rounded" />
            <div class="model-skeleton-grid">
              <div v-for="tile in 6" :key="`model-price-skel-${tile}`" class="model-skeleton-tile">
                <div class="model-skeleton-bar h-3.5 w-20 rounded" />
                <div class="model-skeleton-bar mt-2.5 h-5 w-28 rounded" />
              </div>
            </div>
          </div>
        </div>

        <!-- Load Error State -->
        <section
          v-else-if="loadFailed"
          data-testid="model-detail-error"
          class="model-state-card"
          role="alert"
        >
          <UIcon name="i-kubai-circle-alert" class="state-icon size-7" aria-hidden="true" />
          <h1>{{ t('publicSite.modelPage.loadErrorTitle') }}</h1>
          <p>{{ t('publicSite.modelPage.loadErrorDescription') }}</p>
          <div class="state-actions">
            <button type="button" class="cta-btn cta-primary" @click="loadCatalog(true)">
              {{ t('publicSite.performance.retry') }}
            </button>
            <RouterLink :to="catalogPath" class="cta-btn cta-outline">
              {{ t('publicSite.modelPage.backToCatalog') }}
            </RouterLink>
          </div>
        </section>

        <!-- Not Found Fallback -->
        <section
          v-else-if="!matchedModel || !bestOffer"
          data-testid="model-detail-not-found"
          class="model-state-card"
        >
          <UIcon name="i-kubai-search-x" class="state-icon size-7" aria-hidden="true" />
          <h1>{{ t('publicSite.modelPage.notFoundTitle') }}</h1>
          <p>{{ t('publicSite.modelPage.notFoundDescription', { model: requestedModelId }) }}</p>
          <div class="state-actions">
            <RouterLink :to="catalogPath" class="cta-btn cta-primary">
              {{ t('publicSite.modelPage.backToCatalog') }}
            </RouterLink>
            <RouterLink :to="homePath" class="cta-btn cta-outline">
              {{ t('publicSite.modelPage.backToHome') }}
            </RouterLink>
          </div>
        </section>

        <!-- Matched Model Detail Content -->
        <template v-else>
          <!-- Hero Header + Conversion CTAs -->
          <header class="model-hero-card min-w-0 max-w-full">
            <div class="model-hero-top min-w-0">
              <div class="model-hero-brand">
                <PlatformIcon :platform="matchedModel.platform as GroupPlatform" size="lg" aria-hidden="true" />
              </div>
              <div class="model-hero-copy min-w-0">
                <div class="model-hero-badges">
                  <span class="badge-provider" data-testid="model-detail-provider">
                    {{ providerName }}
                  </span>
                  <span class="badge-billing">{{ billingLabel }}</span>
                  <span v-if="dynamicPricing" class="badge-dynamic">
                    {{ t('publicSite.modelDetail.dynamicBilling') }}
                  </span>
                  <span
                    v-if="savePercent != null"
                    class="badge-savings"
                    data-testid="model-detail-save-badge"
                  >
                    {{ t('publicSite.modelPage.saveVsOfficial', { percent: savePercent }) }}
                  </span>
                </div>

                <div class="model-title-row min-w-0">
                  <h1 data-testid="model-detail-heading" class="min-w-0 break-words">
                    {{ t('publicSite.modelPage.heading', { model: matchedModel.name }) }}
                  </h1>
                  <button
                    type="button"
                    class="copy-chip max-w-full min-w-0"
                    :class="{ 'is-copied': copiedKey === 'model' }"
                    :aria-label="copiedKey === 'model' ? t('common.copied') : t('publicSite.models.copyNameLabel', { model: matchedModel.name })"
                    :title="t('publicSite.models.copyName')"
                    @click="copyValue(matchedModel.name, 'model')"
                  >
                    <UIcon v-if="copiedKey === 'model'" name="i-kubai-check" class="size-[15px] shrink-0" aria-hidden="true" />
                    <UIcon v-else name="i-kubai-copy" class="size-[15px] shrink-0" aria-hidden="true" />
                    <span class="min-w-0 break-all">{{ matchedModel.name }}</span>
                  </button>
                </div>

                <p class="model-hero-subtitle">
                  {{ t('publicSite.modelPage.subtitle', { model: matchedModel.name, provider: providerName }) }}
                </p>

                <div
                  v-if="capabilityItems.length"
                  class="model-capabilities"
                  data-testid="model-detail-capabilities"
                  :aria-label="growthCopy.modelPlaza.capabilitiesTitle"
                >
                  <span class="capabilities-label">{{ growthCopy.modelPlaza.capabilitiesTitle }}</span>
                  <ul class="capabilities-list">
                    <li
                      v-for="cap in capabilityItems"
                      :key="cap.id"
                      :data-testid="`model-capability-${cap.id}`"
                      class="capability-chip"
                    >
                      <UIcon :name="cap.icon" class="capability-icon size-3 shrink-0" aria-hidden="true" />
                      <span>{{ cap.label }}</span>
                    </li>
                  </ul>
                </div>
              </div>
            </div>

            <!-- Direct Conversion CTAs -->
            <div class="model-hero-ctas" data-testid="model-detail-ctas">
              <RouterLink
                to="/playground"
                class="cta-btn cta-primary"
                data-testid="cta-playground"
                @pointerenter="prefetchPath('/playground')"
                @focus="prefetchPath('/playground')"
              >
                <UIcon name="i-kubai-play" class="size-[15px] shrink-0" aria-hidden="true" />
                <span>{{ t('publicSite.modelPage.ctaPlayground') }}</span>
              </RouterLink>
              <RouterLink
                to="/keys"
                class="cta-btn cta-secondary"
                data-testid="cta-get-key"
                @pointerenter="prefetchPath('/keys')"
                @focus="prefetchPath('/keys')"
              >
                <UIcon name="i-kubai-key" class="size-[15px] shrink-0" aria-hidden="true" />
                <span>{{ t('publicSite.modelPage.ctaGetKey') }}</span>
              </RouterLink>
              <RouterLink
                :to="quickstartPath"
                class="cta-btn cta-outline"
                data-testid="cta-quickstart"
                @pointerenter="prefetchPath(quickstartPath)"
                @focus="prefetchPath(quickstartPath)"
              >
                <UIcon name="i-lucide-book-open" class="size-[15px] shrink-0" aria-hidden="true" />
                <span>{{ t('publicSite.modelPage.ctaQuickstart') }}</span>
                <UIcon name="i-kubai-arrow-right" class="size-3.5 shrink-0" aria-hidden="true" />
              </RouterLink>
            </div>
          </header>

          <!-- Pricing & Group Offers -->
          <section class="model-section-card min-w-0 max-w-full" aria-labelledby="model-pricing-heading">
            <h2 id="model-pricing-heading" class="section-title">
              {{ t('publicSite.modelPage.pricingSectionTitle') }}
            </h2>

            <PlazaModelOverview
              v-model:group-id="selectedGroupId"
              :model="matchedModel"
              :groups="matchedGroups"
            />

            <!-- All Group Offers Table (when multiple groups carry this model) -->
            <div v-if="matchedOffers.length > 1" class="offers-comparison min-w-0 max-w-full" data-testid="model-detail-offers">
              <div class="offers-header">
                <h3>{{ t('publicSite.modelPage.offersTableTitle') }}</h3>
                <p class="break-words">{{ t('publicSite.modelPage.offersTableHint', { model: matchedModel.name }) }}</p>
              </div>
              <div class="offers-table-scroll w-full max-w-full overflow-x-auto">
                <table class="offers-table">
                  <thead>
                    <tr>
                      <th scope="col">{{ t('publicSite.models.group') }}</th>
                      <template v-if="bestOffer.prices.mode === BILLING_MODE_TOKEN">
                        <th scope="col" class="num">{{ t('publicSite.market.input') }} <small>{{ t('publicSite.modelDetail.perMillionTokens') }}</small></th>
                        <th scope="col" class="num">{{ t('publicSite.market.output') }} <small>{{ t('publicSite.modelDetail.perMillionTokens') }}</small></th>
                        <th scope="col" class="num">{{ t('publicSite.market.cache') }} <small>{{ t('publicSite.modelDetail.perMillionTokens') }}</small></th>
                      </template>
                      <th v-else scope="col" class="num">{{ t('publicSite.market.unitPrice') }}</th>
                      <th scope="col" class="num">{{ t('publicSite.models.rate') }}</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="offer in matchedOffers" :key="offer.group.id">
                      <th scope="row">
                        <button
                          type="button"
                          class="offer-group-select break-words"
                          :class="{ 'is-selected': selectedGroupId === offer.group.id }"
                          @click="selectedGroupId = offer.group.id"
                        >
                          {{ offer.group.name }}
                        </button>
                      </th>
                      <template v-if="bestOffer.prices.mode === BILLING_MODE_TOKEN">
                        <td class="num">
                          <PlazaPriceQuote :base-price="offer.prices.base.input" :price="offer.prices.input" :scale="1_000_000" />
                        </td>
                        <td class="num">
                          <PlazaPriceQuote :base-price="offer.prices.base.output" :price="offer.prices.output" :scale="1_000_000" />
                        </td>
                        <td class="num">
                          <PlazaPriceQuote :base-price="offer.prices.base.cache" :price="offer.prices.cache" :scale="1_000_000" />
                        </td>
                      </template>
                      <td v-else class="num">
                        <PlazaPriceQuote :base-price="offer.prices.base.request" :price="offer.prices.request" />
                        <small v-if="offer.prices.request != null" class="unit-suffix">{{ t(unitPriceSuffixKey(offer.prices.mode)) }}</small>
                      </td>
                      <td class="num mono">{{ offer.rate }}x</td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </section>

          <!-- Live Performance & Availability -->
          <section class="model-section-card min-w-0 max-w-full" aria-labelledby="model-performance-heading">
            <h2 id="model-performance-heading" class="section-title">
              {{ t('publicSite.modelPage.performanceSectionTitle') }}
            </h2>
            <PlazaModelPerformance
              :model="matchedModel.name"
              :platform="matchedModel.platform"
              :initial-group-id="selectedGroupId ?? null"
            />
          </section>

          <!-- Quick API Setup -->
          <section class="model-section-card min-w-0 max-w-full" aria-labelledby="model-api-heading">
            <div class="section-header-row min-w-0">
              <div class="min-w-0">
                <h2 id="model-api-heading" class="section-title">
                  {{ t('publicSite.modelPage.apiSectionTitle') }}
                </h2>
                <p class="section-subtitle">{{ t('publicSite.modelPage.apiSectionSubtitle') }}</p>
              </div>
              <RouterLink :to="apiDocsPath" class="inline-docs-link">
                <span>{{ t('publicSite.nav.apiDocs') }}</span>
                <UIcon name="i-kubai-arrow-up-right" class="size-[15px] shrink-0" aria-hidden="true" />
              </RouterLink>
            </div>

            <dl class="api-fields min-w-0">
              <div class="api-field min-w-0">
                <dt>{{ t('publicSite.modelDetail.modelId') }}</dt>
                <dd class="min-w-0">
                  <code class="min-w-0 break-all">{{ matchedModel.name }}</code>
                  <button
                    type="button"
                    class="icon-copy-btn"
                    :aria-label="copiedKey === 'api-model' ? t('common.copied') : t('publicSite.modelDetail.copy', { item: t('publicSite.modelDetail.modelId') })"
                    @click="copyValue(matchedModel.name, 'api-model')"
                  >
                    <UIcon v-if="copiedKey === 'api-model'" name="i-kubai-check" class="size-[15px]" aria-hidden="true" />
                    <UIcon v-else name="i-kubai-copy" class="size-[15px]" aria-hidden="true" />
                  </button>
                </dd>
              </div>
              <div class="api-field min-w-0">
                <dt>{{ t('publicSite.modelDetail.apiBase') }}</dt>
                <dd class="min-w-0">
                  <code class="min-w-0 break-all">{{ gatewayV1Url }}</code>
                  <button
                    type="button"
                    class="icon-copy-btn"
                    :aria-label="copiedKey === 'api-base' ? t('common.copied') : t('publicSite.modelDetail.copy', { item: t('publicSite.modelDetail.apiBase') })"
                    @click="copyValue(gatewayV1Url, 'api-base')"
                  >
                    <UIcon v-if="copiedKey === 'api-base'" name="i-kubai-check" class="size-[15px]" aria-hidden="true" />
                    <UIcon v-else name="i-kubai-copy" class="size-[15px]" aria-hidden="true" />
                  </button>
                </dd>
              </div>
            </dl>

            <div class="api-snippet-box w-full max-w-full min-w-0">
              <div class="api-snippet-bar flex-wrap">
                <span class="api-snippet-label">
                  <UIcon name="i-kubai-terminal" class="size-3.5 shrink-0" aria-hidden="true" />
                  {{ t('publicSite.modelPage.curlExampleLabel') }}
                </span>
                <button
                  type="button"
                  class="snippet-copy-btn"
                  @click="copyValue(curlSnippet, 'curl')"
                >
                  <UIcon v-if="copiedKey === 'curl'" name="i-kubai-check" class="size-3.5" aria-hidden="true" />
                  <UIcon v-else name="i-kubai-copy" class="size-3.5" aria-hidden="true" />
                  <span>{{ copiedKey === 'curl' ? t('common.copied') : t('publicSite.modelPage.copyCurl') }}</span>
                </button>
              </div>
              <div class="w-full max-w-full overflow-x-auto" data-testid="model-detail-curl-scroll">
                <pre class="api-snippet-code"><code>{{ curlSnippet }}</code></pre>
              </div>
            </div>
          </section>

          <!-- Related Models Internal Link Mesh -->
          <section
            v-if="relatedModels.length"
            class="model-section-card min-w-0 max-w-full"
            data-testid="model-detail-related"
            aria-labelledby="related-models-heading"
          >
            <div class="section-header-row min-w-0">
              <div class="min-w-0">
                <h2 id="related-models-heading" class="section-title">
                  {{ t('publicSite.modelPage.relatedTitle') }}
                </h2>
                <p class="section-subtitle">
                  {{ t('publicSite.modelPage.relatedSubtitle', { siteName }) }}
                </p>
              </div>
              <RouterLink :to="catalogPath" class="inline-docs-link">
                <span>{{ t('publicSite.modelPage.backToCatalog') }}</span>
                <UIcon name="i-kubai-arrow-right" class="size-[15px] shrink-0" aria-hidden="true" />
              </RouterLink>
            </div>

            <div class="related-grid">
              <RouterLink
                v-for="item in relatedModels"
                :key="item.key"
                :to="modelDetailPath(item.model.name)"
                class="related-card"
                data-testid="related-model-link"
                @pointerenter="prefetchPath(modelDetailPath(item.model.name))"
                @focus="prefetchPath(modelDetailPath(item.model.name))"
              >
                <div class="related-card-top">
                  <span class="related-brand">
                    <PlatformIcon :platform="item.model.platform as GroupPlatform" size="sm" aria-hidden="true" />
                  </span>
                  <div class="related-identity">
                    <strong class="related-name">{{ item.model.name }}</strong>
                    <span class="related-provider">{{ platformLabel(item.model.platform) }}</span>
                  </div>
                </div>
                <div class="related-price">
                  <template v-if="item.prices.mode === BILLING_MODE_TOKEN">
                    <PlazaPriceQuote :base-price="item.prices.base.input" :price="item.prices.input" :scale="1_000_000" />
                    <small v-if="item.prices.input != null">/M</small>
                  </template>
                  <template v-else>
                    <PlazaPriceQuote :base-price="item.prices.base.request" :price="item.prices.request" />
                    <small v-if="item.prices.request != null">{{ t(unitPriceSuffixKey(item.prices.mode)) }}</small>
                  </template>
                </div>
              </RouterLink>
            </div>
          </section>
        </template>
      </div>
    </main>

    <PublicSiteFooter />
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import PublicSiteHeader from '@/components/public/PublicSiteHeader.vue'
import PublicSiteFooter from '@/components/public/PublicSiteFooter.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import PlazaModelOverview from '@/components/modelPlaza/PlazaModelOverview.vue'
import PlazaPriceQuote from '@/components/modelPlaza/PlazaPriceQuote.vue'
import {
  catalogPrices,
  computeSavingsPercent,
  formatCatalogPrice,
  groupsForPlazaModel,
  inferModelCapabilities,
  modelRate,
  unitPriceSuffixKey,
  type ModelCapabilityId,
} from '@/components/modelPlaza/catalogPricing'
import { getModelPlaza, type ModelPlazaGroup, type ModelPlazaResponse, type PlazaModel } from '@/api/modelPlaza'
import { buildGatewayUrl } from '@/api/url'
import { BILLING_MODE_IMAGE, BILLING_MODE_TOKEN, BILLING_MODE_VIDEO } from '@/constants/channel'
import { getGrowthCopy } from '@/features/overseas/growthCopy'
import { isLocaleCode, localizedPublicPath } from '@/i18n/localeConfig'
import { useClipboard } from '@/composables/useClipboard'
import { prefetchPath } from '@/composables/useRoutePrefetch'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useOptionalPublicCacheStore } from '@/stores/publicCache'
import type { GroupPlatform } from '@/types'
import { platformLabel } from '@/utils/platformColors'
import { providerHubDisplayName, providerPricingPath } from '@/utils/providerPricing'
import {
  indexablePublicQuery,
  writePageHead,
  type ModelPriceSpecificationSeo,
  type ModelProductSeo,
} from '@/utils/publicSeo'

const PlazaModelPerformance = defineAsyncComponent(() => import('@/components/modelPlaza/PlazaModelPerformance.vue'))

const { t, locale } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const authStore = useAuthStore()
const publicCache = useOptionalPublicCacheStore()
const { copyToClipboard } = useClipboard()
const growthCopy = computed(() => getGrowthCopy(locale))

const initialCached = publicCache?.peekModelPlaza(locale.value) ?? null
const data = ref<ModelPlazaResponse | null>(initialCached)
const loading = ref(!initialCached)
const loadFailed = ref(false)
const selectedGroupId = ref<number | undefined>(undefined)
const copiedKey = ref<string | null>(null)
let copyReset: ReturnType<typeof setTimeout> | undefined
let currentRequest: AbortController | undefined

const viewer = computed(() => (authStore.isAuthenticated ? authStore.user?.id ?? true : null))
const settings = computed(() => appStore.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || appStore.siteName.trim() || 'Sub2API')

const requestedModelId = computed(() => {
  const raw = route.params.modelId
  const joined = Array.isArray(raw) ? raw.join('/') : typeof raw === 'string' ? raw : ''
  try {
    return decodeURIComponent(joined).trim()
  } catch {
    return joined.trim()
  }
})

const homePath = computed(() => localizedPublicPath('/home', locale.value))
const catalogPath = computed(() => localizedPublicPath('/model-plaza', locale.value))
const quickstartPath = computed(() => localizedPublicPath('/quickstart', locale.value))
const apiDocsPath = computed(() => localizedPublicPath('/docs/api', locale.value))
const providerHubPath = computed(() =>
  matchedModel.value?.platform ? providerPricingPath(matchedModel.value.platform, locale.value) : ''
)
const providerHubLabel = computed(() =>
  matchedModel.value?.platform
    ? providerHubDisplayName(matchedModel.value.platform, platformLabel(matchedModel.value.platform))
    : ''
)

function modelDetailPath(modelName: string) {
  return localizedPublicPath(`/models/${encodeURIComponent(modelName)}`, locale.value)
}

interface MatchedOffer {
  group: ModelPlazaGroup
  model: PlazaModel
  prices: ReturnType<typeof catalogPrices>
  rate: number
}

const groups = computed(() => data.value?.groups ?? [])

const matchedOffers = computed<MatchedOffer[]>(() => {
  const target = requestedModelId.value
  if (!target || !groups.value.length) return []

  const exact: MatchedOffer[] = []
  const insensitive: MatchedOffer[] = []
  const targetLower = target.toLowerCase()

  for (const group of groups.value) {
    for (const model of group.models) {
      const offer: MatchedOffer = {
        group,
        model,
        prices: catalogPrices(model, group),
        rate: modelRate(model, group),
      }
      if (model.name === target) {
        exact.push(offer)
      } else if (model.name.toLowerCase() === targetLower) {
        insensitive.push(offer)
      }
    }
  }

  const chosen = exact.length ? exact : insensitive
  if (!chosen.length) return []

  chosen.sort((a, b) => a.rate - b.rate || a.group.name.localeCompare(b.group.name))
  const primaryPlatform = chosen[0].model.platform
  const primaryName = chosen[0].model.name
  return chosen.filter(item => item.model.platform === primaryPlatform && item.model.name === primaryName)
})

const bestOffer = computed(() => matchedOffers.value[0] ?? null)
const matchedModel = computed(() => bestOffer.value?.model ?? null)
const matchedGroups = computed(() => {
  if (!matchedModel.value) return []
  const allowedOrder = new Map(matchedOffers.value.map((offer, index) => [offer.group.id, index]))
  return groupsForPlazaModel(groups.value, matchedModel.value).sort(
    (a, b) => (allowedOrder.get(a.id) ?? 999) - (allowedOrder.get(b.id) ?? 999),
  )
})

watch(
  bestOffer,
  (offer) => {
    selectedGroupId.value = offer?.group.id
  },
  { immediate: true },
)

const providerName = computed(() => (matchedModel.value ? platformLabel(matchedModel.value.platform) : ''))

const dynamicPricing = computed(() =>
  matchedGroups.value.some(group =>
    group.peak_rate_enabled || group.models.some(model => Boolean(model.time_pricing?.periods.length)),
  ),
)

const billingLabel = computed(() => {
  if (dynamicPricing.value) return t('publicSite.modelDetail.dynamicBilling')
  switch (matchedModel.value?.pricing?.billing_mode) {
    case BILLING_MODE_IMAGE:
      return t('publicSite.models.imageBilling')
    case BILLING_MODE_VIDEO:
      return t('publicSite.models.videoBilling')
    case 'per_request':
      return t('publicSite.models.requestBilling')
    default:
      return t('publicSite.models.tokenBilling')
  }
})

const savePercent = computed<number | null>(() => {
  const offer = bestOffer.value
  if (!offer) return null
  if (offer.prices.mode === BILLING_MODE_TOKEN) {
    return (
      computeSavingsPercent(offer.prices.base.input, offer.prices.input)
      ?? computeSavingsPercent(offer.prices.base.output, offer.prices.output)
    )
  }
  return computeSavingsPercent(offer.prices.base.request, offer.prices.request)
})

const CAPABILITY_ICONS: Record<ModelCapabilityId, string> = {
  streaming: 'i-kubai-radio',
  toolCalling: 'i-lucide-wrench',
  promptCaching: 'i-kubai-database',
  vision: 'i-kubai-eye',
  reasoning: 'i-kubai-brain',
}

const capabilityItems = computed(() => {
  if (!matchedModel.value) return []
  return inferModelCapabilities(matchedModel.value, matchedGroups.value).map(id => ({
    id,
    icon: CAPABILITY_ICONS[id],
    label: growthCopy.value.modelPlaza.capabilities[id],
  }))
})

const gatewayRoot = computed(() => {
  const configured = settings.value?.api_base_url?.trim()
  const raw = configured || buildGatewayUrl('')
  return raw.replace(/\/+$/, '').replace(/\/v1$/i, '')
})

const gatewayV1Url = computed(() => `${gatewayRoot.value}/v1`)

const curlSnippet = computed(() => {
  const modelName = matchedModel.value?.name || requestedModelId.value
  if (matchedModel.value?.platform === 'anthropic') {
    return `curl "${gatewayV1Url.value}/messages" \\
  -H "x-api-key: YOUR_API_KEY" \\
  -H "anthropic-version: 2023-06-01" \\
  -H "Content-Type: application/json" \\
  -d '{
    "model": ${JSON.stringify(modelName)},
    "max_tokens": 1024,
    "messages": [{"role": "user", "content": "Hello!"}]
  }'`
  }
  return `curl "${gatewayV1Url.value}/chat/completions" \\
  -H "Authorization: Bearer YOUR_API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "model": ${JSON.stringify(modelName)},
    "messages": [{"role": "user", "content": "Hello!"}]
  }'`
})

const relatedModels = computed(() => {
  const current = matchedModel.value
  if (!current || !groups.value.length) return []

  const dedup = new Map<string, { key: string; model: PlazaModel; prices: ReturnType<typeof catalogPrices>; rate: number }>()
  for (const group of groups.value) {
    for (const model of group.models) {
      if (model.name.toLowerCase() === current.name.toLowerCase()) continue
      const key = `${model.platform}:${model.name}`
      const rate = modelRate(model, group)
      const existing = dedup.get(key)
      if (!existing || rate < existing.rate) {
        dedup.set(key, { key, model, prices: catalogPrices(model, group), rate })
      }
    }
  }

  const all = [...dedup.values()]
  const sameProvider = all
    .filter(item => item.model.platform === current.platform)
    .sort((a, b) => a.model.name.localeCompare(b.model.name))
  const otherProviders = all
    .filter(item => item.model.platform !== current.platform)
    .sort((a, b) => a.model.name.localeCompare(b.model.name))

  return [...sameProvider, ...otherProviders].slice(0, 8)
})

function formatSchemaDecimal(value: number | null | undefined, scale = 1): string | undefined {
  if (value == null || !Number.isFinite(value) || value <= 0) return undefined
  const scaled = Number((value * scale).toPrecision(12))
  if (scaled >= 0.01) return scaled.toFixed(2)
  return scaled.toFixed(4).replace(/0+$/, '').replace(/\.$/, '')
}

function buildModelProductSeo(model: PlazaModel, offer: MatchedOffer, description: string): ModelProductSeo {
  const specs: ModelPriceSpecificationSeo[] = []
  let primaryPrice: string | undefined

  if (offer.prices.mode === BILLING_MODE_TOKEN) {
    const input = formatSchemaDecimal(offer.prices.input, 1_000_000)
    const output = formatSchemaDecimal(offer.prices.output, 1_000_000)
    const cache = formatSchemaDecimal(offer.prices.cache, 1_000_000)
    if (input) specs.push({ name: 'Input tokens', price: input, unitText: '1M tokens' })
    if (output) specs.push({ name: 'Output tokens', price: output, unitText: '1M tokens' })
    if (cache) specs.push({ name: 'Cache read tokens', price: cache, unitText: '1M tokens' })
    primaryPrice = input ?? output
  } else {
    const unitPrice = formatSchemaDecimal(offer.prices.request, 1)
    if (unitPrice) {
      primaryPrice = unitPrice
      const unitMeta =
        offer.prices.mode === BILLING_MODE_IMAGE
          ? { name: 'Per image', unitText: 'image' }
          : offer.prices.mode === BILLING_MODE_VIDEO
            ? { name: 'Per second', unitText: 'second' }
            : { name: 'Per request', unitText: 'request' }
      specs.push({ name: unitMeta.name, price: unitPrice, unitText: unitMeta.unitText })
    }
  }

  return {
    name: model.name,
    providerName: platformLabel(model.platform),
    description,
    ...(primaryPrice ? { primaryPrice } : {}),
    ...(specs.length ? { priceSpecs: specs } : {}),
  }
}

async function copyValue(value: string, key: string) {
  if (!(await copyToClipboard(value))) return
  if (copyReset) clearTimeout(copyReset)
  copiedKey.value = key
  copyReset = setTimeout(() => {
    copiedKey.value = null
  }, 2000)
}

async function loadCatalog(force = false) {
  currentRequest?.abort()
  const request = new AbortController()
  currentRequest = request
  const cached = !force ? (publicCache?.peekModelPlaza(locale.value) ?? null) : null
  if (cached) {
    data.value = cached
    loading.value = false
    loadFailed.value = false
  } else {
    loading.value = true
    loadFailed.value = false
  }
  try {
    const response = publicCache
      ? await publicCache.getModelPlaza({
          locale: locale.value,
          signal: request.signal,
          force,
          onUpdate: (fresh) => {
            if (!request.signal.aborted) {
              data.value = fresh
              loadFailed.value = false
            }
          },
        })
      : await getModelPlaza({ signal: request.signal })
    if (!request.signal.aborted) data.value = response
  } catch {
    if (!request.signal.aborted && !data.value) loadFailed.value = true
  } finally {
    if (!request.signal.aborted) loading.value = false
  }
}

watch(
  [locale, viewer],
  ([, account], previous) => {
    if (previous && previous[1] !== account) data.value = null
    void loadCatalog()
  },
  { immediate: true },
)

watch(
  [
    matchedModel,
    bestOffer,
    loading,
    loadFailed,
    locale,
    siteName,
    () => appStore.siteLogo,
    () => appStore.cachedPublicSettings,
    () => appStore.backendModeEnabled,
    () => route.fullPath,
  ],
  ([model, offer, busy, failed]) => {
    if (route.name !== 'ModelDetail' || busy) return
    const currentSiteName = siteName.value
    const restricted =
      appStore.backendModeEnabled
      || settings.value?.model_plaza_require_auth === true
      || settings.value?.model_plaza_enabled === false

    if (model && offer && !failed && !restricted && indexablePublicQuery(route.query)) {
      const pct = savePercent.value
      const pageTitle = pct != null
        ? t('publicSite.modelPage.seoTitleWithSavings', { model: model.name, percent: pct })
        : t('publicSite.modelPage.seoTitle', { model: model.name })

      const hasTokenPrices = offer.prices.mode === BILLING_MODE_TOKEN && offer.prices.input != null && offer.prices.output != null
      const description = hasTokenPrices
        ? pct != null
          ? t('publicSite.modelPage.seoDescriptionWithSavings', {
              model: model.name,
              provider: providerName.value,
              percent: pct,
              input: formatCatalogPrice(offer.prices.input, 1_000_000),
              output: formatCatalogPrice(offer.prices.output, 1_000_000),
            })
          : t('publicSite.modelPage.seoDescriptionWithPrice', {
              model: model.name,
              provider: providerName.value,
              input: formatCatalogPrice(offer.prices.input, 1_000_000),
              output: formatCatalogPrice(offer.prices.output, 1_000_000),
            })
        : t('publicSite.modelPage.seoDescription', {
            model: model.name,
            provider: providerName.value,
          })

      const activeLocale = isLocaleCode(locale.value) ? locale.value : undefined
      const urlLocale = isLocaleCode(route.query.lang) ? route.query.lang : undefined

      writePageHead({
        title: `${pageTitle} · ${currentSiteName}`,
        description,
        siteName: currentSiteName,
        siteLogo: appStore.siteLogo,
        supportEmail: settings.value?.support_email,
        supportDiscordUrl: settings.value?.support_discord_url,
        path: `/models/${encodeURIComponent(model.name)}`,
        type: 'WebPage',
        locale: activeLocale,
        urlLocale,
        translated: true,
        modelProduct: buildModelProductSeo(model, offer, description),
        noIndex: false,
      })
      return
    }

    const fallbackTitle = model
      ? `${t('publicSite.modelPage.seoTitle', { model: model.name })} · ${currentSiteName}`
      : `${t('publicSite.modelPage.notFoundTitle')} · ${currentSiteName}`

    writePageHead({
      title: fallbackTitle,
      siteName: currentSiteName,
      noIndex: true,
    })
  },
  { immediate: true, flush: 'post' },
)

onMounted(() => {
  if (!appStore.publicSettingsLoaded) {
    void appStore.fetchPublicSettings()
  }
})

onBeforeUnmount(() => {
  currentRequest?.abort()
  if (copyReset) clearTimeout(copyReset)
})
</script>

<style scoped>
.model-detail-page {
  --detail-bg: var(--app-page-bg);
  --detail-card: var(--ui-bg);
  --detail-ink: var(--ui-text-highlighted);
  --detail-text: var(--ui-text);
  --detail-muted: var(--ui-text-muted);
  --detail-border: var(--ui-border);
  --detail-border-muted: var(--ui-border-muted);
  --detail-border-accented: var(--ui-border-accented);
  --detail-subtle: var(--ui-bg-muted);
  --detail-elevated: var(--ui-bg-elevated);
  --detail-accent: var(--ui-primary);
  --detail-accent-soft: color-mix(in oklab, var(--ui-primary) 10%, var(--ui-bg));
  --detail-success: var(--ui-success);
  --detail-success-soft: color-mix(in oklab, var(--ui-success) 12%, transparent);
  --detail-warning: var(--ui-warning);
  --detail-warning-soft: color-mix(in oklab, var(--ui-warning) 12%, transparent);
  --detail-danger: var(--ui-error);
  --detail-danger-soft: color-mix(in oklab, var(--ui-error) 12%, transparent);
  background: var(--detail-bg);
  color: var(--detail-ink);
}
.model-detail-shell {
  width: 100%;
  max-width: 1180px;
  margin: 0 auto;
  padding: clamp(20px, 3.5vw, 40px) 20px 64px;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 20px;
}
.model-breadcrumb ol {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin: 0;
  padding: 0;
  list-style: none;
  font-size: 13px;
  color: var(--detail-muted);
}
.model-breadcrumb a {
  color: var(--detail-muted);
  transition: color 150ms;
}
.model-breadcrumb a:hover {
  color: var(--detail-accent);
  text-decoration: underline;
  text-underline-offset: 3px;
}
.crumb-sep {
  display: inline-flex;
  align-items: center;
  opacity: 0.6;
}
.crumb-current {
  color: var(--detail-ink);
  font-weight: 500;
  overflow-wrap: anywhere;
}

.model-hero-card,
.model-section-card,
.model-state-card {
  min-width: 0;
  max-width: 100%;
  border: 1px solid var(--detail-border);
  border-radius: var(--radius-card, 18px);
  background: var(--detail-card);
  box-shadow: none;
  padding: clamp(20px, 3vw, 32px);
}
.model-state-card {
  display: grid;
  place-items: center;
  text-align: center;
  gap: 12px;
  min-height: 280px;
}
.model-state-card h1 {
  margin: 0;
  font-size: 1.4rem;
  font-weight: 650;
}
.model-state-card p {
  max-width: 52ch;
  margin: 0;
  color: var(--detail-muted);
  font-size: 14px;
  line-height: 1.6;
}
.state-icon {
  color: var(--detail-muted);
}
.state-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 10px;
  margin-top: 8px;
}
.model-loading-shell {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 20px;
}
.model-pricing-skeleton {
  min-height: 320px;
}
.model-skeleton-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}
.model-skeleton-tile {
  padding: 14px 16px;
  border: 1px solid var(--detail-border);
  border-radius: var(--radius-control, 12px);
  background: var(--detail-subtle);
}
.model-skeleton-bar,
.model-skeleton-pulse {
  display: block;
  background: var(--detail-elevated);
  animation: model-skeleton-fade 1.5s ease-in-out infinite;
}
@keyframes model-skeleton-fade {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.55; }
}
.model-spinner {
  width: 30px;
  height: 30px;
  border: 2px solid var(--detail-border);
  border-top-color: var(--detail-accent);
  border-radius: 50%;
  animation: model-spin 0.8s linear infinite;
}
@keyframes model-spin {
  to { transform: rotate(360deg); }
}

.model-hero-top {
  display: flex;
  align-items: flex-start;
  gap: 18px;
}
.model-hero-brand {
  display: grid;
  place-items: center;
  flex: none;
  width: 60px;
  height: 60px;
  border: 1px solid var(--detail-border);
  border-radius: 16px;
  background: var(--detail-subtle);
}
.model-hero-copy {
  min-width: 0;
  flex: 1;
}
.model-hero-badges {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.badge-provider,
.badge-billing,
.badge-dynamic,
.badge-savings {
  display: inline-flex;
  align-items: center;
  padding: 3px 10px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 600;
  line-height: 1.4;
  font-variant-numeric: tabular-nums;
}
.badge-provider {
  background: var(--detail-accent-soft);
  color: var(--detail-accent);
}
.badge-billing {
  border: 1px solid var(--detail-border);
  background: var(--detail-subtle);
  color: var(--detail-muted);
}
.badge-dynamic {
  background: var(--detail-warning-soft);
  color: var(--detail-warning);
}
.badge-savings {
  background: var(--detail-success-soft);
  color: var(--detail-success);
}

.model-title-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
  margin-top: 12px;
}
.model-title-row h1 {
  margin: 0;
  font-size: clamp(1.55rem, 3vw, 2.35rem);
  font-weight: 700;
  line-height: 1.18;
  letter-spacing: -0.03em;
  overflow-wrap: anywhere;
}
.copy-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  max-width: 100%;
  min-width: 0;
  padding: 5px 10px;
  border: 1px solid var(--detail-border);
  border-radius: 999px;
  background: var(--detail-subtle);
  color: var(--detail-muted);
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12px;
  text-align: left;
  cursor: pointer;
  transition: border-color 150ms, color 150ms, background-color 150ms;
}
.copy-chip:hover {
  border-color: var(--detail-border-accented);
  background: var(--detail-elevated);
  color: var(--detail-ink);
}
.copy-chip.is-copied {
  border-color: var(--detail-success);
  color: var(--detail-success);
}
.model-hero-subtitle {
  margin: 12px 0 0;
  max-width: 72ch;
  color: var(--detail-muted);
  font-size: 14.5px;
  line-height: 1.65;
}

.model-capabilities {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-top: 14px;
}
.capabilities-label {
  font-size: 12px;
  font-weight: 600;
  color: var(--detail-muted);
}
.capabilities-list {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin: 0;
  padding: 0;
  list-style: none;
}
.capability-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 3px 10px;
  border: 1px solid var(--detail-border);
  border-radius: 999px;
  background: var(--detail-subtle);
  color: var(--detail-ink);
  font-size: 12px;
  font-weight: 500;
}
.capability-icon {
  color: var(--detail-accent);
  flex: none;
}

.model-hero-ctas {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 22px;
  padding-top: 20px;
  border-top: 1px solid var(--detail-border);
}
.cta-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  min-height: 42px;
  padding: 9px 18px;
  border: 1px solid transparent;
  border-radius: var(--radius-control, 10px);
  font-size: 14px;
  font-weight: 600;
  box-shadow: none;
  cursor: pointer;
  transition: background-color 150ms, border-color 150ms, color 150ms, opacity 150ms;
}
.cta-primary {
  background: var(--detail-accent);
  color: var(--ui-text-inverted);
}
.cta-primary:hover {
  opacity: 0.9;
}
.cta-secondary {
  border-color: color-mix(in oklab, var(--detail-accent) 36%, var(--detail-border));
  background: var(--detail-accent-soft);
  color: var(--detail-accent);
}
.cta-secondary:hover {
  border-color: var(--detail-accent);
  background: color-mix(in oklab, var(--ui-primary) 16%, var(--ui-bg));
}
.cta-outline {
  border-color: var(--detail-border-accented);
  background: var(--detail-card);
  color: var(--detail-ink);
}
.cta-outline:hover {
  background: var(--detail-elevated);
}

.section-title {
  margin: 0 0 18px;
  font-size: 1.25rem;
  font-weight: 650;
  letter-spacing: -0.02em;
}
.section-header-row {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 18px;
}
.section-header-row .section-title {
  margin-bottom: 4px;
}
.section-subtitle {
  margin: 0;
  color: var(--detail-muted);
  font-size: 13.5px;
  line-height: 1.55;
}
.inline-docs-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--detail-accent);
  font-size: 13.5px;
  font-weight: 600;
  white-space: nowrap;
}
.inline-docs-link:hover {
  text-decoration: underline;
  text-underline-offset: 3px;
}

.offers-comparison {
  margin-top: 26px;
  padding-top: 22px;
  border-top: 1px solid var(--detail-border);
}
.offers-header h3 {
  margin: 0;
  font-size: 1rem;
  font-weight: 650;
}
.offers-header p {
  margin: 4px 0 14px;
  color: var(--detail-muted);
  font-size: 13px;
}
.offers-table-scroll {
  width: 100%;
  max-width: 100%;
  overflow-x: auto;
  -webkit-overflow-scrolling: touch;
  border: 1px solid var(--detail-border);
  border-radius: var(--radius-control, 12px);
}
.offers-table {
  width: 100%;
  min-width: 560px;
  border-collapse: collapse;
  text-align: left;
  font-size: 13px;
}
.offers-table thead {
  background: var(--detail-subtle);
  color: var(--detail-muted);
}
.offers-table th,
.offers-table td {
  padding: 12px 14px;
  border-top: 1px solid var(--detail-border-muted);
  vertical-align: middle;
}
.offers-table thead th {
  border-top: 0;
  border-bottom: 1px solid var(--detail-border);
  font-weight: 600;
}
.offers-table tbody tr:first-child th,
.offers-table tbody tr:first-child td {
  border-top: 0;
}
.offers-table tbody tr:hover {
  background: color-mix(in oklab, var(--detail-elevated) 50%, transparent);
}
.offers-table thead small {
  display: block;
  font-size: 11px;
  font-weight: 400;
}
.offers-table .num {
  text-align: right;
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
}
.offers-table .mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}
.offer-group-select {
  color: var(--detail-ink);
  font-weight: 600;
  text-align: left;
  cursor: pointer;
}
.offer-group-select:hover,
.offer-group-select.is-selected {
  color: var(--detail-accent);
}
.unit-suffix {
  margin-inline-start: 4px;
  color: var(--detail-muted);
  font-size: 11px;
}

.api-fields {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
  margin: 0;
}
.api-field {
  padding: 14px 16px;
  border: 1px solid var(--detail-border);
  border-radius: var(--radius-control, 12px);
  background: var(--detail-subtle);
}
.api-field dt {
  color: var(--detail-muted);
  font-size: 12px;
  font-weight: 500;
}
.api-field dd {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin: 6px 0 0;
}
.api-field code {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 13px;
  overflow-wrap: anywhere;
}
.icon-copy-btn {
  display: inline-grid;
  place-items: center;
  flex: none;
  width: 30px;
  height: 30px;
  border-radius: 8px;
  color: var(--detail-muted);
  cursor: pointer;
  transition: background-color 150ms, color 150ms;
}
.icon-copy-btn:hover {
  background: var(--detail-accent-soft);
  color: var(--detail-accent);
}

.api-snippet-box {
  width: 100%;
  max-width: 100%;
  min-width: 0;
  margin-top: 14px;
  border: 1px solid var(--detail-border);
  border-radius: var(--radius-control, 12px);
  background: var(--detail-subtle);
  color: var(--detail-ink);
  overflow: hidden;
}
.api-snippet-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 10px 14px;
  border-bottom: 1px solid var(--detail-border);
  background: var(--detail-elevated);
}
.api-snippet-label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  font-weight: 600;
  color: var(--detail-muted);
}
.snippet-copy-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 10px;
  border: 1px solid var(--detail-border-accented);
  border-radius: 8px;
  background: var(--detail-card);
  color: var(--detail-text);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition: background-color 150ms, color 150ms;
}
.snippet-copy-btn:hover {
  background: var(--detail-elevated);
  color: var(--detail-ink);
}
.api-snippet-code {
  margin: 0;
  padding: 14px 16px;
  max-width: 100%;
  overflow-x: auto;
  -webkit-overflow-scrolling: touch;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12.5px;
  line-height: 1.6;
}

.related-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}
.related-card {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 14px;
  padding: 15px;
  border: 1px solid var(--detail-border);
  border-radius: var(--radius-control, 12px);
  background: var(--detail-subtle);
  color: var(--detail-ink);
  box-shadow: none;
  transition: border-color 150ms, background-color 150ms;
}
.related-card:hover {
  border-color: var(--detail-border-accented);
  background: var(--detail-elevated);
}
.related-card-top {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}
.related-brand {
  display: grid;
  place-items: center;
  flex: none;
  width: 34px;
  height: 34px;
  border: 1px solid var(--detail-border);
  border-radius: 10px;
  background: var(--detail-card);
}
.related-identity {
  min-width: 0;
  display: grid;
  gap: 2px;
}
.related-name {
  font-size: 13.5px;
  font-weight: 600;
  overflow-wrap: anywhere;
}
.related-provider {
  font-size: 11.5px;
  color: var(--detail-muted);
}
.related-price {
  display: flex;
  align-items: baseline;
  gap: 4px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 14px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.related-price small {
  font-family: inherit;
  font-size: 11px;
  font-weight: 400;
  color: var(--detail-muted);
}

@media (max-width: 960px) {
  .related-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
@media (max-width: 680px) {
  .model-detail-shell {
    padding: 18px 14px 48px;
  }
  .model-hero-card,
  .model-section-card,
  .model-state-card {
    padding: 18px 16px;
    border-radius: 14px;
  }
  .model-hero-top {
    flex-direction: column;
    gap: 12px;
  }
  .api-fields,
  .related-grid {
    grid-template-columns: minmax(0, 1fr);
  }
  .model-skeleton-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
@media (prefers-reduced-motion: reduce) {
  .model-spinner,
  .model-skeleton-bar,
  .model-skeleton-pulse,
  .related-card,
  .cta-btn {
    animation: none;
    transition: none;
  }
}
</style>
