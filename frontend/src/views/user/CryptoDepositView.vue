<template>
  <AppLayout>
    <div class="mx-auto max-w-4xl space-y-6">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 class="text-xl font-semibold text-foreground">{{ t('cryptoDeposit.title') }}</h1>
          <p class="mt-1 text-sm text-muted-foreground">{{ t('cryptoDeposit.subtitle') }}</p>
        </div>
        <button
          type="button"
          class="btn btn-secondary inline-flex items-center gap-1.5 text-sm"
          :disabled="loading"
          @click="loadAll"
        >
          <RefreshCw class="h-4 w-4" :class="{ 'animate-spin': loading }" />
          {{ t('cryptoDeposit.refreshHistory') }}
        </button>
      </div>

      <div v-if="loading && !info" class="flex items-center justify-center py-20">
        <div class="h-7 w-7 animate-spin rounded-full border-2 border-foreground/20 border-t-foreground"></div>
      </div>

      <div v-else-if="!info || !info.enabled" class="card p-10 text-center">
        <Coins class="mx-auto h-10 w-10 text-muted-foreground/60" />
        <p class="mt-3 text-sm text-muted-foreground">{{ t('cryptoDeposit.disabled') }}</p>
      </div>

      <template v-else>
        <!-- Mode Switcher when both Dedicated (Mode 1/3) and Shared (Mode 2) are active -->
        <div v-if="hasDedicated && hasShared" class="flex gap-1 rounded-lg bg-muted p-1">
          <button
            type="button"
            class="flex-1 rounded-md px-4 py-2 text-sm font-medium transition-all"
            :class="activeMode === 'dedicated' ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground hover:text-foreground'"
            @click="activeMode = 'dedicated'"
          >
            {{ t('cryptoDeposit.modeDedicated') }}
          </button>
          <button
            type="button"
            class="flex-1 rounded-md px-4 py-2 text-sm font-medium transition-all"
            :class="activeMode === 'shared' ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground hover:text-foreground'"
            @click="activeMode = 'shared'"
          >
            {{ t('cryptoDeposit.modeShared') }}
          </button>
        </div>

        <!-- Mode 1 / Mode 3: Dedicated On-Chain Address -->
        <template v-if="activeMode === 'dedicated' && hasDedicated">
          <div class="card space-y-5 p-5 sm:p-6">
            <div>
              <p class="text-xs font-medium uppercase tracking-wide text-muted-foreground">
                {{ t('cryptoDeposit.selectChain') }}
              </p>
              <div class="mt-2.5 flex flex-wrap gap-2">
                <button
                  v-for="item in info.chains"
                  :key="item.chain"
                  type="button"
                  class="inline-flex items-center gap-2 rounded-lg border px-3.5 py-2 text-sm font-medium transition-all"
                  :class="selectedChain === item.chain
                    ? 'border-primary bg-primary/10 text-primary'
                    : 'border-border bg-background text-foreground hover:bg-muted'"
                  @click="selectChain(item.chain)"
                >
                  <span class="uppercase">{{ item.chain }}</span>
                  <span
                    class="h-2 w-2 rounded-full"
                    :class="networkDotClass(networkStatusMap[item.chain]?.status)"
                  ></span>
                </button>
              </div>
            </div>

            <div v-if="currentChain" class="grid gap-6 md:grid-cols-[200px_1fr]">
              <!-- QR Code -->
              <div class="flex flex-col items-center justify-center rounded-xl border border-border bg-white p-3">
                <img
                  v-if="qrDataUrl"
                  :src="qrDataUrl"
                  :alt="currentChain.address"
                  class="h-44 w-44 rounded"
                />
                <span class="mt-1.5 text-xs font-medium uppercase text-slate-600">{{ currentChain.chain }}</span>
              </div>

              <!-- Address & Metadata -->
              <div class="space-y-4">
                <div>
                  <div class="flex flex-wrap items-center justify-between gap-2">
                    <span class="text-xs font-medium text-muted-foreground">{{ t('cryptoDeposit.depositAddress') }}</span>
                    <div class="flex flex-wrap items-center gap-2">
                      <span
                        v-if="currentChain.instant_credit"
                        class="rounded-full bg-emerald-500/15 px-2.5 py-0.5 text-xs font-medium text-emerald-700 dark:text-emerald-300"
                      >
                        {{ t('cryptoDeposit.instantCreditBadge') }}
                      </span>
                      <span
                        v-if="currentNetworkStatus"
                        class="rounded-full px-2.5 py-0.5 text-xs font-medium"
                        :class="networkBadgeClass(currentNetworkStatus.status)"
                      >
                        {{ t(`cryptoDeposit.networkStatus.${currentNetworkStatus.status}`) }}
                      </span>
                    </div>
                  </div>
                  <div class="mt-2 flex items-center gap-2 rounded-lg border border-border bg-muted/50 px-3 py-2.5">
                    <code class="min-w-0 flex-1 break-all font-mono text-sm text-foreground">{{ currentChain.address }}</code>
                    <button
                      type="button"
                      class="btn btn-primary shrink-0 px-3 py-1.5 text-xs"
                      @click="copyText(currentChain.address)"
                    >
                      <Copy class="mr-1 inline h-3.5 w-3.5" />
                      {{ t('cryptoDeposit.copyAddress') }}
                    </button>
                  </div>
                </div>

                <div class="grid gap-3 sm:grid-cols-3">
                  <div class="rounded-lg border border-border bg-muted/30 p-3">
                    <p class="text-xs text-muted-foreground">{{ t('cryptoDeposit.supportedAssets') }}</p>
                    <p class="mt-1 text-sm font-semibold text-foreground">{{ currentChain.tokens.join(', ') }}</p>
                  </div>
                  <div class="rounded-lg border border-border bg-muted/30 p-3">
                    <p class="text-xs text-muted-foreground">{{ t('cryptoDeposit.rateLabel') }}</p>
                    <p class="mt-1 text-sm font-semibold text-foreground">
                      1 USDT = ${{ effectiveRateDisplay }}
                    </p>
                    <p v-if="(info.bonus_percent || 0) > 0" class="text-xs text-emerald-600 dark:text-emerald-400">
                      {{ t('cryptoDeposit.rateBonus', { percent: info.bonus_percent }) }}
                    </p>
                  </div>
                  <div class="rounded-lg border border-border bg-muted/30 p-3">
                    <p class="text-xs text-muted-foreground">{{ t('cryptoDeposit.limitsLabel') }}</p>
                    <p class="mt-1 text-sm font-semibold text-foreground">
                      ${{ info.min_amount }} ~ ${{ info.max_amount }}
                    </p>
                    <p v-if="etaDisplay" class="text-xs text-muted-foreground">
                      {{ t('cryptoDeposit.etaLabel') }}: {{ etaDisplay }}
                    </p>
                  </div>
                </div>
              </div>
            </div>

            <!-- Self-Service Instant TxHash Verification -->
            <div class="border-t border-border pt-4">
              <p class="text-xs font-medium text-muted-foreground">{{ t('cryptoDeposit.verifyTxTitle') }}</p>
              <form class="mt-2 flex flex-col gap-2 sm:flex-row" @submit.prevent="handleVerifyTx">
                <input
                  v-model.trim="verifyTxHash"
                  type="text"
                  class="input min-w-0 flex-1 font-mono text-sm"
                  :placeholder="t('cryptoDeposit.verifyTxPlaceholder')"
                />
                <button
                  type="submit"
                  class="btn btn-primary shrink-0 text-sm"
                  :disabled="verifyingTx || !verifyTxHash || !selectedChain"
                >
                  <Search class="mr-1.5 inline h-4 w-4" />
                  {{ t('cryptoDeposit.verifyTxBtn') }}
                </button>
              </form>
            </div>
          </div>
        </template>

        <!-- Mode 2: Shared-Address Unique-Decimal Orders -->
        <template v-else-if="activeMode === 'shared' && hasShared && info.shared_address">
          <div class="card space-y-5 p-5 sm:p-6">
            <div class="grid gap-4 sm:grid-cols-3">
              <div>
                <label class="mb-1.5 block text-xs font-medium text-muted-foreground">{{ t('cryptoDeposit.selectChain') }}</label>
                <select v-model="sharedForm.chain" class="input w-full uppercase" @change="syncSharedToken">
                  <option v-for="c in info.shared_address.chains" :key="c.chain" :value="c.chain">
                    {{ c.chain.toUpperCase() }}
                  </option>
                </select>
              </div>
              <div>
                <label class="mb-1.5 block text-xs font-medium text-muted-foreground">{{ t('cryptoDeposit.shared.tokenLabel') }}</label>
                <select v-model="sharedForm.token" class="input w-full">
                  <option v-for="tok in selectedSharedTokens" :key="tok" :value="tok">{{ tok }}</option>
                </select>
              </div>
              <div>
                <label class="mb-1.5 block text-xs font-medium text-muted-foreground">
                  {{ t('cryptoDeposit.shared.amountLabel') }} ({{ info.shared_address.min_amount }} ~ {{ info.shared_address.max_amount }})
                </label>
                <input
                  v-model="sharedForm.amount"
                  type="number"
                  step="any"
                  :min="info.shared_address.min_amount"
                  :max="info.shared_address.max_amount"
                  class="input w-full"
                />
              </div>
            </div>
            <div class="flex justify-end">
              <button
                type="button"
                class="btn btn-primary text-sm"
                :disabled="creatingSharedOrder || !sharedForm.chain || !sharedForm.token || !sharedForm.amount"
                @click="handleCreateSharedOrder"
              >
                {{ creatingSharedOrder ? t('cryptoDeposit.shared.creating') : t('cryptoDeposit.shared.createBtn') }}
              </button>
            </div>

            <!-- Active Shared Orders -->
            <div v-if="activeSharedOrders.length > 0" class="space-y-3 border-t border-border pt-4">
              <h3 class="text-sm font-semibold text-foreground">{{ t('cryptoDeposit.shared.activeOrdersTitle') }}</h3>
              <div
                v-for="order in activeSharedOrders"
                :key="order.id"
                class="rounded-xl border border-amber-500/40 bg-amber-50/50 p-4 dark:bg-amber-500/10"
              >
                <p class="text-xs font-medium text-amber-800 dark:text-amber-200">
                  {{ t('cryptoDeposit.shared.exactAmountNotice') }}
                </p>
                <div class="mt-3 grid gap-4 md:grid-cols-[140px_1fr]">
                  <div class="flex flex-col items-center justify-center rounded-lg border border-border bg-white p-2">
                    <img v-if="sharedQrMap[order.id]" :src="sharedQrMap[order.id]" :alt="order.receive_address" class="h-28 w-28" />
                    <span class="mt-1 text-[11px] font-medium uppercase text-slate-600">{{ order.chain }} / {{ order.token_symbol }}</span>
                  </div>
                  <div class="space-y-2 text-sm">
                    <div class="flex flex-wrap items-center justify-between gap-2">
                      <span class="text-muted-foreground">{{ t('cryptoDeposit.shared.payableAmount') }}</span>
                      <div class="flex items-center gap-2">
                        <span class="font-mono text-lg font-bold text-foreground">{{ order.payable_amount }} {{ order.token_symbol }}</span>
                        <button type="button" class="btn btn-secondary px-2 py-1 text-xs" @click="copyText(order.payable_amount)">
                          {{ t('cryptoDeposit.shared.copyAmount') }}
                        </button>
                      </div>
                    </div>
                    <div class="flex flex-wrap items-center justify-between gap-2">
                      <span class="text-muted-foreground">{{ t('cryptoDeposit.shared.receiveAddress') }}</span>
                      <div class="flex items-center gap-2">
                        <code class="break-all font-mono text-xs text-foreground">{{ order.receive_address }}</code>
                        <button type="button" class="btn btn-secondary px-2 py-1 text-xs" @click="copyText(order.receive_address)">
                          {{ t('cryptoDeposit.copyAddress') }}
                        </button>
                      </div>
                    </div>
                    <div class="flex flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground">
                      <span>{{ t('cryptoDeposit.shared.expectedCredit') }}: <strong class="text-foreground">${{ order.expected_credit }}</strong></span>
                      <span>{{ t('cryptoDeposit.shared.expiresAt') }}: {{ formatTime(order.expires_at) }}</span>
                      <button type="button" class="text-destructive hover:underline" @click="handleCancelSharedOrder(order.id)">
                        {{ t('cryptoDeposit.shared.cancelBtn') }}
                      </button>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </template>

        <!-- User On-Chain Deposit History -->
        <div class="card overflow-hidden">
          <div class="flex items-center justify-between border-b border-border px-5 py-3.5">
            <h2 class="text-sm font-semibold text-foreground">{{ t('cryptoDeposit.historyTitle') }}</h2>
            <span class="text-xs text-muted-foreground">{{ history.length }}</span>
          </div>
          <div v-if="history.length === 0" class="p-8 text-center text-sm text-muted-foreground">
            {{ t('cryptoDeposit.emptyHistory') }}
          </div>
          <div v-else class="overflow-x-auto">
            <table class="w-full text-left text-sm">
              <thead class="border-b border-border bg-muted/40 text-xs text-muted-foreground">
                <tr>
                  <th class="px-4 py-2.5">{{ t('cryptoDeposit.columns.time') }}</th>
                  <th class="px-4 py-2.5">{{ t('cryptoDeposit.columns.chain') }}</th>
                  <th class="px-4 py-2.5">{{ t('cryptoDeposit.columns.amount') }}</th>
                  <th class="px-4 py-2.5">{{ t('cryptoDeposit.columns.credited') }}</th>
                  <th class="px-4 py-2.5">{{ t('cryptoDeposit.columns.status') }}</th>
                  <th class="px-4 py-2.5">{{ t('cryptoDeposit.columns.txHash') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-border">
                <tr v-for="rec in history" :key="`${rec.chain}-${rec.tx_hash}`" class="hover:bg-muted/20">
                  <td class="whitespace-nowrap px-4 py-2.5 text-xs text-muted-foreground">{{ formatTime(rec.created_at) }}</td>
                  <td class="px-4 py-2.5 uppercase font-medium">{{ rec.chain }}</td>
                  <td class="px-4 py-2.5 font-mono">{{ rec.amount }} {{ rec.token }}</td>
                  <td class="px-4 py-2.5 font-mono text-emerald-600 dark:text-emerald-400">
                    {{ rec.credited > 0 ? `$${rec.credited.toFixed(2)}` : '-' }}
                  </td>
                  <td class="px-4 py-2.5">
                    <span class="rounded-full px-2 py-0.5 text-xs font-medium" :class="depositStatusClass(rec.status)">
                      {{ depositStatusLabel(rec.status) }}
                    </span>
                  </td>
                  <td class="px-4 py-2.5 font-mono text-xs">
                    <a
                      v-if="explorerTxURL(rec.chain, rec.tx_hash)"
                      :href="explorerTxURL(rec.chain, rec.tx_hash)"
                      target="_blank"
                      rel="noopener noreferrer"
                      class="inline-flex items-center gap-1 text-primary hover:underline"
                    >
                      {{ shortHash(rec.tx_hash) }}
                      <ExternalLink class="h-3 w-3" />
                    </a>
                    <span v-else>{{ shortHash(rec.tx_hash) }}</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import QRCode from 'qrcode'
import { Coins, Copy, ExternalLink, RefreshCw, Search } from '@lucide/vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useAppStore } from '@/stores/app'
import { explorerTxURL } from '@/utils/cryptoExplorer'
import {
  cancelSharedDepositOrder,
  createSharedDepositOrder,
  getActiveSharedDepositOrders,
  getCryptoCreditRate,
  getDepositHistory,
  getDepositInfo,
  getDepositNetworkStatus,
  verifyUserDepositTx,
  type DepositInfo,
  type DepositNetworkState,
  type DepositNetworkStatus,
  type DepositRecord,
  type PublicCryptoCreditRate,
  type SharedDepositOrder,
} from '@/api/crypto'

const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(false)
const info = ref<DepositInfo | null>(null)
const creditRate = ref<PublicCryptoCreditRate | null>(null)
const networkStatuses = ref<DepositNetworkStatus[]>([])
const history = ref<DepositRecord[]>([])
const activeSharedOrders = ref<SharedDepositOrder[]>([])
const activeMode = ref<'dedicated' | 'shared'>('dedicated')
const selectedChain = ref('')
const qrDataUrl = ref('')
const sharedQrMap = reactive<Record<number, string>>({})

const verifyTxHash = ref('')
const verifyingTx = ref(false)
const creatingSharedOrder = ref(false)
const sharedForm = reactive({
  chain: '',
  token: 'USDT',
  amount: '10',
})

const hasDedicated = computed(() => (info.value?.chains?.length ?? 0) > 0 && info.value?.hd_enabled !== false)
const hasShared = computed(() => !!info.value?.shared_address?.enabled && (info.value.shared_address.chains?.length ?? 0) > 0)

const networkStatusMap = computed<Record<string, DepositNetworkStatus>>(() => {
  const out: Record<string, DepositNetworkStatus> = {}
  for (const item of networkStatuses.value) out[item.chain] = item
  return out
})

const currentChain = computed(() => info.value?.chains.find(c => c.chain === selectedChain.value) ?? info.value?.chains[0] ?? null)
const currentNetworkStatus = computed(() => (currentChain.value ? networkStatusMap.value[currentChain.value.chain] : undefined))

const selectedSharedTokens = computed(() => {
  const chainInfo = info.value?.shared_address?.chains.find(c => c.chain === sharedForm.chain)
  return chainInfo?.tokens ?? ['USDT']
})

const effectiveRateDisplay = computed(() => {
  const rate = creditRate.value?.effective_rate ?? info.value?.rate ?? 1
  return Number(rate).toFixed(4).replace(/\.?0+$/, '') || '1'
})

const etaDisplay = computed(() => {
  const secs = currentChain.value?.eta_seconds ?? currentNetworkStatus.value?.eta_seconds
  if (!secs || secs <= 0) return ''
  if (secs < 90) return t('cryptoDeposit.etaSeconds', { seconds: Math.round(secs) })
  return t('cryptoDeposit.etaMinutes', { minutes: Math.max(1, Math.round(secs / 60)) })
})

function syncSharedToken() {
  const tokens = selectedSharedTokens.value
  if (tokens.length > 0 && !tokens.includes(sharedForm.token)) {
    sharedForm.token = tokens[0]
  }
}

async function renderQR(address: string) {
  if (!address) {
    qrDataUrl.value = ''
    return
  }
  try {
    qrDataUrl.value = await QRCode.toDataURL(address, { width: 220, margin: 1 })
  } catch {
    qrDataUrl.value = ''
  }
}

async function renderSharedQRs() {
  for (const order of activeSharedOrders.value) {
    if (!sharedQrMap[order.id] && order.receive_address) {
      try {
        sharedQrMap[order.id] = await QRCode.toDataURL(order.receive_address, { width: 180, margin: 1 })
      } catch {
        // ignore qr error
      }
    }
  }
}

function selectChain(chain: string) {
  selectedChain.value = chain
}

watch(currentChain, (chain) => {
  if (chain?.address) void renderQR(chain.address)
})

async function loadAll() {
  loading.value = true
  try {
    const [depInfo, rate, netStatuses, depHistory] = await Promise.all([
      getDepositInfo().catch(() => null),
      getCryptoCreditRate().catch(() => null),
      getDepositNetworkStatus().catch(() => [] as DepositNetworkStatus[]),
      getDepositHistory().catch(() => [] as DepositRecord[]),
    ])
    info.value = depInfo
    creditRate.value = rate
    networkStatuses.value = netStatuses
    history.value = depHistory

    if (depInfo) {
      if (depInfo.chains.length > 0 && !depInfo.chains.some(c => c.chain === selectedChain.value)) {
        selectedChain.value = depInfo.chains[0].chain
      }
      if (!hasDedicated.value && hasShared.value) {
        activeMode.value = 'shared'
      }
      if (depInfo.shared_address?.enabled && depInfo.shared_address.chains.length > 0) {
        if (!sharedForm.chain) {
          sharedForm.chain = depInfo.shared_address.chains[0].chain
          syncSharedToken()
        }
        const activeRes = await getActiveSharedDepositOrders().catch(() => ({ orders: [] as SharedDepositOrder[] }))
        activeSharedOrders.value = activeRes.orders
        await renderSharedQRs()
      }
      if (currentChain.value?.address) {
        await renderQR(currentChain.value.address)
      }
    }
  } finally {
    loading.value = false
  }
}

async function handleVerifyTx() {
  if (!selectedChain.value || !verifyTxHash.value) return
  verifyingTx.value = true
  try {
    const res = await verifyUserDepositTx({ chain: selectedChain.value, tx_hash: verifyTxHash.value })
    appStore.showSuccess(t('cryptoDeposit.verifyTxSuccess', { status: res.status }))
    verifyTxHash.value = ''
    history.value = await getDepositHistory().catch(() => history.value)
  } catch (err: unknown) {
    const msg = (err as { message?: string })?.message || 'Verification failed'
    appStore.showError(msg)
  } finally {
    verifyingTx.value = false
  }
}

async function handleCreateSharedOrder() {
  creatingSharedOrder.value = true
  try {
    await createSharedDepositOrder({
      chain: sharedForm.chain,
      token: sharedForm.token,
      amount: String(sharedForm.amount ?? '').trim(),
    })
    const activeRes = await getActiveSharedDepositOrders()
    activeSharedOrders.value = activeRes.orders
    await renderSharedQRs()
  } catch (err: unknown) {
    appStore.showError((err as { message?: string })?.message || 'Failed to create order')
  } finally {
    creatingSharedOrder.value = false
  }
}

async function handleCancelSharedOrder(id: number) {
  try {
    await cancelSharedDepositOrder(id)
    appStore.showSuccess(t('cryptoDeposit.shared.cancelSuccess'))
    const activeRes = await getActiveSharedDepositOrders()
    activeSharedOrders.value = activeRes.orders
  } catch (err: unknown) {
    appStore.showError((err as { message?: string })?.message || 'Failed to cancel order')
  }
}

async function copyText(val: string) {
  try {
    await navigator.clipboard.writeText(val)
    appStore.showSuccess(t('cryptoDeposit.copied'))
  } catch {
    appStore.showError('Clipboard unavailable')
  }
}

function shortHash(h: string): string {
  if (!h || h.length < 16) return h || '-'
  return `${h.slice(0, 10)}...${h.slice(-6)}`
}

function formatTime(iso?: string | null): string {
  if (!iso) return '-'
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString()
}

function networkDotClass(state?: DepositNetworkState): string {
  if (state === 'available') return 'bg-emerald-500'
  if (state === 'slow' || state === 'delayed') return 'bg-amber-500'
  if (state === 'paused' || state === 'stalled') return 'bg-red-500'
  return 'bg-gray-400'
}

function networkBadgeClass(state: DepositNetworkState): string {
  if (state === 'available') return 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
  if (state === 'slow' || state === 'delayed') return 'bg-amber-500/15 text-amber-700 dark:text-amber-300'
  if (state === 'paused' || state === 'stalled') return 'bg-red-500/15 text-red-700 dark:text-red-300'
  return 'bg-muted text-muted-foreground'
}

function depositStatusClass(status: string): string {
  if (status === 'credited' || status === 'paid') return 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
  if (status === 'provisional' || status === 'pending' || status === 'confirming') return 'bg-amber-500/15 text-amber-700 dark:text-amber-300'
  if (status === 'reverted' || status === 'revoked' || status === 'dead_letter') return 'bg-red-500/15 text-red-700 dark:text-red-300'
  return 'bg-muted text-muted-foreground'
}

function depositStatusLabel(status: string): string {
  const key = `cryptoDeposit.statuses.${status}`
  const translated = t(key)
  return translated === key ? status : translated
}

onMounted(() => {
  void loadAll()
})
</script>
