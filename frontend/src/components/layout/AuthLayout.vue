<template>
  <div class="auth-paper relative flex min-h-svh items-start justify-center overflow-x-hidden p-4 pb-[calc(1rem+env(safe-area-inset-bottom))] sm:items-center">
    <!-- Dark mode subtle carbon gradient + drifting hairline grid -->
    <div
      class="absolute inset-0 hidden bg-linear-to-br/srgb dark:block dark:from-dark-950 dark:via-dark-900 dark:to-dark-950"
    ></div>
    <div class="pointer-events-none absolute inset-0 hidden overflow-hidden dark:block">
      <div class="auth-grid-mask absolute inset-0">
        <div class="auth-grid absolute -inset-12"></div>
      </div>
    </div>

    <!-- Top-right quiet theme toggle -->
    <div class="fixed right-4 top-4 z-20 sm:right-6 sm:top-6">
      <UButton
        type="button"
        color="neutral"
        variant="ghost"
        square
        class="rounded-full text-muted hover:text-highlighted"
        :icon="colorMode.isDark.value ? 'i-kubai-sun' : 'i-kubai-moon'"
        :aria-label="colorMode.isDark.value ? t('nav.lightMode') : t('nav.darkMode')"
        :title="colorMode.isDark.value ? t('nav.lightMode') : t('nav.darkMode')"
        @click="colorMode.toggle()"
      />
    </div>

    <!-- Content: brand above a centered Quiet card (max-w-md) -->
    <div class="relative z-10 w-full max-w-md pt-6 sm:pt-0">
      <!-- Logo / Brand -->
      <div class="mb-6 flex flex-col items-center text-center">
        <template v-if="settingsLoaded">
          <router-link
            to="/home"
            class="mb-4 inline-flex h-12 w-12 items-center justify-center overflow-hidden rounded-xl transition-opacity hover:opacity-85 dark:shadow-lg dark:shadow-primary-500/30"
            :aria-label="siteName"
          >
            <img :src="siteLogo || '/logo.svg'" :alt="siteName" class="h-full w-full object-contain" />
          </router-link>
          <h1 class="text-2xl font-semibold text-highlighted">
            {{ siteName }}
          </h1>
          <p class="mt-1 text-sm text-muted">
            {{ siteSubtitle }}
          </p>
        </template>
      </div>

      <!-- Quiet Auth Card -->
      <div class="auth-card overflow-hidden rounded-2xl bg-default p-5 sm:p-6" :class="`auth-card--${variant}`">
        <slot />

        <!-- Backward-compatible third-party OAuth provider slot (used by LoginView / RegisterView) -->
        <div v-if="$slots.providers" class="mt-5">
          <div class="auth-separator mb-4">
            <span>{{ t('publicSite.auth.thirdPartyTitle') }}</span>
          </div>
          <div class="auth-social-providers">
            <slot name="providers" />
          </div>
        </div>
      </div>

      <!-- Footer Links -->
      <div v-if="$slots.footer" class="mt-6 text-center text-sm text-muted">
        <slot name="footer" />
      </div>

      <!-- Back Home + Copyright -->
      <div class="mt-8 space-y-2 text-center text-xs text-muted">
        <p>
          <router-link
            to="/home"
            class="inline-flex items-center gap-1 font-medium text-muted transition-colors hover:text-highlighted"
          >
            <UIcon name="i-kubai-arrow-left" class="size-3.5" aria-hidden="true" />
            <span>{{ t('design.backHome') }}</span>
          </router-link>
        </p>
        <p v-if="contactInfo" class="wrap-anywhere">
          {{ t('common.contactSupport') }}:
          <a
            v-if="contactUrl"
            :href="contactUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="font-medium text-primary hover:underline"
          >
            {{ contactInfo }}
          </a>
          <span v-else class="font-medium text-default select-all">{{ contactInfo }}</span>
        </p>
        <p>&copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import { useSiteColorMode } from '@/composables/useSiteTheme'
