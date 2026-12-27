<template>
  <BaseDialog
    :show="show"
    :title="t('payment.admin.orderDetail')"
    width="wide"
    @close="emit('close')"
  >
    <div v-if="order" class="space-y-4">
      <div class="grid grid-cols-2 gap-4 tabular-nums">
        <div>
          <p class="text-xs text-muted">{{ t('payment.orders.orderId') }}</p>
          <p class="font-mono text-sm font-medium text-highlighted">#{{ order.id }}</p>
        </div>
        <div>
          <p class="text-xs text-muted">{{ t('payment.orders.status') }}</p>
          <div class="mt-0.5">
            <OrderStatusBadge :status="order.status" />
          </div>
        </div>
        <div>
          <p class="text-xs text-muted">{{ t('payment.orders.baseAmount') }}</p>
          <p class="text-sm font-medium text-highlighted">{{ paymentAmountSymbol }}{{ baseAmount.toFixed(2) }}</p>
        </div>
        <div v-if="order.fee_rate > 0">
          <p class="text-xs text-muted">{{ t('payment.orders.fee') }} ({{ order.fee_rate }}%)</p>
          <p class="text-sm font-medium text-highlighted">{{ paymentAmountSymbol }}{{ feeAmount.toFixed(2) }}</p>
        </div>
        <div>
          <p class="text-xs text-muted">{{ t('payment.orders.payAmount') }}</p>
          <p class="text-sm font-medium text-highlighted">{{ paymentAmountSymbol }}{{ order.pay_amount.toFixed(2) }}</p>
        </div>
        <div v-if="(order.bonus_amount ?? 0) > 0">
          <p class="text-xs text-muted">{{ t('payment.orders.bonusAmount') }}</p>
          <p class="text-sm font-medium text-warning">+{{ creditedAmountSymbol }}{{ (order.bonus_amount ?? 0).toFixed(2) }}</p>
        </div>
        <div v-if="order.amount !== order.pay_amount || (order.bonus_amount ?? 0) > 0">
          <p class="text-xs text-muted">{{ t('payment.orders.creditedAmount') }}</p>
          <p class="text-sm font-medium text-highlighted">{{ creditedAmountSymbol }}{{ order.amount.toFixed(2) }}</p>
        </div>
        <div>
          <p class="text-xs text-muted">{{ t('payment.orders.paymentMethod') }}</p>
          <p class="text-sm text-default">
            {{ t('payment.methods.' + order.payment_type, order.payment_type) }}
          </p>
        </div>
        <div>
          <p class="text-xs text-muted">{{ t('payment.admin.orderType') }}</p>
          <p class="text-sm text-default">
            {{ t('payment.admin.' + order.order_type + 'Order', order.order_type) }}
          </p>
        </div>
        <div>
          <p class="text-xs text-muted">{{ t('payment.orders.userId') }}</p>
          <p class="font-mono text-sm text-default">#{{ order.user_id }}</p>
        </div>
        <div>
          <p class="text-xs text-muted">{{ t('payment.orders.createdAt') }}</p>
          <p class="text-sm text-default">{{ formatDateTime(order.created_at) }}</p>
        </div>
        <div>
          <p class="text-xs text-muted">{{ t('payment.admin.expiresAt') }}</p>
          <p class="text-sm text-default">{{ formatDateTime(order.expires_at) }}</p>
        </div>
        <div v-if="order.paid_at">
          <p class="text-xs text-muted">{{ t('payment.admin.paidAt') }}</p>
          <p class="text-sm text-default">{{ formatDateTime(order.paid_at) }}</p>
        </div>
        <div v-if="order.completed_at">
          <p class="text-xs text-muted">{{ t('payment.admin.completedAt') }}</p>
          <p class="text-sm text-default">{{ formatDateTime(order.completed_at) }}</p>
        </div>
        <div
          v-if="order.usdt_invoice"
          class="col-span-2 min-w-0 space-y-1.5 rounded-xl border border-default bg-muted/30 p-3.5"
        >
          <p class="text-xs font-medium text-muted">{{ networkLabel(order.usdt_invoice.chain) }}</p>
          <p class="font-mono text-sm font-semibold tabular-nums text-highlighted">{{ order.usdt_invoice.amount }} USDT</p>
          <p class="select-all break-all font-mono text-xs text-default">{{ order.usdt_invoice.address }}</p>
          <p v-if="order.payment_trade_no" class="break-all font-mono text-xs text-muted">
            TxID · <span class="select-all text-highlighted">{{ order.payment_trade_no }}</span>
          </p>
        </div>
      </div>

      <div
        v-if="order.refund_amount"
        class="rounded-xl border border-error/25 bg-error/8 p-3.5"
      >
        <h4 class="mb-2 text-sm font-semibold text-error">
          {{ t('payment.admin.refundInfo') }}
        </h4>
        <div class="grid grid-cols-2 gap-2 text-sm tabular-nums">
          <div>
            <span class="text-muted">{{ t('payment.admin.refundAmount') }}:</span>
            <span class="ml-1 font-medium text-error">{{ creditedAmountSymbol }}{{ order.refund_amount.toFixed(2) }}</span>
          </div>
          <div v-if="order.refund_reason" class="col-span-2">
            <span class="text-muted">{{ t('payment.admin.refundReason') }}:</span>
            <span class="ml-1 text-highlighted">{{ order.refund_reason }}</span>
          </div>
        </div>
      </div>

      <div class="flex items-center justify-end gap-2 border-t border-default pt-4">
        <UButton
          v-if="order.status === 'PENDING'"
          type="button"
          color="warning"
          variant="subtle"
          size="sm"
          @click="emit('cancel', order)"
        >
          {{ t('payment.orders.cancel') }}
        </UButton>
        <UButton
          v-if="order.status === 'FAILED'"
          type="button"
          color="neutral"
          variant="outline"
          size="sm"
          @click="emit('retry', order)"
        >
          {{ t('payment.admin.retry') }}
        </UButton>
        <UButton
          v-if="canRefund(order)"
          type="button"
          color="error"
          variant="subtle"
          size="sm"
          @click="emit('refund', order)"
        >
          {{ t('payment.admin.refund') }}
        </UButton>
      </div>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { networkLabel } from '@/api/usdt'
