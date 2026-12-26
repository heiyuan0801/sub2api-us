<template>
  <AppLayout>
    <div class="mx-auto max-w-6xl space-y-6">
      <PageHeader
        :title="t('rewards.adminTitle')"
        :description="t('rewards.adminRules')"
      >
        <template #actions>
          <UButton
            type="button"
            color="neutral"
            variant="outline"
            size="sm"
            :disabled="loading"
            @click="load"
          >
            <Icon
              name="refresh"
              size="xs"
              :stroke-width="1.75"
              :class="{ 'animate-spin': loading }"
            />
            <span>{{ t('rewards.refresh') }}</span>
          </UButton>
        </template>
      </PageHeader>

      <!-- Active Festival Override Banner -->
      <div
        v-if="activeFestivalTitle"
        class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-warning/30 bg-warning/10 px-5 py-3.5 text-sm text-highlighted"
      >
        <div class="space-y-0.5">
          <p class="font-semibold">
            {{ t('rewards.adminFestivalOverrideTitle', { title: activeFestivalTitle }) }}
          </p>
          <p class="text-xs text-muted">
            {{ t('rewards.adminFestivalOverrideDesc') }}
          </p>
        </div>
        <RouterLink
          to="/admin/festival"
          class="inline-flex shrink-0 items-center gap-1.5 rounded-lg bg-amber-600 px-3.5 py-2 text-xs font-semibold text-white transition-colors hover:bg-amber-700"
        >
          <span>{{ t('rewards.manageFestival') }}</span>
          <span aria-hidden="true">→</span>
        </RouterLink>
      </div>

      <!-- Loading Skeleton -->
      <div v-if="loading" class="space-y-5" role="status" :aria-label="t('rewards.loading')">
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-3 sm:gap-px sm:overflow-hidden sm:rounded-xl sm:border sm:border-default sm:bg-(--ui-border)">
          <div
            v-for="i in 3"
            :key="`reward-kpi-sk-${i}`"
            class="flex flex-col justify-between rounded-xl border border-default bg-default p-5 shadow-none sm:rounded-none sm:border-0"
          >
            <div class="flex items-center justify-between gap-2">
              <Skeleton class="h-3.5 w-24" />
              <Skeleton class="size-8 rounded-lg" />
            </div>
            <Skeleton class="mt-3 h-7 w-28" />
            <Skeleton class="mt-2 h-3.5 w-36" />
          </div>
        </div>
        <div
          v-for="i in 2"
          :key="`reward-sec-sk-${i}`"
          class="space-y-4 rounded-xl border border-default bg-default p-5 shadow-none"
        >
          <div class="flex items-center justify-between">
            <Skeleton class="h-5 w-36" />
            <Skeleton class="h-6 w-20 rounded-md" />
          </div>
          <div class="grid gap-4 sm:grid-cols-3">
            <Skeleton class="h-14 rounded-lg" />
            <Skeleton class="h-14 rounded-lg" />
            <Skeleton class="h-14 rounded-lg" />
          </div>
        </div>
      </div>

      <template v-else-if="form">
        <!-- Joined Hairline Summary KPI Strip -->
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-3 sm:gap-px sm:overflow-hidden sm:rounded-xl sm:border sm:border-default sm:bg-(--ui-border)">
          <div class="flex flex-col justify-between rounded-xl border border-default bg-default p-5 shadow-none sm:rounded-none sm:border-0">
            <div class="flex items-center justify-between gap-2">
              <p class="truncate text-[11px] font-medium uppercase tracking-[0.02em] text-muted">
                {{ t('rewards.checkIn') }}
              </p>
              <div class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-success/10 text-success ring-1 ring-inset ring-success/20">
                <Icon name="checkCircle" size="sm" :stroke-width="1.75" />
              </div>
            </div>
            <p class="mt-3 truncate text-2xl font-semibold tracking-tight tabular-nums text-highlighted">
              ${{ safeMoney(form.checkIn.min) }} – ${{ safeMoney(form.checkIn.max) }}
            </p>
            <div class="mt-2 flex items-center justify-between gap-2 text-xs text-muted">
              <span class="truncate tabular-nums">
                ${{ safeMoney(form.checkIn.threshold) }} · {{ t('rewards.checkInAvgRate', { rate: checkInAvgRateLabel }) }}
              </span>
              <UBadge
                size="xs"
                variant="subtle"
                class="shrink-0"
                :color="form.checkIn.enabled ? 'success' : 'neutral'"
              >
                {{ form.checkIn.enabled ? t('rewards.enabled') : t('rewards.statusDisabled') }}
              </UBadge>
            </div>
          </div>

          <div class="flex flex-col justify-between rounded-xl border border-default bg-default p-5 shadow-none sm:rounded-none sm:border-0">
            <div class="flex items-center justify-between gap-2">
              <p class="truncate text-[11px] font-medium uppercase tracking-[0.02em] text-muted">
                {{ t('rewards.wheelExpectedValue') }}
              </p>
              <div class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary ring-1 ring-inset ring-primary/15">
                <Icon name="sparkles" size="sm" :stroke-width="1.75" />
              </div>
            </div>
            <p class="mt-3 truncate text-2xl font-semibold tracking-tight tabular-nums text-highlighted">
              ${{ wheelExpectedUsd.toFixed(3) }}
            </p>
            <div class="mt-2 flex items-center justify-between gap-2 text-xs">
              <span
                class="truncate tabular-nums"
                :class="wheelCashbackRatio > 0.15 ? 'font-medium text-warning' : 'text-muted'"
              >
                {{ t('rewards.wheelCashbackRate', { rate: wheelCashbackRateLabel }) }}
              </span>
              <UBadge
                size="xs"
                variant="subtle"
                class="shrink-0"
                :color="form.wheel.enabled ? 'success' : 'neutral'"
              >
                {{ form.wheel.enabled ? t('rewards.enabled') : t('rewards.statusDisabled') }}
              </UBadge>
            </div>
          </div>

          <div class="flex flex-col justify-between rounded-xl border border-default bg-default p-5 shadow-none sm:rounded-none sm:border-0">
            <div class="flex items-center justify-between gap-2">
              <p class="truncate text-[11px] font-medium uppercase tracking-[0.02em] text-muted">
                {{ t('rewards.totalEarned') }}
              </p>
              <div class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-warning/10 text-warning ring-1 ring-inset ring-warning/20">
                <Icon name="trophy" size="sm" :stroke-width="1.75" />
              </div>
            </div>
            <p class="mt-3 truncate text-2xl font-semibold tracking-tight tabular-nums text-success">
              +${{ (recentTotalPayoutCents / 100).toFixed(2) }}
            </p>
            <p class="mt-2 truncate text-xs tabular-nums text-muted">
              {{ t('rewards.totalEarnedCount', { count: claims.length }) }}
            </p>
          </div>
        </div>

        <form class="space-y-5" @submit.prevent="save">
          <!-- Check-in Settings Section -->
          <section class="space-y-4 rounded-xl border border-default bg-default p-5 shadow-none">
            <div class="flex flex-wrap items-center justify-between gap-4 border-b border-default pb-3.5">
              <div class="flex items-center gap-2.5">
                <div class="flex size-8 items-center justify-center rounded-lg bg-success/10 text-success ring-1 ring-inset ring-success/20">
                  <Icon name="checkCircle" size="sm" :stroke-width="1.75" />
                </div>
                <h2 class="text-base font-semibold tracking-tight text-highlighted">{{ t('rewards.checkIn') }}</h2>
                <UBadge color="neutral" variant="subtle" size="xs">
                  {{ t('rewards.checkInAvgRate', { rate: checkInAvgRateLabel }) }}
                </UBadge>
              </div>
              <label class="inline-flex cursor-pointer items-center gap-2 rounded-lg border border-default bg-muted/40 px-3 py-1 text-xs font-medium text-highlighted transition-colors hover:bg-muted/70">
                <input v-model="form.checkIn.enabled" type="checkbox" class="size-3.5 rounded border-default accent-primary" />
                {{ t('rewards.enabled') }}
              </label>
            </div>
            <div class="grid gap-4 sm:grid-cols-3">
              <label class="block">
                <span class="input-label">{{ t('rewards.checkInThreshold') }}</span>
                <div class="relative">
                  <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-xs font-medium text-muted-foreground">$</span>
                  <input v-model.number="form.checkIn.threshold" type="number" class="input pl-7 tabular-nums" min="0.01" max="1000000" step="0.01" required />
                </div>
              </label>
              <label class="block">
                <span class="input-label">{{ t('rewards.minReward') }}</span>
                <div class="relative">
                  <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-xs font-medium text-muted-foreground">$</span>
                  <input v-model.number="form.checkIn.min" type="number" class="input pl-7 tabular-nums" min="0.01" max="1000000" step="0.01" required />
                </div>
              </label>
              <label class="block">
                <span class="input-label">{{ t('rewards.maxReward') }}</span>
                <div class="relative">
                  <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-xs font-medium text-muted-foreground">$</span>
                  <input v-model.number="form.checkIn.max" type="number" class="input pl-7 tabular-nums" :min="form.checkIn.min" max="1000000" step="0.01" required />
                </div>
              </label>
            </div>
          </section>

          <!-- Wheel Settings Section -->
          <section class="space-y-4 rounded-xl border border-default bg-default p-5 shadow-none">
            <div class="flex flex-wrap items-center justify-between gap-4 border-b border-default pb-3.5">
              <div class="flex items-center gap-2.5">
                <div class="flex size-8 items-center justify-center rounded-lg bg-primary/10 text-primary ring-1 ring-inset ring-primary/15">
                  <Icon name="sparkles" size="sm" :stroke-width="1.75" />
                </div>
                <h2 class="text-base font-semibold tracking-tight text-highlighted">{{ t('rewards.wheel') }}</h2>
              </div>
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-xs text-muted-foreground">{{ t('rewards.presetsLabel') }}:</span>
                <button
                  v-for="preset in wheelPresets"
                  :key="preset.key"
                  type="button"
                  class="rounded-full border border-border bg-background px-2.5 py-1 text-xs font-medium text-foreground transition-colors hover:bg-muted/70"
                  @click="applyWheelPreset(preset.key)"
                >
                  {{ t(preset.labelKey) }}
                </button>
                <label class="ml-1 inline-flex cursor-pointer items-center gap-2 rounded-full border border-border bg-muted/40 px-3 py-1 text-xs font-medium text-foreground transition-colors hover:bg-muted/70">
                  <input v-model="form.wheel.enabled" type="checkbox" class="size-3.5 rounded border-border accent-primary" />
                  {{ t('rewards.enabled') }}
                </label>
              </div>
            </div>

            <div class="grid gap-4 sm:grid-cols-2">
              <label class="block">
                <span class="input-label">{{ t('rewards.wheelThreshold') }}</span>
                <div class="relative">
                  <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-xs font-medium text-muted-foreground">$</span>
                  <input v-model.number="form.wheel.threshold" type="number" class="input pl-7 tabular-nums" min="0.01" max="1000000" step="0.01" required />
                </div>
              </label>
              <label class="block">
                <span class="input-label">{{ t('rewards.dailyLimit') }}</span>
                <input v-model.number="form.wheel.dailyLimit" type="number" class="input tabular-nums" min="1" max="100" step="1" required />
              </label>
            </div>

            <!-- Expected Value & Cashback Summary -->
            <div
              class="flex flex-wrap items-center justify-between gap-3 rounded-xl border px-3.5 py-2.5 text-xs tabular-nums"
              :class="
                wheelCashbackRatio > 0.15
                  ? 'border-amber-500/35 bg-amber-500/10 text-amber-800 dark:text-amber-300'
                  : 'border-border/60 bg-muted/40 text-muted-foreground'
              "
            >
              <span>
                {{
                  t('rewards.wheelMaxDailyPayout', {
                    expected: `$${(wheelExpectedUsd * (form.wheel.dailyLimit || 0)).toFixed(2)}`,
                    max: `$${(wheelMaxPrizeUsd * (form.wheel.dailyLimit || 0)).toFixed(2)}`,
                  })
                }}
              </span>
              <span v-if="wheelCashbackRatio > 0.15" class="font-semibold">
                {{ t('rewards.wheelHighRateWarn') }}
              </span>
              <span v-else>{{ t('rewards.weightHelp') }}</span>
            </div>

            <!-- Prize Editor + Live Preview -->
            <div class="grid gap-5 xl:grid-cols-[minmax(0,1fr)_260px] xl:items-start">
              <div class="space-y-2.5">
                <div
                  v-for="(prize, index) in form.wheel.prizes"
                  :key="prize.id"
                  class="grid gap-3 rounded-xl border border-border/80 bg-muted/30 p-3.5 sm:grid-cols-[minmax(0,2fr)_minmax(0,1fr)_minmax(0,1fr)_auto_auto] sm:items-end"
                >
                  <label class="block">
                    <span class="input-label flex items-center gap-1.5">
                      <span
                        class="size-2.5 shrink-0 rounded-full"
                        :style="{ backgroundColor: sliceColor(index) }"
                        aria-hidden="true"
                      />
                      {{ t('rewards.prizeName', { index: index + 1 }) }}
                    </span>
                    <input
                      v-model="prize.name"
                      class="input"
                      maxlength="40"
                      :placeholder="prize.amount > 0 ? t('rewards.prizeAmount', { amount: `$${safeMoney(prize.amount)}` }) : t('rewards.noPrize')"
                    />
                  </label>
                  <label class="block">
                    <span class="input-label">{{ t('rewards.reward') }}</span>
                    <div class="relative">
                      <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-xs font-medium text-muted-foreground">$</span>
                      <input v-model.number="prize.amount" type="number" class="input pl-7 tabular-nums" min="0" max="1000000" step="0.01" required />
                    </div>
                  </label>
                  <label class="block">
                    <span class="input-label">{{ t('rewards.weight') }}</span>
                    <input v-model.number="prize.weight" type="number" class="input tabular-nums" min="1" max="1000000" step="1" required />
                  </label>
                  <span class="inline-flex h-9 min-w-16 items-center justify-center rounded-md border border-border/60 bg-background px-2.5 text-xs font-medium tabular-nums text-foreground">
                    {{ probability(prize.weight) }}
                  </span>
                  <Button
                    type="button"
                    variant="outline"
                    class="h-9"
                    :disabled="form.wheel.prizes.length <= 2"
                    @click="form.wheel.prizes.splice(index, 1)"
                  >
                    {{ t('rewards.removePrize') }}
                  </Button>
                </div>
                <div>
                  <Button
                    type="button"
                    variant="outline"
                    :disabled="form.wheel.prizes.length >= 12"
                    @click="addPrize"
                  >
                    {{ t('rewards.addPrize') }}
                  </Button>
                </div>
              </div>

              <!-- Live Wheel Preview -->
              <div class="flex flex-col items-center rounded-2xl border border-border/70 bg-muted/25 p-4">
                <p class="mb-3 text-xs font-medium text-muted-foreground">{{ t('rewards.wheelPreviewTitle') }}</p>
                <RewardWheelCanvas
                  :prizes="previewPrizes"
                  :interactive="false"
                  :size="220"
                  :no-prize-label="t('rewards.wheelNoPrizeShort')"
                />
              </div>
            </div>
          </section>

          <div class="flex flex-wrap items-center justify-end gap-3">
            <span
              v-if="hasUnsavedChanges"
              class="mr-auto inline-flex items-center gap-1.5 rounded-full bg-amber-500/15 px-3 py-1 text-xs font-medium text-amber-700 dark:text-amber-300"
            >
              <span class="size-1.5 rounded-full bg-amber-500" aria-hidden="true" />
              {{ t('rewards.unsavedChanges') }}
            </span>
            <Button
              v-if="hasUnsavedChanges"
              type="button"
              variant="outline"
              :disabled="saving"
              @click="resetForm"
            >
              {{ t('rewards.resetChanges') }}
            </Button>
            <Button type="submit" :disabled="saving">
              {{ saving ? t('rewards.processing') : t('rewards.save') }}
            </Button>
          </div>
        </form>
      </template>

      <div v-else class="rounded-2xl border border-border/80 bg-card p-6 text-center shadow-sm">
        <Button variant="outline" @click="load">{{ t('rewards.refresh') }}</Button>
      </div>

      <div class="space-y-3">
        <div class="flex items-center justify-end">
          <Button variant="outline" size="sm" :disabled="loadingClaims" @click="loadClaims">
            <Icon name="refresh" size="xs" :class="{ 'animate-spin': loadingClaims }" />
            {{ t('rewards.refreshHistory') }}
          </Button>
        </div>
        <RewardClaimHistory :claims="claims" show-user />
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import Icon from '@/components/icons/Icon.vue'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import RewardClaimHistory from '@/components/rewards/RewardClaimHistory.vue'
import RewardWheelCanvas, { WHEEL_SLICE_COLORS } from '@/components/rewards/RewardWheelCanvas.vue'
import { useAppStore } from '@/stores'
import { manageFestival } from '@/api/festival'
import {
  getRewardActivityConfig,
  listRewardActivityClaims,
  saveRewardActivityConfig,
  type RewardActivityClaim,
  type RewardActivityConfig,
} from '@/api/rewardActivities'