import '@/styles/console-elevation.css'
import '@/styles/auth-quiet.css'
import { sanitizeUrl } from '@/utils/url'

withDefaults(defineProps<{
  variant?: 'default' | 'login' | 'register' | 'recovery'
}>(), { variant: 'default' })

const { t } = useI18n()
const appStore = useAppStore()
const colorMode = useSiteColorMode()

const siteName = computed(() => appStore.siteName || 'Sub2API')
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle?.trim() || t('auth.defaultSubtitle'))
const contactInfo = computed(() => (appStore.contactInfo || '').trim())
const contactUrl = computed(() => sanitizeUrl(contactInfo.value))
const settingsLoaded = computed(() => appStore.publicSettingsLoaded)
const currentYear = computed(() => new Date().getFullYear())

onMounted(() => {
  appStore.fetchPublicSettings()
})
</script>

<style scoped>
@reference "../../style.css";

.auth-grid-mask {
  mask-image: radial-gradient(circle at center, black 0%, transparent 78%);
}

.auth-grid {
  background-image:
    linear-gradient(rgba(58, 83, 117, 0.07) 1px, transparent 1px),
    linear-gradient(90deg, rgba(58, 83, 117, 0.07) 1px, transparent 1px);
  background-size: 48px 48px;
  animation: auth-grid-drift 28s linear infinite;
  will-change: transform;
}

html.dark .auth-grid {
  background-image:
    linear-gradient(rgba(145, 169, 201, 0.11) 1px, transparent 1px),
    linear-gradient(90deg, rgba(145, 169, 201, 0.11) 1px, transparent 1px);
}

@keyframes auth-grid-drift {
  from { transform: translate3d(0, 0, 0); }
  to { transform: translate3d(48px, 48px, 0); }
}

@media (prefers-reduced-motion: reduce), (pointer: coarse) {
  .auth-grid {
    animation: none;
    will-change: auto;
  }
}

/* Compatibility bridges for existing LoginView/RegisterView utility classes inside Quiet card */
.auth-separator {
  display: flex;
  align-items: center;
  gap: 12px;
  color: var(--ui-text-muted);
  font-size: 12px;
}

.auth-separator::before,
.auth-separator::after {
  content: '';
  height: 1px;
  flex: 1;
  background: var(--ui-border);
}

.auth-social-providers {
  display: grid;
  gap: 10px;
}

.auth-social-providers :deep(.grid) {
  grid-template-columns: minmax(0, 1fr);
  gap: 10px;
}

.auth-social-providers :deep(.btn) {
  min-height: 2.75rem;
  height: auto;
  border-radius: var(--r-inner, 10px);
  border: 1px solid var(--ui-border);
  background: var(--ui-bg-elevated);
  color: var(--ui-text-highlighted);
  font-size: 14px;
  font-weight: 500;
  box-shadow: none;
  gap: 10px;
}

.auth-social-providers :deep(.btn:hover:not(:disabled)) {
  background: var(--ui-bg-accented);
}

.auth-card :deep(.auth-actions) {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}

.auth-card :deep(.auth-actions--single) {
  grid-template-columns: 1fr;
}

.auth-card :deep(.auth-secondary-action) {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 2.25rem;
  padding: 0.5rem 1rem;
  border: 1px solid var(--ui-border);
  border-radius: 9999px;
  color: var(--ui-text-muted);
  font-size: 14px;
  font-weight: 500;
  text-align: center;
  transition: color 140ms ease, border-color 140ms ease, background-color 140ms ease;
}

.auth-card :deep(a.auth-secondary-action:hover) {
  color: var(--ui-text-highlighted);
  border-color: var(--ui-border-accented);
  background: var(--ui-bg-elevated);
}

.auth-card :deep(.auth-secondary-action[aria-disabled='true']) {
  opacity: 0.55;
}

.auth-card :deep(.auth-footer-row) {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px 16px;
}

.auth-card :deep(.auth-security-note) {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  margin-top: 20px;
  color: var(--ui-text-muted);
  font-size: 12px;
  line-height: 1.6;
}
</style>
