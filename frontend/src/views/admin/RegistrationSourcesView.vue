<template>
  <AppLayout>
    <div class="space-y-6">
      <PageHeader
        :title="t('operations.registrationSources')"
        :description="t('operations.registrationDescription')"
      >
        <template #actions>
          <button type="button" class="btn btn-secondary" @click="showCampaignLink = true">
            <Icon name="link" size="sm" aria-hidden="true" />
            {{ t('operations.campaignLink.title') }}
          </button>
          <button type="button" class="btn btn-secondary" :disabled="exporting || loading" @click="downloadCSV">
            <Icon name="download" size="sm" aria-hidden="true" />
            {{ t('operations.exportCSV') }}
          </button>
        </template>
      </PageHeader>

      <!-- Filter Toolbar -->
      <div class="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-border/80 bg-card p-4 shadow-sm">
        <div class="flex flex-wrap items-center gap-3">
          <div class="inline-flex flex-wrap items-center rounded-full border border-border bg-background p-0.5">
            <button
              v-for="opt in rangeOptions"
              :key="opt.value"
              type="button"
              :class="[
                'rounded-full px-3 py-1 text-xs font-medium transition-colors',
                range === opt.value
                  ? 'bg-foreground text-background shadow-sm'
                  : 'text-muted-foreground hover:text-foreground'
              ]"
              @click="selectRange(opt.value)"
            >
              {{ t(opt.label) }}
            </button>
          </div>
          <DateRangePicker
            v-if="range === 'custom'"
            v-model:start-date="startDate"
            v-model:end-date="endDate"
            @change="reload"
          />
        </div>

        <div class="inline-flex flex-wrap items-center rounded-full border border-border bg-background p-0.5">
          <button
            v-for="opt in dimensionOptions"
            :key="opt.value"
            type="button"
            :data-testid="`dimension-${opt.value}`"
            :class="[
              'rounded-full px-3 py-1 text-xs font-medium transition-colors',
              dimension === opt.value
                ? 'bg-foreground text-background shadow-sm'
                : 'text-muted-foreground hover:text-foreground'
            ]"
            @click="selectDimension(opt.value)"
          >
            {{ t(opt.label) }}
          </button>
        </div>
      </div>

      <!-- KPI Metric Cards -->
      <div v-if="loading && !summary" class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <div
          v-for="i in 4"
          :key="`reg-kpi-sk-${i}`"
          class="flex flex-col justify-between rounded-2xl border border-border/80 bg-card p-5 shadow-sm"
        >
          <div class="flex items-center justify-between gap-2">
            <Skeleton class="h-3.5 w-24" />
            <Skeleton class="size-9 rounded-full" />
          </div>
          <Skeleton class="mt-3 h-7 w-20" />
        </div>
      </div>
      <div v-else class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <div
          v-for="metric in metrics"
          :key="metric.label"
          class="flex flex-col justify-between rounded-2xl border border-border/80 bg-card p-5 shadow-sm"
        >
          <div class="flex items-center justify-between gap-2">
            <p class="truncate text-xs font-medium text-muted-foreground">{{ t(metric.label) }}</p>
            <div
              :class="[
                'flex size-9 shrink-0 items-center justify-center rounded-full text-white shadow-sm',
                metric.iconBg
              ]"
            >
              <Icon :name="metric.icon" size="sm" :stroke-width="2" />
            </div>
          </div>
          <div class="mt-3 flex items-baseline gap-2">
            <p class="truncate text-2xl font-bold tracking-tight tabular-nums text-foreground">
              {{ metric.value == null ? '—' : number(metric.value) }}
            </p>
            <span v-if="metric.subtext" class="text-xs font-medium tabular-nums text-muted-foreground">
              {{ metric.subtext }}
            </span>
          </div>
        </div>
      </div>

      <!-- Charts -->
      <div class="grid grid-cols-1 gap-4 lg:grid-cols-3">
        <div class="min-w-0 rounded-2xl border border-border/80 bg-card p-5 shadow-sm lg:col-span-2">
          <h2 class="mb-4 text-sm font-semibold tracking-tight text-foreground">{{ t('operations.signupTrend') }}</h2>
          <Skeleton v-if="loading && !trend.labels.length" class="h-64 w-full rounded-xl" />
          <div v-else-if="trend.labels.length" class="h-64">
            <Line :data="trend" :options="trendOptions" :aria-label="t('operations.signupTrend')" />
          </div>
          <p v-else class="flex h-64 items-center justify-center text-sm text-muted-foreground">
            {{ t('empty.noData') }}
          </p>
        </div>
        <div class="min-w-0 rounded-2xl border border-border/80 bg-card p-5 shadow-sm">
          <h2 class="mb-4 text-sm font-semibold tracking-tight text-foreground">{{ t('operations.sourceShare') }}</h2>
          <Skeleton v-if="loading && !rankings.length" class="mx-auto size-56 rounded-full" />
          <div v-else-if="rankings.length" class="mx-auto h-64 max-w-72">
            <Doughnut :data="distribution" :options="distributionOptions" :aria-label="t('operations.sourceShare')" />
          </div>
          <p v-else class="flex h-64 items-center justify-center text-sm text-muted-foreground">
            {{ t('empty.noData') }}
          </p>
        </div>
      </div>

      <!-- Rankings Table -->
      <section class="space-y-3">
        <h2 class="text-sm font-semibold tracking-tight text-foreground">{{ t('operations.rankings') }}</h2>
        <div class="overflow-hidden rounded-2xl border border-border/80 bg-card shadow-sm">
          <DataTable :columns="rankColumns" :data="rankings" row-key="source" :loading="loading">
            <template #cell-source="{ value }">
              <button
                type="button"
                class="inline-flex items-center gap-2 font-medium text-foreground underline-offset-4 transition-colors hover:underline"
                @click="selectSource(value)"
              >
                <span
                  v-if="dimension === 'auto_channel'"
                  class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium"
                  :class="channelBadgeClass(value)"
                >
                  {{ sourceLabel(value) }}
                </span>
                <span v-else>{{ sourceLabel(value) }}</span>
              </button>
            </template>
            <template #cell-count="{ value }">
              <span class="font-medium tabular-nums text-foreground">{{ number(value) }}</span>
            </template>
            <template #cell-percentage="{ value }">
              <span class="tabular-nums text-muted-foreground">{{ number(value, 2) }}%</span>
            </template>
          </DataTable>
        </div>
      </section>

      <!-- Users Table -->
      <section ref="usersSection" class="space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <h2 class="text-sm font-semibold tracking-tight text-foreground">{{ t('operations.usersInRange') }}</h2>
          <Select
            v-model="source"
            :aria-label="t('operations.allSources')"
            :options="[{ value: '', label: t('operations.allSources') }, ...rankings.map(item => ({ value: item.source, label: sourceLabel(item.source) }))]"
            class="w-56 max-w-full"
            @change="setPage(1)"
          />
        </div>
        <div class="overflow-hidden rounded-2xl border border-border/80 bg-card shadow-sm">
          <DataTable :columns="userColumns" :data="userRows" :loading="usersLoading">
            <template #cell-id="{ value }">
              <span class="font-mono text-xs tabular-nums text-muted-foreground">{{ value }}</span>
            </template>
            <template #cell-email="{ row }">
              <div class="font-medium text-foreground">{{ row.email }}</div>
              <div v-if="row.username" class="mt-0.5 text-xs text-muted-foreground">{{ row.username }}</div>
            </template>
            <template #cell-resolved_source="{ row }">
              <div class="flex flex-wrap items-center gap-1.5">
                <span class="font-medium text-foreground">
                  {{ autoSourceLabel(row.resolved_source || row.detected_source || 'unknown') }}
                </span>
                <span
                  v-if="row.resolved_channel || row.detected_channel"
                  class="inline-flex items-center rounded-full px-2 py-0.5 text-[11px] font-medium"
                  :class="channelBadgeClass(row.resolved_channel || row.detected_channel || 'unknown')"
                >
                  {{ autoChannelLabel(row.resolved_channel || row.detected_channel || 'unknown') }}
                </span>
                <code
                  v-if="row.click_id_type"
                  class="rounded bg-rose-500/10 px-1.5 py-0.5 font-mono text-[10px] font-medium text-rose-700 dark:text-rose-300"
                >{{ row.click_id_type }}</code>
              </div>
              <div v-if="row.selected_source" class="mt-0.5 text-xs text-muted-foreground">
                {{ selectedLabel(row.selected_source) }}<span v-if="row.source_note"> · {{ row.source_note }}</span>
              </div>
            </template>
            <template #cell-referrer_host="{ row }">
              <div v-if="row.referrer_host" class="font-mono text-xs text-foreground" :title="row.referrer_url || row.referrer_host">
                {{ row.referrer_host }}
              </div>
              <div v-if="row.landing_path" class="mt-0.5 font-mono text-xs text-muted-foreground">
                {{ row.landing_path }}
              </div>
              <span v-if="!row.referrer_host && !row.landing_path" class="text-muted-foreground">—</span>
            </template>
            <template #cell-country_code="{ row }">
              <div v-if="row.country_code" class="text-xs font-medium text-foreground">
                {{ countryLabel(row.country_code) }}
              </div>
              <div v-if="row.accept_language || row.registration_ip" class="mt-0.5 font-mono text-[11px] text-muted-foreground">
                <span v-if="row.accept_language">{{ row.accept_language }}</span>
                <span v-if="row.accept_language && row.registration_ip"> · </span>
                <span v-if="row.registration_ip">{{ row.registration_ip }}</span>
              </div>
              <span v-if="!row.country_code && !row.accept_language && !row.registration_ip" class="text-muted-foreground">—</span>
            </template>
            <template #cell-utm_source="{ row }">
              <span class="text-foreground">{{ row.utm_source || '—' }}</span>
              <div v-if="row.utm_campaign || row.utm_medium" class="mt-0.5 break-words text-xs text-muted-foreground">
                {{ [row.utm_medium, row.utm_campaign].filter(Boolean).join(' / ') }}
              </div>
            </template>
            <template #cell-promo_code="{ value }">
              <code
                v-if="value"
                class="rounded border border-border/60 bg-muted px-2 py-0.5 font-mono text-xs tabular-nums text-foreground"
              >{{ value }}</code>
              <span v-else class="text-muted-foreground">—</span>
            </template>
            <template #cell-created_at="{ value }">
              <span class="tabular-nums text-muted-foreground">{{ formatDateTime(value) }}</span>
            </template>
          </DataTable>
        </div>
        <Pagination
          v-if="total"
          :page="page"
          :total="total"
          :page-size="pageSize"
          @update:page="setPage"
          @update:page-size="setPageSize"
        />
      </section>
    </div>
    <RegistrationCampaignLinkDialog :show="showCampaignLink" @close="showCampaignLink = false" />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ArcElement, CategoryScale, Chart as ChartJS, Legend, LinearScale, LineElement, PointElement, Tooltip
} from 'chart.js'
import { Doughnut, Line } from 'vue-chartjs'
import { getRegistrationSources, listRegistrationSourceUsers, exportRegistrationSources } from '@/api/admin/registrationSources'
import AppLayout from '@/components/layout/AppLayout.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import RegistrationCampaignLinkDialog from '@/components/admin/registration/RegistrationCampaignLinkDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import { Skeleton } from '@/components/ui/skeleton'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import Select from '@/components/common/Select.vue'
import DataTable from '@/components/common/DataTable.vue'
import Pagination from '@/components/common/Pagination.vue'
import { useAppStore } from '@/stores/app'
import type { RegistrationSourceDimension, RegistrationSourceQuery, RegistrationSourceSummary, RegistrationSourceUser } from '@/types/operations'
import { formatDateLocalInput, formatDateTime } from '@/utils/format'
import { extractApiErrorMessage } from '@/utils/apiError'

