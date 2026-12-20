<template>
  <div class="sub-pricing-page min-h-screen flex flex-col overflow-x-hidden">
    <PublicSiteHeader />

    <main class="sub-pricing-main flex-1 min-w-0 w-full">
      <div class="sub-pricing-shell min-w-0 w-full">
        <!-- Breadcrumb -->
        <nav
          class="sub-breadcrumb min-w-0"
          data-testid="subscription-pricing-breadcrumb"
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
            <li aria-hidden="true" class="crumb-sep"><ChevronRight :size="14" /></li>
            <li aria-current="page" class="crumb-current">
              {{ t('publicSite.nav.subscriptions') }}
            </li>
          </ol>
        </nav>

        <!-- Hero -->
        <header class="sub-card sub-hero min-w-0 max-w-full" data-testid="subscription-pricing-hero">
          <div class="sub-hero-copy min-w-0">
            <div class="sub-hero-badges">
              <span class="badge-accent">{{ t('publicSite.subscriptionPlans.eyebrow') }}</span>
              <span v-if="!loading && plans.length" class="badge-neutral" data-testid="plans-count-badge">
                {{ t('publicSite.subscriptionPlans.plansCountBadge', { count: plans.length }) }}
              </span>
              <span v-if="!loading && totalUniqueModels > 0" class="badge-neutral" data-testid="models-count-badge">
                {{ t('publicSite.subscriptionPlans.modelsCountBadge', { count: totalUniqueModels }) }}
              </span>
            </div>
            <h1 class="sub-hero-title">{{ t('publicSite.subscriptionPlans.heading') }}</h1>
            <p class="sub-hero-subtitle">{{ t('publicSite.subscriptionPlans.subtitle') }}</p>
          </div>
          <div class="sub-hero-actions">
            <RouterLink
              v-if="showModels"
              :to="catalogPath"
              class="cta-btn cta-outline"
              @pointerenter="prefetchPath(catalogPath)"
              @focus="prefetchPath(catalogPath)"
            >
              <span>{{ t('publicSite.subscriptionPlans.browsePaygCta') }}</span>
              <ArrowUpRight :size="15" aria-hidden="true" />
            </RouterLink>
            <RouterLink
              :to="authStore.isAuthenticated ? '/subscriptions' : '/register'"
              class="cta-btn cta-primary"
            >
              <span>{{ authStore.isAuthenticated ? t('publicSite.subscriptionPlans.manageSubscriptionsCta') : t('publicSite.subscriptionPlans.getStartedCta') }}</span>
            </RouterLink>
          </div>
        </header>

        <!-- Loading Skeleton -->
        <div
          v-if="loading"
          data-testid="subscription-pricing-loading"
          class="sub-loading-shell"
          role="status"
          aria-live="polite"
        >
          <span class="sr-only">{{ t('common.loading') }}</span>
          <div class="sub-plans-grid" aria-hidden="true">
            <div v-for="idx in 3" :key="idx" class="sub-card min-h-[340px]">
              <div class="sub-skeleton-bar h-5 w-28 rounded-full" />
              <div class="sub-skeleton-bar mt-4 h-7 w-44 rounded-lg" />
              <div class="sub-skeleton-bar mt-4 h-10 w-36 rounded-lg" />
              <div class="sub-skeleton-bar mt-6 h-24 w-full rounded-xl" />
              <div class="sub-skeleton-bar mt-5 h-16 w-full rounded-xl" />
            </div>
          </div>
        </div>

        <!-- Error State -->
        <section
          v-else-if="loadFailed"
          data-testid="subscription-pricing-error"
          class="sub-state-card"
          role="alert"
        >
          <AlertCircle :size="28" class="state-icon" aria-hidden="true" />
          <h2>{{ t('publicSite.subscriptionPlans.loadErrorTitle') }}</h2>
          <p>{{ t('publicSite.subscriptionPlans.loadErrorDescription') }}</p>
          <div class="state-actions">
            <button type="button" class="cta-btn cta-primary" @click="loadPlans">
              {{ t('publicSite.subscriptionPlans.retry') }}
            </button>
            <RouterLink v-if="showModels" :to="catalogPath" class="cta-btn cta-outline">
              {{ t('publicSite.subscriptionPlans.browsePaygCta') }}
            </RouterLink>
          </div>
        </section>

        <!-- Disabled or Empty State -->
        <section
          v-else-if="!subscriptionEnabled || !plans.length"
          data-testid="subscription-pricing-empty"
          class="sub-state-card"
        >
          <Layers :size="28" class="state-icon" aria-hidden="true" />
          <h2>{{ subscriptionEnabled ? t('publicSite.subscriptionPlans.emptyTitle') : t('publicSite.subscriptionPlans.disabledTitle') }}</h2>
          <p>{{ subscriptionEnabled ? t('publicSite.subscriptionPlans.emptyDescription') : t('publicSite.subscriptionPlans.disabledDescription') }}</p>
          <div class="state-actions">
            <RouterLink v-if="showModels" :to="catalogPath" class="cta-btn cta-primary">
              {{ t('publicSite.subscriptionPlans.browsePaygCta') }}
            </RouterLink>
            <RouterLink :to="authStore.isAuthenticated ? '/dashboard' : '/register'" class="cta-btn cta-outline">
              {{ authStore.isAuthenticated ? t('publicSite.nav.console') : t('publicSite.subscriptionPlans.getStartedCta') }}
            </RouterLink>
          </div>
        </section>

        <!-- Plans Grid + Included Models Matrix -->
        <template v-else>
          <section
            class="sub-plans-grid"
            :class="{ 'sub-plans-grid-narrow': plans.length <= 2 }"
            data-testid="subscription-plans-grid"
            :aria-label="t('publicSite.subscriptionPlans.heading')"
          >
            <article
              v-for="plan in plans"
              :key="plan.id"
              class="sub-card plan-card"
              :class="{ 'plan-card-featured': isFeaturedPlan(plan) }"
              :data-testid="`plan-card-${plan.id}`"
            >
              <!-- Card Top: Tags + Group Badge -->
              <div class="plan-card-head">
                <div class="plan-card-meta-row">
                  <span class="plan-group-pill">
                    <Layers v-if="plan.group_platform === 'composite'" :size="14" aria-hidden="true" />
                    <PlatformIcon
                      v-else-if="plan.group_platform"
                      :platform="plan.group_platform as GroupPlatform"
                      size="xs"
                      aria-hidden="true"
                    />
                    <span class="truncate">{{ plan.group_name || platformDisplayName(plan.group_platform) }}</span>
                  </span>
                  <div v-if="plan.display_tags?.length" class="plan-tag-list">
                    <span
                      v-for="tag in plan.display_tags"
                      :key="tag"
                      class="plan-tag"
                      :class="`plan-tag-${tag}`"
                    >
                      {{ t(`planOps.tags.${tag}`) }}
                    </span>
                  </div>
                </div>
                <h2 class="plan-name">{{ plan.name }}</h2>
                <p v-if="plan.description || plan.group_description" class="plan-desc">
                  {{ plan.description || plan.group_description }}
                </p>
              </div>

              <!-- Price Block -->
              <div class="plan-price-block">
                <div class="plan-price-row">
                  <span class="plan-price-current">{{ formatPlanMoney(plan.price, plan.currency) }}</span>
                  <span class="plan-price-unit">/ {{ formatValidity(plan) }}</span>
                  <span
                    v-if="planDiscountPercent(plan) > 0"
                    class="badge-savings"
                  >
                    {{ t('publicSite.subscriptionPlans.offBadge', { percent: planDiscountPercent(plan) }) }}
                  </span>
                </div>
                <div v-if="(plan.original_price && plan.original_price > plan.price) || approxCnyAmount(plan)" class="plan-price-sub">
                  <span v-if="plan.original_price && plan.original_price > plan.price" class="line-through">
                    {{ formatPlanMoney(plan.original_price, plan.currency) }}
                  </span>
                  <span v-if="approxCnyAmount(plan)">
                    {{ t('publicSite.subscriptionPlans.approxCny', { amount: approxCnyAmount(plan) }) }}
                  </span>
                </div>
              </div>

              <!-- Quotas & Billing Rules -->
              <div class="plan-quota-box">
                <div class="plan-quota-grid">
                  <div v-if="hasRollingWindow(plan)" class="quota-item">
                    <span class="quota-label">{{ t('publicSite.subscriptionPlans.rollingWindowLabel') }}</span>
                    <strong class="quota-value">
                      {{ t('publicSite.subscriptionPlans.rollingWindowValue', { limit: formatUsd(plan.window_limit_usd!), hours: plan.window_hours }) }}
                    </strong>
                  </div>
                  <div v-if="plan.daily_limit_usd != null && plan.daily_limit_usd > 0" class="quota-item">
                    <span class="quota-label">{{ t('publicSite.subscriptionPlans.dailyLimitLabel') }}</span>
                    <strong class="quota-value">{{ formatUsd(plan.daily_limit_usd) }}</strong>
                  </div>
                  <div v-if="plan.weekly_limit_usd != null && plan.weekly_limit_usd > 0" class="quota-item">
                    <span class="quota-label">{{ t('publicSite.subscriptionPlans.weeklyLimitLabel') }}</span>
                    <strong class="quota-value">{{ formatUsd(plan.weekly_limit_usd) }}</strong>
                  </div>
                  <div v-if="plan.monthly_limit_usd != null && plan.monthly_limit_usd > 0" class="quota-item">
                    <span class="quota-label">{{ t('publicSite.subscriptionPlans.monthlyLimitLabel') }}</span>
                    <strong class="quota-value">{{ formatUsd(plan.monthly_limit_usd) }}</strong>
                  </div>
                  <div v-if="!hasAnyQuotaLimit(plan)" class="quota-item">
                    <span class="quota-label">{{ t('publicSite.subscriptionPlans.quotaHeading') }}</span>
                    <strong class="quota-value">{{ t('publicSite.subscriptionPlans.unlimitedQuota') }}</strong>
                  </div>
                  <div class="quota-item">
                    <span class="quota-label">{{ t('publicSite.subscriptionPlans.deductionRateLabel') }}</span>
                    <strong class="quota-value">×{{ formatMultiplier(plan.rate_multiplier ?? 1) }}</strong>
                  </div>
                </div>

                <div
                  v-if="plan.allow_balance_overflow || plan.waffo_recurring || plan.group_platform === 'composite' || hasPeakRate(plan)"
                  class="plan-cap-badges"
                >
                  <span v-if="plan.group_platform === 'composite'" class="cap-badge cap-badge-indigo">
                    <Layers :size="12" aria-hidden="true" />
                    {{ t('publicSite.subscriptionPlans.multiModelBadge') }}
                  </span>
                  <span v-if="plan.allow_balance_overflow" class="cap-badge cap-badge-emerald">
                    <Sparkles :size="12" aria-hidden="true" />
                    {{ t('publicSite.subscriptionPlans.extraUsageBadge') }}
                  </span>
                  <span v-if="plan.waffo_recurring" class="cap-badge cap-badge-blue">
                    <RefreshCw :size="12" aria-hidden="true" />
                    {{ t('publicSite.subscriptionPlans.autoRenewBadge') }}
                  </span>
                  <span v-if="hasPeakRate(plan)" class="cap-badge cap-badge-amber">
                    {{ t('publicSite.subscriptionPlans.peakRateBadge', { rate: formatMultiplier(plan.peak_rate_multiplier!), start: plan.peak_start, end: plan.peak_end }) }}
                  </span>
                </div>
              </div>

              <!-- Included Models Preview -->
              <div class="plan-models-preview" :data-testid="`plan-models-preview-${plan.id}`">
                <div class="plan-models-header">
                  <span class="plan-models-title">
                    {{ t('publicSite.subscriptionPlans.includedModelsHeading', { count: plan.models.length }) }}
                  </span>
                  <button
                    v-if="plan.models.length"
                    type="button"
                    class="plan-models-jump"
                    @click="focusPlanModels(plan.id)"
                  >
                    {{ t('publicSite.subscriptionPlans.viewModelPricing') }}
                    <ArrowDown :size="13" aria-hidden="true" />
                  </button>
                </div>

                <div v-if="plan.models.length" class="plan-model-chips">
                  <RouterLink
                    v-for="m in previewModels(plan)"
                    :key="`${plan.id}-${m.platform}-${m.name}`"
                    :to="modelDetailPath(m.name)"
                    class="model-chip"
                    @pointerenter="prefetchPath(modelDetailPath(m.name))"
                  >
                    <PlatformIcon
                      v-if="m.platform && m.platform !== 'composite'"
                      :platform="m.platform as GroupPlatform"
                      size="xs"
                      aria-hidden="true"
                    />
                    <span class="truncate">{{ m.name }}</span>
                  </RouterLink>
                  <button
                    v-if="plan.models.length > PREVIEW_MODEL_LIMIT"
                    type="button"
                    class="model-chip model-chip-more"
                    @click="focusPlanModels(plan.id)"
                  >
                    {{ t('publicSite.subscriptionPlans.moreModels', { count: plan.models.length - PREVIEW_MODEL_LIMIT }) }}
                  </button>
                </div>
                <p v-else class="plan-models-fallback">
                  {{ t('publicSite.subscriptionPlans.modelsByGroupFallback') }}
                </p>
              </div>

              <!-- Features List -->
              <ul v-if="plan.features?.length" class="plan-features">
                <li v-for="(feat, idx) in plan.features" :key="idx">
                  <Check :size="15" class="feat-check" aria-hidden="true" />
                  <span>{{ feat }}</span>
                </li>
              </ul>

              <!-- CTA -->
              <div class="plan-card-footer">
                <RouterLink
                  v-if="paymentEnabled"
                  :to="subscribeTarget(plan.id)"
                  class="cta-btn plan-cta"
                  :class="isFeaturedPlan(plan) ? 'cta-primary' : 'cta-outline'"
                  :data-testid="`plan-cta-${plan.id}`"
                >
                  <span>{{ authStore.isAuthenticated ? t('publicSite.subscriptionPlans.subscribeNowCta') : t('publicSite.subscriptionPlans.signUpToSubscribeCta') }}</span>
                  <ArrowUpRight :size="15" aria-hidden="true" />
                </RouterLink>
                <RouterLink
                  v-else
                  :to="localizedPublicPath('/support', locale)"
                  class="cta-btn cta-outline plan-cta"
                >
                  <span>{{ t('publicSite.subscriptionPlans.contactToSubscribeCta') }}</span>
                </RouterLink>
              </div>
            </article>
          </section>

          <!-- Included Models & Deduction Rates Matrix -->
          <section
            v-if="allModelRows.length"
            id="subscription-models"
            ref="modelsSectionRef"
            class="sub-card models-matrix-card min-w-0 max-w-full"
            data-testid="subscription-models-section"
          >
            <div class="matrix-header">
              <div>
                <h2>{{ t('publicSite.subscriptionPlans.matrixHeading') }}</h2>
                <p>{{ t('publicSite.subscriptionPlans.matrixSubtitle') }}</p>
              </div>
            </div>

            <!-- Plan Selector Tabs -->
            <div
              class="plan-tabs"
              role="tablist"
              :aria-label="t('publicSite.subscriptionPlans.heading')"
              data-testid="plan-filter-tabs"
            >
              <button
                type="button"
                role="tab"
                class="plan-tab"
                :class="{ active: selectedPlanId === 'all' }"
                :aria-selected="selectedPlanId === 'all'"
                data-testid="plan-tab-all"
                @click="selectPlan('all')"
              >
                <span>{{ t('publicSite.subscriptionPlans.allPlansTab') }}</span>
                <span class="plan-tab-count">{{ allModelRows.length }}</span>
              </button>
              <button
                v-for="plan in plans"
                :key="plan.id"
                type="button"
                role="tab"
                class="plan-tab"
                :class="{ active: selectedPlanId === plan.id }"
                :aria-selected="selectedPlanId === plan.id"
                :data-testid="`plan-tab-${plan.id}`"
                @click="selectPlan(plan.id)"
              >
                <span>{{ plan.name }}</span>
                <span class="plan-tab-count">{{ plan.models.length }}</span>
              </button>
            </div>

            <!-- Search + Provider Filters -->
            <div class="matrix-filters">
              <div class="matrix-search-wrap">
                <Search :size="15" class="matrix-search-icon" aria-hidden="true" />
                <input
                  v-model="searchQuery"
                  type="search"
                  class="matrix-search-input"
                  data-testid="models-search-input"
                  :placeholder="t('publicSite.subscriptionPlans.searchPlaceholder')"
                  :aria-label="t('publicSite.subscriptionPlans.searchLabel')"
                />
                <button
                  v-if="searchQuery"
                  type="button"
                  class="matrix-search-clear"
                  :aria-label="t('publicSite.subscriptionPlans.clearFilters')"
                  @click="searchQuery = ''"
                >
                  <X :size="14" aria-hidden="true" />
                </button>
              </div>

              <div v-if="availablePlatforms.length > 1" class="provider-chips" data-testid="platform-filter-chips">
                <button
                  type="button"
                  class="provider-chip"
                  :class="{ active: selectedPlatform === 'all' }"
                  :aria-pressed="selectedPlatform === 'all'"
                  data-testid="platform-chip-all"
                  @click="selectedPlatform = 'all'"
                >
                  {{ t('publicSite.subscriptionPlans.allProviders') }}
                </button>
                <button
                  v-for="plat in availablePlatforms"
                  :key="plat"
                  type="button"
                  class="provider-chip"
                  :class="{ active: selectedPlatform === plat }"
                  :aria-pressed="selectedPlatform === plat"
                  :data-testid="`platform-chip-${plat}`"
                  @click="selectedPlatform = plat"
                >
                  <PlatformIcon
                    v-if="plat !== 'composite'"
                    :platform="plat as GroupPlatform"
                    size="xs"
                    aria-hidden="true"
                  />
                  <span>{{ platformDisplayName(plat) }}</span>
                </button>
              </div>
            </div>

            <!-- Table or Empty Filter State -->
            <div v-if="filteredModelRows.length" class="matrix-table-wrap">
              <table class="matrix-table" data-testid="subscription-models-table">
                <thead>
                  <tr>
                    <th scope="col">{{ t('publicSite.subscriptionPlans.colModel') }}</th>
                    <th scope="col">{{ t('publicSite.subscriptionPlans.colProvider') }}</th>
                    <th v-if="selectedPlanId === 'all'" scope="col">{{ t('publicSite.subscriptionPlans.colPlans') }}</th>
                    <th scope="col">{{ t('publicSite.subscriptionPlans.colSubscriptionRate') }}</th>
                    <th scope="col">{{ t('publicSite.subscriptionPlans.colOfficialPrice') }}</th>
                    <th scope="col">{{ t('publicSite.subscriptionPlans.colSavings') }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="row in filteredModelRows"
                    :key="row.key"
                    :data-testid="`model-row-${row.model.name}`"
                  >
                    <td class="cell-model">
                      <RouterLink
                        :to="modelDetailPath(row.model.name)"
                        class="model-name-link"
                        @pointerenter="prefetchPath(modelDetailPath(row.model.name))"
                      >
                        {{ row.model.name }}
                      </RouterLink>
                    </td>
                    <td class="cell-provider">
                      <span class="provider-cell-badge">
                        <PlatformIcon
                          v-if="row.model.platform && row.model.platform !== 'composite'"
                          :platform="row.model.platform as GroupPlatform"
                          size="xs"
                          aria-hidden="true"
                        />
                        <span>{{ platformDisplayName(row.model.platform) }}</span>
                      </span>
                    </td>
                    <td v-if="selectedPlanId === 'all'" class="cell-plan">
                      <button
                        type="button"
                        class="plan-inline-badge"
                        @click="selectPlan(row.plan.id)"
                      >
                        {{ row.plan.name }}
                      </button>
                    </td>
                    <td class="cell-rate">
                      <template v-if="row.prices.mode === BILLING_MODE_TOKEN">
                        <div class="rate-token-line">
                          <span class="rate-pill">
                            <span class="rate-k">{{ t('publicSite.subscriptionPlans.inputShort') }}</span>
                            <strong>{{ formatTokenRate(row.prices.input) }}</strong>
                          </span>
                          <span class="rate-pill">
                            <span class="rate-k">{{ t('publicSite.subscriptionPlans.outputShort') }}</span>
                            <strong>{{ formatTokenRate(row.prices.output) }}</strong>
                          </span>
                          <span v-if="row.prices.cache != null" class="rate-pill rate-pill-muted">
                            <span class="rate-k">{{ t('publicSite.subscriptionPlans.cacheShort') }}</span>
                            <span>{{ formatTokenRate(row.prices.cache) }}</span>
                          </span>
                          <span class="rate-unit">{{ t('publicSite.subscriptionPlans.perMillionUnit') }}</span>
                        </div>
                      </template>
                      <template v-else>
                        <div class="rate-token-line">
                          <strong>{{ formatCatalogPrice(row.prices.request, 1) }}</strong>
                          <span class="rate-unit">{{ t(unitPriceSuffixKey(row.prices.mode)) }}</span>
                        </div>
                      </template>
                    </td>
                    <td class="cell-official">
                      <template v-if="row.officialInput != null || row.officialOutput != null">
                        <span class="official-pair">
                          {{ formatTokenRate(row.officialInput) }} / {{ formatTokenRate(row.officialOutput) }}
                        </span>
                      </template>
                      <span v-else class="text-muted">—</span>
                    </td>
                    <td class="cell-savings">
                      <span v-if="row.savingsPercent != null" class="badge-savings">
                        {{ t('publicSite.subscriptionPlans.saveBadge', { percent: row.savingsPercent }) }}
                      </span>
                      <span v-else class="text-muted">—</span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>

            <div v-else class="matrix-empty" data-testid="models-empty-filter">
              <p class="matrix-empty-title">{{ t('publicSite.subscriptionPlans.noMatchingModelsTitle') }}</p>
              <p class="matrix-empty-desc">{{ t('publicSite.subscriptionPlans.noMatchingModelsDesc') }}</p>
              <button type="button" class="cta-btn cta-outline" @click="resetFilters">
                {{ t('publicSite.subscriptionPlans.clearFilters') }}
              </button>
            </div>

            <p class="matrix-footnote">
              {{ t('publicSite.subscriptionPlans.matrixFootNote') }}
            </p>
          </section>
        </template>
      </div>
    </main>

    <PublicSiteFooter />
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, useRoute } from 'vue-router'
import {
  AlertCircle,
  ArrowDown,
  ArrowUpRight,
  Check,
  ChevronRight,
  Layers,
  RefreshCw,
  Search,
  Sparkles,
  X,
} from '@lucide/vue'
import PublicSiteHeader from '@/components/public/PublicSiteHeader.vue'
import PublicSiteFooter from '@/components/public/PublicSiteFooter.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import {
  catalogPrices,
  computeSavingsPercent,
  formatCatalogPrice,
  unitPriceSuffixKey,
} from '@/components/modelPlaza/catalogPricing'
import { paymentAPI } from '@/api/payment'
import type { ModelPlazaGroup, PlazaModel } from '@/api/modelPlaza'
import type { PublicSubscriptionPlan } from '@/types/payment'
import type { GroupPlatform } from '@/types'
import { BILLING_MODE_TOKEN } from '@/constants/channel'
import { isLocaleCode, localizedPublicPath } from '@/i18n/localeConfig'
import { prefetchPath } from '@/composables/useRoutePrefetch'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { platformLabel } from '@/utils/platformColors'
import { indexablePublicQuery, writePageHead } from '@/utils/publicSeo'

