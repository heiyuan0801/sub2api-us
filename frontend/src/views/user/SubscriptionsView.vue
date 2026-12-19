<template>
  <AppLayout>
    <div class="space-y-6">
      <PageHeader
        :title="t('userSubscriptions.title')"
        :description="t('userSubscriptions.description')"
      >
        <template #actions>
          <button
            type="button"
            class="inline-flex h-9 items-center gap-1.5 rounded-full border border-border bg-card px-3.5 text-xs font-medium text-foreground transition-colors hover:bg-muted/60 disabled:pointer-events-none disabled:opacity-50"
            :disabled="loading"
            @click="loadSubscriptions"
          >
            <Icon name="refresh" size="xs" :stroke-width="1.75" :class="loading ? 'animate-spin' : ''" />
            <span>{{ t('common.refresh') }}</span>
          </button>
        </template>
      </PageHeader>

      <!-- Loading State -->
      <div v-if="loading" class="grid gap-6 lg:grid-cols-2">
        <div
          v-for="i in 2"
          :key="`sub-sk-${i}`"
          class="overflow-hidden rounded-2xl border border-border/80 bg-card shadow-sm"
        >
          <div class="flex items-center justify-between gap-4 border-b border-border/80 p-5">
            <div class="flex items-center gap-3">
              <Skeleton class="size-9 shrink-0 rounded-full" />
              <div class="space-y-2">
                <Skeleton class="h-4 w-36" />
                <Skeleton class="h-3 w-48" />
              </div>
            </div>
            <Skeleton class="h-7 w-20 rounded-full" />
          </div>
          <div class="space-y-4 p-5">
            <div class="flex items-center justify-between">
              <Skeleton class="h-3.5 w-20" />
              <Skeleton class="h-3.5 w-32" />
            </div>
            <div v-for="j in 2" :key="`bar-sk-${i}-${j}`" class="space-y-2">
              <div class="flex items-center justify-between">
                <Skeleton class="h-3.5 w-16" />
                <Skeleton class="h-3.5 w-24" />
              </div>
              <Skeleton class="h-2 w-full rounded-full" />
              <Skeleton class="h-3 w-28" />
            </div>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div
        v-else-if="subscriptions.length === 0"
        class="rounded-2xl border border-border/80 bg-card p-12 text-center shadow-sm"
      >
        <div
          class="mx-auto mb-4 flex size-14 items-center justify-center rounded-full bg-muted text-muted-foreground"
        >
          <Icon name="creditCard" size="lg" />
        </div>
        <h3 class="mb-1.5 text-base font-semibold text-foreground">
          {{ t('userSubscriptions.noActiveSubscriptions') }}
        </h3>
        <p class="mx-auto max-w-md text-sm text-muted-foreground">
          {{ t('userSubscriptions.noActiveSubscriptionsDesc') }}
        </p>
      </div>

      <!-- Subscriptions Grid -->
      <div v-else class="grid gap-6 lg:grid-cols-2">
        <div
          v-for="subscription in subscriptions"
          :key="subscription.id"
          class="overflow-hidden rounded-2xl border border-border/80 bg-card shadow-sm transition-colors hover:border-border"
        >
          <!-- Header -->
          <div
            class="flex flex-wrap items-start justify-between gap-3 border-b border-border/80 p-5"
          >
            <div class="flex min-w-0 items-start gap-3">
              <div
                :class="[
                  'mt-0.5 flex size-9 shrink-0 items-center justify-center rounded-full text-white shadow-sm',
                  platformAccentDotClass(subscription.group?.platform || '')
                ]"
              >
                <Icon name="creditCard" size="sm" :stroke-width="2" />
              </div>
              <div class="min-w-0">
                <div class="flex flex-wrap items-center gap-2">
                  <h3 class="truncate text-base font-semibold tracking-tight text-foreground">
                    {{ subscription.group?.name || `Group #${subscription.group_id}` }}
                  </h3>
                  <span
                    :class="[
                      'rounded-md border px-2 py-0.5 text-[11px] font-medium',
                      platformBadgeClass(subscription.group?.platform || '')
                    ]"
                  >
                    {{ platformLabel(subscription.group?.platform || '') }}
                  </span>
                </div>
                <p
                  v-if="subscription.group?.description"
                  class="mt-1 text-xs text-muted-foreground"
                >
                  {{ subscription.group.description }}
                </p>
                <div class="mt-1.5 flex flex-wrap gap-x-3 gap-y-1 text-[11px] tabular-nums text-muted-foreground">
                  <span>{{ t('payment.planCard.rate') }}: ×{{ subscription.group?.rate_multiplier ?? 1 }}</span>
                  <span v-if="subscriptionHasPeakRate(subscription)" class="font-medium text-amber-600 dark:text-amber-400">
                    {{ t('payment.planCard.peakRate') }}: {{ subscriptionPeakRateLabel(subscription) }}
                  </span>
                </div>
              </div>
            </div>
            <div class="flex shrink-0 items-center gap-2">
              <span
                :class="[
                  'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium',
                  subscription.status === 'active'
                    ? 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-400'
                    : subscription.status === 'expired'
                      ? 'bg-muted text-muted-foreground'
                      : 'bg-red-500/10 text-red-700 dark:text-red-400'
                ]"
              >
                {{ t(`userSubscriptions.status.${subscription.status}`) }}
              </span>
              <button
                v-if="subscription.status === 'active'"
                type="button"
                :class="[
                  'inline-flex h-8 items-center rounded-lg px-3 text-xs font-semibold text-white transition-colors',
                  platformButtonClass(subscription.group?.platform || '')
                ]"
                @click="router.push({ path: '/purchase', query: { tab: 'subscription', group: String(subscription.group_id) } })"
              >
                {{ t('payment.renewNow') }}
              </button>
            </div>
          </div>

          <!-- Usage Progress -->
          <div class="space-y-4 p-5">
            <!-- Expiration Info -->
            <div
              v-if="subscription.expires_at"
              class="flex items-center justify-between gap-3 rounded-xl border border-border/60 bg-muted/40 px-3.5 py-2.5 text-sm"
            >
              <span class="text-muted-foreground">{{
                t('userSubscriptions.expires')
              }}</span>
              <span :class="['tabular-nums', getExpirationClass(subscription.expires_at)]">
                {{ formatExpirationDate(subscription.expires_at) }}
              </span>
            </div>
            <div
              v-else
              class="flex items-center justify-between gap-3 rounded-xl border border-border/60 bg-muted/40 px-3.5 py-2.5 text-sm"
            >
              <span class="text-muted-foreground">{{
                t('userSubscriptions.expires')
              }}</span>
              <span class="font-medium text-foreground">{{
                t('userSubscriptions.noExpiration')
              }}</span>
            </div>

            <!-- Rolling Window Usage -->
            <div v-if="hasRollingWindowLimit(subscription.group)" class="space-y-2" data-test="user-sub-window-usage">
              <div class="flex items-center justify-between">
                <span class="text-sm font-medium text-foreground">
                  {{
                    t('userSubscriptions.rollingWindow', {
                      hours: subscription.group?.window_hours
                    })
                  }}
                </span>
                <span class="text-sm tabular-nums text-muted-foreground">
                  <span class="font-medium text-foreground">${{ (subscription.window_usage_usd || 0).toFixed(2) }}</span>
                  / ${{ subscription.group!.window_limit_usd!.toFixed(2) }}
                </span>
              </div>
              <div class="relative h-2 overflow-hidden rounded-full bg-muted">
                <div
                  class="absolute inset-y-0 left-0 rounded-full transition-all duration-300"
                  :class="
                    getProgressBarClass(
                      subscription.window_usage_usd,
                      subscription.group?.window_limit_usd
                    )
                  "
                  :style="{
                    width: getProgressWidth(
                      subscription.window_usage_usd,
                      subscription.group?.window_limit_usd
                    )
                  }"
                ></div>
              </div>
              <p class="text-xs tabular-nums text-muted-foreground" data-test="user-sub-window-countdown">
                {{ formatRollingUsageWindow(subscription) }}
              </p>
            </div>

            <!-- Daily Usage -->
            <div v-if="subscription.group?.daily_limit_usd" class="space-y-2">
              <div class="flex items-center justify-between">
                <span class="text-sm font-medium text-foreground">
                  {{ t('userSubscriptions.daily') }}
                </span>
                <span class="text-sm tabular-nums text-muted-foreground">
                  <span class="font-medium text-foreground">${{ (subscription.daily_usage_usd || 0).toFixed(2) }}</span>
                  / ${{ subscription.group.daily_limit_usd.toFixed(2) }}
                </span>
              </div>
              <div class="relative h-2 overflow-hidden rounded-full bg-muted">
                <div
                  class="absolute inset-y-0 left-0 rounded-full transition-all duration-300"
                  :class="
                    getProgressBarClass(
                      subscription.daily_usage_usd,
                      subscription.group.daily_limit_usd
                    )
                  "
                  :style="{
                    width: getProgressWidth(
                      subscription.daily_usage_usd,
                      subscription.group.daily_limit_usd
                    )
                  }"
                ></div>
              </div>
              <p
                v-if="subscription.daily_window_start"
                class="text-xs tabular-nums text-muted-foreground"
              >
                {{ formatDailyUsageWindow(subscription) }}
              </p>
            </div>

            <!-- Weekly Usage -->
            <div v-if="subscription.group?.weekly_limit_usd" class="space-y-2">
              <div class="flex items-center justify-between">
                <span class="text-sm font-medium text-foreground">
                  {{ t('userSubscriptions.weekly') }}
                </span>
                <span class="text-sm tabular-nums text-muted-foreground">
                  <span class="font-medium text-foreground">${{ (subscription.weekly_usage_usd || 0).toFixed(2) }}</span>
                  / ${{ subscription.group.weekly_limit_usd.toFixed(2) }}
                </span>
              </div>
              <div class="relative h-2 overflow-hidden rounded-full bg-muted">
                <div
                  class="absolute inset-y-0 left-0 rounded-full transition-all duration-300"
                  :class="
                    getProgressBarClass(
                      subscription.weekly_usage_usd,
                      subscription.group.weekly_limit_usd
                    )
                  "
                  :style="{
                    width: getProgressWidth(
                      subscription.weekly_usage_usd,
                      subscription.group.weekly_limit_usd
                    )
                  }"
                ></div>
              </div>
              <p
                v-if="subscription.weekly_window_start"
                class="text-xs tabular-nums text-muted-foreground"
              >
                {{
                  t('userSubscriptions.resetIn', {
                    time: formatResetTime(subscription.weekly_window_start, 168)
                  })
                }}
              </p>
            </div>

            <!-- Monthly Usage -->
            <div v-if="subscription.group?.monthly_limit_usd" class="space-y-2">
              <div class="flex items-center justify-between">
                <span class="text-sm font-medium text-foreground">
                  {{ t('userSubscriptions.monthly') }}
                </span>
                <span class="text-sm tabular-nums text-muted-foreground">
                  <span class="font-medium text-foreground">${{ (subscription.monthly_usage_usd || 0).toFixed(2) }}</span>
                  / ${{ subscription.group.monthly_limit_usd.toFixed(2) }}
                </span>
              </div>
              <div class="relative h-2 overflow-hidden rounded-full bg-muted">
                <div
                  class="absolute inset-y-0 left-0 rounded-full transition-all duration-300"
                  :class="
                    getProgressBarClass(
                      subscription.monthly_usage_usd,
                      subscription.group.monthly_limit_usd
                    )
                  "
                  :style="{
                    width: getProgressWidth(
                      subscription.monthly_usage_usd,
                      subscription.group.monthly_limit_usd
                    )
                  }"
                ></div>
              </div>
              <p
                v-if="subscription.monthly_window_start"
                class="text-xs tabular-nums text-muted-foreground"
              >
                {{
                  t('userSubscriptions.resetIn', {
                    time: formatResetTime(subscription.monthly_window_start, 720)
                  })
                }}
              </p>
            </div>

            <!-- No limits configured - Unlimited badge -->
            <div
              v-if="!hasAnySubscriptionLimit(subscription.group)"
              class="flex items-center justify-center rounded-xl border border-emerald-500/20 bg-emerald-500/10 py-6"
            >
              <div class="flex items-center gap-3">
                <span class="text-4xl leading-none text-emerald-600 dark:text-emerald-400">∞</span>
                <div>
                  <p class="text-sm font-semibold text-emerald-700 dark:text-emerald-300">
                    {{ t('userSubscriptions.unlimited') }}
                  </p>
                  <p class="text-xs text-emerald-600/80 dark:text-emerald-400/80">
                    {{ t('userSubscriptions.unlimitedDesc') }}
                  </p>
                </div>
              </div>
            </div>

            <!-- Extra Usage (Pay-as-you-go Wallet Overflow) -->
            <div
              v-if="subscription.group?.allow_balance_overflow"
              data-test="user-sub-extra-usage"
              class="flex items-start justify-between gap-3 rounded-xl border border-border/70 bg-muted/30 p-3.5"
            >
              <div class="min-w-0 flex-1 space-y-1">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="text-sm font-medium text-foreground">
                    {{ t('userSubscriptions.extraUsageTitle') }}
                  </span>
                  <span
                    :class="[
                      'inline-flex items-center rounded-full px-2 py-0.5 text-[11px] font-medium',
                      subscription.overflow_to_balance
                        ? 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-400'
                        : 'bg-muted text-muted-foreground'
                    ]"
                  >
                    {{
                      subscription.overflow_to_balance
                        ? t('userSubscriptions.extraUsageOn')
                        : t('userSubscriptions.extraUsageOff')
                    }}
                  </span>
                </div>
                <p class="text-xs leading-relaxed text-muted-foreground">
                  {{ t('userSubscriptions.extraUsageDesc') }}
                </p>
              </div>
              <Switch
                data-test="user-sub-extra-usage-toggle"
                class="mt-0.5 shrink-0"
                :model-value="Boolean(subscription.overflow_to_balance)"
                :disabled="Boolean(togglingOverflow[subscription.id]) || subscription.status !== 'active'"
                @update:model-value="(enabled) => handleToggleOverflow(subscription, enabled)"
              />
            </div>

            <!-- Auto-Renewal (Waffo Native Recurring OR Wallet Balance + Saved Card) -->
            <div
              v-if="subscription.status === 'active' || isWaffoManagedRecurring(subscription)"
              data-test="user-sub-auto-renew"
              class="space-y-2.5 rounded-xl border border-border/70 bg-muted/30 p-3.5"
            >
              <!-- Case A: Waffo Pancake Native Recurring -->
              <template v-if="isWaffoManagedRecurring(subscription)">
                <div class="flex items-start justify-between gap-3">
                  <div class="min-w-0 flex-1 space-y-1">
                    <div class="flex flex-wrap items-center gap-2">
                      <span class="text-sm font-medium text-foreground">
                        {{ t('userSubscriptions.autoRenewTitle') }}
                      </span>
                      <span
                        data-test="user-sub-auto-renew-waffo-status"
                        :class="[
                          'inline-flex items-center rounded-full px-2 py-0.5 text-[11px] font-medium',
                          subscription.auto_renew_external_status === 'past_due'
                            ? 'bg-red-500/10 text-red-700 dark:text-red-400'
                            : subscription.auto_renew_external_status === 'canceling'
                              ? 'bg-amber-500/10 text-amber-700 dark:text-amber-300'
                              : 'bg-indigo-500/10 text-indigo-700 dark:text-indigo-300'
                        ]"
                      >
                        {{
                          subscription.auto_renew_external_status === 'past_due'
                            ? t('userSubscriptions.autoRenewWaffoPastDue')
                            : subscription.auto_renew_external_status === 'canceling'
                              ? t('userSubscriptions.autoRenewWaffoCanceling')
                              : t('userSubscriptions.autoRenewWaffoActive')
                        }}
                      </span>
                    </div>
                    <p class="text-xs leading-relaxed text-muted-foreground">
                      {{ t('userSubscriptions.autoRenewWaffoDesc') }}
                    </p>
                  </div>
                  <button
                    type="button"
                    data-test="user-sub-waffo-portal-btn"
                    :disabled="Boolean(openingWaffoPortal[subscription.id])"
                    class="btn btn-secondary shrink-0 px-3 py-1.5 text-xs"
                    @click="handleOpenWaffoPortal(subscription)"
                  >
                    {{
                      openingWaffoPortal[subscription.id]
                        ? t('common.loading')
                        : t('userSubscriptions.manageInWaffoPortal')
                    }}
                  </button>
                </div>
              </template>

              <!-- Case B: Wallet Balance + Saved Card Auto-Renewal -->
              <template v-else>
                <div class="flex items-start justify-between gap-3">
                  <div class="min-w-0 flex-1 space-y-1">
                    <div class="flex flex-wrap items-center gap-2">
                      <span class="text-sm font-medium text-foreground">
                        {{ t('userSubscriptions.autoRenewTitle') }}
                      </span>
                      <span
                        data-test="user-sub-auto-renew-status"
                        :class="[
                          'inline-flex items-center rounded-full px-2 py-0.5 text-[11px] font-medium',
                          subscription.auto_renew
                            ? 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-400'
                            : 'bg-muted text-muted-foreground'
                        ]"
                      >
                        {{
                          subscription.auto_renew
                            ? t('userSubscriptions.autoRenewOn')
                            : t('userSubscriptions.autoRenewOff')
                        }}
                      </span>
                    </div>
                    <p class="text-xs leading-relaxed text-muted-foreground">
                      {{ t('userSubscriptions.autoRenewWalletDesc') }}
                    </p>
                  </div>
                  <Switch
                    data-test="user-sub-auto-renew-toggle"
                    class="mt-0.5 shrink-0"
                    :model-value="Boolean(subscription.auto_renew)"
                    :disabled="Boolean(togglingAutoRenew[subscription.id]) || subscription.status !== 'active'"
                    @update:model-value="(enabled) => handleToggleAutoRenew(subscription, enabled)"
                  />
                </div>

                <!-- Renewal plan selector when multiple purchasable plans exist for this group -->
                <div
                  v-if="getGroupRenewalPlans(subscription.group_id).length > 1"
                  class="flex items-center justify-between gap-2 pt-1"
                >
                  <label
                    :for="`auto-renew-plan-${subscription.id}`"
                    class="text-xs text-muted-foreground"
                  >
                    {{ t('userSubscriptions.autoRenewPlanLabel') }}
                  </label>
                  <select
                    :id="`auto-renew-plan-${subscription.id}`"
                    data-test="user-sub-auto-renew-plan"
                    class="input h-8 max-w-[220px] py-1 text-xs"
                    :value="getSelectedRenewalPlanId(subscription)"
                    :disabled="Boolean(togglingAutoRenew[subscription.id])"
                    @change="(e) => handleChangeRenewalPlan(subscription, Number((e.target as HTMLSelectElement).value))"
                  >
                    <option
                      v-for="plan in getGroupRenewalPlans(subscription.group_id)"
                      :key="plan.id"
                      :value="plan.id"
                    >
                      {{ formatRenewalPlanOption(plan) }}
                    </option>
                  </select>
                </div>
              </template>

              <!-- Last auto-renewal failure warning -->
              <div
                v-if="subscription.auto_renew_last_error"
                data-test="user-sub-auto-renew-error"
                class="rounded-lg border border-amber-500/30 bg-amber-500/10 px-2.5 py-1.5 text-xs text-amber-800 dark:text-amber-300"
              >
                {{ t('userSubscriptions.autoRenewLastError', { error: subscription.auto_renew_last_error }) }}
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { useSubscriptionStore } from '@/stores/subscriptions'
import subscriptionsAPI from '@/api/subscriptions'
import { paymentAPI } from '@/api/payment'
import type { UserSubscription } from '@/types'
import type { SubscriptionPlan } from '@/types/payment'
import AppLayout from '@/components/layout/AppLayout.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import Icon from '@/components/icons/Icon.vue'
import { Skeleton } from '@/components/ui/skeleton'
import { Switch } from '@/components/ui/switch'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatDateTimeToMinute } from '@/utils/format'
import { hasPeakRate, formatPeakRateWindow, serverTimezoneLabel } from '@/utils/peak-rate'
import { platformBadgeClass, platformButtonClass, platformLabel } from '@/utils/platformColors'
import {
  getExpirationDateRelation,
  getRemainingDurationParts,
  getRollingWindowResetAt,
  hasAnySubscriptionLimit,
  hasRollingWindowLimit,
  isOneTimeDailyQuota,
  type RemainingDurationParts
} from '@/utils/subscriptionQuota'

