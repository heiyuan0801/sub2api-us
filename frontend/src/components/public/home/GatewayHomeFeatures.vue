<template>
  <!-- Subtle Monochrome Model Ecosystem / Providers Strip -->
  <section
    class="border-y border-zinc-200/80 bg-zinc-50/50 py-6 dark:border-white/[0.08] dark:bg-white/[0.015]"
    :aria-label="copy.providersLabel"
  >
    <div class="mx-auto max-w-[1280px] px-4 sm:px-6 lg:px-8">
      <div class="flex flex-wrap items-center justify-center gap-x-7 gap-y-3 sm:gap-x-10">
        <component
          :is="showModelPlaza ? RouterLink : 'span'"
          v-for="item in ecosystemProviders"
          :key="item.key"
          v-bind="showModelPlaza ? { to: modelPath(item.searchQuery) } : {}"
          class="inline-flex items-center gap-2 text-sm font-medium text-zinc-600 transition-colors dark:text-zinc-400"
          :class="showModelPlaza ? 'hover:text-zinc-950 dark:hover:text-zinc-50' : ''"
        >
          <PlatformIcon
            v-if="item.iconPlatform"
            :platform="item.iconPlatform"
            size="sm"
            aria-hidden="true"
          />
          <svg
            v-else
            class="h-4 w-4 shrink-0"
            viewBox="0 0 24 24"
            fill="currentColor"
            aria-hidden="true"
          >
            <path d="M12 2.5 14.9 9.1 21.5 12 14.9 14.9 12 21.5 9.1 14.9 2.5 12 9.1 9.1 12 2.5Z" />
          </svg>
          <span>{{ item.label }}</span>
          <span
            v-if="item.count > 0"
            class="font-mono text-[11px] tabular-nums text-zinc-600 dark:text-zinc-400"
          >
            {{ item.count }}
          </span>
        </component>
      </div>
    </div>
  </section>

  <!-- Live Model Pricing Matrix (OpenRouter style) -->
  <section
    v-if="showModelPlaza && (pricingRows.length || pricingLoading)"
    id="pricing"
    class="py-20 sm:py-24"
    aria-labelledby="live-pricing-title"
  >
    <div class="mx-auto max-w-[1280px] px-4 sm:px-6 lg:px-8">
      <div class="mb-8 flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
        <div class="max-w-2xl">
          <p class="font-mono text-[11px] font-semibold uppercase tracking-[0.14em] text-emerald-700 dark:text-emerald-400">
            {{ copy.pricingEyebrow }}
          </p>
          <h2
            id="live-pricing-title"
            class="mt-2 text-2xl font-semibold tracking-[-0.03em] text-zinc-950 sm:text-3xl dark:text-zinc-50"
          >
            {{ copy.pricingTitle }}
          </h2>
          <p class="mt-2 text-sm leading-relaxed text-zinc-600 sm:text-[15px] dark:text-zinc-400">
            {{ copy.pricingSubtitle }}
          </p>
        </div>

        <RouterLink
          :to="marketPath"
          class="inline-flex shrink-0 items-center gap-1.5 text-sm font-medium text-zinc-900 transition-colors hover:text-zinc-600 dark:text-zinc-100 dark:hover:text-zinc-300"
          @pointerenter="prefetchPath(marketPath)"
          @focus="prefetchPath(marketPath)"
        >
          <span>{{ copy.exploreAllModels }}</span>
          <ArrowRight :size="15" aria-hidden="true" />
        </RouterLink>
      </div>

      <div class="overflow-hidden rounded-xl border border-zinc-200/90 bg-white dark:border-white/10 dark:bg-[#111114]">
        <div class="overflow-x-auto">
          <table class="w-full border-collapse text-left text-sm">
            <thead>
              <tr class="border-b border-zinc-200/80 bg-zinc-50/80 text-[11px] font-semibold uppercase tracking-[0.06em] text-zinc-600 dark:border-white/10 dark:bg-white/[0.02] dark:text-zinc-400">
                <th scope="col" class="px-4 py-3 sm:px-5">{{ copy.colModel }}</th>
                <th scope="col" class="px-4 py-3">{{ copy.colProvider }}</th>
                <th scope="col" class="px-4 py-3 text-right">{{ copy.colOfficial }}</th>
                <th scope="col" class="px-4 py-3 text-right">{{ copy.colYourPrice }}</th>
                <th scope="col" class="px-4 py-3 text-right sm:px-5">{{ copy.colSavings }}</th>
              </tr>
            </thead>
            <tbody v-if="pricingRows.length" class="divide-y divide-zinc-200/70 dark:divide-white/[0.07]">
              <tr
                v-for="row in pricingRows"
                :key="row.key"
                class="transition-colors hover:bg-zinc-50/80 dark:hover:bg-white/[0.025]"
              >
                <td class="whitespace-nowrap px-4 py-3.5 sm:px-5">
                  <RouterLink
                    :to="modelDetailPath(row.name)"
                    class="font-mono text-[13px] font-medium text-zinc-950 transition-colors hover:text-emerald-700 hover:underline hover:underline-offset-4 dark:text-zinc-100 dark:hover:text-emerald-400"
                    @pointerenter="prefetchPath(modelDetailPath(row.name))"
                    @focus="prefetchPath(modelDetailPath(row.name))"
                  >
                    {{ row.name }}
                  </RouterLink>
                </td>
                <td class="whitespace-nowrap px-4 py-3.5 text-zinc-600 dark:text-zinc-400">
                  <span class="inline-flex items-center gap-2 text-[13px]">
                    <PlatformIcon :platform="row.platform as GroupPlatform" size="sm" aria-hidden="true" />
                    <span>{{ platformLabel(row.platform) }}</span>
                  </span>
                </td>
                <td class="whitespace-nowrap px-4 py-3.5 text-right font-mono text-[13px] tabular-nums text-zinc-600 dark:text-zinc-400">
                  <span :class="{ 'line-through': row.savingsPercent > 0 }">
                    {{ row.officialText }}
                  </span>
                </td>
                <td class="whitespace-nowrap px-4 py-3.5 text-right font-mono text-[13px] tabular-nums">
                  <span class="font-semibold text-zinc-950 dark:text-zinc-50">{{ row.yourText }}</span>
                  <span class="ml-1 text-[11px] text-zinc-600 dark:text-zinc-400">{{ copy.perMillion }}</span>
                </td>
                <td class="whitespace-nowrap px-4 py-3.5 text-right sm:px-5">
                  <span
                    v-if="row.savingsPercent > 0"
                    class="inline-flex items-center rounded-full border border-emerald-500/25 bg-emerald-500/10 px-2.5 py-0.5 font-mono text-[11px] font-semibold tabular-nums text-emerald-700 dark:border-emerald-400/25 dark:bg-emerald-400/10 dark:text-emerald-400"
                  >
                    {{ copy.saveTemplate.replace('{percent}', String(row.savingsPercent)) }}
                  </span>
                  <span
                    v-else
                    class="inline-flex items-center rounded-full border border-zinc-200 bg-zinc-100 px-2.5 py-0.5 font-mono text-[11px] font-medium tabular-nums text-zinc-600 dark:border-white/10 dark:bg-white/[0.04] dark:text-zinc-300"
                  >
                    {{ copy.standardRate }}
                  </span>
                </td>
              </tr>
            </tbody>
            <tbody
              v-else
              data-testid="home-pricing-skeleton"
              aria-hidden="true"
              class="divide-y divide-zinc-200/70 dark:divide-white/[0.07]"
            >
              <tr v-for="idx in 4" :key="idx" class="h-[49px]">
                <td class="px-4 py-3.5 sm:px-5"><span class="inline-block h-4 w-36 rounded bg-zinc-100 dark:bg-white/[0.06]" /></td>
                <td class="px-4 py-3.5"><span class="inline-block h-4 w-24 rounded bg-zinc-100 dark:bg-white/[0.06]" /></td>
                <td class="px-4 py-3.5 text-right"><span class="inline-block h-4 w-24 rounded bg-zinc-100 dark:bg-white/[0.06]" /></td>
                <td class="px-4 py-3.5 text-right"><span class="inline-block h-4 w-32 rounded bg-zinc-100 dark:bg-white/[0.06]" /></td>
                <td class="px-4 py-3.5 text-right sm:px-5"><span class="inline-block h-5 w-16 rounded-full bg-zinc-100 dark:bg-white/[0.06]" /></td>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="flex flex-col justify-between gap-2 border-t border-zinc-200/80 bg-zinc-50/70 px-4 py-3 text-xs text-zinc-600 sm:flex-row sm:items-center sm:px-5 dark:border-white/10 dark:bg-white/[0.02] dark:text-zinc-400">
          <span>{{ copy.pricingFooterNote }}</span>
          <RouterLink
            :to="marketPath"
            class="inline-flex items-center gap-1 font-medium text-zinc-900 hover:underline dark:text-zinc-100"
          >
            <span>{{ copy.exploreAllModels }}</span>
            <ArrowRight :size="13" aria-hidden="true" />
          </RouterLink>
        </div>
      </div>
    </div>
  </section>

  <!-- Linear / Vercel Asymmetric 6-Card Bento Grid -->
  <section
    id="features"
    class="scroll-mt-20 border-t border-zinc-200/80 py-20 sm:py-24 dark:border-white/[0.08]"
    aria-labelledby="bento-features-title"
  >
    <div class="mx-auto max-w-[1280px] px-4 sm:px-6 lg:px-8">
      <div class="mb-12 max-w-2xl">
        <p class="font-mono text-[11px] font-semibold uppercase tracking-[0.14em] text-zinc-600 dark:text-zinc-400">
          {{ copy.bentoEyebrow }}
        </p>
        <h2
          id="bento-features-title"
          class="mt-2 text-2xl font-semibold tracking-[-0.03em] text-zinc-950 sm:text-4xl dark:text-zinc-50"
        >
          {{ copy.bentoTitle }}
        </h2>
        <p class="mt-3 text-[15px] leading-relaxed text-zinc-600 dark:text-zinc-400">
          {{ copy.bentoSubtitle }}
        </p>
      </div>

      <div class="grid grid-cols-1 gap-4 md:grid-cols-6">
        <!-- 01 / UNIFIED API -->
        <RouterLink
          :to="localizedPublicPath('/quickstart', locale)"
          class="bento-card md:col-span-4"
        >
          <div class="flex items-center justify-between gap-2">
            <span class="bento-tag">{{ copy.card1Tag }}</span>
            <CodeXml :size="16" class="text-zinc-400 dark:text-zinc-500" aria-hidden="true" />
          </div>
          <h3 class="bento-title">{{ copy.card1Title }}</h3>
          <p class="bento-desc">{{ copy.card1Desc }}</p>
          <div class="mt-auto flex flex-wrap gap-2 pt-5 font-mono text-[11px]">
            <span class="bento-chip"><b class="text-emerald-700 dark:text-emerald-400">POST</b> /v1/chat/completions</span>
            <span class="bento-chip"><b class="text-emerald-700 dark:text-emerald-400">POST</b> /v1/messages</span>
            <span class="bento-chip"><b class="text-emerald-700 dark:text-emerald-400">POST</b> /v1/responses</span>
            <span class="bento-chip"><b class="text-emerald-700 dark:text-emerald-400">POST</b> /v1beta/models</span>
          </div>
        </RouterLink>

        <!-- 02 / ZERO DATA RETENTION -->
        <RouterLink
          :to="localizedPublicPath('/privacy', locale)"
          class="bento-card md:col-span-2"
        >
          <div class="flex items-center justify-between gap-2">
            <span class="bento-tag">{{ copy.card2Tag }}</span>
            <ShieldCheck :size="16" class="text-emerald-600 dark:text-emerald-400" aria-hidden="true" />
          </div>
          <h3 class="bento-title">{{ copy.card2Title }}</h3>
          <p class="bento-desc">{{ copy.card2Desc }}</p>
          <div class="mt-auto pt-5">
            <span class="inline-flex items-center gap-1.5 rounded-full border border-emerald-500/25 bg-emerald-500/10 px-2.5 py-1 font-mono text-[11px] font-medium text-emerald-700 dark:border-emerald-400/25 dark:bg-emerald-400/10 dark:text-emerald-400">
              <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" aria-hidden="true" />
              {{ copy.card2Badge }}
            </span>
          </div>
        </RouterLink>

        <!-- 03 / SPEND CONTROLS -->
        <RouterLink to="/keys" class="bento-card md:col-span-2">
          <div class="flex items-center justify-between gap-2">
            <span class="bento-tag">{{ copy.card3Tag }}</span>
            <SlidersHorizontal :size="16" class="text-zinc-400 dark:text-zinc-500" aria-hidden="true" />
          </div>
          <h3 class="bento-title">{{ copy.card3Title }}</h3>
          <p class="bento-desc">{{ copy.card3Desc }}</p>
          <div class="mt-auto space-y-2 pt-5">
            <div class="flex items-center justify-between font-mono text-[11px] text-zinc-500 dark:text-zinc-400">
              <span>prod-api</span>
              <span class="tabular-nums text-zinc-900 dark:text-zinc-100">$36 / $50</span>
            </div>
            <div class="h-1.5 w-full overflow-hidden rounded-full bg-zinc-200 dark:bg-white/10">
              <div class="h-full w-[72%] rounded-full bg-zinc-900 dark:bg-zinc-100" />
            </div>
          </div>
        </RouterLink>

        <!-- 04 / TEAM WORKSPACES -->
        <RouterLink to="/keys" class="bento-card md:col-span-4">
          <div class="flex items-center justify-between gap-2">
            <span class="bento-tag">{{ copy.card4Tag }}</span>
            <KeyRound :size="16" class="text-zinc-400 dark:text-zinc-500" aria-hidden="true" />
          </div>
          <h3 class="bento-title">{{ copy.card4Title }}</h3>
          <p class="bento-desc">{{ copy.card4Desc }}</p>
          <div class="mt-auto grid grid-cols-1 gap-2 pt-5 sm:grid-cols-3">
            <div class="bento-mini-row">
              <span class="font-medium text-zinc-900 dark:text-zinc-100">production</span>
              <code class="text-zinc-600 dark:text-zinc-400">sk-•••a2f1</code>
            </div>
            <div class="bento-mini-row">
              <span class="font-medium text-zinc-900 dark:text-zinc-100">staging</span>
              <code class="text-zinc-600 dark:text-zinc-400">sk-•••c181</code>
            </div>
            <div class="bento-mini-row">
              <span class="font-medium text-zinc-900 dark:text-zinc-100">ci-evals</span>
              <code class="text-zinc-600 dark:text-zinc-400">sk-•••9e13</code>
            </div>
          </div>
        </RouterLink>

        <!-- 05 / LIVE TELEMETRY -->
        <RouterLink
          :to="showMonitor ? '/monitor' : localizedPublicPath('/status', locale)"
          class="bento-card md:col-span-3"
        >
          <div class="flex items-center justify-between gap-2">
            <span class="bento-tag">{{ copy.card5Tag }}</span>
            <Activity :size="16" class="text-zinc-400 dark:text-zinc-500" aria-hidden="true" />
          </div>
          <h3 class="bento-title">{{ copy.card5Title }}</h3>
          <p class="bento-desc">{{ copy.card5Desc }}</p>
          <div class="mt-auto flex flex-wrap items-center gap-2 pt-5 font-mono text-[11px]">
            <span class="bento-chip text-emerald-700 dark:text-emerald-400">200 OK</span>
            <span class="bento-chip">{{ copy.card5Badge }}</span>
          </div>
        </RouterLink>

        <!-- 06 / INSTANT RECEIPTS -->
        <RouterLink to="/usage" class="bento-card md:col-span-3">
          <div class="flex items-center justify-between gap-2">
            <span class="bento-tag">{{ copy.card6Tag }}</span>
            <Receipt :size="16" class="text-zinc-400 dark:text-zinc-500" aria-hidden="true" />
          </div>
          <h3 class="bento-title">{{ copy.card6Title }}</h3>
          <p class="bento-desc">{{ copy.card6Desc }}</p>
          <div class="mt-auto flex flex-wrap items-center justify-between gap-2 pt-5 font-mono text-[11px] text-zinc-600 dark:text-zinc-400">
            <span class="bento-chip">{{ copy.card6Badge }}</span>
            <span class="inline-flex items-center gap-1 font-sans text-xs font-medium text-zinc-900 dark:text-zinc-100">
              {{ copy.learnMore }}
              <ArrowRight :size="13" aria-hidden="true" />
            </span>
          </div>
        </RouterLink>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  Activity,
  ArrowRight,
  CodeXml,
  KeyRound,
  Receipt,
  ShieldCheck,
  SlidersHorizontal,
} from '@lucide/vue'
import type { ModelPlazaGroup } from '@/api/modelPlaza'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import {
  catalogPrices,
  computeSavingsPercent,
  formatCatalogPrice,
  modelRate,
} from '@/components/modelPlaza/catalogPricing'
import { BILLING_MODE_TOKEN } from '@/constants/channel'
import { localizedPublicPath } from '@/i18n/localeConfig'
import { prefetchPath } from '@/composables/useRoutePrefetch'
import type { GroupPlatform } from '@/types'
import { platformLabel } from '@/utils/platformColors'
import { getGatewayFeatureCopy } from './gatewayFeatureCopy'

