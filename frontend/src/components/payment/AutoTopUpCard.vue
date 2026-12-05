<template>
  <section
    v-if="shouldRender"
    data-testid="auto-topup-card"
    class="card p-5 sm:p-6 space-y-5"
  >
    <!-- Header -->
    <div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
      <div class="min-w-0 space-y-1">
        <div class="flex flex-wrap items-center gap-2">
          <span class="inline-flex items-center rounded-md bg-indigo-500/10 px-2 py-0.5 text-[11px] font-semibold text-indigo-700 dark:bg-indigo-400/15 dark:text-indigo-300">
            {{ copy.eyebrow }}
          </span>
          <span
            data-testid="auto-topup-status-badge"
            class="inline-flex items-center rounded-full px-2.5 py-0.5 text-[11px] font-semibold"
            :class="statusBadgeClass"
          >
            {{ statusLabel }}
          </span>
        </div>
        <h2 class="text-base font-semibold tracking-tight text-foreground">
          {{ copy.title }}
        </h2>
        <p class="text-xs leading-relaxed text-muted-foreground">
          {{ copy.subtitle }}
        </p>
      </div>

      <!-- Enable / Disable Toggle -->
      <div v-if="config?.stripe_available" class="flex items-center gap-2.5 shrink-0">
        <span class="text-xs font-medium text-foreground">{{ copy.enableLabel }}</span>
        <button
          type="button"
          role="switch"
          data-testid="auto-topup-enable-toggle"
          :aria-checked="form.enabled"
          :disabled="saving || !config.has_payment_method"
          :title="!config.has_payment_method ? copy.validationCardRequired : copy.enableLabel"
          :class="[
            'relative inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 focus:outline-none disabled:cursor-not-allowed disabled:opacity-50',
            form.enabled ? 'bg-primary-600' : 'bg-gray-200 dark:bg-dark-600'
          ]"
          @click="toggleEnabled"
        >
          <span
            :class="[
              'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow transition duration-200',
              form.enabled ? 'translate-x-5' : 'translate-x-0'
            ]"
          />
        </button>
      </div>
    </div>

    <!-- Loading Skeleton -->
    <div v-if="loading" class="flex items-center justify-center py-6">
      <div class="h-5 w-5 animate-spin rounded-full border-2 border-foreground/20 border-t-foreground"></div>
    </div>

    <!-- Unavailable State (when showWhenUnavailable is enabled) -->
    <div
      v-else-if="!config || !config.stripe_available"
      data-testid="auto-topup-unavailable"
      class="rounded-lg border border-border bg-muted/40 px-4 py-3 text-xs text-muted-foreground"
    >
      <p class="font-medium text-foreground">{{ copy.unavailableTitle }}</p>
      <p class="mt-0.5">{{ copy.unavailableDescription }}</p>
    </div>

    <!-- Main Auto Top-Up Content -->
    <template v-else>
      <!-- Paused / Consecutive Failure Warning Banner -->
      <div
        v-if="isPaused"
        role="alert"
        data-testid="auto-topup-paused-banner"
        class="rounded-lg border border-red-500/35 bg-red-50/80 p-4 text-xs text-red-900 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-100"
      >
        <div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
          <div class="space-y-1.5">
            <p class="font-semibold">{{ copy.pausedTitle }}</p>
            <p class="text-red-800/90 dark:text-red-200/90">{{ copy.pausedDescription }}</p>
            <p
              data-testid="auto-topup-sca-hint"
              :data-highlighted="requires3dsAuth ? 'true' : 'false'"
              :class="requires3dsAuth
                ? 'rounded-md border border-amber-500/45 bg-amber-50 px-2.5 py-2 font-semibold text-amber-950 dark:border-amber-400/40 dark:bg-amber-500/15 dark:text-amber-100'
                : 'text-red-800/90 dark:text-red-200/90'"
            >
              {{ copy.pausedScaHint }}
            </p>
            <p v-if="config.last_error" data-testid="auto-topup-last-error" class="font-mono text-[11px] text-red-700 dark:text-red-300">
              {{ copy.pausedErrorPrefix }} {{ config.last_error }}
            </p>
          </div>
          <div class="flex shrink-0 flex-wrap items-center gap-2">
            <button
              v-if="config.has_payment_method"
              type="button"
              data-testid="auto-topup-reenable-btn"
              :class="requires3dsAuth ? 'btn btn-secondary px-3 py-1.5 text-xs' : 'btn btn-primary px-3 py-1.5 text-xs'"
              :disabled="saving"
              @click="handleReEnable"
            >
              {{ copy.reEnableButton }}
            </button>
            <button
              type="button"
              data-testid="auto-topup-paused-update-card-btn"
              :class="requires3dsAuth ? 'btn btn-primary px-3 py-1.5 text-xs' : 'btn btn-secondary px-3 py-1.5 text-xs'"
              :disabled="bindingCard"
              @click="startCardSetup"
            >
              {{ copy.updateCardButton }}
            </button>
          </div>
        </div>
      </div>

      <!-- 3D Secure (SCA) Authentication Required Banner (before auto-pause threshold) -->
      <div
        v-else-if="requires3dsAuth"
        role="alert"
        data-testid="auto-topup-3ds-banner"
        class="rounded-lg border border-amber-500/45 bg-amber-50/90 p-4 text-xs text-amber-950 dark:border-amber-400/35 dark:bg-amber-500/10 dark:text-amber-100"
      >
        <div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
          <div class="space-y-1.5">
            <p data-testid="auto-topup-sca-hint" data-highlighted="true" class="font-semibold">
              {{ copy.pausedScaHint }}
            </p>
            <p v-if="config.last_error" data-testid="auto-topup-last-error" class="font-mono text-[11px] text-amber-900/90 dark:text-amber-200/90">
              {{ copy.pausedErrorPrefix }} {{ config.last_error }}
            </p>
          </div>
          <div class="flex shrink-0 flex-wrap items-center gap-2">
            <button
              type="button"
              data-testid="auto-topup-3ds-update-card-btn"
              class="btn btn-primary px-3 py-1.5 text-xs"
              :disabled="bindingCard"
              @click="startCardSetup"
            >
              {{ copy.updateCardButton }}
            </button>
          </div>
        </div>
      </div>

      <!-- Saved Card / Bind Card Section -->
      <div class="rounded-xl border border-border bg-muted/30 p-4 space-y-3">
        <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div class="min-w-0 space-y-0.5">
            <p class="text-xs font-medium text-muted-foreground">{{ copy.savedCardLabel }}</p>
            <p
              v-if="config.has_payment_method"
              data-testid="auto-topup-card-summary"
              class="text-sm font-semibold tabular-nums text-foreground"
            >
              {{ formattedCardSummary }}
            </p>
            <template v-else>
              <p data-testid="auto-topup-no-card" class="text-sm font-medium text-foreground">
                {{ copy.noCardLabel }}
              </p>
              <p class="text-xs text-muted-foreground">{{ copy.noCardHint }}</p>
            </template>
          </div>

          <div v-if="!showCardSetup" class="flex shrink-0 flex-wrap items-center gap-2">
            <button
              type="button"
              data-testid="auto-topup-bind-card-btn"
              class="btn btn-secondary px-3 py-1.5 text-xs"
              :disabled="saving || removingCard"
              @click="startCardSetup"
            >
              {{ config.has_payment_method ? copy.updateCardButton : copy.addCardButton }}
            </button>
            <template v-if="config.has_payment_method">
              <button
                v-if="!confirmingRemove"
                type="button"
                data-testid="auto-topup-remove-card-btn"
                class="rounded-lg border border-red-200 px-3 py-1.5 text-xs font-medium text-red-600 transition-colors hover:bg-red-50 dark:border-red-500/30 dark:text-red-400 dark:hover:bg-red-500/10"
                :disabled="saving || removingCard"
                @click="confirmingRemove = true"
              >
                {{ copy.removeCardButton }}
              </button>
              <div v-else class="flex items-center gap-1.5">
                <button
                  type="button"
                  data-testid="auto-topup-confirm-remove-btn"
                  class="rounded-lg bg-red-600 px-2.5 py-1.5 text-xs font-medium text-white hover:bg-red-700 disabled:opacity-50"
                  :disabled="removingCard"
                  @click="handleRemoveCard"
                >
                  {{ copy.removeCardButton }}
                </button>
                <button
                  type="button"
                  class="btn btn-secondary px-2.5 py-1.5 text-xs"
                  :disabled="removingCard"
                  @click="confirmingRemove = false"
                >
                  {{ copy.cancelCardButton }}
                </button>
              </div>
            </template>
          </div>
        </div>

        <!-- Inline Stripe SetupIntent Card Element -->
        <div
          v-if="showCardSetup"
          data-testid="auto-topup-stripe-setup-panel"
          class="space-y-3 border-t border-border pt-3"
        >
          <div v-if="setupLoading" class="flex items-center justify-center py-4">
            <div class="h-5 w-5 animate-spin rounded-full border-2 border-indigo-500 border-t-transparent"></div>
          </div>
          <div :id="stripeElementId" class="min-h-[120px]"></div>
          <p v-if="setupError" role="alert" data-testid="auto-topup-setup-error" class="text-xs text-red-600 dark:text-red-400">
            {{ setupError }}
          </p>
          <div class="flex flex-wrap items-center justify-end gap-2">
            <button
              type="button"
              class="btn btn-secondary px-3 py-1.5 text-xs"
              :disabled="bindingCard"
              @click="cancelCardSetup"
            >
              {{ copy.cancelCardButton }}
            </button>
            <button
              type="button"
              data-testid="auto-topup-save-card-btn"
              class="btn btn-stripe px-4 py-1.5 text-xs font-medium"
              :disabled="bindingCard || setupLoading || !stripeElementReady"
              @click="confirmCardSetup"
            >
              {{ bindingCard ? copy.savingCardButton : copy.saveCardButton }}
            </button>
          </div>
        </div>
      </div>

      <!-- Threshold, Top-Up Amount, and Monthly Safety Cap Controls -->
      <div class="grid gap-4 sm:grid-cols-3">
        <!-- Trigger Threshold -->
        <div class="space-y-2">
          <label :for="thresholdInputId" class="block text-xs font-semibold text-foreground">
            {{ copy.thresholdLabel }}
          </label>
          <div class="flex flex-wrap gap-1.5">
            <button
              v-for="preset in THRESHOLD_PRESETS"
              :key="preset"
              type="button"
              :data-testid="`auto-topup-threshold-${preset}`"
              :aria-pressed="form.threshold_amount === preset"
              :class="presetButtonClass(form.threshold_amount === preset)"
              @click="form.threshold_amount = preset"
            >
              ${{ preset }}
            </button>
          </div>
          <div class="relative">
            <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">$</span>
            <input
              :id="thresholdInputId"
              v-model.number="form.threshold_amount"
              type="number"
              min="1"
              step="1"
              data-testid="auto-topup-threshold-input"
              class="input py-2 pl-7 text-sm tabular-nums"
            />
          </div>
          <p class="text-[11px] leading-relaxed text-muted-foreground">{{ copy.thresholdHint }}</p>
        </div>

        <!-- Recharge Amount -->
        <div class="space-y-2">
          <label :for="topupInputId" class="block text-xs font-semibold text-foreground">
            {{ copy.topupAmountLabel }}
          </label>
          <div class="flex flex-wrap gap-1.5">
            <button
              v-for="preset in TOPUP_PRESETS"
              :key="preset"
              type="button"
              :data-testid="`auto-topup-amount-${preset}`"
              :aria-pressed="form.topup_amount === preset"
              :class="presetButtonClass(form.topup_amount === preset)"
              @click="selectTopUpAmount(preset)"
            >
              ${{ preset }}
            </button>
          </div>
          <div class="relative">
            <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">$</span>
            <input
              :id="topupInputId"
              v-model.number="form.topup_amount"
              type="number"
              min="5"
              step="1"
              data-testid="auto-topup-amount-input"
              class="input py-2 pl-7 text-sm tabular-nums"
            />
          </div>
          <p class="text-[11px] leading-relaxed text-muted-foreground">{{ copy.topupAmountHint }}</p>
        </div>

        <!-- Monthly Safety Cap -->
        <div class="space-y-2">
          <label :for="capInputId" class="block text-xs font-semibold text-foreground">
            {{ copy.monthlyCapLabel }}
          </label>
          <div class="flex flex-wrap gap-1.5">
            <button
              v-for="preset in MONTHLY_CAP_PRESETS"
              :key="preset"
              type="button"
              :data-testid="`auto-topup-cap-${preset}`"
              :aria-pressed="form.monthly_cap === preset"
              :class="presetButtonClass(form.monthly_cap === preset)"
              @click="form.monthly_cap = preset"
            >
              ${{ preset }}
            </button>
          </div>
          <div class="relative">
            <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">$</span>
            <input
              :id="capInputId"
              v-model.number="form.monthly_cap"
              type="number"
              :min="Math.max(5, form.topup_amount || 5)"
              step="10"
              data-testid="auto-topup-cap-input"
              class="input py-2 pl-7 text-sm tabular-nums"
            />
          </div>
          <p class="text-[11px] leading-relaxed text-muted-foreground">{{ copy.monthlyCapHint }}</p>
        </div>
      </div>

      <!-- Monthly Auto-Recharged Progress & Last Triggered -->
      <div class="rounded-lg border border-border bg-muted/20 p-3.5 space-y-2">
        <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
          <span class="font-medium text-muted-foreground">{{ copy.monthlyProgressLabel }}</span>
          <span data-testid="auto-topup-monthly-progress" class="font-semibold tabular-nums text-foreground">
            ${{ config.monthly_spent.toFixed(2) }} / ${{ effectiveMonthlyCap.toFixed(2) }}
          </span>
        </div>
        <div class="h-2 w-full overflow-hidden rounded-full bg-gray-200 dark:bg-dark-600">
          <div
            data-testid="auto-topup-monthly-bar"
            :class="[
              'h-full rounded-full transition-all',
              monthlyProgressPercent >= 100
                ? 'bg-red-500'
                : monthlyProgressPercent >= 80
                  ? 'bg-amber-500'
                  : 'bg-emerald-500'
            ]"
            :style="{ width: `${Math.min(100, monthlyProgressPercent)}%` }"
          />
        </div>
        <div class="flex flex-wrap items-center justify-between gap-2 text-[11px] text-muted-foreground">
          <span>{{ copy.safetyNote }}</span>
          <span data-testid="auto-topup-last-triggered" class="shrink-0 tabular-nums">
            {{ copy.lastTriggeredLabel }}: {{ formattedLastTriggered }}
          </span>
        </div>
      </div>

      <!-- Validation / Save Error -->
      <p v-if="validationError || saveError" role="alert" data-testid="auto-topup-error" class="text-xs text-red-600 dark:text-red-400">
        {{ validationError || saveError }}
      </p>

      <!-- Save Settings Footer -->
      <div class="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <p class="text-xs text-muted-foreground">{{ copy.enableHint }}</p>
        <button
          type="button"
          data-testid="auto-topup-save-btn"
          class="btn btn-primary shrink-0 px-4 py-2 text-xs font-medium"
          :disabled="saving || Boolean(validationError)"
          @click="handleSaveSettings"
        >
          {{ saving ? copy.savingButton : copy.saveSettingsButton }}
        </button>
      </div>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, reactive, ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Stripe, StripeElements, StripePaymentElement } from '@stripe/stripe-js'