ChartJS.register(ArcElement, CategoryScale, Legend, LinearScale, LineElement, PointElement, Tooltip)

const { t, te, locale } = useI18n()
const app = useAppStore()
const range = ref<RegistrationSourceQuery['range']>('7d')
const dimension = ref<RegistrationSourceDimension>('auto_source')
const rangeOptions: Array<{ value: RegistrationSourceQuery['range']; label: string }> = [
  { value: 'today', label: 'dates.today' },
  { value: '7d', label: 'dates.last7Days' },
  { value: '30d', label: 'dates.last30Days' },
  { value: 'custom', label: 'operations.customRange' },
]
const dimensionOptions: Array<{ value: RegistrationSourceDimension; label: string }> = [
  { value: 'auto_source', label: 'operations.autoSource' },
  { value: 'auto_channel', label: 'operations.autoChannel' },
  { value: 'country', label: 'operations.countryRegion' },
  { value: 'landing_page', label: 'operations.landingPage' },
  { value: 'utm', label: 'operations.utmSource' },
  { value: 'selected', label: 'operations.selectedSource' },
]
const today = new Date()
const weekStart = new Date(today)
weekStart.setDate(today.getDate() - 6)
const startDate = ref(formatDateLocalInput(weekStart))
const endDate = ref(formatDateLocalInput(today))
const source = ref('')
const summary = ref<RegistrationSourceSummary>()
const userRows = ref<RegistrationSourceUser[]>([])
const loading = ref(false)
const usersLoading = ref(false)
const exporting = ref(false)
const showCampaignLink = ref(false)
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const usersSection = ref<HTMLElement>()
let summaryRequest: AbortController | undefined
let usersRequest: AbortController | undefined