const PREVIEW_MODEL_LIMIT = 6
const PER_MILLION_SCALE = 1_000_000

const { t, locale } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const authStore = useAuthStore()

const plans = ref<PublicSubscriptionPlan[]>([])
const subscriptionEnabled = ref(true)
const paymentEnabled = ref(true)
const usdToCnyRate = ref(0)
const loading = ref(true)
const loadFailed = ref(false)

const selectedPlanId = ref<'all' | number>('all')
const selectedPlatform = ref<string>('all')
const searchQuery = ref('')
const modelsSectionRef = ref<HTMLElement | null>(null)

let currentRequest: AbortController | undefined

const settings = computed(() => appStore.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || appStore.siteName.trim() || 'Sub2API')
const viewer = computed(() => (authStore.isAuthenticated ? authStore.user?.id ?? true : null))
const showModels = computed(() =>
  isFeatureFlagEnabled(FeatureFlags.modelPlaza)
  && (authStore.isAuthenticated || settings.value?.model_plaza_require_auth !== true)
)

const homePath = computed(() => localizedPublicPath('/home', locale.value))
const catalogPath = computed(() => localizedPublicPath('/model-plaza', locale.value))

function modelDetailPath(modelName: string) {
  return localizedPublicPath(`/models/${encodeURIComponent(modelName)}`, locale.value)
}

