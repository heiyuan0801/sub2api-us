<template>
  <section v-show="tab === 4" class="box" data-index="4">
    <h3>{{ t('admin.festival.options.tasksHeading') }}</h3>
    <div class="grid-set">
      <label v-for="field in fields" :key="field.key">
        {{ t(field.labelKey) }}
        <input v-model.number="o[field.key]" type="number" min="0" max="10000" required />
      </label>
      <label>
        {{ t('admin.festival.options.badge') }}
        <input v-model="o.badge" maxlength="28" :placeholder="t('admin.festival.options.badgePlaceholder')" />
      </label>
    </div>
    <p>{{ t('admin.festival.options.tasksHint') }}</p>
    <header>
      <h3>{{ t('admin.festival.options.shopHeading') }}</h3>
      <button type="button" @click="addItem"><UIcon name="i-kubai-plus" class="size-[15px] shrink-0" aria-hidden="true" />{{ t('admin.festival.options.addItem') }}</button>
    </header>
    <article v-for="(p, i) in o.shop" :key="p.id">
      <div class="grid-set">
        <label>{{ t('admin.festival.options.itemName') }}<input v-model="p.name" maxlength="36" required /></label>
        <label>
          {{ t('admin.festival.options.itemKind') }}
          <select v-model="p.kind">
            <option v-for="(_, id) in itemNames" :key="id" :value="id">{{ itemLabel(id) }}</option>
          </select>
        </label>
        <label>{{ t('admin.festival.options.itemStars') }}<input v-model.number="p.stars" type="number" min="1" required /></label>
        <label>{{ t('admin.festival.options.itemStock') }}<input v-model.number="p.stock" type="number" min="0" required /></label>
        <label>{{ t('admin.festival.options.itemLimit') }}<input v-model.number="p.limit" type="number" min="1" required /></label>
        <AmountField
          v-if="p.kind !== 'draw'"
          v-model="p.cents"
          :label="p.kind === 'balance' ? t('admin.festival.options.itemGrantUsd') : t('admin.festival.options.itemCapUsd')"
          :min="0.01"
        />
        <template v-if="!['balance', 'draw'].includes(p.kind)">
          <label>{{ t('admin.festival.options.itemHours') }}<input v-model.number="p.hours" type="number" min="1" max="8760" required /></label>
          <label>{{ t('admin.festival.options.itemGroupId') }}<input v-model.number="p.group_id" type="number" min="0" required /></label>
          <label v-if="p.kind === 'group'">{{ t('admin.festival.options.itemPercent') }}<input v-model.number="p.percent" type="number" min="1" max="100" required /></label>
        </template>
        <button type="button" @click="o.shop.splice(i, 1)">{{ t('admin.festival.options.removeItem') }}</button>
      </div>
    </article>
    <p>{{ t('admin.festival.options.shopHint') }}</p>
  </section>

  <section v-show="tab === 5" class="box" data-index="5">
    <header>
      <h3>{{ t('admin.festival.options.daysHeading') }}</h3>
      <button type="button" @click="addDay">{{ t('admin.festival.options.addDay') }}</button>
    </header>
    <p>{{ t('admin.festival.options.daysHint') }}</p>
    <article v-for="(d, i) in o.days" :key="i" class="grid-set">
      <label>{{ t('admin.festival.options.date') }}<input v-model="d.date" type="date" required /></label>
      <AmountField v-model="d.budget" :label="t('admin.festival.options.dayBudget')" />
      <label>{{ t('admin.festival.options.dayStars') }}<input v-model.number="d.stars" type="number" min="0" required /></label>
      <label>
        {{ t('admin.festival.options.boostPrize') }}
        <select v-model.number="d.prize" required>
          <option v-for="(p, j) in cfg.activities.wheel.prizes" :key="j" :value="j">{{ p.name }}</option>
        </select>
      </label>
      <label>{{ t('admin.festival.options.weightBoost') }}<input v-model.number="d.boost" type="number" min="1" max="100" required /></label>
      <button type="button" @click="o.days.splice(i, 1)">{{ t('admin.festival.options.removeDay') }}</button>
    </article>
    <header>
      <h3>{{ t('admin.festival.options.packetHeading') }}</h3>
      <button type="button" @click="o.packet_start = o.packet_start ? '' : cfg.starts_at">
        {{ o.packet_start ? t('admin.festival.options.disablePacket') : t('admin.festival.options.enablePacket') }}
      </button>
    </header>
    <div v-if="o.packet_start" class="grid-set">
      <label>
        {{ t('admin.festival.options.packetStart') }}
        <input :value="shanghai(o.packet_start)" type="datetime-local" required @change="timeChange" />
      </label>
      <label>{{ t('admin.festival.options.packetMinutes') }}<input v-model.number="o.packet_minutes" type="number" min="1" max="1440" required /></label>
      <label>{{ t('admin.festival.options.packetStock') }}<input v-model.number="o.packet_stock" type="number" min="1" required /></label>
      <AmountField v-model="o.packet_min" :label="t('admin.festival.options.packetMin')" :min="0.01" />
      <AmountField v-model="o.packet_max" :label="t('admin.festival.options.packetMax')" :min="0.01" />
    </div>
    <header>
      <h3>{{ t('admin.festival.options.rankingHeading') }}</h3>
      <button type="button" @click="o.ranking.push(100)">{{ t('admin.festival.options.addRank') }}</button>
    </header>
    <p>{{ t('admin.festival.options.rankingHint') }}</p>
    <div class="grid-set">
      <div v-for="(_, i) in o.ranking" :key="i">
        <AmountField v-model="o.ranking[i]" :label="t('admin.festival.options.rankLabel', { rank: i + 1 })" :min="0.01" />
        <button type="button" @click="o.ranking.splice(i, 1)">{{ t('admin.festival.options.remove') }}</button>
      </div>
    </div>
  </section>

  <section v-show="tab === 6" class="box" data-index="6">
    <h3>{{ t('admin.festival.options.promoHeading') }}</h3>
    <div class="grid-set">
      <label><input v-model="o.banner" type="checkbox" /> {{ t('admin.festival.options.bannerToggle') }}</label>
      <label><input v-model="o.popup" type="checkbox" /> {{ t('admin.festival.options.popupToggle') }}</label>
      <label><input v-model="o.snow" type="checkbox" /> {{ t('admin.festival.options.snowToggle') }}</label>
      <label>{{ t('admin.festival.options.bannerText') }}<input v-model="o.banner_text" maxlength="70" :placeholder="t('admin.festival.options.bannerPlaceholder')" /></label>
      <label>{{ t('admin.festival.options.popupText') }}<input v-model="o.popup_text" maxlength="240" :placeholder="t('admin.festival.options.popupPlaceholder')" /></label>
      <label>{{ t('admin.festival.options.bgColor') }}<input v-model="o.background" pattern="#[0-9a-fA-F]{6}" :placeholder="t('admin.festival.options.bgPlaceholder')" /></label>
    </div>
    <FestivalReminders v-if="o.reminders" v-model="o.reminders" :cfg="cfg" />
    <h3>{{ t('admin.festival.options.riskHeading') }}</h3>
    <div class="grid-set">
      <label>{{ t('admin.festival.options.warningPct') }}<input v-model.number="o.warning" type="number" min="1" max="100" required /></label>
      <label>{{ t('admin.festival.options.ipLimit') }}<input v-model.number="o.ip_limit" type="number" min="0" required /></label>
      <label>{{ t('admin.festival.options.deviceLimit') }}<input v-model.number="o.device_limit" type="number" min="0" required /></label>
    </div>
    <p>{{ t('admin.festival.options.riskHint') }}</p>
  </section>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { itemNames, shanghai, type FestivalConfig, type FestivalOptions } from '@/api/festival'
