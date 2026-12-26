<template>
  <div class="space-y-6">
    <!-- Basic Channel & Exchange Rate -->
    <section class="card space-y-4 p-5">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <h3 class="text-base font-semibold text-foreground">{{ t('admin.crypto.config.basicSection') }}</h3>
        <button
          type="button"
          class="btn btn-secondary text-xs"
          :disabled="loadingPrivate"
          @click="emit('load-private')"
        >
          <LockOpen class="mr-1 inline h-3.5 w-3.5" />
          {{ t('admin.crypto.security.loadPrivateBtn') }}
        </button>
      </div>

      <label class="flex items-center gap-2.5 text-sm font-medium text-foreground">
        <input v-model="draft.enabled" type="checkbox" class="h-4 w-4 rounded border-border" />
        {{ t('admin.crypto.config.enabledLabel') }}
      </label>

      <div>
        <p class="mb-2 text-xs font-medium text-muted-foreground">{{ t('admin.crypto.config.chainsLabel') }}</p>
        <div class="flex flex-wrap gap-2">
          <button
            v-for="chain in ALL_CHAINS"
            :key="chain"
            type="button"
            class="rounded-md border px-3 py-1.5 text-xs font-medium uppercase transition-colors"
            :class="draft.chains.includes(chain)
              ? 'border-primary bg-primary/15 text-primary'
              : 'border-border bg-background text-muted-foreground hover:text-foreground'"
            @click="toggleChain(chain)"
          >
            {{ chain }}
          </button>
        </div>
      </div>

      <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <div>
          <label class="mb-1 block text-xs text-muted-foreground">{{ t('admin.crypto.config.creditRateMode') }}</label>
          <select v-model="draft.credit_rate_mode" class="input w-full text-sm">
            <option value="custom">{{ t('admin.crypto.config.rateModeCustom') }}</option>
            <option value="okx_c2c">{{ t('admin.crypto.config.rateModeC2C') }}</option>
          </select>
        </div>
        <div>
          <label class="mb-1 block text-xs text-muted-foreground">{{ t('admin.crypto.config.creditMultiplier') }}</label>
          <input v-model.number="draft.credit_multiplier" type="number" step="0.01" class="input w-full text-sm" />
        </div>
        <div>
          <label class="mb-1 block text-xs text-muted-foreground">{{ t('admin.crypto.config.creditBonusPercent') }}</label>
          <input v-model.number="draft.credit_bonus_percent" type="number" step="0.1" min="0" class="input w-full text-sm" />
        </div>
        <div>
          <label class="mb-1 block text-xs text-muted-foreground">{{ t('admin.crypto.config.creditMinAmount') }}</label>
          <input v-model.number="draft.credit_min_amount" type="number" step="0.1" min="0" class="input w-full text-sm" />
        </div>
        <div>
          <label class="mb-1 block text-xs text-muted-foreground">{{ t('admin.crypto.config.creditMaxAmount') }}</label>
          <input v-model.number="draft.credit_max_amount" type="number" step="1" min="0" class="input w-full text-sm" />
        </div>
        <div>
          <label class="mb-1 block text-xs text-muted-foreground">{{ t('admin.crypto.config.sweepGlobalThreshold') }}</label>
          <input v-model.number="draft.sweep_global_threshold" type="number" step="1" min="0" class="input w-full text-sm" />
        </div>
      </div>

      <div class="flex flex-wrap gap-6 pt-1">
        <label class="flex items-center gap-2 text-sm text-foreground">
          <input v-model="draft.sweep_auto" type="checkbox" class="h-4 w-4 rounded border-border" />
          {{ t('admin.crypto.config.sweepAuto') }}
        </label>
        <label class="flex items-center gap-2 text-sm text-foreground">
          <input v-model="draft.auto_gas_on_deposit" type="checkbox" class="h-4 w-4 rounded border-border" />
          {{ t('admin.crypto.config.autoGasOnDeposit') }}
        </label>
      </div>
    </section>

    <!-- RPC Endpoints -->
    <section class="card space-y-3 p-5">
      <h3 class="text-base font-semibold text-foreground">{{ t('admin.crypto.config.rpcSection') }}</h3>
      <div v-for="chain in draft.chains" :key="chain" class="grid gap-2 sm:grid-cols-[110px_1fr_auto_auto] sm:items-center">
        <span class="text-xs font-semibold uppercase text-foreground">{{ chain }}</span>
        <input
          v-model="draft.rpc[chain]"
          type="text"
          class="input w-full font-mono text-xs"
          :placeholder="config?.rpc_configured?.includes(chain) ? '•••••••• (configured)' : t('admin.crypto.config.rpcPlaceholder')"
        />
        <button
          type="button"
          class="btn btn-secondary px-2.5 py-1.5 text-xs"
          :disabled="!draft.rpc[chain] || testingChain === chain"
          @click="handleTestRpc(chain)"
        >
          {{ t('admin.crypto.config.testRpc') }}
        </button>
        <button
          type="button"
          class="btn btn-secondary px-2.5 py-1.5 text-xs"
          :disabled="pickingChain === chain"
          @click="handleAutoPickRpc(chain)"
        >
          {{ t('admin.crypto.config.autoPickRpc') }}
        </button>
      </div>
    </section>

    <!-- Mode 3: CREATE2 Smart-Contract Auto-Sweep -->
    <section class="card space-y-4 border-primary/30 p-5">
      <div class="flex flex-wrap items-start justify-between gap-2">
        <div>
          <h3 class="text-base font-semibold text-foreground">{{ t('admin.crypto.config.mode3Section') }}</h3>
          <p class="mt-1 text-xs text-muted-foreground">{{ t('admin.crypto.config.mode3Desc') }}</p>
        </div>
        <span
          v-if="forwarderStatus"
          class="rounded-full px-2.5 py-0.5 text-xs font-medium"
          :class="forwarderStatus.enabled ? 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300' : 'bg-muted text-muted-foreground'"
        >
          {{ forwarderStatus.mode }}
        </span>
      </div>

      <div class="space-y-2">
        <label class="flex items-center gap-2 text-sm font-medium text-foreground">
          <input v-model="draft.evm_forwarder.enabled" type="checkbox" class="h-4 w-4 rounded border-border" />
          {{ t('admin.crypto.config.mode3Enable') }}
        </label>
        <label class="flex items-center gap-2 text-xs text-muted-foreground">
          <input v-model="draft.evm_forwarder.auto_rotate_legacy" type="checkbox" class="h-4 w-4 rounded border-border" />
          {{ t('admin.crypto.config.mode3AutoRotate') }}
        </label>
      </div>

      <div class="grid gap-4 md:grid-cols-2">
        <div>
          <label class="mb-1 block text-xs text-muted-foreground">{{ t('admin.crypto.config.mode3Treasury') }}</label>
          <input v-model.trim="draft.evm_forwarder.treasury" type="text" class="input w-full font-mono text-xs" placeholder="0x..." />
        </div>
        <div>
          <label class="mb-1 block text-xs text-muted-foreground">{{ t('admin.crypto.config.mode3InitCodeHash') }}</label>
          <input v-model.trim="draft.evm_forwarder.init_code_hash" type="text" class="input w-full font-mono text-xs" placeholder="0x..." />
        </div>
      </div>

      <div class="grid gap-3 md:grid-cols-2">
        <div v-for="chain in EVM_FORWARDER_CHAINS" :key="chain">
          <label class="mb-1 block text-xs uppercase text-muted-foreground">{{ chain }} {{ t('admin.crypto.config.mode3HubAddress') }}</label>
          <input
            v-model.trim="draft.evm_forwarder.hub_addresses[chain]"
            type="text"
            class="input w-full font-mono text-xs"
            placeholder="0x..."
          />
        </div>
      </div>

      <!-- On-Chain Hub Verification Status -->
      <div v-if="forwarderStatus && forwarderStatus.chains.length > 0" class="rounded-lg border border-border bg-muted/30 p-3 text-xs">
        <div class="flex flex-wrap items-center justify-between gap-2 pb-2">
          <span class="font-semibold text-foreground">{{ t('admin.crypto.config.mode3VerifyStatus') }}</span>
          <span class="text-muted-foreground">
            {{ t('admin.crypto.config.mode3Operator') }}: <code class="font-mono">{{ forwarderStatus.operator_address || '-' }}</code>
            · {{ t('admin.crypto.config.mode3AddressStats') }}: CREATE2 {{ forwarderStatus.forwarder_count }} / Legacy HD {{ forwarderStatus.legacy_hd_eoa_count }}
          </span>
        </div>
        <div class="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
          <div
            v-for="fc in forwarderStatus.chains"
            :key="fc.chain"
            class="rounded border border-border bg-background p-2.5"
          >
            <div class="flex items-center justify-between">
              <span class="font-semibold uppercase">{{ fc.chain }}</span>
              <span
                class="rounded px-1.5 py-0.5 text-[11px]"
                :class="fc.verified ? 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300' : 'bg-amber-500/15 text-amber-700 dark:text-amber-300'"
              >
                {{ fc.status }}<template v-if="fc.hub_version"> · v{{ fc.hub_version }}</template>
              </span>
            </div>
            <p class="mt-1 truncate font-mono text-[11px] text-muted-foreground">{{ fc.hub_address || '-' }}</p>
            <p v-if="fc.timelock_warning || fc.error" class="mt-1 text-[11px] text-amber-600 dark:text-amber-400">
              {{ fc.timelock_warning || fc.error }}
            </p>
          </div>
        </div>
      </div>
    </section>

    <!-- Mode 2: Shared Address Unique Decimal -->
    <section class="card space-y-4 p-5">
      <h3 class="text-base font-semibold text-foreground">{{ t('admin.crypto.config.mode2Section') }}</h3>
      <label class="flex items-center gap-2 text-sm font-medium text-foreground">
        <input v-model="draft.shared_address.enabled" type="checkbox" class="h-4 w-4 rounded border-border" />
        {{ t('admin.crypto.config.mode2Enable') }}
      </label>

      <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
        <div>
          <label class="mb-1 block text-xs text-muted-foreground">{{ t('admin.crypto.config.mode2Min') }}</label>
          <input v-model.number="draft.shared_address.min_amount" type="number" step="0.1" class="input w-full text-sm" />
        </div>
        <div>
          <label class="mb-1 block text-xs text-muted-foreground">{{ t('admin.crypto.config.mode2Max') }}</label>
          <input v-model.number="draft.shared_address.max_amount" type="number" step="1" class="input w-full text-sm" />
        </div>
        <div>
          <label class="mb-1 block text-xs text-muted-foreground">{{ t('admin.crypto.config.mode2TTL') }}</label>
          <input v-model.number="draft.shared_address.order_ttl_minutes" type="number" min="5" class="input w-full text-sm" />
        </div>
        <div>
          <label class="mb-1 block text-xs text-muted-foreground">{{ t('admin.crypto.config.mode2Step') }}</label>
          <select v-model="draft.shared_address.amount_step" class="input w-full text-sm">
            <option value="0.01">0.01</option>
            <option value="0.001">0.001</option>
            <option value="0.0001">0.0001</option>
          </select>
        </div>
        <div>
          <label class="mb-1 block text-xs text-muted-foreground">{{ t('admin.crypto.config.mode2MaxActive') }}</label>
          <input v-model.number="draft.shared_address.max_active_orders_per_user" type="number" min="1" max="10" class="input w-full text-sm" />
        </div>
      </div>

      <div class="space-y-2.5">
        <div
          v-for="chain in draft.chains"
          :key="`shared-${chain}`"
          class="grid gap-2 rounded-lg border border-border p-3 sm:grid-cols-[110px_1fr]"
        >
          <label class="flex items-center gap-2 text-xs font-semibold uppercase text-foreground">
            <input
              v-model="ensureSharedChain(chain).enabled"
              type="checkbox"
              class="h-4 w-4 rounded border-border"
            />
            {{ chain }}
          </label>
          <input
            v-model.trim="ensureSharedChain(chain).receive_address"
            type="text"
            class="input w-full font-mono text-xs"
            :placeholder="`${chain.toUpperCase()} ${t('admin.crypto.config.mode2ReceiveAddress')}`"
          />
        </div>
      </div>
    </section>

    <div class="flex justify-end">
      <button
        type="button"
        class="btn btn-primary px-6 text-sm"
        :disabled="saving"
        @click="handleSave"
      >
        {{ saving ? t('admin.crypto.saving') : t('admin.crypto.saveConfig') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { LockOpen } from '@lucide/vue'
import { useAppStore } from '@/stores/app'
import { getCryptoAuthErrorKind } from '@/composables/cryptoGrant'
import {
  EVM_FORWARDER_CHAINS,
  autoPickRPC,
  testRPCEndpoint,
  type CryptoConfig,
  type CryptoConfigPatch,
  type CryptoSharedChainConfig,
  type CryptoVerification,
  type EVMForwarderStatus,
} from '@/api/admin/crypto'

const ALL_CHAINS = ['bsc', 'ethereum', 'polygon', 'plasma', 'arbitrum', 'base', 'xlayer', 'solana']

const props = defineProps<{
  config: CryptoConfig | null
  forwarderStatus: EVMForwarderStatus | null
  saving: boolean
  loadingPrivate: boolean
  verification: CryptoVerification | undefined
}>()

const emit = defineEmits<{
  (e: 'save', patch: CryptoConfigPatch): void
  (e: 'load-private'): void
  (e: 'require-2fa', err?: unknown): void
}>()

const { t } = useI18n()
const appStore = useAppStore()
const testingChain = ref('')
const pickingChain = ref('')

const draft = reactive({
  enabled: false,
  chains: ['bsc'] as string[],
  rpc: {} as Record<string, string>,
  credit_rate_mode: 'custom' as 'custom' | 'okx_c2c',
  credit_multiplier: 1,
  credit_bonus_percent: 0,
  credit_min_amount: 1,
  credit_max_amount: 10000,
  sweep_global_threshold: 50,
  sweep_auto: false,
  auto_gas_on_deposit: false,
  evm_forwarder: {
    enabled: false,
    auto_rotate_legacy: false,
    treasury: '',
    init_code_hash: '',
    hub_addresses: {} as Record<string, string>,
  },
  shared_address: {
    enabled: false,
    min_amount: 5,
    max_amount: 5000,
    order_ttl_minutes: 30,
    amount_step: '0.01' as '0.01' | '0.001' | '0.0001',
    max_active_orders_per_user: 2,
    user_cooldown_seconds: 15,
    slot_reuse_cooldown_minutes: 15,
    chains: {} as Record<string, CryptoSharedChainConfig>,
  },
})

function ensureSharedChain(chain: string): CryptoSharedChainConfig {
  if (!draft.shared_address.chains[chain]) {
    draft.shared_address.chains[chain] = { enabled: false, receive_address: '', tokens: ['USDT'] }
  }
  return draft.shared_address.chains[chain]
}

watch(
  () => props.config,
  (cfg) => {
    if (!cfg) return
    draft.enabled = cfg.enabled
    draft.chains = Array.isArray(cfg.chains) && cfg.chains.length > 0 ? [...cfg.chains] : ['bsc']
    draft.rpc = { ...(cfg.rpc || {}) }
    draft.credit_rate_mode = cfg.credit_rate_mode || 'custom'
    draft.credit_multiplier = cfg.credit_multiplier ?? 1
    draft.credit_bonus_percent = cfg.credit_bonus_percent ?? 0
    draft.credit_min_amount = cfg.credit_min_amount ?? 1
    draft.credit_max_amount = cfg.credit_max_amount ?? 10000
    draft.sweep_global_threshold = cfg.sweep_global_threshold ?? 50
    draft.sweep_auto = !!cfg.sweep_auto
    draft.auto_gas_on_deposit = !!cfg.auto_gas_on_deposit

    draft.evm_forwarder.enabled = !!cfg.evm_forwarder?.enabled
    draft.evm_forwarder.auto_rotate_legacy = !!cfg.evm_forwarder?.auto_rotate_legacy
    draft.evm_forwarder.treasury = cfg.evm_forwarder?.treasury || ''
    draft.evm_forwarder.init_code_hash = cfg.evm_forwarder?.init_code_hash || ''
    draft.evm_forwarder.hub_addresses = { ...(cfg.evm_forwarder?.hub_addresses || {}) }

    draft.shared_address.enabled = !!cfg.shared_address?.enabled
    draft.shared_address.min_amount = cfg.shared_address?.min_amount ?? 5
    draft.shared_address.max_amount = cfg.shared_address?.max_amount ?? 5000
    draft.shared_address.order_ttl_minutes = cfg.shared_address?.order_ttl_minutes ?? 30
    draft.shared_address.amount_step = cfg.shared_address?.amount_step || '0.01'
    draft.shared_address.max_active_orders_per_user = cfg.shared_address?.max_active_orders_per_user ?? 2
    draft.shared_address.user_cooldown_seconds = cfg.shared_address?.user_cooldown_seconds ?? 15
    draft.shared_address.slot_reuse_cooldown_minutes = cfg.shared_address?.slot_reuse_cooldown_minutes ?? 15
    const nextChains: Record<string, CryptoSharedChainConfig> = {}
    for (const [k, v] of Object.entries(cfg.shared_address?.chains || {})) {
      nextChains[k] = { enabled: !!v.enabled, receive_address: v.receive_address || '', tokens: [...(v.tokens || ['USDT'])] }
    }
    draft.shared_address.chains = nextChains
  },
  { immediate: true }
)

function toggleChain(chain: string) {
  const idx = draft.chains.indexOf(chain)
  if (idx >= 0) {
    if (draft.chains.length > 1) draft.chains.splice(idx, 1)
  } else {
    draft.chains.push(chain)
  }
}

async function handleTestRpc(chain: string) {
  if (!props.verification) {
    emit('require-2fa')
    return
  }
  testingChain.value = chain
  try {
    const res = await testRPCEndpoint(chain, draft.rpc[chain], props.verification)
    if (res.ok) {
      appStore.showSuccess(`${t('admin.crypto.config.rpcOk')} (${res.latency_ms}ms)`)
    } else {
      appStore.showError(res.error || 'RPC test failed')
    }
  } catch (err: unknown) {
    if (getCryptoAuthErrorKind(err)) {
      emit('require-2fa', err)
    } else {
      appStore.showError((err as { message?: string })?.message || 'RPC test failed')
    }
  } finally {
    testingChain.value = ''
  }
}

async function handleAutoPickRpc(chain: string) {
  if (!props.verification) {
    emit('require-2fa')
    return
  }
  pickingChain.value = chain
  try {
    const existing = (draft.rpc[chain] || '').split(',').map(s => s.trim()).filter(Boolean)
    const res = await autoPickRPC(chain, existing, 2, props.verification)
    const urls = (res.picked || []).filter(item => item.ok && item.endpoint).map(item => item.endpoint)
    if (urls.length > 0) {
      draft.rpc[chain] = urls.join(',')
      appStore.showSuccess(`${t('admin.crypto.config.rpcPicked')}: ${urls.length}`)
    } else {
      appStore.showError('No healthy public RPC candidates found')
    }
  } catch (err: unknown) {
    if (getCryptoAuthErrorKind(err)) {
      emit('require-2fa', err)
    } else {
      appStore.showError((err as { message?: string })?.message || 'Auto-pick failed')
    }
  } finally {
    pickingChain.value = ''
  }
}

function handleSave() {
  const rpcPatch: Record<string, string> = {}
  for (const [chain, url] of Object.entries(draft.rpc)) {
    if (url && url.trim()) rpcPatch[chain] = url.trim()
  }
  const hubAddresses: Record<string, string> = {}
  for (const [chain, addr] of Object.entries(draft.evm_forwarder.hub_addresses)) {
    if (addr && addr.trim()) hubAddresses[chain] = addr.trim()
  }
  const includeForwarder =
    draft.evm_forwarder.enabled ||
    !!props.config?.evm_forwarder?.enabled ||
    !!draft.evm_forwarder.treasury.trim() ||
    !!draft.evm_forwarder.init_code_hash.trim() ||
    Object.keys(hubAddresses).length > 0

  const configuredSharedChains: Record<string, CryptoSharedChainConfig> = {}
  for (const [chain, cfg] of Object.entries(draft.shared_address.chains)) {
    const addr = (cfg.receive_address || '').trim()
    if (cfg.enabled || addr) {
      configuredSharedChains[chain] = {
        enabled: !!cfg.enabled,
        receive_address: addr,
        tokens: [...(cfg.tokens || ['USDT'])],
      }
    }
  }
  const includeSharedAddress =
    draft.shared_address.enabled ||
    !!props.config?.shared_address?.enabled ||
    Object.keys(configuredSharedChains).length > 0

  const patch: CryptoConfigPatch = {
    enabled: draft.enabled,
    chains: [...draft.chains],
    ...(Object.keys(rpcPatch).length > 0 ? { rpc: rpcPatch } : {}),
    credit_rate_mode: draft.credit_rate_mode,
    credit_multiplier: draft.credit_multiplier,
    credit_bonus_percent: draft.credit_bonus_percent,
    credit_min_amount: draft.credit_min_amount,
    credit_max_amount: draft.credit_max_amount,
    sweep_global_threshold: draft.sweep_global_threshold,
    sweep_auto: draft.sweep_auto,
    auto_gas_on_deposit: draft.auto_gas_on_deposit,
    ...(includeForwarder
      ? {
          evm_forwarder: {
            enabled: draft.evm_forwarder.enabled,
            auto_rotate_legacy: draft.evm_forwarder.auto_rotate_legacy,
            treasury: draft.evm_forwarder.treasury.trim(),
            init_code_hash: draft.evm_forwarder.init_code_hash.trim(),
            hub_addresses: hubAddresses,
          },
        }
      : {}),
    ...(includeSharedAddress
      ? {
          shared_address: {
            enabled: draft.shared_address.enabled,
            min_amount: draft.shared_address.min_amount,
            max_amount: draft.shared_address.max_amount,
            order_ttl_minutes: draft.shared_address.order_ttl_minutes,
            amount_step: draft.shared_address.amount_step,
            max_active_orders_per_user: draft.shared_address.max_active_orders_per_user,
            user_cooldown_seconds: draft.shared_address.user_cooldown_seconds,
            slot_reuse_cooldown_minutes: draft.shared_address.slot_reuse_cooldown_minutes,
            chains: configuredSharedChains,
          },
        }
      : {}),
  }
  emit('save', patch)
}
</script>
