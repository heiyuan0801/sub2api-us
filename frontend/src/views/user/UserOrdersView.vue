<template>
  <AppLayout>
    <div class="space-y-6">
      <PageHeader :title="t('nav.myOrders')">
        <template #actions>
          <UButton color="primary" size="sm" @click="router.push('/purchase')">
            {{ t('payment.result.backToRecharge') }}
          </UButton>
        </template>
      </PageHeader>

      <!-- Filters -->
      <div class="rounded-xl border border-default bg-default p-3.5 shadow-none">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <Select v-model="currentFilter" :options="statusFilters" class="w-40" @change="handlePageChange(1)" />
          <div class="flex items-center gap-2">
            <UButton
              type="button"
              color="neutral"
              variant="outline"
              size="sm"
              :disabled="loading"
              :title="t('common.refresh')"
              @click="fetchOrders"
            >
              <Icon name="refresh" size="xs" :stroke-width="1.75" :class="loading ? 'animate-spin' : ''" />
              <span>{{ t('common.refresh') }}</span>
            </UButton>
          </div>
        </div>
      </div>

      <!-- Table -->
      <div class="overflow-hidden rounded-xl border border-default bg-default shadow-none">
      <OrderTable :orders="orders" :loading="loading">
        <template #actions="{ row }">
          <div class="flex items-center gap-2">
            <RouterLink
              v-if="row.usdt_invoice && row.status === 'PENDING' && Date.parse(row.expires_at) > Date.now()"
              class="inline-flex h-7 items-center gap-1 rounded-md px-2 text-xs font-medium text-success transition-colors hover:bg-success/10"
              :to="{ path: '/purchase', query: { usdt_order: row.id } }"
            >
              <UIcon name="i-kubai-qr-code" class="size-3.5" aria-hidden="true" />
              <span>{{ t('usdt.local.resume') }}</span>
            </RouterLink>
            <button
              v-if="row.status === 'PENDING'"
              type="button"
              @click="handleCancel(row.id)"
              class="inline-flex h-7 items-center gap-1 rounded-md px-2 text-xs font-medium text-warning transition-colors hover:bg-warning/10"
            >
              <Icon name="x" size="xs" />
              <span>{{ t('payment.orders.cancel') }}</span>
            </button>
            <button
              v-if="canDownloadReceipt(row)"
              type="button"
              :data-testid="`download-receipt-btn-${row.id}`"
              @click="openReceiptDialog(row)"
              class="inline-flex h-7 items-center gap-1 rounded-md px-2 text-xs font-medium text-primary transition-colors hover:bg-primary/10"
            >
              <Icon name="document" size="xs" />
              <span>{{ t('payment.receipt.downloadButton') }}</span>
            </button>
            <button
              v-if="canRequestRefund(row)"
              type="button"
              @click="openRefundDialog(row)"
              class="inline-flex h-7 items-center gap-1 rounded-md px-2 text-xs font-medium text-purple-600 transition-colors hover:bg-purple-500/10 dark:text-purple-400"
            >
              <Icon name="dollar" size="xs" />
              <span>{{ t('payment.orders.requestRefund') }}</span>
            </button>
          </div>
        </template>
      </OrderTable>
      </div>

      <!-- Pagination -->
      <Pagination
        v-if="pagination.total > 0"
        :page="pagination.page"
        :total="pagination.total"
        :page-size="pagination.page_size"
        @update:page="handlePageChange"
        @update:pageSize="handlePageSizeChange"
      />
    </div>

    <!-- Cancel Confirm Dialog -->
    <BaseDialog :show="!!cancelTargetId" :title="t('payment.orders.cancel')" width="narrow" @close="cancelTargetId = null">
      <p class="text-sm text-muted-foreground">{{ t('payment.confirmCancel') }}</p>
      <template #footer>
        <div class="flex justify-end gap-2.5">
          <button type="button" class="btn btn-secondary h-9 px-3.5 text-sm" @click="cancelTargetId = null">{{ t('common.cancel') }}</button>
          <button type="button" class="btn btn-danger h-9 px-3.5 text-sm" :disabled="actionLoading" @click="confirmCancel">{{ actionLoading ? t('common.processing') : t('payment.orders.cancel') }}</button>
        </div>
      </template>
    </BaseDialog>

    <!-- Refund Dialog -->
    <BaseDialog :show="!!refundTarget" :title="t('payment.orders.requestRefund')" @close="closeRefundDialog">
      <div v-if="refundTarget" class="space-y-4">
        <div class="divide-y divide-border/70 rounded-xl border border-border/80 bg-muted/40 px-4">
          <div class="flex justify-between py-3 text-sm">
            <span class="text-muted-foreground">{{ t('payment.orders.orderId') }}</span>
            <span class="font-mono font-medium tabular-nums text-foreground">#{{ refundTarget.id }}</span>
          </div>
          <div class="flex justify-between py-3 text-sm">
            <span class="text-muted-foreground">{{ t('payment.orders.amount') }}</span>
            <span class="font-semibold tabular-nums text-foreground">${{ refundTarget.amount.toFixed(2) }}</span>
          </div>
          <template v-if="refundQuote">
            <div class="flex justify-between py-3 text-sm">
              <span class="text-muted-foreground">{{ t('payment.refundQuoteCredits') }}</span>
              <span class="font-semibold tabular-nums text-foreground">{{ formatPaymentAmount(refundQuote.credit_amount, 'USD', locale) }}</span>
            </div>
            <div class="flex justify-between py-3 text-sm">
              <span class="text-muted-foreground">{{ t('payment.refundQuotePayment') }}</span>
              <span class="font-semibold tabular-nums text-foreground">{{ formatPaymentAmount(refundQuote.pay_amount, refundQuote.currency, locale) }}</span>
            </div>
          </template>
        </div>
        <p v-if="refundQuoteLoading" class="text-sm text-muted" role="status">{{ t('common.loading') }}</p>
        <UAlert
          v-else-if="refundQuoteError"
          color="error"
          variant="subtle"
          icon="i-kubai-circle-alert"
          role="alert"
          :description="refundQuoteError"
        />
        <div>
          <label class="mb-1.5 block text-sm font-medium text-foreground">{{ t('payment.refundReason') }}</label>
          <textarea
            v-model="refundReason"
            rows="3"
            class="w-full rounded-xl border border-border bg-background px-3.5 py-2.5 text-sm text-foreground placeholder:text-muted-foreground focus:border-ring focus:outline-none focus:ring-2 focus:ring-ring/20"
            :placeholder="t('payment.refundReasonPlaceholder')"
          />
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end gap-2.5">
          <button type="button" class="btn btn-secondary h-9 px-3.5 text-sm" :disabled="actionLoading" @click="closeRefundDialog">{{ t('common.cancel') }}</button>
          <button type="button" class="btn btn-primary h-9 px-3.5 text-sm" :disabled="actionLoading || !refundQuote || !refundReason.trim()" @click="confirmRefund">{{ actionLoading ? t('common.processing') : t('payment.orders.requestRefund') }}</button>
        </div>
      </template>
    </BaseDialog>

    <!-- Payment Receipt Preview & Download Dialog -->
    <BaseDialog
      :show="!!receiptOrder"
      :title="t('payment.receipt.dialogTitle')"
      width="wide"
      @close="closeReceiptDialog"
    >
      <div v-if="receiptLoading" class="flex items-center justify-center py-10 text-sm text-muted" role="status">
        {{ t('common.loading') }}
      </div>

      <UAlert
        v-else-if="receiptError"
        color="error"
        variant="subtle"
        icon="i-kubai-circle-alert"
        role="alert"
        :description="receiptError"
      />

      <div v-else-if="receiptData" class="space-y-4" data-testid="receipt-preview">
        <!-- Non-Latin hint for printable fallback -->
        <div
          v-if="receiptHasNonLatin"
          class="rounded-xl border border-amber-200 bg-amber-50/80 px-3.5 py-2.5 text-xs text-amber-800 dark:border-amber-800/70 dark:bg-amber-950/30 dark:text-amber-300"
        >
          {{ t('payment.receipt.nonLatinHint') }}
        </div>

        <!-- Receipt Summary Card -->
        <div class="rounded-xl border border-border/80 bg-muted/30 p-4 space-y-4">
          <div class="flex flex-wrap items-start justify-between gap-3 border-b border-border/70 pb-3">
            <div>
              <p class="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                {{ receiptData.document_title || t('payment.receipt.documentTitle') }}
              </p>
              <p class="mt-0.5 text-base font-semibold text-foreground">
                {{ receiptData.seller.name }}
              </p>
              <p v-if="receiptData.seller.email" class="text-xs text-muted-foreground">
                {{ receiptData.seller.email }}
              </p>
            </div>
            <div class="text-right text-xs text-muted-foreground space-y-0.5">
              <p class="font-mono font-semibold text-foreground">{{ receiptData.receipt_number }}</p>
              <p>{{ t('payment.receipt.orderId') }}: #{{ receiptData.order_id }}</p>
              <p v-if="receiptData.paid_at">{{ t('payment.receipt.paidDate') }}: {{ formatReceiptDisplayDate(receiptData.paid_at) }}</p>
            </div>
          </div>

          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 text-xs">
            <div class="space-y-1">
              <div class="flex items-center justify-between gap-2">
                <span class="font-semibold uppercase tracking-wide text-muted-foreground">{{ t('payment.receipt.billTo') }}</span>
                <button
                  type="button"
                  class="text-xs font-medium text-primary-600 hover:underline dark:text-primary-400"
                  data-testid="toggle-receipt-billing-edit"
                  @click="editingReceiptBilling = !editingReceiptBilling"
                >
                  {{ editingReceiptBilling ? t('common.cancel') : t('payment.receipt.editBillingInfo') }}
                </button>
              </div>
              <p class="font-medium text-foreground">{{ receiptData.buyer.name || receiptData.buyer.email }}</p>
              <p v-if="receiptData.buyer.email && receiptData.buyer.email !== receiptData.buyer.name" class="text-muted-foreground">
                {{ receiptData.buyer.email }}
              </p>
              <p v-if="receiptData.buyer.address" class="whitespace-pre-line text-muted-foreground">
                {{ receiptData.buyer.address }}
              </p>
              <p v-if="receiptData.buyer.country" class="text-muted-foreground">{{ receiptData.buyer.country }}</p>
              <p v-if="receiptData.buyer.tax_id" class="font-mono text-muted-foreground">
                {{ t('payment.receipt.taxId') }}: {{ receiptData.buyer.tax_id }}
              </p>
              <p v-if="isBuyerBillingEmpty && !editingReceiptBilling" class="pt-1 text-amber-600 dark:text-amber-400">
                {{ t('payment.receipt.billingEmptyPrompt') }}
              </p>
            </div>

            <div class="space-y-1.5">
              <p class="font-semibold uppercase tracking-wide text-muted-foreground">{{ t('payment.receipt.paymentDetails') }}</p>
              <div class="flex justify-between gap-2">
                <span class="text-muted-foreground">{{ t('payment.receipt.description') }}</span>
                <span class="text-right font-medium text-foreground">{{ receiptData.item_description }}</span>
              </div>
              <div class="flex justify-between gap-2">
                <span class="text-muted-foreground">{{ t('payment.receipt.creditIssued') }}</span>
                <span class="font-semibold tabular-nums text-foreground">${{ receiptData.credit_amount.toFixed(2) }} USD</span>
              </div>
              <div class="flex justify-between gap-2">
                <span class="text-muted-foreground">{{ t('payment.receipt.totalPaid') }}</span>
                <span class="font-semibold tabular-nums text-foreground">
                  {{ formatPaymentAmount(receiptData.pay_amount, receiptData.currency, locale) }}
                </span>
              </div>
              <div v-if="receiptData.refund_amount > 0" class="flex justify-between gap-2 text-red-600 dark:text-red-400">
                <span>{{ t('payment.receipt.refunded') }}</span>
                <span class="font-semibold tabular-nums">
                  -{{ formatPaymentAmount(receiptData.refund_amount, receiptData.currency, locale) }}
                </span>
              </div>
            </div>
          </div>

          <p class="border-t border-border/70 pt-3 text-[11px] leading-5 text-muted-foreground">
            {{ t('payment.receipt.nonTaxInvoiceNotice') }}
          </p>
        </div>

        <!-- Inline Buyer Billing Info Editor -->
        <div
          v-if="editingReceiptBilling"
          class="rounded-xl border border-border bg-card p-4 space-y-3"
          data-testid="receipt-billing-editor"
        >
          <p class="text-sm font-medium text-foreground">{{ t('payment.receipt.editBillingTitle') }}</p>
          <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div>
              <label class="mb-1 block text-xs font-medium text-muted-foreground">{{ t('profile.billing.name') }}</label>
              <input
                v-model="receiptBillingForm.billing_name"
                type="text"
                maxlength="200"
                class="input text-sm"
                :placeholder="t('profile.billing.namePlaceholder')"
              />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-muted-foreground">{{ t('profile.billing.country') }}</label>
              <input
                v-model="receiptBillingForm.billing_country"
                type="text"
                maxlength="100"
                class="input text-sm"
                :placeholder="t('profile.billing.countryPlaceholder')"
              />
            </div>
            <div class="sm:col-span-2">
              <label class="mb-1 block text-xs font-medium text-muted-foreground">{{ t('profile.billing.taxId') }}</label>
              <input
                v-model="receiptBillingForm.billing_tax_id"
                type="text"
                maxlength="100"
                class="input font-mono text-sm"
                :placeholder="t('profile.billing.taxIdPlaceholder')"
              />
            </div>
            <div class="sm:col-span-2">
              <label class="mb-1 block text-xs font-medium text-muted-foreground">{{ t('profile.billing.address') }}</label>
              <textarea
                v-model="receiptBillingForm.billing_address"
                rows="2"
                maxlength="1000"
                class="input text-sm"
                :placeholder="t('profile.billing.addressPlaceholder')"
              />
            </div>
          </div>
          <div class="flex justify-end gap-2">
            <button
              type="button"
              class="btn btn-secondary btn-sm"
              :disabled="receiptBillingSaving"
              @click="editingReceiptBilling = false"
            >
              {{ t('common.cancel') }}
            </button>
            <button
              type="button"
              class="btn btn-primary btn-sm"
              :disabled="receiptBillingSaving"
              data-testid="save-receipt-billing-btn"
              @click="saveReceiptBillingInfo"
            >
              {{ receiptBillingSaving ? t('common.saving') : t('payment.receipt.saveAndUpdate') }}
            </button>
          </div>
        </div>
      </div>

      <template #footer>
        <div class="flex flex-wrap items-center justify-end gap-2.5">
          <UButton type="button" color="neutral" variant="outline" @click="closeReceiptDialog">
            {{ t('common.close') }}
          </UButton>
          <UButton
            v-if="receiptData"
            type="button"
            color="neutral"
            variant="outline"
            data-testid="print-receipt-btn"
            @click="handlePrintReceipt"
          >
            <svg
              class="size-4 shrink-0"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
              stroke-width="1.75"
              stroke-linecap="round"
              stroke-linejoin="round"
              aria-hidden="true"
            >
              <path d="M6 18H4a2 2 0 0 1-2-2v-5a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v5a2 2 0 0 1-2 2h-2" />
              <path d="M6 9V3a1 1 0 0 1 1-1h10a1 1 0 0 1 1 1v6" />
              <rect x="6" y="14" width="12" height="8" rx="1" />
            </svg>
            <span>{{ t('payment.receipt.printSavePdf') }}</span>
          </UButton>
          <UButton
            v-if="receiptData"
            type="button"
            color="primary"
            data-testid="confirm-download-receipt-pdf-btn"
            @click="handleDownloadReceiptPdf"
          >
            <Icon name="download" size="sm" />
            <span>{{ t('payment.receipt.downloadPdf') }}</span>
          </UButton>
        </div>
      </template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, useRouter } from 'vue-router'
