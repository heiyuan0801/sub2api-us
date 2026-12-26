<template>
  <div class="min-h-screen bg-background text-foreground flex flex-col" data-testid="terms-page">
    <PublicSiteHeader />

    <main class="flex-1 mx-auto w-full max-w-4xl px-4 py-10 sm:px-6 lg:py-14">
      <section class="space-y-3 border-b border-border pb-6">
        <Badge variant="secondary">{{ t('publicPortal.terms.eyebrow') }}</Badge>
        <h1 class="text-3xl font-bold tracking-tight">
          {{ t('publicPortal.terms.title') }}
        </h1>
        <p class="max-w-2xl text-sm leading-6 text-muted-foreground">
          {{ t('publicPortal.terms.subtitle', { siteName }) }}
        </p>
        <p v-if="updatedAt" class="text-xs text-muted-foreground">
          {{ t('publicPortal.terms.updatedAt', { date: updatedAt }) }}
        </p>
      </section>

      <!-- Executive Summary Highlight -->
      <Card class="mt-8 border-primary/25 bg-primary/5" data-testid="terms-summary-highlight">
        <CardHeader class="pb-2">
          <CardTitle class="flex items-center gap-2 text-base text-primary">
            <UIcon name="i-kubai-file-text" class="size-5 shrink-0" aria-hidden="true" />
            {{ t('publicPortal.terms.summaryTitle') }}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <p class="text-sm leading-6 text-foreground/90">
            {{ t('publicPortal.terms.summaryBody', { siteName }) }}
          </p>
        </CardContent>
      </Card>

      <!-- Formal Structured Terms of Service Sections -->
      <section class="mt-6 grid gap-4" data-testid="terms-standard-sections">
        <Card>
          <CardHeader class="pb-2">
            <CardTitle class="flex items-center gap-2 text-base">
              <UIcon name="i-lucide-user-check" class="size-4 text-primary" aria-hidden="true" />
              {{ t('publicPortal.terms.sections.serviceAccount.title') }}
            </CardTitle>
          </CardHeader>
          <CardContent class="space-y-2 text-sm leading-6 text-muted-foreground">
            <p>{{ t('publicPortal.terms.sections.serviceAccount.body', { siteName }) }}</p>
            <ul class="list-disc space-y-1 pl-5">
              <li>{{ t('publicPortal.terms.sections.serviceAccount.itemEligibility') }}</li>
              <li>{{ t('publicPortal.terms.sections.serviceAccount.itemSecurity') }}</li>
            </ul>
          </CardContent>
        </Card>

        <Card>
          <CardHeader class="pb-2">
            <CardTitle class="flex items-center gap-2 text-base">
              <UIcon name="i-kubai-ban" class="size-4 text-amber-600 dark:text-amber-400" aria-hidden="true" />
              {{ t('publicPortal.terms.sections.usageRules.title') }}
            </CardTitle>
          </CardHeader>
          <CardContent class="space-y-2 text-sm leading-6 text-muted-foreground">
            <p>{{ t('publicPortal.terms.sections.usageRules.body', { siteName }) }}</p>
            <ul class="list-disc space-y-1 pl-5">
              <li>{{ t('publicPortal.terms.sections.usageRules.itemLawful') }}</li>
              <li>{{ t('publicPortal.terms.sections.usageRules.itemNoAbuse') }}</li>
              <li>{{ t('publicPortal.terms.sections.usageRules.itemNoBypass') }}</li>
              <li>{{ t('publicPortal.terms.sections.usageRules.itemUpstream') }}</li>
            </ul>
          </CardContent>
        </Card>

        <Card>
          <CardHeader class="pb-2">
            <CardTitle class="flex items-center gap-2 text-base">
              <UIcon name="i-kubai-credit-card" class="size-4 text-primary" aria-hidden="true" />
              {{ t('publicPortal.terms.sections.billingRefunds.title') }}
            </CardTitle>
          </CardHeader>
          <CardContent class="space-y-2 text-sm leading-6 text-muted-foreground">
            <p>{{ t('publicPortal.terms.sections.billingRefunds.body', { siteName }) }}</p>
            <ul class="list-disc space-y-1 pl-5">
              <li>{{ t('publicPortal.terms.sections.billingRefunds.itemPricing') }}</li>
              <li>{{ t('publicPortal.terms.sections.billingRefunds.itemPayment') }}</li>
              <li>{{ t('publicPortal.terms.sections.billingRefunds.itemRefunds') }}</li>
            </ul>
            <div class="pt-1">
              <RouterLink
                :to="localizedPublicPath('/refund-policy', locale)"
                class="inline-flex items-center gap-1 text-xs font-medium text-primary hover:underline"
              >
                {{ t('publicPortal.terms.sections.billingRefunds.refundPolicyCta') }}
                <UIcon name="i-kubai-arrow-up-right" class="size-3.5" aria-hidden="true" />
              </RouterLink>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader class="pb-2">
            <CardTitle class="flex items-center gap-2 text-base">
              <UIcon name="i-kubai-shield-check" class="size-4 text-emerald-600 dark:text-emerald-400" aria-hidden="true" />
              {{ t('publicPortal.terms.sections.privacyZdr.title') }}
            </CardTitle>
          </CardHeader>
          <CardContent class="space-y-2 text-sm leading-6 text-muted-foreground">
            <p>{{ t('publicPortal.terms.sections.privacyZdr.body', { siteName }) }}</p>
            <ul class="list-disc space-y-1 pl-5">
              <li>{{ t('publicPortal.terms.sections.privacyZdr.itemZeroRetention') }}</li>
              <li>{{ t('publicPortal.terms.sections.privacyZdr.itemMetadata') }}</li>
            </ul>
            <div class="pt-1">
              <RouterLink
                :to="localizedPublicPath('/privacy', locale)"
                class="inline-flex items-center gap-1 text-xs font-medium text-primary hover:underline"
              >
                {{ t('publicPortal.terms.sections.privacyZdr.privacyPolicyCta') }}
                <UIcon name="i-kubai-arrow-up-right" class="size-3.5" aria-hidden="true" />
              </RouterLink>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader class="pb-2">
            <CardTitle class="flex items-center gap-2 text-base">
              <UIcon name="i-kubai-circle-alert" class="size-4 text-amber-600 dark:text-amber-400" aria-hidden="true" />
              {{ t('publicPortal.terms.sections.disclaimers.title') }}
            </CardTitle>
          </CardHeader>
          <CardContent class="space-y-2 text-sm leading-6 text-muted-foreground">
            <p>{{ t('publicPortal.terms.sections.disclaimers.body', { siteName }) }}</p>
            <ul class="list-disc space-y-1 pl-5">
              <li>{{ t('publicPortal.terms.sections.disclaimers.itemAsIs') }}</li>
              <li>{{ t('publicPortal.terms.sections.disclaimers.itemAiOutput') }}</li>
              <li>{{ t('publicPortal.terms.sections.disclaimers.itemUpstreamOutage') }}</li>
              <li>{{ t('publicPortal.terms.sections.disclaimers.itemLiabilityCap') }}</li>
            </ul>
          </CardContent>
        </Card>

        <Card>
          <CardHeader class="pb-2">
            <CardTitle class="flex items-center gap-2 text-base">
              <UIcon name="i-kubai-shield-alert" class="size-4 text-destructive" aria-hidden="true" />
              {{ t('publicPortal.terms.sections.userBreach.title') }}
            </CardTitle>
          </CardHeader>
          <CardContent class="space-y-2 text-sm leading-6 text-muted-foreground">
            <p>{{ t('publicPortal.terms.sections.userBreach.body', { siteName }) }}</p>
            <ul class="list-disc space-y-1 pl-5">
              <li>{{ t('publicPortal.terms.sections.userBreach.itemEnforcement') }}</li>
              <li>{{ t('publicPortal.terms.sections.userBreach.itemChargeback') }}</li>
              <li>{{ t('publicPortal.terms.sections.userBreach.itemAccountability') }}</li>
              <li>{{ t('publicPortal.terms.sections.userBreach.itemIndemnification') }}</li>
            </ul>
          </CardContent>
        </Card>

        <Card>
          <CardHeader class="pb-2">
            <CardTitle class="flex items-center gap-2 text-base">
              <UIcon name="i-lucide-book-open" class="size-4 text-primary" aria-hidden="true" />
              {{ t('publicPortal.terms.sections.ipChanges.title') }}
            </CardTitle>
          </CardHeader>
          <CardContent class="space-y-2 text-sm leading-6 text-muted-foreground">
            <p>{{ t('publicPortal.terms.sections.ipChanges.body', { siteName }) }}</p>
            <ul class="list-disc space-y-1 pl-5">
              <li>{{ t('publicPortal.terms.sections.ipChanges.itemOwnership') }}</li>
              <li>{{ t('publicPortal.terms.sections.ipChanges.itemModifications') }}</li>
              <li>{{ t('publicPortal.terms.sections.ipChanges.itemDisputes') }}</li>
            </ul>
          </CardContent>
        </Card>
      </section>

      <!-- Full Agreement Documents -->
      <section v-if="documents.length > 0" class="mt-8 space-y-4" data-testid="terms-document-list">
        <h2 class="text-base font-semibold">
          {{ t('publicPortal.terms.availableDocumentsTitle') }}
        </h2>
        <div class="grid gap-3">
          <RouterLink
            v-for="doc in documents"
            :key="doc.id"
            :to="`/legal/${encodeURIComponent(doc.id)}`"
            :data-testid="`terms-doc-${doc.id}`"
            class="flex items-center justify-between gap-4 rounded-lg border border-border bg-card p-4 transition-colors hover:bg-accent/50"
          >
            <div class="flex min-w-0 items-center gap-3">
              <UIcon name="i-kubai-file-text" class="size-4 shrink-0 text-primary" aria-hidden="true" />
              <p class="truncate text-sm font-medium text-foreground">{{ doc.title }}</p>
            </div>
            <span class="inline-flex shrink-0 items-center gap-1 text-xs font-medium text-primary">
              {{ t('publicPortal.terms.openDocument') }}
              <UIcon name="i-kubai-arrow-up-right" class="size-3.5" aria-hidden="true" />
            </span>
          </RouterLink>
        </div>
      </section>

      <!-- Core Trust Policies -->
      <section class="mt-8 space-y-3" data-testid="terms-related-policies">
        <h2 class="text-base font-semibold">
          {{ t('publicPortal.terms.corePoliciesTitle') }}
        </h2>
        <div class="grid gap-3 sm:grid-cols-2">
          <RouterLink
            :to="localizedPublicPath('/privacy', locale)"
            class="flex items-center justify-between gap-4 rounded-lg border border-border bg-card p-4 transition-colors hover:bg-accent/50"
          >
            <div class="flex min-w-0 items-center gap-3">
              <UIcon name="i-kubai-shield-check" class="size-4 shrink-0 text-emerald-600 dark:text-emerald-400" aria-hidden="true" />
              <div class="min-w-0">
                <p class="truncate text-sm font-medium text-foreground">{{ t('publicPortal.nav.privacy') }}</p>
                <p class="truncate text-xs text-muted-foreground">{{ t('publicPortal.terms.privacyCardHint') }}</p>
              </div>
            </div>
            <UIcon name="i-kubai-arrow-up-right" class="size-3.5 shrink-0 text-primary" aria-hidden="true" />
          </RouterLink>
          <RouterLink
            :to="localizedPublicPath('/refund-policy', locale)"
            class="flex items-center justify-between gap-4 rounded-lg border border-border bg-card p-4 transition-colors hover:bg-accent/50"
          >
            <div class="flex min-w-0 items-center gap-3">
              <UIcon name="i-kubai-rotate-ccw" class="size-4 shrink-0 text-primary" aria-hidden="true" />
              <div class="min-w-0">
                <p class="truncate text-sm font-medium text-foreground">{{ t('publicPortal.nav.refundPolicy') }}</p>
                <p class="truncate text-xs text-muted-foreground">{{ t('publicPortal.terms.refundCardHint') }}</p>
              </div>
            </div>
            <UIcon name="i-kubai-arrow-up-right" class="size-3.5 shrink-0 text-primary" aria-hidden="true" />
          </RouterLink>
        </div>
      </section>

      <!-- Configured contact info for policy inquiries -->
      <Card class="mt-6">
        <CardHeader class="pb-2">
          <CardTitle class="text-base">{{ t('publicPortal.terms.contactNoteTitle') }}</CardTitle>
        </CardHeader>
        <CardContent class="space-y-3">
          <p v-if="contactInfo" class="whitespace-pre-line break-words text-sm leading-6 text-muted-foreground">
            {{ contactInfo }}
          </p>
          <div v-if="supportEmail || supportDiscordUrl" class="flex flex-wrap gap-4 text-sm">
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
          <p v-if="!contactInfo && !supportEmail && !supportDiscordUrl" class="text-sm text-muted-foreground">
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
          <RouterLink :to="localizedPublicPath('/refund-policy', locale)">
            {{ t('publicPortal.nav.refundPolicy') }}
          </RouterLink>
        </Button>
        <Button as-child variant="outline" size="sm">
          <RouterLink :to="localizedPublicPath('/quickstart', locale)">
            {{ t('publicPortal.terms.backToQuickstart') }}
          </RouterLink>
        </Button>
        <Button as-child variant="outline" size="sm">
          <RouterLink :to="localizedPublicPath('/support', locale)">
            {{ t('publicPortal.terms.goToSupport') }}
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
const documents = computed(() => (settings.value?.login_agreement_documents ?? []).filter(doc => doc.content_md?.trim()))
const updatedAt = computed(() => settings.value?.login_agreement_updated_at?.trim() || '')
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
      title: `${t('seo.terms.title')} · ${siteName.value}`,
      description: t('seo.terms.description'),
      siteName: siteName.value,
      siteLogo: appStore.siteLogo,
      supportEmail: settings.value?.support_email,
      supportDiscordUrl: settings.value?.support_discord_url,
      path: '/terms',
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
