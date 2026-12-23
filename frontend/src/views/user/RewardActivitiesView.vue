<template>
  <AppLayout>
    <div class="mx-auto max-w-6xl space-y-6">
      <PageHeader :title="t('rewards.title')" :description="t('rewards.dailyRules')">
        <template #actions>
          <Button
            variant="outline"
            size="sm"
            class="h-9 rounded-full px-3.5"
            :disabled="loading || busy !== null"
            @click="load"
          >
            <Icon name="refresh" size="xs" :stroke-width="1.75" :class="loading ? 'animate-spin' : ''" />
            <span>{{ t('rewards.refresh') }}</span>
          </Button>
        </template>
      </PageHeader>

      <!-- Active Holiday Event Banner -->
      <div
        v-if="activeFestivalTitle && hasActiveActivity"
        class="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-amber-500/30 bg-amber-500/10 px-4 py-3 text-sm text-amber-900 dark:text-amber-200"
      >
        <div class="flex items-center gap-2.5">
          <Icon name="sparkles" size="sm" :stroke-width="2" class="shrink-0 text-amber-600 dark:text-amber-400" />
          <span>{{ t('rewards.festivalActiveBanner', { title: activeFestivalTitle }) }}</span>
        </div>
        <RouterLink
          to="/festival"
          class="inline-flex shrink-0 items-center gap-1 rounded-full bg-amber-600 px-3 py-1 text-xs font-semibold text-white transition-colors hover:bg-amber-700"
        >
          <span>{{ t('rewards.goToFestival') }}</span>
          <span aria-hidden="true">→</span>
        </RouterLink>
      </div>

      <!-- Loading Skeleton -->
      <div v-if="loading && !status" class="space-y-5" role="status">
        <span class="sr-only">{{ t('rewards.loading') }}</span>
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
          <div
            v-for="i in 3"
            :key="`reward-kpi-sk-${i}`"
            class="rounded-2xl border border-border/80 bg-card p-5 shadow-sm"
          >
            <div class="flex items-center justify-between">
              <Skeleton class="h-3.5 w-24" />
              <Skeleton class="size-9 rounded-full" />
            </div>
            <Skeleton class="mt-3 h-8 w-28" />
            <Skeleton class="mt-2 h-3.5 w-36" />
          </div>
        </div>
        <div class="grid items-start gap-5 lg:grid-cols-2">
          <div
            v-for="i in 2"
            :key="`reward-sk-${i}`"
            class="space-y-4 rounded-2xl border border-border/80 bg-card p-6 shadow-sm"
          >
            <div class="flex items-center gap-3">
              <Skeleton class="size-9 rounded-full" />
              <Skeleton class="h-5 w-32" />
            </div>
            <Skeleton class="h-4 w-full" />
            <Skeleton class="h-2.5 w-full rounded-full" />
            <Skeleton class="h-10 w-full rounded-xl" />
          </div>
        </div>
      </div>

      <template v-if="status">
        <!-- Overview KPI Strip -->
        <div v-if="hasActiveActivity" class="grid grid-cols-1 gap-4 sm:grid-cols-3">
          <!-- KPI 1: Eligible Spending Today -->
          <div class="flex flex-col justify-between rounded-2xl border border-border/80 bg-card p-5 shadow-sm">
            <div class="flex items-center justify-between gap-2">
              <p class="text-xs font-medium text-muted-foreground">{{ t('rewards.todaySpend') }}</p>
              <div class="flex size-9 shrink-0 items-center justify-center rounded-full bg-amber-500 text-white shadow-sm">
                <Icon name="fire" size="sm" :stroke-width="2" />
              </div>
            </div>
            <p class="mt-3 text-2xl font-bold tracking-tight tabular-nums text-foreground">
              {{ formatUsd(status.spent_cents) }}
            </p>
            <div class="mt-2 flex flex-wrap items-center justify-between gap-2 text-xs tabular-nums text-muted-foreground">
              <span>{{ status.day }}</span>
              <span v-if="resetCountdown" class="rounded-full bg-muted/60 px-2 py-0.5 text-[11px] font-medium">
                {{ t('rewards.resetsIn', { time: resetCountdown }) }}
              </span>
            </div>
          </div>

          <!-- KPI 2: Available Rewards Today -->
          <div class="flex flex-col justify-between rounded-2xl border border-border/80 bg-card p-5 shadow-sm">
            <div class="flex items-center justify-between gap-2">
              <p class="text-xs font-medium text-muted-foreground">{{ t('rewards.readySummary') }}</p>
              <div class="flex size-9 shrink-0 items-center justify-center rounded-full bg-emerald-500 text-white shadow-sm">
                <Icon name="sparkles" size="sm" :stroke-width="2" />
              </div>
            </div>
            <div class="mt-3 flex flex-wrap items-center gap-2">
              <span
                v-if="status.config.check_in.enabled"
                class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 text-xs font-semibold"
                :class="
                  canCheckIn
                    ? 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
                    : status.checked_in
                      ? 'bg-muted text-muted-foreground'
                      : 'bg-amber-500/15 text-amber-700 dark:text-amber-300'
                "
              >
                <span
                  v-if="canCheckIn"
                  class="size-1.5 animate-pulse rounded-full bg-emerald-500"
                  aria-hidden="true"
                />
                {{
                  canCheckIn
                    ? t('rewards.readyCheckIn')
                    : status.checked_in
                      ? t('rewards.checkedIn')
                      : `${t('rewards.checkIn')}: ${t('rewards.needSpend', { amount: formatUsd(checkInShortfall) })}`
                }}
              </span>
              <span
                v-if="status.config.wheel.enabled"
                class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 text-xs font-semibold tabular-nums"
                :class="
                  status.draws_available > 0
                    ? 'bg-violet-500/15 text-violet-700 dark:text-violet-300'
                    : 'bg-muted text-muted-foreground'
                "
              >
                <span
                  v-if="status.draws_available > 0"
                  class="size-1.5 animate-pulse rounded-full bg-violet-500"
                  aria-hidden="true"
                />
                {{
                  status.draws_available > 0
                    ? t('rewards.drawsAvailable', { count: status.draws_available })
                    : wheelLimitReached
                      ? t('rewards.limitReached')
                      : `${t('rewards.wheel')}: ${t('rewards.needSpend', { amount: formatUsd(wheelShortfall) })}`
                }}
              </span>
            </div>
            <div class="mt-2.5 flex items-center gap-3 text-xs">
              <RouterLink to="/keys" class="font-medium text-primary hover:underline">
                {{ t('rewards.goToKeys') }} →
              </RouterLink>
              <RouterLink to="/purchase" class="font-medium text-muted-foreground hover:text-foreground">
                {{ t('rewards.goToPurchase') }}
              </RouterLink>
            </div>
          </div>

          <!-- KPI 3: Recent Rewards Earned -->
          <div class="flex flex-col justify-between rounded-2xl border border-border/80 bg-card p-5 shadow-sm">
            <div class="flex items-center justify-between gap-2">
              <p class="text-xs font-medium text-muted-foreground">{{ t('rewards.totalEarned') }}</p>
              <div class="flex size-9 shrink-0 items-center justify-center rounded-full bg-violet-500 text-white shadow-sm">
                <Icon name="trophy" size="sm" :stroke-width="2" />
              </div>
            </div>
            <p class="mt-3 text-2xl font-bold tracking-tight tabular-nums text-emerald-600 dark:text-emerald-400">
              +{{ formatUsd(recentEarnedCents) }}
            </p>
            <p class="mt-2 text-xs tabular-nums text-muted-foreground">
              {{ t('rewards.totalEarnedCount', { count: status.history.length }) }}
            </p>
          </div>
        </div>

        <!-- Closed Empty State -->
        <div
          v-else
          class="flex flex-col items-center justify-center rounded-2xl border border-border/80 bg-card px-6 py-12 text-center shadow-sm"
        >
          <div class="flex size-12 items-center justify-center rounded-full bg-muted text-muted-foreground">
            <Icon name="sparkles" size="md" :stroke-width="1.75" />
          </div>
          <h2 class="mt-4 text-base font-semibold text-foreground">{{ t('rewards.closed') }}</h2>
          <p class="mt-1.5 max-w-md text-sm text-muted-foreground">{{ t('rewards.closedHint') }}</p>
          <div class="mt-5 flex flex-wrap items-center justify-center gap-2.5">
            <RouterLink
              v-if="activeFestivalTitle"
              to="/festival"
              class="inline-flex h-9 items-center gap-1.5 rounded-lg bg-primary px-4 text-sm font-medium text-primary-foreground transition-colors hover:bg-primary/90"
            >
              <Icon name="sparkles" size="xs" :stroke-width="2" />
              <span>{{ t('rewards.goToFestival') }}</span>
            </RouterLink>
            <RouterLink
              to="/purchase"
              class="inline-flex h-9 items-center gap-1.5 rounded-lg border border-border bg-background px-4 text-sm font-medium text-foreground transition-colors hover:bg-muted/60"
            >
              <span>{{ t('rewards.goToPurchase') }}</span>
            </RouterLink>
            <RouterLink
              to="/keys"
              class="inline-flex h-9 items-center gap-1.5 rounded-lg border border-border bg-background px-4 text-sm font-medium text-foreground transition-colors hover:bg-muted/60"
            >
              <span>{{ t('rewards.goToKeys') }}</span>
            </RouterLink>
          </div>
        </div>

        <!-- Activity Cards Grid -->
        <div v-if="hasActiveActivity" class="grid items-start gap-5 lg:grid-cols-2">
          <!-- Check-in Card -->
          <section
            v-if="status.config.check_in.enabled"
            class="flex flex-col space-y-5 rounded-2xl border border-border/80 bg-card p-6 shadow-sm"
          >
            <div class="flex items-start justify-between gap-3">
              <div class="flex items-center gap-3">
                <div class="flex size-10 shrink-0 items-center justify-center rounded-xl bg-emerald-500/15 text-emerald-600 dark:text-emerald-400">
                  <Icon name="calendar" size="sm" :stroke-width="2" />
                </div>
                <div>
                  <div class="flex items-center gap-2">
                    <h2 class="text-base font-semibold tracking-tight text-foreground">{{ t('rewards.checkIn') }}</h2>
                    <span class="rounded-full bg-muted px-2 py-0.5 text-[11px] font-medium text-muted-foreground">
                      {{ t('rewards.checkInBadgeOnce') }}
                    </span>
                  </div>
                  <p class="mt-0.5 text-xs text-muted-foreground">
                    {{
                      t('rewards.checkInRule', {
                        threshold: formatUsd(status.config.check_in.threshold_cents),
                        min: formatUsd(status.config.check_in.min_reward_cents),
                        max: formatUsd(status.config.check_in.max_reward_cents),
                      })
                    }}
                  </p>
                </div>
              </div>
              <span
                class="shrink-0 rounded-full px-2.5 py-0.5 text-xs font-semibold"
                :class="
                  status.checked_in
                    ? 'bg-muted text-muted-foreground'
                    : checkInShortfall === 0
                      ? 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
                      : 'bg-amber-500/15 text-amber-700 dark:text-amber-300'
                "
              >
                {{
                  status.checked_in
                    ? t('rewards.statusDone')
                    : checkInShortfall === 0
                      ? t('rewards.statusReady')
                      : t('rewards.statusInProgress')
                }}
              </span>
            </div>

            <!-- Reward Range Highlight -->
            <div class="rounded-xl border border-emerald-500/20 bg-emerald-500/[0.06] px-4 py-3.5">
              <p class="text-xs font-medium text-emerald-800/80 dark:text-emerald-300/80">{{ t('rewards.reward') }}</p>
              <p class="mt-1 text-2xl font-bold tracking-tight tabular-nums text-emerald-700 dark:text-emerald-300">
                {{ formatUsd(status.config.check_in.min_reward_cents) }} – {{ formatUsd(status.config.check_in.max_reward_cents) }}
              </p>
            </div>

            <!-- Custom Progress Track -->
            <div class="space-y-2">
              <div class="flex items-center justify-between text-xs tabular-nums">
                <span class="font-medium text-foreground">
                  {{ formatUsd(Math.min(status.spent_cents, status.config.check_in.threshold_cents)) }} /
                  {{ formatUsd(status.config.check_in.threshold_cents) }}
                </span>
                <span class="font-semibold text-emerald-600 dark:text-emerald-400">{{ checkInPercent }}%</span>
              </div>
              <div
                class="h-2.5 w-full overflow-hidden rounded-full bg-muted"
                role="progressbar"
                :aria-label="t('rewards.checkIn')"
                :aria-valuenow="checkInPercent"
                aria-valuemin="0"
                aria-valuemax="100"
              >
                <div
                  class="h-full rounded-full bg-gradient-to-r from-emerald-500 to-teal-400 transition-all duration-500"
                  :style="{ width: `${checkInPercent}%` }"
                />
              </div>
              <p class="text-xs tabular-nums text-muted-foreground">
                <template v-if="status.checked_in">
                  {{ t('rewards.checkedIn') }}
                </template>
                <template v-else-if="checkInShortfall > 0">
                  {{ t('rewards.needSpend', { amount: formatUsd(checkInShortfall) }) }}
                </template>
                <template v-else>
                  {{ t('rewards.checkInReadyHint') }}
                </template>
              </p>
            </div>

            <Button
              class="h-10 w-full font-semibold"
              :disabled="busy !== null || loading || status.checked_in || checkInShortfall > 0"
              @click="participate('check_in')"
            >
              <Icon
                v-if="busy === 'check_in'"
                name="refresh"
                size="xs"
                :stroke-width="2"
                class="animate-spin"
              />
              <Icon v-else name="checkCircle" size="xs" :stroke-width="2" />
              <span>
                {{
                  status.checked_in
                    ? t('rewards.checkedIn')
                    : busy === 'check_in'
                      ? t('rewards.processing')
                      : t('rewards.checkInNow')
                }}
              </span>
            </Button>

            <div
              v-if="result?.kind === 'check_in'"
              class="flex items-center gap-2.5 rounded-xl border border-emerald-500/30 bg-emerald-500/10 px-4 py-3 text-sm font-medium tabular-nums text-emerald-700 dark:text-emerald-300"
              role="status"
            >
              <Icon name="checkCircle" size="sm" :stroke-width="2" class="shrink-0" />
              <span>
                <strong class="mr-1">{{ t('rewards.wonBannerTitle') }}</strong>
                {{ t('rewards.credited', { amount: formatUsd(result.reward_cents) }) }}
              </span>
            </div>
          </section>

          <!-- Wheel Card -->
          <section
            v-if="status.config.wheel.enabled"
            class="flex flex-col space-y-5 rounded-2xl border border-border/80 bg-card p-6 shadow-sm"
          >
            <div class="flex items-start justify-between gap-3">
              <div class="flex items-center gap-3">
                <div class="flex size-10 shrink-0 items-center justify-center rounded-xl bg-violet-500/15 text-violet-600 dark:text-violet-400">
                  <Icon name="sparkles" size="sm" :stroke-width="2" />
                </div>
                <div>
                  <div class="flex flex-wrap items-center gap-2">
                    <h2 class="text-base font-semibold tracking-tight text-foreground">{{ t('rewards.wheel') }}</h2>
                    <span
                      v-if="maxWheelPrizeCents > 0"
                      class="rounded-full bg-amber-500/15 px-2 py-0.5 text-[11px] font-semibold tabular-nums text-amber-700 dark:text-amber-300"
                    >
                      {{ t('rewards.wheelMaxPrize', { amount: formatUsd(maxWheelPrizeCents) }) }}
                    </span>
                  </div>
                  <p class="mt-0.5 text-xs text-muted-foreground">
                    {{
                      t('rewards.wheelRule', {
                        threshold: formatUsd(status.config.wheel.threshold_cents),
                        limit: status.config.wheel.daily_limit,
                      })
                    }}
                  </p>
                </div>
              </div>
              <span class="shrink-0 rounded-full bg-muted px-2.5 py-0.5 text-xs font-medium tabular-nums text-muted-foreground">
                {{
                  t('rewards.wheelUsedSummary', {
                    used: status.draws_used,
                    limit: status.config.wheel.daily_limit,
                  })
                }}
              </span>
            </div>

            <!-- Interactive SVG Wheel -->
            <div class="py-1">
              <RewardWheelCanvas
                :prizes="prizes"
                :rotation="rotation"
                :spinning="busy === 'wheel'"
                :disabled="busy !== null || loading || status.draws_available === 0"
                :active-index="wonPrizeIndex"
                :center-label="t('rewards.wheelSpinShort')"
                :spin-aria-label="t('rewards.drawNow')"
                :no-prize-label="t('rewards.wheelNoPrizeShort')"
                @spin="participate('wheel')"
              />
            </div>

            <!-- Next-Draw Progress Bar -->
            <div class="space-y-2 rounded-xl border border-border/70 bg-muted/30 p-3.5">
              <div class="flex items-center justify-between gap-2 text-xs tabular-nums">
                <span class="font-medium text-foreground">
                  {{ t('rewards.wheelNextDrawProgress') }}
                </span>
                <span
                  class="font-semibold"
                  :class="
                    status.draws_available > 0
                      ? 'text-violet-600 dark:text-violet-400'
                      : 'text-muted-foreground'
                  "
                >
                  <template v-if="wheelLimitReached">{{ t('rewards.limitReached') }}</template>
                  <template v-else-if="status.draws_available > 0">
                    {{ t('rewards.drawsAvailable', { count: status.draws_available }) }}
                  </template>
                  <template v-else>
                    {{ formatUsd(wheelCycleSpent) }} / {{ formatUsd(status.config.wheel.threshold_cents) }}
                  </template>
                </span>
              </div>
              <div
                class="h-2 w-full overflow-hidden rounded-full bg-muted"
                role="progressbar"
                :aria-label="t('rewards.wheelNextDrawProgress')"
                :aria-valuenow="wheelNextDrawPercent"
                aria-valuemin="0"
                aria-valuemax="100"
              >
                <div
                  class="h-full rounded-full bg-gradient-to-r from-violet-500 to-fuchsia-500 transition-all duration-500"
                  :style="{ width: `${wheelNextDrawPercent}%` }"
                />
              </div>
              <p class="text-xs tabular-nums text-muted-foreground">
                <template v-if="wheelLimitReached">{{ t('rewards.limitReached') }}</template>
                <template v-else-if="status.draws_available > 0">{{ t('rewards.wheelNextDrawReady') }}</template>
                <template v-else>{{ t('rewards.needSpend', { amount: formatUsd(wheelShortfall) }) }}</template>
              </p>
            </div>

            <!-- Prize Pool Legend (always shows both prize label AND explicit USD amount) -->
            <div class="space-y-2">
              <p class="text-xs font-medium text-muted-foreground">{{ t('rewards.wheelPrizePool') }}</p>
              <ol class="grid grid-cols-1 gap-2 text-sm sm:grid-cols-2">
                <li
                  v-for="(prize, index) in prizes"
                  :key="index"
                  class="flex items-center justify-between gap-2 rounded-xl border px-3 py-2 transition-all"
                  :class="
                    wonPrizeIndex === index
                      ? 'border-amber-500 bg-amber-500/10 ring-2 ring-amber-500/30'
                      : 'border-border/80 bg-muted/35'
                  "
                >
                  <span class="flex min-w-0 items-center gap-2">
                    <span
                      class="size-2.5 shrink-0 rounded-full"
                      :style="{ backgroundColor: sliceColor(index) }"
                      aria-hidden="true"
                    />
                    <span class="truncate text-xs font-medium text-foreground">
                      {{ prize.name || prizeLabel(prize.reward_cents) }}
                    </span>
                  </span>
                  <span
                    class="shrink-0 rounded-md px-2 py-0.5 text-xs font-semibold tabular-nums"
                    :class="
                      prize.reward_cents > 0
                        ? 'bg-emerald-500/12 text-emerald-700 dark:text-emerald-300'
                        : 'bg-muted text-muted-foreground'
                    "
                  >
                    {{ prize.reward_cents > 0 ? `+${formatUsd(prize.reward_cents)}` : t('rewards.noPrize') }}
                  </span>
                </li>
              </ol>
            </div>

            <Button
              class="h-10 w-full font-semibold"
              :disabled="busy !== null || loading || status.draws_available === 0"
              @click="participate('wheel')"
            >
              <Icon
                v-if="busy === 'wheel'"
                name="refresh"
                size="xs"
                :stroke-width="2"
                class="animate-spin"
              />
              <Icon v-else name="sparkles" size="xs" :stroke-width="2" />
              <span>{{ busy === 'wheel' ? t('rewards.drawing') : t('rewards.drawNow') }}</span>
            </Button>

            <div
              v-if="result?.kind === 'wheel'"
              class="flex items-center gap-2.5 rounded-xl border px-4 py-3 text-sm font-medium tabular-nums"
              :class="
                result.reward_cents > 0
                  ? 'border-amber-500/40 bg-amber-500/10 text-amber-900 dark:text-amber-200'
                  : 'border-border/80 bg-muted/40 text-muted-foreground'
              "
              role="status"
            >
              <Icon
                :name="result.reward_cents > 0 ? 'trophy' : 'sparkles'"
                size="sm"
                :stroke-width="2"
                class="shrink-0"
              />
              <span>
                <strong v-if="result.reward_cents > 0" class="mr-1">{{ t('rewards.wonBannerTitle') }}</strong>
                <span v-if="result.prize_name">{{ result.prize_name }} · </span>
                {{
                  result.reward_cents > 0
                    ? t('rewards.credited', { amount: formatUsd(result.reward_cents) })
                    : t('rewards.noPrize')
                }}
              </span>
            </div>
          </section>
        </div>

        <RewardClaimHistory
          v-if="status.history.length || hasActiveActivity"
          :claims="status.history"
        />
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import Icon from '@/components/icons/Icon.vue'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import RewardClaimHistory from '@/components/rewards/RewardClaimHistory.vue'
import RewardWheelCanvas, { WHEEL_SLICE_COLORS } from '@/components/rewards/RewardWheelCanvas.vue'
import { useAppStore, useAuthStore } from '@/stores'
import { getFestival } from '@/api/festival'
import {
  claimReward,
  getRewardActivityStatus,
  type RewardActivityClaim,
  type RewardActivityKind,
  type RewardActivityStatus,
} from '@/api/rewardActivities'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()

