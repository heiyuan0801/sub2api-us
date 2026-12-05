<template>
  <AppLayout>
    <div class="mx-auto max-w-6xl space-y-5" data-testid="playground-view">
      <!-- Header -->
      <div class="card p-5 sm:p-6">
        <div class="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
          <div class="min-w-0 space-y-1.5">
            <span class="inline-flex items-center rounded-full bg-primary/10 px-2.5 py-0.5 text-xs font-semibold text-primary">
              {{ copy.eyebrow }}
            </span>
            <h1 class="text-xl font-semibold tracking-tight text-foreground sm:text-2xl">
              {{ copy.title }}
            </h1>
            <p class="text-sm text-muted-foreground">
              {{ copy.subtitle }}
            </p>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <button
              type="button"
              data-testid="playground-copy-curl"
              class="btn btn-secondary inline-flex items-center gap-1.5 text-xs"
              @click="copyAsCurl"
            >
              <Check v-if="copiedAction === 'curl'" :size="14" aria-hidden="true" />
              <Copy v-else :size="14" aria-hidden="true" />
              <span>{{ copiedAction === 'curl' ? copy.copiedCurl : copy.copyCurl }}</span>
            </button>
            <button
              type="button"
              data-testid="playground-copy-claude-env"
              class="btn btn-secondary inline-flex items-center gap-1.5 text-xs"
              @click="copyClaudeEnv"
            >
              <Check v-if="copiedAction === 'claude'" :size="14" aria-hidden="true" />
              <Terminal v-else :size="14" aria-hidden="true" />
              <span>{{ copiedAction === 'claude' ? copy.copiedClaudeEnv : copy.copyClaudeEnv }}</span>
            </button>
          </div>
        </div>
      </div>

      <!-- Empty State when User has No Active API Keys -->
      <div
        v-if="!loadingInit && activeKeys.length === 0"
        data-testid="playground-no-keys"
        class="card flex flex-col items-start justify-between gap-4 border-amber-500/30 bg-amber-50/60 p-5 sm:flex-row sm:items-center dark:border-amber-500/25 dark:bg-amber-500/10"
      >
        <div class="space-y-1">
          <p class="text-sm font-semibold text-amber-950 dark:text-amber-100">
            {{ copy.noKeysTitle }}
          </p>
          <p class="text-xs leading-5 text-amber-800 dark:text-amber-200">
            {{ copy.noKeysDescription }}
          </p>
        </div>
        <RouterLink
          to="/keys"
          data-testid="playground-go-keys"
          class="btn btn-primary inline-flex shrink-0 items-center gap-1.5 text-xs"
        >
          <KeyRound :size="14" aria-hidden="true" />
          <span>{{ copy.goToKeys }}</span>
        </RouterLink>
      </div>

      <!-- Free Trial Credit Discovery Banner (when balance <= 0 and claimable trial credit remains) -->
      <div
        v-if="showTrialCreditBanner"
        data-testid="playground-trial-credit-banner"
        class="card flex flex-col items-start justify-between gap-4 border-emerald-500/30 bg-emerald-50/70 p-4 sm:flex-row sm:items-center dark:border-emerald-500/25 dark:bg-emerald-500/10"
      >
        <div class="space-y-1">
          <p class="text-sm font-semibold text-emerald-950 dark:text-emerald-100">
            {{ trialBannerHeadline }}
          </p>
          <p class="text-xs leading-5 text-emerald-800 dark:text-emerald-200">
            {{ copy.trialBannerSubtitle }}
          </p>
        </div>
        <div class="flex shrink-0 flex-wrap items-center gap-2">
          <RouterLink
            to="/profile"
            data-testid="playground-trial-profile-link"
            class="btn btn-primary px-3 py-1.5 text-xs"
          >
            {{ copy.trialLinkProfileCta }}
          </RouterLink>
          <RouterLink
            to="/purchase"
            data-testid="playground-trial-purchase-link"
            class="btn btn-secondary px-3 py-1.5 text-xs"
          >
            {{ copy.trialTopUpCta }}
          </RouterLink>
        </div>
      </div>

      <!-- Main Workspace -->
      <div class="grid gap-5 lg:grid-cols-12">
        <!-- Left Config & Prompt Panel -->
        <div class="space-y-5 lg:col-span-5">
          <div class="card space-y-4 p-5">
            <!-- API Key Selector -->
            <div class="space-y-1.5">
              <label for="pg-api-key" class="input-label">{{ copy.apiKeyLabel }}</label>
              <select
                id="pg-api-key"
                v-model="selectedKeyId"
                data-testid="playground-key-select"
                class="input"
                :disabled="activeKeys.length === 0 || streaming"
              >
                <option value="" disabled>{{ copy.apiKeyPlaceholder }}</option>
                <option v-for="item in activeKeys" :key="item.id" :value="item.id">
                  {{ item.name }} ({{ maskApiKey(item.key) }}{{ item.group ? ` · ${item.group.name}` : '' }})
                </option>
              </select>
            </div>

            <!-- Model Selector -->
            <div class="space-y-1.5">
              <div class="flex items-center justify-between gap-2">
                <label for="pg-model" class="input-label mb-0">{{ copy.modelLabel }}</label>
                <span
                  v-if="selectedModelSavingsPercent != null"
                  data-testid="playground-model-save-badge"
                  class="inline-flex items-center rounded-full bg-emerald-500/15 px-2 py-0.5 text-[11px] font-semibold text-emerald-700 dark:text-emerald-300"
                >
                  {{ formatTemplatePercent(copy.saveBadgeTemplate, selectedModelSavingsPercent) }}
                </span>
              </div>
              <select
                v-if="availableModels.length > 0"
                id="pg-model"
                v-model="selectedModelKey"
                data-testid="playground-model-select"
                class="input"
                :disabled="streaming"
              >
                <option v-for="item in availableModels" :key="item.key" :value="item.key">
                  {{ item.optionLabel }}
                </option>
              </select>
              <input
                v-model="customModelInput"
                type="text"
                data-testid="playground-custom-model"
                class="input font-mono text-xs"
                :disabled="streaming"
                :placeholder="copy.customModelPlaceholder"
              />
              <div
                v-if="selectedModelOffer && selectedModelOffer.priceLine"
                data-testid="playground-model-pricing"
                class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-border bg-muted/40 px-3 py-2 text-xs"
              >
                <span class="font-mono text-muted-foreground">{{ selectedModelOffer.priceLine }}</span>
                <span class="font-semibold tabular-nums text-foreground">{{ selectedModelOffer.rate }}x</span>
              </div>
            </div>

            <!-- Protocol Toggle -->
            <div class="space-y-1.5">
              <span class="input-label">{{ copy.protocolLabel }}</span>
              <div class="grid grid-cols-2 gap-1.5 rounded-lg bg-muted p-1" role="radiogroup">
                <button
                  type="button"
                  role="radio"
                  data-testid="playground-protocol-openai"
                  :aria-checked="protocol === 'openai'"
                  :disabled="streaming"
                  class="rounded-md px-2.5 py-1.5 text-xs font-medium transition-colors"
                  :class="protocol === 'openai' ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground hover:text-foreground'"
                  @click="protocol = 'openai'"
                >
                  {{ copy.protocolOpenAI }}
                </button>
                <button
                  type="button"
                  role="radio"
                  data-testid="playground-protocol-anthropic"
                  :aria-checked="protocol === 'anthropic'"
                  :disabled="streaming"
                  class="rounded-md px-2.5 py-1.5 text-xs font-medium transition-colors"
                  :class="protocol === 'anthropic' ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground hover:text-foreground'"
                  @click="protocol = 'anthropic'"
                >
                  {{ copy.protocolAnthropic }}
                </button>
              </div>
            </div>

            <!-- System Prompt & Params -->
            <div class="space-y-3 border-t border-border pt-3">
              <div>
                <label for="pg-system" class="input-label">{{ copy.systemPromptLabel }}</label>
                <textarea
                  id="pg-system"
                  v-model="systemPrompt"
                  rows="2"
                  data-testid="playground-system-prompt"
                  class="input text-xs"
                  :disabled="streaming"
                  :placeholder="copy.systemPromptPlaceholder"
                />
              </div>

              <div class="grid grid-cols-2 gap-3">
                <div>
                  <label for="pg-temp" class="input-label">
                    {{ copy.temperatureLabel }} ({{ temperature.toFixed(1) }})
                  </label>
                  <input
                    id="pg-temp"
                    v-model.number="temperature"
                    type="range"
                    min="0"
                    max="2"
                    step="0.1"
                    data-testid="playground-temperature"
                    class="w-full accent-primary"
                    :disabled="streaming"
                  />
                </div>
                <div>
                  <label for="pg-max-tokens" class="input-label">{{ copy.maxTokensLabel }}</label>
                  <input
                    id="pg-max-tokens"
                    v-model.number="maxTokens"
                    type="number"
                    min="16"
                    max="16384"
                    step="64"
                    data-testid="playground-max-tokens"
                    class="input text-xs tabular-nums"
                    :disabled="streaming"
                  />
                </div>
              </div>
            </div>
          </div>

          <!-- User Prompt Box -->
          <div class="card space-y-3 p-5">
            <label for="pg-prompt" class="input-label">{{ copy.userPromptLabel }}</label>
            <textarea
              id="pg-prompt"
              v-model="userPrompt"
              rows="5"
              data-testid="playground-user-prompt"
              class="input text-sm"
              :disabled="streaming"
              :placeholder="copy.userPromptPlaceholder"
              @keydown.meta.enter.prevent="handleSend"
              @keydown.ctrl.enter.prevent="handleSend"
            />

            <p v-if="errorMessage" role="alert" data-testid="playground-error" class="text-xs text-red-600 dark:text-red-400">
              {{ errorMessage }}
            </p>

            <div class="flex flex-wrap items-center gap-2">
              <button
                v-if="!streaming"
                type="button"
                data-testid="playground-send-btn"
                class="btn btn-primary inline-flex flex-1 items-center justify-center gap-1.5 text-sm"
                :disabled="activeKeys.length === 0"
                @click="handleSend"
              >
                <Play :size="15" aria-hidden="true" />
                <span>{{ copy.sendButton }}</span>
              </button>
              <button
                v-else
                type="button"
                data-testid="playground-stop-btn"
                class="btn btn-danger inline-flex flex-1 items-center justify-center gap-1.5 text-sm"
                @click="handleStop"
              >
                <Square :size="14" aria-hidden="true" />
                <span>{{ copy.stopButton }}</span>
              </button>
              <button
                type="button"
                data-testid="playground-clear-btn"
                class="btn btn-secondary text-sm"
                :disabled="streaming && !responseText"
                @click="clearOutput"
              >
                {{ copy.clearButton }}
              </button>
            </div>
          </div>
        </div>

        <!-- Right Telemetry & Streaming Viewer -->
        <div class="flex flex-col gap-5 lg:col-span-7">
          <!-- Live Telemetry Strip -->
          <div
            data-testid="playground-telemetry"
            class="grid grid-cols-2 gap-3 sm:grid-cols-3"
          >
            <div class="card p-3.5">
              <p class="text-[11px] font-medium text-muted-foreground">{{ copy.telemetry.ttft }}</p>
              <p data-testid="telemetry-ttft" class="mt-1 text-lg font-semibold tabular-nums text-foreground">
                {{ telemetry.ttftMs != null ? `${Math.round(telemetry.ttftMs)} ms` : '—' }}
              </p>
            </div>
            <div class="card p-3.5">
              <p class="text-[11px] font-medium text-muted-foreground">{{ copy.telemetry.tps }}</p>
              <p data-testid="telemetry-tps" class="mt-1 text-lg font-semibold tabular-nums text-foreground">
                {{ telemetry.tps != null ? `${telemetry.tps.toFixed(1)} tok/s` : '—' }}
              </p>
            </div>
            <div class="card p-3.5">
              <p class="text-[11px] font-medium text-muted-foreground">{{ copy.telemetry.tokens }}</p>
              <p data-testid="telemetry-tokens" class="mt-1 text-lg font-semibold tabular-nums text-foreground">
                {{ hasTelemetryTokens ? `${telemetry.inputTokens} / ${telemetry.outputTokens}` : '—' }}
              </p>
            </div>
            <div class="card p-3.5">
              <p class="text-[11px] font-medium text-muted-foreground">{{ copy.telemetry.actualCost }}</p>
              <p data-testid="telemetry-actual-cost" class="mt-1 text-lg font-semibold tabular-nums text-foreground">
                {{ estimatedCosts ? `$${estimatedCosts.actual.toFixed(6)}` : '—' }}
              </p>
            </div>
            <div class="card p-3.5">
              <p class="text-[11px] font-medium text-muted-foreground">{{ copy.telemetry.officialCost }}</p>
              <p
                data-testid="telemetry-official-cost"
                class="mt-1 text-lg font-semibold tabular-nums text-muted-foreground"
                :class="{ 'line-through': estimatedCosts && estimatedCosts.saved > 0 }"
              >
                {{ estimatedCosts ? `$${estimatedCosts.official.toFixed(6)}` : '—' }}
              </p>
            </div>
            <div class="card border-emerald-500/25 bg-emerald-50/40 p-3.5 dark:border-emerald-500/20 dark:bg-emerald-500/10">
              <p class="text-[11px] font-medium text-emerald-700 dark:text-emerald-300">{{ copy.telemetry.saved }}</p>
              <div class="mt-1 flex flex-wrap items-baseline gap-1.5">
                <span data-testid="telemetry-saved" class="text-lg font-semibold tabular-nums text-emerald-700 dark:text-emerald-300">
                  {{ estimatedCosts ? `$${estimatedCosts.saved.toFixed(6)}` : '—' }}
                </span>
                <span
                  v-if="estimatedCosts && estimatedCosts.savedPercent > 0"
                  data-testid="telemetry-saved-percent"
                  class="rounded-full bg-emerald-600/15 px-1.5 py-0.5 text-[10px] font-semibold text-emerald-700 dark:text-emerald-300"
                >
                  {{ formatTemplatePercent(copy.saveBadgeTemplate, estimatedCosts.savedPercent) }}
                </span>
              </div>
            </div>
          </div>

          <!-- Streaming Response Viewer -->
          <div class="card flex min-h-[380px] flex-1 flex-col overflow-hidden">
            <div class="flex items-center justify-between border-b border-border px-4 py-3">
              <div class="flex items-center gap-2">
                <span class="text-sm font-semibold text-foreground">{{ copy.responseTitle }}</span>
                <span
                  v-if="status !== 'idle'"
                  data-testid="playground-status-badge"
                  class="rounded-full px-2 py-0.5 text-[11px] font-semibold"
                  :class="statusBadgeClass"
                >
                  {{ statusLabel }}
                </span>
              </div>
              <span v-if="effectiveModelId" class="truncate font-mono text-xs text-muted-foreground">
                {{ effectiveModelId }}
              </span>
            </div>

            <div class="flex-1 overflow-y-auto p-4 sm:p-5">
              <pre
                v-if="responseText"
                data-testid="playground-response-output"
                class="whitespace-pre-wrap break-words font-sans text-sm leading-relaxed text-foreground"
              >{{ responseText }}</pre>
              <p
                v-else
                data-testid="playground-response-empty"
                class="text-sm text-muted-foreground"
              >
                {{ copy.responseEmpty }}
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { getActivePinia } from 'pinia'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Check, Copy, KeyRound, Play, Square, Terminal } from '@lucide/vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import { keysAPI } from '@/api'
import { apiClient } from '@/api/client'
import { getModelPlaza, type ModelPlazaGroup } from '@/api/modelPlaza'
import { buildGatewayUrl } from '@/api/url'
import { useClipboard } from '@/composables/useClipboard'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import type { ApiKey } from '@/types'
import { BILLING_MODE_TOKEN } from '@/constants/channel'
import { catalogPrices, computeSavingsPercent, modelRate } from '@/components/modelPlaza/catalogPricing'
import { maskApiKey } from '@/utils/maskApiKey'
import { sanitizeUrl } from '@/utils/url'
import { normalizeGatewayRoot } from '@/features/overseas/growthCopy'
import { formatTemplatePercent, getWave2Copy } from '@/features/overseas/playgroundCopy'

