<template>
  <div class="partners-page min-h-screen flex flex-col">
    <PublicSiteHeader />

    <main class="mx-auto w-full max-w-[1248px] flex-1 px-4 py-8 sm:px-6 lg:px-9 lg:py-12">
      <!-- Hero / Page Header -->
      <header class="partners-hero rounded-2xl border border-default bg-default p-6 sm:p-8 lg:p-10">
        <div class="grid gap-8 lg:grid-cols-12 lg:items-center">
          <div class="space-y-4 lg:col-span-8">
            <UBadge size="sm" color="primary" variant="subtle">
              {{ t('publicPortal.partners.eyebrow') }}
            </UBadge>
            <h1 class="text-2xl font-semibold tracking-tight text-highlighted sm:text-4xl sm:leading-tight">
              {{ t('publicPortal.partners.title', { siteName }) }}
            </h1>
            <p class="max-w-3xl text-sm leading-7 text-default sm:text-base">
              {{ t('publicPortal.partners.subtitle', { siteName }) }}
            </p>

            <div class="flex flex-wrap items-center gap-3 pt-2">
              <RouterLink
                :to="ticketsTarget"
                class="partners-btn partners-btn-primary"
                data-testid="partners-apply-ticket-cta"
              >
                <UIcon name="i-kubai-ticket" class="size-4" aria-hidden="true" />
                <span>{{ t('publicPortal.partners.applyTicketCta') }}</span>
              </RouterLink>

              <a
                v-if="partnerEmail"
                :href="mailtoHref"
                class="partners-btn"
                data-testid="partners-apply-email-cta"
              >
                <UIcon name="i-kubai-mail" class="size-4" aria-hidden="true" />
                <span>{{ t('publicPortal.partners.applyEmailCta', { email: partnerEmail }) }}</span>
              </a>
              <RouterLink
                v-else
                :to="localizedPublicPath('/support', locale)"
                class="partners-btn"
              >
                <UIcon name="i-kubai-lifebuoy" class="size-4" aria-hidden="true" />
                <span>{{ t('publicPortal.nav.support') }}</span>
              </RouterLink>
            </div>
          </div>

          <!-- Quick Proof & Navigation Panel -->
          <aside class="lg:col-span-4">
            <div class="rounded-xl border border-default bg-muted p-5 space-y-3.5">
              <p class="text-xs font-semibold uppercase tracking-wider text-muted">
                {{ t('publicPortal.partners.quickOverviewTitle') }}
              </p>
              <ul class="space-y-2.5 text-sm text-default">
                <li
                  v-for="item in quickHighlights"
                  :key="item"
                  class="flex items-start gap-2.5"
                >
                  <UIcon name="i-kubai-circle-check" class="mt-0.5 size-4 shrink-0 text-primary" aria-hidden="true" />
                  <span>{{ item }}</span>
                </li>
              </ul>

              <div class="flex flex-wrap gap-2 border-t border-default pt-3.5">
                <RouterLink
                  v-if="showModels"
                  :to="localizedPublicPath('/model-plaza', locale)"
                  class="partners-chip-link"
                >
                  <span>{{ t('publicSite.nav.models') }}</span>
                  <UIcon name="i-kubai-arrow-up-right" class="size-3.5" aria-hidden="true" />
                </RouterLink>
                <RouterLink :to="localizedPublicPath('/status', locale)" class="partners-chip-link">
                  <span>{{ t('publicPortal.nav.serviceStatus') }}</span>
                  <UIcon name="i-kubai-arrow-up-right" class="size-3.5" aria-hidden="true" />
                </RouterLink>
                <RouterLink :to="localizedPublicPath('/docs', locale)" class="partners-chip-link">
                  <span>{{ t('docs.title') }}</span>
                  <UIcon name="i-kubai-arrow-up-right" class="size-3.5" aria-hidden="true" />
                </RouterLink>
              </div>
            </div>
          </aside>
        </div>
      </header>

      <!-- Section 1: Partner Tracks / Who Should Apply -->
      <section class="mt-10 space-y-5" aria-labelledby="partners-tracks-heading">
        <div class="space-y-1.5">
          <h2 id="partners-tracks-heading" class="text-xl font-semibold tracking-tight text-highlighted">
            {{ t('publicPortal.partners.tracksTitle') }}
          </h2>
          <p class="max-w-3xl text-sm leading-6 text-default">
            {{ t('publicPortal.partners.tracksSubtitle') }}
          </p>
        </div>

        <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <article
            v-for="track in partnerTracks"
            :key="track.key"
            class="partners-card flex flex-col gap-3 p-5"
          >
            <div class="inline-flex h-10 w-10 items-center justify-center rounded-xl border border-primary/20 bg-primary/8 text-primary">
              <UIcon :name="track.icon" class="size-5" aria-hidden="true" />
            </div>
            <h3 class="text-base font-semibold text-highlighted">
              {{ track.title }}
            </h3>
            <p class="text-sm leading-6 text-default">
              {{ track.description }}
            </p>
          </article>
        </div>
      </section>

      <!-- Section 2: Core Platform Advantages -->
      <section class="mt-12 space-y-5" aria-labelledby="partners-advantages-heading">
        <div class="space-y-1.5">
          <h2 id="partners-advantages-heading" class="text-xl font-semibold tracking-tight text-highlighted">
            {{ t('publicPortal.partners.advantagesTitle', { siteName }) }}
          </h2>
          <p class="max-w-3xl text-sm leading-6 text-default">
            {{ t('publicPortal.partners.advantagesSubtitle') }}
          </p>
        </div>

        <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          <article
            v-for="adv in advantages"
            :key="adv.key"
            class="partners-card flex flex-col gap-2.5 p-5"
          >
            <div class="flex items-center gap-2.5">
              <UIcon :name="adv.icon" class="size-4 shrink-0 text-primary" aria-hidden="true" />
              <h3 class="text-sm font-semibold text-highlighted">
                {{ adv.title }}
              </h3>
            </div>
            <p class="text-sm leading-6 text-default">
              {{ adv.description }}
            </p>
          </article>
        </div>
      </section>

      <!-- Section 3: Partner Benefits + 4-Step Onboarding Flow -->
      <div class="mt-12 grid gap-6 lg:grid-cols-12">
        <!-- Partner Benefits -->
        <section class="partners-card p-6 lg:col-span-6 space-y-5" aria-labelledby="partners-benefits-heading">
          <div class="space-y-1.5">
            <h2 id="partners-benefits-heading" class="text-lg font-semibold text-highlighted">
              {{ t('publicPortal.partners.benefitsTitle') }}
            </h2>
            <p class="text-sm leading-6 text-default">
              {{ t('publicPortal.partners.benefitsSubtitle') }}
            </p>
          </div>

          <ul class="space-y-4">
            <li
              v-for="benefit in benefits"
              :key="benefit.key"
              class="flex items-start gap-3 rounded-xl border border-default bg-muted p-4"
            >
              <UIcon name="i-kubai-check" class="mt-0.5 size-4 shrink-0 text-primary" aria-hidden="true" />
              <div class="space-y-1">
                <p class="text-sm font-semibold text-highlighted">{{ benefit.title }}</p>
                <p class="text-xs leading-5 text-default">{{ benefit.description }}</p>
              </div>
            </li>
          </ul>
        </section>

        <!-- 4-Step Onboarding Flow -->
        <section class="partners-card p-6 lg:col-span-6 space-y-5" aria-labelledby="partners-process-heading">
          <div class="space-y-1.5">
            <h2 id="partners-process-heading" class="text-lg font-semibold text-highlighted">
              {{ t('publicPortal.partners.processTitle') }}
            </h2>
            <p class="text-sm leading-6 text-default">
              {{ t('publicPortal.partners.processSubtitle') }}
            </p>
          </div>

          <ol class="space-y-4">
            <li
              v-for="(step, idx) in processSteps"
              :key="step.key"
              class="flex items-start gap-3.5 rounded-xl border border-default bg-muted p-4"
            >
              <span class="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-primary text-xs font-semibold text-inverted">
                {{ idx + 1 }}
              </span>
              <div class="space-y-1">
                <p class="text-sm font-semibold text-highlighted">{{ step.title }}</p>
                <p class="text-xs leading-5 text-default">{{ step.description }}</p>
              </div>
            </li>
          </ol>
        </section>
      </div>

      <!-- Section 4: Application Channels + Application Brief Helper -->
      <section
        class="mt-12 rounded-2xl border border-primary/25 bg-default p-6 sm:p-8"
        aria-labelledby="partners-contact-heading"
        data-testid="partners-contact-section"
      >
        <div class="grid gap-8 lg:grid-cols-12 lg:items-start">
          <div class="space-y-4 lg:col-span-7">
            <h2 id="partners-contact-heading" class="text-xl font-semibold tracking-tight text-highlighted">
              {{ t('publicPortal.partners.contactTitle') }}
            </h2>
            <p class="text-sm leading-6 text-default">
              {{ t('publicPortal.partners.contactSubtitle', { siteName }) }}
            </p>

            <div class="grid gap-3 sm:grid-cols-2">
              <!-- Ticket Channel Card -->
              <div class="rounded-xl border border-primary/25 bg-primary/6 p-4 flex flex-col justify-between gap-3">
                <div class="space-y-1">
                  <div class="flex items-center gap-2 text-sm font-semibold text-highlighted">
                    <UIcon name="i-kubai-ticket" class="size-4 text-primary" aria-hidden="true" />
                    <span>{{ t('publicPortal.partners.ticketCardTitle') }}</span>
                  </div>
                  <p class="text-xs leading-5 text-default">
                    {{ t('publicPortal.partners.ticketCardDescription') }}
                  </p>
                </div>
                <RouterLink
                  :to="ticketsTarget"
                  class="partners-btn partners-btn-primary w-full justify-center"
                  data-testid="partners-bottom-ticket-cta"
                >
                  <span>{{ t('publicPortal.partners.applyTicketCta') }}</span>
                  <UIcon name="i-kubai-arrow-right" class="size-4" aria-hidden="true" />
                </RouterLink>
              </div>

              <!-- Email Channel Card -->
              <div class="rounded-xl border border-default bg-muted p-4 flex flex-col justify-between gap-3">
                <div class="space-y-1">
                  <div class="flex items-center gap-2 text-sm font-semibold text-highlighted">
                    <UIcon name="i-kubai-mail" class="size-4 text-primary" aria-hidden="true" />
                    <span>{{ t('publicPortal.partners.emailCardTitle') }}</span>
                  </div>
                  <p class="text-xs leading-5 text-default">
                    {{ t('publicPortal.partners.emailCardDescription') }}
                  </p>
                  <p v-if="partnerEmail" class="pt-1 font-mono text-xs font-medium text-primary break-all">
                    {{ partnerEmail }}
                  </p>
                </div>
                <div v-if="partnerEmail" class="flex flex-wrap items-center gap-2">
                  <a
                    :href="mailtoHref"
                    class="partners-btn flex-1 justify-center"
                    data-testid="partners-bottom-email-cta"
                  >
                    <span>{{ t('publicPortal.support.sendEmail') }}</span>
                  </a>
                  <button
                    type="button"
                    class="partners-btn"
                    data-testid="partners-copy-email"
                    @click="copyPartnerEmail"
                  >
                    <UIcon :name="emailCopied ? 'i-kubai-check' : 'i-kubai-copy'" class="size-3.5" aria-hidden="true" />
                    <span>{{ emailCopied ? t('publicPortal.support.copied') : t('publicPortal.support.copyValue') }}</span>
                  </button>
                </div>
                <RouterLink
                  v-else
                  :to="localizedPublicPath('/support', locale)"
                  class="partners-btn w-full justify-center"
                >
                  <span>{{ t('publicPortal.nav.support') }}</span>
                </RouterLink>
              </div>
            </div>
          </div>

          <!-- Application Checklist & One-Click Template Copy -->
          <div class="rounded-xl border border-default bg-muted p-5 space-y-3 lg:col-span-5">
            <div class="flex items-center justify-between gap-2">
              <p class="text-sm font-semibold text-highlighted">
                {{ t('publicPortal.partners.checklistTitle') }}
              </p>
              <button
                type="button"
                class="partners-chip-link"
                data-testid="partners-copy-template"
                @click="copyApplicationTemplate"
              >
                <UIcon :name="templateCopied ? 'i-kubai-check' : 'i-kubai-copy'" class="size-3.5" aria-hidden="true" />
                <span>{{ templateCopied ? t('publicPortal.support.copied') : t('publicPortal.partners.copyTemplateCta') }}</span>
              </button>
            </div>
            <p class="text-xs leading-5 text-default">
              {{ t('publicPortal.partners.checklistHint') }}
            </p>
            <ul class="space-y-2 text-xs leading-5 text-highlighted">
              <li
                v-for="item in checklistItems"
                :key="item"
                class="flex items-start gap-2"
              >
                <UIcon name="i-kubai-check" class="mt-0.5 size-3.5 shrink-0 text-primary" aria-hidden="true" />
                <span>{{ item }}</span>
              </li>
            </ul>
          </div>
        </div>
      </section>

      <!-- Section 5: Frequently Asked Questions -->
      <section class="mt-12 space-y-5" aria-labelledby="partners-faq-heading">
        <h2 id="partners-faq-heading" class="text-xl font-semibold tracking-tight text-highlighted">
          {{ t('publicPortal.partners.faqTitle') }}
        </h2>

        <div class="grid gap-4 md:grid-cols-2">
          <article
            v-for="faq in faqItems"
            :key="faq.key"
            class="partners-card p-5 space-y-2"
          >
            <h3 class="text-sm font-semibold text-highlighted">
              {{ faq.question }}
            </h3>
            <p class="text-sm leading-6 text-default">
              {{ faq.answer }}
            </p>
          </article>
        </div>
      </section>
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
import { useClipboard } from '@/composables/useClipboard'
import { isLocaleCode, localizedPublicPath } from '@/i18n/localeConfig'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { parseSupportContact } from '@/utils/supportContact'
import { indexablePublicQuery, writePageHead } from '@/utils/publicSeo'

