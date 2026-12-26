<template>
  <section id="stars" class="hub">
    <div class="gold">
      <span class="seal"><UIcon name="i-kubai-star" class="size-6 shrink-0" aria-hidden="true" /></span>
      <div>
        <small>{{ t('festival.hub.myUnit', { unit }) }}</small>
        <b>{{ progress?.stars ?? '—' }}</b>
      </div>
      <div class="spacer">
        <strong>
          {{
            o.badge && progress?.badges.includes(o.badge)
              ? t('festival.hub.badgeLit', { badge: o.badge })
              : t('festival.hub.collectPrompt')
          }}
        </strong>
        <p>{{ t('festival.hub.resetNote') }}</p>
      </div>
      <button v-if="signed" type="button" @click="tab = 3">
        {{ t('festival.hub.ledgerBtn') }} <UIcon name="i-kubai-chevron-right" class="size-3.5 shrink-0" aria-hidden="true" />
      </button>
      <RouterLink v-else :to="login">{{ t('festival.hub.signInBtn') }}</RouterLink>
    </div>

    <div v-if="o.packet_start" class="packet">
      <UIcon name="i-kubai-gift" class="size-6 shrink-0" aria-hidden="true" />
      <div>
        <b>{{ t('festival.hub.packetTitle') }}</b>
        <p>
          {{
            t('festival.hub.packetMeta', {
              start: stamp(o.packet_start),
              minutes: o.packet_minutes,
              min: money(o.packet_min),
              max: money(o.packet_max),
            })
          }}
        </p>
      </div>
      <button type="button" :disabled="locked || !packetLive || !packets || done('packet')" @click="take('packet')">
        {{
          done('packet')
            ? t('festival.hub.packetClaimed')
            : now < packetStart
              ? t('festival.hub.packetUpcoming')
              : !packetLive
                ? t('festival.hub.packetEnded')
                : !packets
                  ? t('festival.hub.packetSoldOut')
                  : t('festival.hub.packetGrab', { left: packets })
        }}
      </button>
      <div v-if="packetLive && packets" aria-hidden="true">
        <i v-for="n in 12" :key="n" :style="{ left: n * 8 + '%', animationDelay: -(n % 5) * 0.7 + 's' }" />
      </div>
    </div>

    <div class="paper">
      <nav>
        <button
          v-for="(name, i) in tabNames"
          :key="i"
          type="button"
          :class="{ on: i === tab }"
          @click="tab = i"
        >
          {{ name }}
        </button>
      </nav>
      <p v-if="feedback" class="feedback" role="status">{{ feedback }}</p>

      <template v-if="tab === 0">
        <h3>
          <UIcon name="i-lucide-calendar-days" class="size-[18px] shrink-0" aria-hidden="true" /> {{ t('festival.hub.calendarTitle') }}
          <small>{{ t('festival.hub.calendarSub') }}</small>
        </h3>
        <div class="days">
          <button
            v-for="d in calendar"
            :key="d.date"
            type="button"
            :disabled="locked || d.date !== today || d.claimed || !d.stars"
            :class="{ today: d.date === today, claimed: d.claimed }"
            :aria-current="d.date === today ? 'date' : undefined"
            @click="take('calendar')"
          >
            <small>{{ d.date.slice(5).replace('-', '/') }}</small>
            <UIcon name="i-kubai-gift" class="size-[19px] shrink-0" aria-hidden="true" />
            <b>{{ d.claimed ? t('festival.hub.dayClaimed') : d.date < today ? t('festival.hub.dayMissed') : '+' + d.stars + ' ★' }}</b>
          </button>
        </div>
        <div class="tasks">
          <div v-for="task in tasks" :key="task.id" class="task">
            <UIcon :name="task.icon" class="size-[19px] shrink-0" aria-hidden="true" />
            <div>
              <b>{{ task.name }}</b>
              <p>
                +{{ task.n }} {{ unit }}<span v-if="task.id === 'api_call'">{{ t('festival.hub.taskApiCallHint') }}</span>
              </p>
            </div>
            <button type="button" :disabled="locked || done(task.id) || !task.ready" @click="take(task.id)">
              {{ done(task.id) ? t('festival.hub.taskClaimed') : task.ready ? t('festival.hub.taskClaim') : t('festival.hub.taskPending') }}
            </button>
          </div>
        </div>
      </template>

      <template v-if="tab === 1">
        <div class="store">
          <article v-for="p in shop" :key="p.id">
            <UIcon :name="icons[p.kind]" class="size-6 shrink-0" aria-hidden="true" />
            <h3>{{ p.name }}</h3>
            <p>{{ description(p) }}</p>
            <small>{{ t('festival.hub.shopStock', { left: p.left, mine: p.mine, limit: p.limit }) }}</small>
            <button
              type="button"
              :disabled="
                locked ||
                !p.left ||
                p.mine >= p.limit ||
                (progress?.stars || 0) < p.stars ||
                (p.kind === 'draw' && !cfg.activities.wheel.enabled)
              "
              @click="take('shop', p.id)"
            >
              {{
                p.stars
              }}
              ★ ·
              {{
                !p.left
                  ? t('festival.hub.shopSoldOut')
                  : p.mine >= p.limit
                    ? t('festival.hub.shopLimitReached')
                    : t('festival.hub.shopRedeem')
              }}
            </button>
          </article>
        </div>
        <p v-if="!shop.length">{{ t('festival.hub.shopEmpty') }}</p>
        <p class="note">{{ t('festival.hub.shopNote') }}</p>
      </template>

      <template v-if="tab === 2">
        <div class="social">
          <div>
            <h3><UIcon name="i-kubai-users" class="size-[18px] shrink-0" aria-hidden="true" /> {{ t('festival.hub.validSignups', { count: progress?.tasks.assisted || 0 }) }}</h3>
            <p>{{ t('festival.hub.validSignupsDesc') }}</p>
            <button v-if="invite" type="button" :disabled="!canInvite" @click="$emit('invite')">
              {{ t('festival.hub.copyInviteBtn') }}
            </button>
            <button v-if="invite && o.assist" type="button" :disabled="locked || !progress?.tasks.friends" @click="take('friends')">
              {{ t('festival.hub.claimAssistBtn', { stars: (progress?.tasks.friends || 0) * o.assist }) }}
            </button>
          </div>
          <div>
            <h3><UIcon name="i-kubai-trophy" class="size-[18px] shrink-0" aria-hidden="true" /> {{ t('festival.hub.leaderboardTitle') }}</h3>
            <p v-if="o.ranking.length">
              {{ t('festival.hub.leaderboardPrizes', { prizes: o.ranking.map(money).join(' / ') }) }}
            </p>
            <p v-if="!progress?.board.length">
              {{ signed ? t('festival.hub.leaderboardEmptySigned') : t('festival.hub.leaderboardEmptyGuest') }}
            </p>
            <div v-for="u in progress?.board" :key="u.pos" class="line">
              <b>#{{ u.pos }} · {{ u.me ? t('festival.hub.meLabel') : u.name }}</b>
              <span>{{ t('festival.hub.peopleCount', { count: u.score }) }}</span>
            </div>
          </div>
        </div>
      </template>

      <template v-if="tab === 3">
        <h3>{{ t('festival.hub.myCoupons') }}</h3>
        <p v-if="!progress?.coupons.length">{{ t('festival.hub.noCoupons') }}</p>
        <div v-for="(c, i) in progress?.coupons" :key="i" class="line">
          <b>{{ itemKindLabel(c.type) }} {{ c.group ? '#' + c.group : '' }} · {{ money(c.cents) }}</b>
          <span>
            {{
              c.used
                ? t('festival.hub.couponUsed')
                : now >= Date.parse(c.expires)
                  ? t('festival.hub.couponExpired')
                  : t('festival.hub.couponExpiresAt', { time: stamp(c.expires) })
            }}
          </span>
        </div>
        <h3>{{ t('festival.hub.recentStars') }}</h3>
        <p v-if="!progress?.history.length">{{ t('festival.hub.noHistory') }}</p>
        <div v-for="(h, i) in progress?.history" :key="i" class="line">
          <span>{{ stamp(h.time) }} · {{ h.name || historyKindLabel(h.kind) }}</span>
          <b>{{ h.stars > 0 ? '+' : '' }}{{ h.stars }} ★</b>
        </div>
      </template>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  festivalAction,
  formatFestivalTime,
  itemNames,
  money,
  shanghai,
  type FestivalConfig,
  type FestivalItem,
  type FestivalOptions,
  type FestivalProgress,
} from '@/api/festival'
import { festivalErrorMessage } from './promotion'

