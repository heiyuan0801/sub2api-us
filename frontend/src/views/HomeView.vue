<template>
  <!-- Custom Home Content: Full Page Mode -->
  <div v-if="hasHomeContent" class="min-h-screen">
    <!-- iframe mode -->
    <iframe
      v-if="isHomeContentUrl"
      :src="homeContent.trim()"
      class="h-screen w-full border-0"
      allowfullscreen
    ></iframe>
    <!-- HTML mode - SECURITY: homeContent is admin-only setting, XSS risk is acceptable -->
    <div v-else v-html="homeContent"></div>
  </div>

  <!-- Compact Home Page -->
  <div
    v-else-if="compactHomeEnabled"
    data-testid="compact-home"
    class="flex min-h-screen flex-col bg-gray-50 text-gray-900 dark:bg-dark-950 dark:text-white"
  >
    <header class="border-b border-gray-200 px-4 py-4 sm:px-6 dark:border-dark-800">
      <nav class="mx-auto flex max-w-5xl flex-wrap items-center justify-between gap-3 sm:gap-4">
        <div class="flex min-w-0 flex-1 items-center gap-3">
          <img
            :src="siteLogo || '/logo.svg'"
            alt="Logo"
            class="h-9 w-9 shrink-0 rounded-lg object-contain"
          />
          <span class="min-w-0 truncate text-base font-semibold">{{ siteName }}</span>
        </div>
        <div class="flex max-w-full shrink-0 flex-wrap items-center justify-end gap-2">
          <LocaleSwitcher />
          <a
            v-if="docUrl"
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg text-gray-500 hover:bg-gray-100 dark:text-dark-400 dark:hover:bg-dark-800"
            :title="t('home.viewDocs')"
          >
            <Icon name="book" size="md" />
          </a>
          <RouterLink
            v-else
            :to="localizedPublicPath('/docs', locale)"
            :title="t('docs.title')"
            :aria-label="t('docs.title')"
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg text-gray-500 hover:bg-gray-100 dark:text-dark-400 dark:hover:bg-dark-800"
            @pointerenter="prefetchPath(localizedPublicPath('/docs', locale))"
            @focus="prefetchPath(localizedPublicPath('/docs', locale))"
          >
            <Icon name="book" size="md" />
          </RouterLink>
          <RouterLink
            :to="localizedPublicPath('/blog', locale)"
            :title="t('blog.title')"
            :aria-label="t('blog.title')"
            class="flex h-10 shrink-0 items-center gap-1.5 rounded-lg px-2.5 text-sm font-medium text-gray-500 hover:bg-gray-100 hover:text-gray-700 dark:text-dark-400 dark:hover:bg-dark-800 dark:hover:text-white"
            @pointerenter="prefetchPath(localizedPublicPath('/blog', locale))"
            @focus="prefetchPath(localizedPublicPath('/blog', locale))"
          >
            <Newspaper class="size-4" aria-hidden="true" />
            <span class="hidden sm:inline">{{ t('blog.title') }}</span>
          </RouterLink>
          <router-link
            v-if="showModelPlazaEntry"
            :to="localizedPublicPath('/model-plaza', locale)"
            class="flex h-10 shrink-0 items-center gap-1.5 rounded-lg px-2.5 text-sm font-medium text-gray-500 hover:bg-gray-100 hover:text-gray-700 dark:text-dark-400 dark:hover:bg-dark-800 dark:hover:text-white"
            :title="t('nav.modelPlaza')"
            @pointerenter="prefetchPath(localizedPublicPath('/model-plaza', locale))"
            @focus="prefetchPath(localizedPublicPath('/model-plaza', locale))"
          >
            <Icon name="grid" size="md" />
            <span class="hidden sm:inline">{{ t('nav.modelPlaza') }}</span>
          </router-link>
          <button
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg text-gray-500 hover:bg-gray-100 dark:text-dark-400 dark:hover:bg-dark-800"
            :title="isDark ? t('home.switchToLight') : t('home.switchToDark')"
            @click="toggleTheme"
          >
            <Icon v-if="isDark" name="sun" size="md" />
            <Icon v-else name="moon" size="md" />
          </button>
          <router-link
            :to="isAuthenticated ? dashboardPath : '/login'"
            class="inline-flex min-h-10 shrink-0 items-center justify-center rounded-lg bg-gray-900 px-4 py-2 text-sm font-medium text-white hover:bg-gray-800 dark:bg-white dark:text-gray-900 dark:hover:bg-gray-200"
          >
            {{ isAuthenticated ? t('home.dashboard') : t('home.login') }}
          </router-link>
        </div>
      </nav>
    </header>

    <main class="flex min-w-0 flex-1 items-center justify-center px-4 py-16 sm:px-6">
      <div class="min-w-0 max-w-2xl text-center">
        <img
          :src="siteLogo || '/logo.svg'"
          alt="Logo"
          class="mx-auto mb-6 h-20 w-20 rounded-2xl object-contain"
        />
        <h1 class="[overflow-wrap:anywhere] text-3xl font-bold md:text-4xl">{{ siteName }}</h1>
        <p class="mt-4 whitespace-pre-wrap [overflow-wrap:anywhere] text-base text-gray-600 dark:text-dark-300">{{ siteSubtitle }}</p>
        <router-link
          :to="isAuthenticated ? dashboardPath : '/login'"
          class="mt-8 inline-flex min-h-10 items-center justify-center rounded-lg bg-primary-600 px-5 py-2.5 text-sm font-medium text-white hover:bg-primary-700"
        >
          {{ isAuthenticated ? t('home.goToDashboard') : t('home.login') }}
        </router-link>
      </div>
    </main>

    <footer class="min-w-0 border-t border-gray-200 px-4 py-5 text-center text-sm text-gray-500 [overflow-wrap:anywhere] sm:px-6 dark:border-dark-800 dark:text-dark-400">
      &copy; {{ currentYear }} {{ siteName }}
    </footer>
  </div>

  <!-- Default public home; custom and compact home settings take precedence. -->
  <div v-else class="public-home min-h-screen bg-white text-zinc-950 dark:bg-[#09090b] dark:text-zinc-50">
    <!-- Top Signup Bonus Promo Bar -->
    <div
      v-if="showSignupPromoBanner"
      role="region"
      :aria-label="landing.promoBannerLabel"
      data-testid="home-signup-promo-banner"
      class="relative border-b border-emerald-500/20 bg-gradient-to-r from-zinc-950 via-emerald-950 to-zinc-950 text-zinc-50 dark:border-emerald-400/20 dark:from-[#081713] dark:via-[#0b271e] dark:to-[#081713]"
    >
      <div class="mx-auto flex min-h-10 max-w-[1280px] flex-wrap items-center justify-center gap-x-2.5 gap-y-1.5 px-10 py-2 text-center text-xs sm:text-[13px]">
        <span class="inline-flex shrink-0 items-center gap-1 rounded-full bg-emerald-500/20 px-2.5 py-0.5 text-[11px] font-semibold tracking-wide text-emerald-300 ring-1 ring-inset ring-emerald-400/30">
          <Gift :size="12" aria-hidden="true" />
          <span>{{ landing.promoBadge }}</span>
        </span>
        <span class="font-medium text-zinc-100">
          {{ promoBannerText }}
        </span>
        <RouterLink
          :to="promoActionPath"
          data-testid="home-signup-promo-cta"
          class="inline-flex shrink-0 items-center gap-1 rounded-full bg-emerald-400 px-3 py-0.5 text-xs font-semibold text-zinc-950 transition-colors hover:bg-emerald-300 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-emerald-300"
          @pointerenter="prefetchPath(promoActionPath)"
          @focus="prefetchPath(promoActionPath)"
        >
          <span>{{ isAuthenticated ? landing.promoCtaAuthenticated : promoBannerCta }}</span>
          <ArrowRight :size="12" aria-hidden="true" />
        </RouterLink>
      </div>
      <button
        type="button"
        data-testid="home-signup-promo-dismiss"
        :aria-label="landing.promoDismiss"
        class="absolute right-2.5 top-1/2 flex h-7 w-7 -translate-y-1/2 items-center justify-center rounded-md text-zinc-400 transition-colors hover:bg-white/10 hover:text-white focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-emerald-300"
        @click="promoBannerDismissed = true"
      >
        <X :size="14" aria-hidden="true" />
      </button>
    </div>

    <PublicSiteHeader variant="landing" />

    <main>
      <!-- Hero Section: OpenRouter × Vercel × Linear × Resend Aesthetic -->
      <section class="hero-surface relative overflow-hidden pb-16 pt-10 sm:pb-20 sm:pt-14" aria-labelledby="hero-heading">
        <div class="hero-grid-bg pointer-events-none absolute inset-0" aria-hidden="true" />
        <div class="hero-spotlight pointer-events-none absolute inset-x-0 top-0 h-[380px]" aria-hidden="true" />

        <div class="relative mx-auto max-w-[1280px] px-4 sm:px-6 lg:px-8">
          <div class="mx-auto max-w-3xl text-center">
            <!-- Announcement Pill -->
            <RouterLink
              v-if="showModelPlazaEntry && featuredModel"
              :to="modelLink(featuredModel)"
              class="featured-model-announcement inline-flex max-w-full items-center gap-2 rounded-full border border-zinc-200/90 bg-zinc-50/90 py-1 pl-3 pr-2.5 text-xs font-medium text-zinc-700 transition-colors hover:border-zinc-300 hover:bg-zinc-100/80 dark:border-white/10 dark:bg-white/[0.03] dark:text-zinc-300 dark:hover:border-white/20 dark:hover:bg-white/[0.06]"
              :aria-label="t('publicHome.announcement.label', { model: featuredModel })"
              @pointerenter="prefetchPath(modelLink(featuredModel))"
              @focus="prefetchPath(modelLink(featuredModel))"
            >
              <span class="relative flex h-2 w-2 shrink-0" aria-hidden="true">
                <span class="absolute inline-flex h-full w-full animate-ping rounded-full bg-emerald-400 opacity-65" />
                <span class="relative inline-flex h-2 w-2 rounded-full bg-emerald-500" />
              </span>
              <span class="truncate">
                {{ t('publicHome.announcement.newModel') }} ·
                <span class="font-mono text-zinc-950 dark:text-white">{{ featuredModel }}</span>
              </span>
              <ArrowRight :size="13" class="shrink-0 text-zinc-400" aria-hidden="true" />
            </RouterLink>
            <RouterLink
              v-else
              :to="localizedPublicPath('/quickstart', locale)"
              class="inline-flex max-w-full items-center gap-2 rounded-full border border-zinc-200/90 bg-zinc-50/90 py-1 pl-3 pr-2.5 text-xs font-medium text-zinc-700 transition-colors hover:border-zinc-300 hover:bg-zinc-100/80 dark:border-white/10 dark:bg-white/[0.03] dark:text-zinc-300 dark:hover:border-white/20 dark:hover:bg-white/[0.06]"
              @pointerenter="prefetchPath(localizedPublicPath('/quickstart', locale))"
              @focus="prefetchPath(localizedPublicPath('/quickstart', locale))"
            >
              <span class="h-2 w-2 shrink-0 rounded-full bg-emerald-500" aria-hidden="true" />
              <span class="truncate">{{ landing.guide }}</span>
              <ArrowRight :size="13" class="shrink-0 text-zinc-400" aria-hidden="true" />
            </RouterLink>

            <!-- Display Headline -->
            <h1
              id="hero-heading"
              class="mt-5 text-[clamp(1.85rem,3.4vw,2.75rem)] font-semibold leading-[1.15] tracking-[-0.03em] text-zinc-950 dark:text-zinc-50"
            >
              <span class="block">{{ landing.titleLine1 }}</span>
              <span class="block text-zinc-500 dark:text-zinc-400">{{ landing.titleLine2 }}</span>
            </h1>

            <!-- Subheadline -->
            <p class="mx-auto mt-4 max-w-[640px] text-[15px] leading-[1.65] text-zinc-600 sm:text-[16px] dark:text-zinc-400">
              {{ heroSubtitle }}
            </p>

            <!-- Action Row + Inline Base URL Copy Pill -->
            <div class="mt-6 flex flex-wrap items-center justify-center gap-3">
              <RouterLink
                :to="startPath"
                class="inline-flex h-10 items-center justify-center gap-2 rounded-lg bg-zinc-950 px-5 text-sm font-medium text-white transition-colors hover:bg-zinc-800 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-zinc-950 dark:bg-white dark:text-zinc-950 dark:hover:bg-zinc-200 dark:focus-visible:outline-white"
                @pointerenter="prefetchPath(startPath)"
                @focus="prefetchPath(startPath)"
              >
                <span>{{ landing.getKey }}</span>
                <ArrowRight :size="15" aria-hidden="true" />
              </RouterLink>

              <RouterLink
                v-if="showModelPlazaEntry"
                :to="localizedPublicPath('/model-plaza', locale)"
                class="inline-flex h-10 items-center justify-center gap-2 rounded-lg border border-zinc-200 bg-white px-5 text-sm font-medium text-zinc-900 transition-colors hover:border-zinc-300 hover:bg-zinc-50 dark:border-white/[0.12] dark:bg-white/[0.03] dark:text-zinc-100 dark:hover:border-white/20 dark:hover:bg-white/[0.06]"
                @pointerenter="prefetchPath(localizedPublicPath('/model-plaza', locale))"
                @focus="prefetchPath(localizedPublicPath('/model-plaza', locale))"
              >
                <span>{{ landing.exploreModels }}</span>
              </RouterLink>

              <RouterLink
                v-else
                to="/playground"
                class="inline-flex h-10 items-center justify-center gap-2 rounded-lg border border-zinc-200 bg-white px-5 text-sm font-medium text-zinc-900 transition-colors hover:border-zinc-300 hover:bg-zinc-50 dark:border-white/[0.12] dark:bg-white/[0.03] dark:text-zinc-100 dark:hover:border-white/20 dark:hover:bg-white/[0.06]"
                @pointerenter="prefetchPath('/playground')"
                @focus="prefetchPath('/playground')"
              >
                <span>{{ landing.tryPlayground }}</span>
              </RouterLink>

              <button
                type="button"
                class="inline-flex h-10 max-w-full items-center gap-2.5 rounded-lg border border-zinc-200/90 bg-zinc-50/90 px-3.5 font-mono text-xs text-zinc-700 transition-colors hover:border-zinc-300 hover:bg-zinc-100 dark:border-white/10 dark:bg-white/[0.03] dark:text-zinc-300 dark:hover:border-white/20 dark:hover:bg-white/[0.06]"
                :aria-label="landing.copyBaseUrl"
                :title="landing.copyBaseUrl"
                @click="copyToClipboard(baseUrlV1)"
              >
                <span class="truncate">{{ baseUrlV1 }}</span>
                <Check v-if="copied" :size="13" class="shrink-0 text-emerald-600 dark:text-emerald-400" aria-hidden="true" />
                <Copy v-else :size="13" class="shrink-0 text-zinc-400" aria-hidden="true" />
              </button>
            </div>

            <!-- Compatibility Micro-Strip -->
            <p class="mt-5 flex flex-wrap items-center justify-center gap-x-2 gap-y-1 text-xs text-zinc-600 dark:text-zinc-400">
              <span class="font-medium text-zinc-700 dark:text-zinc-300">{{ landing.worksWith }}</span>
              <span>Claude Code</span>
              <span aria-hidden="true">·</span>
              <span>Cursor</span>
              <span aria-hidden="true">·</span>
              <span>Codex CLI</span>
              <span aria-hidden="true">·</span>
              <span>Cline</span>
              <span aria-hidden="true">·</span>
              <span>OpenAI SDK</span>
              <span aria-hidden="true">·</span>
              <span>Anthropic SDK</span>
              <span aria-hidden="true">·</span>
              <span class="text-emerald-700 dark:text-emerald-400">{{ landing.zdrBadge }}</span>
              <span aria-hidden="true">·</span>
              <span>{{ landing.usdBadge }}</span>
            </p>
          </div>

          <!-- Hero Interactive Code / Gateway Terminal Frame -->
          <div id="quick-start" class="mt-10 scroll-mt-24 sm:mt-12">
            <GatewayDashboardDemo
              :start-path="startPath"
              :site-name="siteName"
              :site-logo="siteLogo"
              :gateway-root="gatewayRoot"
              :featured-model="featuredModel"
              :show-model-plaza="showModelPlazaEntry"
              :stats="showModelPlazaEntry && marketData ? catalogStats : []"
            />
          </div>
        </div>
      </section>

      <GatewayHomeFeatures
        :site-name="siteName"
        :providers="providers"
        :groups="marketGroups"
        :show-model-plaza="showModelPlazaEntry"
        :show-monitor="showMonitor"
        :pricing-loading="marketLoading"
      />

      <GatewaySavingsCalculator
        :groups="calculatorGroups"
        :start-path="startPath"
        :is-authenticated="isAuthenticated"
      />

      <GatewayHomeDetails
        :site-name="siteName"
        :providers="providers"
        :model-count="catalogModels.length"
        :group-count="marketGroups.length"
        :show-models="showModelPlazaEntry"
        :show-monitor="showMonitor"
        :gateway-root="gatewayRoot"
        :start-path="startPath"
        :is-authenticated="isAuthenticated"
      />
    </main>

    <PublicSiteFooter variant="landing" :providers="providers" />
  </div>
