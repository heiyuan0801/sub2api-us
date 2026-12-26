<template>
  <!-- Clean, Airy FAQ Accordion (Preserves all 4 items matching FAQPage JSON-LD) -->
  <section
    id="faq"
    class="scroll-mt-20 border-t border-default py-20 sm:py-24"
    aria-labelledby="gateway-faq-title"
  >
    <div class="mx-auto grid max-w-[1280px] grid-cols-1 gap-10 px-4 sm:px-6 lg:grid-cols-12 lg:gap-16 lg:px-8">
      <div class="lg:col-span-4">
        <p class="font-mono text-[11px] font-semibold uppercase tracking-[0.14em] text-muted">
          {{ copy.faqEyebrow }}
        </p>
        <h2
          id="gateway-faq-title"
          class="mt-2 text-2xl font-semibold tracking-[-0.03em] text-highlighted sm:text-3xl"
        >
          {{ copy.faqTitle }}
        </h2>
        <p class="mt-3 text-sm leading-relaxed text-muted">
          {{ copy.faqDescription }}
        </p>
        <div class="mt-5 flex flex-wrap items-center gap-4 text-sm font-medium">
          <RouterLink
            :to="localizedPublicPath('/docs', locale)"
            class="inline-flex items-center gap-1 text-highlighted transition-colors hover:text-primary"
          >
            <span>{{ t('docs.title') }}</span>
            <UIcon name="i-kubai-arrow-up-right" class="size-3.5" aria-hidden="true" />
          </RouterLink>
          <RouterLink
            :to="localizedPublicPath('/quickstart', locale)"
            class="inline-flex items-center gap-1 text-muted transition-colors hover:text-highlighted"
          >
            <span>{{ t('publicPortal.nav.quickstart') }}</span>
            <UIcon name="i-kubai-arrow-up-right" class="size-3.5" aria-hidden="true" />
          </RouterLink>
        </div>
      </div>

      <div class="divide-y divide-(--ui-border) lg:col-span-8">
        <details
          v-for="(item, index) in faqItems"
          :key="item.question"
          name="gateway-home-faq"
          :open="index === 0"
          class="faq-item group py-5 first:pt-0 last:pb-0"
        >
          <summary class="flex cursor-pointer list-none items-center justify-between gap-4 py-1 text-[16px] font-medium text-highlighted transition-colors hover:text-primary focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-primary">
            <span>{{ item.question }}</span>
            <UIcon
              name="i-kubai-chevron-down"
              class="size-4 shrink-0 text-muted transition-transform duration-200 group-open:rotate-180"
              aria-hidden="true"
            />
          </summary>
          <p class="mt-3 max-w-2xl text-sm leading-relaxed text-muted">
            {{ item.answer }}
          </p>
          <RouterLink
            :to="item.path"
            class="mt-3 inline-flex items-center gap-1 text-xs font-medium text-primary hover:underline hover:underline-offset-4"
          >
            <span>{{ item.link }}</span>
            <UIcon name="i-kubai-arrow-up-right" class="size-3.5" aria-hidden="true" />
          </RouterLink>
        </details>
      </div>
    </div>
  </section>

  <!-- High-Contrast Bottom Conversion CTA Banner -->
  <section
    id="get-started"
    class="pb-24 pt-6"
    aria-labelledby="gateway-start-title"
  >
    <div class="mx-auto max-w-[1280px] px-4 sm:px-6 lg:px-8">
      <div class="cta-banner relative overflow-hidden rounded-2xl border border-default bg-default px-6 py-14 text-center sm:px-12 sm:py-16">
        <div class="relative z-10 mx-auto max-w-2xl">
          <p class="font-mono text-[11px] font-semibold uppercase tracking-[0.14em] text-emerald-700 dark:text-emerald-400">
            {{ copy.startEyebrow }}
          </p>
          <h2
            id="gateway-start-title"
            class="mt-3 text-3xl font-semibold tracking-[-0.035em] text-highlighted sm:text-4xl"
          >
            {{ copy.startTitle }}
          </h2>
          <p class="mx-auto mt-3 max-w-xl text-[15px] leading-relaxed text-muted">
            {{ copy.startSubtitle }}
          </p>

          <div class="mt-8 flex flex-wrap items-center justify-center gap-3">
            <RouterLink
              :to="startPath"
              class="inline-flex h-10 items-center justify-center gap-2 rounded-full bg-primary px-5 text-sm font-medium text-inverted transition-colors hover:bg-primary/90 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
            >
              <span>{{ t(isAuthenticated ? 'publicHome.actions.dashboard' : 'publicHome.actions.getStarted') }}</span>
              <UIcon name="i-kubai-arrow-right" class="size-4" aria-hidden="true" />
            </RouterLink>
            <RouterLink
              :to="localizedPublicPath('/quickstart', locale)"
              class="inline-flex h-10 items-center justify-center gap-2 rounded-full border border-default bg-muted px-5 text-sm font-medium text-highlighted transition-colors hover:border-accented hover:bg-elevated"
            >
              <span>{{ t('publicSite.nav.quickStart') }}</span>
            </RouterLink>
            <RouterLink
              to="/playground"
              class="inline-flex h-10 items-center justify-center gap-1.5 px-3 text-sm font-medium text-muted transition-colors hover:text-highlighted"
            >
              <span>{{ copy.playgroundCta }}</span>
              <UIcon name="i-kubai-arrow-up-right" class="size-3.5" aria-hidden="true" />
            </RouterLink>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { isLocaleCode, localizedPublicPath } from '@/i18n/localeConfig'