const props = defineProps<{
  cfg: FestivalConfig
  o: FestivalOptions
  progress?: FestivalProgress
  now: number
  disabled: boolean
  signed: boolean
  invite: boolean
  canInvite: boolean
  login: string
}>()
const emit = defineEmits<{ refresh: []; invite: [] }>()
const { t, te, locale } = useI18n()
const tab = ref(location.hash === '#stars' ? 1 : 0)
defineExpose({
  openShop() {
    tab.value = 1
  },
})
const busy = ref(false)
const feedback = ref('')
const locked = computed(() => props.disabled || !props.progress || busy.value)
const unit = computed(() => (props.cfg.theme === 'christmas' ? t('festival.hub.christmasStar') : t('festival.hub.holidayStar')))
const today = computed(() => shanghai(new Date(props.now).toISOString()).slice(0, 10))
const stamp = (iso: string) => formatFestivalTime(iso, locale.value, true)
const packetStart = computed(() => Date.parse(props.o.packet_start))
const packetLive = computed(() => props.now >= packetStart.value && props.now < packetStart.value + 60000 * props.o.packet_minutes)
const packets = computed(() => Math.max(0, props.o.packet_stock - (props.progress?.packets || 0)))
const done = (kind: string) => props.progress?.done.includes(kind)
const icons = {
  image: 'i-kubai-image',
  video: 'i-lucide-video',
  balance: 'i-kubai-wallet',
  draw: 'i-kubai-sparkles',
  group: 'i-kubai-ticket',
} as const