</template>

<script setup lang="ts">
import { ArrowRight, Check, Copy, Gift, Newspaper, X } from '@lucide/vue'
import { ref, computed, defineAsyncComponent, onMounted, onBeforeUnmount, watch } from 'vue'
import { getActivePinia } from 'pinia'
import { useI18n } from 'vue-i18n'
import { localizedPublicPath } from '@/i18n/localeConfig'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import { useThemeStore } from '@/stores/theme'
import { useOptionalPublicCacheStore } from '@/stores/publicCache'
import { useClipboard } from '@/composables/useClipboard'
import { prefetchPath } from '@/composables/useRoutePrefetch'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import PublicSiteHeader from '@/components/public/PublicSiteHeader.vue'
import PublicSiteFooter from '@/components/public/PublicSiteFooter.vue'
import GatewayDashboardDemo from '@/components/public/home/GatewayDashboardDemo.vue'
import GatewayHomeFeatures from '@/components/public/home/GatewayHomeFeatures.vue'
import { landingCopy } from '@/components/public/home/landingCopy'
import { sanitizeUrl } from '@/utils/url'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import {
  getModelPlaza,
  getPublicGroups,
  type ModelPlazaGroup,
  type ModelPlazaResponse,
  type PlazaModel,
} from '@/api/modelPlaza'
import { BILLING_MODE_TOKEN } from '@/constants/channel'