const metrics = computed(() => {
  const s = summary.value
  const isManual = dimension.value === 'selected'
  const identifiedCount = s?.identified_count ?? 0
  const rangeTotal = s?.range_registrations ?? 0
  const identifiedPct = !isManual && rangeTotal > 0
    ? `${number((identifiedCount / rangeTotal) * 100, 1)}%`
    : ''
  return [
    { label: 'operations.totalRegistrations', value: s?.total_registrations, subtext: '', icon: 'users' as const, iconBg: 'bg-blue-500' },
    { label: 'operations.todayRegistrations', value: s?.today_registrations, subtext: '', icon: 'userPlus' as const, iconBg: 'bg-emerald-500' },
    { label: 'operations.rangeRegistrations', value: s?.range_registrations, subtext: '', icon: 'trendingUp' as const, iconBg: 'bg-violet-500' },
    isManual
      ? { label: 'operations.unreported', value: s?.unreported_count, subtext: '', icon: 'questionCircle' as const, iconBg: 'bg-amber-500' }
      : { label: 'operations.identifiedInRange', value: s?.identified_count, subtext: identifiedPct, icon: 'checkCircle' as const, iconBg: 'bg-teal-500' },
  ]
})

function selectRange(value: RegistrationSourceQuery['range']) {
  if (range.value === value) return
  range.value = value
  void reload()
}