const props = withDefaults(defineProps<{
  siteName: string
  providers: { name: string; count: number }[]
  groups: ModelPlazaGroup[]
  showModelPlaza: boolean
  showMonitor: boolean
  pricingLoading?: boolean
}>(), {
  pricingLoading: false,
})

const { locale } = useI18n()
const copy = computed(() => getGatewayFeatureCopy(locale.value))
const marketPath = computed(() => localizedPublicPath('/model-plaza', locale.value))

function modelPath(search: string) {
  return localizedPublicPath(`/model-plaza?${new URLSearchParams({ search })}`, locale.value)
}

interface EcosystemProviderItem {
  key: string
  label: string
  searchQuery: string
  iconPlatform?: GroupPlatform
  count: number
}

const FRONTIER_FAMILIES: Omit<EcosystemProviderItem, 'count'>[] = [
  { key: 'anthropic', label: 'Claude', searchQuery: 'Claude', iconPlatform: 'anthropic' },
  { key: 'openai', label: 'GPT', searchQuery: 'GPT', iconPlatform: 'openai' },
  { key: 'gemini', label: 'Gemini', searchQuery: 'Gemini', iconPlatform: 'gemini' },
  { key: 'deepseek', label: 'DeepSeek', searchQuery: 'DeepSeek', iconPlatform: 'deepseek' },
  { key: 'qwen', label: 'Qwen', searchQuery: 'Qwen' },
  { key: 'zhipu', label: 'GLM', searchQuery: 'GLM', iconPlatform: 'zhipu' },
  { key: 'kimi', label: 'Kimi', searchQuery: 'Kimi', iconPlatform: 'kimi' },
  { key: 'minimax', label: 'MiniMax', searchQuery: 'MiniMax', iconPlatform: 'minimax' },
]