const GatewaySavingsCalculator = defineAsyncComponent(
  () => import('@/components/public/home/GatewaySavingsCalculator.vue'),
)
const GatewayHomeDetails = defineAsyncComponent(
  () => import('@/components/public/home/GatewayHomeDetails.vue'),
)

const { t, locale } = useI18n()
const authStore = useAuthStore()
const appStore = useAppStore()
const publicCache = useOptionalPublicCacheStore()
const { copied, copyToClipboard } = useClipboard()
const landing = computed(() => landingCopy(locale.value))

// Custom and compact home options retain their existing priority and behavior.
const siteName = computed(() => appStore.cachedPublicSettings?.site_name || appStore.siteName || 'Sub2API')
const siteLogo = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || t('publicHome.siteSubtitle'))
const heroSubtitle = computed(() => {
  const subtitle = appStore.cachedPublicSettings?.site_subtitle?.trim()
  return subtitle && subtitle !== 'Subscription to API Conversion Platform' ? subtitle : landing.value.description
})
const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || ''))
const homeContent = computed(() => appStore.cachedPublicSettings?.home_content || '')
const hasHomeContent = computed(() => homeContent.value.trim().length > 0)
const compactHomeEnabled = computed(() => appStore.cachedPublicSettings?.compact_home_enabled === true)
const modelPlazaEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))
const isHomeContentUrl = computed(() => {
  const content = homeContent.value.trim()
  return content.startsWith('http://') || content.startsWith('https://')
})