import { useAppStore } from '@/stores'
import { paymentAPI, type RefundQuote } from '@/api/payment'
import { userAPI } from '@/api/user'
import { extractApiErrorCode, extractI18nErrorMessage } from '@/utils/apiError'
import {
  downloadReceiptPdf,
  hasNonLatinReceiptContent,
  openPrintableReceipt,
  type ReceiptPdfLabels,
} from '@/utils/receiptPdf'
import type { OrderReceipt, PaymentOrder } from '@/types/payment'
import AppLayout from '@/components/layout/AppLayout.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import Pagination from '@/components/common/Pagination.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import OrderTable from '@/components/payment/OrderTable.vue'
import { formatPaymentAmount } from '@/components/payment/currency'

const { t, locale } = useI18n()
const router = useRouter()
const appStore = useAppStore()

const loading = ref(false)
const actionLoading = ref(false)
const orders = ref<PaymentOrder[]>([])
const refundEligibleProviders = ref<Set<string>>(new Set())
const currentFilter = ref('')
const cancelTargetId = ref<number | null>(null)
const refundTarget = ref<PaymentOrder | null>(null)
const refundReason = ref('')
const refundQuote = ref<RefundQuote | null>(null)
const refundQuoteLoading = ref(false)
const refundQuoteError = ref('')
let refundQuoteRequest = 0
const receiptOrder = ref<PaymentOrder | null>(null)
const receiptData = ref<OrderReceipt | null>(null)
const receiptLoading = ref(false)
const receiptError = ref('')
const editingReceiptBilling = ref(false)
const receiptBillingSaving = ref(false)
let receiptRequestSeq = 0
const receiptBillingForm = reactive({
  billing_name: '',
  billing_address: '',
  billing_country: '',
  billing_tax_id: '',
})
const pagination = reactive({ page: 1, page_size: 20, total: 0 })