const { t, locale } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const authStore = useAuthStore()

const { copied: emailCopied, copyToClipboard: copyEmail } = useClipboard()
const { copied: templateCopied, copyToClipboard: copyTemplate } = useClipboard()

const settings = computed(() => appStore.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || appStore.siteName || 'Sub2API')
const showModels = computed(
  () =>
    isFeatureFlagEnabled(FeatureFlags.modelPlaza) &&
    (authStore.isAuthenticated || settings.value?.model_plaza_require_auth !== true)
)

const partnerEmail = computed(() => {
  const direct = settings.value?.support_email?.trim() || ''
  if (/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(direct)) return direct
  const parsed = parseSupportContact(settings.value?.contact_info?.trim() || '')
  const emailChannel = parsed.channels.find((ch) => ch.type === 'email')
  return emailChannel?.copyValue || ''
})

const ticketSubject = computed(() => t('publicPortal.partners.ticketSubject'))

const ticketsTarget = computed(() => {
  const subject = ticketSubject.value.trim().slice(0, 120)
  const redirectPath = `/tickets?subject=${encodeURIComponent(subject)}`
  if (authStore.isAuthenticated) {
    return { path: '/tickets', query: { subject } }
  }
  return { path: '/login', query: { redirect: redirectPath } }
})