type PlaygroundProtocol = 'openai' | 'anthropic'
type RunStatus = 'idle' | 'streaming' | 'completed' | 'stopped' | 'error'

interface PlaygroundModelOffer {
  key: string
  name: string
  platform: string
  groupId: number
  groupName: string
  rate: number
  baseInput: number | null
  baseOutput: number | null
  effectiveInput: number | null
  effectiveOutput: number | null
  savingsPercent: number | null
  priceLine: string
  optionLabel: string
}

const i18n = useI18n()
const copy = computed(() => getWave2Copy(i18n.locale).playground)
const appStore = useAppStore()
const authStore = getActivePinia() ? useAuthStore() : null
const { copyToClipboard } = useClipboard()

interface TrialCreditStatus {
  enabled: boolean
  signup_amount: number
  oauth_bind_amount: number
  oauth_providers: string[] | string
  max_per_user: number
  signup_claimed: boolean
  oauth_bind_claimed: boolean
  total_claimed: number
  remaining_claimable: number
}

const loadingInit = ref(true)
const apiKeys = ref<ApiKey[]>([])
const plazaGroups = ref<ModelPlazaGroup[]>([])
const trialCreditStatus = ref<TrialCreditStatus | null>(null)

const selectedKeyId = ref<number | ''>('')
const selectedModelKey = ref('')
const customModelInput = ref('')
const protocol = ref<PlaygroundProtocol>('openai')
const systemPrompt = ref('')
const userPrompt = ref('')
const temperature = ref(0.7)
const maxTokens = ref(1024)

