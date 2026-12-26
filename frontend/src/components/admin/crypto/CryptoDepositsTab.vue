<template>
  <div class="space-y-4">
    <div class="card flex flex-wrap items-center justify-between gap-3 p-4">
      <div class="flex flex-wrap items-center gap-2">
        <select v-model="chainFilter" class="input w-36 text-xs" @change="loadDeposits">
          <option value="">{{ t('admin.crypto.deposits.filterChain') }}: {{ t('admin.crypto.deposits.all') }}</option>
          <option v-for="c in CHAINS" :key="c" :value="c">{{ c.toUpperCase() }}</option>
        </select>
        <select v-model="statusFilter" class="input w-36 text-xs" @change="loadDeposits">
          <option value="">{{ t('admin.crypto.deposits.filterStatus') }}: {{ t('admin.crypto.deposits.all') }}</option>
          <option value="credited">credited</option>
          <option value="pending">pending</option>
          <option value="ignored">ignored</option>
          <option value="reverted">reverted</option>
          <option value="dead_letter">dead_letter</option>
        </select>
      </div>
      <div class="flex flex-wrap gap-2">
        <button type="button" class="btn btn-secondary text-xs" @click="handleExportCsv">
          {{ t('admin.crypto.deposits.exportCsv') }}
        </button>
        <button type="button" class="btn btn-primary text-xs" @click="showConfirmDialog = true">
          {{ t('admin.crypto.deposits.manualConfirmBtn') }}
        </button>
      </div>
    </div>

    <div class="card overflow-hidden">
      <div v-if="loading" class="p-8 text-center text-sm text-muted-foreground">{{ t('admin.crypto.common.loading') }}</div>
      <div v-else-if="items.length === 0" class="p-8 text-center text-sm text-muted-foreground">{{ t('admin.crypto.deposits.empty') }}</div>
      <div v-else class="overflow-x-auto">
        <table class="w-full text-left text-sm">
          <thead class="border-b border-border bg-muted/40 text-xs text-muted-foreground">
            <tr>
              <th class="px-4 py-2.5">{{ t('admin.crypto.deposits.createdAt') }}</th>
              <th class="px-4 py-2.5">{{ t('admin.crypto.deposits.chain') }}</th>
              <th class="px-4 py-2.5">{{ t('admin.crypto.deposits.amount') }}</th>
              <th class="px-4 py-2.5">{{ t('admin.crypto.deposits.status') }}</th>
              <th class="px-4 py-2.5">{{ t('admin.crypto.deposits.txHash') }}</th>
              <th class="px-4 py-2.5"></th>
            </tr>
          </thead>
          <tbody class="divide-y divide-border">
            <tr v-for="row in items" :key="row.id" class="hover:bg-muted/20">
              <td class="whitespace-nowrap px-4 py-2.5 text-xs text-muted-foreground">{{ formatTime(row.created_at) }}</td>
              <td class="px-4 py-2.5 uppercase font-medium">{{ row.chain }}</td>
              <td class="px-4 py-2.5 font-mono text-xs">{{ row.amount }} {{ row.token_symbol || row.token }}</td>
              <td class="px-4 py-2.5">
                <span class="rounded-full px-2 py-0.5 text-xs font-medium" :class="statusClass(row.status, row.provisional)">
                  {{ row.provisional ? 'provisional' : row.status }}
                </span>
              </td>
              <td class="px-4 py-2.5 font-mono text-xs">
                <a
                  v-if="explorerTxURL(row.chain, row.tx_hash)"
                  :href="explorerTxURL(row.chain, row.tx_hash)"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="text-primary hover:underline"
                >
                  {{ shortHash(row.tx_hash) }}
                </a>
                <span v-else>{{ shortHash(row.tx_hash) }}</span>
              </td>
              <td class="px-4 py-2.5 text-right">
                <button
                  v-if="row.status === 'pending' || row.status === 'dead_letter' || row.status === 'ignored'"
                  type="button"
                  class="btn btn-secondary px-2 py-1 text-xs"
                  :disabled="confirming"
                  @click="handleConfirmRow(row.id)"
                >
                  {{ t('admin.crypto.deposits.manualConfirmBtn') }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <BaseDialog :show="showConfirmDialog" :title="t('admin.crypto.deposits.manualConfirmTitle')" width="normal" @close="showConfirmDialog = false">
      <div class="space-y-3">
        <p class="text-xs text-muted-foreground">{{ t('admin.crypto.deposits.manualConfirmDesc') }}</p>
        <div>
          <label class="mb-1 block text-xs text-muted-foreground">Deposit ID</label>
          <input v-model.number="confirmForm.depositId" type="number" min="1" class="input w-full font-mono text-xs" placeholder="123" />
        </div>
        <div>
          <label class="mb-1 block text-xs text-muted-foreground">Note</label>
          <input v-model.trim="confirmForm.note" type="text" class="input w-full text-xs" />
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary text-xs" @click="showConfirmDialog = false">{{ t('admin.crypto.common.cancel') }}</button>
          <button
            type="button"
            class="btn btn-primary text-xs"
            :disabled="confirming || !confirmForm.depositId"
            @click="handleManualConfirm"
          >
            {{ t('admin.crypto.common.confirm') }}
          </button>
        </div>
      </template>
    </BaseDialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { useAppStore } from '@/stores/app'
import { getCryptoAuthErrorKind } from '@/composables/cryptoGrant'
import { explorerTxURL } from '@/utils/cryptoExplorer'
import {
  confirmDeposits,
  exportDepositsCSV,
  listDepositsPaged,
  type CryptoVerification,
  type DepositRecord,
} from '@/api/admin/crypto'

const CHAINS = ['bsc', 'ethereum', 'polygon', 'plasma', 'arbitrum', 'base', 'xlayer', 'solana']

const props = defineProps<{
  verification: CryptoVerification | undefined
}>()

const emit = defineEmits<{
  (e: 'require-2fa', err?: unknown): void
}>()

const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(false)
const chainFilter = ref('')
const statusFilter = ref('')
const items = ref<DepositRecord[]>([])

const showConfirmDialog = ref(false)
const confirming = ref(false)
const confirmForm = reactive({ depositId: 0, note: '' })

async function loadDeposits() {
  loading.value = true
  try {
    const res = await listDepositsPaged(chainFilter.value, statusFilter.value, 1, 50)
    items.value = res.items
  } catch (err: unknown) {
    appStore.showError((err as { message?: string })?.message || 'Failed to load deposits')
  } finally {
    loading.value = false
  }
}

async function handleExportCsv() {
  if (!props.verification) {
    emit('require-2fa')
    return
  }
  try {
    const blob = await exportDepositsCSV(chainFilter.value, statusFilter.value, props.verification)
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `crypto-deposits-${new Date().toISOString().slice(0, 10)}.csv`
    a.click()
    URL.revokeObjectURL(url)
  } catch (err: unknown) {
    if (getCryptoAuthErrorKind(err)) {
      emit('require-2fa', err)
    } else {
      appStore.showError((err as { message?: string })?.message || 'Export CSV failed')
    }
  }
}

async function handleConfirmRow(id: number) {
  if (!props.verification) {
    emit('require-2fa')
    return
  }
  confirming.value = true
  try {
    await confirmDeposits([id], props.verification)
    appStore.showSuccess(t('admin.crypto.deposits.confirmSuccess'))
    await loadDeposits()
  } catch (err: unknown) {
    if (getCryptoAuthErrorKind(err)) {
      emit('require-2fa', err)
    } else {
      appStore.showError((err as { message?: string })?.message || 'Manual confirm failed')
    }
  } finally {
    confirming.value = false
  }
}

async function handleManualConfirm() {
  if (!props.verification) {
    emit('require-2fa')
    return
  }
  if (!confirmForm.depositId) return
  confirming.value = true
  try {
    await confirmDeposits([confirmForm.depositId], props.verification, confirmForm.note)
    appStore.showSuccess(t('admin.crypto.deposits.confirmSuccess'))
    confirmForm.depositId = 0
    confirmForm.note = ''
    showConfirmDialog.value = false
    await loadDeposits()
  } catch (err: unknown) {
    if (getCryptoAuthErrorKind(err)) {
      emit('require-2fa', err)
    } else {
      appStore.showError((err as { message?: string })?.message || 'Manual confirm failed')
    }
  } finally {
    confirming.value = false
  }
}

function shortHash(h: string): string {
  if (!h || h.length < 16) return h || '-'
  return `${h.slice(0, 10)}...${h.slice(-6)}`
}

function formatTime(iso: string): string {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString()
}

function statusClass(status: string, provisional?: boolean): string {
  if (provisional) return 'bg-amber-500/15 text-amber-700 dark:text-amber-300'
  if (status === 'credited') return 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
  if (status === 'pending') return 'bg-amber-500/15 text-amber-700 dark:text-amber-300'
  if (status === 'reverted' || status === 'dead_letter') return 'bg-red-500/15 text-red-700 dark:text-red-300'
  return 'bg-muted text-muted-foreground'
}

onMounted(() => {
  void loadDeposits()
})
</script>