function platformAccentDotClass(p: string): string {
  switch (p) {
    case 'anthropic': return 'bg-orange-500'
    case 'openai': return 'bg-emerald-500'
    case 'antigravity': return 'bg-purple-500'
    case 'gemini': return 'bg-blue-500'
    default: return 'bg-zinc-500'
  }
}

const { t } = useI18n()
const router = useRouter()
const appStore = useAppStore()
const subscriptionStore = useSubscriptionStore()

const subscriptions = ref<UserSubscription[]>([])
const availablePlans = ref<SubscriptionPlan[]>([])
const loading = ref(true)
const togglingOverflow = reactive<Record<number, boolean>>({})
const togglingAutoRenew = reactive<Record<number, boolean>>({})
const openingWaffoPortal = reactive<Record<number, boolean>>({})
const selectedRenewalPlanIds = reactive<Record<number, number>>({})
const now = ref(new Date())
let countdownTimer: ReturnType<typeof setInterval> | null = null

function subscriptionHasPeakRate(subscription: UserSubscription): boolean {
  return hasPeakRate(subscription.group)
}

function subscriptionPeakRateLabel(subscription: UserSubscription): string {
  return formatPeakRateWindow(subscription.group, serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset))
}

async function loadSubscriptions() {
  try {
    loading.value = true
    subscriptions.value = await subscriptionsAPI.getMySubscriptions()
    for (const sub of subscriptions.value) {
      if (sub.auto_renew_plan_id) {
        selectedRenewalPlanIds[sub.id] = sub.auto_renew_plan_id
      }
    }
  } catch (error) {
    console.error('Failed to load subscriptions:', error)
    appStore.showError(t('userSubscriptions.failedToLoad'))
  } finally {
    loading.value = false
  }
}

