<template>
  <UBadge
    size="sm"
    variant="subtle"
    :color="statusMeta.color"
    :data-status="status"
    :class="['payment-order-status font-medium', statusMeta.extraClass]"
  >
    {{ statusLabel }}
  </UBadge>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { OrderStatus } from '@/types/payment'

type BadgeColor = 'primary' | 'secondary' | 'success' | 'info' | 'warning' | 'error' | 'neutral'

interface StatusMeta {
  key: string
  color: BadgeColor
  extraClass?: string
}

const props = defineProps<{
  status: OrderStatus
}>()

const { t } = useI18n()

const REFUNDED_PURPLE_CLASS =
  'bg-purple-500/10 text-purple-700 ring-purple-500/20 dark:bg-purple-400/10 dark:text-purple-300 dark:ring-purple-400/20'

const statusMap: Record<OrderStatus, StatusMeta> = {
  PENDING: { key: 'payment.status.pending', color: 'warning' },
  PAID: { key: 'payment.status.paid', color: 'info' },
  RECHARGING: { key: 'payment.status.recharging', color: 'info' },
  COMPLETED: { key: 'payment.status.completed', color: 'success' },
  EXPIRED: { key: 'payment.status.expired', color: 'neutral' },
  CANCELLED: { key: 'payment.status.cancelled', color: 'neutral' },
  FAILED: { key: 'payment.status.failed', color: 'error' },
  REFUND_REQUESTED: { key: 'payment.status.refund_requested', color: 'warning' },
  REFUNDING: { key: 'payment.status.refunding', color: 'warning' },
  REFUND_PENDING: { key: 'payment.status.refund_pending', color: 'warning' },
  REFUNDED: { key: 'payment.status.refunded', color: 'neutral', extraClass: REFUNDED_PURPLE_CLASS },
  PARTIALLY_REFUNDED: {
    key: 'payment.status.partially_refunded',
    color: 'neutral',
    extraClass: REFUNDED_PURPLE_CLASS,
  },
  REFUND_FAILED: { key: 'payment.status.refund_failed', color: 'error' },
}

const statusMeta = computed<StatusMeta>(() => {
  return statusMap[props.status] ?? { key: '', color: 'neutral' }
})

const statusLabel = computed(() => {
  return statusMeta.value.key ? t(statusMeta.value.key) : props.status
})
</script>
