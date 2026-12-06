<template>
  <section
    id="api-example"
    class="mx-auto w-full max-w-[1040px] scroll-mt-24 text-left"
    :aria-label="copy.title"
  >
    <div
      class="overflow-hidden rounded-2xl border border-zinc-800/90 bg-[#0c0c0f] text-zinc-100 shadow-[0_24px_80px_-24px_rgba(0,0,0,0.45)] ring-1 ring-white/[0.06]"
    >
      <!-- macOS Window Chrome & Interactive Tabs -->
      <div class="flex flex-wrap items-center justify-between gap-3 border-b border-white/10 bg-[#121216] px-4 py-2.5">
        <div class="flex min-w-0 items-center gap-3.5">
          <span class="flex shrink-0 items-center gap-1.5" aria-hidden="true">
            <span class="h-2.5 w-2.5 rounded-full bg-[#ff5f56]/90" />
            <span class="h-2.5 w-2.5 rounded-full bg-[#ffbd2e]/90" />
            <span class="h-2.5 w-2.5 rounded-full bg-[#27c93f]/90" />
          </span>

          <div class="h-4 w-px bg-white/10" aria-hidden="true" />

          <div
            role="tablist"
            :aria-label="copy.title"
            class="flex items-center gap-1 overflow-x-auto"
          >
            <button
              v-for="tab in tabs"
              :key="tab.id"
              type="button"
              role="tab"
              :aria-selected="activeTab === tab.id"
              class="shrink-0 rounded-md px-2.5 py-1 text-xs font-medium transition-colors focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white"
              :class="
                activeTab === tab.id
                  ? 'bg-white/10 text-white'
                  : 'text-zinc-400 hover:bg-white/[0.05] hover:text-zinc-200'
              "
              @click="activeTab = tab.id"
            >
              {{ tab.label }}
            </button>
          </div>
        </div>

        <div class="flex shrink-0 items-center gap-2">
          <span class="hidden font-mono text-[11px] text-zinc-500 sm:inline">
            {{ currentTab.filename }}
          </span>
          <button
            type="button"
            class="inline-flex h-7 items-center gap-1.5 rounded-md border border-white/10 bg-white/[0.04] px-2.5 text-[11px] font-medium text-zinc-300 transition-colors hover:border-white/20 hover:bg-white/10 hover:text-white focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white"
            :aria-label="copy.copySnippet"
            @click="copyToClipboard(currentTab.code)"
          >
            <Check v-if="copied" :size="12" class="text-emerald-400" aria-hidden="true" />
            <Copy v-else :size="12" aria-hidden="true" />
            <span>{{ copied ? copy.copied : copy.copySnippet }}</span>
          </button>
        </div>
      </div>

      <!-- Syntax-Colored Code Area -->
      <div class="overflow-x-auto bg-[#0c0c0f] px-4 py-5 sm:px-6 sm:py-6">
        <pre
          class="m-0 font-mono text-[12.5px] leading-[1.75] text-zinc-200 sm:text-[13px]"
          tabindex="0"
        ><code><span
          v-for="(line, index) in currentLines"
          :key="`${activeTab}-${index}`"
          class="flex min-w-max gap-5"
        ><span class="w-5 shrink-0 select-none text-right text-zinc-600" aria-hidden="true">{{ index + 1 }}</span><span :class="lineClass(line)">{{ line || ' ' }}</span></span></code></pre>
      </div>

      <!-- Live Gateway Metrics Footer Strip -->
      <div class="flex flex-col justify-between gap-4 border-t border-white/10 bg-white/[0.02] px-4 py-3.5 sm:flex-row sm:items-center sm:px-6">
        <dl
          v-if="stats && stats.length"
          class="grid grid-cols-2 gap-x-6 gap-y-2 sm:flex sm:flex-wrap sm:items-center sm:gap-x-7"
        >
          <div
            v-for="stat in stats"
            :key="stat.label"
            class="flex items-baseline gap-2"
          >
            <dd class="font-mono text-sm font-semibold tabular-nums text-white">
              {{ stat.value.toLocaleString(locale) }}
            </dd>
            <dt class="text-[11px] font-medium text-zinc-400">
              {{ stat.label }}
            </dt>
          </div>
        </dl>

        <div v-else class="flex flex-wrap items-center gap-2 font-mono text-[11px] text-zinc-400">
          <span class="inline-flex items-center gap-1.5 text-emerald-400">
            <span class="h-1.5 w-1.5 rounded-full bg-emerald-400" aria-hidden="true" />
            {{ copy.liveCatalog }}
          </span>
          <span class="text-zinc-600" aria-hidden="true">·</span>
          <span>{{ copy.protocolsReady }}</span>
        </div>

        <div class="flex shrink-0 flex-wrap items-center gap-3 text-xs font-medium">
          <RouterLink
            v-if="showModelPlaza"
            :to="localizedPublicPath('/model-plaza', locale)"
            class="inline-flex items-center gap-1 text-zinc-300 transition-colors hover:text-white"
          >
            <span>{{ copy.exploreCatalog }}</span>
            <ArrowRight :size="13" aria-hidden="true" />
          </RouterLink>
          <RouterLink
            to="/playground"
            class="inline-flex items-center gap-1 rounded-md border border-white/10 bg-white/[0.04] px-2.5 py-1 text-zinc-200 transition-colors hover:border-white/20 hover:bg-white/10 hover:text-white"
          >
            <Terminal :size="12" aria-hidden="true" />
            <span>{{ copy.openPlayground }}</span>
          </RouterLink>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { RouterLink, type RouteLocationRaw } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ArrowRight, Check, Copy, Terminal } from '@lucide/vue'