import { autoTopUpAPI, type AutoTopUpConfig } from '@/api/autoTopUp'
import { useAppStore } from '@/stores'
import { extractApiErrorMessage } from '@/utils/apiError'
import { getAutoTopUpCopy } from '@/features/overseas/autoTopUpCopy'

const THRESHOLD_PRESETS = [5, 10, 25] as const
const TOPUP_PRESETS = [20, 50, 100] as const
const MONTHLY_CAP_PRESETS = [100, 250, 500] as const

const props = withDefaults(defineProps<{
  showWhenUnavailable?: boolean
}>(), {
  showWhenUnavailable: false,
})

const i18n = useI18n()
const appStore = useAppStore()
const copy = computed(() => getAutoTopUpCopy(i18n.locale))

const stripeElementId = `auto-topup-stripe-${useId()}`
const thresholdInputId = useId()
const topupInputId = useId()
const capInputId = useId()

const loading = ref(true)
const saving = ref(false)
const removingCard = ref(false)
const confirmingRemove = ref(false)
const saveError = ref('')
const config = ref<AutoTopUpConfig | null>(null)

const form = reactive({
  enabled: false,
  threshold_amount: 10,
  topup_amount: 50,
  monthly_cap: 250,
})

// Stripe SetupIntent card-binding state
const showCardSetup = ref(false)
const setupLoading = ref(false)
const bindingCard = ref(false)
const stripeElementReady = ref(false)
const setupError = ref('')

