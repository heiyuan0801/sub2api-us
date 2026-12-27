<template>
  <div v-if="subscriptionFeatureEnabled && hasActiveSubscriptions" class="relative" ref="containerRef">
    <!-- Mini Progress Display -->
    <UButton
      color="neutral"
      variant="ghost"
      size="sm"
      icon="i-kubai-credit-card"
      :title="t('subscriptionProgress.viewDetails')"
      class="gap-2"
      @click="toggleTooltip"
    >
      <span class="flex items-center gap-0.5" aria-hidden="true">
        <span
          v-for="(sub, index) in displaySubscriptions.slice(0, 3)"
          :key="index"
          class="size-2 rounded-full"
          :class="getProgressDotClass(sub)"
        ></span>
      </span>
      <span class="text-xs font-medium text-highlighted tabular-nums">
        {{ activeSubscriptions.length }}
      </span>
    </UButton>

    <!-- Dropdown Popover -->
    <transition name="dropdown">
      <div
        v-if="tooltipOpen"
        class="absolute right-0 z-50 mt-2 w-[340px] max-w-[calc(100vw-1rem)] overflow-hidden rounded-xl border border-default bg-default shadow-(--app-shadow-popover)"
      >
        <div class="border-b border-default px-4 py-3">
          <h3 class="text-sm font-semibold text-highlighted">
            {{ t('subscriptionProgress.title') }}
          </h3>
          <p class="mt-0.5 text-xs text-muted">
            {{ t('subscriptionProgress.activeCount', { count: activeSubscriptions.length }) }}
          </p>
        </div>

        <div class="max-h-64 divide-y divide-default overflow-y-auto">
          <div
            v-for="subscription in displaySubscriptions"
            :key="subscription.id"
            class="px-4 py-3"
          >
            <div class="mb-2 flex items-center justify-between gap-2">
              <span class="truncate text-sm font-medium text-highlighted">
                {{ subscription.group?.name || `Group #${subscription.group_id}` }}
              </span>
              <span
                v-if="subscription.expires_at"
                class="shrink-0 text-xs tabular-nums"
                :class="getDaysRemainingClass(subscription.expires_at)"
              >
                {{ formatDaysRemaining(subscription.expires_at) }}
              </span>
            </div>

            <div class="space-y-1.5">
              <!-- Unlimited subscription badge -->
              <UBadge
                v-if="isUnlimited(subscription)"
                color="success"
                variant="subtle"
                size="sm"
                class="gap-1.5"
              >
                <span aria-hidden="true">∞</span>
                <span>{{ t('subscriptionProgress.unlimited') }}</span>
              </UBadge>

              <!-- Progress bars for limited subscriptions -->
              <template v-else>
                <div v-for="row in limitRows(subscription)" :key="row.key" class="flex items-center gap-2">
                  <span class="w-8 shrink-0 text-[10px] text-muted">{{ row.label }}</span>
                  <UProgress
                    :model-value="getProgressValue(row.used, row.limit)"
                    :color="getProgressColor(row.used, row.limit)"
                    size="xs"
                    class="min-w-0 flex-1"
                  />
                  <span class="w-24 shrink-0 text-right text-[10px] text-muted tabular-nums">
                    {{ formatUsage(row.used, row.limit) }}
                  </span>
                </div>
              </template>
            </div>
          </div>
        </div>

        <div class="border-t border-default p-1.5">
          <router-link
            to="/subscriptions"
            @click="closeTooltip"
            class="block w-full rounded-lg py-1.5 text-center text-xs font-medium text-primary transition-colors hover:bg-elevated"
          >
            {{ t('subscriptionProgress.viewAll') }}
          </router-link>
        </div>
      </div>
    </transition>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSubscriptionStore } from '@/stores'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import type { UserSubscription } from '@/types'
import {
  getExpirationDateRelation,
  hasAnySubscriptionLimit,
  hasRollingWindowLimit
} from '@/utils/subscriptionQuota'

const { t } = useI18n()

const subscriptionStore = useSubscriptionStore()

const containerRef = ref<HTMLElement | null>(null)
const tooltipOpen = ref(false)

const activeSubscriptions = computed(() => subscriptionStore.activeSubscriptions)
const hasActiveSubscriptions = computed(() => subscriptionStore.hasActiveSubscriptions)
const subscriptionFeatureEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.subscription))

const displaySubscriptions = computed(() => {
  return [...activeSubscriptions.value].sort((a, b) => {
    const aMax = getMaxUsagePercentage(a)
    const bMax = getMaxUsagePercentage(b)
    return bMax - aMax
  })
})