function selectDimension(value: RegistrationSourceDimension) {
  if (dimension.value === value) return
  dimension.value = value
  void reload()
}

const rankings = computed(() => [...(summary.value?.channels ?? [])].sort((a, b) => b.count - a.count || a.source.localeCompare(b.source)))
const rankColumns = computed(() => [
  { key: 'source', label: t('operations.registrationSources') },
  { key: 'count', label: t('operations.users') },
  { key: 'percentage', label: t('operations.percentage') },
])
const userColumns = computed(() => [
  { key: 'id', label: 'ID' },
  { key: 'email', label: t('common.email') },
  { key: 'resolved_source', label: t('operations.autoSource') },
  { key: 'referrer_host', label: t('operations.referrerAndLanding') },
  { key: 'country_code', label: t('operations.regionAndLanguage') },
  { key: 'utm_source', label: t('operations.utmSource') },
  { key: 'signup_source', label: t('operations.signupMethod') },
  { key: 'inviter_id', label: t('operations.inviter') },
  { key: 'promo_code', label: t('operations.promo') },
  { key: 'created_at', label: t('operations.date') },
])
const palette = ['#2563eb', '#059669', '#d97706', '#7c3aed', '#dc2626', '#0891b2', '#475569', '#db2777', '#0d9488', '#ea580c']
const distribution = computed(() => ({
  labels: rankings.value.map(row => sourceLabel(row.source)),
  datasets: [{ data: rankings.value.map(row => row.count), backgroundColor: rankings.value.map((_, index) => palette[index % palette.length]), borderWidth: 0 }],
}))
const trend = computed(() => {
  const daily = summary.value?.daily ?? []
  const labels = [...new Set(daily.map(row => row.date))].sort()
  const values = new Map(daily.map(row => [`${row.date}|${row.source}`, row.count]))
  return {
    labels,
    datasets: rankings.value.slice(0, 8).map((row, index) => ({
      label: sourceLabel(row.source),
      data: labels.map(date => values.get(`${date}|${row.source}`) ?? 0),
      borderColor: palette[index % palette.length],
      backgroundColor: palette[index % palette.length],
      tension: 0.2, pointRadius: 2,
    })),
  }
})
const distributionOptions = { responsive: true, maintainAspectRatio: false, plugins: { legend: { display: false } } }
const trendOptions = {
  responsive: true, maintainAspectRatio: false,
  scales: { y: { beginAtZero: true, ticks: { precision: 0 } } },
  plugins: { legend: { position: 'bottom' as const } },
}