const RECEIPT_ELIGIBLE_STATUSES = new Set([
  'PAID',
  'RECHARGING',
  'COMPLETED',
  'REFUND_REQUESTED',
  'REFUNDING',
  'REFUND_PENDING',
  'PARTIALLY_REFUNDED',
  'REFUNDED',
  'REFUND_FAILED',
])

const isBuyerBillingEmpty = computed(() => {
  if (!receiptData.value) return false
  const buyer = receiptData.value.buyer
  return !buyer.address?.trim() && !buyer.country?.trim() && !buyer.tax_id?.trim()
})

const receiptHasNonLatin = computed(() =>
  receiptData.value ? hasNonLatinReceiptContent(receiptData.value) : false
)

const statusFilters = computed(() => [
  { value: '', label: t('common.all') },
  { value: 'PENDING', label: t('payment.status.pending') },
  { value: 'COMPLETED', label: t('payment.status.completed') },
  { value: 'FAILED', label: t('payment.status.failed') },
  { value: 'REFUNDED', label: t('payment.status.refunded') },
])

async function fetchOrders() {
  loading.value = true
  try {
    const res = await paymentAPI.getMyOrders({
      page: pagination.page,
      page_size: pagination.page_size,
      status: currentFilter.value || undefined,
    })
    orders.value = res.data.items || []
    pagination.total = res.data.total || 0
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    loading.value = false
  }
}

