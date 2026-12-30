<template>
  <div ref="panelRoot" class="space-y-4">
    <!-- ═══ Terminal States: show result, user clicks to return ═══ -->

    <!-- Success -->
    <template v-if="outcome === 'success'">
      <div class="card p-6">
        <div class="flex flex-col items-center space-y-4 py-4">
          <div class="flex h-14 w-14 items-center justify-center rounded-xl bg-success/10 text-success ring-1 ring-inset ring-success/20">
            <Icon name="check" size="lg" />
          </div>
          <p class="text-lg font-semibold text-highlighted">{{ props.orderType === 'subscription' ? t('payment.result.subscriptionSuccess') : t('payment.result.success') }}</p>
          <div v-if="paidOrder" class="w-full rounded-xl border border-default bg-muted/40 p-4">
            <div class="space-y-2 text-sm tabular-nums">
              <div class="flex justify-between">
                <span class="text-muted">{{ t('payment.orders.orderId') }}</span>
                <span class="font-mono font-medium text-highlighted">#{{ paidOrder.id }}</span>
              </div>
              <div v-if="paidOrder.out_trade_no" class="flex justify-between">
                <span class="text-muted">{{ t('payment.orders.orderNo') }}</span>
                <span class="font-mono font-medium text-highlighted">{{ paidOrder.out_trade_no }}</span>
              </div>
              <div class="flex justify-between">
                <span class="text-muted">{{ t('payment.orders.amount') }}</span>
                <span class="font-medium text-highlighted">
                  {{ creditedAmountSymbol }}{{ paidOrder.amount.toFixed(2) }}
                  <span v-if="(paidOrder.bonus_amount ?? 0) > 0" class="ml-1 text-xs font-normal text-warning">
                    ({{ t('payment.orders.bonusIncluded', { amount: creditedAmountSymbol + (paidOrder.bonus_amount ?? 0).toFixed(2) }) }})
                  </span>
                </span>
              </div>
              <div class="flex justify-between">
                <span class="text-muted">{{ t('payment.orders.payAmount') }}</span>
                <span class="font-medium text-highlighted">{{ isLocalUSDT && usdtInvoice ? usdtInvoice.amount + ' USDT' : formatGatewayAmount(paidOrder.pay_amount, paidOrder.currency) }}</span>
              </div>
            </div>
          </div>
          <button class="btn btn-primary" @click="handleDone">{{ t('common.confirm') }}</button>
        </div>
      </div>
    </template>

    <!-- Local USDT On-chain Confirmed / Needs Review -->
    <template v-else-if="isLocalUSDT && (localConfirmed || localNeedsReview)">
      <div class="card space-y-4 p-6 text-center" role="status">
        <div
          class="mx-auto flex size-14 items-center justify-center rounded-xl ring-1 ring-inset"
          :class="localNeedsReview
            ? 'bg-warning/10 text-warning ring-warning/20'
            : 'bg-success/10 text-success ring-success/20'"
        >
          <UIcon
            :name="localNeedsReview ? 'i-kubai-triangle-alert' : 'i-kubai-circle-check'"
            class="size-7"
            aria-hidden="true"
          />
        </div>
        <p class="font-semibold text-highlighted">
          {{ t(localNeedsReview ? 'usdt.local.review' : 'usdt.local.confirmed') }}
        </p>
        <p class="font-mono text-xs text-muted">{{ displayOrderNumber }}</p>
        <button type="button" class="btn btn-secondary" @click="handleDone">
          {{ t('common.confirm') }}
        </button>
      </div>
    </template>

    <!-- Cancelled -->
    <template v-else-if="outcome === 'cancelled'">
      <div class="card p-6">
        <div class="flex flex-col items-center space-y-4 py-4">
          <div class="flex h-14 w-14 items-center justify-center rounded-xl bg-elevated/80 text-muted ring-1 ring-inset ring-default">
            <svg class="h-7 w-7" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
              <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </div>
          <p class="text-lg font-semibold text-highlighted">{{ t('payment.qr.cancelled') }}</p>
          <p class="text-sm text-muted">{{ t('payment.qr.cancelledDesc') }}</p>
          <button class="btn btn-primary" @click="handleDone">{{ t('common.confirm') }}</button>
        </div>
      </div>
    </template>

    <!-- Expired / Failed -->
    <template v-else-if="outcome === 'expired'">
      <div class="card p-6">
        <div class="flex flex-col items-center space-y-4 py-4">
          <div class="flex h-14 w-14 items-center justify-center rounded-xl bg-warning/10 text-warning ring-1 ring-inset ring-warning/20">
            <svg class="h-7 w-7" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
              <path stroke-linecap="round" stroke-linejoin="round" d="M12 6v6h4.5m4.5 0a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
          </div>
          <p class="text-lg font-semibold text-highlighted">{{ t('payment.qr.expired') }}</p>
          <p class="text-sm text-muted">{{ t(isLocalUSDT ? 'usdt.local.expired' : 'payment.qr.expiredDesc') }}</p>
          <button class="btn btn-primary" @click="handleDone">{{ t('common.confirm') }}</button>
        </div>
      </div>
    </template>

    <!-- ═══ Active States: QR or Popup waiting ═══ -->

    <!-- Mobile Alipay app handoff. The QR fallback stays hidden until launch timeout. -->
    <template v-else-if="isMobileAlipayDeepLink">
      <template v-if="!deepLinkFallbackVisible">
        <div class="card p-6">
          <div class="flex flex-col items-center space-y-4 py-4 text-center">
            <div
              v-if="deepLinkState === 'launching'"
              class="h-10 w-10 animate-spin rounded-full border-4 border-[#00AEEF] border-t-transparent"
            ></div>
            <div
              v-else
              class="flex h-12 w-12 items-center justify-center rounded-full bg-blue-50 dark:bg-blue-950/30"
            >
              <Icon name="checkCircle" size="lg" class="text-[#00AEEF]" />
            </div>
            <p class="text-lg font-semibold text-gray-900 dark:text-white">
              {{ deepLinkState === 'backgrounded' ? t('payment.qr.alipayContinueInApp') : t('payment.qr.alipayOpening') }}
            </p>
            <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('payment.qr.alipayWaitingHint') }}</p>
            <button
              v-if="deepLinkState === 'backgrounded'"
              data-test="reopen-alipay"
              class="btn btn-alipay inline-flex items-center gap-2 text-sm"
              @click="reopenAlipay"
            >
              <Icon name="externalLink" size="sm" />
              {{ t('payment.qr.reopenAlipay') }}
            </button>
          </div>
        </div>
        <div class="card p-4 text-center">
          <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('payment.qr.expiresIn') }}</p>
          <p class="mt-1 text-2xl font-bold tabular-nums text-gray-900 dark:text-white">{{ countdownDisplay }}</p>
          <p class="mt-1 text-xs text-gray-400 dark:text-gray-500">{{ t('payment.qr.waitingPayment') }}</p>
        </div>
      </template>
      <template v-else>
        <div data-test="alipay-qr-fallback" class="card p-6">
          <div class="flex flex-col items-center space-y-4">
            <div class="text-center">
              <p class="inline-flex items-center gap-2 text-lg font-semibold text-highlighted">
                <span :class="['inline-flex items-center justify-center rounded-full p-1', qrLogoBgClass]">
                  <img :src="qrLogoIcon" alt="" class="size-4 brightness-0 invert" />
                </span>
                <span>{{ t('payment.qr.alipayFallbackTitle') }}</span>
              </p>
              <p class="mt-1 text-sm text-muted">{{ t('payment.qr.alipayFallbackHint') }}</p>
            </div>
            <div class="w-full space-y-2 border-y border-default py-3 text-sm">
              <div class="flex items-start justify-between gap-4">
                <span class="text-muted">{{ t('payment.orders.payAmount') }}</span>
                <span class="font-semibold tabular-nums text-highlighted">{{ displayPaymentAmount }}</span>
              </div>
              <div class="flex items-start justify-between gap-4">
                <span class="text-muted">{{ t('payment.orders.orderNo') }}</span>
                <span class="max-w-[70%] break-all text-right font-mono text-xs text-highlighted">
                  {{ displayOrderNumber }}
                </span>
              </div>
              <div class="flex items-start justify-between gap-4">
                <span class="text-muted">{{ t('payment.qr.expiresIn') }}</span>
                <span class="font-semibold tabular-nums text-highlighted">{{ countdownDisplay }}</span>
              </div>
            </div>
            <div :class="['max-w-full rounded-2xl border-2 bg-white p-1.5', qrBorderClass]">
              <canvas ref="qrCanvas" class="mx-auto block max-w-full" :aria-label="scanTitle"></canvas>
            </div>
            <p class="text-center text-sm leading-6 text-gray-600 dark:text-gray-300">
              {{ t('payment.qr.alipaySaveAndScanHint') }}
            </p>
            <div class="grid w-full gap-2 sm:grid-cols-2">
              <button
                data-test="reopen-alipay"
                class="btn btn-alipay inline-flex items-center justify-center gap-2"
                @click="reopenAlipay"
              >
                <Icon name="externalLink" size="sm" />
                {{ t('payment.qr.reopenAlipay') }}
              </button>
              <button
                data-test="save-alipay-qr"
                class="btn btn-secondary inline-flex items-center justify-center gap-2"
                @click="saveQRCode"
              >
                <Icon name="download" size="sm" />
                {{ t('payment.qr.saveQRCode') }}
              </button>
            </div>
            <button class="btn btn-secondary w-full" @click="handleDone">
              {{ t('payment.result.backToRecharge') }}
            </button>
          </div>
        </div>
      </template>
    </template>

    <!-- QR Code Mode -->
    <template v-else-if="showQRCode">
      <div class="card p-4 sm:p-6">
        <div class="flex flex-col items-center space-y-4">
          <p class="flex items-center gap-2 text-base font-semibold text-highlighted">
            <img v-if="isCrypto" :src="cryptoIcon" class="size-6 shrink-0" alt="" />
            <span v-else :class="['inline-flex items-center justify-center rounded-full p-1', qrLogoBgClass]">
              <img :src="qrLogoIcon" alt="" class="size-4 brightness-0 invert" />
            </span>
            <span>{{ scanTitle }}</span>
          </p>
          <div
            v-if="!isLocalUSDT && hasDisplayPaymentAmount"
            data-testid="qr-payment-amount"
            class="flex flex-col items-center gap-0.5 text-center"
          >
            <p class="text-2xl font-bold tracking-tight tabular-nums text-highlighted">{{ displayPaymentAmount }}</p>
            <p
              v-if="showCreditedAmountUnderQr"
              data-testid="qr-credited-amount"
              class="text-xs tabular-nums text-muted"
            >
              {{ t('payment.creditedBalance') }}: {{ creditedAmountSymbol }}{{ Number(props.amount).toFixed(2) }}
            </p>
          </div>
          <div v-if="!qrFailed" :class="['max-w-full rounded-2xl border-2 bg-white p-1.5', qrBorderClass]">
            <canvas ref="qrCanvas" class="mx-auto block max-w-full" :aria-label="scanTitle"></canvas>
          </div>
          <p v-if="qrFailed" class="text-sm text-error">{{ t('payment.qr.renderFailed') }}</p>
          <p v-else-if="scanHint" class="text-center text-sm text-muted">{{ scanHint }}</p>
          <LocalUSDTInstructions v-if="usdtInvoice && isLocalUSDT" :invoice="usdtInvoice" />
          <button v-if="payUrl && !isCrypto && !qrFailed" class="btn btn-secondary text-sm" @click="reopenPopup">
            {{ t('payment.qr.openPayWindow') }}
          </button>
          <button v-else-if="payUrl && (qrFailed || isCrypto)" class="btn btn-secondary text-sm" @click="openHere">
            {{ t('payment.qr.openHere') }}
          </button>
        </div>
      </div>
      <div class="card p-4 text-center">
        <p class="text-sm text-muted">{{ t('payment.qr.expiresIn') }}</p>
        <p class="mt-1 text-2xl font-bold tabular-nums text-highlighted">{{ countdownDisplay }}</p>
        <p class="mt-1 text-xs text-muted">{{ t('payment.qr.waitingPayment') }}</p>
      </div>
      <p v-if="isLocalUSDT" class="text-center text-xs leading-5 text-muted">
        {{ t('usdt.local.waiting') }}
      </p>
      <button class="btn btn-secondary w-full" :disabled="cancelling" @click="handleCancel">
        {{ cancelling ? t('common.processing') : t('payment.qr.cancelOrder') }}
      </button>
    </template>

    <!-- Waiting for Popup/Redirect Mode -->
    <template v-else>
      <div class="card p-6">
        <div class="flex flex-col items-center space-y-4 py-4">
          <div class="h-10 w-10 animate-spin rounded-full border-4 border-primary-500 border-t-transparent"></div>
          <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('payment.qr.payInNewWindowHint') }}</p>
          <button v-if="payUrl" class="btn btn-secondary text-sm" @click="reopenPopup">
            {{ t('payment.qr.openPayWindow') }}
          </button>
        </div>
      </div>
      <div class="card p-4 text-center">
        <p class="mt-1 text-2xl font-bold tabular-nums text-gray-900 dark:text-white">{{ countdownDisplay }}</p>
        <p class="mt-1 text-xs text-gray-400 dark:text-gray-500">{{ t('payment.qr.waitingPayment') }}</p>
      </div>
      <button class="btn btn-secondary w-full" :disabled="cancelling" @click="handleCancel">
        {{ cancelling ? t('common.processing') : t('payment.qr.cancelOrder') }}
      </button>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { usePaymentStore } from '@/stores/payment'
