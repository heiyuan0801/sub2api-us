<template>
  <header
    class="public-header sticky top-0 z-40 border-b border-zinc-200/80 bg-white/80 text-zinc-950 backdrop-blur-md transition-colors dark:border-white/10 dark:bg-[#09090b]/80 dark:text-zinc-50"
    @keydown.esc="closeMobileNavigation"
  >
    <div class="mx-auto flex h-14 max-w-[1280px] items-center justify-between gap-4 px-4 sm:px-6 lg:px-8">
      <!-- Left: Brand -->
      <RouterLink
        :to="localizedPublicPath('/home', locale)"
        class="inline-flex min-w-0 shrink-0 items-center gap-2.5 text-[15px] font-semibold tracking-tight text-zinc-950 transition-opacity hover:opacity-85 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-zinc-950 dark:text-zinc-50 dark:focus-visible:outline-white"
        :aria-label="t('publicSite.nav.homeLabel', { siteName })"
        @pointerenter="onPrefetch(localizedPublicPath('/home', locale))"
        @focus="onPrefetch(localizedPublicPath('/home', locale))"
      >
        <img :src="siteLogo || '/logo.svg'" alt="" class="h-6 w-6 shrink-0 rounded-md object-contain" />
        <span class="max-w-[170px] truncate">{{ siteName }}</span>
      </RouterLink>

      <!-- Center: Utility Navigation (Desktop) -->
      <nav
        id="public-navigation"
        class="hidden items-center gap-1 lg:flex"
        :aria-label="t('publicSite.nav.mainNavigation')"
      >
        <RouterLink
          v-if="showModels"
          :to="localizedPublicPath('/model-plaza', locale)"
          class="nav-link"
          @pointerenter="onPrefetch(localizedPublicPath('/model-plaza', locale))"
          @focus="onPrefetch(localizedPublicPath('/model-plaza', locale))"
        >
          {{ t('publicSite.nav.models') }}
        </RouterLink>
        <RouterLink
          v-if="showSubscriptions"
          :to="localizedPublicPath('/plans', locale)"
          class="nav-link"
          @pointerenter="onPrefetch(localizedPublicPath('/plans', locale))"
          @focus="onPrefetch(localizedPublicPath('/plans', locale))"
        >
          {{ t('publicSite.nav.subscriptions') }}
        </RouterLink>
        <RouterLink
          to="/playground"
          class="nav-link"
          @pointerenter="onPrefetch('/playground')"
          @focus="onPrefetch('/playground')"
        >
          {{ t('nav.playground') }}
        </RouterLink>
        <RouterLink
          :to="localizedPublicPath('/quickstart', locale)"
          class="nav-link"
          @pointerenter="onPrefetch(localizedPublicPath('/quickstart', locale))"
          @focus="onPrefetch(localizedPublicPath('/quickstart', locale))"
        >
          {{ t('publicPortal.nav.quickstart') }}
        </RouterLink>
        <a
          v-if="docUrl"
          :href="docUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="nav-link"
        >
          <span>{{ t('docs.title') }}</span>
          <ArrowUpRight :size="12" class="opacity-60" aria-hidden="true" />
        </a>
        <RouterLink
          v-else
          :to="localizedPublicPath('/docs', locale)"
          class="nav-link"
          @pointerenter="onPrefetch(localizedPublicPath('/docs', locale))"
          @focus="onPrefetch(localizedPublicPath('/docs', locale))"
        >
          {{ t('docs.title') }}
        </RouterLink>
        <RouterLink
          :to="localizedPublicPath('/blog', locale)"
          class="nav-link"
          @pointerenter="onPrefetch(localizedPublicPath('/blog', locale))"
          @focus="onPrefetch(localizedPublicPath('/blog', locale))"
        >
          {{ t('blog.title') }}
        </RouterLink>
        <a
          v-if="statusPageUrl"
          :href="statusPageUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="nav-link inline-flex items-center gap-1.5"
        >
          <span class="relative flex h-1.5 w-1.5 shrink-0" aria-hidden="true">
            <span class="absolute inline-flex h-full w-full animate-ping rounded-full bg-emerald-400 opacity-60" />
            <span class="relative inline-flex h-1.5 w-1.5 rounded-full bg-emerald-500" />
          </span>
          <span>{{ t('publicPortal.nav.serviceStatus') }}</span>
        </a>
        <RouterLink
          v-else
          :to="localizedPublicPath('/status', locale)"
          class="nav-link inline-flex items-center gap-1.5"
          @pointerenter="onPrefetch(localizedPublicPath('/status', locale))"
          @focus="onPrefetch(localizedPublicPath('/status', locale))"
        >
          <span class="relative flex h-1.5 w-1.5 shrink-0" aria-hidden="true">
            <span class="absolute inline-flex h-full w-full animate-ping rounded-full bg-emerald-400 opacity-60" />
            <span class="relative inline-flex h-1.5 w-1.5 rounded-full bg-emerald-500" />
          </span>
          <span>{{ t('publicPortal.nav.serviceStatus') }}</span>
        </RouterLink>
      </nav>

      <!-- Right: Controls & Auth CTA -->
      <div class="flex shrink-0 items-center gap-1.5 sm:gap-2">
        <AnnouncementBell v-if="authStore.isAuthenticated" class="hidden sm:inline-flex" />

        <LocaleSwitcher
          compact
          class="header-locale"
          :locale-paths="localePaths"
        />

        <button
          type="button"
          class="inline-flex h-8 w-8 items-center justify-center rounded-lg text-zinc-500 transition-colors hover:bg-zinc-100 hover:text-zinc-950 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-zinc-950 dark:text-zinc-400 dark:hover:bg-white/10 dark:hover:text-white dark:focus-visible:outline-white"
          :aria-label="isDark ? t('publicSite.nav.lightMode') : t('publicSite.nav.darkMode')"
          :title="isDark ? t('publicSite.nav.lightMode') : t('publicSite.nav.darkMode')"
          @click="applyTheme(isDark ? 'light' : 'dark')"
        >
          <Sun v-if="isDark" :size="15" aria-hidden="true" />
          <Moon v-else :size="15" aria-hidden="true" />
        </button>

        <span class="mx-0.5 hidden h-4 w-px bg-zinc-200 sm:block dark:bg-white/10" aria-hidden="true" />

        <RouterLink
          v-if="authStore.isAuthenticated"
          :to="dashboardTarget"
          class="inline-flex h-8 items-center justify-center rounded-lg bg-zinc-950 px-3.5 text-[13px] font-medium text-white transition-colors hover:bg-zinc-800 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-zinc-950 dark:bg-white dark:text-zinc-950 dark:hover:bg-zinc-200 dark:focus-visible:outline-white"
          @pointerenter="onPrefetch(dashboardTarget)"
          @focus="onPrefetch(dashboardTarget)"
        >
          {{ t('publicSite.nav.console') }}
        </RouterLink>

        <template v-else>
          <RouterLink
            :to="loginTarget"
            class="hidden h-8 items-center justify-center rounded-lg px-2.5 text-[13px] font-medium text-zinc-600 transition-colors hover:text-zinc-950 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-zinc-950 sm:inline-flex dark:text-zinc-400 dark:hover:text-white dark:focus-visible:outline-white"
            @pointerenter="onPrefetch(loginTarget)"
            @focus="onPrefetch(loginTarget)"
          >
            {{ t('publicSite.nav.login') }}
          </RouterLink>
          <RouterLink
            :to="primaryCtaTarget"
            class="inline-flex h-8 items-center justify-center rounded-lg bg-zinc-950 px-3.5 text-[13px] font-medium text-white transition-colors hover:bg-zinc-800 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-zinc-950 dark:bg-white dark:text-zinc-950 dark:hover:bg-zinc-200 dark:focus-visible:outline-white"
            @pointerenter="onPrefetch(primaryCtaTarget)"
            @focus="onPrefetch(primaryCtaTarget)"
          >
            {{ copy.getKey }}
          </RouterLink>
        </template>

        <button
          ref="menuButton"
          type="button"
          class="inline-flex h-8 w-8 items-center justify-center rounded-lg text-zinc-600 transition-colors hover:bg-zinc-100 hover:text-zinc-950 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-zinc-950 lg:hidden dark:text-zinc-400 dark:hover:bg-white/10 dark:hover:text-white dark:focus-visible:outline-white"
          :aria-expanded="mobileOpen"
          aria-controls="public-mobile-navigation"
          :aria-label="mobileOpen ? t('publicSite.nav.closeNavigation') : t('publicSite.nav.openNavigation')"
          @click="mobileOpen = !mobileOpen"
        >
          <X v-if="mobileOpen" :size="17" aria-hidden="true" />
          <Menu v-else :size="17" aria-hidden="true" />
        </button>
      </div>
    </div>

    <!-- Mobile Menu Drawer -->
    <div
      v-if="mobileOpen"
      id="public-mobile-navigation"
      class="border-t border-zinc-200/80 bg-white/95 px-4 pb-5 pt-3 backdrop-blur-lg lg:hidden dark:border-white/10 dark:bg-[#09090b]/95"
    >
      <nav class="flex flex-col gap-1" :aria-label="t('publicSite.nav.mainNavigation')">
        <RouterLink
          v-if="showModels"
          :to="localizedPublicPath('/model-plaza', locale)"
          class="mobile-nav-link"
          @pointerenter="onPrefetch(localizedPublicPath('/model-plaza', locale))"
          @focus="onPrefetch(localizedPublicPath('/model-plaza', locale))"
          @click="mobileOpen = false"
        >
          {{ t('publicSite.nav.models') }}
        </RouterLink>
        <RouterLink
          v-if="showSubscriptions"
          :to="localizedPublicPath('/plans', locale)"
          class="mobile-nav-link"
          @pointerenter="onPrefetch(localizedPublicPath('/plans', locale))"
          @focus="onPrefetch(localizedPublicPath('/plans', locale))"
          @click="mobileOpen = false"
        >
          {{ t('publicSite.nav.subscriptions') }}
        </RouterLink>
        <RouterLink
          to="/playground"
          class="mobile-nav-link"
          @pointerenter="onPrefetch('/playground')"
          @focus="onPrefetch('/playground')"
          @click="mobileOpen = false"
        >
          {{ t('nav.playground') }}
        </RouterLink>
        <RouterLink
          :to="localizedPublicPath('/quickstart', locale)"
          class="mobile-nav-link"
          @pointerenter="onPrefetch(localizedPublicPath('/quickstart', locale))"
          @focus="onPrefetch(localizedPublicPath('/quickstart', locale))"
          @click="mobileOpen = false"
        >
          {{ t('publicPortal.nav.quickstart') }}
        </RouterLink>
        <RouterLink
          :to="localizedPublicPath('/docs', locale)"
          class="mobile-nav-link"
          @pointerenter="onPrefetch(localizedPublicPath('/docs', locale))"
          @focus="onPrefetch(localizedPublicPath('/docs', locale))"
          @click="mobileOpen = false"
        >
          {{ t('docs.title') }}
        </RouterLink>
        <a
          v-if="docUrl"
          :href="docUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="mobile-nav-link inline-flex items-center justify-between"
          @click="mobileOpen = false"
        >
          <span>{{ t('publicSite.nav.helpCenter') }}</span>
          <ArrowUpRight :size="14" class="opacity-60" aria-hidden="true" />
        </a>
        <RouterLink
          :to="localizedPublicPath('/blog', locale)"
          class="mobile-nav-link"
          @pointerenter="onPrefetch(localizedPublicPath('/blog', locale))"
          @focus="onPrefetch(localizedPublicPath('/blog', locale))"
          @click="mobileOpen = false"
        >
          {{ t('blog.title') }}
        </RouterLink>
        <a
          v-if="statusPageUrl"
          :href="statusPageUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="mobile-nav-link inline-flex items-center justify-between"
          @click="mobileOpen = false"
        >
          <span class="inline-flex items-center gap-2">
            <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" aria-hidden="true" />
            <span>{{ t('publicPortal.nav.serviceStatus') }}</span>
          </span>
          <ArrowUpRight :size="14" class="opacity-60" aria-hidden="true" />
        </a>
        <RouterLink
          v-else
          :to="localizedPublicPath('/status', locale)"
          class="mobile-nav-link inline-flex items-center gap-2"
          @click="mobileOpen = false"
        >
          <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" aria-hidden="true" />
          <span>{{ t('publicPortal.nav.serviceStatus') }}</span>
        </RouterLink>
        <RouterLink
          :to="localizedPublicPath('/support', locale)"
          class="mobile-nav-link"
          @click="mobileOpen = false"
        >
          {{ t('publicPortal.nav.support') }}
        </RouterLink>
        <RouterLink
          v-if="showMonitor"
          to="/monitor"
          class="mobile-nav-link"
          @click="mobileOpen = false"
        >
          {{ t('nav.channelStatus') }}
        </RouterLink>
      </nav>

      <div
        v-if="!authStore.isAuthenticated"
        class="mt-3 flex items-center gap-2 border-t border-zinc-200/80 pt-3 sm:hidden dark:border-white/10"
      >
        <RouterLink
          :to="loginTarget"
          class="inline-flex h-9 flex-1 items-center justify-center rounded-lg border border-zinc-200 text-[13px] font-medium text-zinc-700 hover:bg-zinc-50 dark:border-white/10 dark:text-zinc-200 dark:hover:bg-white/5"
          @click="mobileOpen = false"
        >
          {{ t('publicSite.nav.login') }}
        </RouterLink>
        <RouterLink
          :to="primaryCtaTarget"
          class="inline-flex h-9 flex-1 items-center justify-center rounded-lg bg-zinc-950 text-[13px] font-medium text-white hover:bg-zinc-800 dark:bg-white dark:text-zinc-950 dark:hover:bg-zinc-200"
          @click="mobileOpen = false"
        >
          {{ copy.getKey }}
        </RouterLink>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { getActivePinia } from 'pinia'