function subscribeTarget(planId: number) {
  if (authStore.isAuthenticated) {
    return { path: '/payment', query: { tab: 'subscription', plan_id: String(planId) } }
  }
  const redirect = `/payment?tab=subscription&plan_id=${planId}`
  return { path: '/register', query: { redirect } }
}

function planAsPlazaGroup(plan: PublicSubscriptionPlan): ModelPlazaGroup {
  return {
    id: plan.group_id,
    name: plan.group_name || plan.name,
    description: plan.group_description || plan.description || '',
    platform: plan.group_platform || '',
    subscription_type: 'subscription',
    rate_multiplier: plan.rate_multiplier ?? 1,
    peak_rate_enabled: plan.peak_rate_enabled ?? false,
    peak_start: plan.peak_start ?? '',
    peak_end: plan.peak_end ?? '',
    peak_rate_multiplier: plan.peak_rate_multiplier ?? 1,
    is_exclusive: false,
    image_rate_independent: plan.image_rate_independent ?? false,
    image_rate_multiplier: plan.image_rate_multiplier ?? 1,
    video_rate_independent: plan.video_rate_independent ?? false,
    video_rate_multiplier: plan.video_rate_multiplier ?? 1,
    long_context_pricing_enabled: plan.long_context_pricing_enabled ?? true,
    models: plan.models,
  }
}