import { useAppStore } from '@/stores'
import { paymentAPI } from '@/api/payment'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { getPaymentPopupFeatures, isBuiltInAlipayMethod, isBuiltInWxpayMethod } from '@/components/payment/providerConfig'
import { currencySymbol, formatPaymentAmount, normalizePaymentCurrency } from '@/components/payment/currency'
import LocalUSDTInstructions from '@/components/payment/LocalUSDTInstructions.vue'
import { networkLabel } from '@/api/usdt'
import type { LocalUSDTInvoice, PaymentOrder } from '@/types/payment'
import Icon from '@/components/icons/Icon.vue'
import { renderPaymentQr } from './paymentQr'
import alipayIcon from '@/assets/icons/alipay.svg'
import wxpayIcon from '@/assets/icons/wxpay.svg'
import cryptoIcon from '@/assets/icons/bepusdt.svg'
import paymentIcon from '@/assets/icons/payment.svg'
import {
  createAlipayDeepLinkLauncher,
  type AlipayDeepLinkLauncher,
  type AlipayDeepLinkState,
} from './alipayDeepLink'

const props = defineProps<{
  orderId: number
  amount?: number
  payAmount?: number
  qrCode: string
  usdtInvoice?: LocalUSDTInvoice
  expiresAt: string
  paymentType: string
  payUrl?: string
  orderType?: string
  currency?: string
  outTradeNo?: string
  mobileAlipayDeepLink?: boolean
}>()

