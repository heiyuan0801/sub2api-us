<script setup lang="ts">
import { RouterView, useRouter, useRoute } from 'vue-router'
import { computed, defineAsyncComponent, onMounted, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AConfigProvider from '@arco-design/web-vue/es/config-provider'
import type { ArcoLang } from '@arco-design/web-vue/es/locale/interface'
import { defaultArcoLocale, loadArcoLocale } from '@/plugins/arco'
import Toast from '@/components/common/Toast.vue'
import NavigationProgress from '@/components/common/NavigationProgress.vue'
import { resolveRouteDocumentTitle } from '@/router/title'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useSubscriptionStore } from '@/stores/subscriptions'
import { useAnnouncementStore } from '@/stores/announcements'
import { useAdminComplianceStore } from '@/stores/adminCompliance'
import { useAdminSettingsStore } from '@/stores/adminSettings'
import { useThemeStore } from '@/stores/theme'
import { getSetupStatus } from '@/api/setup'
import { updateFavicon } from '@/utils/branding'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { resolveSiteBillingMode } from '@/utils/siteBillingMode'
import { ensureFullLocaleLoaded, getLocale } from '@/i18n'
import { isLocaleCode } from '@/i18n/localeConfig'
import { indexablePublicQuery, localizedSeoCopy, publicRouteSeo, writePageHead } from '@/utils/publicSeo'
import { DEFAULT_BLOG_COVER } from '@/utils/blogMedia'

const FestivalPromo = defineAsyncComponent(() => import('@/components/festival/FestivalPromo.vue'))
const AdminComplianceDialog = defineAsyncComponent(
  () => import('@/components/admin/AdminComplianceDialog.vue')
)
const AnnouncementPopup = defineAsyncComponent(
  () => import('@/components/common/AnnouncementPopup.vue')
)

const router = useRouter()
const route = useRoute()
const { locale } = useI18n()
const arcoLocale = ref<ArcoLang>(defaultArcoLocale)

watch(
  locale,
  async (nextLocale) => {
    const resolved = await loadArcoLocale(nextLocale)
    if (locale.value === nextLocale) {
      arcoLocale.value = resolved
    }
  },
  { immediate: true }
)

const appStore = useAppStore()
const authStore = useAuthStore()
const subscriptionStore = useSubscriptionStore()
const announcementStore = useAnnouncementStore()
const adminComplianceStore = useAdminComplianceStore()
const adminSettingsStore = useAdminSettingsStore()
const themeStore = useThemeStore()
themeStore.init()

let previousHeadPath = ''

function updateDocumentHead() {
  const settings = appStore.cachedPublicSettings
  const customMenuItems = [
    ...(settings?.custom_menu_items ?? []),
    ...(authStore.isAdmin ? adminSettingsStore.customMenuItems : []),
  ]
  const siteName = appStore.siteName.trim() || 'Sub2API'
  const fallbackTitle = resolveRouteDocumentTitle(route, siteName, customMenuItems, {
    billingMode: resolveSiteBillingMode(settings),
  })
  if (
    route.name === 'DocsArticle'
    || route.name === 'BlogArticle'
    || route.name === 'ModelDetail'
    || route.name === 'ProviderPricing'
    || route.name === 'CompareCompetitor'
    || route.name === 'ToolGuide'
  ) {
    // The server already resolves the public metadata on a direct visit. On client navigation
    // clear the old route's metadata while the article view loads the new publication.
    if (previousHeadPath && previousHeadPath !== route.path) {
      writePageHead({ title: fallbackTitle, siteName, noIndex: true })
    }
    previousHeadPath = route.path
    return
  }
  previousHeadPath = route.path
  const page = publicRouteSeo(route.name)
  const marketRestricted = page?.key === 'market' && (settings?.model_plaza_enabled !== true || settings.model_plaza_require_auth === true)
  if (!page || marketRestricted || appStore.backendModeEnabled || !indexablePublicQuery(route.query)) {
    writePageHead({ title: fallbackTitle, siteName, noIndex: true })
    return
  }

  const urlLocale = isLocaleCode(route.query.lang) ? route.query.lang : undefined
  const copy = localizedSeoCopy(page)
  const customHome = page.key === 'home' && Boolean(settings?.home_content?.trim())
  writePageHead({
    title: customHome ? siteName : `${copy.title} · ${siteName}`,
    description: customHome ? settings?.site_subtitle?.trim() || undefined : copy.description,
    siteName,
    siteLogo: page.key === 'blog' ? DEFAULT_BLOG_COVER : appStore.siteLogo,
    supportEmail: settings?.support_email,
    supportDiscordUrl: settings?.support_discord_url,
    path: page.path,
    type: page.type,
    locale: customHome ? undefined : getLocale(),
    urlLocale,
    translated: page.key === 'home' ? !customHome : page.translated,
  })
}

// Watch for site settings changes and update favicon/title
watch(
  () => appStore.siteLogo,
  (newLogo) => {
    if (newLogo) {
      updateFavicon(newLogo)
    }
  },
  { immediate: true }
)

