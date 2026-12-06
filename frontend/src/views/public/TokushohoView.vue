<template>
  <div class="min-h-screen bg-background text-foreground flex flex-col" data-testid="tokushoho-page">
    <PublicSiteHeader />

    <main class="flex-1 mx-auto w-full max-w-4xl px-4 py-10 sm:px-6 lg:py-14">
      <section class="space-y-3 border-b border-border pb-6">
        <Badge variant="secondary">{{ t('publicPortal.tokushoho.eyebrow') }}</Badge>
        <h1 class="text-3xl font-bold tracking-tight">
          {{ t('publicPortal.tokushoho.title') }}
        </h1>
        <p class="max-w-2xl text-sm leading-6 text-muted-foreground">
          {{ t('publicPortal.tokushoho.subtitle', { siteName }) }}
        </p>
      </section>

      <!-- Custom Operator Markdown Disclosure (Sanitized) -->
      <Card v-if="customHtml" class="mt-8" data-testid="tokushoho-custom-markdown">
        <CardContent class="pt-6">
          <div class="tokushoho-markdown" v-html="customHtml" />
        </CardContent>
      </Card>

      <!-- Structured Auto-Populated Specified Commercial Transactions Act Table -->
      <Card v-else class="mt-8 overflow-hidden" data-testid="tokushoho-default-table">
        <CardContent class="p-0">
          <dl class="divide-y divide-border text-sm">
            <div
              v-for="row in disclosureRows"
              :key="row.key"
              class="grid grid-cols-1 gap-1 px-6 py-4 sm:grid-cols-3 sm:gap-4"
            >
              <dt class="font-medium text-foreground">{{ row.label }}</dt>
              <dd class="whitespace-pre-line break-words text-muted-foreground sm:col-span-2">
                <a
                  v-if="row.href"
                  :href="row.href"
                  class="font-medium text-primary hover:underline"
                >
                  {{ row.value }}
                </a>
                <RouterLink
                  v-else-if="row.to"
                  :to="row.to"
                  class="font-medium text-primary hover:underline"
                >
                  {{ row.value }}
                </RouterLink>
                <span v-else>{{ row.value }}</span>
              </dd>
            </div>
          </dl>
        </CardContent>
      </Card>

      <div class="mt-8 flex flex-wrap gap-3">
        <Button as-child variant="outline" size="sm">
          <RouterLink :to="localizedPublicPath('/refund-policy', locale)">
            {{ t('publicPortal.nav.refundPolicy') }}
          </RouterLink>
        </Button>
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
      </div>
    </main>

    <PublicSiteFooter />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import PublicSiteHeader from '@/components/public/PublicSiteHeader.vue'
import PublicSiteFooter from '@/components/public/PublicSiteFooter.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { isLocaleCode, localizedPublicPath } from '@/i18n/localeConfig'
import { useAppStore } from '@/stores/app'
import { indexablePublicQuery, writePageHead } from '@/utils/publicSeo'

const { t, locale } = useI18n()
const route = useRoute()
const appStore = useAppStore()

marked.setOptions({
  breaks: true,
  gfm: true,
})

const settings = computed(() => appStore.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || appStore.siteName || 'Sub2API')

const customHtml = computed(() => {
  const md = settings.value?.jp_tokushoho_content_md?.trim() || ''
  if (!md) return ''
  const rawHtml = marked.parse(md) as string
  return DOMPurify.sanitize(rawHtml, {
    FORBID_TAGS: ['script', 'style', 'iframe', 'object', 'embed', 'form'],
    FORBID_ATTR: ['onerror', 'onload', 'onclick', 'onmouseover'],
  })
})

const operatorName = computed(
  () => settings.value?.receipt_merchant_name?.trim() || siteName.value
)

const operatorAddress = computed(
  () =>
    settings.value?.receipt_merchant_address?.trim() ||
    t('publicPortal.tokushoho.fields.disclosedUponRequest')
)

const contactEmail = computed(() => {
  const candidate =
    settings.value?.receipt_merchant_email?.trim() ||
    settings.value?.support_email?.trim() ||
    ''
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(candidate) ? candidate : ''
})