const status = ref<RewardActivityStatus>()
const activeFestivalTitle = ref('')
const loading = ref(false)
const busy = ref<RewardActivityKind | null>(null)
const result = ref<RewardActivityClaim>()
const rotation = ref(0)
const wonPrizeIndex = ref<number | null>(null)
const resetCountdown = ref('')
const pending: Partial<Record<RewardActivityKind, string>> = {}
let countdownTimer: number | null = null

const formatUsd = (cents: number) => `$${(cents / 100).toFixed(2)}`
const prizeLabel = (cents: number) =>
  cents > 0 ? t('rewards.prizeAmount', { amount: formatUsd(cents) }) : t('rewards.noPrize')
const sliceColor = (index: number) => WHEEL_SLICE_COLORS[index % WHEEL_SLICE_COLORS.length]

const hasActiveActivity = computed(() =>
  Boolean(status.value?.config.check_in.enabled || status.value?.config.wheel.enabled)
)
const prizes = computed(() => status.value?.config.wheel.prizes ?? [])
const maxWheelPrizeCents = computed(() =>
  prizes.value.reduce((max, prize) => Math.max(max, prize.reward_cents), 0)
)
const checkInShortfall = computed(() =>
  status.value ? Math.max(0, status.value.config.check_in.threshold_cents - status.value.spent_cents) : 0
)
const canCheckIn = computed(
  () => Boolean(status.value?.config.check_in.enabled && !status.value.checked_in && checkInShortfall.value === 0)
)
const checkInPercent = computed(() => {
  if (!status.value || status.value.config.check_in.threshold_cents <= 0) return 0
  return Math.min(100, Math.round((status.value.spent_cents / status.value.config.check_in.threshold_cents) * 100))
})
const wheelLimitReached = computed(
  () => Boolean(status.value && status.value.draws_used >= status.value.config.wheel.daily_limit)
)
const wheelRemainingSpend = computed(() =>
  status.value ? Math.max(0, status.value.spent_cents - status.value.draw_spend_used_cents) : 0
)
const wheelCycleSpent = computed(() => {
  if (!status.value || status.value.config.wheel.threshold_cents <= 0) return 0
  if (status.value.draws_available > 0 || wheelLimitReached.value) {
    return status.value.config.wheel.threshold_cents
  }
  return Math.min(wheelRemainingSpend.value, status.value.config.wheel.threshold_cents)
})
const wheelShortfall = computed(() =>
  status.value
    ? Math.max(0, status.value.config.wheel.threshold_cents - wheelRemainingSpend.value)
    : 0
)
const wheelNextDrawPercent = computed(() => {
  if (!status.value || status.value.config.wheel.threshold_cents <= 0) return 0
  if (status.value.draws_available > 0 || wheelLimitReached.value) return 100
  return Math.min(
    100,
    Math.round((wheelRemainingSpend.value / status.value.config.wheel.threshold_cents) * 100)
  )
})
const recentEarnedCents = computed(() =>
  (status.value?.history ?? []).reduce((sum, claim) => sum + Math.max(0, claim.reward_cents), 0)
)

