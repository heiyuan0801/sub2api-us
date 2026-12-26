<template>
  <div class="space-y-6">
    <!-- Sweep Plan & Action -->
    <section class="card space-y-4 p-5">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h3 class="text-base font-semibold text-foreground">{{ t('admin.crypto.sweep.planTitle') }}</h3>
          <p class="mt-0.5 text-xs text-muted-foreground">
            {{ t('admin.crypto.sweep.totalUsd') }}:
            <strong class="font-mono text-foreground">${{ (sweepPlan?.TotalUSD ?? 0).toFixed(2) }}</strong>
            <span v-if="readiness && !readiness.ready" class="ml-2 text-amber-600 dark:text-amber-400">
              ({{ readiness.reason }})
            </span>
          </p>
        </div>
        <div class="flex flex-wrap gap-2">
          <button type="button" class="btn btn-secondary text-xs" :disabled="loading" @click="loadAll">
            {{ t('admin.crypto.sweep.dryRunBtn') }}
          </button>
          <button
            type="button"
            class="btn btn-primary text-xs"
            :disabled="sweeping || (readiness ? !readiness.ready : false)"
            @click="handleRunSweep"
          >
            {{ t('admin.crypto.sweep.runSweepBtn') }}
          </button>
        </div>
      </div>

      <div v-if="blocked.length > 0" class="rounded-lg border border-amber-500/40 bg-amber-50/50 p-3 dark:bg-amber-500/10">
        <p class="mb-2 text-xs font-semibold text-amber-800 dark:text-amber-200">{{ t('admin.crypto.sweep.blockedTitle') }} ({{ blocked.length }})</p>
        <div class="space-y-2">
          <div v-for="b in blocked" :key="b.job_id" class="flex flex-wrap items-center justify-between gap-2 rounded bg-background px-3 py-2 text-xs">
            <span class="font-mono uppercase">{{ b.chain }} · {{ shortAddr(b.address) }} ({{ b.status }}<template v-if="b.error"> — {{ b.error }}</template>)</span>
            <button
              v-if="b.can_reconcile"
              type="button"
              class="btn btn-secondary px-2 py-1 text-xs"
              @click="handleReconcile(b.job_id)"
            >
              {{ t('admin.crypto.sweep.reconcile') }}
            </button>
          </div>
        </div>
      </div>
    </section>

    <!-- Sweep Records -->
    <section class="card overflow-hidden">
      <div class="border-b border-border px-5 py-3.5">
        <h3 class="text-sm font-semibold text-foreground">{{ t('admin.crypto.sweep.recordsTitle') }}</h3>
      </div>
      <div v-if="records.length === 0" class="p-8 text-center text-sm text-muted-foreground">{{ t('admin.crypto.sweep.emptyRecords') }}</div>
      <div v-else class="overflow-x-auto">
        <table class="w-full text-left text-sm">
          <thead class="border-b border-border bg-muted/40 text-xs text-muted-foreground">
            <tr>
              <th class="px-4 py-2.5">{{ t('admin.crypto.deposits.createdAt') }}</th>
              <th class="px-4 py-2.5">{{ t('admin.crypto.deposits.chain') }}</th>
              <th class="px-4 py-2.5">{{ t('admin.crypto.deposits.amount') }}</th>
              <th class="px-4 py-2.5">{{ t('admin.crypto.deposits.status') }}</th>
              <th class="px-4 py-2.5">{{ t('admin.crypto.deposits.txHash') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-border">
            <tr v-for="rec in records" :key="rec.id" class="hover:bg-muted/20">
              <td class="whitespace-nowrap px-4 py-2.5 text-xs text-muted-foreground">{{ formatTime(rec.created_at) }}</td>
              <td class="px-4 py-2.5 uppercase font-medium">{{ rec.chain }}</td>
              <td class="px-4 py-2.5 font-mono text-xs">{{ rec.amount }} {{ rec.token_symbol || rec.token }}</td>
              <td class="px-4 py-2.5">
                <span class="rounded-full px-2 py-0.5 text-xs font-medium" :class="sweepStatusClass(rec.status)">
                  {{ rec.status }}
                </span>
              </td>
              <td class="px-4 py-2.5 font-mono text-xs">
                <a
                  v-if="rec.sweep_tx_hash && explorerTxURL(rec.chain, rec.sweep_tx_hash)"
                  :href="explorerTxURL(rec.chain, rec.sweep_tx_hash)"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="text-primary hover:underline"
                >
                  {{ shortAddr(rec.sweep_tx_hash) }}
                </a>
                <span v-else>{{ rec.sweep_tx_hash ? shortAddr(rec.sweep_tx_hash) : '-' }}</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <!-- Assigned Deposit Addresses -->
    <section class="card overflow-hidden">
      <div class="flex flex-wrap items-center justify-between gap-2 border-b border-border px-5 py-3.5">
        <h3 class="text-sm font-semibold text-foreground">{{ t('admin.crypto.sweep.addressOwnersTitle') }}</h3>
        <div class="flex items-center gap-2">
          <input
            v-model.number="userIdFilter"
            type="number"
            min="1"
            class="input w-36 text-xs"
            :placeholder="t('admin.crypto.deposits.userId')"
            @keyup.enter="loadAddresses"
          />
          <button type="button" class="btn btn-secondary text-xs" @click="loadAddresses">
            {{ t('admin.crypto.refresh') }}
          </button>
        </div>
      </div>
      <div v-if="addresses.length === 0" class="p-8 text-center text-sm text-muted-foreground">{{ t('admin.crypto.sweep.emptyOwners') }}</div>
      <div v-else class="overflow-x-auto">
        <table class="w-full text-left text-sm">
          <thead class="border-b border-border bg-muted/40 text-xs text-muted-foreground">
            <tr>
              <th class="px-4 py-2.5">{{ t('admin.crypto.deposits.userId') }}</th>
              <th class="px-4 py-2.5">Family / Kind</th>
              <th class="px-4 py-2.5">Address</th>
              <th class="px-4 py-2.5">Credited / Swept</th>
              <th class="px-4 py-2.5">{{ t('admin.crypto.deposits.status') }}</th>
              <th class="px-4 py-2.5 text-right">{{ t('admin.crypto.sharedOrders.actions') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-border">
            <tr v-for="addr in addresses" :key="addr.id" class="hover:bg-muted/20">
              <td class="px-4 py-2.5 font-mono text-xs">#{{ addr.user_id }}</td>
              <td class="px-4 py-2.5 text-xs uppercase">{{ addr.family }} · {{ addr.address_kind || 'hd_eoa' }}</td>
              <td class="px-4 py-2.5 font-mono text-xs">{{ shortAddr(addr.address) }}</td>
              <td class="px-4 py-2.5 font-mono text-xs">${{ addr.credited_total.toFixed(2) }} / ${{ addr.swept_total.toFixed(2) }}</td>
              <td class="px-4 py-2.5">
                <span class="rounded-full bg-muted px-2 py-0.5 text-xs font-medium">{{ addr.status }}</span>
              </td>
              <td class="px-4 py-2.5 text-right">
                <button
                  type="button"
                  class="btn btn-secondary px-2 py-1 text-xs"
                  @click="toggleAddressStatus(addr)"
                >
                  {{ addr.status === 'disabled' ? t('admin.crypto.sweep.enableBtn') : t('admin.crypto.sweep.disableBtn') }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { getCryptoAuthErrorKind } from '@/composables/cryptoGrant'
import { explorerTxURL } from '@/utils/cryptoExplorer'
import {
  getSweepPlan,
  getSweepReadiness,
  listAllAddresses,
  listBlockedSweeps,
  listSweepRecords,
  reconcileSweep,
  setAddressStatus,
  startSweep,
  type BlockedSweep,
  type CryptoVerification,
  type DepositAddress,
  type SweepGate,
  type SweepPlan,
  type SweepRecord,
} from '@/api/admin/crypto'

const props = defineProps<{
  verification: CryptoVerification | undefined
}>()

const emit = defineEmits<{
  (e: 'require-2fa', err?: unknown): void
}>()

const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(false)
const sweeping = ref(false)
const sweepPlan = ref<SweepPlan | null>(null)
const readiness = ref<SweepGate | null>(null)
const blocked = ref<BlockedSweep[]>([])
const records = ref<SweepRecord[]>([])
const addresses = ref<DepositAddress[]>([])
const userIdFilter = ref<number | undefined>(undefined)

async function loadAddresses() {
  try {
    const res = await listAllAddresses({ userId: userIdFilter.value || null, page: 1, pageSize: 50 })
    addresses.value = res.items
  } catch {
    // ignore
  }
}

async function loadAll() {
  loading.value = true
  try {
    const [plan, gate, blk, recs] = await Promise.all([
      getSweepPlan().catch(() => null),
      getSweepReadiness().catch(() => null),
      listBlockedSweeps().catch(() => [] as BlockedSweep[]),
      listSweepRecords(undefined, { limit: 50 }).catch(() => [] as SweepRecord[]),
    ])
    sweepPlan.value = plan
    readiness.value = gate
    blocked.value = blk
    records.value = recs
    await loadAddresses()
  } finally {
    loading.value = false
  }
}

async function handleRunSweep() {
  if (!props.verification) {
    emit('require-2fa')
    return
  }
  sweeping.value = true
  try {
    await startSweep(false, props.verification)
    appStore.showSuccess(t('admin.crypto.sweep.sweepStarted'))
    await loadAll()
  } catch (err: unknown) {
    if (getCryptoAuthErrorKind(err)) {
      emit('require-2fa', err)
    } else {
      appStore.showError((err as { message?: string })?.message || 'Sweep failed')
    }
  } finally {
    sweeping.value = false
  }
}

async function handleReconcile(jobId: number) {
  if (!props.verification) {
    emit('require-2fa')
    return
  }
  try {
    await reconcileSweep(jobId, props.verification)
    appStore.showSuccess(t('admin.crypto.sweep.reconcileSuccess'))
    await loadAll()
  } catch (err: unknown) {
    if (getCryptoAuthErrorKind(err)) {
      emit('require-2fa', err)
    } else {
      appStore.showError((err as { message?: string })?.message || 'Reconcile failed')
    }
  }
}

async function toggleAddressStatus(addr: DepositAddress) {
  if (!props.verification) {
    emit('require-2fa')
    return
  }
  const nextStatus = addr.status === 'disabled' ? 'active' : 'disabled'
  try {
    await setAddressStatus(addr.id, nextStatus, props.verification)
    await loadAddresses()
  } catch (err: unknown) {
    if (getCryptoAuthErrorKind(err)) {
      emit('require-2fa', err)
    } else {
      appStore.showError((err as { message?: string })?.message || 'Status update failed')
    }
  }
}

function shortAddr(v: string): string {
  if (!v || v.length < 16) return v || '-'
  return `${v.slice(0, 8)}...${v.slice(-6)}`
}

function formatTime(iso: string): string {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString()
}

function sweepStatusClass(status: string): string {
  if (status === 'swept') return 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
  if (status === 'failed' || status === 'manual_review') return 'bg-red-500/15 text-red-700 dark:text-red-300'
  return 'bg-amber-500/15 text-amber-700 dark:text-amber-300'
}

onMounted(() => {
  void loadAll()
})
</script>