import { ArrowUpRight, Menu, Moon, Sun, X } from '@lucide/vue'
import { RouterLink, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { localizedPublicPath, type LocaleCode } from '@/i18n/localeConfig'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import { prefetchPath } from '@/composables/useRoutePrefetch'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useThemeStore, type ThemeMode } from '@/stores/theme'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { sanitizeUrl } from '@/utils/url'
import { landingCopy } from './home/landingCopy'

const AnnouncementBell = defineAsyncComponent(() => import('@/components/common/AnnouncementBell.vue'))

defineProps<{ variant?: 'landing'; localePaths?: Partial<Record<LocaleCode, string>> }>()

function onPrefetch(target: string | { path?: string; query?: Record<string, unknown> }) {
  prefetchPath(target)
}

const { t, locale } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const authStore = useAuthStore()
const mobileOpen = ref(false)
const menuButton = ref<HTMLButtonElement | null>(null)
const copy = computed(() => landingCopy(locale.value))

const themeStore = getActivePinia() ? useThemeStore() : null
const savedTheme = localStorage.getItem('theme')
const fallbackThemeMode = ref<ThemeMode>(savedTheme === 'dark' || savedTheme === 'light' ? savedTheme : 'system')
const fallbackIsDark = ref(document.documentElement.classList.contains('dark'))
const systemTheme = typeof window !== 'undefined' && typeof window.matchMedia === 'function'
  ? window.matchMedia('(prefers-color-scheme: dark)')
  : null

