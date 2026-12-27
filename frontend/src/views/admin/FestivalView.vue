<template>
  <AppLayout>
    <div class="editor mx-auto max-w-6xl space-y-5">
      <PageHeader :title="t('admin.festival.title')" :description="t('admin.festival.description')">
        <template #actions>
          <UButton color="neutral" variant="outline" size="md" icon="i-kubai-rotate-cw" :disabled="!data || saving" @click="load()">
            {{ t('admin.festival.refresh') }}
          </UButton>
          <UButton
            :to="{ path: '/admin/festival/preview', query: { key: data?.config.revision ? data.config.key : undefined } }"
            target="_blank"
            color="neutral"
            variant="outline"
            size="md"
            icon="i-kubai-eye"
            :disabled="!data"
          >
            {{ t('admin.festival.previewSaved') }}
          </UButton>
          <UButton form="campaign" type="submit" color="primary" variant="solid" size="md" icon="i-kubai-save" :loading="saving" :disabled="saving || !changed">
            {{ saving ? t('admin.festival.saving') : t('admin.festival.saveConfig') }}
          </UButton>
        </template>
      </PageHeader>
      <p v-if="error" role="alert" class="error">
        {{ error }} <button type="button" @click="load()">{{ t('admin.festival.reload') }}</button>
      </p>
      <p v-if="loading">{{ t('admin.festival.loading') }}</p>
      <form v-if="cfg && data" id="campaign" class="space-y-5" @submit.prevent="save" @invalid.capture="reveal">
        <div class="library">
          <select class="catalog" :aria-label="t('admin.festival.libraryLabel')" :value="cfg.revision ? cfg.key : ''" :disabled="loading || saving" @change="selectCampaign">
            <option v-if="!cfg.revision" value="">{{ t('admin.festival.unsavedCampaign') }}</option>
            <option v-for="c in report?.campaigns" :key="c.key" :value="c.key">
              {{ c.title }} · {{ c.archived ? t('admin.festival.statusArchived') : !c.enabled ? t('admin.festival.statusDisabled') : c.paused ? t('admin.festival.statusPaused') : shanghai(c.start).slice(0, 10) }}
            </option>
          </select>
          <button type="button" @click="create('christmas')"><UIcon name="i-kubai-sparkles" class="size-[15px] shrink-0" aria-hidden="true" />{{ t('admin.festival.christmasPreset') }}</button>
          <button type="button" @click="create('new')"><UIcon name="i-kubai-plus" class="size-[15px] shrink-0" aria-hidden="true" />{{ t('admin.festival.newCampaign') }}</button>
          <button type="button" @click="create('copy')"><UIcon name="i-kubai-copy" class="size-[15px] shrink-0" aria-hidden="true" />{{ t('admin.festival.duplicate') }}</button>
          <button v-if="data.config.enabled && cfg.revision" class="danger" type="button" :disabled="saving" @click="togglePause">
            {{ data.config.paused ? t('admin.festival.resumePayouts') : t('admin.festival.emergencyPause') }}
          </button>
          <button type="button" @click="archive">
            {{ cfg.archived ? t('admin.festival.unarchive') : t('admin.festival.archive') }}
          </button>
        </div>
        <div v-if="warning && cfg.revision" class="warning" role="status">{{ warning }}</div>
        <div class="overview">
          <div
            class="banner"
            :style="bannerColor ? { background: 'linear-gradient(120deg,#0006,transparent),' + bannerColor } : undefined"
            :class="{ red: cfg.theme === 'celebration' }"
          >
            <WinterScene v-if="cfg.theme === 'christmas'" class="art" />
            <img v-else class="art" :src="parcel" alt="" />
            <div>
              <span class="badge"><span />{{ phase }}{{ changed ? t('admin.festival.unsavedSuffix') : '' }}</span>
              <h2>{{ cfg.title || t('admin.festival.untitled') }}</h2>
              <button type="button" @click="copyURL"><UIcon name="i-kubai-copy" class="size-[13px] shrink-0" aria-hidden="true" />{{ t('admin.festival.copyUrl') }}</button>
            </div>
          </div>
          <div class="box summary">
            <div v-for="(stat, i) in metrics" :key="stat.name" class="metric">
              <small>{{ stat.name }}</small>
              <strong>{{ money(stat.value) }}</strong>
              <progress :value="stat.value" :max="stat.max || 1" />
              <small>{{ i === 2 ? t('admin.festival.metricReservedHint') : t('admin.festival.metricBudget', { amount: money(stat.max) }) }}</small>
            </div>
          </div>
        </div>
        <div class="sections">
          <button v-for="(item, i) in tabs" :key="item.name" type="button" :class="{ selected: tab === i }" @click="tab = i">
            <UIcon :name="item.icon" class="size-4 shrink-0" aria-hidden="true" />{{ item.name }}
          </button>
        </div>
        <section v-show="tab === 0" class="box" data-index="0">
          <header>
            <h3>{{ t('admin.festival.basic.heading') }}</h3>
            <label class="toggle"><input v-model="cfg.enabled" :disabled="cfg.archived" type="checkbox" />{{ t('admin.festival.basic.enable') }}</label>
          </header>
          <div class="fields">
            <label>{{ t('admin.festival.basic.name') }}<input v-model.trim="cfg.title" maxlength="64" required /></label>
            <label>
              {{ t('admin.festival.basic.theme') }}
              <select v-model="cfg.theme">
                <option v-for="(_, id) in themes" :key="id" :value="id">{{ themeLabel(String(id)) }}</option>
              </select>
            </label>
            <label class="full">{{ t('admin.festival.basic.subtitle') }}<input v-model="cfg.subtitle" maxlength="160" /></label>
            <label>
              {{ t('admin.festival.basic.startsAt') }}
              <input type="datetime-local" required :value="shanghai(cfg.starts_at)" @change="dateChanged('starts_at', $event)" />
            </label>
            <label>
              {{ t('admin.festival.basic.endsAt') }}
              <input type="datetime-local" required :value="shanghai(cfg.ends_at)" @change="dateChanged('ends_at', $event)" />
            </label>
            <label>
              {{ t('admin.festival.basic.key') }}
              <input v-model.trim="cfg.key" pattern="[a-z0-9][a-z0-9\-]{0,47}" maxlength="48" :readonly="!!cfg.revision" required />
            </label>
            <label class="toggle"><input v-model="cfg.card" type="checkbox" />{{ t('admin.festival.basic.cardEntry') }}</label>
          </div>
          <p>{{ t('admin.festival.basic.hint') }}</p>
          <hr />
          <h3>{{ t('admin.festival.basic.budgetHeading') }}</h3>
          <div class="fields">
            <AmountField v-model="cfg.daily_cents" :label="t('admin.festival.basic.dailyCap')" :min="0.01" :max="100000000" />
            <AmountField v-model="cfg.total_cents" :label="t('admin.festival.basic.totalCap')" :min="0.01" :max="100000000" />
          </div>
          <p>{{ t('admin.festival.basic.budgetHint') }}</p>
        </section>

        <section v-show="tab === 1" class="box" data-index="1">
          <header>
            <h3>{{ t('admin.festival.play.checkInHeading') }}</h3>
            <label class="toggle"><input v-model="cfg.activities.check_in.enabled" type="checkbox" />{{ t('admin.festival.play.enableCheckIn') }}</label>
          </header>
          <div class="fields three">
            <AmountField v-model="cfg.activities.check_in.threshold_cents" :label="t('admin.festival.play.spendThreshold')" :min="0.01" />
            <AmountField v-model="cfg.activities.check_in.min_reward_cents" :label="t('admin.festival.play.minReward')" :min="0.01" />
            <AmountField v-model="cfg.activities.check_in.max_reward_cents" :label="t('admin.festival.play.maxReward')" :min="0.01" />
          </div>
          <p>{{ t('admin.festival.play.checkInHint') }}</p>
          <hr />
          <header>
            <h3>{{ t('admin.festival.play.wheelHeading') }}</h3>
            <label class="toggle"><input v-model="cfg.activities.wheel.enabled" type="checkbox" />{{ t('admin.festival.play.enableWheel') }}</label>
          </header>
          <div class="fields">
            <AmountField v-model="cfg.activities.wheel.threshold_cents" :label="t('admin.festival.play.wheelThreshold')" :min="0.01" />
            <AmountField v-model="cfg.activities.wheel.daily_limit" :label="t('admin.festival.play.dailyLimit')" :scale="1" :step="1" :min="1" :max="100" />
          </div>
          <div v-for="(prize, i) in cfg.activities.wheel.prizes" :key="i" class="row">
            <label>{{ t('admin.festival.play.prizeLabel', { index: i + 1 }) }}<input v-model.trim="prize.name" maxlength="40" required /></label>
            <AmountField v-model="prize.reward_cents" :label="t('admin.festival.play.rewardUsd')" />
            <AmountField v-model="prize.weight" :label="t('admin.festival.play.weight')" :scale="1" :step="1" :min="1" />
            <span>{{ weight ? ((prize.weight / weight) * 100).toFixed(2) : '0' }}%</span>
            <button
              type="button"
              :aria-label="t('admin.festival.play.deletePrize')"
              :disabled="cfg.activities.wheel.prizes.length <= 2"
              @click="cfg.activities.wheel.prizes.splice(i, 1)"
            >
              <UIcon name="i-kubai-trash" class="size-4" aria-hidden="true" />
            </button>
          </div>
          <div class="bottom">
            <UButton
              type="button"
              color="neutral"
              variant="outline"
              size="sm"
              icon="i-kubai-plus"
              :disabled="cfg.activities.wheel.prizes.length >= 12"
              @click="cfg.activities.wheel.prizes.push({ name: t('admin.festival.play.newPrizeName'), reward_cents: 10, weight: 1 })"
            >
              {{ t('admin.festival.play.addPrize') }}
            </UButton>
            <small>{{ t('admin.festival.play.expectedPayout', { amount: expected }) }}</small>
          </div>
        </section>

        <section v-show="tab === 2" class="box" data-index="2">
          <header>
            <h3>{{ t('admin.festival.invite.heading') }}</h3>
            <label class="toggle"><input v-model="cfg.invite" type="checkbox" />{{ t('admin.festival.invite.enable') }}</label>
          </header>
          <p v-if="!data.affiliate_enabled" class="warning">{{ t('admin.festival.invite.affiliateDisabled') }}</p>
          <p>{{ t('admin.festival.invite.hint') }}</p>
          <div class="fields">
            <AmountField v-model="cfg.rewards.signup.inviter" :label="t('admin.festival.invite.signupInviter')" :scale="1" />
            <AmountField v-model="cfg.rewards.signup.invitee" :label="t('admin.festival.invite.signupInvitee')" :scale="1" />
            <label>
              {{ t('admin.festival.invite.signupInviterLimit') }}
              <input v-model.number="cfg.rewards.signup_inviter_limit" type="number" min="0" max="1000000" step="1" placeholder="0" />
            </label>
            <AmountField v-model="cfg.rewards.recharge.inviter" :label="t('admin.festival.invite.rechargeInviter')" :scale="1" />
            <AmountField v-model="cfg.rewards.recharge.invitee" :label="t('admin.festival.invite.rechargeInvitee')" :scale="1" />
            <AmountField v-model="cfg.rewards.min_recharge" :label="t('admin.festival.invite.minRecharge')" :scale="1" />
            <label>
              {{ t('admin.festival.invite.rechargeFreq') }}
              <select v-model="cfg.rewards.every_recharge">
                <option :value="false">{{ t('admin.festival.invite.firstOnly') }}</option>
                <option :value="true">{{ t('admin.festival.invite.everyTopUp') }}</option>
              </select>
            </label>
          </div>
          <template v-if="cfg.ops?.social">
            <header>
              <h3>{{ t('admin.festival.invite.boostHeading') }}</h3>
              <label class="toggle"><input v-model="cfg.ops.social.boost_enabled" type="checkbox" />{{ t('admin.festival.invite.enableBoost') }}</label>
            </header>
            <p>{{ t('admin.festival.invite.boostHint') }}</p>
            <div v-if="cfg.ops.social.boost_enabled" class="fields">
              <label>{{ t('admin.festival.invite.boostStars') }}<input v-model.number="cfg.ops.social.boost_stars" type="number" min="1" max="10000" required /></label>
              <label>{{ t('admin.festival.invite.boostLimit') }}<input v-model.number="cfg.ops.social.boost_limit" type="number" min="1" max="1000" required /></label>
            </div>
            <header>
              <h3>{{ t('admin.festival.invite.cutHeading') }}</h3>
              <label class="toggle"><input v-model="cfg.ops.social.cut_enabled" type="checkbox" />{{ t('admin.festival.invite.enableCut') }}</label>
            </header>
            <p>{{ t('admin.festival.invite.cutHint') }}</p>
            <div v-if="cfg.ops.social.cut_enabled" class="fields">
              <AmountField v-model="cfg.ops.social.cut_cents" :label="t('admin.festival.invite.cutTarget')" :min="0.01" :max="cfg.daily_cents / 100" />
              <AmountField v-model="cfg.ops.social.cut_min" :label="t('admin.festival.invite.cutMin')" :min="0.01" />
              <AmountField v-model="cfg.ops.social.cut_max" :label="t('admin.festival.invite.cutMax')" :min="0.01" />
            </div>
            <template v-if="cfg.ops.social.boost_enabled || cfg.ops.social.cut_enabled">
              <div class="fields">
                <label>{{ t('admin.festival.invite.helpLimit') }}<input v-model.number="cfg.ops.social.help_limit" type="number" min="1" max="100" required /></label>
              </div>
              <p>{{ t('admin.festival.invite.socialRuleHint') }}</p>
            </template>
          </template>
        </section>

        <section v-show="tab === 3" class="box" data-index="3">
          <header>
            <h3>{{ t('admin.festival.recharge.heading') }}</h3>
            <label class="toggle"><input v-model="cfg.recharge" type="checkbox" />{{ t('admin.festival.recharge.enable') }}</label>
          </header>
          <p v-if="!data.payment_enabled" class="warning">{{ t('admin.festival.recharge.paymentDisabled') }}</p>
          <p>{{ t('admin.festival.recharge.hint') }}</p>
          <div v-for="(tier, i) in cfg.tiers" :key="i" class="row tier">
            <AmountField v-model="tier.min_amount" :label="t('admin.festival.recharge.minAmount')" :scale="1" />
            <AmountField v-model="tier.bonus_percent" :label="t('admin.festival.recharge.bonusPercent')" :scale="1" :max="1000" />
            <button type="button" :aria-label="t('admin.festival.recharge.removeTier')" @click="cfg.tiers.splice(i, 1)">
              <UIcon name="i-kubai-trash" class="size-4" aria-hidden="true" />
            </button>
          </div>
          <div class="bottom">
            <UButton
              type="button"
              color="neutral"
              variant="outline"
              size="sm"
              icon="i-kubai-plus"
              :disabled="cfg.tiers.length >= 20"
              @click="cfg.tiers.push({ min_amount: (cfg.tiers.at(-1)?.min_amount ?? 0) + 10, bonus_percent: 5 })"
            >
              {{ t('admin.festival.recharge.addTier') }}
            </UButton>
          </div>
        </section>

        <FestivalOptions v-if="cfg.ops" v-model="cfg.ops" :cfg="cfg" :tab="tab" />
        <FestivalReportView v-if="cfg.revision && report && tab >= 7" :report="report" :tab="tab" :query="query" :page="page" @search="fetchReport" />
        <p v-else-if="tab >= 7">{{ t('admin.festival.saveBeforeReport') }}</p>
        <div v-if="changed" class="savebar">
          <span>{{ t('admin.festival.unsavedBar') }}</span>
          <UButton type="button" color="neutral" variant="outline" size="sm" :disabled="saving" @click="reset">{{ t('admin.festival.discard') }}</UButton>
          <UButton type="submit" color="primary" variant="solid" size="sm" :loading="saving" :disabled="saving">{{ t('admin.festival.saveConfig') }}</UButton>
        </div>
      </form>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import FestivalOptions from '@/components/festival/FestivalOptions.vue'