function handlePageChange(page: number) { pagination.page = page; fetchOrders() }
function handlePageSizeChange(size: number) { pagination.page_size = size; pagination.page = 1; fetchOrders() }

function handleCancel(orderId: number) { cancelTargetId.value = orderId }

async function confirmCancel() {
  if (!cancelTargetId.value) return
  actionLoading.value = true
  try {
    await paymentAPI.cancelOrder(cancelTargetId.value)
    appStore.showSuccess(t('common.success'))
    cancelTargetId.value = null
    await fetchOrders()
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    actionLoading.value = false
  }
}

function openRefundDialog(order: PaymentOrder) {
  refundTarget.value = order
  refundReason.value = ''
  void loadRefundQuote(order.id)
}

function closeRefundDialog() {
  if (actionLoading.value) return
  refundQuoteRequest++
  refundTarget.value = null
}

async function loadRefundQuote(orderId: number) {
  const request = ++refundQuoteRequest
  refundQuote.value = null
  refundQuoteLoading.value = true
  refundQuoteError.value = ''
  try {
    const { data } = await paymentAPI.getRefundQuote(orderId)
    if (request === refundQuoteRequest) refundQuote.value = data
  } catch (err: unknown) {
    if (request === refundQuoteRequest) {
      refundQuoteError.value = extractI18nErrorMessage(err, t, 'payment.errors', t('common.error'))
    }
  } finally {
    if (request === refundQuoteRequest) refundQuoteLoading.value = false
  }
}