const status = ref<RunStatus>('idle')
const responseText = ref('')
const errorMessage = ref('')
const copiedAction = ref<'curl' | 'claude' | null>(null)
let copiedTimer: ReturnType<typeof setTimeout> | undefined
let activeController: AbortController | null = null

const telemetry = reactive({
  ttftMs: null as number | null,
  tps: null as number | null,
  inputTokens: 0,
  outputTokens: 0,
  hasUsage: false,
})

const streaming = computed(() => status.value === 'streaming')
const activeKeys = computed(() => apiKeys.value.filter(item => item.status === 'active'))
const selectedKey = computed<ApiKey | null>(() =>
  activeKeys.value.find(item => item.id === selectedKeyId.value) ?? null
)

const showTrialCreditBanner = computed(() => {
  const statusData = trialCreditStatus.value
  if (!statusData?.enabled || !(statusData.remaining_claimable > 0)) return false
  const balance = authStore?.user?.balance
  if (typeof balance !== 'number') return false
  return balance <= 0
})

function formatTrialProviders(raw: string[] | string | undefined): string {
  const list = Array.isArray(raw)
    ? raw
    : typeof raw === 'string'
      ? raw.split(',')
      : []
  const names = list
    .map(item => item.trim().toLowerCase())
    .filter(Boolean)
    .map(item => (item === 'google' ? 'Google' : item === 'github' ? 'GitHub' : item))
  const unique = [...new Set(names)]
  if (unique.length === 0) return ''
  if (unique.length === 1) return unique[0]
  return unique.join(' / ')
}