const mailtoHref = computed(() => {
  if (!partnerEmail.value) return ''
  const subject = encodeURIComponent(ticketSubject.value)
  const body = encodeURIComponent(applicationTemplate.value)
  return `mailto:${partnerEmail.value}?subject=${subject}&body=${body}`
})

const quickHighlights = computed(() => [
  t('publicPortal.partners.highlights.protocols'),
  t('publicPortal.partners.highlights.stability'),
  t('publicPortal.partners.highlights.privacy'),
  t('publicPortal.partners.highlights.support'),
])

const partnerTracks = computed(() => [
  {
    key: 'resellers',
    icon: 'i-kubai-server',
    title: t('publicPortal.partners.tracks.resellers.title'),
    description: t('publicPortal.partners.tracks.resellers.description'),
  },
  {
    key: 'creators',
    icon: 'i-kubai-megaphone',
    title: t('publicPortal.partners.tracks.creators.title'),
    description: t('publicPortal.partners.tracks.creators.description'),
  },
  {
    key: 'studios',
    icon: 'i-kubai-code',
    title: t('publicPortal.partners.tracks.studios.title'),
    description: t('publicPortal.partners.tracks.studios.description'),
  },
  {
    key: 'integrators',
    icon: 'i-kubai-layers',
    title: t('publicPortal.partners.tracks.integrators.title'),
    description: t('publicPortal.partners.tracks.integrators.description'),
  },
])

