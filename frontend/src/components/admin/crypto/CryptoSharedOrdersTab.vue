<template>
  <div class="space-y-4">
    <div class="card flex flex-wrap items-center justify-between gap-3 p-4">
      <div class="flex flex-wrap items-center gap-2">
        <select v-model="statusFilter" class="input w-36 text-xs" @change="loadOrders">
          <option value="">{{ t('admin.crypto.deposits.filterStatus') }}: {{ t('admin.crypto.deposits.all') }}</option>
          <option value="pending">pending</option>
          <option value="confirming">confirming</option>
          <option value="paid">paid</option>
          <option value="expired">expired</option>
          <option value="cancelled">cancelled</option>
        </select>
        <input
          v-model.trim="search"
          type="text"
          class="input w-56 text-xs"
          :placeholder="t('admin.crypto.sweep.searchUserPlaceholder')"
          @keyup.enter="loadOrders"
        />
      </div>
      <button type="button" class="btn btn-secondary text-xs" :disabled="loading" @click="loadOrders">
        {{ t('admin.crypto.refresh') }}
      </button>
    </div>

    <div class="card overflow-hidden">
      <div v-if="loading" class="p-8 text-center text-sm text-muted-foreground">{{ t('admin.crypto.common.loading') }}</div>
      <div v-else-if="orders.length === 0" class="p-8 text-center text-sm text-muted-foreground">{{ t('admin.crypto.sharedOrders.empty') }}</div>
      <div v-else class="overflow-x-auto">
        <table class="w-full text-left text-sm">
          <thead class="border-b border-border bg-muted/40 text-xs text-muted-foreground">
            <tr>
              <th class="px-4 py-2.5">{{ t('admin.crypto.sharedOrders.orderNo') }}</th>
              <th class="px-4 py-2.5">{{ t('admin.crypto.sharedOrders.user') }}</th>
              <th class="px-4 py-2.5">{{ t('admin.crypto.sharedOrders.chainToken') }}</th>
              <th class="px-4 py-2.5">{{ t('admin.crypto.sharedOrders.payableAmount') }}</th>
              <th class="px-4 py-2.5">{{ t('admin.crypto.sharedOrders.expectedCredit') }}</th>
              <th class="px-4 py-2.5">{{ t('admin.crypto.sharedOrders.status') }}</th>
              <th class="px-4 py-2.5 text-right">{{ t('admin.crypto.sharedOrders.actions') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-border">
            <tr v-for="order in orders" :key="order.id" class="hover:bg-muted/20">
              <td class="px-4 py-2.5 font-mono text-xs">{{ order.order_no }}</td>
              <td class="px-4 py-2.5 text-xs">
                <div class="font-medium text-foreground">{{ order.user_email || `#${order.user_id}` }}</div>
              </td>
              <td class="px-4 py-2.5 text-xs uppercase">{{ order.chain }} / {{ order.token_symbol }}</td>
              <td class="px-4 py-2.5 font-mono text-xs font-semibold">{{ order.payable_amount }}</td>
              <td class="px-4 py-2.5 font-mono text-xs text-emerald-600 dark:text-emerald-400">${{ order.expected_credit }}</td>
              <td class="px-4 py-2.5">
                <span class="rounded-full px-2 py-0.5 text-xs font-medium" :class="orderStatusClass(order.status)">
                  {{ order.status }}
                </span>
              </td>
              <td class="px-4 py-2.5 text-right">
                <div v-if="order.status === 'pending' || order.status === 'confirming' || order.status === 'expired'" class="inline-flex gap-1.5">
                  <button type="button" class="btn btn-primary px-2 py-1 text-xs" @click="openConfirmModal(order)">
                    {{ t('admin.crypto.sharedOrders.confirm') }}
                  </button>
                  <button
                    v-if="order.status === 'pending' || order.status === 'confirming'"
                    type="button"
                    class="btn btn-secondary px-2 py-1 text-xs text-destructive"
                    @click="handleCancel(order.id)"
                  >
                    {{ t('admin.crypto.sharedOrders.cancel') }}
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <BaseDialog :show="!!confirmingOrder" :title="t('admin.crypto.sharedOrders.confirm')" width="normal" @close="confirmingOrder = null">
      <div v-if="confirmingOrder" class="space-y-3">
        <p class="text-xs text-muted-foreground">
          {{ confirmingOrder.order_no }} · {{ confirmingOrder.payable_amount }} {{ confirmingOrder.token_symbol }} ({{ confirmingOrder.chain.toUpperCase() }})
        </p>
        <div>
          <label class="mb-1 block text-xs text-muted-foreground">{{ t('admin.crypto.deposits.txHash') }}</label>
          <input v-model.trim="confirmTxHash" type="text" class="input w-full font-mono text-xs" placeholder="0x..." />
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary text-xs" @click="confirmingOrder = null">{{ t('admin.crypto.common.cancel') }}</button>
          <button
            type="button"
            class="btn btn-primary text-xs"
            :disabled="submitting || !confirmTxHash"
            @click="submitConfirm"
          >
            {{ t('admin.crypto.common.confirm') }}
          </button>
        </div>
      </template>
    </BaseDialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { useAppStore } from '@/stores/app'
import { getCryptoAuthErrorKind } from '@/composables/cryptoGrant'
import {
  cancelAdminSharedOrder,
  confirmAdminSharedOrder,
  listAdminSharedOrders,
  type AdminSharedOrder,
  type CryptoVerification,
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
const statusFilter = ref('')
const search = ref('')
const orders = ref<AdminSharedOrder[]>([])

const confirmingOrder = ref<AdminSharedOrder | null>(null)
const confirmTxHash = ref('')
const submitting = ref(false)

async function loadOrders() {
  loading.value = true
  try {
    const res = await listAdminSharedOrders({ status: statusFilter.value, search: search.value, page: 1, pageSize: 50 })
    orders.value = res.items
  } catch (err: unknown) {
    appStore.showError((err as { message?: string })?.message || 'Failed to load shared orders')
  } finally {
    loading.value = false
  }
}

function openConfirmModal(order: AdminSharedOrder) {
  confirmingOrder.value = order
  confirmTxHash.value = order.tx_hash || ''
}

async function submitConfirm() {
  if (!confirmingOrder.value) return
  if (!props.verification) {
    emit('require-2fa')
    return
  }
  submitting.value = true
  try {
    await confirmAdminSharedOrder(confirmingOrder.value.id, { tx_hash: confirmTxHash.value }, props.verification)
    appStore.showSuccess(t('admin.crypto.sharedOrders.confirmSuccess'))
    confirmingOrder.value = null
    confirmTxHash.value = ''
    await loadOrders()
  } catch (err: unknown) {
    if (getCryptoAuthErrorKind(err)) {
      emit('require-2fa', err)
    } else {
      appStore.showError((err as { message?: string })?.message || 'Confirm failed')
    }
  } finally {
    submitting.value = false
  }
}

async function handleCancel(id: number) {
  if (!props.verification) {
    emit('require-2fa')
    return
  }
  try {
    await cancelAdminSharedOrder(id, props.verification)
    appStore.showSuccess(t('admin.crypto.sharedOrders.cancelSuccess'))
    await loadOrders()
  } catch (err: unknown) {
    if (getCryptoAuthErrorKind(err)) {
      emit('require-2fa', err)
    } else {
      appStore.showError((err as { message?: string })?.message || 'Cancel failed')
    }
  }
}

function orderStatusClass(status: string): string {
  if (status === 'paid') return 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
  if (status === 'pending' || status === 'confirming') return 'bg-amber-500/15 text-amber-700 dark:text-amber-300'
  return 'bg-muted text-muted-foreground'
}

onMounted(() => {
  void loadOrders()
})
</script>