let disposed = false
let stripeInstance: Stripe | null = null
let elementsInstance: StripeElements | null = null
let paymentElementInstance: StripePaymentElement | null = null

const shouldRender = computed(() => {
  if (loading.value) return props.showWhenUnavailable
  if (config.value?.stripe_available) return true
  return props.showWhenUnavailable
})

const isPaused = computed(() =>
  Boolean(config.value && (config.value.paused || config.value.consecutive_failures >= 3))
)

const requires3dsAuth = computed(() =>
  Boolean(config.value?.last_error && config.value.last_error.toLowerCase().includes('authentication_required'))
)

const statusLabel = computed(() => {
  if (isPaused.value) return copy.value.statusPaused
  if (config.value?.enabled) return copy.value.statusActive
  return copy.value.statusOff
})

const statusBadgeClass = computed(() => {
  if (isPaused.value) {
    return 'bg-red-500/15 text-red-700 dark:bg-red-400/20 dark:text-red-300'
  }
  if (config.value?.enabled) {
    return 'bg-emerald-500/15 text-emerald-700 dark:bg-emerald-400/20 dark:text-emerald-300'
  }
  return 'bg-muted text-muted-foreground'
})

function formatCardBrand(brand: string): string {
  const cleaned = (brand || '').trim().toLowerCase()
  if (!cleaned) return 'Card'
  if (cleaned === 'amex') return 'Amex'
  if (cleaned === 'mastercard') return 'Mastercard'
  if (cleaned === 'visa') return 'Visa'
  if (cleaned === 'discover') return 'Discover'
  if (cleaned === 'jcb') return 'JCB'
  if (cleaned === 'unionpay') return 'UnionPay'
  return cleaned.charAt(0).toUpperCase() + cleaned.slice(1)
}