const advantages = computed(() => [
  {
    key: 'unifiedApi',
    icon: 'i-kubai-zap',
    title: t('publicPortal.partners.advantages.unifiedApi.title'),
    description: t('publicPortal.partners.advantages.unifiedApi.description'),
  },
  {
    key: 'pricing',
    icon: 'i-kubai-badge-percent',
    title: t('publicPortal.partners.advantages.pricing.title'),
    description: t('publicPortal.partners.advantages.pricing.description'),
  },
  {
    key: 'monitoring',
    icon: 'i-kubai-activity',
    title: t('publicPortal.partners.advantages.monitoring.title'),
    description: t('publicPortal.partners.advantages.monitoring.description'),
  },
  {
    key: 'privacy',
    icon: 'i-kubai-shield-check',
    title: t('publicPortal.partners.advantages.privacy.title'),
    description: t('publicPortal.partners.advantages.privacy.description'),
  },
  {
    key: 'management',
    icon: 'i-kubai-key-round',
    title: t('publicPortal.partners.advantages.management.title'),
    description: t('publicPortal.partners.advantages.management.description'),
  },
  {
    key: 'engineeringSupport',
    icon: 'i-kubai-lifebuoy',
    title: t('publicPortal.partners.advantages.engineeringSupport.title'),
    description: t('publicPortal.partners.advantages.engineeringSupport.description'),
  },
])