import FestivalReportView from '@/components/festival/FestivalReport.vue'
import { getFestivalReport, manageFestival, money, shanghai, themes, type Festival, type FestivalConfig, type FestivalReport } from '@/api/festival'
import AppLayout from '@/components/layout/AppLayout.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import WinterScene from '@/components/festival/WinterScene.vue'
import AmountField from '@/components/festival/AmountField.vue'
import parcel from '@/assets/festival/parcel.svg'
import { useClipboard } from '@/composables/useClipboard'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t, locale } = useI18n()
const data = ref<Festival>()
const cfg = ref<FestivalConfig>()
const app = useAppStore()
const saving = ref(false)
const loading = ref(false)
const error = ref('')
const tab = ref(0)
const tabs = computed(() => [
  { name: t('admin.festival.tabs.basic'), icon: 'i-kubai-gift' },
  { name: t('admin.festival.tabs.play'), icon: 'i-kubai-sparkles' },
  { name: t('admin.festival.tabs.invite'), icon: 'i-kubai-users' },
  { name: t('admin.festival.tabs.recharge'), icon: 'i-kubai-wallet' },
  { name: t('admin.festival.tabs.shop'), icon: 'i-kubai-star' },
  { name: t('admin.festival.tabs.special'), icon: 'i-kubai-calendar-days' },
  { name: t('admin.festival.tabs.promo'), icon: 'i-kubai-megaphone' },
  { name: t('admin.festival.tabs.analytics'), icon: 'i-kubai-chart-bar-increasing' },
  { name: t('admin.festival.tabs.ledger'), icon: 'i-kubai-clipboard-list' },
])
const { copyToClipboard } = useClipboard()
const changed = computed(() => JSON.stringify(data.value?.config) !== JSON.stringify(cfg.value))
const phase = computed(() => {
  const c = cfg.value
  if (c?.archived) return t('admin.festival.statusArchived')
  if (c?.paused) return t('admin.festival.statusPaused')
  if (!c?.enabled) return t('admin.festival.statusDisabled')
  const now = Date.parse(data.value!.now)
  return now < Date.parse(c.starts_at)
    ? t('admin.festival.statusPending')
    : now >= Date.parse(c.ends_at)
      ? t('admin.festival.statusEnded')
      : t('admin.festival.statusActive')
})
const metrics = computed(() => {
  const { stats: s, config: c } = data.value!
  if (!cfg.value?.revision) {
    return [
      { name: t('admin.festival.metricToday'), value: 0, max: cfg.value?.daily_cents || 0 },
      { name: t('admin.festival.metricTotal'), value: 0, max: cfg.value?.total_cents || 0 },
      { name: t('admin.festival.metricReservedPlain'), value: 0, max: 0 },
    ]
  }
  return [
    { name: t('admin.festival.metricToday'), value: s.today, max: report.value?.today_limit || c.daily_cents },
    { name: t('admin.festival.metricTotal'), value: s.used, max: c.total_cents },
    { name: t('admin.festival.metricReserved'), value: s.reserved, max: s.used },
  ]
})
const weight = computed(() => cfg.value?.activities.wheel.prizes.reduce((a, b) => a + b.weight, 0) ?? 0)
const expected = computed(() =>
  (((cfg.value?.activities.wheel.prizes.reduce((a, b) => a + b.weight * b.reward_cents, 0) ?? 0) / (weight.value || 1)) / 100).toFixed(3)
)