const regionNames = computed(() => {
  try {
    if (typeof Intl !== 'undefined' && typeof Intl.DisplayNames === 'function') {
      return new Intl.DisplayNames([locale.value], { type: 'region' })
    }
  } catch { /* fallback to ISO code */ }
  return null
})

function countryFlagEmoji(code: string): string {
  const upper = code.trim().toUpperCase()
  if (!/^[A-Z]{2}$/.test(upper)) return ''
  return String.fromCodePoint(0x1f1e6 + upper.charCodeAt(0) - 65, 0x1f1e6 + upper.charCodeAt(1) - 65)
}

function countryLabel(code: string): string {
  if (!code || code === 'unknown') return t('operations.autoChannelLabels.unknown')
  const upper = code.toUpperCase()
  const flag = countryFlagEmoji(upper)
  let name = ''
  try {
    name = regionNames.value?.of(upper) || ''
  } catch {
    name = ''
  }
  if (name && name !== upper) {
    return `${flag ? `${flag} ` : ''}${name} (${upper})`
  }
  return `${flag ? `${flag} ` : ''}${upper}`
}

function selectedLabel(value?: string) {
  const key = value || 'unknown'
  const fullKey = `operations.sourceLabels.${key}`
  return te(fullKey) ? t(fullKey) : key
}

function autoChannelLabel(value: string) {
  const key = value || 'unknown'
  const fullKey = `operations.autoChannelLabels.${key}`
  return te(fullKey) ? t(fullKey) : key
}

function autoSourceLabel(value: string) {
  const key = value || 'unknown'
  const fullKey = `operations.autoSourceLabels.${key}`
  return te(fullKey) ? t(fullKey) : key
}