const trialBannerHeadline = computed(() => {
  const statusData = trialCreditStatus.value
  if (!statusData) return ''
  const amount = statusData.remaining_claimable.toFixed(2)
  const providers = formatTrialProviders(statusData.oauth_providers)
  if (!statusData.oauth_bind_claimed && statusData.oauth_bind_amount > 0 && providers) {
    return copy.value.trialBannerTitleTemplate
      .replace('{amount}', amount)
      .replace('{providers}', providers)
  }
  return copy.value.trialBannerGenericTemplate.replace('{amount}', amount)
})

function formatPricePerM(perToken: number | null): string | null {
  if (perToken == null || !Number.isFinite(perToken)) return null
  return `$${(perToken * 1_000_000).toFixed(2)}`
}

const availableModels = computed<PlaygroundModelOffer[]>(() => {
  const key = selectedKey.value
  const allowedGroupIds = new Set<number>()
  if (key?.is_aggregate && key.aggregate_group_ids?.length) {
    for (const gid of key.aggregate_group_ids) allowedGroupIds.add(gid)
  } else if (key?.group_id != null) {
    allowedGroupIds.add(key.group_id)
  }

  const scopedGroups = allowedGroupIds.size > 0
    ? plazaGroups.value.filter(group => allowedGroupIds.has(group.id))
    : plazaGroups.value
  const sourceGroups = scopedGroups.length > 0 ? scopedGroups : plazaGroups.value

  const offers = new Map<string, PlaygroundModelOffer>()
  for (const group of sourceGroups) {
    for (const model of group.models) {
      const mode = model.pricing?.billing_mode || BILLING_MODE_TOKEN
      if (mode !== BILLING_MODE_TOKEN) continue

      const rate = modelRate(model, group)
      const prices = catalogPrices(model, group)
      const savings = computeSavingsPercent(prices.base.input, prices.input)
        ?? computeSavingsPercent(prices.base.output, prices.output)

      const baseIn = formatPricePerM(prices.base.input)
      const baseOut = formatPricePerM(prices.base.output)
      const effIn = formatPricePerM(prices.input)
      const effOut = formatPricePerM(prices.output)

      let priceLine = ''
      if (baseIn && baseOut && effIn && effOut) {
        priceLine = savings != null
          ? `${baseIn}/${baseOut} → ${effIn}/${effOut} per 1M`
          : `${effIn}/${effOut} per 1M`
      }

      const keyId = `${group.id}:${model.platform}:${model.name}`
      const dedupeKey = `${model.platform}:${model.name}`
      const existing = offers.get(dedupeKey)
      if (existing && existing.rate <= rate) continue

      const suffix = priceLine ? ` · ${priceLine}` : ''
      const saveTag = savings != null ? ` (${formatTemplatePercent(copy.value.saveBadgeTemplate, savings)})` : ''
      offers.set(dedupeKey, {
        key: keyId,
        name: model.name,
        platform: model.platform,
        groupId: group.id,
        groupName: group.name,
        rate: Math.round(rate * 100) / 100,
        baseInput: prices.base.input,
        baseOutput: prices.base.output,
        effectiveInput: prices.input,
        effectiveOutput: prices.output,
        savingsPercent: savings,
        priceLine,
        optionLabel: `${model.name}${suffix}${saveTag}`,
      })
    }
  }

  return [...offers.values()].sort((a, b) => a.name.localeCompare(b.name))
})