function themeLabel(id: string) {
  const key = 'festival.themes.' + id
  const label = t(key)
  return label !== key ? label : themes[id]?.[0] || id
}

function dateChanged(key: 'starts_at' | 'ends_at', event: Event) {
  const value = (event.target as HTMLInputElement).value
  if (value && cfg.value && Number.isFinite(Date.parse(value + '+08:00'))) {
    cfg.value[key] = new Date(value + '+08:00').toISOString()
  }
}
function copyURL() {
  void copyToClipboard(location.origin + '/festival?key=' + cfg.value?.key, t('admin.festival.copiedUrl'))
}
function reset() {
  const next: FestivalConfig = JSON.parse(JSON.stringify(data.value!.config))
  if (next.rewards && next.rewards.signup_inviter_limit == null) {
    next.rewards.signup_inviter_limit = 0
  }
  cfg.value = next
  error.value = ''
}
const report = ref<FestivalReport>()
const page = ref(1)
const query = ref('')
const bannerColor = computed(() => cfg.value?.ops?.background || themes[cfg.value?.theme || 'christmas']?.[1])
const warning = computed(() => {
  const item = data.value
  if (!item || !item.config.ops) return ''
  const pct =
    Math.max(item.stats.used / item.config.total_cents, item.stats.today / (report.value?.today_limit || item.config.daily_cents)) *
    100
  return pct >= item.config.ops.warning ? t('admin.festival.budgetWarning', { pct: pct.toFixed(1) }) : ''
})
let request = 0
async function fetchReport(filter = '', p = 1) {
  const token = ++request
  try {
    const next = await getFestivalReport(data.value?.config.revision ? data.value.config.key : '', filter, p)
    if (token !== request) return
    report.value = next
    page.value = p
    query.value = filter
  } catch (e) {
    if (token === request) error.value = extractApiErrorMessage(e, t('admin.festival.reportFailed'))
  }
}