async function confirmRefund() {
  if (!refundTarget.value || !refundQuote.value || !refundReason.value.trim() || actionLoading.value) return
  const orderId = refundTarget.value.id
  actionLoading.value = true
  try {
    await paymentAPI.requestRefund(orderId, { reason: refundReason.value.trim(), quoted_amount: refundQuote.value.credit_amount })
    appStore.showSuccess(t('common.success'))
    refundTarget.value = null
    refundReason.value = ''
    await fetchOrders()
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
    const code = extractApiErrorCode(err)
    if (code === 'REFUND_QUOTE_CHANGED' || code === 'BALANCE_NOT_ENOUGH') {
      await loadRefundQuote(orderId)
    }
  } finally {
    actionLoading.value = false
  }
}

function canRequestRefund(order: PaymentOrder): boolean {
  if (order.status !== 'COMPLETED' || order.order_type !== 'balance') return false
  if (!order.provider_instance_id) return false
  return refundEligibleProviders.value.has(order.provider_instance_id)
}

function canDownloadReceipt(order: PaymentOrder): boolean {
  return RECEIPT_ELIGIBLE_STATUSES.has(order.status)
}

function formatReceiptDisplayDate(value?: string | null): string {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toISOString().replace('T', ' ').slice(0, 16) + ' UTC'
}