const { t } = useI18n()
const appStore = useAppStore()
const loading = ref(false)
const loadingClaims = ref(false)
const saving = ref(false)
const claims = ref<RewardActivityClaim[]>([])
const savedConfig = ref<RewardActivityConfig>()
const activeFestivalTitle = ref('')
let nextPrizeId = 0

function toForm(config: RewardActivityConfig) {
  return {
    checkIn: {
      enabled: config.check_in.enabled,
      threshold: config.check_in.threshold_cents / 100,
      min: config.check_in.min_reward_cents / 100,
      max: config.check_in.max_reward_cents / 100,
    },
    wheel: {
      enabled: config.wheel.enabled,
      threshold: config.wheel.threshold_cents / 100,
      dailyLimit: config.wheel.daily_limit,
      prizes: config.wheel.prizes.map((prize) => ({
        id: nextPrizeId++,
        name: prize.name,
        amount: prize.reward_cents / 100,
        weight: prize.weight,
      })),
    },
  }
}

const form = ref<ReturnType<typeof toForm>>()
const safeMoney = (value: number) => (Number.isFinite(value) ? value : 0).toFixed(2)
const sliceColor = (index: number) => WHEEL_SLICE_COLORS[index % WHEEL_SLICE_COLORS.length]
const cents = (amount: number) => Math.round((Number.isFinite(amount) ? amount : 0) * 100)

