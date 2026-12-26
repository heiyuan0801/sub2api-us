<template>
  <AppLayout>
    <div class="mx-auto max-w-7xl space-y-6">
      <!-- Top Header & Security Actions -->
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 class="text-xl font-semibold text-foreground">{{ t('admin.crypto.title') }}</h1>
          <p class="mt-1 text-sm text-muted-foreground">{{ t('admin.crypto.description') }}</p>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <!-- 2FA Status Pill & Action -->
          <span
            v-if="hasGrant"
            class="inline-flex items-center gap-1.5 rounded-full bg-emerald-500/15 px-3 py-1 text-xs font-medium text-emerald-700 dark:text-emerald-300"
          >
            <ShieldCheck class="h-3.5 w-3.5" />
            {{ t('admin.crypto.security.verifiedBadge') }}
          </span>
          <button
            v-else-if="securityStatus?.enabled"
            type="button"
            class="btn btn-primary inline-flex items-center gap-1.5 text-xs"
            @click="showVerifyDialog = true"
          >
            <ShieldCheck class="h-3.5 w-3.5" />
            {{ t('admin.crypto.security.verifyBtn') }}
          </button>
          <button
            v-else-if="securityStatus?.can_setup"
            type="button"
            class="btn btn-primary inline-flex items-center gap-1.5 text-xs"
            @click="openSetupTotp"
          >
            <ShieldAlert class="h-3.5 w-3.5" />
            {{ t('admin.crypto.security.setupBtn') }}
          </button>

          <button
            type="button"
            class="btn btn-secondary inline-flex items-center gap-1.5 text-xs"
            :disabled="scanning"
            @click="handleRunScan"
          >
            <Radar class="h-3.5 w-3.5" />
            {{ t('admin.crypto.overview.runScan') }}
          </button>
          <button
            type="button"
            class="btn btn-secondary inline-flex items-center gap-1.5 text-xs"
            :disabled="loading"
            @click="loadOverview"
          >
            <RefreshCw class="h-3.5 w-3.5" :class="{ 'animate-spin': loading }" />
            {{ t('admin.crypto.refresh') }}
          </button>
        </div>
      </div>

      <!-- Error / Configuration Warning Banners -->
      <div
        v-if="loadError"
        class="rounded-lg border border-destructive/40 bg-destructive/10 px-4 py-3 text-sm text-destructive"
      >
        {{ loadError }}
      </div>
      <div
        v-else-if="securityStatus && !securityStatus.feature_enabled"
        class="rounded-lg border border-amber-500/40 bg-amber-500/10 px-4 py-3 text-xs text-amber-800 dark:text-amber-200"
      >
        {{ t('admin.crypto.security.totpKeyMissingBanner') }}
      </div>

      <!-- KPI Status Cards -->
      <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
        <div class="card p-4">
          <p class="text-xs text-muted-foreground">{{ t('admin.crypto.overview.channelStatus') }}</p>
          <p
            class="mt-1 text-lg font-semibold"
            :class="config?.enabled ? 'text-emerald-600 dark:text-emerald-400' : 'text-muted-foreground'"
          >
            {{ config?.enabled ? t('admin.crypto.overview.enabled') : t('admin.crypto.overview.disabled') }}
          </p>
        </div>

        <div class="card p-4">
          <p class="text-xs text-muted-foreground">{{ t('admin.crypto.overview.activeMode') }}</p>
          <p class="mt-1 text-base font-semibold text-foreground">{{ activeModeLabel }}</p>
        </div>

        <div class="card p-4">
          <p class="text-xs text-muted-foreground">{{ t('admin.crypto.overview.walletStatus') }}</p>
          <p class="mt-1 text-base font-semibold text-foreground">{{ walletStatusLabel }}</p>
        </div>

        <div class="card flex items-center justify-between gap-2 p-4">
          <div>
            <p class="text-xs text-muted-foreground">{{ t('admin.crypto.overview.poolFree') }}</p>
            <p class="mt-1 font-mono text-base font-semibold text-foreground">
              EVM {{ poolStatus?.free?.evm ?? 0 }}
              <span v-if="poolStatus?.free?.solana !== undefined" class="text-xs text-muted-foreground">/ SOL {{ poolStatus.free.solana }}</span>
            </p>
          </div>
          <button
            type="button"
            class="btn btn-secondary px-2 py-1 text-xs"
            :disabled="toppingUp"
            @click="handleTopUpPool"
          >
            {{ t('admin.crypto.overview.topUpPool') }}
          </button>
        </div>

        <div class="card p-4">
          <p class="text-xs text-muted-foreground">{{ t('admin.crypto.overview.ratePreview') }}</p>
          <p class="mt-1 font-mono text-base font-semibold text-foreground">
            1 USDT = ${{ effectiveRateLabel }}
          </p>
        </div>
      </div>

      <!-- Chain Scanner Health Strip -->
      <div v-if="chainReport && chainReport.chains.length > 0" class="card p-4">
        <p class="mb-3 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
          {{ t('admin.crypto.overview.chainsHealth') }}
        </p>
        <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
          <div
            v-for="ch in chainReport.chains.filter(c => c.enabled)"
            :key="ch.chain"
            class="rounded-lg border border-border bg-muted/20 p-3 text-xs"
          >
            <div class="flex items-center justify-between">
              <span class="font-semibold uppercase text-foreground">{{ ch.chain }}</span>
              <span class="rounded-full px-2 py-0.5 text-[11px] font-medium" :class="chainStateClass(ch.state)">
                {{ ch.state }}
              </span>
            </div>
            <div class="mt-2 flex justify-between font-mono text-[11px] text-muted-foreground">
              <span>{{ t('admin.crypto.overview.cursorBlock') }}: {{ ch.cursor ?? '-' }}</span>
              <span>{{ t('admin.crypto.overview.lagBlocks') }}: {{ ch.unscanned ?? 0 }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Tab Bar -->
      <div class="flex flex-wrap gap-1 rounded-lg bg-muted p-1">
        <button
          v-for="tab in tabs"
          :key="tab.key"
          type="button"
          class="rounded-md px-3.5 py-2 text-xs font-medium transition-all sm:text-sm"
          :class="activeTab === tab.key ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground hover:text-foreground'"
          @click="activeTab = tab.key"
        >
          {{ tab.label }}
        </button>
      </div>

      <!-- Active Tab Panel -->
      <CryptoConfigTab
        v-if="activeTab === 'config'"
        :config="config"
        :forwarder-status="forwarderStatus"
        :saving="savingConfig"
        :loading-private="loadingPrivate"
        :verification="currentVerification"
        @save="handleSaveConfig"
        @load-private="handleLoadPrivateConfig"
        @require-2fa="promptFor2FA"
      />
      <CryptoWalletTab
        v-else-if="activeTab === 'wallet'"
        :config="config"
        :wallet-status="walletStatus"
        :signer-status="signerStatus"
        :hot-balances="hotBalances"
        :hot-address="hotAddress"
        :verification="currentVerification"
        @refresh="loadOverview"
        @require-2fa="promptFor2FA"
      />
      <CryptoDepositsTab
        v-else-if="activeTab === 'deposits'"
        :verification="currentVerification"
        @require-2fa="promptFor2FA"
      />
      <CryptoSharedOrdersTab
        v-else-if="activeTab === 'sharedOrders'"
        :verification="currentVerification"
        @require-2fa="promptFor2FA"
      />
      <CryptoSweepTab
        v-else-if="activeTab === 'sweep'"
        :verification="currentVerification"
        @require-2fa="promptFor2FA"
      />
    </div>

    <!-- 2FA Verification Dialog -->
    <BaseDialog :show="showVerifyDialog" :title="t('admin.crypto.security.verifyTitle')" width="narrow" @close="showVerifyDialog = false">
      <div class="space-y-3">
        <p class="text-xs text-muted-foreground">{{ t('admin.crypto.security.verifyDesc') }}</p>
        <div>
          <label class="mb-1 block text-xs font-medium text-muted-foreground">{{ t('admin.crypto.security.codeLabel') }}</label>
          <input
            v-model.trim="verifyTotpCode"
            type="text"
            inputmode="numeric"
            maxlength="6"
            class="input w-full font-mono text-center text-base tracking-widest"
            :placeholder="t('admin.crypto.security.codePlaceholder')"
            @keyup.enter="handleVerify2FA"
          />
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary text-xs" @click="showVerifyDialog = false">{{ t('admin.crypto.common.cancel') }}</button>
          <button
            type="button"
            class="btn btn-primary text-xs"
            :disabled="verifying2FA || verifyTotpCode.length !== 6"
            @click="handleVerify2FA"
          >
            {{ t('admin.crypto.common.confirm') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- TOTP Setup Dialog -->
    <BaseDialog :show="showSetupTotpDialog" :title="t('admin.crypto.security.setupTitle')" width="narrow" @close="showSetupTotpDialog = false">
      <div v-if="totpSetupData" class="space-y-3 text-center">
        <p class="text-left text-xs text-muted-foreground">{{ t('admin.crypto.security.setupDesc') }}</p>
        <img v-if="totpQrDataUrl" :src="totpQrDataUrl" alt="TOTP QR" class="mx-auto h-44 w-44 rounded border border-border bg-white p-2" />
        <div class="rounded bg-muted/50 px-3 py-2 text-left">
          <span class="block text-[11px] text-muted-foreground">{{ t('admin.crypto.security.secretLabel') }}</span>
          <code class="break-all font-mono text-xs text-foreground">{{ totpSetupData.secret }}</code>
        </div>
        <input
          v-model.trim="setupTotpCode"
          type="text"
          inputmode="numeric"
          maxlength="6"
          class="input w-full font-mono text-center text-base tracking-widest"
          :placeholder="t('admin.crypto.security.codePlaceholder')"
        />
      </div>
      <template #footer>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary text-xs" @click="showSetupTotpDialog = false">{{ t('admin.crypto.common.cancel') }}</button>
          <button
            type="button"
            class="btn btn-primary text-xs"
            :disabled="enablingTotp || setupTotpCode.length !== 6"
            @click="handleEnableTotp"
          >
            {{ t('admin.crypto.security.enableBtn') }}
          </button>
        </div>
      </template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import QRCode from 'qrcode'
import { Radar, RefreshCw, ShieldAlert, ShieldCheck } from '@lucide/vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import CryptoConfigTab from '@/components/admin/crypto/CryptoConfigTab.vue'
import CryptoWalletTab from '@/components/admin/crypto/CryptoWalletTab.vue'
import CryptoDepositsTab from '@/components/admin/crypto/CryptoDepositsTab.vue'
import CryptoSharedOrdersTab from '@/components/admin/crypto/CryptoSharedOrdersTab.vue'
import CryptoSweepTab from '@/components/admin/crypto/CryptoSweepTab.vue'
import { useAppStore } from '@/stores/app'
import {
  clearCryptoGrant,
  cryptoGrantExpiresAt,
  currentCryptoSession,
  getCryptoAuthErrorKind,
  getCryptoGrant,
  retainCryptoGrant,
} from '@/composables/cryptoGrant'
import {
  enableCryptoSecurity,
  getChainStatus,
  getCryptoConfig,
  getCryptoConfigPrivate,
  getCryptoCreditRate,
  getCryptoSecurityStatus,
  getEVMForwarderStatus,
  getHotWalletAddress,
  getHotWalletStatus,
  getPoolStatus,
  getWalletStatus,
  runCryptoScan,
  setupCryptoSecurity,
  topUpAddressPool,
  updateCryptoConfig,
  verifyCryptoSecurity,
  type ChainState,
  type ChainStatusReport,
  type CryptoConfig,
  type CryptoConfigPatch,
  type CryptoCreditRatePreview,
  type CryptoSecuritySetup,
  type CryptoSecurityStatus,
  type CryptoVerification,
  type EVMForwarderStatus,
  type HotWalletAddress,
  type HotWalletStatus,
  type PoolStatus,
  type WalletStatus,
} from '@/api/admin/crypto'
import { getSignerShardStatus, type SignerShardStatus } from '@/api/admin/cryptoSigner'

type AdminCryptoTab = 'config' | 'wallet' | 'deposits' | 'sharedOrders' | 'sweep'

const { t } = useI18n()
const appStore = useAppStore()

const activeTab = ref<AdminCryptoTab>('config')
const loading = ref(false)
const loadError = ref('')
const savingConfig = ref(false)
const loadingPrivate = ref(false)
const scanning = ref(false)
const toppingUp = ref(false)

const securityStatus = ref<CryptoSecurityStatus | null>(null)
const config = ref<CryptoConfig | null>(null)
const ratePreview = ref<CryptoCreditRatePreview | null>(null)
const walletStatus = ref<WalletStatus | null>(null)
const signerStatus = ref<SignerShardStatus | null>(null)
const forwarderStatus = ref<EVMForwarderStatus | null>(null)
const poolStatus = ref<PoolStatus | null>(null)
const chainReport = ref<ChainStatusReport | null>(null)
const hotBalances = ref<HotWalletStatus[]>([])
const hotAddress = ref<HotWalletAddress | null>(null)

const showVerifyDialog = ref(false)
const verifyTotpCode = ref('')
const verifying2FA = ref(false)

const showSetupTotpDialog = ref(false)
const totpSetupData = ref<CryptoSecuritySetup | null>(null)
const totpQrDataUrl = ref('')
const setupTotpCode = ref('')
const enablingTotp = ref(false)

const tabs = computed(() => [
  { key: 'config' as const, label: t('admin.crypto.tabs.config') },
  { key: 'wallet' as const, label: t('admin.crypto.tabs.wallet') },
  { key: 'deposits' as const, label: t('admin.crypto.tabs.deposits') },
  { key: 'sharedOrders' as const, label: t('admin.crypto.tabs.sharedOrders') },
  { key: 'sweep' as const, label: t('admin.crypto.tabs.sweep') },
])

const hasGrant = computed(() => cryptoGrantExpiresAt.value > Date.now() && !!getCryptoGrant())
const currentVerification = computed<CryptoVerification | undefined>(() => {
  const credential = getCryptoGrant()
  return credential ? { credential } : undefined
})

const activeModeLabel = computed(() => {
  if (config.value?.evm_forwarder?.enabled) return t('admin.crypto.overview.mode3')
  if (config.value?.shared_address?.enabled) return t('admin.crypto.overview.mode2')
  return t('admin.crypto.overview.mode1')
})

const walletStatusLabel = computed(() => {
  if (!walletStatus.value?.configured) return t('admin.crypto.overview.walletUnconfigured')
  if (signerStatus.value?.locked) return t('admin.crypto.overview.walletLocked')
  return t('admin.crypto.overview.walletReady')
})

const effectiveRateLabel = computed(() => {
  const r = ratePreview.value?.effective_rate ?? config.value?.credit_multiplier ?? 1
  return Number(r).toFixed(4).replace(/\.?0+$/, '') || '1'
})

function extractErrorMessage(err: unknown): string {
  if (!err || typeof err !== 'object') return ''
  const e = err as { message?: string; reason?: string; code?: string | number }
  const msg = typeof e.message === 'string' ? e.message.trim() : ''
  const tag = typeof e.reason === 'string' && e.reason ? e.reason : (typeof e.code === 'string' ? e.code : '')
  if (msg && tag && !msg.includes(tag)) return `${msg} (${tag})`
  return msg || tag
}

function promptFor2FA(err?: unknown) {
  const kind = getCryptoAuthErrorKind(err)
  if (kind) clearCryptoGrant()
  if (kind === 'setup' || (!securityStatus.value?.enabled && securityStatus.value?.can_setup)) {
    void openSetupTotp()
    return
  }
  showVerifyDialog.value = true
}

function handleSensitiveError(err: unknown, fallbackMessage: string) {
  if (getCryptoAuthErrorKind(err)) {
    promptFor2FA(err)
    return
  }
  appStore.showError((err as { message?: string })?.message || fallbackMessage)
}

async function loadOverview() {
  loading.value = true
  loadError.value = ''
  try {
    let firstErr: unknown = null
    const captureErr = (err: unknown) => {
      if (!firstErr) firstErr = err
      return null
    }
    const [sec, cfg, rate, wallet, signer, fwd, pool, chains, hotBal, hotAddr] = await Promise.all([
      getCryptoSecurityStatus().catch(captureErr),
      getCryptoConfig().catch(captureErr),
      getCryptoCreditRate().catch(() => null),
      getWalletStatus().catch(() => null),
      getSignerShardStatus().catch(() => null),
      getEVMForwarderStatus().catch(() => null),
      getPoolStatus().catch(() => null),
      getChainStatus().catch(() => null),
      getHotWalletStatus().catch(() => [] as HotWalletStatus[]),
      getHotWalletAddress().catch(() => null),
    ])
    securityStatus.value = sec
    config.value = cfg
    ratePreview.value = rate
    walletStatus.value = wallet
    signerStatus.value = signer
    forwarderStatus.value = fwd
    poolStatus.value = pool
    chainReport.value = chains
    hotBalances.value = hotBal
    hotAddress.value = hotAddr
    if (!sec && !cfg && firstErr) {
      loadError.value = extractErrorMessage(firstErr) || t('admin.crypto.loadFailed')
    }
  } finally {
    loading.value = false
  }
}

async function handleVerify2FA() {
  verifying2FA.value = true
  const session = currentCryptoSession()
  const startedAt = Date.now()
  try {
    const grant = await verifyCryptoSecurity(verifyTotpCode.value)
    retainCryptoGrant(grant, session, startedAt)
    verifyTotpCode.value = ''
    showVerifyDialog.value = false
    appStore.showSuccess(t('admin.crypto.security.verifySuccess'))
  } catch (err: unknown) {
    appStore.showError((err as { message?: string })?.message || t('admin.crypto.security.verifyFailed'))
  } finally {
    verifying2FA.value = false
  }
}

async function openSetupTotp() {
  try {
    const data = await setupCryptoSecurity()
    totpSetupData.value = data
    totpQrDataUrl.value = await QRCode.toDataURL(data.qr_code_url, { width: 200, margin: 1 })
    setupTotpCode.value = ''
    showSetupTotpDialog.value = true
  } catch (err: unknown) {
    appStore.showError((err as { message?: string })?.message || 'Setup TOTP failed')
  }
}

async function handleEnableTotp() {
  if (!totpSetupData.value) return
  enablingTotp.value = true
  try {
    await enableCryptoSecurity(setupTotpCode.value, totpSetupData.value.setup_token)
    showSetupTotpDialog.value = false
    totpSetupData.value = null
    setupTotpCode.value = ''
    appStore.showSuccess(t('admin.crypto.security.setupSuccess'))
    await loadOverview()
  } catch (err: unknown) {
    appStore.showError((err as { message?: string })?.message || 'Enable TOTP failed')
  } finally {
    enablingTotp.value = false
  }
}

async function handleLoadPrivateConfig() {
  if (!currentVerification.value) {
    promptFor2FA()
    return
  }
  loadingPrivate.value = true
  try {
    config.value = await getCryptoConfigPrivate(currentVerification.value)
    appStore.showSuccess(t('admin.crypto.security.privateLoaded'))
  } catch (err: unknown) {
    handleSensitiveError(err, t('admin.crypto.loadFailed'))
  } finally {
    loadingPrivate.value = false
  }
}

async function handleSaveConfig(patch: CryptoConfigPatch) {
  savingConfig.value = true
  try {
    const res = await updateCryptoConfig(patch, currentVerification.value)
    appStore.showSuccess(res.applied ? t('admin.crypto.saved') : t('admin.crypto.savedDeferred'))
    await loadOverview()
  } catch (err: unknown) {
    handleSensitiveError(err, 'Failed to save config')
  } finally {
    savingConfig.value = false
  }
}

async function handleRunScan() {
  scanning.value = true
  try {
    await runCryptoScan(0)
    appStore.showSuccess(t('admin.crypto.overview.scanStarted'))
    await loadOverview()
  } catch (err: unknown) {
    appStore.showError((err as { message?: string })?.message || 'Scan failed')
  } finally {
    scanning.value = false
  }
}

async function handleTopUpPool() {
  if (!currentVerification.value) {
    promptFor2FA()
    return
  }
  toppingUp.value = true
  try {
    poolStatus.value = await topUpAddressPool(200, currentVerification.value)
    appStore.showSuccess(t('admin.crypto.overview.topUpSuccess'))
  } catch (err: unknown) {
    handleSensitiveError(err, 'Top-up failed')
  } finally {
    toppingUp.value = false
  }
}

function chainStateClass(state: ChainState): string {
  if (state === 'synced') return 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
  if (state === 'catching_up') return 'bg-amber-500/15 text-amber-700 dark:text-amber-300'
  if (state === 'error' || state === 'stalled') return 'bg-red-500/15 text-red-700 dark:text-red-300'
  return 'bg-muted text-muted-foreground'
}

onMounted(() => {
  void loadOverview()
})
</script>