interface PlanModelRow {
  key: string
  plan: PublicSubscriptionPlan
  model: PlazaModel
  prices: ReturnType<typeof catalogPrices>
  officialInput: number | null
  officialOutput: number | null
  savingsPercent: number | null
}

const allModelRows = computed<PlanModelRow[]>(() => {
  const rows: PlanModelRow[] = []
  for (const plan of plans.value) {
    const group = planAsPlazaGroup(plan)
    for (const model of plan.models) {
      const prices = catalogPrices(model, group)
      const officialInput = model.official_pricing?.input_price ?? null
      const officialOutput = model.official_pricing?.output_price ?? null
      const savingsPercent =
        computeSavingsPercent(officialInput, prices.input)
        ?? computeSavingsPercent(officialOutput, prices.output)
      rows.push({
        key: `${plan.id}:${model.platform}:${model.name}`,
        plan,
        model,
        prices,
        officialInput,
        officialOutput,
        savingsPercent,
      })
    }
  }
  return rows
})

const totalUniqueModels = computed(() => {
  const seen = new Set<string>()
  for (const row of allModelRows.value) {
    seen.add(row.model.name.toLowerCase())
  }
  return seen.size
})

const planScopedRows = computed(() => {
  if (selectedPlanId.value === 'all') return allModelRows.value
  return allModelRows.value.filter(row => row.plan.id === selectedPlanId.value)
})