const ecosystemProviders = computed<EcosystemProviderItem[]>(() => {
  const countsByKey = new Map<string, number>()
  for (const p of props.providers) {
    countsByKey.set(p.name.toLowerCase(), (countsByKey.get(p.name.toLowerCase()) ?? 0) + p.count)
  }
  const qwenLiveModels = new Set<string>()
  for (const g of props.groups) {
    for (const m of g.models) {
      if (/qwen/i.test(m.name)) qwenLiveModels.add(m.name.toLowerCase())
    }
  }
  if (qwenLiveModels.size > 0 && !countsByKey.has('qwen')) {
    countsByKey.set('qwen', qwenLiveModels.size)
  }

  return FRONTIER_FAMILIES.map(family => ({
    ...family,
    count: countsByKey.get(family.key) ?? 0,
  }))
})

function modelDetailPath(modelName: string) {
  return localizedPublicPath(`/models/${encodeURIComponent(modelName)}`, locale.value)
}

interface PricingRow {
  key: string
  name: string
  platform: string
  rate: number
  officialText: string
  yourText: string
  savingsPercent: number
  priority: number
}

const FLAGSHIP_ORDER = [
  /claude-(?:opus|sonnet)-4/i,
  /gpt-5/i,
  /gemini-2\.5-pro/i,
  /deepseek/i,
  /qwen/i,
  /glm/i,
  /kimi/i,
  /minimax/i,
  /claude-haiku-4|claude-3\.5-sonnet/i,
  /gpt-4\.1|gpt-4o|o3|o4/i,
]