function create(mode: 'new' | 'copy' | 'christmas') {
  if (!data.value || !cfg.value) return
  if (changed.value && !window.confirm(t('admin.festival.confirmDiscard'))) return
  const c: FestivalConfig = JSON.parse(JSON.stringify(data.value.config))
  c.revision = ''
  c.archived = false
  c.enabled = false
  c.paused = false

  if (mode === 'copy') {
    c.key = 'festival-' + Date.now()
    c.title = c.title.slice(0, 50) + t('admin.festival.copySuffix')
  } else if (mode === 'christmas') {
    const isZh = locale.value.startsWith('zh')
    c.key = 'christmas-2026-' + String(Date.now()).slice(-4)
    c.theme = 'christmas'
    c.title = isZh ? '圣诞狂欢节 2026' : 'Christmas Holiday Gala 2026'
    c.subtitle = isZh
      ? '拆圣诞礼盒、转幸运转盘、好友助力砍价，共享最高 25% 圣诞充值赠金'
      : 'Unbox daily gifts, spin the holiday wheel, invite friends & unlock up to +25% top-up bonuses'
    c.starts_at = '2026-12-20T00:00:00Z'
    c.ends_at = '2027-01-02T00:00:00Z'
    c.daily_cents = 50000
    c.total_cents = 300000
    c.invite = true
    c.rewards = { signup: { inviter: 1, invitee: 1 }, signup_inviter_limit: 20, recharge: { inviter: 1, invitee: 1 }, min_recharge: 10, every_recharge: false }
    c.recharge = true
    c.tiers = [
      { min_amount: 10, bonus_percent: 5 },
      { min_amount: 30, bonus_percent: 10 },
      { min_amount: 50, bonus_percent: 15 },
      { min_amount: 100, bonus_percent: 20 },
      { min_amount: 300, bonus_percent: 25 },
    ]
    c.card = true
    c.activities = {
      check_in: { enabled: true, threshold_cents: 200, min_reward_cents: 5, max_reward_cents: 20 },
      wheel: {
        enabled: true,
        threshold_cents: 500,
        daily_limit: 3,
        prizes: isZh
          ? [
              { name: '圣诞糖果', reward_cents: 10, weight: 7000 },
              { name: '平安铃铛', reward_cents: 20, weight: 2000 },
              { name: '惊喜袜子', reward_cents: 100, weight: 900 },
              { name: '圣诞礼盒', reward_cents: 500, weight: 90 },
              { name: '圣诞大奖', reward_cents: 2500, weight: 10 },
            ]
          : [
              { name: 'Candy Cane', reward_cents: 10, weight: 7000 },
              { name: 'Holiday Bell', reward_cents: 20, weight: 2000 },
              { name: 'Surprise Stocking', reward_cents: 100, weight: 900 },
              { name: 'Christmas Gift Box', reward_cents: 500, weight: 90 },
              { name: 'Grand Holiday Prize', reward_cents: 2500, weight: 10 },
            ],
      },
    }
    if (c.ops) {
      c.ops.snow = true
      c.ops.banner = true
      c.ops.popup = true
      c.ops.background = ''
      c.ops.banner_text = ''
      c.ops.popup_text = ''
      c.ops.badge = isZh ? '圣诞星收藏家' : 'Christmas Star Collector'
      c.ops.packet_start = '2026-12-24T20:00:00Z'
      c.ops.days = [{ date: '2026-12-25', stars: 5, prize: 4, boost: 2, budget: 50000 }]
      c.ops.ranking = [1000, 500, 300]
      if (c.ops.social) {
        c.ops.social.boost_enabled = true
        c.ops.social.cut_enabled = false
      }
      if (c.ops.reminders) {
        c.ops.reminders.home = true
        c.ops.reminders.floating = true
        c.ops.reminders.warmup_invite = true
        c.ops.reminders.floating_text = ''
        c.ops.reminders.invite_text = ''
        for (const stage of [c.ops.reminders.warmup, c.ops.reminders.started, c.ops.reminders.ending]) stage.text = ''
      }
    }
  } else {
    c.key = 'festival-' + Date.now()
    c.title = t('admin.festival.defaultNewTitle')
    c.theme = 'newyear'
    c.subtitle = t('admin.festival.defaultNewSubtitle')
    c.starts_at = new Date(Math.max(Date.now(), Date.parse(c.ends_at))).toISOString()
    c.ends_at = new Date(Date.parse(c.starts_at) + 7 * 86400000).toISOString()
    if (c.ops) {
      c.ops.days = []
      c.ops.packet_start = ''
      c.ops.background = ''
      c.ops.badge = t('admin.festival.defaultNewBadge')
      c.ops.banner_text = ''
      c.ops.popup_text = ''
      if (c.ops.reminders) {
        const r = c.ops.reminders
        r.floating_text = ''
        r.invite_text = ''
        for (const stage of [r.warmup, r.started, r.ending]) stage.text = ''
      }
      c.ops.snow = false
    }
    c.activities.wheel.prizes.forEach((p, i) => {
      p.name = t('admin.festival.defaultNewPrize', { index: i + 1 })
    })
  }
  cfg.value = c
  tab.value = 0
}

