<template>
  <div class="space-y-6">
    <!-- Wallet Initialization & Hot Wallet -->
    <section class="card space-y-4 p-5">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h3 class="text-base font-semibold text-foreground">{{ t('admin.crypto.wallet.statusTitle') }}</h3>
          <p class="mt-0.5 text-xs text-muted-foreground">
            Hot EVM: <code class="font-mono">{{ hotAddress?.evm || '-' }}</code>
            <span v-if="hotAddress?.solana"> · Hot Solana: <code class="font-mono">{{ hotAddress.solana }}</code></span>
          </p>
        </div>
        <div class="flex flex-wrap gap-2">
          <button
            v-if="!walletStatus?.configured"
            type="button"
            class="btn btn-primary text-xs"
            :disabled="initializing"
            @click="openInitWalletDialog"
          >
            {{ t('admin.crypto.wallet.initWallet') }}
          </button>
          <button
            v-if="walletStatus?.configured"
            type="button"
            class="btn btn-secondary text-xs text-destructive"
            :disabled="exporting"
            @click="handleExportMnemonics"
          >
            {{ t('admin.crypto.wallet.exportMnemonicsBtn') }}
          </button>
        </div>
      </div>

      <!-- Hot Wallet Balances -->
      <div v-if="hotBalances.length > 0" class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <div v-for="hb in hotBalances" :key="hb.chain" class="rounded-lg border border-border bg-muted/30 p-3">
          <div class="flex items-center justify-between">
            <span class="text-xs font-semibold uppercase text-foreground">{{ hb.chain }}</span>
            <span class="text-xs font-mono font-medium text-foreground">{{ hb.balance }} {{ hb.symbol }}</span>
          </div>
          <p class="mt-1 truncate font-mono text-[11px] text-muted-foreground">{{ hb.address }}</p>
        </div>
      </div>

      <!-- Import Hot Gas Wallet Mnemonic -->
      <div class="border-t border-border pt-4">
        <h4 class="text-sm font-medium text-foreground">{{ t('admin.crypto.wallet.importHotTitle') }}</h4>
        <p class="mt-0.5 text-xs text-muted-foreground">{{ t('admin.crypto.wallet.importHotDesc') }}</p>
        <div class="mt-2.5 flex flex-col gap-2 sm:flex-row">
          <input
            v-model.trim="hotMnemonicInput"
            type="password"
            autocomplete="off"
            class="input min-w-0 flex-1 font-mono text-xs"
            :placeholder="t('admin.crypto.wallet.mnemonicPlaceholder')"
          />
          <button
            type="button"
            class="btn btn-secondary shrink-0 text-xs"
            :disabled="!hotMnemonicInput || importingHot"
            @click="handleImportHotMnemonic"
          >
            {{ t('admin.crypto.wallet.importHotBtn') }}
          </button>
        </div>
      </div>
    </section>

    <!-- Shamir 2-of-3 Signer Shards (Vault V3) -->
    <section class="card space-y-4 border-amber-500/30 p-5">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h3 class="text-base font-semibold text-foreground">{{ t('admin.crypto.wallet.shardTitle') }}</h3>
          <p class="mt-1 text-xs text-muted-foreground">{{ t('admin.crypto.wallet.shardDesc') }}</p>
        </div>
        <span
          class="rounded-full px-2.5 py-0.5 text-xs font-medium"
          :class="signerStatus?.configured
            ? (signerStatus.locked ? 'bg-amber-500/15 text-amber-700 dark:text-amber-300' : 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300')
            : 'bg-muted text-muted-foreground'"
        >
          <template v-if="!signerStatus?.configured">{{ t('admin.crypto.wallet.shardNotConfigured') }}</template>
          <template v-else-if="signerStatus.locked">{{ t('admin.crypto.wallet.shardLocked') }}</template>
          <template v-else>{{ t('admin.crypto.wallet.shardUnlocked') }}</template>
        </span>
      </div>

      <div class="flex flex-wrap gap-2">
        <button
          v-if="!signerStatus?.configured"
          type="button"
          class="btn btn-primary text-xs"
          @click="openSetupShardsDialog"
        >
          {{ t('admin.crypto.wallet.setupShardsBtn') }}
        </button>
        <button
          v-if="signerStatus?.configured && signerStatus.locked"
          type="button"
          class="btn btn-primary text-xs"
          @click="showUnlockDialog = true"
        >
          {{ t('admin.crypto.wallet.unlockShardsBtn') }}
        </button>
      </div>
    </section>

    <!-- Audited Pinned Sweep Destination -->
    <section class="card space-y-4 p-5">
      <h3 class="text-base font-semibold text-foreground">{{ t('admin.crypto.wallet.sweepDestTitle') }}</h3>
      <div class="grid gap-3 md:grid-cols-2">
        <div>
          <label class="mb-1 block text-xs text-muted-foreground">{{ t('admin.crypto.wallet.sweepDestEvm') }}</label>
          <input v-model.trim="destForm.evm" type="text" class="input w-full font-mono text-xs" placeholder="0x..." />
        </div>
        <div>
          <label class="mb-1 block text-xs text-muted-foreground">{{ t('admin.crypto.wallet.sweepDestSolana') }}</label>
          <input v-model.trim="destForm.solana" type="text" class="input w-full font-mono text-xs" />
        </div>
        <div>
          <label class="mb-1 block text-xs text-muted-foreground">{{ t('admin.crypto.wallet.riskPhraseLabel') }}</label>
          <input v-model.trim="destForm.riskPhrase" type="text" class="input w-full text-xs" :placeholder="riskPhraseHint" />
        </div>
        <div>
          <label class="mb-1 block text-xs text-muted-foreground">{{ t('admin.crypto.wallet.totpCodeLabel') }}</label>
          <input v-model.trim="destForm.totpCode" type="text" maxlength="6" class="input w-full font-mono text-xs" placeholder="123456" />
        </div>
      </div>
      <div class="flex justify-end">
        <button
          type="button"
          class="btn btn-secondary text-xs"
          :disabled="savingDest || !destForm.totpCode || !destForm.riskPhrase"
          @click="handleUpdateSweepDestination"
        >
          {{ t('admin.crypto.wallet.sweepDestBtn') }}
        </button>
      </div>
    </section>

    <!-- Shamir 2-of-3 Setup Dialog -->
    <BaseDialog :show="showSetupShardsDialog" :title="t('admin.crypto.wallet.setupShardsBtn')" width="wide" @close="closeSetupShardsDialog">
      <div class="space-y-4 text-sm">
        <div v-if="generatedShares" class="space-y-3">
          <div class="rounded-lg border border-amber-500/40 bg-amber-50/70 p-3 text-xs text-amber-900 dark:bg-amber-500/10 dark:text-amber-200">
            {{ t('admin.crypto.wallet.setupShardsSuccess') }}
          </div>
          <div>
            <label class="mb-1 block text-xs font-medium text-muted-foreground">{{ t('admin.crypto.wallet.shareBLabel') }}</label>
            <textarea :value="generatedShares.shareB" readonly rows="2" class="input w-full font-mono text-xs"></textarea>
          </div>
          <div>
            <label class="mb-1 block text-xs font-medium text-muted-foreground">{{ t('admin.crypto.wallet.shareCLabel') }}</label>
            <textarea :value="generatedShares.shareC" readonly rows="2" class="input w-full font-mono text-xs"></textarea>
          </div>
          <button type="button" class="btn btn-secondary text-xs" @click="downloadGeneratedShares">
            {{ t('admin.crypto.wallet.downloadSharesBtn') }}
          </button>
        </div>

        <div v-else class="space-y-3">
          <ul v-if="riskNoticePoints.length > 0" class="list-disc space-y-1 pl-5 text-xs text-muted-foreground">
            <li v-for="(pt, idx) in riskNoticePoints" :key="idx">{{ pt }}</li>
          </ul>
          <div>
            <label class="mb-1 block text-xs text-muted-foreground">{{ t('admin.crypto.wallet.riskPhraseLabel') }}: <strong class="text-foreground">{{ riskPhraseHint }}</strong></label>
            <input v-model.trim="shardSetupForm.riskPhrase" type="text" class="input w-full text-sm" :placeholder="riskPhraseHint" />
          </div>
          <div>
            <label class="mb-1 block text-xs text-muted-foreground">{{ t('admin.crypto.wallet.totpCodeLabel') }}</label>
            <input v-model.trim="shardSetupForm.totpCode" type="text" maxlength="6" class="input w-full font-mono text-sm" placeholder="123456" />
          </div>
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary text-xs" @click="closeSetupShardsDialog">{{ t('admin.crypto.common.close') }}</button>
          <button
            v-if="!generatedShares"
            type="button"
            class="btn btn-primary text-xs"
            :disabled="settingUpShards || !shardSetupForm.totpCode || !shardSetupForm.riskPhrase"
            @click="handleSetupShards"
          >
            {{ t('admin.crypto.common.confirm') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Unlock Signer Dialog -->
    <BaseDialog :show="showUnlockDialog" :title="t('admin.crypto.wallet.unlockShardsBtn')" width="normal" @close="showUnlockDialog = false">
      <div class="space-y-3">
        <div>
          <label class="mb-1 block text-xs text-muted-foreground">{{ t('admin.crypto.wallet.recoveryShareLabel') }}</label>
          <textarea
            v-model.trim="unlockForm.share"
            rows="3"
            class="input w-full font-mono text-xs"
            :placeholder="t('admin.crypto.wallet.recoverySharePlaceholder')"
          ></textarea>
        </div>
        <div>
          <label class="mb-1 block text-xs text-muted-foreground">{{ t('admin.crypto.wallet.totpCodeLabel') }}</label>
          <input v-model.trim="unlockForm.totpCode" type="text" maxlength="6" class="input w-full font-mono text-sm" placeholder="123456" />
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary text-xs" @click="showUnlockDialog = false">{{ t('admin.crypto.common.cancel') }}</button>
          <button
            type="button"
            class="btn btn-primary text-xs"
            :disabled="unlocking || !unlockForm.share || !unlockForm.totpCode"
            @click="handleUnlockSigner"
          >
            {{ t('admin.crypto.common.confirm') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Initialize Wallet Dialog (Two Independent BIP-39 Seeds) -->
    <BaseDialog :show="showInitWalletDialog" :title="t('admin.crypto.wallet.initDialogTitle')" width="normal" @close="closeInitWalletDialog">
      <div class="space-y-3">
        <p class="text-xs text-muted-foreground">{{ t('admin.crypto.wallet.initDialogDesc') }}</p>
        <div>
          <label class="mb-1 block text-xs font-medium text-muted-foreground">{{ t('admin.crypto.wallet.depositMnemonicLabel') }}</label>
          <textarea
            v-model.trim="initWalletForm.depositMnemonic"
            rows="2"
            autocomplete="off"
            class="input w-full font-mono text-xs"
            :placeholder="t('admin.crypto.wallet.mnemonicPlaceholder')"
          ></textarea>
        </div>
        <div>
          <label class="mb-1 block text-xs font-medium text-muted-foreground">{{ t('admin.crypto.wallet.hotMnemonicLabel') }}</label>
          <textarea
            v-model.trim="initWalletForm.hotMnemonic"
            rows="2"
            autocomplete="off"
            class="input w-full font-mono text-xs"
            :placeholder="t('admin.crypto.wallet.mnemonicPlaceholder')"
          ></textarea>
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary text-xs" @click="closeInitWalletDialog">{{ t('admin.crypto.common.cancel') }}</button>
          <button
            type="button"
            class="btn btn-primary text-xs"
            :disabled="initializing || !initWalletForm.depositMnemonic || !initWalletForm.hotMnemonic"
            @click="handleInitializeWallet"
          >
            {{ t('admin.crypto.common.confirm') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Export Mnemonics Recovery Share Dialog (Vault V3 Locked) -->
    <BaseDialog :show="showExportShareDialog" :title="t('admin.crypto.wallet.exportMnemonicsBtn')" width="normal" @close="closeExportShareDialog">
      <div class="space-y-3">
        <p class="text-xs text-muted-foreground">{{ t('admin.crypto.wallet.exportSharePromptDesc') }}</p>
        <div>
          <label class="mb-1 block text-xs text-muted-foreground">{{ t('admin.crypto.wallet.recoveryShareLabel') }}</label>
          <textarea
            v-model.trim="exportShareInput"
            rows="3"
            class="input w-full font-mono text-xs"
            :placeholder="t('admin.crypto.wallet.recoverySharePlaceholder')"
          ></textarea>
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary text-xs" @click="closeExportShareDialog">{{ t('admin.crypto.common.cancel') }}</button>
          <button
            type="button"
            class="btn btn-primary text-xs"
            :disabled="exporting || !exportShareInput"
            @click="submitExportWithShare"
          >
            {{ t('admin.crypto.common.confirm') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Exported Mnemonics Dialog -->
    <BaseDialog :show="!!exportedMnemonics" :title="t('admin.crypto.wallet.exportMnemonicsTitle')" width="normal" @close="exportedMnemonics = null">
      <div v-if="exportedMnemonics" class="space-y-3 text-xs">
        <div>
          <span class="font-medium text-muted-foreground">Deposit HD Mnemonic</span>
          <textarea :value="exportedMnemonics.deposit_mnemonic" readonly rows="2" class="input mt-1 w-full font-mono text-xs"></textarea>
        </div>
        <div v-if="exportedMnemonics.hot_mnemonic">
          <span class="font-medium text-muted-foreground">Hot Gas Wallet Mnemonic</span>
          <textarea :value="exportedMnemonics.hot_mnemonic" readonly rows="2" class="input mt-1 w-full font-mono text-xs"></textarea>
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end">
          <button type="button" class="btn btn-primary text-xs" @click="exportedMnemonics = null">{{ t('admin.crypto.common.close') }}</button>
        </div>
      </template>
    </BaseDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { useAppStore } from '@/stores/app'
import { getCryptoAuthErrorKind } from '@/composables/cryptoGrant'
import {
  exportWalletMnemonics,
  importHotMnemonic,
  initializeWallet,
  type CryptoConfig,
  type CryptoMnemonicExport,
  type CryptoVerification,
  type HotWalletAddress,
  type HotWalletStatus,
  type WalletStatus,
} from '@/api/admin/crypto'
import {
  getSignerRiskNotice,
  setupSignerShards,
  unlockSignerWithShare,
  updateSweepDestination,
  type SignerRiskNotice,
  type SignerShardStatus,
} from '@/api/admin/cryptoSigner'
import { getSignerCrypto } from '@/utils/signer/cryptoProvider'
import {
  buildSignerSetupPayload,
  generateSignerShardSet,
  shareTextForSlot,
  wipeSignerShardSet,
} from '@/utils/signer/material'
import { downloadTextFile } from '@/utils/signer/download'

const props = defineProps<{
  config: CryptoConfig | null
  walletStatus: WalletStatus | null
  signerStatus: SignerShardStatus | null
  hotBalances: HotWalletStatus[]
  hotAddress: HotWalletAddress | null
  verification: CryptoVerification | undefined
}>()

const emit = defineEmits<{
  (e: 'refresh'): void
  (e: 'require-2fa', err?: unknown): void
}>()

const { t, locale } = useI18n()
const appStore = useAppStore()

const initializing = ref(false)
const showInitWalletDialog = ref(false)
const initWalletForm = reactive({ depositMnemonic: '', hotMnemonic: '' })
const importingHot = ref(false)
const exporting = ref(false)
const showExportShareDialog = ref(false)
const exportShareInput = ref('')
const hotMnemonicInput = ref('')
const exportedMnemonics = ref<CryptoMnemonicExport | null>(null)

const riskNotice = ref<SignerRiskNotice | null>(null)
const showSetupShardsDialog = ref(false)
const settingUpShards = ref(false)
const generatedShares = ref<{ shareB: string; shareC: string } | null>(null)
const shardSetupForm = reactive({ riskPhrase: '', totpCode: '' })

const showUnlockDialog = ref(false)
const unlocking = ref(false)
const unlockForm = reactive({ share: '', totpCode: '' })

const savingDest = ref(false)
const destForm = reactive({
  evm: '',
  solana: '',
  riskPhrase: '',
  totpCode: '',
})

watch(
  () => props.config,
  (cfg) => {
    if (!cfg) return
    destForm.evm = cfg.hot_wallet_evm || ''
    destForm.solana = cfg.hot_wallet_solana || ''
  },
  { immediate: true }
)

const isZh = computed(() => String(locale.value || '').toLowerCase().startsWith('zh'))
const riskNoticePoints = computed(() => (riskNotice.value ? (isZh.value ? riskNotice.value.points.zh : riskNotice.value.points.en) : []))
const riskPhraseHint = computed(() => (riskNotice.value ? (isZh.value ? riskNotice.value.phrases.zh : riskNotice.value.phrases.en) : ''))

async function ensureRiskNotice() {
  if (!riskNotice.value) {
    try {
      riskNotice.value = await getSignerRiskNotice()
    } catch {
      // ignore
    }
  }
}

async function openSetupShardsDialog() {
  await ensureRiskNotice()
  generatedShares.value = null
  shardSetupForm.riskPhrase = ''
  shardSetupForm.totpCode = ''
  showSetupShardsDialog.value = true
}

function closeSetupShardsDialog() {
  showSetupShardsDialog.value = false
  generatedShares.value = null
}

function openInitWalletDialog() {
  if (!props.verification) {
    emit('require-2fa')
    return
  }
  initWalletForm.depositMnemonic = ''
  initWalletForm.hotMnemonic = ''
  showInitWalletDialog.value = true
}

function closeInitWalletDialog() {
  showInitWalletDialog.value = false
  initWalletForm.depositMnemonic = ''
  initWalletForm.hotMnemonic = ''
}

function closeExportShareDialog() {
  showExportShareDialog.value = false
  exportShareInput.value = ''
}

async function handleInitializeWallet() {
  if (!props.verification) {
    emit('require-2fa')
    return
  }
  const deposit = initWalletForm.depositMnemonic.trim()
  const hot = initWalletForm.hotMnemonic.trim()
  if (!deposit || !hot) return
  if (deposit.replace(/\s+/g, ' ').toLowerCase() === hot.replace(/\s+/g, ' ').toLowerCase()) {
    appStore.showError(t('admin.crypto.wallet.distinctMnemonicError'))
    return
  }
  initializing.value = true
  try {
    await initializeWallet(deposit, hot, props.verification)
    closeInitWalletDialog()
    appStore.showSuccess(t('admin.crypto.wallet.initSuccess'))
    emit('refresh')
  } catch (err: unknown) {
    if (getCryptoAuthErrorKind(err)) {
      emit('require-2fa', err)
    } else {
      appStore.showError((err as { message?: string })?.message || 'Wallet init failed')
    }
  } finally {
    initializing.value = false
  }
}

async function handleImportHotMnemonic() {
  if (!props.verification) {
    emit('require-2fa')
    return
  }
  importingHot.value = true
  try {
    await importHotMnemonic(hotMnemonicInput.value, props.verification)
    hotMnemonicInput.value = ''
    appStore.showSuccess(t('admin.crypto.wallet.importHotSuccess'))
    emit('refresh')
  } catch (err: unknown) {
    if (getCryptoAuthErrorKind(err)) {
      emit('require-2fa', err)
    } else {
      appStore.showError((err as { message?: string })?.message || 'Import failed')
    }
  } finally {
    importingHot.value = false
  }
}

async function handleExportMnemonics() {
  if (!props.verification) {
    emit('require-2fa')
    return
  }
  if (props.signerStatus?.configured && props.signerStatus.locked) {
    exportShareInput.value = ''
    showExportShareDialog.value = true
    return
  }
  exporting.value = true
  try {
    exportedMnemonics.value = await exportWalletMnemonics(props.verification)
  } catch (err: unknown) {
    if (getCryptoAuthErrorKind(err)) {
      emit('require-2fa', err)
    } else {
      appStore.showError((err as { message?: string })?.message || 'Export failed')
    }
  } finally {
    exporting.value = false
  }
}

async function submitExportWithShare() {
  if (!props.verification) {
    emit('require-2fa')
    return
  }
  const share = exportShareInput.value.trim()
  if (!share) return
  exporting.value = true
  try {
    exportedMnemonics.value = await exportWalletMnemonics(props.verification, share)
    closeExportShareDialog()
  } catch (err: unknown) {
    if (getCryptoAuthErrorKind(err)) {
      emit('require-2fa', err)
    } else {
      appStore.showError((err as { message?: string })?.message || 'Export failed')
    }
  } finally {
    exporting.value = false
  }
}

async function handleSetupShards() {
  settingUpShards.value = true
  let shardSet: Awaited<ReturnType<typeof generateSignerShardSet>> | null = null
  try {
    const crypto = getSignerCrypto()
    shardSet = await generateSignerShardSet(crypto)
    const payload = await buildSignerSetupPayload(crypto, {
      dataKey: shardSet.dataKey,
      shareA: shareTextForSlot(shardSet, 'A'),
      confirmShare: shareTextForSlot(shardSet, 'B'),
      commitment: shardSet.commitment,
      totpCode: shardSetupForm.totpCode,
      riskPhrase: shardSetupForm.riskPhrase,
    })
    await setupSignerShards({
      totp_code: payload.totp_code,
      risk_phrase: payload.risk_phrase,
      data_key: payload.data_key,
      share_a: payload.share_a,
      confirm_share: payload.confirm_share,
      dk_commitment: payload.dk_commitment,
    })
    generatedShares.value = {
      shareB: shareTextForSlot(shardSet, 'B'),
      shareC: shareTextForSlot(shardSet, 'C'),
    }
    appStore.showSuccess(t('admin.crypto.wallet.setupShardsSuccess'))
    emit('refresh')
  } catch (err: unknown) {
    appStore.showError((err as { message?: string })?.message || 'Signer setup failed')
  } finally {
    if (shardSet) wipeSignerShardSet(shardSet)
    settingUpShards.value = false
  }
}

function downloadGeneratedShares() {
  if (!generatedShares.value) return
  const content = [
    '# Sub2API Crypto Wallet Recovery Shares (2-of-3 Shamir)',
    '# Keep Share B and Share C in separate offline locations.',
    '',
    `SHARE_B=${generatedShares.value.shareB}`,
    `SHARE_C=${generatedShares.value.shareC}`,
    '',
  ].join('\n')
  downloadTextFile(content, `sub2api-signer-recovery-shares-${new Date().toISOString().slice(0, 10)}.txt`)
}

async function handleUnlockSigner() {
  unlocking.value = true
  try {
    await unlockSignerWithShare(unlockForm.share, unlockForm.totpCode)
    unlockForm.share = ''
    unlockForm.totpCode = ''
    showUnlockDialog.value = false
    appStore.showSuccess(t('admin.crypto.wallet.unlockSuccess'))
    emit('refresh')
  } catch (err: unknown) {
    appStore.showError((err as { message?: string })?.message || 'Signer unlock failed')
  } finally {
    unlocking.value = false
  }
}

async function handleUpdateSweepDestination() {
  await ensureRiskNotice()
  savingDest.value = true
  try {
    await updateSweepDestination({
      hot_wallet_evm: destForm.evm || undefined,
      hot_wallet_solana: destForm.solana || undefined,
      totp_code: destForm.totpCode,
      risk_phrase: destForm.riskPhrase,
      acknowledge_risk: true,
    })
    destForm.totpCode = ''
    appStore.showSuccess(t('admin.crypto.wallet.sweepDestSuccess'))
    emit('refresh')
  } catch (err: unknown) {
    appStore.showError((err as { message?: string })?.message || 'Destination update failed')
  } finally {
    savingDest.value = false
  }
}
</script>