const tabNames = computed(() => [
  t('festival.hub.tabTasks'),
  t('festival.hub.tabShop'),
  t('festival.hub.tabBoard'),
  t('festival.hub.tabLedger'),
])

function itemKindLabel(kind: FestivalItem['kind']) {
  const key = 'festival.items.' + kind
  const label = t(key)
  return label !== key ? label : itemNames[kind]
}

function historyKindLabel(kind: string) {
  const map: Record<string, string> = {
    login: 'festival.hub.taskLogin',
    api_call: 'festival.hub.taskApiCall',
    image: 'festival.hub.taskImageLegacy',
    video: 'festival.hub.taskVideoLegacy',
    streak: 'festival.hub.taskStreak',
    calendar: 'festival.hub.taskCalendar',
    friends: 'festival.hub.taskFriends',
    boost_received: 'festival.hub.taskBoostReceived',
  }
  return map[kind] ? t(map[kind]) : kind
}

const tasks = computed(() =>
  [
    { id: 'login', icon: 'i-kubai-star', n: props.o.login, ready: true },
    { id: 'api_call', icon: 'i-kubai-code', n: props.o.api_call, ready: props.progress?.tasks.api_call },
    { id: 'streak', icon: 'i-kubai-flame', n: props.o.streak, ready: props.progress?.tasks.streak },
  ]
    .filter((item) => item.n > 0)
    .map((item) => ({ ...item, name: historyKindLabel(item.id) }))
)

const calendar = computed(() => {
  const days = []
  const dayMs = 86400000
  const from = Math.floor((Date.parse(props.cfg.starts_at) + 28800000) / dayMs)
  const to = Math.ceil((Date.parse(props.cfg.ends_at) + 28800000) / dayMs)
  const index = Math.floor((props.now + 28800000) / dayMs)
  const first = Math.max(from, Math.min(index - 3, to - 9))
  for (let n = first; n < Math.min(first + 9, to); n++) {
    const date = new Date(n * dayMs).toISOString().slice(0, 10)
    days.push({
      date,
      claimed: props.progress?.days.includes(date),
      stars: props.o.days.find((d) => d.date === date)?.stars ?? props.o.calendar,
    })
  }
  return days
})