function archive() {
  if (!cfg.value) return
  cfg.value.archived = !cfg.value.archived
  cfg.value.enabled = false
  cfg.value.paused = false
}
async function togglePause() {
  if (!data.value) return
  const action = data.value.config.paused ? t('admin.festival.resumeVerb') : t('admin.festival.pauseVerb')
  if (!window.confirm(t('admin.festival.confirmTogglePause', { action }))) return
  reset()
  cfg.value!.paused = !data.value.config.paused
  await save()
}
async function selectCampaign(e: Event) {
  const select = e.target as HTMLSelectElement
  await load(select.value)
  select.value = cfg.value?.revision ? cfg.value.key : ''
}
async function load(key = data.value?.config.revision ? data.value.config.key : '') {
  if (changed.value && !window.confirm(t('admin.festival.confirmRefresh'))) return
  loading.value = true
  try {
    data.value = await manageFestival(undefined, key)
    reset()
    report.value = undefined
    await fetchReport()
  } catch (e) {
    error.value = extractApiErrorMessage(e, t('admin.festival.loadFailed'))
  } finally {
    loading.value = false
  }
}
async function save() {
  if (!cfg.value || saving.value || !changed.value) return
  if (cfg.value.rewards) {
    cfg.value.rewards.signup_inviter_limit = Math.max(
      0,
      Math.min(1000000, Math.floor(Number(cfg.value.rewards.signup_inviter_limit) || 0)),
    )
  }
  saving.value = true
  try {
    data.value = await manageFestival(cfg.value)
    reset()
    await fetchReport()
    app.showSuccess(t('admin.festival.savedSuccess'))
  } catch (e) {
    error.value = extractApiErrorMessage(e, t('admin.festival.saveFailed'))
    app.showError(error.value)
  } finally {
    saving.value = false
  }
}
function reveal(event: Event) {
  const section = (event.target as HTMLInputElement).closest('section')
  if (section) tab.value = Number(section.dataset.index)
}
onMounted(() => load())
</script>

