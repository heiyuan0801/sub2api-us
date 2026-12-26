<template>
  <div class="min-h-screen bg-background text-foreground flex flex-col" data-testid="privacy-policy-page">
    <PublicSiteHeader />

    <main class="flex-1 mx-auto w-full max-w-4xl px-4 py-10 sm:px-6 lg:py-14">
      <section class="space-y-3 border-b border-border pb-6">
        <Badge variant="secondary">{{ t('publicPortal.privacy.eyebrow') }}</Badge>
        <h1 class="text-3xl font-bold tracking-tight">
          {{ t('publicPortal.privacy.title') }}
        </h1>
        <p class="max-w-2xl text-sm leading-6 text-muted-foreground">
          {{ t('publicPortal.privacy.subtitle', { siteName }) }}
        </p>
      </section>

      <!-- Zero Data Retention Highlight -->
      <Card class="mt-8 border-emerald-500/30 bg-emerald-500/5" data-testid="privacy-zdr-highlight">
        <CardHeader class="pb-2">
          <CardTitle class="flex items-center gap-2 text-base text-emerald-700 dark:text-emerald-400">
            <UIcon name="i-kubai-shield-check" class="size-5 shrink-0" aria-hidden="true" />
            {{ t('publicPortal.privacy.zdrHighlightTitle') }}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <p class="text-sm leading-6 text-foreground/90">
            {{ t('publicPortal.privacy.zdrHighlightBody', { siteName }) }}
          </p>
        </CardContent>
      </Card>

      <!-- Policy Sections -->
      <div class="mt-6 grid gap-4">
        <Card>
          <CardHeader class="pb-2">
            <CardTitle class="flex items-center gap-2 text-base">
              <UIcon name="i-kubai-eye-off" class="size-4 text-primary" aria-hidden="true" />
              {{ t('publicPortal.privacy.sections.noStorage.title') }}
            </CardTitle>
          </CardHeader>
          <CardContent class="space-y-2 text-sm leading-6 text-muted-foreground">
            <p>{{ t('publicPortal.privacy.sections.noStorage.body', { siteName }) }}</p>
            <ul class="list-disc space-y-1 pl-5">
              <li>{{ t('publicPortal.privacy.sections.noStorage.itemPrompts') }}</li>
              <li>{{ t('publicPortal.privacy.sections.noStorage.itemTraining') }}</li>
              <li>{{ t('publicPortal.privacy.sections.noStorage.itemTransit') }}</li>
            </ul>
          </CardContent>
        </Card>

        <Card>
          <CardHeader class="pb-2">
            <CardTitle class="flex items-center gap-2 text-base">
              <UIcon name="i-kubai-database" class="size-4 text-primary" aria-hidden="true" />
              {{ t('publicPortal.privacy.sections.metadataLogged.title') }}
            </CardTitle>
          </CardHeader>
          <CardContent class="space-y-2 text-sm leading-6 text-muted-foreground">
            <p>{{ t('publicPortal.privacy.sections.metadataLogged.body') }}</p>
            <ul class="list-disc space-y-1 pl-5">
              <li>{{ t('publicPortal.privacy.sections.metadataLogged.itemUsage') }}</li>
              <li>{{ t('publicPortal.privacy.sections.metadataLogged.itemDiagnostics') }}</li>
              <li>{{ t('publicPortal.privacy.sections.metadataLogged.itemSecurity') }}</li>
            </ul>
          </CardContent>
        </Card>

        <Card>
          <CardHeader class="pb-2">
            <CardTitle class="flex items-center gap-2 text-base">
              <UIcon name="i-kubai-credit-card" class="size-4 text-primary" aria-hidden="true" />
              {{ t('publicPortal.privacy.sections.accountBilling.title') }}
            </CardTitle>
          </CardHeader>
          <CardContent class="space-y-2 text-sm leading-6 text-muted-foreground">
            <p>{{ t('publicPortal.privacy.sections.accountBilling.body', { siteName }) }}</p>
            <ul class="list-disc space-y-1 pl-5">
              <li>{{ t('publicPortal.privacy.sections.accountBilling.itemProfile') }}</li>
              <li>{{ t('publicPortal.privacy.sections.accountBilling.itemProcessors') }}</li>
            </ul>
          </CardContent>
        </Card>

        <Card>
          <CardHeader class="pb-2">
            <CardTitle class="flex items-center gap-2 text-base">
              <UIcon name="i-kubai-lock" class="size-4 text-primary" aria-hidden="true" />
              {{ t('publicPortal.privacy.sections.upstreamSecurity.title') }}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <p class="text-sm leading-6 text-muted-foreground">
              {{ t('publicPortal.privacy.sections.upstreamSecurity.body', { siteName }) }}
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader class="pb-2">
            <CardTitle class="flex items-center gap-2 text-base">
              <UIcon name="i-lucide-cookie" class="size-4 text-primary" aria-hidden="true" />
              {{ t('publicPortal.privacy.sections.cookies.title') }}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <p class="text-sm leading-6 text-muted-foreground">
              {{ t('publicPortal.privacy.sections.cookies.body', { siteName }) }}
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader class="pb-2">
            <CardTitle class="flex items-center gap-2 text-base">
              <UIcon name="i-lucide-user-check" class="size-4 text-primary" aria-hidden="true" />
              {{ t('publicPortal.privacy.sections.dataRights.title') }}
            </CardTitle>
          </CardHeader>
          <CardContent class="space-y-3">
            <p class="text-sm leading-6 text-muted-foreground">
              {{ t('publicPortal.privacy.sections.dataRights.body', { siteName }) }}
            </p>
            <p class="text-sm leading-6 text-muted-foreground">
              {{ t('publicPortal.privacy.sections.dataRights.gdprSelfService') }}
            </p>
            <div>
              <Button as-child variant="outline" size="sm">
                <RouterLink :to="authStore.isAuthenticated ? '/profile' : { path: '/login', query: { redirect: '/profile' } }">
                  {{ t('publicPortal.privacy.sections.dataRights.managePrivacyCta') }}
                </RouterLink>
              </Button>
            </div>
          </CardContent>
        </Card>
      </div>

      <!-- Contact Card -->
      <Card class="mt-6">
        <CardHeader class="pb-2">
          <CardTitle class="text-base">{{ t('publicPortal.privacy.contactTitle') }}</CardTitle>
        </CardHeader>
        <CardContent class="space-y-3 text-sm leading-6 text-muted-foreground">
          <p v-if="contactInfo" class="whitespace-pre-line break-words">
            {{ contactInfo }}
          </p>
          <div v-if="supportEmail || supportDiscordUrl" class="flex flex-wrap gap-3">
            <a
              v-if="supportEmail"
              :href="`mailto:${supportEmail}`"
              class="inline-flex items-center gap-1.5 font-medium text-primary hover:underline"
            >
              <UIcon name="i-kubai-mail" class="size-4" aria-hidden="true" />
              {{ supportEmail }}
            </a>
            <a
              v-if="supportDiscordUrl"
              :href="supportDiscordUrl"
              target="_blank"
              rel="noopener noreferrer"
              class="inline-flex items-center gap-1.5 font-medium text-primary hover:underline"
            >
              <UIcon name="i-kubai-message-circle" class="size-4" aria-hidden="true" />
              {{ t('publicPortal.privacy.discordSupport') }}
            </a>
          </div>
          <p v-if="!contactInfo && !supportEmail && !supportDiscordUrl">
            {{ t('publicPortal.terms.contactNoteEmpty') }}
          </p>
        </CardContent>
      </Card>

      <div class="mt-8 flex flex-wrap gap-3">
        <Button as-child variant="outline" size="sm">
          <RouterLink to="/blog/zero-data-retention-llm-api-guide">
            ZDR LLM API Guide
          </RouterLink>
        </Button>
        <Button as-child variant="outline" size="sm">
          <RouterLink :to="localizedPublicPath('/compare/openrouter', locale)">
            OpenRouter EU Alternative
          </RouterLink>
        </Button>
        <Button as-child variant="outline" size="sm">
          <RouterLink :to="localizedPublicPath('/refund-policy', locale)">
            {{ t('publicPortal.nav.refundPolicy') }}
          </RouterLink>
        </Button>
        <Button as-child variant="outline" size="sm">
          <RouterLink :to="localizedPublicPath('/terms', locale)">
            {{ t('publicPortal.nav.terms') }}
          </RouterLink>
        </Button>
        <Button as-child variant="outline" size="sm">
          <RouterLink :to="localizedPublicPath('/support', locale)">
            {{ t('publicPortal.terms.goToSupport') }}
          </RouterLink>
        </Button>
        <Button as-child variant="outline" size="sm">
          <RouterLink :to="localizedPublicPath('/quickstart', locale)">
            {{ t('publicPortal.terms.backToQuickstart') }}
          </RouterLink>
        </Button>
        <Button v-if="!authStore.isAuthenticated" as-child variant="ghost" size="sm">
          <RouterLink to="/login">
            {{ t('publicPortal.terms.goToLogin') }}
          </RouterLink>
        </Button>
      </div>
    </main>

    <PublicSiteFooter />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import PublicSiteHeader from '@/components/public/PublicSiteHeader.vue'