type PaymentOutcome = 'success' | 'cancelled' | 'expired'

const emit = defineEmits<{ done: []; success: []; settled: [outcome: PaymentOutcome] }>()

const i18n = useI18n()
const { t } = i18n
const paymentStore = usePaymentStore()
const appStore = useAppStore()

const panelRoot = ref<HTMLElement | null>(null)
const qrCanvas = ref<HTMLCanvasElement | null>(null)
const qrUrl = ref('')
const remainingSeconds = ref(0)
const cancelling = ref(false)
const paidOrder = ref<PaymentOrder | null>(null)
const deepLinkState = ref<AlipayDeepLinkState>('idle')
const deepLinkFallbackVisible = ref(false)
const paymentCurrency = computed(() => normalizePaymentCurrency(props.currency))
const creditedAmountSymbol = currencySymbol('USD')
const localeCode = computed(() => {
  const raw = i18n.locale as unknown
  if (typeof raw === 'string') return raw
  if (raw && typeof raw === 'object' && 'value' in raw) {
    return String((raw as { value?: string }).value || '')
  }
  return undefined
})

// Terminal outcome: null = still active, 'success' | 'cancelled' | 'expired'
const outcome = ref<PaymentOutcome | null>(null)

let pollTimer: ReturnType<typeof setInterval> | null = null
let countdownTimer: ReturnType<typeof setInterval> | null = null
let verifyAttempts = 0
let lastVerifyAt = 0
let alipayLauncher: AlipayDeepLinkLauncher | null = null

