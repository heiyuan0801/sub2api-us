<template>
  <AppLayout>
    <div class="space-y-6">
      <!-- Page Header with Day Switcher -->
      <PageHeader
        :title="t('payment.admin.dashboardTitle')"
        :description="t('payment.admin.dashboardDesc')"
      >
        <template #actions>
          <div
            class="inline-flex h-8 items-center rounded-lg bg-elevated/95 p-0.5 ring-1 ring-default"
            role="group"
          >
            <button
              v-for="d in DAYS_OPTIONS"
              :key="d"
              type="button"
              class="inline-flex h-7 items-center rounded-md px-3 text-xs font-medium tabular-nums transition-colors"
              :class="days === d
                ? 'bg-default text-highlighted ring-1 ring-accented/70 shadow-none'
                : 'text-muted hover:text-highlighted'"
              @click="days = d"
            >
              {{ d }}{{ t('payment.admin.daySuffix') }}
            </button>
          </div>
          <UButton
            type="button"
            color="neutral"
            variant="outline"
            size="xs"
            :disabled="loading"
            :title="t('common.refresh')"
            @click="loadDashboard"
          >
            <Icon name="refresh" size="xs" :stroke-width="1.75" :class="loading ? 'animate-spin' : ''" />
            <span>{{ t('common.refresh') }}</span>
          </UButton>
        </template>
      </PageHeader>

      <!-- Skeleton Loading State -->
      <div v-if="loading" class="space-y-6">
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4 lg:gap-px lg:overflow-hidden lg:rounded-xl lg:border lg:border-default lg:bg-(--ui-border)">
          <div
            v-for="i in 4"
            :key="`payment-kpi-sk-${i}`"
            class="flex flex-col justify-between rounded-xl border border-default bg-default p-5 shadow-none lg:rounded-none lg:border-0"
          >
            <div class="flex items-center justify-between gap-2">
              <Skeleton class="h-3.5 w-24" />
              <Skeleton class="size-8 rounded-lg" />
            </div>
            <Skeleton class="mt-3 h-7 w-28" />
            <Skeleton class="mt-3 h-3.5 w-20" />
          </div>
        </div>

        <div class="rounded-xl border border-default bg-default p-5 shadow-none">
          <Skeleton class="mb-4 h-4 w-36" />
          <Skeleton class="h-64 w-full rounded-lg" />
        </div>

        <div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
          <div
            v-for="i in 2"
            :key="`payment-card-sk-${i}`"
            class="rounded-xl border border-default bg-default p-5 shadow-none"
          >
            <Skeleton class="mb-4 h-4 w-36" />
            <div class="space-y-3">
              <Skeleton v-for="row in 4" :key="`payment-row-sk-${i}-${row}`" class="h-10 w-full rounded-lg" />
            </div>
          </div>
        </div>
      </div>

      <!-- Dashboard Content -->
      <template v-else-if="stats">
        <!-- Joined 4-Col Hairline KPI Grid -->
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4 lg:gap-px lg:overflow-hidden lg:rounded-xl lg:border lg:border-default lg:bg-(--ui-border)">
          <!-- Today Revenue -->
          <div class="flex flex-col justify-between rounded-xl border border-default bg-default p-5 shadow-none lg:rounded-none lg:border-0">
            <div class="flex items-center justify-between gap-2">
              <p class="truncate text-[11px] font-medium uppercase tracking-[0.02em] text-muted">
                {{ t('payment.admin.todayRevenue') }}
              </p>
              <div class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary ring-1 ring-inset ring-primary/15">
                <Icon name="dollar" size="sm" :stroke-width="1.75" />
              </div>
            </div>
            <div class="mt-3 space-y-0.5">
              <p
                v-for="[currency, amount] in sortedAmounts(stats.today_amount)"
                :key="currency"
                class="truncate text-2xl font-semibold tracking-tight tabular-nums text-highlighted"
              >
                {{ formatMoney(currency, amount) }}
              </p>
              <p
                v-if="sortedAmounts(stats.today_amount).length === 0"
                class="truncate text-2xl font-semibold tracking-tight tabular-nums text-highlighted"
              >
                0
              </p>
            </div>
            <p class="mt-3 truncate text-xs tabular-nums text-muted">
              <span class="font-medium text-default">{{ stats.today_count }}</span>
              {{ t('payment.admin.orders') }}
            </p>
          </div>

          <!-- Total Revenue -->
          <div class="flex flex-col justify-between rounded-xl border border-default bg-default p-5 shadow-none lg:rounded-none lg:border-0">
            <div class="flex items-center justify-between gap-2">
              <p class="truncate text-[11px] font-medium uppercase tracking-[0.02em] text-muted">
                {{ t('payment.admin.totalRevenue') }}
              </p>
              <div class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-success/10 text-success ring-1 ring-inset ring-success/20">
                <Icon name="creditCard" size="sm" :stroke-width="1.75" />
              </div>
            </div>
            <div class="mt-3 space-y-0.5">
              <p
                v-for="[currency, amount] in sortedAmounts(stats.total_amount)"
                :key="currency"
                class="truncate text-2xl font-semibold tracking-tight tabular-nums text-highlighted"
              >
                {{ formatMoney(currency, amount) }}
              </p>
              <p
                v-if="sortedAmounts(stats.total_amount).length === 0"
                class="truncate text-2xl font-semibold tracking-tight tabular-nums text-highlighted"
              >
                0
              </p>
            </div>
            <p class="mt-3 truncate text-xs tabular-nums text-muted">
              <span class="font-medium text-default">{{ stats.total_count }}</span>
              {{ t('payment.admin.orders') }}
            </p>
          </div>

          <!-- Today Orders -->
          <div class="flex flex-col justify-between rounded-xl border border-default bg-default p-5 shadow-none lg:rounded-none lg:border-0">
            <div class="flex items-center justify-between gap-2">
              <p class="truncate text-[11px] font-medium uppercase tracking-[0.02em] text-muted">
                {{ t('payment.admin.todayOrders') }}
              </p>
              <div class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-warning/10 text-warning ring-1 ring-inset ring-warning/20">
                <Icon name="chart" size="sm" :stroke-width="1.75" />
              </div>
            </div>
            <p class="mt-3 truncate text-2xl font-semibold tracking-tight tabular-nums text-highlighted">
              {{ stats.today_count }}
            </p>
            <p class="mt-3 truncate text-xs tabular-nums text-muted">
              {{ t('common.total') }}:
              <span class="font-medium text-default">{{ stats.total_count }}</span>
            </p>
          </div>

          <!-- Average Amount -->
          <div class="flex flex-col justify-between rounded-xl border border-default bg-default p-5 shadow-none lg:rounded-none lg:border-0">
            <div class="flex items-center justify-between gap-2">
              <p class="truncate text-[11px] font-medium uppercase tracking-[0.02em] text-muted">
                {{ t('payment.admin.avgAmount') }}
              </p>
              <div class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-elevated/80 text-muted ring-1 ring-inset ring-default">
                <Icon name="chart" size="sm" :stroke-width="1.75" />
              </div>
            </div>
            <div class="mt-3 space-y-0.5">
              <p
                v-for="[currency, amount] in sortedAmounts(stats.avg_amount)"
                :key="currency"
                class="truncate text-2xl font-semibold tracking-tight tabular-nums text-highlighted"
              >
                {{ formatMoney(currency, amount) }}
              </p>
              <p
                v-if="sortedAmounts(stats.avg_amount).length === 0"
                class="truncate text-2xl font-semibold tracking-tight tabular-nums text-highlighted"
              >
                0
              </p>
            </div>
            <p class="mt-3 truncate text-xs tabular-nums text-muted">
              {{ days }}{{ t('payment.admin.daySuffix') }}
            </p>
          </div>
        </div>

        <DailyRevenueChart :data="stats.daily_series || []" :loading="loading" />

        <div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
          <!-- Payment Distribution -->
          <div class="rounded-xl border border-default bg-default p-5 shadow-none">
            <h3 class="mb-4 text-sm font-semibold tracking-tight text-highlighted">
              {{ t('payment.admin.paymentDistribution') }}
            </h3>
            <div
              v-if="!stats.payment_methods?.length"
              class="flex h-32 items-center justify-center text-sm text-muted"
            >
              {{ t('payment.admin.noData') }}
            </div>
            <div v-else class="space-y-2">
              <div
                v-for="method in stats.payment_methods"
                :key="method.type"
                class="flex items-center justify-between gap-3 rounded-lg border border-default bg-muted/25 px-3.5 py-2.5 transition-colors hover:bg-muted/45"
              >
                <div class="flex min-w-0 items-center gap-2.5">
                  <span :class="['inline-block size-2.5 shrink-0 rounded-full', methodColor(method.type)]"></span>
                  <span class="truncate text-sm font-medium text-highlighted">
                    {{ t('payment.methods.' + method.type, method.type) }}
                  </span>
                </div>
                <div class="flex shrink-0 items-center gap-2.5 text-right">
                  <div class="space-y-0.5">
                    <span
                      v-for="[currency, amount] in sortedAmounts(method.amount)"
                      :key="currency"
                      class="block text-sm font-semibold tabular-nums text-highlighted"
                    >
                      {{ formatMoney(currency, amount) }}
                    </span>
                  </div>
                  <UBadge color="neutral" variant="subtle" size="xs">
                    {{ method.count }}
                  </UBadge>
                </div>
              </div>
            </div>
          </div>

          <!-- Top Users -->
          <div class="rounded-xl border border-default bg-default p-5 shadow-none">
            <h3 class="mb-4 text-sm font-semibold tracking-tight text-highlighted">
              {{ t('payment.admin.topUsers') }}
            </h3>
            <div
              v-if="!hasTopUsers(stats.top_users)"
              class="flex h-32 items-center justify-center text-sm text-muted"
            >
              {{ t('payment.admin.noData') }}
            </div>
            <div v-else class="space-y-3">
              <div v-for="[currency, users] in sortedTopUsers(stats.top_users)" :key="currency" class="space-y-1.5">
                <p class="px-1 text-[11px] font-semibold uppercase tracking-wider text-muted">
                  {{ currency }}
                </p>
                <div
                  v-for="(user, idx) in users"
                  :key="user.user_id"
                  class="flex items-center justify-between gap-3 rounded-lg px-3 py-2 transition-colors hover:bg-muted/45"
                >
                  <div class="flex min-w-0 items-center gap-3">
                    <span
                      :class="[
                        'flex size-6 shrink-0 items-center justify-center rounded-md text-xs font-semibold tabular-nums',
                        rankClass(idx)
                      ]"
                    >
                      {{ idx + 1 }}
                    </span>
                    <span class="truncate text-sm text-default">{{ user.email }}</span>
                  </div>
                  <span class="shrink-0 text-sm font-semibold tabular-nums text-highlighted">
                    {{ formatMoney(currency, user.amount) }}
                  </span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminPaymentAPI } from '@/api/admin/payment'