const benefits = computed(() => [
  {
    key: 'tailoredPlan',
    title: t('publicPortal.partners.benefits.tailoredPlan.title'),
    description: t('publicPortal.partners.benefits.tailoredPlan.description'),
  },
  {
    key: 'priorityRouting',
    title: t('publicPortal.partners.benefits.priorityRouting.title'),
    description: t('publicPortal.partners.benefits.priorityRouting.description'),
  },
  {
    key: 'transparentBilling',
    title: t('publicPortal.partners.benefits.transparentBilling.title'),
    description: t('publicPortal.partners.benefits.transparentBilling.description'),
  },
  {
    key: 'enablement',
    title: t('publicPortal.partners.benefits.enablement.title'),
    description: t('publicPortal.partners.benefits.enablement.description'),
  },
])

const processSteps = computed(() => [
  {
    key: 'submit',
    title: t('publicPortal.partners.process.step1.title'),
    description: t('publicPortal.partners.process.step1.description'),
  },
  {
    key: 'align',
    title: t('publicPortal.partners.process.step2.title'),
    description: t('publicPortal.partners.process.step2.description'),
  },
  {
    key: 'verify',
    title: t('publicPortal.partners.process.step3.title'),
    description: t('publicPortal.partners.process.step3.description'),
  },
  {
    key: 'launch',
    title: t('publicPortal.partners.process.step4.title'),
    description: t('publicPortal.partners.process.step4.description'),
  },
])