const totalWeight = computed(
  () => form.value?.wheel.prizes.reduce((sum, prize) => sum + Math.max(0, Number(prize.weight) || 0), 0) ?? 0
)
const probability = (weight: number) =>
  totalWeight.value
    ? new Intl.NumberFormat(undefined, { style: 'percent', maximumFractionDigits: 2 }).format(
        Math.max(0, Number(weight) || 0) / totalWeight.value
      )
    : '—'

const checkInAvgRateLabel = computed(() => {
  if (!form.value || !form.value.checkIn.threshold || form.value.checkIn.threshold <= 0) return '—'
  const avg = ((form.value.checkIn.min || 0) + (form.value.checkIn.max || 0)) / 2
  return `${((avg / form.value.checkIn.threshold) * 100).toFixed(1)}%`
})

const wheelExpectedUsd = computed(() => {
  if (!form.value || totalWeight.value <= 0) return 0
  const weighted = form.value.wheel.prizes.reduce(
    (sum, prize) => sum + Math.max(0, Number(prize.amount) || 0) * Math.max(0, Number(prize.weight) || 0),
    0
  )
  return weighted / totalWeight.value
})

const wheelMaxPrizeUsd = computed(() =>
  form.value?.wheel.prizes.reduce((max, prize) => Math.max(max, Number(prize.amount) || 0), 0) ?? 0
)