watch(availableModels, (models) => {
  if (!models.length) {
    selectedModelKey.value = ''
    return
  }
  if (!models.some(item => item.key === selectedModelKey.value)) {
    selectedModelKey.value = models[0].key
  }
}, { immediate: true })

watch(selectedKey, (key) => {
  if (!key) return
  protocol.value = key.group?.platform === 'anthropic' ? 'anthropic' : 'openai'
})

const selectedModelOffer = computed<PlaygroundModelOffer | null>(() =>
  availableModels.value.find(item => item.key === selectedModelKey.value) ?? null
)

const effectiveModelId = computed(() =>
  customModelInput.value.trim() || selectedModelOffer.value?.name || ''
)

const selectedModelSavingsPercent = computed(() =>
  customModelInput.value.trim() ? null : (selectedModelOffer.value?.savingsPercent ?? null)
)

const hasTelemetryTokens = computed(() =>
  telemetry.hasUsage || telemetry.inputTokens > 0 || telemetry.outputTokens > 0
)

const estimatedCosts = computed(() => {
  if (!hasTelemetryTokens.value) return null
  const offer = selectedModelOffer.value
  if (!offer || offer.baseInput == null || offer.baseOutput == null) return null
  const official = telemetry.inputTokens * offer.baseInput + telemetry.outputTokens * offer.baseOutput
  const actual = telemetry.inputTokens * (offer.effectiveInput ?? offer.baseInput)
    + telemetry.outputTokens * (offer.effectiveOutput ?? offer.baseOutput)
  const saved = Math.max(0, official - actual)
  const savedPercent = official > 0 ? Math.round((saved / official) * 1000) / 10 : 0
  return { official, actual, saved, savedPercent }
})