async function loadAvailablePlans() {
  try {
    const res = await paymentAPI.getPlans()
    availablePlans.value = Array.isArray(res?.data) ? res.data : []
  } catch {
    // Non-critical: renewal plan selector simply stays hidden if plans endpoint is unavailable.
    availablePlans.value = []
  }
}

function isWaffoManagedRecurring(subscription: UserSubscription): boolean {
  if (subscription.auto_renew_provider !== 'waffo') return false
  const extStatus = (subscription.auto_renew_external_status || '').toLowerCase()
  return extStatus !== 'canceled' && extStatus !== 'expired'
}

function getGroupRenewalPlans(groupId: number): SubscriptionPlan[] {
  return availablePlans.value.filter((p) => p.group_id === groupId && p.for_sale !== false && p.price > 0)
}

function getSelectedRenewalPlanId(subscription: UserSubscription): number | '' {
  if (selectedRenewalPlanIds[subscription.id]) {
    return selectedRenewalPlanIds[subscription.id]
  }
  if (subscription.auto_renew_plan_id) {
    return subscription.auto_renew_plan_id
  }
  const plans = getGroupRenewalPlans(subscription.group_id)
  return plans.length > 0 ? plans[0].id : ''
}

function formatRenewalPlanOption(plan: SubscriptionPlan): string {
  const currency = plan.currency || 'USD'
  return `${plan.name} ($${plan.price} ${currency})`
}