const VERIFY_RETRY_INTERVAL_MS = 15000
const VERIFY_RETRY_MAX_ATTEMPTS = 6

const isLocalUSDT = computed(() => props.paymentType === 'bepusdt_local')
const isCrypto = computed(() => props.paymentType === 'bepusdt' || isLocalUSDT.value)
const localConfirmed = ref(false)
const localNeedsReview = ref(false)
const qrFailed = ref(false)
const isAlipay = computed(() => isBuiltInAlipayMethod(props.paymentType))
const isWxpay = computed(() => isBuiltInWxpayMethod(props.paymentType))
const isMobileAlipayDeepLink = computed(() => props.mobileAlipayDeepLink === true && isAlipay.value && !!qrUrl.value)
const showQRCode = computed(() => !!qrUrl.value && (!isMobileAlipayDeepLink.value || deepLinkFallbackVisible.value))

function openHere() {
  if (props.payUrl && /^https?:\/\//i.test(props.payUrl)) {
    window.location.assign(props.payUrl)
  }
}

const qrBorderClass = computed(() => {
  if (isCrypto.value) return 'border-emerald-600'
  if (isAlipay.value) return 'border-[#00AEEF]'
  if (isWxpay.value) return 'border-[#2BB741]'
  return 'border-default'
})

const qrLogoBgClass = computed(() => {
  if (isAlipay.value) return 'bg-[#00AEEF]'
  if (isWxpay.value) return 'bg-[#2BB741]'
  return 'bg-gray-400'
})