const formattedCardSummary = computed(() => {
  const cfg = config.value
  if (!cfg?.has_payment_method) return ''
  const brand = formatCardBrand(cfg.card_brand)
  const last4 = cfg.card_last4 || '••••'
  const month = cfg.card_exp_month > 0 ? String(cfg.card_exp_month).padStart(2, '0') : ''
  const year = cfg.card_exp_year > 0 ? String(cfg.card_exp_year).slice(-2) : ''
  const expiry = month && year ? ` · ${copy.value.expiresPrefix} ${month}/${year}` : ''
  return `${brand} •••• ${last4}${expiry}`
})

const effectiveMonthlyCap = computed(() => {
  const cap = Number(config.value?.monthly_cap || form.monthly_cap || 0)
  return Number.isFinite(cap) && cap > 0 ? cap : 0
})

const monthlyProgressPercent = computed(() => {
  const spent = Number(config.value?.monthly_spent || 0)
  const cap = effectiveMonthlyCap.value
  if (!Number.isFinite(spent) || cap <= 0) return 0
  return Math.max(0, Math.round((spent / cap) * 1000) / 10)
})

const formattedLastTriggered = computed(() => {
  const raw = config.value?.last_triggered_at
  if (!raw) return copy.value.neverTriggered
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return copy.value.neverTriggered
  return date.toLocaleString()
})