function applyAutoRenewSnapshot(subscription: UserSubscription, updated: UserSubscription | null | undefined, fallbackEnabled: boolean) {
  subscription.auto_renew = typeof updated?.auto_renew === 'boolean' ? updated.auto_renew : fallbackEnabled
  if (updated) {
    subscription.auto_renew_plan_id = updated.auto_renew_plan_id ?? subscription.auto_renew_plan_id
    subscription.auto_renew_provider = updated.auto_renew_provider ?? subscription.auto_renew_provider
    subscription.auto_renew_external_status = updated.auto_renew_external_status ?? subscription.auto_renew_external_status
    subscription.auto_renew_failed_count = updated.auto_renew_failed_count ?? 0
    subscription.auto_renew_last_error = updated.auto_renew_last_error ?? ''
    if (updated.auto_renew_plan_id) {
      selectedRenewalPlanIds[subscription.id] = updated.auto_renew_plan_id
    }
  }
}

async function handleToggleAutoRenew(subscription: UserSubscription, enabled: boolean) {
  if (togglingAutoRenew[subscription.id] || subscription.status !== 'active') return
  togglingAutoRenew[subscription.id] = true
  try {
    const selectedPlanId = getSelectedRenewalPlanId(subscription)
    const planId = typeof selectedPlanId === 'number' && selectedPlanId > 0 ? selectedPlanId : undefined
    const updated = await subscriptionsAPI.updateSubscriptionAutoRenew(subscription.id, {
      auto_renew: enabled,
      ...(planId ? { plan_id: planId } : {})
    })
    applyAutoRenewSnapshot(subscription, updated, enabled)
    subscriptionStore.invalidateCache()
    appStore.showSuccess(
      subscription.auto_renew
        ? t('userSubscriptions.autoRenewEnabled')
        : t('userSubscriptions.autoRenewDisabled')
    )
  } catch (error) {
    console.error('Failed to update auto-renewal:', error)
    appStore.showError(extractApiErrorMessage(error, t('userSubscriptions.autoRenewUpdateFailed')))
  } finally {
    togglingAutoRenew[subscription.id] = false
  }
}