import AmountField from './AmountField.vue'
import FestivalReminders from './FestivalReminders.vue'

const { t } = useI18n()
const props = defineProps<{ tab: number; cfg: FestivalConfig }>()
const o = defineModel<FestivalOptions>({ required: true })
const fields = [
  { key: 'login', labelKey: 'admin.festival.options.login' },
  { key: 'api_call', labelKey: 'admin.festival.options.apiCall' },
  { key: 'assist', labelKey: 'admin.festival.options.assist' },
  { key: 'streak', labelKey: 'admin.festival.options.streak' },
  { key: 'calendar', labelKey: 'admin.festival.options.calendar' },
] as const

function itemLabel(id: keyof typeof itemNames) {
  const key = 'festival.items.' + id
  const label = t(key)
  return label !== key ? label : itemNames[id]
}
function addItem() {
  o.value.shop.push({
    id: crypto.randomUUID(),
    name: t('admin.festival.options.newItemName'),
    kind: 'balance',
    stars: 10,
    cents: 100,
    hours: 24,
    percent: 20,
    stock: 100,
    limit: 1,
    group_id: 0,
  })
}
function addDay() {
  o.value.days.push({
    date: shanghai(props.cfg.starts_at).slice(0, 10),
    budget: 0,
    stars: o.value.calendar,
    prize: 0,
    boost: 1,
  })
}
function timeChange(e: Event) {
  const value = (e.target as HTMLInputElement).value
  if (value) o.value.packet_start = new Date(value + '+08:00').toISOString()
}
</script>

<style scoped>
.box{border:1px solid var(--ui-border);border-radius:12px;background:var(--ui-bg);padding:24px;box-shadow:none}.grid-set{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(200px,100%),1fr));gap:12px 18px;align-items:end;margin:16px 0}h3{font-size:16px;font-weight:650;color:var(--ui-text-highlighted)}p{font-size:13px;color:var(--ui-text-muted);margin-bottom:18px}header,button{display:flex;gap:6px;align-items:center}header{justify-content:space-between;margin:20px 0 12px}button{font-size:13px;color:var(--ui-text-muted);font-weight:550;padding:8px 6px;justify-content:center;border-radius:6px}button:hover{color:var(--ui-text-highlighted);background:var(--ui-bg-elevated)}article{border-top:1px solid var(--ui-border);padding-top:12px}select{display:block;background:var(--ui-bg);color:var(--ui-text-highlighted);border:1px solid var(--ui-border-accented);border-radius:8px;height:40px;margin-top:6px;width:100%;padding-inline:10px}
</style>