const isAuthenticated = computed(() => authStore.isAuthenticated)
const modelPlazaRequiresAuth = computed(() => appStore.cachedPublicSettings?.model_plaza_require_auth === true)
const showModelPlazaEntry = computed(() => modelPlazaEnabled.value && (isAuthenticated.value || !modelPlazaRequiresAuth.value))
const dashboardPath = computed(() => authStore.isAdmin ? '/admin/dashboard' : '/dashboard')
const registrationEnabled = computed(() => appStore.cachedPublicSettings?.registration_enabled === true)
const startPath = computed(() => isAuthenticated.value ? dashboardPath.value : registrationEnabled.value ? '/register' : '/login')
const promoBannerDismissed = ref(false)
const signupTrialCreditAmount = computed(() => {
  const settings = appStore.cachedPublicSettings
  if (settings?.trial_credit_enabled !== true) return 0
  const amount = Number(settings?.trial_credit_signup_amount ?? 0)
  return Number.isFinite(amount) && amount > 0 ? amount : 0
})
const formattedSignupTrialAmount = computed(() => {
  const amount = signupTrialCreditAmount.value
  if (amount <= 0) return ''
  return Number.isInteger(amount) ? String(amount) : amount.toFixed(2).replace(/\.?0+$/, '')
})
const showSignupPromoBanner = computed(
  () => !promoBannerDismissed.value && signupTrialCreditAmount.value > 0,
)
const promoBannerText = computed(() =>
  landing.value.promoText.replace(/\{amount\}/g, formattedSignupTrialAmount.value),
)
const promoBannerCta = computed(() =>
  landing.value.promoCta.replace(/\{amount\}/g, formattedSignupTrialAmount.value),
)
const promoActionPath = computed(() =>
  isAuthenticated.value
    ? dashboardPath.value
    : appStore.cachedPublicSettings?.registration_enabled === false
      ? '/login'
      : '/register',
)
const currentYear = computed(() => new Date().getFullYear())
const featuredModel = ref('')
const marketData = ref<ModelPlazaResponse | null>(null)
const publicGroups = ref<ModelPlazaGroup[]>([])
const marketLoading = ref(false)