async function handleChangeRenewalPlan(subscription: UserSubscription, planId: number) {
  if (!planId || Number.isNaN(planId)) return
  selectedRenewalPlanIds[subscription.id] = planId
  if (!subscription.auto_renew) return
  await handleToggleAutoRenew(subscription, true)
}

async function handleOpenWaffoPortal(subscription: UserSubscription) {
  if (openingWaffoPortal[subscription.id]) return
  openingWaffoPortal[subscription.id] = true
  try {
    const res = await subscriptionsAPI.createWaffoPortalSession(subscription.id)
    const portalUrl = res?.portal_url
    if (!portalUrl) {
      throw new Error('Missing portal URL')
    }
    const opened = window.open(portalUrl, '_blank', 'noopener,noreferrer')
    if (!opened) {
      window.location.href = portalUrl
    }
  } catch (error) {
    console.error('Failed to open Waffo customer portal:', error)
    appStore.showError(extractApiErrorMessage(error, t('userSubscriptions.waffoPortalOpenFailed')))
  } finally {
    openingWaffoPortal[subscription.id] = false
  }
}

async function handleToggleOverflow(subscription: UserSubscription, enabled: boolean) {
  if (togglingOverflow[subscription.id] || subscription.status !== 'active') return
  togglingOverflow[subscription.id] = true
  try {
    const updated = await subscriptionsAPI.updateSubscriptionOverflow(subscription.id, enabled)
    const nextState = typeof updated?.overflow_to_balance === 'boolean'
      ? updated.overflow_to_balance
      : enabled
    subscription.overflow_to_balance = nextState
    subscriptionStore.invalidateCache()
    appStore.showSuccess(
      nextState ? t('userSubscriptions.extraUsageEnabled') : t('userSubscriptions.extraUsageDisabled')
    )
  } catch (error) {
    console.error('Failed to update Extra Usage overflow:', error)
    appStore.showError(extractApiErrorMessage(error, t('userSubscriptions.extraUsageUpdateFailed')))
  } finally {
    togglingOverflow[subscription.id] = false
  }
}