const statusLabel = computed(() => {
  switch (status.value) {
    case 'streaming': return copy.value.streamingBadge
    case 'completed': return copy.value.completedBadge
    case 'stopped': return copy.value.stoppedBadge
    case 'error': return copy.value.errorBadge
    default: return ''
  }
})

const statusBadgeClass = computed(() => {
  switch (status.value) {
    case 'streaming': return 'bg-blue-500/15 text-blue-700 dark:text-blue-300'
    case 'completed': return 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
    case 'stopped': return 'bg-amber-500/15 text-amber-700 dark:text-amber-300'
    case 'error': return 'bg-red-500/15 text-red-700 dark:text-red-300'
    default: return ''
  }
})

const publicGatewayRoot = computed(() => {
  const configured = sanitizeUrl(appStore.cachedPublicSettings?.api_base_url || appStore.apiBaseUrl || '')
  const fallback = typeof window !== 'undefined' ? window.location.origin : 'https://your-gateway.example'
  return normalizeGatewayRoot(configured || fallback)
})

function resetTelemetry() {
  telemetry.ttftMs = null
  telemetry.tps = null
  telemetry.inputTokens = 0
  telemetry.outputTokens = 0
  telemetry.hasUsage = false
}

function clearOutput() {
  handleStop()
  responseText.value = ''
  errorMessage.value = ''
  status.value = 'idle'
  resetTelemetry()
}

function handleStop() {
  if (activeController) {
    activeController.abort()
    activeController = null
    if (status.value === 'streaming') {
      status.value = 'stopped'
    }
  }
}

function estimateTokens(text: string): number {
  const trimmed = text.trim()
  if (!trimmed) return 0
  return Math.max(1, Math.ceil(trimmed.length / 4))
}