<style scoped>
.library,.library button{display:flex;gap:8px;align-items:center;flex-wrap:wrap}
.library button,.library select{padding:8px 12px;border:1px solid var(--ui-border-accented);border-radius:8px;background:var(--ui-bg);color:var(--ui-text-highlighted);font-size:13px;transition:background-color .15s,border-color .15s}
.library button:hover{background:var(--ui-bg-elevated)}
.editor .library select.catalog{flex:1;min-width:180px;margin:0}
.library .danger{color:var(--ui-error);border-color:color-mix(in oklab,var(--ui-error) 35%,transparent);background:color-mix(in oklab,var(--ui-error) 10%,transparent)}
.library .danger:hover{background:color-mix(in oklab,var(--ui-error) 16%,transparent)}
.sections{flex-wrap:wrap}
.editor {--line:var(--ui-border);color:var(--ui-text-highlighted)}
.box,.banner,.sections,.savebar {border:1px solid var(--line);border-radius:12px;background:var(--ui-bg);padding:24px;box-shadow:none}
.overview {display:grid;grid-template-columns:1fr 1.65fr;gap:16px}
.banner {position:relative;overflow:hidden;background:linear-gradient(130deg,#06382e,#09644d);color:#fff7de;min-height:165px;display:flex;align-items:center}
.red {background:linear-gradient(130deg,#482035,#982529)}
.art {position:absolute;width:65%;right:-8%;bottom:-8%;max-height:108%;mask-image:linear-gradient(to right,transparent,black 24%)}
.banner div {position:relative;max-width:70%}
.badge,.banner button,header,.sections,.sections button,.toggle,.bottom,.savebar {display:flex;align-items:center;gap:8px}
.badge,.banner button {font-size:12px}
.badge span{width:7px;height:7px;border-radius:100%;background:#f3d080}
.banner h2 {font-size:26px;font-weight:800;margin:9px 0 14px;line-height:1.3;overflow-wrap:anywhere}
.banner button {border-bottom:1px solid #fff5ce66;padding-bottom:3px}
.summary {display:grid;grid-template-columns:repeat(3,1fr);align-items:center;gap:24px}
.metric {min-width:0;display:grid;gap:6px}
.metric strong {font-size:clamp(17px,2vw,25px);letter-spacing:-.7px;font-variant-numeric:tabular-nums;overflow-wrap:anywhere}
small,p {font-size:13px;color:var(--ui-text-muted);line-height:1.65}
progress {width:100%;height:6px;appearance:none;border-radius:8px;overflow:hidden;accent-color:var(--ui-primary)}
progress::-webkit-progress-bar {background:var(--ui-bg-elevated)}
progress::-webkit-progress-value {background:var(--ui-primary)}
.sections {padding:4px;gap:4px;border-radius:12px;overflow-x:auto}
.sections button {justify-content:center;font-size:13.5px;padding:8px 14px;flex:auto;border-radius:8px;white-space:nowrap;color:var(--ui-text-muted);font-weight:550;transition:background-color .15s,color .15s}
.sections button:hover:not(.selected) {background:var(--ui-bg-elevated);color:var(--ui-text-highlighted)}
.sections .selected {background:var(--ui-primary);color:var(--ui-text-inverted)}
h3 {font-size:16px;font-weight:650;color:var(--ui-text-highlighted)}
header,.bottom {justify-content:space-between;flex-wrap:wrap}
.bottom {margin-top:20px}
.fields,.row {display:grid;grid-template-columns:1fr 1fr;gap:16px 22px;align-items:end;margin:18px 0}
.three {grid-template-columns:repeat(3,1fr)}
.row {grid-template-columns:1.4fr 1fr 1fr 76px 32px;padding-top:14px;border-top:1px solid var(--line)}
.row.tier {grid-template-columns:1fr 1fr 36px}
.row span,.row button {display:flex;align-items:center;min-height:40px;font-size:13px;font-variant-numeric:tabular-nums}
.row button {justify-content:center;color:var(--ui-error)}
.row button:disabled {opacity:.35;cursor:not-allowed}
.full {grid-column:1/-1}
.editor :deep(label) {font-size:13px;min-width:0;font-weight:500;color:var(--ui-text)}
.editor :deep(input:not([type="checkbox"])),select {font-size:14px;font-weight:400;display:block;width:100%;max-width:100%;min-width:0;height:40px;border:1px solid var(--ui-border-accented);border-radius:8px;padding:0 11px;margin-top:6px;background:var(--ui-bg);color:var(--ui-text-highlighted)}
input:read-only:not([type="checkbox"]) {opacity:.6}
.toggle {cursor:pointer;min-height:40px}
.toggle input {width:17px;height:17px;accent-color:var(--ui-primary)}
hr {margin:22px 0;border-color:var(--line)}
header + p {margin-top:10px}
.warning,.error {padding:12px 16px;border-radius:10px;font-size:13px}
.warning {background:color-mix(in oklab,var(--ui-warning) 12%,transparent);border:1px solid color-mix(in oklab,var(--ui-warning) 30%,transparent);color:var(--ui-warning)}
.error {background:color-mix(in oklab,var(--ui-error) 12%,transparent);border:1px solid color-mix(in oklab,var(--ui-error) 30%,transparent);color:var(--ui-error)}
.savebar {position:sticky;bottom:12px;justify-content:flex-end;padding:12px 16px;background:var(--ui-bg);box-shadow:none;z-index:3}
.savebar span {margin-right:auto;font-size:13px;color:var(--ui-text-muted)}
@media(max-width:980px) {
 .overview {grid-template-columns:1fr}.banner {min-height:144px}.art {right:-1%;width:auto;height:108%}
 .row {column-gap:10px}.summary {gap:12px}
}
@media(max-width:660px) {
 .fields,.row {grid-template-columns:1fr 1fr;gap:12px}
 .fields label:not(.toggle) {grid-column:1/-1}
 .tier.row {grid-template-columns:1fr 1fr 22px}
 .box {padding:16px}.sections button {font-size:13px;padding:8px}
 .metric small {font-size:11px}.metric strong {font-size:16px}
 .row:not(.tier) label:first-child {grid-column:1/-1}
 .row button {justify-self:end}
 .art {right:-12%}.savebar span {display:none}
}
</style>
