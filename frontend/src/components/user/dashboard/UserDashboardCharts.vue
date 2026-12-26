<template>
  <div class="space-y-6">
    <!-- Date Range Filter -->
    <div class="rounded-xl border border-default bg-default px-4 py-3">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap items-center gap-2.5">
          <span class="text-xs font-medium text-muted">{{ t('dashboard.timeRange') }}</span>
          <DateRangePicker
            :start-date="startDate"
            :end-date="endDate"
            @update:startDate="emit('update:startDate', $event)"
            @update:endDate="emit('update:endDate', $event)"
            @change="emit('dateRangeChange', $event)"
          />
          <UButton
            type="button"
            color="neutral"
            variant="outline"
            size="sm"
            icon="i-kubai-rotate-cw"
            :loading="loading"
            :disabled="loading"
            @click="emit('refresh')"
          >
            {{ t('common.refresh') }}
          </UButton>
        </div>
        <div class="flex items-center gap-2">
          <span class="text-xs font-medium text-muted">{{ t('dashboard.granularity') }}</span>
          <div
            class="inline-flex items-center rounded-xl bg-elevated/95 p-0.5 ring-1 ring-default"
            role="group"
            :aria-label="t('dashboard.granularity')"
          >
            <button
              v-for="opt in granularityOptions"
              :key="opt.value"
              type="button"
              class="rounded-lg px-3 py-1 text-xs font-medium transition-colors"
              :class="
                granularity === opt.value
                  ? 'bg-default text-highlighted ring-1 ring-accented/70'
                  : 'text-muted hover:text-highlighted'
              "
              :aria-pressed="granularity === opt.value"
              @click="selectGranularity(opt.value)"
            >
              {{ opt.label }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Charts Grid -->
    <div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
      <!-- Model Distribution Chart -->
      <div class="relative overflow-hidden rounded-xl border border-default bg-default p-5">
        <div v-if="loading" class="absolute inset-0 z-10 flex items-center justify-center bg-default/75">
          <LoadingSpinner size="md" />
        </div>
        <h3 class="mb-4 text-sm font-semibold text-highlighted">{{ t('dashboard.modelDistribution') }}</h3>
        <div class="flex flex-col items-center gap-5 sm:flex-row">
          <div class="h-44 w-44 shrink-0">
            <Doughnut v-if="modelData" :data="modelData" :options="doughnutOptions" />
            <div v-else class="flex h-full items-center justify-center text-sm text-muted">{{ t('dashboard.noDataAvailable') }}</div>
          </div>
          <div class="max-h-48 w-full min-w-0 flex-1 overflow-auto rounded-lg border border-default">
            <table class="w-full text-xs">
              <thead class="sticky top-0 bg-elevated/80">
                <tr class="border-b border-default text-muted">
                  <th class="px-2.5 py-2 text-left font-medium">{{ t('dashboard.model') }}</th>
                  <th class="px-2 py-2 text-right font-medium">{{ t('dashboard.requests') }}</th>
                  <th class="px-2 py-2 text-right font-medium">{{ t('dashboard.tokens') }}</th>
                  <th class="px-2 py-2 text-right font-medium">{{ t('dashboard.actual') }}</th>
                  <th class="px-2.5 py-2 text-right font-medium">{{ t('dashboard.standard') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-default">
                <tr
                  v-for="(model, idx) in models"
                  :key="model.model"
                  class="transition-colors hover:bg-elevated/50"
                >
                  <td class="max-w-[110px] truncate px-2.5 py-1.5 font-medium text-highlighted" :title="model.model">
                    <span class="inline-flex items-center gap-1.5">
                      <span
                        class="size-2 shrink-0 rounded-full"
                        :style="{ backgroundColor: CHART_COLORS[idx % CHART_COLORS.length] }"
                      />
                      <span class="truncate">{{ model.model }}</span>
                    </span>
                  </td>
                  <td class="px-2 py-1.5 text-right tabular-nums text-muted">{{ formatNumber(model.requests) }}</td>
                  <td class="px-2 py-1.5 text-right tabular-nums text-muted">{{ formatTokens(model.total_tokens) }}</td>
                  <td class="px-2 py-1.5 text-right font-medium tabular-nums text-success">${{ formatCost(model.actual_cost) }}</td>
                  <td class="px-2.5 py-1.5 text-right tabular-nums text-muted">${{ formatCost(model.cost) }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <!-- Token Usage Trend Chart -->
      <TokenUsageTrend :trend-data="trend" :loading="loading" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import { Doughnut } from 'vue-chartjs'
import TokenUsageTrend from '@/components/charts/TokenUsageTrend.vue'
import type { TrendDataPoint, ModelStat } from '@/types'
import { formatCostFixed as formatCost, formatNumberLocaleString as formatNumber, formatTokensK as formatTokens } from '@/utils/format'
import { Chart as ChartJS, CategoryScale, LinearScale, PointElement, LineElement, ArcElement, Title, Tooltip, Legend, Filler } from 'chart.js'
ChartJS.register(CategoryScale, LinearScale, PointElement, LineElement, ArcElement, Title, Tooltip, Legend, Filler)

const CHART_COLORS = [
  '#2563eb',
  '#0d9488',
  '#d97706',
  '#7c3aed',
  '#0284c7',
  '#e11d48',
  '#16a34a',
  '#64748b',
]

const props = defineProps<{ loading: boolean, startDate: string, endDate: string, granularity: string, trend: TrendDataPoint[], models: ModelStat[] }>()
const emit = defineEmits(['update:startDate', 'update:endDate', 'update:granularity', 'dateRangeChange', 'granularityChange', 'refresh'])
const { t } = useI18n()

const granularityOptions = computed(() => [
  { value: 'day', label: t('dashboard.day') },
  { value: 'hour', label: t('dashboard.hour') },
])

const selectGranularity = (value: string) => {
  if (props.granularity === value) return
  emit('update:granularity', value)
  emit('granularityChange')
}

const modelData = computed(() => !props.models?.length ? null : {
  labels: props.models.map((m: ModelStat) => m.model),
  datasets: [{
    data: props.models.map((m: ModelStat) => m.total_tokens),
    backgroundColor: props.models.map((_: ModelStat, i: number) => CHART_COLORS[i % CHART_COLORS.length]),
    borderWidth: 2,
    borderColor: 'transparent',
  }]
})

const doughnutOptions = {
  responsive: true,
  maintainAspectRatio: false,
  cutout: '64%',
  plugins: {
    legend: { display: false },
    tooltip: {
      callbacks: {
        label: (context: any) => `${context.label}: ${formatTokens(context.parsed)} tokens`
      }
    }
  }
}
</script>