const qrLogoIcon = computed(() => {
  if (isAlipay.value) return alipayIcon
  if (isWxpay.value) return wxpayIcon
  return paymentIcon
})

const scanTitle = computed(() => {
  if (isLocalUSDT.value && props.usdtInvoice) return networkLabel(props.usdtInvoice.chain)
  if (isCrypto.value) return t('payment.qr.cryptoTitle')
  if (isAlipay.value) return t('payment.qr.scanAlipay')
  if (isWxpay.value) return t('payment.qr.scanWxpay')
  return t('payment.qr.scanToPay')
})

const scanHint = computed(() => {
  if (isLocalUSDT.value) return t('usdt.scan')
  if (isCrypto.value) return t('payment.qr.cryptoHint')
  if (isAlipay.value) return t('payment.qr.scanAlipayHint')
  if (isWxpay.value) return t('payment.qr.scanWxpayHint')
  return ''
})

const countdownDisplay = computed(() => {
  const m = Math.floor(remainingSeconds.value / 60)
  const s = remainingSeconds.value % 60
  return m.toString().padStart(2, '0') + ':' + s.toString().padStart(2, '0')
})

const hasDisplayPaymentAmount = computed(() => (props.payAmount ?? props.amount ?? 0) > 0)
const displayPaymentAmount = computed(() => formatGatewayAmount(props.payAmount || props.amount || 0))
const showCreditedAmountUnderQr = computed(() =>
  props.orderType !== 'subscription'
  && (props.amount ?? 0) > 0
  && paymentCurrency.value !== 'USD'
  && Math.abs((props.payAmount ?? 0) - (props.amount ?? 0)) > 0.001
)
const displayOrderNumber = computed(() => props.outTradeNo || `#${props.orderId}`)

function formatGatewayAmount(value: number, currency?: string | null): string {
  return formatPaymentAmount(value, currency || paymentCurrency.value, localeCode.value)
}

function isSuccessStatus(status: string | null | undefined): boolean {
  return status === 'COMPLETED' || status === 'PAID' || status === 'RECHARGING'
}

function reopenPopup() {
  if (props.payUrl) {
    const win = window.open(props.payUrl, 'paymentPopup', getPaymentPopupFeatures())
    if (!win || win.closed) {
      window.location.href = props.payUrl
    }
  }
}

function setOutcome(next: PaymentOutcome) {
  if (outcome.value === next) return
  outcome.value = next
  emit('settled', next)
}

async function renderQR() {
  await nextTick()
  if (!showQRCode.value || !qrCanvas.value || !qrUrl.value) return
  qrFailed.value = false
  try {
    await renderPaymentQr(qrCanvas.value, qrUrl.value)
  } catch {
    qrFailed.value = true
  }
}

function updateDeepLinkState(state: AlipayDeepLinkState) {
  deepLinkState.value = state
  if (state === 'fallback') {
    deepLinkFallbackVisible.value = true
    renderQR()
  } else if (state === 'backgrounded') {
    deepLinkFallbackVisible.value = false
  }
}

function reopenAlipay() {
  alipayLauncher?.launch()
}

function saveQRCode() {
  const canvas = qrCanvas.value
  if (!canvas) return
  const link = document.createElement('a')
  link.href = canvas.toDataURL('image/png')
  link.download = `alipay-${props.outTradeNo || props.orderId}.png`
  document.body.appendChild(link)
  link.click()
  link.remove()
}

async function tryRecoverPendingOrder(order: PaymentOrder): Promise<PaymentOrder> {
  if (!isWxpay.value && !isAlipay.value) return order
  const outTradeNo = String(order.out_trade_no || '').trim()
  if (!outTradeNo) return order
  const normalizedStatus = String(order.status || '').trim().toUpperCase()
  if (normalizedStatus !== 'PENDING') return order
  const now = Date.now()
  if (verifyAttempts >= VERIFY_RETRY_MAX_ATTEMPTS || now - lastVerifyAt < VERIFY_RETRY_INTERVAL_MS) {
    return order
  }

  lastVerifyAt = now
  verifyAttempts += 1
  try {
    const result = await paymentAPI.verifyOrder(outTradeNo)
    return result.data ?? order
  } catch {
    return order
  }
}

