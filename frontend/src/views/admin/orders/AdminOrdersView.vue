<template>
  <AppLayout>
    <div class="space-y-4">
      <!-- Filters -->
      <div class="rounded-xl border border-default bg-default p-3.5 shadow-none">
        <div class="flex flex-wrap items-center gap-2.5">
          <div class="relative flex-1 sm:max-w-72">
            <Icon
              name="search"
              size="sm"
              class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-muted"
            />
            <input
              v-model="orderSearch"
              type="text"
              :placeholder="t('payment.admin.searchOrders')"
              class="input h-9 pl-9"
              @input="debounceLoadOrders"
            />
          </div>
          <Select v-model="orderFilters.status" :options="statusFilterOptions" class="w-full sm:w-36" @change="loadOrders" />
          <Select v-model="orderFilters.payment_type" :options="paymentTypeFilterOptions" class="w-full sm:w-40" @change="loadOrders" />
          <Select v-model="orderFilters.order_type" :options="orderTypeFilterOptions" class="w-full sm:w-36" @change="loadOrders" />
          <div class="flex flex-1 flex-wrap items-center justify-end gap-2">
            <RouterLink
              to="/admin/orders/disputes"
              data-testid="admin-orders-disputes-link"
              class="btn btn-secondary h-9 text-xs"
            >
              {{ t('payment.admin.disputesEntry') }}
            </RouterLink>
            <UButton
              type="button"
              color="neutral"
              variant="outline"
              square
              size="sm"
              :disabled="ordersLoading"
              :title="t('common.refresh')"
              @click="loadOrders"
            >
              <Icon name="refresh" size="sm" :class="ordersLoading ? 'animate-spin' : ''" />
            </UButton>
          </div>
        </div>
      </div>

      <!-- Table -->
      <div class="lg:overflow-hidden lg:rounded-xl lg:border lg:border-default lg:bg-default lg:shadow-none">
        <OrderTable :orders="orders" :loading="ordersLoading" show-user>
          <template #actions="{ row }">
            <div class="flex items-center gap-1">
              <button
                type="button"
                class="inline-flex h-7 items-center gap-1 rounded-md px-2 text-xs font-medium text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                @click="showOrderDetail(row)"
              >
                <Icon name="eye" size="sm" />
                {{ t('common.view') }}
              </button>
              <button
                v-if="row.status === 'PENDING'"
                type="button"
                class="inline-flex h-7 items-center gap-1 rounded-md px-2 text-xs font-medium text-amber-600 transition-colors hover:bg-amber-500/10 dark:text-amber-400"
                @click="handleCancelOrder(row)"
              >
                <Icon name="x" size="sm" />
                {{ t('payment.orders.cancel') }}
              </button>
              <button
                v-if="row.status === 'FAILED'"
                type="button"
                class="inline-flex h-7 items-center gap-1 rounded-md px-2 text-xs font-medium text-blue-600 transition-colors hover:bg-blue-500/10 dark:text-blue-400"
                @click="handleRetryOrder(row)"
              >
                <Icon name="refresh" size="sm" />
                {{ t('payment.admin.retry') }}
              </button>
              <template v-if="row.status === 'REFUND_REQUESTED'">
                <span
                  v-if="row.refund_amount"
                  class="rounded-md border border-purple-500/20 bg-purple-500/10 px-1.5 py-0.5 text-xs font-medium tabular-nums text-purple-700 dark:text-purple-300"
                >
                  {{ creditedAmountSymbol }}{{ row.refund_amount.toFixed(2) }}
                </span>
                <button
                  type="button"
                  class="inline-flex h-7 items-center gap-1 rounded-md px-2 text-xs font-medium text-purple-600 transition-colors hover:bg-purple-500/10 dark:text-purple-400"
                  @click="openRefundDialog(row)"
                >
                  <Icon name="check" size="sm" />
                  {{ t('payment.admin.approveRefund') }}
                </button>
              </template>
              <button
                v-else-if="row.status === 'REFUND_FAILED'"
                type="button"
                class="inline-flex h-7 items-center gap-1 rounded-md px-2 text-xs font-medium text-purple-600 transition-colors hover:bg-purple-500/10 dark:text-purple-400"
                @click="openRefundDialog(row)"
              >
                <Icon name="refresh" size="sm" />
                {{ t('payment.admin.retryRefund') }}
              </button>
              <button
                v-else-if="row.status === 'REFUND_PENDING'"
                type="button"
                :disabled="refundQueryingIds.has(row.id)"
                class="inline-flex h-7 items-center gap-1 rounded-md px-2 text-xs font-medium text-orange-600 transition-colors hover:bg-orange-500/10 disabled:opacity-60 dark:text-orange-400"
                @click="handleQueryRefund(row)"
              >
                <Icon name="refresh" size="sm" :class="refundQueryingIds.has(row.id) ? 'animate-spin' : ''" />
                {{ t('payment.admin.queryRefundStatus') }}
              </button>
              <button
                v-else-if="row.payment_type !== 'bepusdt_local' && (row.status === 'COMPLETED' || row.status === 'PARTIALLY_REFUNDED')"
                type="button"
                class="inline-flex h-7 items-center gap-1 rounded-md px-2 text-xs font-medium text-destructive transition-colors hover:bg-destructive/10"
                @click="openRefundDialog(row)"
              >
                <Icon name="dollar" size="sm" />
                {{ t('payment.admin.refund') }}
              </button>
            </div>
          </template>
        </OrderTable>
      </div>
      <Pagination v-if="orderPagination.total > 0" :page="orderPagination.page" :total="orderPagination.total" :page-size="orderPagination.page_size" @update:page="handleOrderPageChange" @update:pageSize="handleOrderPageSizeChange" />
    </div>

    <!-- Order Detail Dialog -->
    <BaseDialog :show="showDetailDialog" :title="t('payment.admin.orderDetail')" width="wide" @close="closeOrderDetail">
      <div v-if="selectedOrder" class="space-y-5">
        <div class="grid grid-cols-2 gap-4">
          <div class="space-y-1">
            <p class="text-xs font-medium text-muted-foreground">{{ t('payment.orders.orderId') }}</p>
            <p class="font-mono text-sm font-medium tabular-nums text-foreground">#{{ selectedOrder.id }}</p>
          </div>
          <div class="space-y-1">
            <p class="text-xs font-medium text-muted-foreground">{{ t('payment.orders.orderNo') }}</p>
            <p class="break-all font-mono text-sm font-medium text-foreground">{{ selectedOrder.out_trade_no }}</p>
          </div>
          <div class="space-y-1">
            <p class="text-xs font-medium text-muted-foreground">{{ t('payment.orders.status') }}</p>
            <div><OrderStatusBadge :status="selectedOrder.status" /></div>
          </div>
          <div class="space-y-1">
            <p class="text-xs font-medium text-muted-foreground">{{ t('payment.orders.amount') }}</p>
            <p class="text-sm font-semibold tabular-nums text-foreground">{{ creditedAmountSymbol }}{{ selectedOrder.amount.toFixed(2) }}</p>
          </div>
          <div class="space-y-1">
            <p class="text-xs font-medium text-muted-foreground">{{ t('payment.orders.payAmount') }}</p>
            <p class="text-sm font-semibold tabular-nums text-foreground">{{ paymentAmountSymbol(selectedOrder) }}{{ selectedOrder.pay_amount.toFixed(2) }}</p>
          </div>
          <div class="space-y-1">
            <p class="text-xs font-medium text-muted-foreground">{{ t('payment.orders.paymentMethod') }}</p>
            <p class="text-sm text-foreground">{{ t('payment.methods.' + selectedOrder.payment_type, selectedOrder.payment_type) }}</p>
          </div>
          <div class="space-y-1">
            <p class="text-xs font-medium text-muted-foreground">{{ t('payment.admin.feeRate') }}</p>
            <p class="text-sm tabular-nums text-foreground">{{ selectedOrder.fee_rate }}%</p>
          </div>
          <div class="space-y-1">
            <p class="text-xs font-medium text-muted-foreground">{{ t('payment.orders.createdAt') }}</p>
            <p class="text-sm tabular-nums text-foreground">{{ formatDateTime(selectedOrder.created_at) }}</p>
          </div>
          <div class="space-y-1">
            <p class="text-xs font-medium text-muted-foreground">{{ t('payment.admin.expiresAt') }}</p>
            <p class="text-sm tabular-nums text-foreground">{{ formatDateTime(selectedOrder.expires_at) }}</p>
          </div>
          <div v-if="selectedOrder.paid_at" class="space-y-1">
            <p class="text-xs font-medium text-muted-foreground">{{ t('payment.admin.paidAt') }}</p>
            <p class="text-sm tabular-nums text-foreground">{{ formatDateTime(selectedOrder.paid_at) }}</p>
          </div>
          <div
            v-if="selectedOrder.usdt_invoice"
            class="col-span-2 min-w-0 space-y-1.5 rounded-xl border border-default bg-muted/30 p-3.5"
          >
            <div class="flex items-center justify-between gap-2">
              <p class="text-xs font-medium text-muted">{{ networkLabel(selectedOrder.usdt_invoice.chain) }}</p>
              <UBadge color="success" variant="subtle" size="xs">{{ t('payment.methods.bepusdt_local') }}</UBadge>
            </div>
            <p class="font-mono text-sm font-semibold tabular-nums text-highlighted">{{ selectedOrder.usdt_invoice.amount }} USDT</p>
            <p class="select-all break-all font-mono text-xs text-default">{{ selectedOrder.usdt_invoice.address }}</p>
            <p v-if="selectedOrder.payment_trade_no" class="break-all font-mono text-xs text-muted">
              TxID · <span class="select-all text-highlighted">{{ selectedOrder.payment_trade_no }}</span>
            </p>
          </div>
          <div v-if="selectedOrder.refund_amount" class="space-y-1">
            <p class="text-xs font-medium text-muted-foreground">{{ t('payment.admin.refundAmount') }}</p>
            <p class="text-sm font-semibold tabular-nums text-destructive">{{ creditedAmountSymbol }}{{ selectedOrder.refund_amount.toFixed(2) }}</p>
          </div>
          <div v-if="selectedOrder.refund_reason" class="col-span-2 space-y-1">
            <p class="text-xs font-medium text-muted-foreground">{{ t('payment.admin.refundReason') }}</p>
            <p class="text-sm text-foreground">{{ selectedOrder.refund_reason }}</p>
          </div>
          <!-- Refund request info -->
          <div v-if="selectedOrder.refund_requested_at" class="col-span-2 rounded-xl border border-border/80 bg-muted/30 p-3.5">
            <p class="mb-2.5 text-xs font-semibold text-purple-600 dark:text-purple-400">{{ t('payment.admin.refundRequestInfo') }}</p>
            <div class="grid grid-cols-2 gap-3.5">
              <div class="space-y-0.5">
                <p class="text-xs text-muted-foreground">{{ t('payment.admin.refundRequestedAt') }}</p>
                <p class="text-sm tabular-nums text-foreground">{{ formatDateTime(selectedOrder.refund_requested_at) }}</p>
              </div>
              <div class="space-y-0.5">
                <p class="text-xs text-muted-foreground">{{ t('payment.admin.refundRequestedBy') }}</p>
                <p class="font-mono text-sm tabular-nums text-foreground">#{{ selectedOrder.refund_requested_by }}</p>
              </div>
              <div class="col-span-2 space-y-0.5">
                <p class="text-xs text-muted-foreground">{{ t('payment.admin.refundRequestReason') }}</p>
                <p class="text-sm text-foreground">{{ selectedOrder.refund_request_reason }}</p>
              </div>
            </div>
          </div>
        </div>
        <!-- Pending Refund Query (including optional Stripe refund_id for historical pending refunds) -->
        <div
          v-if="selectedOrder.status === 'REFUND_PENDING'"
          data-testid="order-detail-refund-query"
          class="space-y-3 rounded-xl border border-orange-200/80 bg-orange-50/60 p-4 dark:border-orange-800/60 dark:bg-orange-950/30"
        >
          <div class="space-y-1">
            <p class="text-xs font-semibold text-orange-700 dark:text-orange-300">
              {{ t('payment.admin.stripeRefundQueryTitle') }}
            </p>
            <p v-if="selectedOrder.payment_type === 'stripe'" class="text-xs leading-5 text-muted-foreground">
              {{ t('payment.admin.stripeRefundQueryHint') }}
            </p>
          </div>
          <div class="flex flex-col gap-2 sm:flex-row sm:items-end">
            <div v-if="selectedOrder.payment_type === 'stripe'" class="flex-1">
              <label class="input-label text-xs" for="order-detail-stripe-refund-id">
                {{ t('payment.admin.stripeRefundIdLabel') }}
              </label>
              <input
                id="order-detail-stripe-refund-id"
                v-model="manualStripeRefundId"
                data-testid="stripe-manual-refund-id"
                type="text"
                class="input h-9 font-mono text-xs"
                :placeholder="t('payment.admin.stripeRefundIdPlaceholder')"
              />
            </div>
            <button
              type="button"
              data-testid="order-detail-query-refund-btn"
              :disabled="refundQueryingIds.has(selectedOrder.id)"
              class="btn btn-primary h-9 shrink-0 text-xs"
              @click="handleQueryRefund(selectedOrder, selectedOrder.payment_type === 'stripe' ? manualStripeRefundId : undefined)"
            >
              <Icon name="refresh" size="sm" :class="refundQueryingIds.has(selectedOrder.id) ? 'animate-spin' : ''" />
              {{ t('payment.admin.queryRefundStatus') }}
            </button>
          </div>
        </div>
        <!-- Audit Logs -->
        <div v-if="orderAuditLogs.length > 0" class="border-t border-default pt-4">
          <p class="mb-3 text-xs font-semibold text-muted">{{ t('payment.admin.auditLogs') }}</p>
          <div class="max-h-56 overflow-y-auto pr-1">
            <ol class="relative ml-2 space-y-3 border-l border-default pl-4">
              <li
                v-for="log in orderAuditLogs"
                :key="log.id"
                class="relative"
              >
                <span
                  class="absolute -left-[21px] top-1.5 size-2.5 rounded-full border-2 border-default bg-primary"
                  aria-hidden="true"
                />
                <div class="rounded-lg border border-default bg-muted/30 p-2.5">
                  <div class="flex flex-wrap items-center justify-between gap-2">
                    <span class="text-xs font-semibold text-highlighted">{{ log.action }}</span>
                    <span class="text-[11px] tabular-nums text-muted">{{ formatDateTime(log.created_at) }}</span>
                  </div>
                  <div v-if="log.detail" class="mt-1 break-all text-xs text-muted">{{ log.detail }}</div>
                  <div v-if="log.operator" class="mt-1 text-[11px] text-dimmed">{{ t('payment.admin.operator') }}: {{ log.operator }}</div>
                </div>
              </li>
            </ol>
          </div>
        </div>
      </div>
    </BaseDialog>

    <AdminRefundDialog :show="showRefundDialog" :order="selectedOrder" :submitting="refundSubmitting" :require-force="refundRequireForce" :warning="refundWarning" @confirm="handleRefund" @cancel="closeRefundDialog" />
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { networkLabel } from '@/api/usdt'
import { adminPaymentAPI } from '@/api/admin/payment'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { formatOrderDateTime } from '@/components/payment/orderUtils'
import type { PaymentOrder } from '@/types/payment'
import AppLayout from '@/components/layout/AppLayout.vue'
import Pagination from '@/components/common/Pagination.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import AdminRefundDialog from '@/components/admin/payment/AdminRefundDialog.vue'
import OrderStatusBadge from '@/components/payment/OrderStatusBadge.vue'
import OrderTable from '@/components/payment/OrderTable.vue'
import { currencySymbol } from '@/components/payment/currency'