function getProgressWidth(used: number | undefined, limit: number | null | undefined): string {
  if (!limit || limit === 0) return '0%'
  const percentage = Math.min(((used || 0) / limit) * 100, 100)
  return `${percentage}%`
}

function getProgressBarClass(used: number | undefined, limit: number | null | undefined): string {
  if (!limit || limit === 0) return 'bg-muted-foreground/40'
  const percentage = ((used || 0) / limit) * 100
  if (percentage >= 90) return 'bg-red-500'
  if (percentage >= 70) return 'bg-orange-500'
  return 'bg-emerald-500'
}

function formatExpirationDate(expiresAt: string): string {
  const now = new Date()
  const expires = new Date(expiresAt)
  const diff = expires.getTime() - now.getTime()
  const days = Math.ceil(diff / (1000 * 60 * 60 * 24))
  const relation = getExpirationDateRelation(expires, now)

  if (relation === null) return ''

  if (relation === 'expired') {
    return t('userSubscriptions.status.expired')
  }

  const dateStr = formatDateTimeToMinute(expires)

  if (relation === 'today') {
    return `${dateStr} (${t('common.today')})`
  }
  if (relation === 'tomorrow') {
    return `${dateStr} (${t('common.tomorrow')})`
  }

  return t('userSubscriptions.daysRemaining', { days }) + ` (${dateStr})`
}