function applyMarketData(data: ModelPlazaResponse) {
  marketData.value = data
  const latestModel = data.latest_models?.[0]?.name
  featuredModel.value = typeof latestModel === 'string' ? latestModel.trim() : ''
}
const marketGroups = computed(() => marketData.value?.groups ?? [])
const calculatorGroups = computed(() => (marketGroups.value.length > 0 ? marketGroups.value : publicGroups.value))
const catalogModels = computed(() => {
  const models = new Map<string, PlazaModel>()
  for (const group of marketGroups.value) {
    for (const model of group.models) models.set(`${model.platform}:${model.name}`, model)
  }
  return [...models.values()]
})
const providers = computed(() => {
  const counts = new Map<string, number>()
  for (const model of catalogModels.value) counts.set(model.platform, (counts.get(model.platform) ?? 0) + 1)
  return [...counts].map(([name, count]) => ({ name, count })).sort((a, b) => b.count - a.count)
})
const showMonitor = computed(() => isFeatureFlagEnabled(FeatureFlags.channelMonitor))
const catalogStats = computed(() => [
  { value: catalogModels.value.length, label: t('publicSite.market.availableModels') },
  { value: providers.value.length, label: t('publicSite.market.providers') },
  { value: new Set(marketGroups.value.flatMap(group => group.models.map(model => model.pricing?.billing_mode || BILLING_MODE_TOKEN))).size, label: landing.value.billingModes },
  { value: marketGroups.value.length, label: t('publicSite.market.groups') },
])
const modelLink = (modelName: string) => localizedPublicPath(`/models/${encodeURIComponent(modelName)}`, locale.value)
const canLoadFeaturedModel = computed(() =>
  !hasHomeContent.value && !compactHomeEnabled.value && showModelPlazaEntry.value &&
  (!appStore.backendModeEnabled || authStore.isAdmin)
)
const canLoadPublicGroups = computed(() =>
  !hasHomeContent.value && !compactHomeEnabled.value &&
  (!appStore.backendModeEnabled || authStore.isAdmin)
)
marketLoading.value = Boolean(canLoadFeaturedModel.value && !publicCache?.peekModelPlaza(locale.value))
const featuredModelRefreshInterval = 60_000
let featuredModelMounted = false
let featuredModelRequest: AbortController | null = null
let featuredModelTimer: ReturnType<typeof setTimeout> | null = null
let featuredModelGeneration = 0
let refreshFeaturedModelAfterRequest = false
let publicGroupsRequest: AbortController | null = null
let publicGroupsGeneration = 0
let refreshPublicGroupsAfterRequest = false