function processSsePayload(
  dataStr: string,
  currentProtocol: PlaygroundProtocol,
  requestStartMs: number,
  state: { firstTokenMs: number | null; gotServerUsage: boolean },
) {
  if (!dataStr || dataStr === '[DONE]') return
  let parsed: Record<string, unknown>
  try {
    parsed = JSON.parse(dataStr) as Record<string, unknown>
  } catch {
    return
  }

  let deltaText = ''
  if (currentProtocol === 'openai') {
    const choices = parsed.choices as Array<{ delta?: { content?: string } }> | undefined
    const piece = choices?.[0]?.delta?.content
    if (typeof piece === 'string') deltaText = piece

    const usage = parsed.usage as { prompt_tokens?: number; completion_tokens?: number } | undefined
    if (usage) {
      if (typeof usage.prompt_tokens === 'number') {
        telemetry.inputTokens = usage.prompt_tokens
        state.gotServerUsage = true
        telemetry.hasUsage = true
      }
      if (typeof usage.completion_tokens === 'number') {
        telemetry.outputTokens = usage.completion_tokens
        state.gotServerUsage = true
        telemetry.hasUsage = true
      }
    }
  } else {
    const type = typeof parsed.type === 'string' ? parsed.type : ''
    if (type === 'message_start') {
      const msg = parsed.message as { usage?: { input_tokens?: number; output_tokens?: number } } | undefined
      if (typeof msg?.usage?.input_tokens === 'number') {
        telemetry.inputTokens = msg.usage.input_tokens
        state.gotServerUsage = true
        telemetry.hasUsage = true
      }
      if (typeof msg?.usage?.output_tokens === 'number') {
        telemetry.outputTokens = msg.usage.output_tokens
        telemetry.hasUsage = true
      }
    } else if (type === 'content_block_delta') {
      const delta = parsed.delta as { type?: string; text?: string } | undefined
      if (typeof delta?.text === 'string') deltaText = delta.text
    } else if (type === 'message_delta') {
      const usage = parsed.usage as { output_tokens?: number } | undefined
      if (typeof usage?.output_tokens === 'number') {
        telemetry.outputTokens = usage.output_tokens
        state.gotServerUsage = true
        telemetry.hasUsage = true
      }
    }
  }

  if (deltaText) {
    const now = performance.now()
    if (state.firstTokenMs == null) {
      state.firstTokenMs = now
      telemetry.ttftMs = Math.max(0, now - requestStartMs)
    }
    responseText.value += deltaText
    if (!state.gotServerUsage) {
      telemetry.outputTokens = estimateTokens(responseText.value)
    }
    const elapsedSec = Math.max(0.05, (now - state.firstTokenMs) / 1000)
    telemetry.tps = telemetry.outputTokens / elapsedSec
  }
}

async function handleSend() {
  errorMessage.value = ''
  const key = selectedKey.value
  if (!key) {
    errorMessage.value = copy.value.missingKeyError
    return
  }
  const model = effectiveModelId.value
  if (!model) {
    errorMessage.value = copy.value.missingModelError
    return
  }
  const prompt = userPrompt.value.trim()
  if (!prompt) {
    errorMessage.value = copy.value.missingPromptError
    return
  }

  handleStop()
  responseText.value = ''
  resetTelemetry()
  telemetry.inputTokens = estimateTokens(`${systemPrompt.value}\n${prompt}`)
  status.value = 'streaming'

  const controller = new AbortController()
  activeController = controller
  const currentProtocol = protocol.value
  const requestStartMs = performance.now()
  const streamState = { firstTokenMs: null as number | null, gotServerUsage: false }

  try {
    const endpoint = currentProtocol === 'anthropic'
      ? buildGatewayUrl('/v1/messages')
      : buildGatewayUrl('/v1/chat/completions')

    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
    }
    let body: Record<string, unknown>

    if (currentProtocol === 'anthropic') {
      headers['x-api-key'] = key.key
      headers['anthropic-version'] = '2023-06-01'
      body = {
        model,
        max_tokens: Math.max(16, Math.round(maxTokens.value || 1024)),
        stream: true,
        temperature: temperature.value,
        messages: [{ role: 'user', content: prompt }],
      }
      if (systemPrompt.value.trim()) {
        body.system = systemPrompt.value.trim()
      }
    } else {
      headers.Authorization = `Bearer ${key.key}`
      const messages: Array<{ role: string; content: string }> = []
      if (systemPrompt.value.trim()) {
        messages.push({ role: 'system', content: systemPrompt.value.trim() })
      }
      messages.push({ role: 'user', content: prompt })
      body = {
        model,
        messages,
        stream: true,
        stream_options: { include_usage: true },
        temperature: temperature.value,
        max_tokens: Math.max(16, Math.round(maxTokens.value || 1024)),
      }
    }

    const response = await fetch(endpoint, {
      method: 'POST',
      headers,
      body: JSON.stringify(body),
      signal: controller.signal,
    })

    if (!response.ok) {
      let detail = `HTTP ${response.status}`
      try {
        const text = await response.text()
        if (text) {
          const parsedErr = JSON.parse(text) as { error?: { message?: string }; message?: string }
          detail = parsedErr.error?.message || parsedErr.message || text.slice(0, 240)
        }
      } catch {
        // Keep HTTP status fallback
      }
      throw new Error(detail)
    }

    const reader = response.body?.getReader()
    if (!reader) {
      const fullText = await response.text()
      responseText.value = fullText
      telemetry.outputTokens = estimateTokens(fullText)
      status.value = 'completed'
      return
    }

    const decoder = new TextDecoder()
    let buffer = ''

    while (true) {
      const { value, done } = await reader.read()
      if (done) break
      buffer += decoder.decode(value, { stream: true })

      const lines = buffer.split(/\r?\n/)
      buffer = lines.pop() ?? ''

      for (const rawLine of lines) {
        const line = rawLine.trim()
        if (!line.startsWith('data:')) continue
        processSsePayload(line.slice(5).trim(), currentProtocol, requestStartMs, streamState)
      }
    }

    if (buffer.trim().startsWith('data:')) {
      processSsePayload(buffer.trim().slice(5).trim(), currentProtocol, requestStartMs, streamState)
    }

    if (streamState.firstTokenMs != null && telemetry.outputTokens > 0) {
      const elapsedSec = Math.max(0.05, (performance.now() - streamState.firstTokenMs) / 1000)
      telemetry.tps = telemetry.outputTokens / elapsedSec
    }

    if (status.value === 'streaming') {
      status.value = 'completed'
    }
  } catch (error) {
    if (controller.signal.aborted) {
      status.value = 'stopped'
      return
    }
    status.value = 'error'
    errorMessage.value = error instanceof Error ? error.message : 'Request failed'
  } finally {
    if (activeController === controller) {
      activeController = null
    }
  }
}