interface AuditLog {
  id: number
  action: string
  detail: string | null
  operator: string | null
  created_at: string
}

const { t } = useI18n()
const route = useRoute()
const appStore = useAppStore()

const ordersLoading = ref(false)
const orders = ref<PaymentOrder[]>([])
const orderSearch = ref('')
const orderFilters = reactive({ status: '', payment_type: '', order_type: '' })
const orderPagination = reactive({ page: 1, page_size: 20, total: 0 })
const selectedOrder = ref<PaymentOrder | null>(null)
const showDetailDialog = ref(false)
let orderDetailRequest = 0
const showRefundDialog = ref(false)
const refundSubmitting = ref(false)
const refundRequireForce = ref(false)
const refundWarning = ref('')
const refundQueryingIds = ref(new Set<number>())
const manualStripeRefundId = ref('')
const orderAuditLogs = ref<AuditLog[]>([])
const creditedAmountSymbol = currencySymbol('USD')

function paymentAmountSymbol(order: PaymentOrder | null | undefined): string {
  return currencySymbol(order?.currency)
}

let debounceTimer: ReturnType<typeof setTimeout> | null = null
function debounceLoadOrders() {
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => loadOrders(), 300)
}

async function loadOrders() {
  ordersLoading.value = true
  try {
    const res = await adminPaymentAPI.getOrders({
      page: orderPagination.page, page_size: orderPagination.page_size,
      keyword: orderSearch.value || undefined, status: orderFilters.status || undefined,
      payment_type: orderFilters.payment_type || undefined, order_type: orderFilters.order_type || undefined,
    })
    orders.value = res.data.items || []
    orderPagination.total = res.data.total || 0
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally { ordersLoading.value = false }
}

function handleOrderPageChange(page: number) { orderPagination.page = page; loadOrders() }
function handleOrderPageSizeChange(size: number) { orderPagination.page_size = size; orderPagination.page = 1; loadOrders() }

const statusFilterOptions = computed(() => [
  { value: '', label: t('payment.admin.allStatuses') },
  { value: 'PENDING', label: t('payment.status.pending') },
  { value: 'PAID', label: t('payment.status.paid') },
  { value: 'COMPLETED', label: t('payment.status.completed') },
  { value: 'EXPIRED', label: t('payment.status.expired') },
  { value: 'CANCELLED', label: t('payment.status.cancelled') },
  { value: 'FAILED', label: t('payment.status.failed') },
  { value: 'REFUNDED', label: t('payment.status.refunded') },
  { value: 'REFUND_REQUESTED', label: t('payment.status.refund_requested') },
  { value: 'REFUND_PENDING', label: t('payment.status.refund_pending') },
  { value: 'REFUND_FAILED', label: t('payment.status.refund_failed') },
])

const paymentTypeFilterOptions = computed(() => [
  { value: '', label: t('payment.admin.allPaymentTypes') },
  { value: 'alipay', label: t('payment.methods.alipay') },
  { value: 'wxpay', label: t('payment.methods.wxpay') },
  { value: 'stripe', label: t('payment.methods.stripe') },
  { value: 'airwallex', label: t('payment.methods.airwallex') },
  { value: 'bepusdt_local', label: t('payment.methods.bepusdt_local') },
  { value: 'bepusdt', label: t('payment.methods.bepusdt') },
  { value: 'waffo', label: t('payment.methods.waffo') },
])

const orderTypeFilterOptions = computed(() => [
  { value: '', label: t('payment.admin.allOrderTypes') },
  { value: 'balance', label: t('payment.admin.balanceOrder') },
  { value: 'subscription', label: t('payment.admin.subscriptionOrder') },
])

async function showOrderDetail(order: PaymentOrder) {
  selectedOrder.value = order
  manualStripeRefundId.value = ''
  orderAuditLogs.value = []
  showDetailDialog.value = true
  await refreshOrderDetail(order.id)
}

async function refreshOrderDetail(orderId: number) {
  const request = ++orderDetailRequest
  try {
    const res = await adminPaymentAPI.getOrder(orderId)
    if (request !== orderDetailRequest) return
    const data = res.data as unknown as Record<string, unknown>
    if (data.order) {
      selectedOrder.value = data.order as PaymentOrder
    } else if (typeof data.id === 'number') {
      selectedOrder.value = data as unknown as PaymentOrder
    }
    orderAuditLogs.value = ((data.auditLogs || data.audit_logs || []) as unknown) as AuditLog[]
    return selectedOrder.value?.id === orderId
  } catch (err: unknown) {
    if (request !== orderDetailRequest) return
    if (!selectedOrder.value) {
      appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
    }
    return false
  }
}

async function openOrderById(orderId: number) {
  if (!Number.isSafeInteger(orderId) || orderId <= 0) return
  manualStripeRefundId.value = ''
  orderAuditLogs.value = []
  selectedOrder.value = null
  showDetailDialog.value = true
  if (await refreshOrderDetail(orderId) === false) closeOrderDetail()
}

function closeOrderDetail() {
  orderDetailRequest++
  showDetailDialog.value = false
}

async function handleCancelOrder(order: PaymentOrder) {
  try { await adminPaymentAPI.cancelOrder(order.id); appStore.showSuccess(t('payment.admin.orderCancelled')); loadOrders() }
  catch (err: unknown) { appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error'))) }
}

async function handleRetryOrder(order: PaymentOrder) {
  try { await adminPaymentAPI.retryRecharge(order.id); appStore.showSuccess(t('payment.admin.retrySuccess')); loadOrders() }
  catch (err: unknown) { appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error'))) }
}

function openRefundDialog(order: PaymentOrder) {
  selectedOrder.value = order
  refundRequireForce.value = false
  refundWarning.value = ''
  showRefundDialog.value = true
}

function closeRefundDialog() {
  showRefundDialog.value = false
  refundRequireForce.value = false
  refundWarning.value = ''
}

function isRefundPendingWarning(warning: string | undefined): boolean {
  return /pending|处理中|待/.test(String(warning || '').toLowerCase())
}

async function handleRefund(data: { amount: number; reason: string; deduct_balance: boolean; force: boolean }) {
  if (!selectedOrder.value) return
  refundSubmitting.value = true
  try {
    const res = await adminPaymentAPI.refundOrder(selectedOrder.value.id, { amount: data.amount, reason: data.reason, deduct_balance: data.deduct_balance, force: data.force })
    if (res.data.success) {
      appStore.showSuccess(t('payment.admin.refundSuccess'))
      closeRefundDialog()
      loadOrders()
      return
    }
    if (isRefundPendingWarning(res.data.warning)) {
      appStore.showSuccess(t('payment.admin.refundPending'))
      closeRefundDialog()
      loadOrders()
      return
    }
    if (res.data.require_force) {
      // Backend needs an explicit force confirmation (e.g. the user spent their
      // balance after requesting the refund). Keep the dialog open and surface
      // the force checkbox instead of dropping the admin back to the list.
      refundRequireForce.value = true
      refundWarning.value = res.data.warning || ''
      return
    }
    appStore.showError(res.data.warning || t('common.error'))
  } catch (err: unknown) { appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error'))) }
  finally { refundSubmitting.value = false }
}

async function handleQueryRefund(order: PaymentOrder, refundId?: string) {
  refundQueryingIds.value = new Set(refundQueryingIds.value).add(order.id)
  try {
    const res = await adminPaymentAPI.queryRefund(order.id, refundId)
    if (res.data.success) {
      appStore.showSuccess(t('payment.admin.refundSuccess'))
      manualStripeRefundId.value = ''
    } else if (isRefundPendingWarning(res.data.warning)) {
      appStore.showSuccess(t('payment.admin.refundPending'))
    } else {
      appStore.showError(res.data.warning || t('common.error'))
    }
    loadOrders()
    if (showDetailDialog.value && selectedOrder.value?.id === order.id) {
      await refreshOrderDetail(order.id)
    }
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    const next = new Set(refundQueryingIds.value)
    next.delete(order.id)
    refundQueryingIds.value = next
  }
}

function formatDateTime(dateStr: string): string { return formatOrderDateTime(dateStr) }

function parseOrderIdQuery(raw: unknown): number | null {
  const value = Array.isArray(raw) ? raw[0] : raw
  if (typeof value !== 'string' || !/^\d+$/.test(value.trim())) return null
  const parsed = Number(value.trim())
  return Number.isSafeInteger(parsed) && parsed > 0 ? parsed : null
}

watch(
  () => route.query.order_id,
  (raw) => {
    const orderId = parseOrderIdQuery(raw)
    if (orderId) {
      void openOrderById(orderId)
    }
  }
)

onMounted(() => {
  void loadOrders()
  const orderId = parseOrderIdQuery(route.query.order_id)
  if (orderId) {
    void openOrderById(orderId)
  }
})
</script>