const isDark = computed<boolean>(() => (themeStore ? themeStore.isDark : fallbackIsDark.value))
const settings = computed(() => appStore.cachedPublicSettings)
const DEFAULT_STATUS_PAGE_URL = 'https://status.weilai.chat/status/future'
const siteName = computed(() => settings.value?.site_name || appStore.siteName || 'Sub2API')
const siteLogo = computed(() => sanitizeUrl(settings.value?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const statusPageUrl = computed(() => sanitizeUrl(settings.value?.status_page_url ?? DEFAULT_STATUS_PAGE_URL))
const docUrl = computed(() => sanitizeUrl(settings.value?.doc_url || appStore.docUrl || ''))
const registrationEnabled = computed(() => settings.value?.registration_enabled === true)
const showModels = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza) && (authStore.isAuthenticated || settings.value?.model_plaza_require_auth !== true))
const showSubscriptions = computed(() => isFeatureFlagEnabled(FeatureFlags.subscription))
const showMonitor = computed(() => isFeatureFlagEnabled(FeatureFlags.channelMonitor))
const dashboardPath = computed(() => authStore.isAdmin ? '/admin/dashboard' : '/dashboard')
const dashboardTarget = computed(() => authStore.isAuthenticated ? dashboardPath.value : { path: '/login', query: { redirect: '/dashboard' } })
const loginTarget = computed(() => ({ path: '/login', query: { redirect: route.name === 'ModelPlaza' ? route.fullPath : '/dashboard' } }))
const primaryCtaTarget = computed(() => registrationEnabled.value ? '/register' : '/keys')