function shellSingleQuote(value: string): string {
  return `'${value.replace(/'/g, "'\\''")}'`
}

function buildCurlCommand(): string {
  const apiKey = selectedKey.value?.key || 'YOUR_API_KEY'
  const model = effectiveModelId.value || 'MODEL_ID'
  const prompt = userPrompt.value.trim() || 'Say hello in one sentence.'

  if (protocol.value === 'anthropic') {
    const payload: Record<string, unknown> = {
      model,
      max_tokens: Math.max(16, Math.round(maxTokens.value || 1024)),
      stream: true,
      messages: [{ role: 'user', content: prompt }],
    }
    if (systemPrompt.value.trim()) payload.system = systemPrompt.value.trim()
    return `curl -N ${shellSingleQuote(`${publicGatewayRoot.value}/v1/messages`)} \\
  -H ${shellSingleQuote(`x-api-key: ${apiKey}`)} \\
  -H 'anthropic-version: 2023-06-01' \\
  -H 'Content-Type: application/json' \\
  -d ${shellSingleQuote(JSON.stringify(payload))}`
  }

  const messages: Array<{ role: string; content: string }> = []
  if (systemPrompt.value.trim()) messages.push({ role: 'system', content: systemPrompt.value.trim() })
  messages.push({ role: 'user', content: prompt })

  return `curl -N ${shellSingleQuote(`${publicGatewayRoot.value}/v1/chat/completions`)} \\
  -H ${shellSingleQuote(`Authorization: Bearer ${apiKey}`)} \\
  -H 'Content-Type: application/json' \\
  -d ${shellSingleQuote(JSON.stringify({ model, stream: true, messages }))}`
}

function buildClaudeEnvCommand(): string {
  const apiKey = selectedKey.value?.key || 'YOUR_API_KEY'
  const model = effectiveModelId.value
  const lines = [
    `export ANTHROPIC_BASE_URL=${shellSingleQuote(publicGatewayRoot.value)}`,
    `export ANTHROPIC_AUTH_TOKEN=${shellSingleQuote(apiKey)}`,
  ]
  if (model) {
    lines.push(`export ANTHROPIC_MODEL=${shellSingleQuote(model)}`)
  }
  lines.push('export CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1')
  return lines.join('\n')
}

async function copyAsCurl() {
  if (!await copyToClipboard(buildCurlCommand())) return
  if (copiedTimer) clearTimeout(copiedTimer)
  copiedAction.value = 'curl'
  copiedTimer = setTimeout(() => { copiedAction.value = null }, 2000)
}

async function copyClaudeEnv() {
  if (!await copyToClipboard(buildClaudeEnvCommand())) return
  if (copiedTimer) clearTimeout(copiedTimer)
  copiedAction.value = 'claude'
  copiedTimer = setTimeout(() => { copiedAction.value = null }, 2000)
}

onMounted(async () => {
  loadingInit.value = true
  try {
    const [keysResult, plazaResult, trialResult] = await Promise.allSettled([
      keysAPI.list(1, 100),
      getModelPlaza(),
      apiClient.get<TrialCreditStatus>('/user/trial-credit-status'),
    ])
    if (keysResult.status === 'fulfilled') {
      apiKeys.value = keysResult.value.items ?? []
      const firstActive = apiKeys.value.find(item => item.status === 'active')
      if (firstActive) selectedKeyId.value = firstActive.id
    }
    if (plazaResult.status === 'fulfilled') {
      plazaGroups.value = plazaResult.value.groups ?? []
    }
    if (trialResult.status === 'fulfilled' && trialResult.value?.data) {
      trialCreditStatus.value = trialResult.value.data
    }
  } finally {
    loadingInit.value = false
  }
})

onBeforeUnmount(() => {
  handleStop()
  if (copiedTimer) clearTimeout(copiedTimer)
})
</script>