const wheelCashbackRatio = computed(() => {
  if (!form.value || !form.value.wheel.threshold || form.value.wheel.threshold <= 0) return 0
  return wheelExpectedUsd.value / form.value.wheel.threshold
})

const wheelCashbackRateLabel = computed(() =>
  form.value?.wheel.threshold && form.value.wheel.threshold > 0
    ? `${(wheelCashbackRatio.value * 100).toFixed(1)}%`
    : '—'
)

const recentTotalPayoutCents = computed(() =>
  claims.value.reduce((sum, claim) => sum + Math.max(0, claim.reward_cents), 0)
)

const previewPrizes = computed(() =>
  (form.value?.wheel.prizes ?? []).map((prize) => ({
    name: prize.name.trim(),
    reward_cents: cents(prize.amount),
  }))
)

function serializeFormConfig(): RewardActivityConfig | null {
  if (!form.value) return null
  const { checkIn, wheel } = form.value
  return {
    check_in: {
      enabled: checkIn.enabled,
      threshold_cents: cents(checkIn.threshold),
      min_reward_cents: cents(checkIn.min),
      max_reward_cents: cents(checkIn.max),
    },
    wheel: {
      enabled: wheel.enabled,
      threshold_cents: cents(wheel.threshold),
      daily_limit: wheel.dailyLimit,
      prizes: wheel.prizes.map((prize) => ({
        name: prize.name.trim(),
        reward_cents: cents(prize.amount),
        weight: prize.weight,
      })),
    },
  }
}

