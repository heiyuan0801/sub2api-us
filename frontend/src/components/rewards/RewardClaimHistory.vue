<template>
  <section class="rounded-2xl border border-border/80 bg-card p-5 shadow-sm">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-2.5">
        <h2 class="text-base font-semibold tracking-tight text-foreground">{{ t('rewards.history') }}</h2>
        <span
          v-if="claims.length > 0"
          class="inline-flex items-center rounded-full border border-emerald-500/25 bg-emerald-500/10 px-2.5 py-0.5 text-xs font-medium tabular-nums text-emerald-700 dark:text-emerald-300"
        >
          {{ t('rewards.historyTotal', { amount: formatUsd(totalCreditedCents) }) }}
        </span>
      </div>

      <div
        v-if="claims.length > 0"
        class="inline-flex items-center rounded-lg border border-border/80 bg-muted/40 p-0.5 text-xs"
        role="tablist"
        :aria-label="t('rewards.activity')"
      >
        <button
          v-for="tab in filterTabs"
          :key="tab.value"
          type="button"
          role="tab"
          :aria-selected="activeFilter === tab.value"
          class="rounded-md px-2.5 py-1 font-medium transition-colors"
          :class="
            activeFilter === tab.value
              ? 'bg-background text-foreground shadow-xs'
              : 'text-muted-foreground hover:text-foreground'
          "
          @click="activeFilter = tab.value"
        >
          {{ tab.label }}
        </button>
      </div>
    </div>

    <div
      v-if="claims.length === 0"
      class="mt-4 flex flex-col items-center justify-center rounded-xl border border-dashed border-border/80 bg-muted/20 px-4 py-8 text-center"
    >
      <div class="flex size-10 items-center justify-center rounded-full bg-muted text-muted-foreground">
        <Icon name="trophy" size="sm" :stroke-width="1.75" />
      </div>
      <p class="mt-2.5 text-sm text-muted-foreground">{{ t('rewards.noHistory') }}</p>
    </div>

    <p v-else-if="filteredClaims.length === 0" class="mt-4 py-6 text-center text-sm text-muted-foreground">
      {{ t('rewards.noHistoryFiltered') }}
    </p>

    <div v-else class="mt-4 overflow-x-auto">
      <table class="w-full text-left text-sm">
        <thead class="text-xs text-muted-foreground">
          <tr class="border-b border-border/80">
            <th scope="col" class="py-2.5 pr-4 font-medium">{{ t('rewards.date') }}</th>
            <th v-if="showUser" scope="col" class="py-2.5 pr-4 font-medium">{{ t('rewards.userId') }}</th>
            <th scope="col" class="py-2.5 pr-4 font-medium">{{ t('rewards.activity') }}</th>
            <th scope="col" class="py-2.5 text-right font-medium">{{ t('rewards.reward') }}</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border/60">
          <tr v-for="claim in filteredClaims" :key="claim.id" class="transition-colors hover:bg-muted/30">
            <td class="whitespace-nowrap py-3 pr-4 text-xs tabular-nums text-muted-foreground">
              {{ formatDateTime(claim.created_at) }}
            </td>
            <td v-if="showUser" class="py-3 pr-4 font-mono text-xs tabular-nums text-foreground">
              #{{ claim.user_id }}
            </td>
            <td class="py-3 pr-4">
              <span
                class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium"
                :class="
                  claim.kind === 'check_in'
                    ? 'bg-emerald-500/12 text-emerald-700 dark:text-emerald-300'
                    : 'bg-violet-500/12 text-violet-700 dark:text-violet-300'
                "
              >
                <Icon :name="claim.kind === 'check_in' ? 'calendar' : 'sparkles'" size="xs" :stroke-width="2" />
                {{ t(claim.kind === 'check_in' ? 'rewards.checkIn' : 'rewards.wheel') }}
              </span>
            </td>
            <td class="py-3 text-right tabular-nums">
              <span v-if="claim.reward_cents > 0" class="font-semibold text-emerald-600 dark:text-emerald-400">
                +{{ formatUsd(claim.reward_cents) }}
              </span>
              <span v-else class="text-xs text-muted-foreground">{{ t('rewards.noPrize') }}</span>
              <span
                v-if="claim.prize_name"
                class="ml-2 inline-block rounded-md bg-muted/60 px-1.5 py-0.5 text-xs text-muted-foreground"
              >
                {{ claim.prize_name }}
              </span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { RewardActivityClaim, RewardActivityKind } from '@/api/rewardActivities'
import { formatDateTime } from '@/utils/format'

const props = defineProps<{ claims: RewardActivityClaim[]; showUser?: boolean }>()
const { t } = useI18n()

type FilterValue = 'all' | RewardActivityKind
const activeFilter = ref<FilterValue>('all')

const filterTabs = computed(() => [
  { value: 'all' as const, label: t('rewards.filterAll') },
  { value: 'check_in' as const, label: t('rewards.checkIn') },
  { value: 'wheel' as const, label: t('rewards.wheel') },
])

const filteredClaims = computed(() =>
  activeFilter.value === 'all'
    ? props.claims
    : props.claims.filter((claim) => claim.kind === activeFilter.value)
)

const totalCreditedCents = computed(() =>
  filteredClaims.value.reduce((sum, claim) => sum + Math.max(0, claim.reward_cents), 0)
)

const formatUsd = (cents: number) => `$${(cents / 100).toFixed(2)}`
</script>