function synchronizeTheme() {
  if (themeStore) return
  fallbackIsDark.value =
    fallbackThemeMode.value === 'dark' ||
    (fallbackThemeMode.value === 'system' && Boolean(systemTheme?.matches))
  document.documentElement.classList.toggle('dark', fallbackIsDark.value)
  if (fallbackIsDark.value) document.body.setAttribute('arco-theme', 'dark')
  else document.body.removeAttribute('arco-theme')
}

function applyTheme(mode: ThemeMode) {
  if (themeStore) {
    themeStore.setMode(mode)
    return
  }
  fallbackThemeMode.value = mode
  if (mode === 'system') localStorage.removeItem('theme')
  else localStorage.setItem('theme', mode)
  synchronizeTheme()
}

function closeMobileNavigation() {
  if (!mobileOpen.value) return
  mobileOpen.value = false
  menuButton.value?.focus()
}

watch(() => route.fullPath, () => {
  mobileOpen.value = false
})

onMounted(() => {
  if (!appStore.publicSettingsLoaded) void appStore.fetchPublicSettings()
  if (!themeStore) systemTheme?.addEventListener?.('change', synchronizeTheme)
})

onBeforeUnmount(() => {
  if (!themeStore) systemTheme?.removeEventListener?.('change', synchronizeTheme)
})
</script>

