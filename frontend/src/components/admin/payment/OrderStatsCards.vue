<template>
  <div class="grid grid-cols-2 gap-3 lg:grid-cols-4 lg:gap-px lg:overflow-hidden lg:rounded-xl lg:border lg:border-default lg:bg-(--ui-border)">
    <!-- Today Revenue -->
    <div class="rounded-xl border border-default bg-default p-4 shadow-none lg:rounded-none lg:border-0">
      <div class="flex items-center gap-3">
        <div class="rounded-lg bg-success/10 p-2 text-success ring-1 ring-inset ring-success/20">
          <Icon name="dollar" size="md" :stroke-width="1.75" />
        </div>
        <div class="min-w-0">
          <p class="text-[11px] font-medium uppercase tracking-[0.02em] text-muted">{{ t('payment.admin.todayRevenue') }}</p>
          <p v-for="[currency, amount] in sortedAmounts(stats.today_amount)" :key="currency" class="text-xl font-semibold tabular-nums text-highlighted">
            {{ formatMoney(currency, amount) }}
          </p>
          <p class="text-xs tabular-nums text-muted">
            {{ stats.today_count }} {{ t('payment.admin.orders') }}
          </p>
        </div>
      </div>
    </div>

    <!-- Total Revenue -->
    <div class="rounded-xl border border-default bg-default p-4 shadow-none lg:rounded-none lg:border-0">
      <div class="flex items-center gap-3">
        <div class="rounded-lg bg-primary/10 p-2 text-primary ring-1 ring-inset ring-primary/15">
          <Icon name="creditCard" size="md" :stroke-width="1.75" />
        </div>
        <div class="min-w-0">
          <p class="text-[11px] font-medium uppercase tracking-[0.02em] text-muted">{{ t('payment.admin.totalRevenue') }}</p>
          <p v-for="[currency, amount] in sortedAmounts(stats.total_amount)" :key="currency" class="text-xl font-semibold tabular-nums text-highlighted">
            {{ formatMoney(currency, amount) }}
          </p>
          <p class="text-xs tabular-nums text-muted">
            {{ stats.total_count }} {{ t('payment.admin.orders') }}
          </p>
        </div>
      </div>
    </div>

    <!-- Today Orders -->
    <div class="rounded-xl border border-default bg-default p-4 shadow-none lg:rounded-none lg:border-0">
      <div class="flex items-center gap-3">
        <div class="rounded-lg bg-elevated/80 p-2 text-muted ring-1 ring-inset ring-default">
          <Icon name="chart" size="md" :stroke-width="1.75" />
        </div>
        <div class="min-w-0">
          <p class="text-[11px] font-medium uppercase tracking-[0.02em] text-muted">{{ t('payment.admin.todayOrders') }}</p>
          <p class="text-xl font-semibold tabular-nums text-highlighted">{{ stats.today_count }}</p>
        </div>
      </div>
    </div>

    <!-- Average Amount -->
    <div class="rounded-xl border border-default bg-default p-4 shadow-none lg:rounded-none lg:border-0">
      <div class="flex items-center gap-3">
        <div class="rounded-lg bg-warning/10 p-2 text-warning ring-1 ring-inset ring-warning/20">
          <Icon name="chart" size="md" :stroke-width="1.75" />
        </div>
        <div class="min-w-0">
          <p class="text-[11px] font-medium uppercase tracking-[0.02em] text-muted">{{ t('payment.admin.avgAmount') }}</p>
          <p v-for="[currency, amount] in sortedAmounts(stats.avg_amount)" :key="currency" class="text-xl font-semibold tabular-nums text-highlighted">
            {{ formatMoney(currency, amount) }}
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { CurrencyAmounts, DashboardStats } from '@/types/payment'

const { t } = useI18n()

defineProps<{
  stats: DashboardStats
}>()

function sortedAmounts(amounts: CurrencyAmounts): [string, number][] {
  return Object.entries(amounts).sort(([left], [right]) => left.localeCompare(right))
}

function formatMoney(currency: string, amount: number): string {
  return new Intl.NumberFormat(undefined, { style: 'currency', currency }).format(amount)
}
</script>