import { useClipboard } from '@/composables/useClipboard'
import { isLocaleCode, localizedPublicPath } from '@/i18n/localeConfig'
import { gatewayDemoCopy } from './gatewayDemoCopy'

interface StatItem {
  label: string
  value: number
}

const props = withDefaults(defineProps<{
  startPath: RouteLocationRaw
  siteName?: string
  siteLogo?: string
  gatewayRoot?: string
  featuredModel?: string
  showModelPlaza?: boolean
  stats?: readonly StatItem[]
}>(), {
  siteName: 'Sub2API',
  siteLogo: '',
  gatewayRoot: '',
  featuredModel: '',
  showModelPlaza: true,
  stats: () => [],
})

const { locale } = useI18n()
const { copied, copyToClipboard } = useClipboard()
const copy = computed(() => gatewayDemoCopy[isLocaleCode(locale.value) ? locale.value : 'en'])

const resolvedRoot = computed(() => {
  const raw = props.gatewayRoot?.trim() || (typeof window !== 'undefined' ? window.location.origin : 'https://api.example.com')
  return raw.replace(/\/+$/, '').replace(/\/v1$/, '')
})

const sampleModel = computed(() => props.featuredModel?.trim() || 'claude-sonnet-4-6')

type TabId = 'claude-code' | 'curl' | 'python' | 'typescript'
const activeTab = ref<TabId>('claude-code')

const tabs = computed(() => [
  {
    id: 'claude-code' as const,
    label: 'Claude Code',
    filename: 'claude-code.sh',
    code: [
      `# Point Claude Code to ${props.siteName} with Zero Data Retention`,
      `export ANTHROPIC_BASE_URL="${resolvedRoot.value}"`,
      `export ANTHROPIC_AUTH_TOKEN="sk-your-api-key"`,
      '',
      `# Launch Claude Code with automatic model routing & lower token rates`,
      `claude --model ${sampleModel.value}`,
    ].join('\n'),
  },
  {
    id: 'curl' as const,
    label: 'cURL',
    filename: 'request.sh',
    code: [
      `curl ${resolvedRoot.value}/v1/chat/completions \\`,
      `  -H "Authorization: Bearer sk-your-api-key" \\`,
      `  -H "Content-Type: application/json" \\`,
      `  -d '{`,
      `    "model": "${sampleModel.value}",`,
      `    "messages": [`,
      `      { "role": "user", "content": "Hello from ${props.siteName}" }`,
      `    ]`,
      `  }'`,
    ].join('\n'),
  },
  {
    id: 'python' as const,
    label: 'Python',
    filename: 'app.py',
    code: [
      `from openai import OpenAI`,
      '',
      `client = OpenAI(`,
      `    base_url="${resolvedRoot.value}/v1",`,
      `    api_key="sk-your-api-key",`,
      `)`,
      '',
      `response = client.chat.completions.create(`,
      `    model="${sampleModel.value}",`,
      `    messages=[{"role": "user", "content": "Hello from ${props.siteName}"}],`,
      `)`,
      `print(response.choices[0].message.content)`,
    ].join('\n'),
  },
  {
    id: 'typescript' as const,
    label: 'TypeScript',
    filename: 'app.ts',
    code: [
      `import OpenAI from "openai";`,
      '',
      `const client = new OpenAI({`,
      `  baseURL: "${resolvedRoot.value}/v1",`,
      `  apiKey: process.env.SUB2API_API_KEY,`,
      `});`,
      '',
      `const response = await client.chat.completions.create({`,
      `  model: "${sampleModel.value}",`,
      `  messages: [{ role: "user", content: "Hello from ${props.siteName}" }],`,
      `});`,
      `console.log(response.choices[0]?.message.content);`,
    ].join('\n'),
  },
])

const currentTab = computed(() => tabs.value.find(tab => tab.id === activeTab.value) ?? tabs.value[0])
const currentLines = computed(() => currentTab.value.code.split('\n'))

function lineClass(line: string): string {
  const trimmed = line.trimStart()
  if (trimmed.startsWith('#')) return 'text-zinc-500'
  if (/^(export|import|from|const|curl|claude)\b/.test(trimmed)) return 'text-sky-300'
  if (trimmed.includes('http://') || trimmed.includes('https://')) return 'text-emerald-300'
  if (trimmed.includes('"') || trimmed.includes("'")) return 'text-amber-200/90'
  return 'text-zinc-200'
}
</script>