function getMaxUsagePercentage(sub: UserSubscription): number {
  const percentages: number[] = []
  if (hasRollingWindowLimit(sub.group)) {
    percentages.push(((sub.window_usage_usd || 0) / sub.group!.window_limit_usd!) * 100)
  }
  if (sub.group?.daily_limit_usd) {
    percentages.push(((sub.daily_usage_usd || 0) / sub.group.daily_limit_usd) * 100)
  }
  if (sub.group?.weekly_limit_usd) {
    percentages.push(((sub.weekly_usage_usd || 0) / sub.group.weekly_limit_usd) * 100)
  }
  if (sub.group?.monthly_limit_usd) {
    percentages.push(((sub.monthly_usage_usd || 0) / sub.group.monthly_limit_usd) * 100)
  }
  return percentages.length > 0 ? Math.max(...percentages) : 0
}

function isUnlimited(sub: UserSubscription): boolean {
  return !hasAnySubscriptionLimit(sub.group)
}

type UsageColor = 'error' | 'warning' | 'success' | 'neutral'

function usageColor(percentage: number): UsageColor {
  if (percentage >= 90) return 'error'
  if (percentage >= 70) return 'warning'
  return 'success'
}

const DOT_CLASS: Record<UsageColor, string> = {
  error: 'bg-error',
  warning: 'bg-warning',
  success: 'bg-success',
  neutral: 'bg-inverted/40'
}

function getProgressDotClass(sub: UserSubscription): string {
  if (isUnlimited(sub)) return DOT_CLASS.success
  return DOT_CLASS[usageColor(getMaxUsagePercentage(sub))]
}

function getProgressColor(used: number | undefined, limit: number | null | undefined): UsageColor {
  if (!limit || limit === 0) return 'neutral'
  return usageColor(((used || 0) / limit) * 100)
}

function getProgressValue(used: number | undefined, limit: number | null | undefined): number {
  if (!limit || limit === 0) return 0
  return Math.min(((used || 0) / limit) * 100, 100)
}

type LimitRow = { key: string; label: string; used: number | undefined; limit: number | null | undefined }

function limitRows(sub: UserSubscription): LimitRow[] {
  const rows: LimitRow[] = []
  if (hasRollingWindowLimit(sub.group)) {
    rows.push({
      key: 'window',
      label: t('subscriptionProgress.windowShort', { hours: sub.group?.window_hours }),
      used: sub.window_usage_usd,
      limit: sub.group?.window_limit_usd
    })
  }
  if (sub.group?.daily_limit_usd) {
    rows.push({ key: 'daily', label: t('subscriptionProgress.daily'), used: sub.daily_usage_usd, limit: sub.group.daily_limit_usd })
  }
  if (sub.group?.weekly_limit_usd) {
    rows.push({ key: 'weekly', label: t('subscriptionProgress.weekly'), used: sub.weekly_usage_usd, limit: sub.group.weekly_limit_usd })
  }
  if (sub.group?.monthly_limit_usd) {
    rows.push({ key: 'monthly', label: t('subscriptionProgress.monthly'), used: sub.monthly_usage_usd, limit: sub.group.monthly_limit_usd })
  }
  return rows
}

function formatUsage(used: number | undefined, limit: number | null | undefined): string {
  const usedValue = (used || 0).toFixed(2)
  const limitValue = limit?.toFixed(2) || '∞'
  return `$${usedValue}/$${limitValue}`
}

function formatDaysRemaining(expiresAt: string): string {
  const now = new Date()
  const expires = new Date(expiresAt)
  const diff = expires.getTime() - now.getTime()
  const relation = getExpirationDateRelation(expires, now)
  if (relation === 'expired') return t('subscriptionProgress.expired')
  if (relation === 'today') return t('subscriptionProgress.expiresToday')
  if (relation === 'tomorrow') return t('subscriptionProgress.expiresTomorrow')
  const days = Math.ceil(diff / (1000 * 60 * 60 * 24))
  return t('subscriptionProgress.daysRemaining', { days })
}

function getDaysRemainingClass(expiresAt: string): string {
  const now = new Date()
  const expires = new Date(expiresAt)
  const diff = expires.getTime() - now.getTime()
  const days = Math.ceil(diff / (1000 * 60 * 60 * 24))
  if (days <= 3) return 'text-error'
  if (days <= 7) return 'text-warning'
  return 'text-muted'
}

function toggleTooltip() {
  tooltipOpen.value = !tooltipOpen.value
}

function closeTooltip() {
  tooltipOpen.value = false
}

function handleClickOutside(event: MouseEvent) {
  if (containerRef.value && !containerRef.value.contains(event.target as Node)) {
    closeTooltip()
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
  if (!subscriptionFeatureEnabled.value) return
  subscriptionStore.fetchActiveSubscriptions().catch((error) => {
    console.error('Failed to load subscriptions in SubscriptionProgressMini:', error)
  })
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<style scoped>
.dropdown-enter-active,
.dropdown-leave-active {
  transition: opacity 140ms var(--motion-ease-out, cubic-bezier(0.23, 1, 0.32, 1)),
    transform 140ms var(--motion-ease-out, cubic-bezier(0.23, 1, 0.32, 1));
}

.dropdown-enter-from,
.dropdown-leave-to {
  opacity: 0;
  transform: scale(0.96) translateY(-4px);
}
</style>