import { gatewayDetailsCopy } from './gatewayDetailsCopy'

const props = defineProps<{
  siteName: string
  providers: readonly { name: string; count: number }[]
  modelCount: number
  groupCount: number
  showModels: boolean
  showMonitor: boolean
  gatewayRoot: string
  startPath: string
  isAuthenticated: boolean
  protocols?: readonly { id: string; label: string }[]
  requestExamples?: Readonly<Record<string, string>>
}>()

const { t, locale } = useI18n()
const copy = computed(() => gatewayDetailsCopy[isLocaleCode(locale.value) ? locale.value : 'en'])
const marketPath = computed(() => localizedPublicPath('/model-plaza', locale.value))
const docsPath = computed(() => localizedPublicPath('/docs/api', locale.value))

const faqItems = computed(() => [
  {
    question: copy.value.faqStart,
    answer: copy.value.answerStart,
    path: localizedPublicPath('/quickstart', locale.value),
    link: t('publicSite.nav.quickStart'),
  },
  {
    question: copy.value.faqModels,
    answer: copy.value.answerModels,
    path: props.showModels ? marketPath.value : docsPath.value,
    link: t(props.showModels ? 'publicSite.market.heading' : 'publicSite.nav.apiDocs'),
  },
  {
    question: copy.value.faqCosts,
    answer: copy.value.answerCosts,
    path: props.showModels ? marketPath.value : '/usage',
    link: t(props.showModels ? 'publicSite.market.heading' : 'publicHome.services.usage.title'),
  },
  {
    question: copy.value.faqStatus,
    answer: copy.value.answerStatus,
    path: props.showMonitor ? '/monitor' : localizedPublicPath('/status', locale.value),
    link: t(props.showMonitor ? 'nav.channelStatus' : 'publicPortal.nav.serviceStatus'),
  },
])
</script>

<style scoped>
.faq-item summary::-webkit-details-marker {
  display: none;
}

.cta-banner {
  background-image: radial-gradient(ellipse 65% 55% at 50% 0%, color-mix(in srgb, var(--ui-primary) 9%, transparent), transparent 70%);
}

html.dark .cta-banner {
  background-image: radial-gradient(ellipse 65% 55% at 50% 0%, color-mix(in srgb, var(--ui-primary) 13%, transparent), transparent 70%);
}
</style>