const availablePlatforms = computed(() => {
  const seen = new Set<string>()
  for (const row of planScopedRows.value) {
    if (row.model.platform) seen.add(row.model.platform)
  }
  return Array.from(seen).sort()
})

watch(availablePlatforms, (platforms) => {
  if (selectedPlatform.value !== 'all' && !platforms.includes(selectedPlatform.value)) {
    selectedPlatform.value = 'all'
  }
})

const filteredModelRows = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return planScopedRows.value.filter((row) => {
    if (selectedPlatform.value !== 'all' && row.model.platform !== selectedPlatform.value) {
      return false
    }
    if (!q) return true
    const providerName = platformDisplayName(row.model.platform).toLowerCase()
    return (
      row.model.name.toLowerCase().includes(q)
      || row.model.platform.toLowerCase().includes(q)
      || providerName.includes(q)
      || row.plan.name.toLowerCase().includes(q)
    )
  })
})

function selectPlan(planId: 'all' | number) {
  selectedPlanId.value = planId
}

function focusPlanModels(planId: number) {
  selectedPlanId.value = planId
  selectedPlatform.value = 'all'
  searchQuery.value = ''
  if (modelsSectionRef.value && typeof modelsSectionRef.value.scrollIntoView === 'function') {
    modelsSectionRef.value.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }
}

function resetFilters() {
  selectedPlanId.value = 'all'
  selectedPlatform.value = 'all'
  searchQuery.value = ''
}

function previewModels(plan: PublicSubscriptionPlan): PlazaModel[] {
  return plan.models.slice(0, PREVIEW_MODEL_LIMIT)
}

function isFeaturedPlan(plan: PublicSubscriptionPlan): boolean {
  return Boolean(plan.display_tags?.includes('recommended') || plan.display_tags?.includes('popular'))
}

function hasRollingWindow(plan: PublicSubscriptionPlan): boolean {
  return Boolean(plan.window_hours && plan.window_hours > 0 && plan.window_limit_usd != null && plan.window_limit_usd > 0)
}

function hasAnyQuotaLimit(plan: PublicSubscriptionPlan): boolean {
  return (
    hasRollingWindow(plan)
    || (plan.daily_limit_usd != null && plan.daily_limit_usd > 0)
    || (plan.weekly_limit_usd != null && plan.weekly_limit_usd > 0)
    || (plan.monthly_limit_usd != null && plan.monthly_limit_usd > 0)
  )
}

function hasPeakRate(plan: PublicSubscriptionPlan): boolean {
  return Boolean(plan.peak_rate_enabled && plan.peak_rate_multiplier && plan.peak_rate_multiplier > 1)
}

function planDiscountPercent(plan: PublicSubscriptionPlan): number {
  if (!plan.original_price || plan.original_price <= plan.price || plan.original_price <= 0) return 0
  return Math.round((1 - plan.price / plan.original_price) * 100)
}

function approxCnyAmount(plan: PublicSubscriptionPlan): string | null {
  if (!(usdToCnyRate.value > 0)) return null
  const currency = (plan.currency || 'USD').toUpperCase()
  if (currency !== 'USD') return null
  const cny = plan.price * usdToCnyRate.value
  return Number.isInteger(cny) ? String(cny) : cny.toFixed(2)
}

function formatPlanMoney(amount: number, currency?: string): string {
  const code = (currency || '').trim().toUpperCase()
  const formatted = Number.isInteger(amount) ? String(amount) : amount.toFixed(2)
  if (!code || code === 'USD') return `$${formatted}`
  if (code === 'CNY') return `¥${formatted}`
  if (code === 'EUR') return `€${formatted}`
  if (code === 'GBP') return `£${formatted}`
  if (code === 'JPY') return `¥${Math.round(amount)}`
  return `${code} ${formatted}`
}

function formatUsd(amount: number): string {
  return Number.isInteger(amount) ? `$${amount}` : `$${amount.toFixed(2)}`
}

function formatMultiplier(rate: number): string {
  return Number.isInteger(rate) ? String(rate) : String(Number(rate.toFixed(4)))
}

function formatTokenRate(pricePerToken: number | null): string {
  return formatCatalogPrice(pricePerToken, PER_MILLION_SCALE)
}

function formatValidity(plan: PublicSubscriptionPlan): string {
  const unit = (plan.validity_unit || '').toLowerCase()
  if (unit === 'month' && plan.validity_days === 30) return t('publicSite.subscriptionPlans.validityMonth')
  if (unit === 'week' && plan.validity_days === 7) return t('publicSite.subscriptionPlans.validityWeek')
  if (unit === 'year' && (plan.validity_days === 365 || plan.validity_days === 366)) {
    return t('publicSite.subscriptionPlans.validityYear')
  }
  if (plan.validity_days === 1) {
    return t('publicSite.subscriptionPlans.validityDay', { count: 1 })
  }
  return t('publicSite.subscriptionPlans.validityDays', { count: plan.validity_days })
}

function platformDisplayName(platform?: string): string {
  if (!platform) return '—'
  if (platform === 'composite') return t('publicSite.subscriptionPlans.multiModelBadge')
  return platformLabel(platform) || platform
}

async function loadPlans() {
  currentRequest?.abort()
  const controller = new AbortController()
  currentRequest = controller
  loading.value = true
  loadFailed.value = false
  try {
    const { data: resp } = await paymentAPI.getPublicPlans({ signal: controller.signal })
    if (controller.signal.aborted) return
    subscriptionEnabled.value = resp?.subscription_enabled !== false
    paymentEnabled.value = resp?.payment_enabled !== false
    usdToCnyRate.value = Number(resp?.subscription_usd_to_cny_rate) || 0
    plans.value = Array.isArray(resp?.plans)
      ? resp.plans.map(p => ({ ...p, models: Array.isArray(p.models) ? p.models : [] }))
      : []
    if (selectedPlanId.value !== 'all' && !plans.value.some(p => p.id === selectedPlanId.value)) {
      selectedPlanId.value = 'all'
    }
  } catch (err: unknown) {
    if (controller.signal.aborted) return
    const name = typeof err === 'object' && err !== null && 'name' in err ? String((err as { name?: string }).name) : ''
    if (name === 'CanceledError' || name === 'AbortError') return
    loadFailed.value = true
  } finally {
    if (!controller.signal.aborted) {
      loading.value = false
    }
  }
}