function flagshipPriority(name: string): number {
  const index = FLAGSHIP_ORDER.findIndex(pattern => pattern.test(name))
  return index === -1 ? FLAGSHIP_ORDER.length : index
}

const pricingRows = computed<PricingRow[]>(() => {
  const bestByModel = new Map<string, PricingRow>()

  for (const group of props.groups) {
    for (const model of group.models) {
      const price = catalogPrices(model, group)
      if (price.mode !== BILLING_MODE_TOKEN) continue
      if (price.base.input == null || price.base.output == null || price.input == null || price.output == null) continue

      const rate = modelRate(model, group)
      if (!Number.isFinite(rate) || rate <= 0) continue

      const key = `${model.platform}:${model.name}`
      const existing = bestByModel.get(key)
      if (existing && existing.rate <= rate) continue

      const savingsPercent = computeSavingsPercent(price.base.input, price.input)
        ?? computeSavingsPercent(price.base.output, price.output)
        ?? 0

      bestByModel.set(key, {
        key,
        name: model.name,
        platform: model.platform,
        rate,
        officialText: `${formatCatalogPrice(price.base.input, 1_000_000)} / ${formatCatalogPrice(price.base.output, 1_000_000)}`,
        yourText: `${formatCatalogPrice(price.input, 1_000_000)} / ${formatCatalogPrice(price.output, 1_000_000)}`,
        savingsPercent,
        priority: flagshipPriority(model.name),
      })
    }
  }

  return [...bestByModel.values()]
    .sort((a, b) => a.priority - b.priority || b.savingsPercent - a.savingsPercent || a.name.localeCompare(b.name))
    .slice(0, 8)
})
</script>