function clearFeaturedModelTimer() {
  if (featuredModelTimer !== null) {
    clearTimeout(featuredModelTimer)
    featuredModelTimer = null
  }
}

function resetFeaturedModel() {
  clearFeaturedModelTimer()
  featuredModel.value = ''
  marketData.value = null
  marketLoading.value = Boolean(canLoadFeaturedModel.value && !publicCache?.peekModelPlaza(locale.value))
  featuredModelGeneration++
  refreshFeaturedModelAfterRequest = false
  featuredModelRequest?.abort()
}

function resetPublicGroups() {
  publicGroups.value = []
  publicGroupsGeneration++
  refreshPublicGroupsAfterRequest = false
  publicGroupsRequest?.abort()
}

async function refreshPublicGroups() {
  if (!featuredModelMounted || !canLoadPublicGroups.value || document.visibilityState !== 'visible') return
  if (marketGroups.value.length > 0) return
  if (publicGroupsRequest) {
    refreshPublicGroupsAfterRequest = true
    return
  }

  const controller = new AbortController()
  const generation = publicGroupsGeneration
  publicGroupsRequest = controller
  try {
    const data = publicCache
      ? await publicCache.getPublicGroups({
          locale: locale.value,
          signal: controller.signal,
          onUpdate: (fresh) => {
            if (!controller.signal.aborted && featuredModelMounted && generation === publicGroupsGeneration && canLoadPublicGroups.value) {
              publicGroups.value = Array.isArray(fresh?.groups) ? fresh.groups : []
            }
          },
        })
      : await getPublicGroups({ signal: controller.signal })
    if (controller.signal.aborted || !featuredModelMounted || generation !== publicGroupsGeneration || !canLoadPublicGroups.value) return
    publicGroups.value = Array.isArray(data?.groups) ? data.groups : []
  } catch {
    if (!controller.signal.aborted && featuredModelMounted && generation === publicGroupsGeneration) {
      publicGroups.value = []
    }
  } finally {
    if (publicGroupsRequest === controller) publicGroupsRequest = null
    if (featuredModelMounted && canLoadPublicGroups.value && document.visibilityState === 'visible' && refreshPublicGroupsAfterRequest) {
      refreshPublicGroupsAfterRequest = false
      if (marketGroups.value.length === 0) {
        void refreshPublicGroups()
      }
    }
  }
}

