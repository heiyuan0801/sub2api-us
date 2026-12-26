<template>
  <BaseDialog
    :show="show"
    :title="t('payment.admin.refundOrder')"
    width="normal"
    @close="emit('cancel')"
  >
    <form id="refund-form" @submit.prevent="handleSubmit" class="space-y-4">
      <!-- Refund Request Info -->
      <div
        v-if="order?.refund_requested_at || order?.refund_request_reason"
        class="rounded-xl border border-purple-500/20 bg-purple-500/[0.06] p-3.5"
      >
        <div class="flex items-center gap-2 text-sm font-medium text-purple-700 dark:text-purple-300">
          <UIcon name="i-kubai-info" class="size-4 shrink-0" aria-hidden="true" />
          {{ t('payment.admin.refundRequestInfo') }}
        </div>
        <div v-if="order?.refund_requested_at" class="mt-2 flex justify-between text-sm">
          <span class="text-muted">{{ t('payment.admin.refundRequestedAt') }}</span>
          <span class="tabular-nums text-highlighted">{{ formatDateTime(order.refund_requested_at) }}</span>
        </div>
        <div v-if="order?.refund_request_reason" class="mt-1 text-sm">
          <span class="text-muted">{{ t('payment.admin.refundRequestReason') }}:</span>
          <span class="ml-1 text-highlighted">{{ order.refund_request_reason }}</span>
        </div>
      </div>

      <!-- Order Info -->
      <div class="divide-y divide-default rounded-xl border border-default bg-muted/40 px-3.5">
        <div class="flex justify-between py-2.5 text-sm">
          <span class="text-muted">{{ t('payment.orders.orderId') }}</span>
          <span class="font-mono font-medium tabular-nums text-highlighted">#{{ order?.id }}</span>
        </div>
        <div class="flex justify-between py-2.5 text-sm">
          <span class="text-muted">{{ t('payment.orders.creditedAmount') }}</span>
          <span class="font-medium tabular-nums text-highlighted">{{ creditedAmountSymbol }}{{ order?.amount?.toFixed(2) }}</span>
        </div>
        <div class="flex justify-between py-2.5 text-sm">
          <span class="text-muted">{{ t('payment.orders.payAmount') }}</span>
          <span class="font-medium tabular-nums text-highlighted">{{ paymentAmountSymbol }}{{ order?.pay_amount?.toFixed(2) }}</span>
        </div>
        <div v-if="actuallyRefunded > 0" class="flex justify-between py-2.5 text-sm">
          <span class="text-muted">{{ t('payment.admin.alreadyRefunded') }}</span>
          <span class="font-medium tabular-nums text-error">{{ creditedAmountSymbol }}{{ actuallyRefunded.toFixed(2) }}</span>
        </div>
      </div>

      <!-- Deduct Balance -->
      <div>
        <div class="flex items-center gap-2">
          <input
            id="deduct-balance"
            v-model="form.deduct_balance"
            type="checkbox"
            :disabled="userStripeRefund"
            class="h-4 w-4 rounded border-accented accent-primary"
          />
          <label for="deduct-balance" class="text-sm text-default">
            {{ t('payment.admin.deductBalance') }}
          </label>
          <span class="text-xs text-muted">{{ t('payment.admin.deductBalanceHint') }}</span>
        </div>

        <!-- User Balance Info (when deduct_balance is checked) -->
        <div v-if="form.deduct_balance && userBalance != null" class="mt-3 grid grid-cols-2 gap-3">
          <div class="rounded-xl border border-default bg-muted/40 p-3 text-sm">
            <div class="text-xs text-muted">{{ t('payment.admin.userBalance') }}</div>
            <div class="mt-1 font-semibold tabular-nums text-highlighted">{{ creditedAmountSymbol }}{{ userBalance.toFixed(2) }}</div>
          </div>
          <div class="rounded-xl border border-default bg-muted/40 p-3 text-sm">
            <div class="text-xs text-muted">{{ t('payment.admin.orderAmount') }}</div>
            <div class="mt-1 font-semibold tabular-nums text-highlighted">{{ creditedAmountSymbol }}{{ order?.amount?.toFixed(2) }}</div>
          </div>
        </div>

        <!-- Insufficient balance warning -->
        <UAlert
          v-if="form.deduct_balance && balanceInsufficient"
          color="warning"
          variant="subtle"
          icon="i-kubai-triangle-alert"
          :description="t('payment.admin.insufficientBalance')"
          class="mt-2.5"
        />

        <!-- No deduction info -->
        <UAlert
          v-if="!form.deduct_balance"
          color="info"
          variant="subtle"
          icon="i-kubai-info"
          :description="t('payment.admin.noDeduction')"
          class="mt-2.5"
        />
      </div>

      <!-- Refund Amount -->
      <div>
        <label class="input-label">{{ t('payment.admin.refundAmount') }}</label>
        <div class="relative">
          <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-sm text-muted">{{ creditedAmountSymbol }}</span>
          <input
            v-model.number="form.amount"
            type="number"
            step="0.01"
            min="0.01"
            :max="maxRefundable"
            class="input pl-7 tabular-nums"
            required
          />
        </div>
        <p class="mt-1 text-xs tabular-nums text-muted">
          {{ t('payment.admin.maxRefundable') }}: {{ creditedAmountSymbol }}{{ maxRefundable.toFixed(2) }}
        </p>
      </div>

      <!-- Reason -->
      <div>
        <label class="input-label">{{ t('payment.admin.refundReason') }}</label>
        <textarea
          v-model="form.reason"
          rows="3"
          class="input h-auto py-2"
          :placeholder="t('payment.admin.refundReasonPlaceholder')"
          required
        ></textarea>
      </div>

      <!-- Warning -->
      <UAlert
        v-if="warning"
        color="warning"
        variant="subtle"
        icon="i-kubai-triangle-alert"
        :description="warning"
      />

      <!-- Force Refund -->
      <div v-if="requireForce" class="flex items-center gap-2">
        <input
          id="force-refund"
          v-model="form.force"
          type="checkbox"
          class="h-4 w-4 rounded border-accented accent-error"
        />
        <label for="force-refund" class="text-sm font-medium text-error">
          {{ t('payment.admin.forceRefund') }}
        </label>
      </div>
    </form>

    <template #footer>
      <div class="flex justify-end gap-2.5">
        <UButton type="button" color="neutral" variant="outline" @click="emit('cancel')">
          {{ t('common.cancel') }}
        </UButton>
        <UButton
          type="submit"
          form="refund-form"
          color="error"
          :loading="submitting"
          :disabled="submitting || form.amount <= 0 || (requireForce && !form.force)"
        >
          {{ submitting ? t('common.processing') : t('payment.admin.confirmRefund') }}
        </UButton>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { reactive, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import type { PaymentOrder } from '@/types/payment'
import { formatOrderDateTime } from '@/components/payment/orderUtils'
import { currencySymbol } from '@/components/payment/currency'

const { t } = useI18n()

const props = defineProps<{
  show: boolean
  order: PaymentOrder | null
  submitting?: boolean
  userBalance?: number | null
  requireForce?: boolean
  warning?: string
}>()

const emit = defineEmits<{
  (e: 'confirm', data: { amount: number; reason: string; deduct_balance: boolean; force: boolean }): void
  (e: 'cancel'): void
}>()

const creditedAmountSymbol = currencySymbol('USD')

const paymentAmountSymbol = computed(() => currencySymbol(props.order?.currency))
const userStripeRefund = computed(() => props.order?.payment_type === 'stripe' && Boolean(props.order.refund_requested_at))

const form = reactive({
  amount: 0,
  reason: '',
  deduct_balance: true,
  force: false,
})

// In REFUND_REQUESTED / REFUND_PENDING status, refund_amount is requested/pending, not actually refunded.
// Only PARTIALLY_REFUNDED / REFUNDED have real refund amounts.
const actuallyRefunded = computed(() => {
  if (!props.order) return 0
  const s = props.order.status
  if (s === 'PARTIALLY_REFUNDED' || s === 'REFUNDED') return props.order.refund_amount || 0
  return 0
})

const maxRefundable = computed(() => {
  if (!props.order) return 0
  const remaining = props.order.amount - actuallyRefunded.value
  return userStripeRefund.value ? Math.min(remaining, props.order.refund_amount) : remaining
})

const balanceInsufficient = computed(() => {
  if (props.userBalance == null || !props.order) return false
  return props.userBalance < form.amount
})

watch(() => props.show, (val) => {
  if (val && props.order) {
    // For REFUND_REQUESTED, pre-fill with the requested amount
    if (props.order.status === 'REFUND_REQUESTED' && props.order.refund_amount) {
      form.amount = props.order.refund_amount
    } else {
      form.amount = maxRefundable.value
    }
    form.reason = props.order.refund_request_reason || ''
    form.deduct_balance = true
    form.force = false
  }
})

function formatDateTime(dateStr: string): string {
  return formatOrderDateTime(dateStr)
}

function handleSubmit() {
  if (form.amount <= 0 || form.amount > maxRefundable.value) return
  if (props.requireForce && !form.force) return
  emit('confirm', { ...form })
}
</script>
