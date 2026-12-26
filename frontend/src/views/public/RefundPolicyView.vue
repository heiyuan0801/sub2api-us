<template>
  <div class="min-h-screen bg-background text-foreground flex flex-col" data-testid="refund-policy-page">
    <PublicSiteHeader />

    <main class="flex-1 mx-auto w-full max-w-4xl px-4 py-10 sm:px-6 lg:py-14">
      <section class="space-y-3 border-b border-border pb-6">
        <Badge variant="secondary">{{ t('publicPortal.refundPolicy.eyebrow') }}</Badge>
        <h1 class="text-3xl font-bold tracking-tight">
          {{ t('publicPortal.refundPolicy.title') }}
        </h1>
        <p class="max-w-2xl text-sm leading-6 text-muted-foreground">
          {{ t('publicPortal.refundPolicy.subtitle', { siteName }) }}
        </p>
      </section>

      <!-- Summary Highlight -->
      <Card class="mt-8 border-primary/25 bg-primary/5" data-testid="refund-policy-summary">
        <CardHeader class="pb-2">
          <CardTitle class="flex items-center gap-2 text-base text-primary">
            <UIcon name="i-kubai-rotate-ccw" class="size-5 shrink-0" aria-hidden="true" />
            {{ t('publicPortal.refundPolicy.summaryTitle') }}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <p class="text-sm leading-6 text-foreground/90">
            {{ t('publicPortal.refundPolicy.summaryBody', { siteName }) }}
          </p>
        </CardContent>
      </Card>

      <!-- Policy Sections -->
      <div class="mt-6 grid gap-4">
        <Card>
          <CardHeader class="pb-2">
            <CardTitle class="flex items-center gap-2 text-base">
              <UIcon name="i-kubai-circle-check" class="size-4 text-emerald-600 dark:text-emerald-400" aria-hidden="true" />
              {{ t('publicPortal.refundPolicy.sections.eligibility.title') }}
            </CardTitle>
          </CardHeader>
          <CardContent class="space-y-2 text-sm leading-6 text-muted-foreground">
            <p>{{ t('publicPortal.refundPolicy.sections.eligibility.body') }}</p>
            <ul class="list-disc space-y-1 pl-5">
              <li>{{ t('publicPortal.refundPolicy.sections.eligibility.itemUnused') }}</li>
              <li>{{ t('publicPortal.refundPolicy.sections.eligibility.itemDuplicate') }}</li>
              <li>{{ t('publicPortal.refundPolicy.sections.eligibility.itemPartial') }}</li>
            </ul>
          </CardContent>
        </Card>

        <Card>
          <CardHeader class="pb-2">
            <CardTitle class="flex items-center gap-2 text-base">
              <UIcon name="i-kubai-ban" class="size-4 text-amber-600 dark:text-amber-400" aria-hidden="true" />
              {{ t('publicPortal.refundPolicy.sections.exclusions.title') }}
            </CardTitle>
          </CardHeader>
          <CardContent class="space-y-2 text-sm leading-6 text-muted-foreground">
            <ul class="list-disc space-y-1 pl-5">
              <li>{{ t('publicPortal.refundPolicy.sections.exclusions.itemConsumed') }}</li>
              <li>{{ t('publicPortal.refundPolicy.sections.exclusions.itemBonus') }}</li>
              <li>{{ t('publicPortal.refundPolicy.sections.exclusions.itemAbuse') }}</li>
            </ul>
          </CardContent>
        </Card>

        <Card>
          <CardHeader class="pb-2">
            <CardTitle class="flex items-center gap-2 text-base">
              <UIcon name="i-lucide-list-checks" class="size-4 text-primary" aria-hidden="true" />
              {{ t('publicPortal.refundPolicy.sections.selfService.title') }}
            </CardTitle>
          </CardHeader>
          <CardContent class="space-y-2 text-sm leading-6 text-muted-foreground">
            <p>{{ t('publicPortal.refundPolicy.sections.selfService.body') }}</p>
            <ol class="list-decimal space-y-1.5 pl-5">
              <li>{{ t('publicPortal.refundPolicy.sections.selfService.step1') }}</li>
              <li>{{ t('publicPortal.refundPolicy.sections.selfService.step2') }}</li>
              <li>{{ t('publicPortal.refundPolicy.sections.selfService.step3') }}</li>
            </ol>
            <div v-if="authStore.isAuthenticated" class="pt-2">
              <Button as-child size="sm" variant="outline">
                <RouterLink to="/orders">
                  {{ t('publicPortal.refundPolicy.openOrdersCta') }}
                </RouterLink>
              </Button>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader class="pb-2">
            <CardTitle class="flex items-center gap-2 text-base">
              <UIcon name="i-kubai-clock" class="size-4 text-primary" aria-hidden="true" />
              {{ t('publicPortal.refundPolicy.sections.processing.title') }}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <p class="text-sm leading-6 text-muted-foreground">
              {{ t('publicPortal.refundPolicy.sections.processing.body') }}
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader class="pb-2">
            <CardTitle class="flex items-center gap-2 text-base">
              <UIcon name="i-kubai-circle-help" class="size-4 text-primary" aria-hidden="true" />
              {{ t('publicPortal.refundPolicy.sections.disputes.title') }}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <p class="text-sm leading-6 text-muted-foreground">
              {{ t('publicPortal.refundPolicy.sections.disputes.body', { siteName }) }}
            </p>
          </CardContent>
        </Card>
      </div>

      <!-- Contact Card -->
      <Card class="mt-6">
        <CardHeader class="pb-2">
          <CardTitle class="text-base">{{ t('publicPortal.refundPolicy.contactTitle') }}</CardTitle>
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
          <RouterLink :to="localizedPublicPath('/privacy', locale)">
            {{ t('publicPortal.nav.privacy') }}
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
      title: `${t('seo.refundPolicy.title')} · ${siteName.value}`,
      description: t('seo.refundPolicy.description'),
      siteName: siteName.value,
      siteLogo: appStore.siteLogo,
      supportEmail: settings.value?.support_email,
      supportDiscordUrl: settings.value?.support_discord_url,
      path: '/refund-policy',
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