<style scoped>
.bento-card {
  display: flex;
  flex-direction: column;
  min-width: 0;
  border-radius: 1rem;
  border: 1px solid rgb(228 228 231 / 90%);
  background-color: #ffffff;
  padding: 1.5rem;
  transition: border-color 0.18s ease, background-color 0.18s ease, box-shadow 0.18s ease;
}

.bento-card:hover {
  border-color: #a1a1aa;
  box-shadow: 0 8px 30px -16px rgb(9 9 11 / 12%);
}

html.dark .bento-card {
  border-color: rgb(255 255 255 / 9%);
  background-color: #111114;
}

html.dark .bento-card:hover {
  border-color: rgb(255 255 255 / 20%);
  background-color: #151519;
  box-shadow: 0 12px 36px -18px rgb(0 0 0 / 60%);
}

.bento-tag {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  color: #52525b;
}

html.dark .bento-tag {
  color: #a1a1aa;
}

.bento-title {
  margin-top: 0.875rem;
  font-size: 1.0625rem;
  font-weight: 600;
  letter-spacing: -0.02em;
  line-height: 1.3;
  color: #09090b;
}

html.dark .bento-title {
  color: #fafafa;
}

.bento-desc {
  margin-top: 0.5rem;
  font-size: 0.875rem;
  line-height: 1.6;
  color: #52525b;
}

html.dark .bento-desc {
  color: #a1a1aa;
}

.bento-chip {
  display: inline-flex;
  align-items: center;
  gap: 0.375rem;
  border-radius: 0.375rem;
  border: 1px solid #e4e4e7;
  background-color: #fafafa;
  padding: 0.25rem 0.5rem;
  color: #3f3f46;
}

html.dark .bento-chip {
  border-color: rgb(255 255 255 / 10%);
  background-color: rgb(255 255 255 / 3%);
  color: #d4d4d8;
}

.bento-mini-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  border-radius: 0.5rem;
  border: 1px solid #e4e4e7;
  background-color: #fafafa;
  padding: 0.5rem 0.75rem;
  font-size: 12px;
}

html.dark .bento-mini-row {
  border-color: rgb(255 255 255 / 9%);
  background-color: rgb(255 255 255 / 3%);
}
</style>
