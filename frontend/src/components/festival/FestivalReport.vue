<template>
  <section class="box">
    <template v-if="tab === 7">
      <div class="numbers">
        <div v-for="m in metrics" :key="m[0]">
          <small>{{ m[0] }}</small>
          <b>{{ m[1] }}</b>
        </div>
      </div>
      <p>{{ t('admin.festival.report.metricsHint') }}</p>
      <template v-if="report.social">
        <h3>{{ t('admin.festival.report.socialHeading') }}</h3>
        <div class="numbers">
          <div>
            <small>{{ t('admin.festival.report.boostStats') }}</small>
            <b>{{ report.social.invites }} / {{ report.social.boosts }}</b>
          </div>
          <div>
            <small>{{ t('admin.festival.report.boostStars') }}</small>
            <b>{{ report.social.stars }} ★</b>
          </div>
          <div>
            <small>{{ t('admin.festival.report.cutStats') }}</small>
            <b>{{ report.social.rounds }} / {{ report.social.cuts }}</b>
          </div>
          <div>
            <small>{{ t('admin.festival.report.cutPaid') }}</small>
            <b>{{ report.social.claims }} / {{ money(report.social.paid) }}</b>
          </div>
        </div>
      </template>
      <h3>{{ t('admin.festival.report.funnelHeading') }}</h3>
      <div v-for="bar in funnel" :key="bar.name" class="bar">
        <span>{{ bar.name }}</span>
        <progress :value="bar.value" :max="maxFunnel" />
        <b>{{ bar.value }}</b>
      </div>
      <h3>
        {{ t('admin.festival.report.trendHeading') }}
        <select v-if="currencies.length > 1" v-model="selected" :aria-label="t('admin.festival.report.currencyAria')">
          <option v-for="s in currencies" :key="s">{{ s }}</option>
        </select>
      </h3>
      <p>{{ t('admin.festival.report.trendHint', { currency }) }}</p>
      <div class="chart">
        <div
          v-for="d in trend"
          :key="d.day"
          class="point"
          :title="t('admin.festival.report.trendTooltip', { day: d.day, paid: d.paid, rewards: money(d.rewards) })"
        >
          <small>{{ d.paid }} / {{ money(d.rewards) }}</small>
          <div>
            <i :style="{ height: (d.paid / maxTrend) * 100 + '%' }" />
            <i :style="{ height: (d.rewards / maxRewards) * 100 + '%' }" />
          </div>
          <small>{{ d.day.slice(5) }}</small>
        </div>
        <p v-if="!report.trend.length">{{ t('admin.festival.report.trendEmpty') }}</p>
      </div>
      <h3>{{ t('admin.festival.report.prizesHeading') }}</h3>
      <div v-for="p in report.prizes" :key="p.name" class="bar">
        <span>{{ p.name }}</span>
        <progress :value="p.count" :max="draws" />
        <b>{{ t('admin.festival.report.prizeCount', { count: p.count, amount: money(p.cents) }) }}</b>
      </div>
      <p v-if="!draws">{{ t('admin.festival.report.prizesEmpty') }}</p>
      <h3>{{ t('admin.festival.report.risksHeading') }}</h3>
      <p v-if="!report.risks.length">{{ t('admin.festival.report.risksEmpty') }}</p>
      <p v-for="r in report.risks" :key="r.user">
        {{
          t('admin.festival.report.riskRow', {
            time: stamp(r.time),
            user: r.user,
            owner: r.owner,
            reason: r.reason === 'ip' ? t('admin.festival.report.riskIp') : t('admin.festival.report.riskDevice'),
          })
        }}
      </p>
    </template>

    <template v-else>
      <div class="tools">
        <input
          v-model.trim="search"
          :aria-label="t('admin.festival.report.searchAria')"
          :placeholder="t('admin.festival.report.searchPlaceholder')"
          @keydown.enter.prevent="filter(search)"
        />
        <button type="button" @click="filter(search)">{{ t('admin.festival.report.searchBtn') }}</button>
        <select :value="query" @change="filter(($event.target as HTMLSelectElement).value)">
          <option value="">{{ t('admin.festival.report.allRecords') }}</option>
          <option v-for="opt in filterOptions" :key="opt.key" :value="opt.key">{{ opt.label }}</option>
        </select>
      </div>
      <div class="scroll">
        <table>
          <thead>
            <tr>
              <th>{{ t('admin.festival.report.colTime') }}</th>
              <th>{{ t('admin.festival.report.colUser') }}</th>
              <th>{{ t('admin.festival.report.colReward') }}</th>
              <th>{{ t('admin.festival.report.colRaw') }}</th>
              <th>{{ t('admin.festival.report.colBudget') }}</th>
              <th>{{ t('admin.festival.report.colOrder') }}</th>
              <th>{{ t('admin.festival.report.colState') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="l in report.ledger" :key="l.id">
              <td>{{ stamp(l.created_at) }}</td>
              <td>
                #{{ l.user_id }} {{ l.email }}
                <small v-if="l.friend_id">{{ t('admin.festival.report.friendTag', { id: l.friend_id }) }}</small>
              </td>
              <td>{{ grantLabel(l.kind) }}</td>
              <td>{{ money(l.amount_cents) }} {{ l.friend_cents ? ' + ' + money(l.friend_cents) : '' }}</td>
              <td>{{ money(l.cost) }}</td>
              <td>{{ l.order_id || '—' }}</td>
              <td>
                {{ stateLabel(l.state) }}
                <small v-if="l.recovered + l.friend_recovered">
                  {{ t('admin.festival.report.recovered', { amount: money(l.recovered + l.friend_recovered) }) }}
                </small>
                <small v-if="l.pending > 0" class="warn">
                  {{ t('admin.festival.report.pendingReview', { amount: money(l.pending) }) }}
                </small>
              </td>
            </tr>
          </tbody>
        </table>
        <p v-if="!report.ledger.length">{{ t('admin.festival.report.noLedger') }}</p>
      </div>
      <div class="tools">
        <span>{{ t('admin.festival.report.pagination', { count: report.count, page }) }}</span>
        <button type="button" :disabled="page <= 1" @click="$emit('search', query, page - 1)">
          {{ t('admin.festival.report.prevPage') }}
        </button>
        <button type="button" :disabled="page * 25 >= report.count" @click="$emit('search', query, page + 1)">
          {{ t('admin.festival.report.nextPage') }}
        </button>
      </div>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { grantNames, money, shanghai, type FestivalReport } from '@/api/festival'

const { t } = useI18n()
const props = defineProps<{ report: FestivalReport; tab: number; query: string; page: number }>()
const emit = defineEmits<{ search: [query: string, page: number] }>()
const search = ref('')
const stamp = (s: string) => shanghai(s).replace('T', ' ')
const stateKeys = ['credited', 'released', 'late', 'refunded', 'reserved'] as const

function grantLabel(kind: string) {
  const key = 'festival.grants.' + kind
  const label = t(key)
  return label !== key ? label : grantNames[kind] || kind
}
function stateLabel(state: string) {
  const key = 'admin.festival.report.states.' + state
  const label = t(key)
  return label !== key ? label : state
}
const filterOptions = computed(() => [
  ...Object.keys(grantNames).map((k) => ({ key: k, label: grantLabel(k) })),
  ...stateKeys.map((k) => ({ key: k, label: stateLabel(k) })),
])
function filter(value: string) {
  emit('search', value, 1)
}
const selected = ref('')
const currencies = computed(() => Object.keys(props.report.revenue))
const currency = computed(() => (currencies.value.includes(selected.value) ? selected.value : currencies.value[0] || 'USD'))
const trend = computed(() => props.report.trend.map((d) => ({ ...d, paid: d.paid[currency.value] || 0 })))
const maxRewards = computed(() => Math.max(1, ...trend.value.map((d) => d.rewards)))
const metrics = computed(() => {
  const r = props.report
  return [
    [t('admin.festival.report.visits'), r.visits],
    [t('admin.festival.report.participants'), r.participants],
    [t('admin.festival.report.newUsers'), r.new_users],
    [t('admin.festival.report.payingUsers'), r.paying],
    [
      t('admin.festival.report.revenue'),
      Object.entries(r.revenue)
        .map(([code, sum]) => code + ' ' + sum)
        .join(' / ') || '—',
    ],
    [t('admin.festival.report.conversion'), r.participants ? ((r.conversions / r.participants) * 100).toFixed(1) + '%' : '—'],
  ]
})
const funnel = computed(() => [
  { name: t('admin.festival.report.visits'), value: props.report.visits },
  { name: t('admin.festival.report.participants'), value: props.report.participants },
  { name: t('admin.festival.report.funnelConverted'), value: props.report.conversions },
])
const maxFunnel = computed(() => Math.max(1, ...funnel.value.map((v) => v.value)))
const maxTrend = computed(() => Math.max(1, ...trend.value.map((v) => v.paid)))
const draws = computed(() => props.report.prizes.reduce((n, v) => n + v.count, 0))
</script>

<style scoped>
.box{background:var(--ui-bg);border:1px solid var(--ui-border);border-radius:12px;padding:22px;font-size:14px;min-width:0;box-shadow:none}h3{font-size:16px;font-weight:650;margin:22px 0 12px;color:var(--ui-text-highlighted)}.numbers{display:grid;grid-template-columns:repeat(auto-fit,minmax(125px,1fr));gap:12px}.numbers div{padding:15px;background:var(--ui-bg-elevated);border:1px solid var(--ui-border);border-radius:10px}.numbers b{display:block;font-size:20px;font-variant-numeric:tabular-nums;color:var(--ui-text-highlighted);overflow-wrap:anywhere}small,p{display:block;color:var(--ui-text-muted);font-size:12px}p{margin:12px 0}.bar,.chart,.point>div,.tools{display:flex;align-items:center;gap:14px;margin:10px 0}.bar span{min-width:88px}progress{flex:1;min-width:20px;accent-color:var(--ui-primary)}.bar b{font-weight:500;font-variant-numeric:tabular-nums}.chart,.scroll{overflow-x:auto}.point{min-width:100px;text-align:center;font-variant-numeric:tabular-nums}.point>div{align-items:end;justify-content:center;height:120px;gap:4px;border-bottom:1px solid var(--ui-border)}i{width:18px;background:var(--ui-primary);border-radius:4px 4px 0 0}i+i{background:var(--ui-warning)}table{width:100%;text-align:left;white-space:nowrap}td,th{border-bottom:1px solid var(--ui-border);padding:12px 8px;font-variant-numeric:tabular-nums}.tools{flex-wrap:wrap}.tools input{max-width:290px!important;margin:0!important}.tools button,select{background:var(--ui-bg);color:var(--ui-text-highlighted);border:1px solid var(--ui-border-accented);padding:8px 12px;border-radius:8px}.tools button:hover:not(:disabled){background:var(--ui-bg-elevated)}.tools button:disabled{opacity:.4}.warn{color:var(--ui-error)}
</style>