import PublicSiteFooter from '@/components/public/PublicSiteFooter.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { isLocaleCode, localizedPublicPath } from '@/i18n/localeConfig'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { indexablePublicQuery, writePageHead } from '@/utils/publicSeo'
import { sanitizeUrl } from '@/utils/url'

const { t, locale } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const authStore = useAuthStore()

const settings = computed(() => appStore.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || appStore.siteName || 'Sub2API')
const contactInfo = computed(() => settings.value?.contact_info?.trim() || '')
const supportEmail = computed(() => {
  const email = settings.value?.support_email?.trim() || ''
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email) ? email : ''
})
const supportDiscordUrl = computed(() => sanitizeUrl(settings.value?.support_discord_url || ''))

watch(
  [locale, siteName, () => appStore.siteLogo, () => appStore.backendModeEnabled, () => route.fullPath],
  () => {
    const activeLocale = isLocaleCode(locale.value) ? locale.value : undefined
    const urlLocale = isLocaleCode(route.query.lang) ? route.query.lang : undefined
    writePageHead({
      title: `${t('seo.privacy.title')} · ${siteName.value}`,
      description: t('seo.privacy.description'),
      siteName: siteName.value,
      siteLogo: appStore.siteLogo,
      supportEmail: settings.value?.support_email,
      supportDiscordUrl: settings.value?.support_discord_url,
      path: '/privacy',
      type: 'WebPage',
      locale: activeLocale,
      urlLocale,
      translated: true,
      noIndex: appStore.backendModeEnabled || !indexablePublicQuery(route.query),
    })
  },
  { immediate: true }
)

onMounted(async () => {
  if (!appStore.publicSettingsLoaded) {
    await appStore.fetchPublicSettings()
  }
})
</script>
