<template>
  <!-- Clean, Airy FAQ Accordion (Preserves all 4 items matching FAQPage JSON-LD) -->
  <section
    id="faq"
    class="scroll-mt-20 border-t border-zinc-200/80 py-20 sm:py-24 dark:border-white/[0.08]"
    aria-labelledby="gateway-faq-title"
  >
    <div class="mx-auto grid max-w-[1280px] grid-cols-1 gap-10 px-4 sm:px-6 lg:grid-cols-12 lg:gap-16 lg:px-8">
      <div class="lg:col-span-4">
        <p class="font-mono text-[11px] font-semibold uppercase tracking-[0.14em] text-zinc-600 dark:text-zinc-400">
          {{ copy.faqEyebrow }}
        </p>
        <h2
          id="gateway-faq-title"
          class="mt-2 text-2xl font-semibold tracking-[-0.03em] text-zinc-950 sm:text-3xl dark:text-zinc-50"
        >
          {{ copy.faqTitle }}
        </h2>
        <p class="mt-3 text-sm leading-relaxed text-zinc-600 dark:text-zinc-400">
          {{ copy.faqDescription }}
        </p>
        <div class="mt-5 flex flex-wrap items-center gap-4 text-sm font-medium">
          <RouterLink
            :to="localizedPublicPath('/docs', locale)"
            class="inline-flex items-center gap-1 text-zinc-950 transition-colors hover:text-zinc-600 dark:text-zinc-100 dark:hover:text-zinc-300"
          >
            <span>{{ t('docs.title') }}</span>
            <ArrowUpRight :size="14" aria-hidden="true" />
          </RouterLink>
          <RouterLink
            :to="localizedPublicPath('/quickstart', locale)"
            class="inline-flex items-center gap-1 text-zinc-600 transition-colors hover:text-zinc-950 dark:text-zinc-400 dark:hover:text-zinc-100"
          >
            <span>{{ t('publicPortal.nav.quickstart') }}</span>
            <ArrowUpRight :size="14" aria-hidden="true" />
          </RouterLink>
        </div>
      </div>

      <div class="divide-y divide-zinc-200/80 lg:col-span-8 dark:divide-white/[0.08]">
        <details
          v-for="(item, index) in faqItems"
          :key="item.question"
          name="gateway-home-faq"
          :open="index === 0"
          class="faq-item group py-5 first:pt-0 last:pb-0"
        >
          <summary class="flex cursor-pointer list-none items-center justify-between gap-4 py-1 text-[16px] font-medium text-zinc-950 transition-colors hover:text-zinc-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-zinc-950 dark:text-zinc-50 dark:hover:text-zinc-300 dark:focus-visible:outline-white">
            <span>{{ item.question }}</span>
            <ChevronDown
              :size="17"
              class="shrink-0 text-zinc-400 transition-transform duration-200 group-open:rotate-180 dark:text-zinc-500"
              aria-hidden="true"
            />
          </summary>
          <p class="mt-3 max-w-2xl text-sm leading-relaxed text-zinc-600 dark:text-zinc-400">
            {{ item.answer }}
          </p>
          <RouterLink
            :to="item.path"
            class="mt-3 inline-flex items-center gap-1 text-xs font-medium text-zinc-900 hover:underline hover:underline-offset-4 dark:text-zinc-200"
          >
            <span>{{ item.link }}</span>
            <ArrowUpRight :size="13" aria-hidden="true" />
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
      <div class="cta-banner relative overflow-hidden rounded-2xl border border-zinc-200/90 bg-zinc-50 px-6 py-14 text-center sm:px-12 sm:py-16 dark:border-white/10 dark:bg-[#111114]">
        <div class="relative z-10 mx-auto max-w-2xl">
          <p class="font-mono text-[11px] font-semibold uppercase tracking-[0.14em] text-emerald-700 dark:text-emerald-400">
            {{ copy.startEyebrow }}
          </p>
          <h2
            id="gateway-start-title"
            class="mt-3 text-3xl font-semibold tracking-[-0.035em] text-zinc-950 sm:text-4xl dark:text-zinc-50"
          >
            {{ copy.startTitle }}
          </h2>
          <p class="mx-auto mt-3 max-w-xl text-[15px] leading-relaxed text-zinc-600 dark:text-zinc-400">
            {{ copy.startSubtitle }}
          </p>

          <div class="mt-8 flex flex-wrap items-center justify-center gap-3">
            <RouterLink
              :to="startPath"
              class="inline-flex h-10 items-center justify-center gap-2 rounded-lg bg-zinc-950 px-5 text-sm font-medium text-white transition-colors hover:bg-zinc-800 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-zinc-950 dark:bg-white dark:text-zinc-950 dark:hover:bg-zinc-200 dark:focus-visible:outline-white"
            >
              <span>{{ t(isAuthenticated ? 'publicHome.actions.dashboard' : 'publicHome.actions.getStarted') }}</span>
              <ArrowRight :size="15" aria-hidden="true" />
            </RouterLink>
            <RouterLink
              :to="localizedPublicPath('/quickstart', locale)"
              class="inline-flex h-10 items-center justify-center gap-2 rounded-lg border border-zinc-200 bg-white px-5 text-sm font-medium text-zinc-900 transition-colors hover:border-zinc-300 hover:bg-zinc-50 dark:border-white/[0.12] dark:bg-white/[0.03] dark:text-zinc-100 dark:hover:border-white/20 dark:hover:bg-white/[0.06]"
            >
              <span>{{ t('publicSite.nav.quickStart') }}</span>
            </RouterLink>
            <RouterLink
              to="/playground"
              class="inline-flex h-10 items-center justify-center gap-1.5 px-3 text-sm font-medium text-zinc-600 transition-colors hover:text-zinc-950 dark:text-zinc-400 dark:hover:text-white"
            >
              <span>{{ copy.playgroundCta }}</span>
              <ArrowUpRight :size="14" aria-hidden="true" />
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
import { ArrowRight, ArrowUpRight, ChevronDown } from '@lucide/vue'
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
  background-image: radial-gradient(ellipse 65% 55% at 50% 0%, rgb(16 185 129 / 8%), transparent 70%);
}

html.dark .cta-banner {
  background-image: radial-gradient(ellipse 65% 55% at 50% 0%, rgb(52 211 153 / 11%), transparent 70%);
}
</style>