function channelBadgeClass(channel: string): string {
  switch (channel) {
    case 'ai_search':
      return 'bg-violet-500/15 text-violet-700 dark:text-violet-300'
    case 'organic_search':
      return 'bg-blue-500/15 text-blue-700 dark:text-blue-300'
    case 'paid_ads':
      return 'bg-rose-500/15 text-rose-700 dark:text-rose-300'
    case 'referral_invite':
      return 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
    case 'social':
      return 'bg-sky-500/15 text-sky-700 dark:text-sky-300'
    case 'developer_community':
      return 'bg-indigo-500/15 text-indigo-700 dark:text-indigo-300'
    case 'email_campaign':
      return 'bg-amber-500/15 text-amber-800 dark:text-amber-300'
    case 'content_landing':
      return 'bg-teal-500/15 text-teal-700 dark:text-teal-300'
    case 'external_referral':
      return 'bg-orange-500/15 text-orange-700 dark:text-orange-300'
    case 'direct':
      return 'bg-slate-500/15 text-slate-700 dark:text-slate-300'
    default:
      return 'bg-muted text-muted-foreground'
  }
}

function sourceLabel(value: string) {
  switch (dimension.value) {
    case 'auto_source':
      return autoSourceLabel(value)
    case 'auto_channel':
      return autoChannelLabel(value)
    case 'country':
      return countryLabel(value)
    case 'landing_page':
      return value === 'unknown' ? t('operations.autoChannelLabels.unknown') : value
    case 'selected':
      return selectedLabel(value)
    default:
      return value === 'unknown' ? selectedLabel(value) : value
  }
}

function number(value: number, decimals = 0) {
  return new Intl.NumberFormat(locale.value, { maximumFractionDigits: decimals }).format(value)
}

function query(): RegistrationSourceQuery {
  return {
    range: range.value, dimension: dimension.value,
    ...(range.value === 'custom' ? { start_date: startDate.value, end_date: endDate.value } : {}),
  }
}

function validRange() {
  if (range.value !== 'custom' || (startDate.value && endDate.value && startDate.value <= endDate.value)) return true
  app.showError(t('operations.invalidDateRange'))
  return false
}

async function reload() {
  if (!validRange()) return
  source.value = ''
  page.value = 1
  summaryRequest?.abort()
  const request = new AbortController()
  summaryRequest = request
  loading.value = true
  const usersLoad = loadUsers()
  try {
    const result = await getRegistrationSources(query(), request.signal)
    if (!request.signal.aborted) summary.value = result
  } catch (error) {
    if (!request.signal.aborted) {
      summary.value = undefined
      app.showError(extractApiErrorMessage(error, t('common.error')))
    }
  } finally {
    if (!request.signal.aborted) loading.value = false
    await usersLoad
  }
}

async function loadUsers() {
  if (!validRange()) return
  usersRequest?.abort()
  const request = new AbortController()
  usersRequest = request
  usersLoading.value = true
  try {
    const result = await listRegistrationSourceUsers({
      ...query(), source: source.value || undefined, page: page.value, page_size: pageSize.value,
    }, request.signal)
    if (request.signal.aborted) return
    userRows.value = result.items
    total.value = result.total
    page.value = result.page
    pageSize.value = result.page_size
  } catch (error) {
    if (!request.signal.aborted) {
      userRows.value = []
      total.value = 0
      app.showError(extractApiErrorMessage(error, t('common.error')))
    }
  } finally {
    if (!request.signal.aborted) usersLoading.value = false
  }
}

function setPage(value: number) {
  page.value = value
  void loadUsers()
}

function setPageSize(value: number) {
  pageSize.value = value
  setPage(1)
}

function selectSource(value: string) {
  source.value = value
  setPage(1)
  usersSection.value?.scrollIntoView({ block: 'start' })
}

async function downloadCSV() {
  if (!validRange()) return
  exporting.value = true
  try {
    const data = await exportRegistrationSources({ ...query(), source: source.value || undefined })
    const url = URL.createObjectURL(data)
    try {
      const link = document.createElement('a')
      link.href = url
      link.download = `registration-sources-${formatDateLocalInput(new Date())}.csv`
      link.click()
    } finally {
      window.setTimeout(() => URL.revokeObjectURL(url), 1000)
    }
  } catch (error) {
    app.showError(extractApiErrorMessage(error, t('common.error')))
  } finally {
    exporting.value = false
  }
}

onMounted(reload)
onUnmounted(() => {
  summaryRequest?.abort()
  usersRequest?.abort()
})
</script>