const validationError = computed(() => {
  if (!Number.isFinite(form.threshold_amount) || form.threshold_amount < 1) {
    return copy.value.validationThresholdMin
  }
  if (!Number.isFinite(form.topup_amount) || form.topup_amount < 5) {
    return copy.value.validationTopupMin
  }
  if (!Number.isFinite(form.monthly_cap) || form.monthly_cap < form.topup_amount) {
    return copy.value.validationCapMin
  }
  if (form.enabled && !config.value?.has_payment_method) {
    return copy.value.validationCardRequired
  }
  return ''
})

function presetButtonClass(active: boolean): string {
  return active
    ? 'rounded-md border border-primary-500 bg-primary-50 px-2.5 py-1 text-xs font-semibold tabular-nums text-primary-700 dark:border-primary-400 dark:bg-primary-900/30 dark:text-primary-300'
    : 'rounded-md border border-border bg-background px-2.5 py-1 text-xs font-medium tabular-nums text-muted-foreground hover:text-foreground'
}

function applyConfig(next: AutoTopUpConfig) {
  config.value = next
  form.enabled = next.enabled
  form.threshold_amount = next.threshold_amount >= 1 ? next.threshold_amount : 10
  form.topup_amount = next.topup_amount >= 5 ? next.topup_amount : 50
  form.monthly_cap = next.monthly_cap >= form.topup_amount ? next.monthly_cap : Math.max(250, form.topup_amount)
}