import { extractI18nErrorMessage } from '@/utils/apiError'
import type { CurrencyAmounts, DashboardStats, TopUserPaymentStats } from '@/types/payment'
import AppLayout from '@/components/layout/AppLayout.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import { Skeleton } from '@/components/ui/skeleton'
import Icon from '@/components/icons/Icon.vue'
import DailyRevenueChart from '@/components/admin/payment/DailyRevenueChart.vue'

const { t } = useI18n()
const appStore = useAppStore()

const DAYS_OPTIONS = [7, 30, 90] as const
const days = ref<number>(30)
const loading = ref(false)
const stats = ref<DashboardStats | null>(null)

function methodColor(type: string): string {
  const c: Record<string, string> = {
    alipay: 'bg-blue-500', wxpay: 'bg-green-500',
    alipay_direct: 'bg-blue-400', wxpay_direct: 'bg-green-400',
    stripe: 'bg-purple-500',
    airwallex: 'bg-orange-500',
    bepusdt_local: 'bg-teal-600',
    bepusdt: 'bg-emerald-500',
    waffo: 'bg-amber-500',
  }
  return c[type] || 'bg-muted-foreground/50'
}

function rankClass(idx: number): string {
  if (idx === 0) return 'bg-amber-500/15 text-amber-700 dark:text-amber-400'
  if (idx === 1) return 'bg-muted text-foreground/80'
  if (idx === 2) return 'bg-orange-500/15 text-orange-700 dark:text-orange-400'
  return 'bg-muted/70 text-muted-foreground'
}

function sortedAmounts(amounts: CurrencyAmounts): [string, number][] {
  return Object.entries(amounts).sort(([left], [right]) => left.localeCompare(right))
}

function sortedTopUsers(usersByCurrency: Record<string, TopUserPaymentStats[]>): [string, TopUserPaymentStats[]][] {
  return Object.entries(usersByCurrency).sort(([left], [right]) => left.localeCompare(right))
}

function hasTopUsers(usersByCurrency: Record<string, TopUserPaymentStats[]>): boolean {
  return Object.values(usersByCurrency).some(users => users.length > 0)
}

function formatMoney(currency: string, amount: number): string {
  return new Intl.NumberFormat(undefined, { style: 'currency', currency }).format(amount)
}

async function loadDashboard() {
  loading.value = true
  try {
    const res = await adminPaymentAPI.getDashboard(days.value)
    stats.value = res.data
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    loading.value = false
  }
}

watch(days, () => loadDashboard())
onMounted(() => loadDashboard())
</script>