const hasUnsavedChanges = computed(() => {
  const current = serializeFormConfig()
  if (!current || !savedConfig.value) return false
  return JSON.stringify(current) !== JSON.stringify(savedConfig.value)
})

type PresetKey = 'conservative' | 'balanced' | 'growth'
const wheelPresets: Array<{
  key: PresetKey
  labelKey: string
  threshold: number
  dailyLimit: number
  prizes: Array<{ name: string; amount: number; weight: number }>
}> = [
  {
    key: 'conservative',
    labelKey: 'rewards.presetConservative',
    threshold: 5,
    dailyLimit: 3,
    prizes: [
      { name: 'Try Again', amount: 0, weight: 3000 },
      { name: 'Spark Credit', amount: 0.1, weight: 5200 },
      { name: 'Token Boost', amount: 0.25, weight: 1400 },
      { name: 'Pro Credit', amount: 1.0, weight: 350 },
      { name: 'Jackpot', amount: 5.0, weight: 50 },
    ],
  },
  {
    key: 'balanced',
    labelKey: 'rewards.presetBalanced',
    threshold: 5,
    dailyLimit: 3,
    prizes: [
      { name: 'Starter Bonus', amount: 0.1, weight: 6000 },
      { name: 'Coding Credit', amount: 0.25, weight: 2600 },
      { name: 'Power Pack', amount: 0.75, weight: 1000 },
      { name: 'Super Box', amount: 2.0, weight: 350 },
      { name: 'Grand Prize', amount: 6.0, weight: 50 },
    ],
  },
  {
    key: 'growth',
    labelKey: 'rewards.presetGrowth',
    threshold: 5,
    dailyLimit: 5,
    prizes: [
      { name: 'Starter Bonus', amount: 0.15, weight: 5500 },
      { name: 'Coding Credit', amount: 0.35, weight: 2600 },
      { name: 'Power Pack', amount: 1.0, weight: 1300 },
      { name: 'Super Box', amount: 2.5, weight: 520 },
      { name: 'Grand Prize', amount: 10.0, weight: 80 },
    ],
  },
]