watch(
  [
    () => route.fullPath,
    () => route.meta.title,
    () => route.meta.titleKey,
    getLocale,
    () => appStore.siteName,
    () => appStore.siteLogo,
    () => appStore.cachedPublicSettings,
    () => authStore.isAdmin,
    () => adminSettingsStore.customMenuItems,
  ],
  updateDocumentHead,
  { deep: true, immediate: true }
)

// Watch for authentication state and manage subscription data + announcements
function onVisibilityChange() {
  if (document.visibilityState === 'visible' && authStore.isAuthenticated) {
    announcementStore.fetchAnnouncements()
  }
}

function onAdminComplianceRequired(event: Event) {
  const detail = (event as CustomEvent<Record<string, string>>).detail || {}
  adminComplianceStore.requireAcknowledgement(detail)
}

// 订阅功能开关（opt-out）。关闭后不再预加载/轮询订阅接口；开关在登录后才到达时补启动，反向则清空。
const subscriptionFeatureEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.subscription))
// Keep campaign overlays out of onboarding, payment, embedded and admin flows.
const promoRoutes = new Set(['/', '/home', '/dashboard', '/keys', '/usage', '/monitor', '/subscriptions',
  '/affiliate', '/profile', '/redeem', '/model-plaza', '/notifications'])
const showFestivalPromo = computed(() => promoRoutes.has(route.path) && route.query?.embedded !== '1')
const showAnnouncementPopup = computed(
  () => authStore.isAuthenticated && Boolean(announcementStore.currentPopup)
)
const showAdminComplianceDialog = computed(
  () => authStore.isAuthenticated && authStore.isAdmin && adminComplianceStore.shouldShow
)

function startSubscriptionSync() {
  subscriptionStore.fetchActiveSubscriptions().catch((error) => {
    console.error('Failed to preload subscriptions:', error)
  })
  subscriptionStore.startPolling()
}

watch(subscriptionFeatureEnabled, (enabled) => {
  if (!authStore.isAuthenticated) return
  if (enabled) {
    startSubscriptionSync()
  } else {
    subscriptionStore.clear()
  }
})

watch(
  () => authStore.isAuthenticated,
  (isAuthenticated, oldValue) => {
    if (isAuthenticated) {
      // Warm full console/announcement strings in background for signed-in sessions
      // without blocking initial mount or public cold loads.
      void ensureFullLocaleLoaded()

      if (authStore.isAdmin) {
        adminComplianceStore.fetchStatus().catch((error) => {
          console.error('Failed to fetch admin compliance status:', error)
        })
      }

      // User logged in: preload subscriptions and start polling (skipped when the
      // subscription feature is switched off; see the flag watcher below)
      if (subscriptionFeatureEnabled.value) {
        startSubscriptionSync()
      }

      // Announcements: new login vs page refresh restore
      if (oldValue === false) {
        // New login: delay 3s then force fetch
        setTimeout(() => announcementStore.fetchAnnouncements(true), 3000)
      } else {
        // Page refresh restore (oldValue was undefined)
        announcementStore.fetchAnnouncements()
      }

      // Register visibility change listener
      document.addEventListener('visibilitychange', onVisibilityChange)
    } else {
      // User logged out: clear data and stop polling
      subscriptionStore.clear()
      announcementStore.reset()
      adminComplianceStore.reset()
      document.removeEventListener('visibilitychange', onVisibilityChange)
    }
  },
  { immediate: true }
)

watch(locale, (nextLocale) => {
  if (authStore.isAuthenticated) {
    void ensureFullLocaleLoaded(nextLocale)
  }
})

// Route change trigger (throttled by store)
router.afterEach(() => {
  if (authStore.isAuthenticated) {
    announcementStore.fetchAnnouncements()
  }
})

onBeforeUnmount(() => {
  document.removeEventListener('visibilitychange', onVisibilityChange)
  window.removeEventListener('admin-compliance-required', onAdminComplianceRequired)
})

onMounted(async () => {
  window.addEventListener('admin-compliance-required', onAdminComplianceRequired)

  // Check if setup is needed. When the backend injected window.__APP_CONFIG__,
  // setup is already complete so skip the redundant startup network round-trip.
  const hasInjectedConfig = typeof window !== 'undefined' && Boolean(window.__APP_CONFIG__)
  if (!hasInjectedConfig) {
    try {
      const status = await getSetupStatus()
      if (status.needs_setup && route.path !== '/setup') {
        router.replace('/setup')
        return
      }
    } catch {
      // If setup endpoint fails, assume normal mode and continue
    }
  }

  // Load public settings into appStore (will be cached for other components)
  await appStore.fetchPublicSettings()

  // Re-resolve document title now that site settings are available
  updateDocumentHead()
})
</script>

<template>
  <AConfigProvider :locale="arcoLocale">
    <NavigationProgress />
    <FestivalPromo v-if="showFestivalPromo && !showAnnouncementPopup && !showAdminComplianceDialog" />
    <RouterView />
    <Toast />
    <AnnouncementPopup v-if="showAnnouncementPopup" />
    <AdminComplianceDialog v-if="showAdminComplianceDialog" />
  </AConfigProvider>
</template>