async function refreshFeaturedModel() {
  if (!featuredModelMounted || !canLoadFeaturedModel.value || document.visibilityState !== 'visible') return
  clearFeaturedModelTimer()
  // Wait for cancellation/completion before starting another request.
  if (featuredModelRequest) {
    refreshFeaturedModelAfterRequest = true
    return
  }

  const controller = new AbortController()
  const generation = featuredModelGeneration
  featuredModelRequest = controller
  try {
    const data = publicCache
      ? await publicCache.getModelPlaza({
          locale: locale.value,
          signal: controller.signal,
          onUpdate: (fresh) => {
            if (!controller.signal.aborted && featuredModelMounted && generation === featuredModelGeneration && canLoadFeaturedModel.value) {
              applyMarketData(fresh)
              if (marketGroups.value.length === 0) {
                void refreshPublicGroups()
              }
            }
          },
        })
      : await getModelPlaza({ signal: controller.signal })
    if (controller.signal.aborted || !featuredModelMounted || generation !== featuredModelGeneration || !canLoadFeaturedModel.value) return
    applyMarketData(data)
    marketLoading.value = false
    if (marketGroups.value.length === 0) {
      void refreshPublicGroups()
    }
  } catch {
    if (!controller.signal.aborted && featuredModelMounted && generation === featuredModelGeneration) {
      featuredModel.value = ''
      marketData.value = null
      marketLoading.value = false
      void refreshPublicGroups()
    }
  } finally {
    if (featuredModelRequest === controller) featuredModelRequest = null
    if (featuredModelMounted && canLoadFeaturedModel.value && document.visibilityState === 'visible') {
      if (refreshFeaturedModelAfterRequest) {
        refreshFeaturedModelAfterRequest = false
        void refreshFeaturedModel()
      } else {
        featuredModelTimer = setTimeout(() => void refreshFeaturedModel(), featuredModelRefreshInterval)
      }
    }
  }
}

function handleFeaturedModelVisibility() {
  clearFeaturedModelTimer()
  if (document.visibilityState !== 'visible') {
    featuredModelGeneration++
    refreshFeaturedModelAfterRequest = false
    featuredModelRequest?.abort()
    publicGroupsGeneration++
    refreshPublicGroupsAfterRequest = false
    publicGroupsRequest?.abort()
    return
  }
  if (canLoadFeaturedModel.value) {
    void refreshFeaturedModel()
  } else if (canLoadPublicGroups.value) {
    void refreshPublicGroups()
  }
}

watch(
  [canLoadFeaturedModel, canLoadPublicGroups, modelPlazaRequiresAuth, isAuthenticated, () => authStore.user?.id, () => authStore.token, () => locale.value],
  () => {
    // Anonymous and signed-in catalogs/groups may contain different private models, multipliers, or locales.
    resetFeaturedModel()
    resetPublicGroups()
    if (canLoadFeaturedModel.value) {
      void refreshFeaturedModel()
    } else if (canLoadPublicGroups.value) {
      void refreshPublicGroups()
    }
  },
  { flush: 'sync' }
)