function syncReceiptBillingForm(receipt: OrderReceipt) {
  receiptBillingForm.billing_name = receipt.buyer.name || ''
  receiptBillingForm.billing_address = receipt.buyer.address || ''
  receiptBillingForm.billing_country = receipt.buyer.country || ''
  receiptBillingForm.billing_tax_id = receipt.buyer.tax_id || ''
}

function buildReceiptPdfLabels(): ReceiptPdfLabels {
  return {
    documentTitle: 'Payment Receipt',
    receiptNumber: 'Receipt No.',
    issuedDate: 'Issued',
    paidDate: 'Paid',
    billTo: 'BILL TO',
    paymentDetails: 'PAYMENT DETAILS',
    orderId: 'Order ID',
    reference: 'Reference',
    paymentMethod: 'Method',
    currency: 'Currency',
    taxId: 'Tax / VAT ID',
    description: 'Description',
    type: 'Type',
    creditUsd: 'Credit (USD)',
    amountPaid: 'Amount Paid',
    bonusCredit: 'Promotional Bonus Credit',
    refunded: 'Refunded Amount',
    totalPaid: 'Total Paid',
    creditIssued: 'API Credit Issued',
    netPaid: 'Net Paid',
    nonTaxInvoiceNotice:
      'This Payment Receipt confirms payment received for prepaid API credits. It is not a VAT or tax invoice.',
  }
}