function updateCountdown() {
  const beijingMs = Date.now() + 8 * 3600 * 1000
  const elapsedSec = Math.floor((beijingMs % 86400000) / 1000)
  const remainingSec = Math.max(0, 86400 - elapsedSec)
  const hh = String(Math.floor(remainingSec / 3600)).padStart(2, '0')
  const mm = String(Math.floor((remainingSec % 3600) / 60)).padStart(2, '0')
  const ss = String(remainingSec % 60).padStart(2, '0')
  resetCountdown.value = `${hh}:${mm}:${ss}`
}

async function loadFestivalBanner() {
  try {
    const festival = await getFestival(false)
    if (!festival?.config?.enabled || festival.config.archived) {
      activeFestivalTitle.value = ''
      return
    }
    const now = Date.parse(festival.now) || Date.now()
    const start = Date.parse(festival.config.starts_at)
    const end = Date.parse(festival.config.ends_at)
    if (Number.isFinite(start) && Number.isFinite(end) && now >= start && now < end) {
      activeFestivalTitle.value = festival.config.title || ''
    } else {
      activeFestivalTitle.value = ''
    }
  } catch {
    activeFestivalTitle.value = ''
  }
}

async function load() {
  loading.value = true
  try {
    status.value = await getRewardActivityStatus()
  } catch {
    appStore.showError(t('rewards.loadFailed'))
  } finally {
    loading.value = false
  }
}