const gatewayRoot = computed(() => {
  const configured = sanitizeUrl(appStore.cachedPublicSettings?.api_base_url || appStore.apiBaseUrl || '')
  return (configured || window.location.origin).replace(/\/+$/, '').replace(/\/v1$/, '')
})
const baseUrlV1 = computed(() => `${gatewayRoot.value}/v1`)

// The compact variant keeps its existing theme control, synced with themeStore when Pinia is active.
const themeStore = getActivePinia() ? useThemeStore() : null
const fallbackIsDark = ref(document.documentElement.classList.contains('dark'))
const isDark = computed(() => (themeStore ? themeStore.isDark : fallbackIsDark.value))
function toggleTheme() {
  if (themeStore) {
    themeStore.toggleDark()
    return
  }
  fallbackIsDark.value = !fallbackIsDark.value
  document.documentElement.classList.toggle('dark', fallbackIsDark.value)
  if (fallbackIsDark.value) document.body.setAttribute('arco-theme', 'dark')
  else document.body.removeAttribute('arco-theme')
  localStorage.setItem('theme', fallbackIsDark.value ? 'dark' : 'light')
}
function initTheme() {
  if (themeStore) {
    themeStore.init()
    return
  }
  const savedTheme = localStorage.getItem('theme')
  if (savedTheme === 'dark' || (!savedTheme && window.matchMedia('(prefers-color-scheme: dark)').matches)) {
    fallbackIsDark.value = true
    document.documentElement.classList.add('dark')
    document.body.setAttribute('arco-theme', 'dark')
  }
}
onMounted(() => {
  initTheme()
  authStore.checkAuth()
  if (!appStore.publicSettingsLoaded) appStore.fetchPublicSettings()
  featuredModelMounted = true
  if (canLoadFeaturedModel.value) {
    const cached = publicCache?.peekModelPlaza(locale.value)
    if (cached) {
      applyMarketData(cached)
      marketLoading.value = false
    }
  } else {
    marketLoading.value = false
  }
  if (canLoadPublicGroups.value && marketGroups.value.length === 0) {
    const cachedGroups = publicCache?.peekPublicGroups(locale.value)
    if (cachedGroups) publicGroups.value = cachedGroups.groups
  }
  document.addEventListener('visibilitychange', handleFeaturedModelVisibility)
  if (canLoadFeaturedModel.value) {
    void refreshFeaturedModel()
  } else if (canLoadPublicGroups.value) {
    void refreshPublicGroups()
  }
})
onBeforeUnmount(() => {
  featuredModelMounted = false
  resetFeaturedModel()
  resetPublicGroups()
  document.removeEventListener('visibilitychange', handleFeaturedModelVisibility)
})
</script>

<style scoped>
@font-face {
  font-family: 'Gateway Inter';
  src: url('@/assets/fonts/inter-variable.woff2') format('woff2');
  font-style: normal;
  font-weight: 100 900;
  font-display: swap;
}

.public-home {
  font-family: var(--font-body, 'Gateway Inter', Inter, system-ui, -apple-system, BlinkMacSystemFont, 'PingFang SC', 'Microsoft YaHei', sans-serif);
}

.hero-grid-bg {
  background-image:
    linear-gradient(to right, rgb(9 9 11 / 4.5%) 1px, transparent 1px),
    linear-gradient(to bottom, rgb(9 9 11 / 4.5%) 1px, transparent 1px);
  background-size: 48px 48px;
  mask-image: radial-gradient(ellipse 75% 65% at 50% 0%, #000 35%, transparent 100%);
  -webkit-mask-image: radial-gradient(ellipse 75% 65% at 50% 0%, #000 35%, transparent 100%);
}

html.dark .hero-grid-bg {
  background-image:
    linear-gradient(to right, rgb(255 255 255 / 4.5%) 1px, transparent 1px),
    linear-gradient(to bottom, rgb(255 255 255 / 4.5%) 1px, transparent 1px);
}

.hero-spotlight {
  background: radial-gradient(ellipse 60% 60% at 50% 0%, rgb(16 185 129 / 6%), transparent 75%);
}

html.dark .hero-spotlight {
  background: radial-gradient(ellipse 60% 65% at 50% 0%, rgb(52 211 153 / 9%), transparent 75%);
}
</style>