function buildLocalizedPrintLabels(): ReceiptPdfLabels {
  return {
    locale: locale.value,
    documentTitle: t('payment.receipt.documentTitle'),
    receiptNumber: t('payment.receipt.receiptNumber'),
    issuedDate: t('payment.receipt.issuedDate'),
    paidDate: t('payment.receipt.paidDate'),
    billTo: t('payment.receipt.billTo'),
    paymentDetails: t('payment.receipt.paymentDetails'),
    orderId: t('payment.receipt.orderId'),
    reference: t('payment.receipt.reference'),
    paymentMethod: t('payment.receipt.paymentMethod'),
    currency: t('payment.receipt.currency'),
    taxId: t('payment.receipt.taxId'),
    description: t('payment.receipt.description'),
    type: t('payment.receipt.type'),
    creditUsd: t('payment.receipt.creditUsd'),
    amountPaid: t('payment.receipt.amountPaid'),
    bonusCredit: t('payment.receipt.bonusCredit'),
    refunded: t('payment.receipt.refunded'),
    totalPaid: t('payment.receipt.totalPaid'),
    creditIssued: t('payment.receipt.creditIssued'),
    netPaid: t('payment.receipt.netPaid'),
    nonTaxInvoiceNotice: t('payment.receipt.nonTaxInvoiceNotice'),
  }
}

async function openReceiptDialog(order: PaymentOrder) {
  const reqId = ++receiptRequestSeq
  receiptOrder.value = order
  receiptData.value = null
  receiptError.value = ''
  editingReceiptBilling.value = false
  receiptLoading.value = true
  try {
    const { data } = await paymentAPI.getOrderReceipt(order.id)
    if (reqId !== receiptRequestSeq) return
    receiptData.value = data
    syncReceiptBillingForm(data)
  } catch (err: unknown) {
    if (reqId !== receiptRequestSeq) return
    receiptError.value = extractI18nErrorMessage(err, t, 'payment.errors', t('common.error'))
  } finally {
    if (reqId === receiptRequestSeq) receiptLoading.value = false
  }
}

function closeReceiptDialog() {
  if (receiptBillingSaving.value) return
  receiptRequestSeq++
  receiptOrder.value = null
  receiptData.value = null
  receiptError.value = ''
  editingReceiptBilling.value = false
}

async function saveReceiptBillingInfo() {
  if (!receiptOrder.value || receiptBillingSaving.value) return
  receiptBillingSaving.value = true
  try {
    await userAPI.updateBillingProfile({
      billing_name: receiptBillingForm.billing_name.trim(),
      billing_address: receiptBillingForm.billing_address.trim(),
      billing_country: receiptBillingForm.billing_country.trim(),
      billing_tax_id: receiptBillingForm.billing_tax_id.trim(),
    })
    const { data } = await paymentAPI.getOrderReceipt(receiptOrder.value.id)
    receiptData.value = data
    syncReceiptBillingForm(data)
    editingReceiptBilling.value = false
    appStore.showSuccess(t('profile.billing.saveSuccess'))
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    receiptBillingSaving.value = false
  }
}

function handleDownloadReceiptPdf() {
  if (!receiptData.value) return
  downloadReceiptPdf(receiptData.value, buildReceiptPdfLabels())
}

function handlePrintReceipt() {
  if (!receiptData.value) return
  const opened = openPrintableReceipt(receiptData.value, buildLocalizedPrintLabels())
  if (!opened) {
    appStore.showError(t('payment.receipt.popupBlocked'))
  }
}

async function loadRefundEligibility() {
  try {
    const res = await paymentAPI.getRefundEligibleProviders()
    refundEligibleProviders.value = new Set(res.data.provider_instance_ids || [])
  } catch { /* ignore — default to hiding refund button */ }
}

onMounted(() => { fetchOrders(); loadRefundEligibility() })
</script>