const checklistItems = computed(() => [
  t('publicPortal.partners.checklist.role'),
  t('publicPortal.partners.checklist.models'),
  t('publicPortal.partners.checklist.scenario'),
  t('publicPortal.partners.checklist.contact'),
])

const applicationTemplate = computed(() =>
  [
    `${t('publicPortal.partners.ticketSubject')} (${siteName.value})`,
    `- ${t('publicPortal.partners.checklist.role')}`,
    `- ${t('publicPortal.partners.checklist.models')}`,
    `- ${t('publicPortal.partners.checklist.scenario')}`,
    `- ${t('publicPortal.partners.checklist.contact')}`,
  ].join('\n')
)

const faqItems = computed(() => [
  {
    key: 'who',
    question: t('publicPortal.partners.faq.who.question'),
    answer: t('publicPortal.partners.faq.who.answer'),
  },
  {
    key: 'protocols',
    question: t('publicPortal.partners.faq.protocols.question'),
    answer: t('publicPortal.partners.faq.protocols.answer'),
  },
  {
    key: 'terms',
    question: t('publicPortal.partners.faq.terms.question'),
    answer: t('publicPortal.partners.faq.terms.answer'),
  },
  {
    key: 'privacy',
    question: t('publicPortal.partners.faq.privacy.question'),
    answer: t('publicPortal.partners.faq.privacy.answer'),
  },
])

async function copyPartnerEmail() {
  if (!partnerEmail.value) return
  await copyEmail(partnerEmail.value)
}

async function copyApplicationTemplate() {
  await copyTemplate(applicationTemplate.value)
}

watch(
  [locale, siteName, () => appStore.siteLogo, () => appStore.backendModeEnabled, () => route.fullPath],
  () => {
    const activeLocale = isLocaleCode(locale.value) ? locale.value : undefined
    const urlLocale = isLocaleCode(route.query.lang) ? route.query.lang : undefined
    writePageHead({
      title: `${t('seo.partners.title')} · ${siteName.value}`,
      description: t('seo.partners.description'),
      siteName: siteName.value,
      siteLogo: appStore.siteLogo,
      supportEmail: settings.value?.support_email,
      supportDiscordUrl: settings.value?.support_discord_url,
      path: '/partners',
      type: 'WebPage',
      locale: activeLocale,
      urlLocale,
      translated: true,
      noIndex: appStore.backendModeEnabled || !indexablePublicQuery(route.query),
    })
  },
  { immediate: true }
)

onMounted(() => {
  if (!appStore.publicSettingsLoaded) {
    void appStore.fetchPublicSettings()
  }
})
</script>

<style scoped>
.partners-page {
  background: var(--app-page-bg);
  color: var(--ui-text-highlighted);
}

.partners-card {
  border: 1px solid var(--ui-border);
  border-radius: 14px;
  background: var(--ui-bg);
}

.partners-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
  border: 1px solid var(--ui-border);
  border-radius: 10px;
  background: var(--ui-bg);
  padding: 0.55rem 0.95rem;
  font-size: 0.875rem;
  font-weight: 500;
  color: var(--ui-text-highlighted);
  transition: border-color 0.15s, color 0.15s, opacity 0.15s, background-color 0.15s;
}

.partners-btn:hover {
  border-color: var(--ui-primary);
  color: var(--ui-primary);
}

.partners-btn-primary {
  border-color: var(--ui-primary);
  background: var(--ui-primary);
  color: var(--ui-text-inverted);
}

.partners-btn-primary:hover {
  border-color: var(--ui-primary);
  background: var(--ui-primary);
  color: var(--ui-text-inverted);
  opacity: 0.9;
}

.partners-chip-link {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  border: 1px solid var(--ui-border);
  border-radius: 999px;
  background: var(--ui-bg);
  padding: 0.28rem 0.68rem;
  font-size: 0.75rem;
  font-weight: 500;
  color: var(--ui-text);
  transition: border-color 0.15s, color 0.15s;
}

.partners-chip-link:hover {
  border-color: var(--ui-primary);
  color: var(--ui-primary);
}
</style>