import BaseDialog from '@/components/common/BaseDialog.vue'
import OrderStatusBadge from '@/components/payment/OrderStatusBadge.vue'
import type { PaymentOrder } from '@/types/payment'
import { canRefund as canRefundStatus, formatOrderDateTime } from '@/components/payment/orderUtils'
import { currencySymbol } from '@/components/payment/currency'

const { t } = useI18n()

const props = defineProps<{
  show: boolean
  order: PaymentOrder | null
}>()

const creditedAmountSymbol = currencySymbol('USD')

const paymentAmountSymbol = computed(() => currencySymbol(props.order?.currency))

/** 充值金额 (base amount before fee) = pay_amount - fee = pay_amount / (1 + fee_rate/100) */
const baseAmount = computed(() => {
  if (!props.order) return 0
  const feeRate = Number(props.order.fee_rate) || 0
  if (feeRate <= 0) return props.order.pay_amount
  return props.order.pay_amount / (1 + feeRate / 100)
})

/** 手续费 = pay_amount - baseAmount */
const feeAmount = computed(() => {
  if (!props.order) return 0
  const feeRate = Number(props.order.fee_rate) || 0
  if (feeRate <= 0) return 0
  return props.order.pay_amount - baseAmount.value
})

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'cancel', order: PaymentOrder): void
  (e: 'retry', order: PaymentOrder): void
  (e: 'refund', order: PaymentOrder): void
}>()

function canRefund(order: PaymentOrder): boolean {
  return order.payment_type !== 'bepusdt_local' && canRefundStatus(order.status)
}

function formatDateTime(dateStr: string): string {
  return formatOrderDateTime(dateStr)
}
</script>