function applyWheelPreset(key: PresetKey) {
  if (!form.value) return
  const preset = wheelPresets.find((item) => item.key === key)
  if (!preset) return
  form.value.wheel.threshold = preset.threshold
  form.value.wheel.dailyLimit = preset.dailyLimit
  form.value.wheel.prizes = preset.prizes.map((prize) => ({
    id: nextPrizeId++,
    name: prize.name,
    amount: prize.amount,
    weight: prize.weight,
  }))
  appStore.showSuccess(t('rewards.presetApplied', { name: t(preset.labelKey) }))
}

function resetForm() {
  if (savedConfig.value) {
    form.value = toForm(savedConfig.value)
  }
}

function addPrize() {
  form.value?.wheel.prizes.push({ id: nextPrizeId++, name: '', amount: 0, weight: 1 })
}

async function loadFestivalOverride() {
  try {
    const festival = await manageFestival()
    if (!festival?.config?.enabled || festival.config.archived || festival.config.paused) {
      activeFestivalTitle.value = ''
      return
    }
    const now = Date.parse(festival.now) || Date.now()
    const start = Date.parse(festival.config.starts_at)
    const end = Date.parse(festival.config.ends_at)
    activeFestivalTitle.value =
      Number.isFinite(start) && Number.isFinite(end) && now >= start && now < end
        ? festival.config.title || festival.config.key
        : ''
  } catch {
    activeFestivalTitle.value = ''
  }
}

async function load() {
  loading.value = true
  try {
    const config = await getRewardActivityConfig()
    savedConfig.value = config
    form.value = toForm(config)
  } catch {
    appStore.showError(t('rewards.loadFailed'))
  } finally {
    loading.value = false
  }
}

async function loadClaims() {
  loadingClaims.value = true
  try {
    claims.value = await listRewardActivityClaims()
  } catch {
    appStore.showError(t('rewards.loadFailed'))
  } finally {
    loadingClaims.value = false
  }
}

async function save() {
  const config = serializeFormConfig()
  if (!config || saving.value) return
  saving.value = true
  try {
    const updated = await saveRewardActivityConfig(config)
    savedConfig.value = updated
    form.value = toForm(updated)
    appStore.showSuccess(t('rewards.saved'))
  } catch (error) {
    const reason = (error as { reason?: string }).reason
    const messages: Record<string, string> = {
      INVALID_REWARD_THRESHOLD: 'invalidThreshold',
      INVALID_CHECK_IN_REWARD: 'invalidRange',
      INVALID_WHEEL_CONFIG: 'invalidWheel',
      INVALID_WHEEL_PRIZE: 'invalidPrize',
    }
    appStore.showError(t(`rewards.${messages[reason ?? ''] ?? 'saveFailed'}`))
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  void Promise.all([load(), loadClaims(), loadFestivalOverride()])
})
</script>
