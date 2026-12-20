<template>
  <footer class="border-t border-zinc-200/80 bg-zinc-50/70 text-zinc-600 dark:border-white/10 dark:bg-[#09090b] dark:text-zinc-400">
    <div class="mx-auto max-w-[1280px] px-4 py-14 sm:px-6 lg:px-8">
      <div class="grid grid-cols-2 gap-10 md:grid-cols-6 lg:gap-8">
        <!-- Brand Column -->
        <div class="col-span-2 flex flex-col items-start gap-4">
          <RouterLink
            :to="localizedPublicPath('/home', locale)"
            class="inline-flex items-center gap-2.5 text-[15px] font-semibold tracking-tight text-zinc-950 dark:text-zinc-50"
          >
            <img :src="siteLogo || '/logo.svg'" alt="" class="h-6 w-6 rounded-md object-contain" />
            <span>{{ siteName }}</span>
          </RouterLink>
          <p class="max-w-[30ch] text-[13px] leading-relaxed text-zinc-600 dark:text-zinc-400">
            {{ siteSubtitle }}
          </p>
          <a
            v-if="statusPageUrl"
            :href="statusPageUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="inline-flex items-center gap-2 rounded-full border border-zinc-200 bg-white px-3 py-1 text-xs font-medium text-zinc-700 transition-colors hover:border-zinc-300 hover:text-zinc-950 dark:border-white/10 dark:bg-white/[0.03] dark:text-zinc-300 dark:hover:border-white/20 dark:hover:text-white"
          >
            <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" aria-hidden="true" />
            <span>{{ t('publicPortal.nav.serviceStatus') }}</span>
          </a>
          <RouterLink
            v-else
            :to="localizedPublicPath('/status', locale)"
            class="inline-flex items-center gap-2 rounded-full border border-zinc-200 bg-white px-3 py-1 text-xs font-medium text-zinc-700 transition-colors hover:border-zinc-300 hover:text-zinc-950 dark:border-white/10 dark:bg-white/[0.03] dark:text-zinc-300 dark:hover:border-white/20 dark:hover:text-white"
          >
            <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" aria-hidden="true" />
            <span>{{ t('publicPortal.nav.serviceStatus') }}</span>
          </RouterLink>
        </div>

        <!-- Column 1: Product -->
        <div class="footer-col">
          <h2>{{ copy.products }}</h2>
          <RouterLink v-if="showModels" :to="localizedPublicPath('/model-plaza', locale)">
            {{ t('publicSite.nav.models') }}
          </RouterLink>
          <RouterLink v-if="showSubscriptions" :to="localizedPublicPath('/plans', locale)">
            {{ t('publicSite.nav.subscriptions') }}
          </RouterLink>
          <RouterLink v-if="showModels" :to="localizedPublicPath('/pricing/deepseek', locale)">
            DeepSeek API Pricing
          </RouterLink>
          <RouterLink v-if="showModels" :to="localizedPublicPath('/pricing/claude-code', locale)">
            Claude Code API Pricing
          </RouterLink>
          <RouterLink :to="localizedPublicPath('/compare/openrouter', locale)">
            OpenRouter Alternatives
          </RouterLink>
          <RouterLink to="/playground">{{ t('nav.playground') }}</RouterLink>
          <RouterLink to="/keys">{{ t('keys.title') }}</RouterLink>
          <RouterLink :to="dashboardTarget">{{ t('publicSite.nav.console') }}</RouterLink>
          <RouterLink to="/key-usage">{{ t('publicSite.footer.usage') }}</RouterLink>
          <RouterLink v-if="showMonitor" to="/monitor">{{ t('nav.channelStatus') }}</RouterLink>
        </div>

        <!-- Column 2: Developers -->
        <div class="footer-col">
          <h2>{{ copy.developers }}</h2>
          <RouterLink :to="localizedPublicPath('/quickstart', locale)">
            {{ t('publicPortal.nav.quickstart') }}
          </RouterLink>
          <RouterLink :to="localizedPublicPath('/guides/codex', locale)">
            Codex Custom API
          </RouterLink>
          <RouterLink :to="localizedPublicPath('/guides/opencode', locale)">
            OpenCode Provider
          </RouterLink>
          <RouterLink :to="localizedPublicPath('/docs', locale)">
            {{ t('docs.title') }}
          </RouterLink>
          <RouterLink :to="localizedPublicPath('/docs/api', locale)">
            {{ t('publicSite.nav.apiDocs') }}
          </RouterLink>
          <RouterLink :to="localizedPublicPath('/blog', locale)">
            {{ t('blog.title') }}
          </RouterLink>
          <a
            v-if="statusPageUrl"
            :href="statusPageUrl"
            target="_blank"
            rel="noopener noreferrer"
          >
            {{ t('publicPortal.nav.serviceStatus') }}
          </a>
          <RouterLink v-else :to="localizedPublicPath('/status', locale)">
            {{ t('publicPortal.nav.serviceStatus') }}
          </RouterLink>
          <a
            v-if="docUrl"
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
          >
            {{ t('publicSite.nav.helpCenter') }}
          </a>
        </div>

        <!-- Column 3: Legal -->
        <div class="footer-col">
          <h2>{{ t('publicSite.footer.agreements') }}</h2>
          <RouterLink :to="localizedPublicPath('/terms', locale)">
            {{ t('publicPortal.nav.terms') }}
          </RouterLink>
          <RouterLink :to="localizedPublicPath('/privacy', locale)">
            {{ t('publicPortal.nav.privacy') }}
          </RouterLink>
          <RouterLink :to="localizedPublicPath('/refund-policy', locale)">
            {{ t('publicPortal.nav.refundPolicy') }}
          </RouterLink>
          <RouterLink
            v-if="showTokushoho"
            :to="localizedPublicPath('/legal/tokushoho', locale)"
            data-testid="footer-tokushoho-link"
          >
            {{ t('publicPortal.nav.tokushoho') }}
          </RouterLink>
          <RouterLink
            v-for="document in documents"
            :key="document.id"
            :to="`/legal/${encodeURIComponent(document.id)}`"
          >
            {{ document.title }}
          </RouterLink>
        </div>

        <!-- Column 4: Support & Contact -->
        <div class="footer-col">
          <h2>{{ t('publicPortal.nav.support') }}</h2>
          <RouterLink :to="localizedPublicPath('/support', locale)">
            {{ t('publicPortal.nav.support') }}
          </RouterLink>
          <a v-if="supportEmail" :href="`mailto:${supportEmail}`" class="break-all">
            {{ supportEmail }}
          </a>
          <a
            v-if="supportDiscordUrl"
            :href="supportDiscordUrl"
            target="_blank"
            rel="noopener noreferrer"
          >
            {{ t('publicPortal.privacy.discordSupport') }}
          </a>
          <p v-if="contactInfo" class="whitespace-pre-line text-xs leading-relaxed text-zinc-600 dark:text-zinc-400">
            {{ contactInfo }}
          </p>
        </div>
      </div>

      <!-- Bottom Bar -->
      <div class="mt-12 flex flex-col justify-between gap-2 border-t border-zinc-200/80 pt-6 text-xs text-zinc-600 sm:flex-row sm:items-center dark:border-white/10 dark:text-zinc-400">
        <p>{{ t('publicSite.footer.copyright', { year: currentYear, siteName }) }}</p>
        <p>{{ t('publicSite.footer.notice') }}</p>
      </div>
    </div>
  </footer>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { localizedPublicPath } from '@/i18n/localeConfig'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { sanitizeUrl } from '@/utils/url'