watch([locale, viewer], () => {
  void loadPlans()
}, { immediate: true })

watch([locale, siteName, () => route.query], () => {
  const activeLocale = isLocaleCode(locale.value) ? locale.value : 'en'
  const urlLocale = isLocaleCode(route.query.lang) ? route.query.lang : undefined
  writePageHead({
    title: t('seo.plans.title'),
    description: t('seo.plans.description'),
    siteName: siteName.value,
    siteLogo: settings.value?.site_logo || appStore.siteLogo || undefined,
    path: '/plans',
    locale: activeLocale,
    urlLocale,
    type: 'CollectionPage',
    translated: true,
    noIndex: !indexablePublicQuery(route.query),
    breadcrumbItems: [
      { name: t('publicSite.market.home'), item: homePath.value },
      { name: t('publicSite.nav.subscriptions'), item: localizedPublicPath('/plans', activeLocale) },
    ],
  })
}, { immediate: true })

onBeforeUnmount(() => {
  currentRequest?.abort()
})
</script>

<style scoped>
.sub-pricing-page {
  background: #fafafa;
  color: #09090b;
}

html.dark .sub-pricing-page {
  background: #09090b;
  color: #fafafa;
}

.sub-pricing-main {
  padding: 24px 16px 72px;
}

@media (min-width: 640px) {
  .sub-pricing-main {
    padding: 32px 24px 88px;
  }
}

.sub-pricing-shell {
  margin: 0 auto;
  max-width: 1200px;
  display: flex;
  flex-direction: column;
  gap: 24px;
}

/* Breadcrumb */
.sub-breadcrumb ol {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin: 0;
  padding: 0;
  list-style: none;
  font-size: 13px;
  color: #71717a;
}

.sub-breadcrumb a {
  color: inherit;
  text-decoration: none;
  transition: color 0.15s ease;
}

.sub-breadcrumb a:hover {
  color: #09090b;
}

html.dark .sub-breadcrumb a:hover {
  color: #fafafa;
}

.crumb-sep {
  display: inline-flex;
  opacity: 0.55;
}

.crumb-current {
  color: #09090b;
  font-weight: 500;
}

html.dark .crumb-current {
  color: #fafafa;
}

/* Card surface */
.sub-card {
  border: 1px solid rgba(228, 228, 231, 0.9);
  border-radius: 16px;
  background: #ffffff;
  padding: 24px;
  box-shadow: 0 1px 2px rgba(9, 9, 11, 0.04);
}

html.dark .sub-card {
  border-color: rgba(255, 255, 255, 0.1);
  background: #111114;
  box-shadow: none;
}

/* Hero */
.sub-hero {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

@media (min-width: 768px) {
  .sub-hero {
    flex-direction: row;
    align-items: flex-end;
    justify-content: space-between;
    padding: 32px;
  }
}

.sub-hero-badges {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
}

.badge-accent,
.badge-neutral,
.badge-savings {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border-radius: 9999px;
  padding: 3px 10px;
  font-size: 12px;
  font-weight: 600;
  line-height: 1.4;
}

.badge-accent {
  background: rgba(37, 99, 235, 0.1);
  color: #1d4ed8;
}

html.dark .badge-accent {
  background: rgba(59, 130, 246, 0.18);
  color: #93c5fd;
}

.badge-neutral {
  border: 1px solid rgba(228, 228, 231, 0.9);
  background: #f4f4f5;
  color: #3f3f46;
}

html.dark .badge-neutral {
  border-color: rgba(255, 255, 255, 0.1);
  background: rgba(255, 255, 255, 0.05);
  color: #d4d4d8;
}

.badge-savings {
  background: rgba(16, 185, 129, 0.12);
  color: #047857;
}

html.dark .badge-savings {
  background: rgba(16, 185, 129, 0.18);
  color: #6ee7b7;
}

.sub-hero-title {
  margin: 0;
  font-size: clamp(26px, 3.2vw, 38px);
  font-weight: 700;
  letter-spacing: -0.03em;
  line-height: 1.15;
}

.sub-hero-subtitle {
  margin: 10px 0 0;
  max-width: 64ch;
  font-size: 15px;
  line-height: 1.6;
  color: #52525b;
}

html.dark .sub-hero-subtitle {
  color: #a1a1aa;
}

.sub-hero-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  flex-shrink: 0;
}

/* Buttons */
.cta-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 40px;
  padding: 0 18px;
  border-radius: 10px;
  font-size: 14px;
  font-weight: 600;
  text-decoration: none;
  cursor: pointer;
  transition: all 0.15s ease;
}

.cta-primary {
  border: 1px solid #09090b;
  background: #09090b;
  color: #ffffff;
}

.cta-primary:hover {
  background: #27272a;
}

html.dark .cta-primary {
  border-color: #ffffff;
  background: #ffffff;
  color: #09090b;
}

html.dark .cta-primary:hover {
  background: #e4e4e7;
}

.cta-outline {
  border: 1px solid #d4d4d8;
  background: transparent;
  color: #09090b;
}

.cta-outline:hover {
  border-color: #a1a1aa;
  background: #f4f4f5;
}

html.dark .cta-outline {
  border-color: rgba(255, 255, 255, 0.16);
  color: #fafafa;
}

html.dark .cta-outline:hover {
  border-color: rgba(255, 255, 255, 0.3);
  background: rgba(255, 255, 255, 0.06);
}

/* Loading & Empty States */
.sub-skeleton-bar {
  background: #e4e4e7;
  animation: sub-pulse 1.5s ease-in-out infinite;
}

html.dark .sub-skeleton-bar {
  background: rgba(255, 255, 255, 0.08);
}

@keyframes sub-pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.45; }
}

.sub-state-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: 12px;
  padding: 56px 24px;
  border: 1px solid rgba(228, 228, 231, 0.9);
  border-radius: 16px;
  background: #ffffff;
}

html.dark .sub-state-card {
  border-color: rgba(255, 255, 255, 0.1);
  background: #111114;
}

.sub-state-card h2 {
  margin: 0;
  font-size: 20px;
  font-weight: 650;
}

.sub-state-card p {
  margin: 0;
  max-width: 52ch;
  font-size: 14px;
  line-height: 1.6;
  color: #71717a;
}

html.dark .sub-state-card p {
  color: #a1a1aa;
}