const contactDisplay = computed(
  () =>
    contactEmail.value ||
    settings.value?.contact_info?.trim() ||
    t('publicPortal.tokushoho.fields.contactViaSupport')
)

interface DisclosureRow {
  key: string
  label: string
  value: string
  href?: string
  to?: string
}

const disclosureRows = computed<DisclosureRow[]>(() => [
  {
    key: 'seller',
    label: t('publicPortal.tokushoho.fields.seller'),
    value: operatorName.value,
  },
  {
    key: 'serviceName',
    label: t('publicPortal.tokushoho.fields.serviceName'),
    value: siteName.value,
  },
  {
    key: 'address',
    label: t('publicPortal.tokushoho.fields.address'),
    value: operatorAddress.value,
  },
  {
    key: 'contact',
    label: t('publicPortal.tokushoho.fields.contact'),
    value: contactDisplay.value,
    href: contactEmail.value ? `mailto:${contactEmail.value}` : undefined,
  },
  {
    key: 'price',
    label: t('publicPortal.tokushoho.fields.price'),
    value: t('publicPortal.tokushoho.fields.priceValue'),
    to: localizedPublicPath('/model-plaza', locale.value),
  },
  {
    key: 'additionalFees',
    label: t('publicPortal.tokushoho.fields.additionalFees'),
    value: t('publicPortal.tokushoho.fields.additionalFeesValue'),
  },
  {
    key: 'paymentMethods',
    label: t('publicPortal.tokushoho.fields.paymentMethods'),
    value: t('publicPortal.tokushoho.fields.paymentMethodsValue'),
  },
  {
    key: 'paymentTiming',
    label: t('publicPortal.tokushoho.fields.paymentTiming'),
    value: t('publicPortal.tokushoho.fields.paymentTimingValue'),
  },
  {
    key: 'deliveryTiming',
    label: t('publicPortal.tokushoho.fields.deliveryTiming'),
    value: t('publicPortal.tokushoho.fields.deliveryTimingValue'),
  },
  {
    key: 'returns',
    label: t('publicPortal.tokushoho.fields.returns'),
    value: t('publicPortal.tokushoho.fields.returnsValue'),
    to: localizedPublicPath('/refund-policy', locale.value),
  },
])

watch(
  [locale, siteName, () => appStore.siteLogo, () => appStore.backendModeEnabled, () => route.fullPath],
  () => {
    const activeLocale = isLocaleCode(locale.value) ? locale.value : undefined
    const urlLocale = isLocaleCode(route.query.lang) ? route.query.lang : undefined
    writePageHead({
      title: `${t('seo.tokushoho.title')} · ${siteName.value}`,
      description: t('seo.tokushoho.description'),
      siteName: siteName.value,
      siteLogo: appStore.siteLogo,
      supportEmail: settings.value?.support_email,
      supportDiscordUrl: settings.value?.support_discord_url,
      path: '/legal/tokushoho',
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

<style scoped>
.tokushoho-markdown {
  line-height: 1.75;
  overflow-wrap: anywhere;
  font-size: 0.9375rem;
}
.tokushoho-markdown :deep(h1),
.tokushoho-markdown :deep(h2),
.tokushoho-markdown :deep(h3) {
  font-weight: 600;
  margin-top: 1.25rem;
  margin-bottom: 0.5rem;
}
.tokushoho-markdown :deep(p),
.tokushoho-markdown :deep(ul),
.tokushoho-markdown :deep(ol) {
  margin-bottom: 0.75rem;
}
.tokushoho-markdown :deep(table) {
  width: 100%;
  border-collapse: collapse;
  margin: 1rem 0;
}
.tokushoho-markdown :deep(th),
.tokushoho-markdown :deep(td) {
  border: 1px solid hsl(var(--border));
  padding: 0.625rem 0.75rem;
  text-align: left;
}
.tokushoho-markdown :deep(th) {
  background: hsl(var(--muted) / 0.5);
  font-weight: 600;
}
</style>