let pollInFlight = false
async function pollStatus() {
  if (!props.orderId || outcome.value) return
  // 防重入：接口（含 verifyOrder 二次确认）响应慢于 3 秒轮询间隔时避免并发重叠请求。
  if (pollInFlight) return
  pollInFlight = true
  try {
    let order = await paymentStore.pollOrderStatus(props.orderId)
    if (!order) return
    // 已进入终态则不再处理迟到的响应。
    if (outcome.value) return
    order = await tryRecoverPendingOrder(order)
    if (outcome.value) return
    if (isLocalUSDT.value ? order.status === 'COMPLETED' : isSuccessStatus(order.status)) {
      cleanup()
      paidOrder.value = order
      setOutcome('success')
      emit('success')
    } else if (isLocalUSDT.value && ['PAID', 'RECHARGING'].includes(order.status)) {
      localConfirmed.value = true
      if (countdownTimer) { clearInterval(countdownTimer); countdownTimer = null }
    } else if (isLocalUSDT.value && order.status === 'FAILED') {
      cleanup()
      localNeedsReview.value = true
      setOutcome('expired')
    } else if (order.status === 'CANCELLED') {
      cleanup()
      setOutcome('cancelled')
    } else if (order.status === 'EXPIRED' || order.status === 'FAILED') {
      cleanup()
      setOutcome('expired')
    }
  } finally {
    pollInFlight = false
  }
}

function startCountdown(seconds: number) {
  remainingSeconds.value = Math.max(0, seconds)
  const deadline = Date.now() + remainingSeconds.value * 1000
  if (remainingSeconds.value <= 0) { setOutcome('expired'); return }
  countdownTimer = setInterval(() => {
    remainingSeconds.value = Math.max(0, Math.floor((deadline - Date.now()) / 1000))
    if (remainingSeconds.value <= 0) { setOutcome('expired'); cleanup() }
  }, 1000)
}

async function handleCancel() {
  if (!props.orderId || cancelling.value) return
  cancelling.value = true
  try {
    await paymentAPI.cancelOrder(props.orderId)
    cleanup()
    setOutcome('cancelled')
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    cancelling.value = false
  }
}

function handleDone() { cleanup(); emit('done') }

function cleanup() {
  if (pollTimer) { clearInterval(pollTimer); pollTimer = null }
  if (countdownTimer) { clearInterval(countdownTimer); countdownTimer = null }
  alipayLauncher?.dispose()
  alipayLauncher = null
}

// Initialize on mount
qrUrl.value = isLocalUSDT.value ? props.usdtInvoice?.address || '' : props.qrCode
verifyAttempts = 0
lastVerifyAt = 0
let seconds = 30 * 60
if (props.expiresAt) {
  seconds = Math.floor((new Date(props.expiresAt).getTime() - Date.now()) / 1000)
}
startCountdown(seconds)
pollTimer = setInterval(pollStatus, 3000)
renderQR()

function scrollPanelToTop() {
  if (typeof window === 'undefined') return
  let node: HTMLElement | null = panelRoot.value
  while (node) {
    if (node.scrollTop > 0) node.scrollTop = 0
    node = node.parentElement
  }
  const panelBody = document.querySelector<HTMLElement>('.console-panel-body')
  if (panelBody && panelBody.scrollTop > 0) panelBody.scrollTop = 0
  if (window.scrollY > 0 && typeof window.scrollTo === 'function') {
    window.scrollTo({ top: 0, behavior: 'auto' })
  }
}

watch([() => qrUrl.value, showQRCode], () => renderQR())
onMounted(() => {
  void nextTick(() => scrollPanelToTop())
  if (!isMobileAlipayDeepLink.value) return
  alipayLauncher = createAlipayDeepLinkLauncher({
    qrCode: qrUrl.value,
    document,
    lifecycleTarget: window,
    userAgent: window.navigator.userAgent,
    assignLocation: (url) => window.location.assign(url),
    onStateChange: updateDeepLinkState,
  })
  alipayLauncher.launch()
})
onUnmounted(() => cleanup())
</script>