function selectTopUpAmount(amount: number) {
  form.topup_amount = amount
  if (form.monthly_cap < amount) {
    form.monthly_cap = amount
  }
}

function toggleEnabled() {
  if (!config.value?.has_payment_method) return
  form.enabled = !form.enabled
}

function destroyStripeElement() {
  try {
    paymentElementInstance?.unmount()
  } catch {
    // Ignore unmount error if DOM already detached
  }
  paymentElementInstance = null
  elementsInstance = null
  stripeElementReady.value = false
}

async function startCardSetup() {
  setupError.value = ''
  confirmingRemove.value = false
  showCardSetup.value = true
  setupLoading.value = true
  destroyStripeElement()

  try {
    const intent = await autoTopUpAPI.createSetupIntent()
    if (disposed) return

    const publishableKey = intent.publishable_key || config.value?.publishable_key || ''
    if (!publishableKey || !intent.client_secret) {
      setupError.value = copy.value.stripeLoadFailed
      return
    }

    const { loadStripe } = await import('@stripe/stripe-js/pure')
    const stripe = await loadStripe(publishableKey)
    if (disposed) return
    if (!stripe) {
      setupError.value = copy.value.stripeLoadFailed
      return
    }

    stripeInstance = stripe
    setupLoading.value = false
    await nextTick()
    if (disposed) return

    const isDark = typeof document !== 'undefined' && document.documentElement.classList.contains('dark')
    const elements = stripe.elements({
      clientSecret: intent.client_secret,
      appearance: {
        theme: isDark ? 'night' : 'stripe',
        variables: { borderRadius: '8px' },
      },
    })
    elementsInstance = elements
    const paymentElement = elements.create('payment', { layout: 'tabs' })
    paymentElementInstance = paymentElement
    paymentElement.mount(`#${stripeElementId}`)
    paymentElement.on('ready', () => {
      stripeElementReady.value = true
    })
  } catch (err: unknown) {
    setupError.value = extractApiErrorMessage(err) || copy.value.stripeLoadFailed
  } finally {
    setupLoading.value = false
  }
}