.state-icon {
  color: #71717a;
}

.state-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 10px;
  margin-top: 8px;
}

/* Plan Cards Grid */
.sub-plans-grid {
  display: grid;
  grid-template-columns: 1fr;
  gap: 20px;
}

@media (min-width: 768px) {
  .sub-plans-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (min-width: 1080px) {
  .sub-plans-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
  .sub-plans-grid-narrow {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

.plan-card {
  display: flex;
  flex-direction: column;
  gap: 18px;
  transition: border-color 0.2s ease, transform 0.2s ease;
}

.plan-card-featured {
  border-color: rgba(37, 99, 235, 0.55);
  box-shadow: 0 8px 30px -12px rgba(37, 99, 235, 0.18);
}

html.dark .plan-card-featured {
  border-color: rgba(96, 165, 250, 0.45);
  box-shadow: 0 8px 30px -12px rgba(59, 130, 246, 0.22);
}

.plan-card-head {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.plan-card-meta-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.plan-group-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  max-width: 100%;
  border-radius: 9999px;
  border: 1px solid rgba(228, 228, 231, 0.9);
  background: #f4f4f5;
  padding: 3px 10px;
  font-size: 12px;
  font-weight: 500;
  color: #3f3f46;
}

html.dark .plan-group-pill {
  border-color: rgba(255, 255, 255, 0.12);
  background: rgba(255, 255, 255, 0.05);
  color: #d4d4d8;
}

.plan-tag-list {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.plan-tag {
  border-radius: 9999px;
  padding: 2px 8px;
  font-size: 11px;
  font-weight: 600;
}

.plan-tag-recommended {
  background: rgba(37, 99, 235, 0.12);
  color: #1d4ed8;
}

html.dark .plan-tag-recommended {
  background: rgba(59, 130, 246, 0.2);
  color: #93c5fd;
}

.plan-tag-popular {
  background: rgba(245, 158, 11, 0.14);
  color: #b45309;
}

html.dark .plan-tag-popular {
  background: rgba(245, 158, 11, 0.2);
  color: #fcd34d;
}

.plan-tag-new {
  background: rgba(16, 185, 129, 0.12);
  color: #047857;
}

html.dark .plan-tag-new {
  background: rgba(16, 185, 129, 0.2);
  color: #6ee7b7;
}

.plan-name {
  margin: 0;
  font-size: 20px;
  font-weight: 700;
  letter-spacing: -0.02em;
}

.plan-desc {
  margin: 0;
  font-size: 13.5px;
  line-height: 1.55;
  color: #52525b;
}

html.dark .plan-desc {
  color: #a1a1aa;
}

/* Price */
.plan-price-block {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.plan-price-row {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 8px;
}

.plan-price-current {
  font-size: 32px;
  font-weight: 750;
  letter-spacing: -0.03em;
  font-variant-numeric: tabular-nums;
}

.plan-price-unit {
  font-size: 14px;
  color: #71717a;
}

.plan-price-sub {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  font-size: 12.5px;
  color: #71717a;
  font-variant-numeric: tabular-nums;
}

/* Quotas Box */
.plan-quota-box {
  border-radius: 12px;
  border: 1px solid rgba(228, 228, 231, 0.85);
  background: #fafafa;
  padding: 14px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

html.dark .plan-quota-box {
  border-color: rgba(255, 255, 255, 0.08);
  background: rgba(255, 255, 255, 0.03);
}

.plan-quota-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.quota-item {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.quota-label {
  font-size: 11.5px;
  color: #71717a;
}

.quota-value {
  font-size: 14.5px;
  font-weight: 650;
  font-variant-numeric: tabular-nums;
}

.plan-cap-badges {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  padding-top: 8px;
  border-top: 1px dashed rgba(212, 212, 216, 0.8);
}

html.dark .plan-cap-badges {
  border-top-color: rgba(255, 255, 255, 0.1);
}

.cap-badge {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border-radius: 9999px;
  padding: 2px 8px;
  font-size: 11px;
  font-weight: 600;
}

.cap-badge-emerald {
  background: rgba(16, 185, 129, 0.12);
  color: #047857;
}

html.dark .cap-badge-emerald {
  background: rgba(16, 185, 129, 0.18);
  color: #6ee7b7;
}

.cap-badge-blue {
  background: rgba(37, 99, 235, 0.1);
  color: #1d4ed8;
}

html.dark .cap-badge-blue {
  background: rgba(59, 130, 246, 0.18);
  color: #93c5fd;
}

.cap-badge-indigo {
  background: rgba(99, 102, 241, 0.1);
  color: #4338ca;
}

html.dark .cap-badge-indigo {
  background: rgba(99, 102, 241, 0.2);
  color: #a5b4fc;
}

.cap-badge-amber {
  background: rgba(245, 158, 11, 0.12);
  color: #b45309;
}

html.dark .cap-badge-amber {
  background: rgba(245, 158, 11, 0.2);
  color: #fcd34d;
}

/* Included Models Preview */
.plan-models-preview {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.plan-models-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.plan-models-title {
  font-size: 12.5px;
  font-weight: 650;
  color: #3f3f46;
}

html.dark .plan-models-title {
  color: #d4d4d8;
}

.plan-models-jump {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: none;
  background: transparent;
  padding: 0;
  font-size: 12px;
  font-weight: 600;
  color: #2563eb;
  cursor: pointer;
}

.plan-models-jump:hover {
  text-decoration: underline;
}

html.dark .plan-models-jump {
  color: #60a5fa;
}

.plan-model-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.model-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  max-width: 100%;
  border-radius: 8px;
  border: 1px solid rgba(228, 228, 231, 0.9);
  background: #ffffff;
  padding: 4px 8px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  color: #18181b;
  text-decoration: none;
  transition: border-color 0.15s ease, background 0.15s ease;
}

.model-chip:hover {
  border-color: #a1a1aa;
  background: #f4f4f5;
}

html.dark .model-chip {
  border-color: rgba(255, 255, 255, 0.12);
  background: rgba(255, 255, 255, 0.04);
  color: #e4e4e7;
}

html.dark .model-chip:hover {
  border-color: rgba(255, 255, 255, 0.25);
  background: rgba(255, 255, 255, 0.08);
}

.model-chip-more {
  font-family: inherit;
  font-weight: 600;
  color: #2563eb;
  cursor: pointer;
}

html.dark .model-chip-more {
  color: #60a5fa;
}

.plan-models-fallback {
  margin: 0;
  font-size: 12.5px;
  color: #71717a;
}

/* Features */
.plan-features {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 7px;
  font-size: 13.5px;
  color: #3f3f46;
}

html.dark .plan-features {
  color: #d4d4d8;
}

.plan-features li {
  display: flex;
  align-items: flex-start;
  gap: 8px;
}

.feat-check {
  flex-shrink: 0;
  margin-top: 2px;
  color: #10b981;
}

.plan-card-footer {
  margin-top: auto;
  padding-top: 6px;
}

.plan-cta {
  width: 100%;
}

/* Models Matrix Section */
.models-matrix-card {
  display: flex;
  flex-direction: column;
  gap: 18px;
  scroll-margin-top: 76px;
}

.matrix-header h2 {
  margin: 0;
  font-size: 22px;
  font-weight: 700;
  letter-spacing: -0.02em;
}

.matrix-header p {
  margin: 6px 0 0;
  font-size: 14px;
  line-height: 1.55;
  color: #52525b;
}

html.dark .matrix-header p {
  color: #a1a1aa;
}

.plan-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.plan-tab {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  border-radius: 10px;
  border: 1px solid rgba(228, 228, 231, 0.9);
  background: transparent;
  padding: 7px 13px;
  font-size: 13.5px;
  font-weight: 600;
  color: #3f3f46;
  cursor: pointer;
  transition: all 0.15s ease;
}

.plan-tab:hover {
  background: #f4f4f5;
}

.plan-tab.active {
  border-color: #09090b;
  background: #09090b;
  color: #ffffff;
}

html.dark .plan-tab {
  border-color: rgba(255, 255, 255, 0.12);
  color: #d4d4d8;
}

html.dark .plan-tab:hover {
  background: rgba(255, 255, 255, 0.06);
}

html.dark .plan-tab.active {
  border-color: #ffffff;
  background: #ffffff;
  color: #09090b;
}

.plan-tab-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 20px;
  padding: 1px 6px;
  border-radius: 9999px;
  font-size: 11.5px;
  background: rgba(113, 113, 122, 0.14);
}

.plan-tab.active .plan-tab-count {
  background: rgba(255, 255, 255, 0.22);
}

html.dark .plan-tab.active .plan-tab-count {
  background: rgba(9, 9, 11, 0.16);
}

/* Filters */
.matrix-filters {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

@media (min-width: 768px) {
  .matrix-filters {
    flex-direction: row;
    align-items: center;
    justify-content: space-between;
  }
}

.matrix-search-wrap {
  position: relative;
  display: flex;
  align-items: center;
  flex: 1;
  max-width: 360px;
}

.matrix-search-icon {
  position: absolute;
  left: 12px;
  color: #71717a;
  pointer-events: none;
}

.matrix-search-input {
  width: 100%;
  height: 38px;
  padding: 0 34px 0 36px;
  border-radius: 10px;
  border: 1px solid rgba(212, 212, 216, 0.9);
  background: #ffffff;
  color: inherit;
  font-size: 13.5px;
}

.matrix-search-input:focus {
  outline: 2px solid #2563eb;
  outline-offset: -1px;
}

html.dark .matrix-search-input {
  border-color: rgba(255, 255, 255, 0.14);
  background: rgba(255, 255, 255, 0.04);
}

.matrix-search-clear {
  position: absolute;
  right: 8px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: #71717a;
  cursor: pointer;
}

.provider-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.provider-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border-radius: 9999px;
  border: 1px solid rgba(228, 228, 231, 0.9);
  background: transparent;
  padding: 5px 11px;
  font-size: 12.5px;
  font-weight: 500;
  color: #3f3f46;
  cursor: pointer;
  transition: all 0.15s ease;
}

.provider-chip.active {
  border-color: #2563eb;
  background: rgba(37, 99, 235, 0.1);
  color: #1d4ed8;
}

html.dark .provider-chip {
  border-color: rgba(255, 255, 255, 0.12);
  color: #d4d4d8;
}

html.dark .provider-chip.active {
  border-color: #60a5fa;
  background: rgba(59, 130, 246, 0.18);
  color: #93c5fd;
}

/* Table */
.matrix-table-wrap {
  width: 100%;
  overflow-x: auto;
  border: 1px solid rgba(228, 228, 231, 0.85);
  border-radius: 12px;
}

html.dark .matrix-table-wrap {
  border-color: rgba(255, 255, 255, 0.08);
}

.matrix-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13.5px;
  text-align: left;
}

.matrix-table th {
  padding: 11px 14px;
  font-size: 12px;
  font-weight: 600;
  color: #71717a;
  background: #fafafa;
  border-bottom: 1px solid rgba(228, 228, 231, 0.85);
  white-space: nowrap;
}

html.dark .matrix-table th {
  color: #a1a1aa;
  background: rgba(255, 255, 255, 0.03);
  border-bottom-color: rgba(255, 255, 255, 0.08);
}

.matrix-table td {
  padding: 12px 14px;
  border-bottom: 1px solid rgba(228, 228, 231, 0.65);
  vertical-align: middle;
}

html.dark .matrix-table td {
  border-bottom-color: rgba(255, 255, 255, 0.06);
}

.matrix-table tbody tr:last-child td {
  border-bottom: none;
}

.model-name-link {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 13px;
  font-weight: 600;
  color: #09090b;
  text-decoration: none;
  white-space: nowrap;
}

.model-name-link:hover {
  color: #2563eb;
  text-decoration: underline;
}

html.dark .model-name-link {
  color: #fafafa;
}

html.dark .model-name-link:hover {
  color: #60a5fa;
}

.provider-cell-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  white-space: nowrap;
}

.plan-inline-badge {
  border: 1px solid rgba(228, 228, 231, 0.9);
  border-radius: 8px;
  background: #fafafa;
  padding: 3px 9px;
  font-size: 12px;
  font-weight: 600;
  color: #27272a;
  cursor: pointer;
  white-space: nowrap;
}

.plan-inline-badge:hover {
  border-color: #a1a1aa;
}

html.dark .plan-inline-badge {
  border-color: rgba(255, 255, 255, 0.12);
  background: rgba(255, 255, 255, 0.05);
  color: #e4e4e7;
}

.rate-token-line {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.rate-pill {
  display: inline-flex;
  align-items: baseline;
  gap: 4px;
}

.rate-pill-muted {
  color: #71717a;
}

.rate-k {
  font-size: 11.5px;
  color: #71717a;
}

.rate-unit {
  font-size: 12px;
  color: #71717a;
}

.official-pair {
  font-variant-numeric: tabular-nums;
  color: #71717a;
  white-space: nowrap;
}

.text-muted {
  color: #a1a1aa;
}

.matrix-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 36px 16px;
  text-align: center;
}

.matrix-empty-title {
  margin: 0;
  font-size: 15px;
  font-weight: 650;
}

.matrix-empty-desc {
  margin: 0 0 6px;
  font-size: 13.5px;
  color: #71717a;
}

.matrix-footnote {
  margin: 0;
  font-size: 12.5px;
  line-height: 1.55;
  color: #71717a;
}
</style>