const shop = computed(() =>
  props.o.shop.map((p) => {
    const s = props.progress?.items.find((x) => x.id === p.id)
    return { ...p, left: Math.max(0, p.stock - (s?.sold || 0)), mine: s?.mine || 0 }
  })
)

function description(p: FestivalItem) {
  if (p.kind === 'draw') return t('festival.hub.descDraw')
  if (p.kind === 'balance') return t('festival.hub.descBalance', { amount: money(p.cents) })
  return (
    (p.group_id ? t('festival.hub.descGroupPrefix', { id: p.group_id }) : '') +
    (p.kind === 'group' ? t('festival.hub.descRebatePrefix', { percent: p.percent }) : '') +
    t('festival.hub.descCapAndHours', { amount: money(p.cents), hours: p.hours })
  )
}

const requests: Record<string, string> = {}
async function take(kind: string, item = '') {
  if (locked.value) return
  busy.value = true
  feedback.value = ''
  try {
    const key = props.cfg.key + ':' + item
    const result = await festivalAction(props.cfg, kind, item, item ? (requests[key] ??= crypto.randomUUID()) : '')
    delete requests[key]
    feedback.value =
      (result.message ? t('festival.hub.redeemSuccess', { item: result.message }) : t('festival.hub.claimSuccess')) +
      (result.stars > 0 ? ' · +' + result.stars + ' ★' : '') +
      (result.cents ? t('festival.hub.creditedSuffix', { amount: money(result.cents) }) : '')
  } catch (e) {
    feedback.value = festivalErrorMessage(e, t, te, t('festival.hub.actionFailed'))
  } finally {
    emit('refresh')
    busy.value = false
  }
}
</script>