function cancelCardSetup() {
  destroyStripeElement()
  showCardSetup.value = false
  setupError.value = ''
}

async function confirmCardSetup() {
  if (!stripeInstance || !elementsInstance || bindingCard.value) return
  bindingCard.value = true
  setupError.value = ''
  saveError.value = ''

  try {
    const returnUrl = typeof window !== 'undefined'
      ? `${window.location.origin}/purchase`
      : 'https://localhost/purchase'
    const result = await stripeInstance.confirmSetup({
      elements: elementsInstance,
      confirmParams: { return_url: returnUrl },
      redirect: 'if_required',
    })

    if (result.error) {
      setupError.value = result.error.message || copy.value.setupFailed
      return
    }

    const rawPm = result.setupIntent?.payment_method
    const paymentMethodId = typeof rawPm === 'string'
      ? rawPm
      : rawPm && typeof rawPm === 'object' && 'id' in rawPm
        ? String((rawPm as { id: string }).id)
        : ''

    if (!paymentMethodId) {
      setupError.value = copy.value.setupFailed
      return
    }

    const updated = await autoTopUpAPI.updateConfig({
      enabled: form.enabled || !config.value?.has_payment_method,
      threshold_amount: Math.max(1, form.threshold_amount),
      topup_amount: Math.max(5, form.topup_amount),
      monthly_cap: Math.max(form.topup_amount, form.monthly_cap),
      payment_method_id: paymentMethodId,
    })

    applyConfig(updated)
    cancelCardSetup()
    appStore.showSuccess?.(copy.value.cardBoundToast)
  } catch (err: unknown) {
    setupError.value = extractApiErrorMessage(err) || copy.value.setupFailed
  } finally {
    bindingCard.value = false
  }
}

async function handleSaveSettings() {
  if (saving.value || validationError.value) return
  saving.value = true
  saveError.value = ''
  try {
    const updated = await autoTopUpAPI.updateConfig({
      enabled: form.enabled,
      threshold_amount: form.threshold_amount,
      topup_amount: form.topup_amount,
      monthly_cap: form.monthly_cap,
    })
    applyConfig(updated)
    appStore.showSuccess?.(copy.value.savedToast)
  } catch (err: unknown) {
    saveError.value = extractApiErrorMessage(err) || copy.value.setupFailed
  } finally {
    saving.value = false
  }
}

async function handleReEnable() {
  if (!config.value?.has_payment_method) return
  form.enabled = true
  await handleSaveSettings()
}

async function handleRemoveCard() {
  if (removingCard.value) return
  removingCard.value = true
  saveError.value = ''
  try {
    const updated = await autoTopUpAPI.removePaymentMethod()
    applyConfig(updated)
    confirmingRemove.value = false
    appStore.showSuccess?.(copy.value.cardRemovedToast)
  } catch (err: unknown) {
    saveError.value = extractApiErrorMessage(err) || copy.value.setupFailed
  } finally {
    removingCard.value = false
  }
}

onMounted(async () => {
  loading.value = true
  try {
    const data = await autoTopUpAPI.getConfig()
    if (!disposed) applyConfig(data)
  } catch {
    if (!disposed) config.value = null
  } finally {
    if (!disposed) loading.value = false
  }
})

onUnmounted(() => {
  disposed = true
  destroyStripeElement()
})
</script>