async function participate(kind: RewardActivityKind) {
  if (busy.value || loading.value) return
  busy.value = kind
  result.value = undefined
  if (kind === 'wheel') wonPrizeIndex.value = null
  try {
    const requestId = (pending[kind] ??= crypto.randomUUID())
    const claim = await claimReward(kind, requestId)
    delete pending[kind]
    const prize = prizes.value[claim.prize_index]
    if (
      kind === 'wheel' &&
      prizes.value.length > 0 &&
      prize &&
      prize.name === claim.prize_name &&
      prize.reward_cents === claim.reward_cents
    ) {
      const sliceAngle = 360 / prizes.value.length
      const targetMod = (360 - (claim.prize_index + 0.5) * sliceAngle) % 360
      const currentMod = ((rotation.value % 360) + 360) % 360
      const delta = (targetMod - currentMod + 360) % 360
      rotation.value += 1800 + delta
      const reducedMotion =
        typeof window !== 'undefined' &&
        typeof window.matchMedia === 'function' &&
        window.matchMedia('(prefers-reduced-motion: reduce)').matches
      if (!reducedMotion) {
        await new Promise((resolve) => window.setTimeout(resolve, 2650))
      }
      wonPrizeIndex.value = claim.prize_index
    }
    result.value = claim
    if (claim.reward_cents > 0) void authStore.refreshUser().catch(() => {})
    await load()
  } catch (error) {
    const failure = error as { status?: number; reason?: string }
    if (failure.status && failure.status >= 400 && failure.status < 500) delete pending[kind]
    const messages: Record<string, string> = {
      REWARD_ACTIVITY_DISABLED: 'closed',
      REWARD_ALREADY_CHECKED_IN: 'checkedIn',
      REWARD_SPEND_REQUIRED: 'spendRequired',
      REWARD_DRAW_LIMIT: 'limitReached',
      FESTIVAL_PAUSED: 'festivalPaused',
      FESTIVAL_BUDGET_EXHAUSTED: 'festivalExhausted',
      FESTIVAL_CHANGED: 'festivalChanged',
    }
    appStore.showError(t(`rewards.${messages[failure.reason ?? ''] ?? 'claimFailed'}`))
    await load()
  } finally {
    busy.value = null
  }
}

onMounted(() => {
  updateCountdown()
  countdownTimer = window.setInterval(updateCountdown, 1000)
  void Promise.all([load(), loadFestivalBanner()])
})

onBeforeUnmount(() => {
  if (countdownTimer !== null) {
    window.clearInterval(countdownTimer)
    countdownTimer = null
  }
})
</script>