<style scoped>
.hub{margin-top:24px;scroll-margin-top:86px}
.gold,.paper,.packet{border-radius:22px;border:1px solid #e7decb;padding:22px 26px;background:#ffffff;box-shadow:0 12px 30px #06281f0a}
.gold,.task,.line,.packet,.gold button,.gold a,h3{display:flex;align-items:center;gap:14px}
.gold{background:linear-gradient(115deg,#fff8db,#f8e4b0 60%,#f5d78e);color:#653b10;border-color:#e6c478}
.seal{display:grid;place-items:center;background:#fffbf0;color:#d6891f;border:1px solid #e7be6a;border-radius:50%;width:50px;height:50px;flex-shrink:0;box-shadow:0 6px 14px #b874121f}
.gold b{display:block;font-size:26px;line-height:1.15;font-variant-numeric:tabular-nums}
.spacer{flex:1;margin-left:10px;padding-left:20px;border-left:1px solid #d9be83}
.spacer p{margin:4px 0 0;font-size:13px;color:#785020}
.gold button,.gold a{gap:4px;font-weight:650;background:#ffffffcc;padding:8px 14px;border-radius:99px;color:#653b10;white-space:nowrap;border:1px solid #dfc180}
.paper,.packet{margin-top:16px}
.packet{background:linear-gradient(120deg,#981c1e,#c22d27 65%,#a72022);color:#fff9dd;border-color:#d85346;position:relative;isolation:isolate;overflow:hidden}
.packet p{margin:3px 0 0;color:#ffe6c8;font-size:13px}
.packet button{margin-left:auto;background:#fff0c4;color:#8e1e18;border-radius:99px;font-weight:700;padding:9px 18px;border:0;cursor:pointer;white-space:nowrap}
.packet i{position:absolute;top:-30px;width:16px;height:22px;border-radius:3px;background:linear-gradient(#ffd481 28%,#ef5d4d 29%);animation:rain 3.6s linear infinite;z-index:-1;opacity:.5}
@keyframes rain{to{transform:translate(-28px,200px) rotate(120deg)}}
@media(prefers-reduced-motion:reduce){.packet i{display:none}}
nav{display:flex;gap:24px;border-bottom:1px solid var(--line,#e7decb);margin-bottom:18px;overflow-x:auto}
nav button{font-weight:650;color:#68746d;padding:0 0 13px;border-bottom:3px solid transparent;white-space:nowrap;cursor:pointer;background:transparent;border-top:0;border-left:0;border-right:0}
nav .on{border-color:var(--green,#0b5e46);color:var(--green,#0b5e46)}
h3{font-size:16px;font-weight:700;gap:8px;margin:14px 0 8px;color:#12342c}
small,.note,.task p,.social p,article p{font-size:13px;color:#5c6a63;font-weight:400;margin:0}
h3 small{margin-left:auto}
.days{display:grid;grid-template-columns:repeat(auto-fit,minmax(78px,1fr));gap:10px}
.days button{border-radius:14px;background:#f8f4ea;border:1px solid #ebe2cc;color:#7e541f;display:grid;justify-items:center;gap:5px;padding:11px 6px;cursor:pointer;transition:transform .15s}
.days button:enabled:hover{transform:translateY(-2px)}
.days .today{background:linear-gradient(135deg,#c93129,#a41f1c);border-color:#c93129;color:white;box-shadow:0 8px 18px #b92c2533}
.today small{color:#ffe9d4}
.days .claimed{color:#0d684e;background:#e3f4ea;border-color:#bce2cb}
.tasks,.social,.store{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:14px 24px;margin-top:18px}
.line,.task{border-top:1px solid var(--line,#ebe2cc);padding:14px 0 4px}
.line{justify-content:space-between;flex-wrap:wrap}
.task button,.social button,article button{border-radius:99px;background:var(--green,#0b5e46);color:white;font-weight:650;padding:8px 18px;border:0;cursor:pointer;transition:filter .15s}
.task button:enabled:hover,.social button:enabled:hover,article button:enabled:hover{filter:brightness(1.1)}
.task button{margin-left:auto}
.social button{margin:12px 8px 0 0}
.store{grid-template-columns:repeat(auto-fit,minmax(185px,1fr));gap:14px}
article{background:linear-gradient(180deg,#faf7ef,#f5f0e2);border:1px solid #ebe2cc;border-radius:18px;padding:18px;display:flex;flex-direction:column;color:#12342c}
article h3{margin:12px 0 6px}
article p{flex:1;line-height:1.55}
article small{margin:12px 0}
button:disabled{cursor:not-allowed;opacity:.55}
.feedback{padding:11px 15px;border-radius:12px;background:#e3f4ea;color:#11533e;font-weight:600;margin-bottom:12px}
.note{margin-top:16px;line-height:1.65}
@media(max-width:680px){.gold,.paper,.packet{padding:16px}.gold,.packet{flex-wrap:wrap;gap:10px}.gold button,.gold a{margin-left:auto}.spacer{order:3;flex-basis:100%;border:0;padding:0;margin:0}.tasks,.social{grid-template-columns:1fr}nav{gap:16px;font-size:13px}.days{grid-template-columns:repeat(3,1fr)}.store{grid-template-columns:repeat(2,minmax(0,1fr))}article{padding:13px}.line{gap:4px}}
:global(.dark) .paper{background:var(--ui-bg,#121213);border-color:var(--ui-border,#2a2a2e);box-shadow:none}
:global(.dark) nav{border-bottom-color:var(--ui-border,#2a2a2e)}
:global(.dark) nav button{color:var(--ui-text-muted,#9e9ea4)}
:global(.dark) nav .on{border-color:#5cc494;color:#5cc494}
:global(.dark) h3{color:var(--ui-text-highlighted,#e6e6e9)}
:global(.dark) small,:global(.dark) .note,:global(.dark) .task p,:global(.dark) .social p,:global(.dark) article p{color:var(--ui-text-muted,#9e9ea4)}
:global(.dark) .days button{background:var(--ui-bg-elevated,#1e1e21);border-color:var(--ui-border,#2a2a2e);color:#f5d47a}
:global(.dark) .days .claimed{color:#5cc494;background:rgba(16,185,129,.14);border-color:rgba(92,196,148,.3)}
:global(.dark) .line,:global(.dark) .task{border-top-color:var(--ui-border,#2a2a2e)}
:global(.dark) article{background:var(--ui-bg-elevated,#1e1e21);border-color:var(--ui-border,#2a2a2e);color:var(--ui-text-highlighted,#e6e6e9)}
:global(.dark) .feedback{background:rgba(16,185,129,.14);color:#5cc494}
</style>