<style scoped>
.nav-link {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
  border-radius: 0.5rem;
  padding: 0.375rem 0.625rem;
  font-size: 13.5px;
  font-weight: 500;
  color: #52525b;
  white-space: nowrap;
  transition: color 0.15s ease, background-color 0.15s ease;
}

.nav-link:hover {
  color: #09090b;
  background-color: rgb(9 9 11 / 4%);
}

.nav-link.router-link-exact-active:not([href*='#']) {
  color: #09090b;
  font-weight: 600;
}

html.dark .nav-link {
  color: #a1a1aa;
}

html.dark .nav-link:hover {
  color: #ffffff;
  background-color: rgb(255 255 255 / 6%);
}

html.dark .nav-link.router-link-exact-active:not([href*='#']) {
  color: #ffffff;
}

.mobile-nav-link {
  display: flex;
  min-height: 2.5rem;
  align-items: center;
  border-radius: 0.5rem;
  padding: 0.5rem 0.75rem;
  font-size: 0.875rem;
  font-weight: 500;
  color: #3f3f46;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.mobile-nav-link:hover {
  background-color: #f4f4f5;
  color: #09090b;
}

html.dark .mobile-nav-link {
  color: #d4d4d8;
}

html.dark .mobile-nav-link:hover {
  background-color: rgb(255 255 255 / 6%);
  color: #ffffff;
}

.header-locale :deep(button[aria-expanded]) {
  height: 2rem;
  width: 2rem;
  justify-content: center;
  padding: 0;
  color: #71717a;
}

.header-locale :deep(button[aria-expanded]:hover) {
  background-color: #f4f4f5;
  color: #09090b;
}

html.dark .header-locale :deep(button[aria-expanded]) {
  color: #a1a1aa;
}

html.dark .header-locale :deep(button[aria-expanded]:hover) {
  background-color: rgb(255 255 255 / 10%);
  color: #ffffff;
}
</style>