import { landingCopy } from './home/landingCopy'

defineProps<{ variant?: 'landing'; providers?: { name: string }[] }>()

const { t, locale } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const settings = computed(() => appStore.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || appStore.siteName || 'Sub2API')
const siteLogo = computed(() => sanitizeUrl(settings.value?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => settings.value?.site_subtitle || t('publicSite.footer.subtitle'))
const docUrl = computed(() => sanitizeUrl(settings.value?.doc_url || appStore.docUrl || ''))
const contactInfo = computed(() => settings.value?.contact_info?.trim() || '')
const supportEmail = computed(() => {
  const email = settings.value?.support_email?.trim() || ''
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email) ? email : ''
})
const DEFAULT_STATUS_PAGE_URL = 'https://status.weilai.chat/status/future'
const supportDiscordUrl = computed(() => sanitizeUrl(settings.value?.support_discord_url || ''))
const statusPageUrl = computed(() => sanitizeUrl(settings.value?.status_page_url ?? DEFAULT_STATUS_PAGE_URL))
const showTokushoho = computed(() =>
  locale.value === 'ja' || Boolean(settings.value?.jp_tokushoho_content_md?.trim())
)
const documents = computed(() => settings.value?.login_agreement_documents ?? [])
const copy = computed(() => landingCopy(locale.value))
const showModels = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza) && (authStore.isAuthenticated || settings.value?.model_plaza_require_auth !== true))
const showSubscriptions = computed(() => isFeatureFlagEnabled(FeatureFlags.subscription))
const showMonitor = computed(() => isFeatureFlagEnabled(FeatureFlags.channelMonitor))
const dashboardTarget = computed(() => authStore.isAuthenticated ? (authStore.isAdmin ? '/admin/dashboard' : '/dashboard') : '/login')
const currentYear = new Date().getFullYear()
</script>

<style scoped>
.footer-col {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.625rem;
  font-size: 13px;
}

.footer-col h2 {
  margin-bottom: 0.25rem;
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  color: #09090b;
}

html.dark .footer-col h2 {
  color: #fafafa;
}

.footer-col a {
  color: #52525b;
  transition: color 0.15s ease;
}

.footer-col a:hover {
  color: #09090b;
}

html.dark .footer-col a {
  color: #a1a1aa;
}

html.dark .footer-col a:hover {
  color: #ffffff;
}
</style>