function getExpirationClass(expiresAt: string): string {
  const now = new Date()
  const expires = new Date(expiresAt)
  const diff = expires.getTime() - now.getTime()
  const days = Math.ceil(diff / (1000 * 60 * 60 * 24))

  if (diff <= 0) return 'text-red-600 dark:text-red-400 font-medium'
  if (days <= 3) return 'text-red-600 dark:text-red-400 font-medium'
  if (days <= 7) return 'text-orange-600 dark:text-orange-400 font-medium'
  return 'text-foreground font-medium'
}

function formatDurationParts(parts: RemainingDurationParts): string {
  if (parts.days > 0) {
    return `${parts.days}d ${parts.hours}h`
  }

  if (parts.hours > 0) {
    return `${parts.hours}h ${parts.minutes}m`
  }

  return `${parts.minutes}m`
}

function formatRollingUsageWindow(subscription: UserSubscription): string {
  const resetAt = getRollingWindowResetAt(
    subscription.window_start,
    subscription.group?.window_hours,
    subscription.expires_at
  )
  if (!resetAt) return t('userSubscriptions.windowNotActive')
  const parts = getRemainingDurationParts(resetAt, now.value)
  if (!parts) return t('userSubscriptions.windowNotActive')
  return t('userSubscriptions.resetIn', { time: formatDurationParts(parts) })
}

function formatDailyUsageWindow(subscription: UserSubscription): string {
  if (isOneTimeDailyQuota(subscription) && subscription.expires_at) {
    const parts = getRemainingDurationParts(subscription.expires_at, now.value)
    if (!parts) return t('userSubscriptions.windowNotActive')
    return t('userSubscriptions.quotaEndsIn', { time: formatDurationParts(parts) })
  }

  return t('userSubscriptions.resetIn', {
    time: formatResetTime(subscription.daily_window_start, 24)
  })
}

function formatResetTime(windowStart: string | null, windowHours: number): string {
  if (!windowStart) return t('userSubscriptions.windowNotActive')

  const start = new Date(windowStart)
  const end = new Date(start.getTime() + windowHours * 60 * 60 * 1000)
  const parts = getRemainingDurationParts(end, now.value)

  return parts ? formatDurationParts(parts) : t('userSubscriptions.windowNotActive')
}

onMounted(() => {
  loadSubscriptions()
  loadAvailablePlans()
  countdownTimer = setInterval(() => {
    now.value = new Date()
  }, 30_000)
})

onBeforeUnmount(() => {
  if (countdownTimer) {
    clearInterval(countdownTimer)
    countdownTimer = null
  }
})
</script>
