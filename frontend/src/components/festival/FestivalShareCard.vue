<template>
  <article class="game" :class="{ cut: isCut, invited: incoming }">
    <header>
      <span class="icon"><UIcon :name="isCut ? 'i-lucide-scissors' : 'i-kubai-users'" class="size-[22px] shrink-0" aria-hidden="true" /></span>
      <h3>{{ isCut ? t('festival.social.cutTitle') : t('festival.social.boostTitle') }}</h3>
      <span class="tag">{{ tag }}</span>
    </header>
    <template v-if="invalid">
      <p>{{ t('festival.social.invalidLink') }}</p>
    </template>
    <template v-else-if="guestLink">
      <strong>{{ isCut ? t('festival.social.guestCutTitle') : t('festival.social.guestBoostTitle') }}</strong>
      <p>{{ t('festival.social.guestDesc') }}</p>
    </template>
    <template v-else>
      <div class="score">
        <strong v-if="isCut">{{ money(target) }} <small>{{ t('festival.social.balancePack') }}</small></strong>
        <strong v-else>+{{ stars }} <small>{{ t('festival.social.perFriend', { unit }) }}</small></strong>
        <b v-if="isCut">{{ complete ? t('festival.social.slashedZero') : t('festival.social.remainingAmount', { amount: money(target - saved) }) }}</b>
        <b v-else>{{ t('festival.social.helpedCount', { count, limit }) }}</b>
      </div>
      <progress
        :value="isCut ? saved : count"
        :max="isCut ? target : limit"
        :aria-label="isCut ? t('festival.social.cutProgressLabel') : t('festival.social.boostProgressLabel')"
      />
      <p v-if="isCut">
        {{ t('festival.social.cutDesc', { count, saved: money(saved), low: money(low), high: money(high) }) }}
      </p>
      <p v-else>
        {{ t('festival.social.boostDesc', { stars: stars * count }) }}
      </p>
    </template>

    <div class="actions">
      <button v-if="!signed && !preview" :disabled="disabled" @click="router.push(login)">
        {{ guestLink ? (isCut ? t('festival.social.loginToCut') : t('festival.social.loginToBoost')) : t('festival.social.loginToJoin') }}
      </button>
      <RouterLink v-if="guestLink && registration && !preview && !disabled" :to="register">
        {{ t('festival.social.registerToJoin') }}
      </RouterLink>
      <button v-else-if="helper" :disabled="locked || share?.helped || complete || capped" @click="run(kind)">
        {{
          share?.helped
            ? isCut
              ? t('festival.social.alreadyCut')
              : t('festival.social.alreadyBoosted')
            : complete
              ? t('festival.social.friendCompleted')
              : capped
                ? t('festival.social.helpLimitUsed')
                : isCut
                  ? t('festival.social.helpCutBtn')
                  : t('festival.social.helpBoostBtn')
        }}
      </button>
      <template v-else-if="!invalid && (signed || preview)">
        <button v-if="preview" disabled>{{ t('festival.social.previewOnly') }}</button>
        <button v-else-if="!share" :disabled="locked" @click="run(kind + '_start')">
          <UIcon name="i-kubai-gift" class="size-4 shrink-0" aria-hidden="true" />{{ isCut ? t('festival.social.startCut') : t('festival.social.startBoost') }}
        </button>
        <button v-else-if="!complete" :disabled="locked" @click="copyLink">
          <UIcon name="i-kubai-copy" class="size-4 shrink-0" aria-hidden="true" />{{ isCut ? t('festival.social.copyCutLink') : t('festival.social.copyBoostLink') }}
        </button>
        <button v-else-if="isCut" :disabled="locked || share.claimed || exhausted" @click="run('bargain')">
          {{
            share.claimed
              ? t('festival.social.claimedPack')
              : exhausted
                ? t('festival.social.budgetShort')
                : t('festival.social.claimPackBtn', { amount: money(target) })
          }}
        </button>
        <button v-else disabled><UIcon name="i-kubai-check" class="size-4 shrink-0" aria-hidden="true" />{{ t('festival.social.boostFull') }}</button>
      </template>
      <button v-if="incoming" class="plain" @click="router.replace({ path: '/festival', query: { key: cfg.key }, hash: '#social' })">
        {{ t('festival.social.viewMine') }}
      </button>
      <button v-if="share && !preview" class="plain" :disabled="busy || loading" @click="emit('refresh')">
        <UIcon name="i-kubai-rotate-cw" class="size-3.5 shrink-0" aria-hidden="true" /> {{ t('festival.social.refresh') }}
      </button>
    </div>
    <input
      v-if="manualLink"
      readonly
      :aria-label="isCut ? t('festival.social.cutLinkLabel') : t('festival.social.boostLinkLabel')"
      :value="manualLink"
      @focus="selectLink"
    />
    <p v-if="note" class="note" :class="{ error }" role="status">{{ note }}</p>
    <details v-if="share?.recent.length">
      <summary>{{ isCut ? t('festival.social.recentCut', { count }) : t('festival.social.recentBoost', { count }) }}</summary>
      <div v-for="(event, i) in share.recent" :key="i" class="record">
        <span>{{ event.me ? t('festival.social.me') : t('festival.social.friend') }} · {{ formatFestivalTime(event.time, locale, true) }}</span>
        <b>{{ isCut ? t('festival.social.slashedBy', { amount: money(event.cut) }) : '+' + event.stars + ' ★' }}</b>
      </div>
    </details>
  </article>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  festivalAction,
  formatFestivalTime,
  money,
  type FestivalConfig,
  type FestivalProgress,
  type FestivalSocial,
  type SocialGame,
} from '@/api/festival'
import { useClipboard } from '@/composables/useClipboard'
import { festivalErrorMessage } from './promotion'

const props = defineProps<{
  cfg: FestivalConfig
  options: FestivalSocial
  kind: SocialGame
  incoming: string
  progress?: FestivalProgress
  loading: boolean
  preview: boolean
  disabled: boolean
  exhausted: boolean
  signed: boolean
  login: string
  registration: boolean
}>()
const emit = defineEmits<{ refresh: [] }>()
const { t, te, locale } = useI18n()
const router = useRouter()
const { copyToClipboard } = useClipboard()
const note = ref('')
const error = ref(false)
const manualLink = ref('')
const busy = ref(false)
const locked = computed(() => props.disabled || !props.progress || busy.value)
const isCut = computed(() => props.kind === 'cut')
const unit = computed(() => (props.cfg.theme === 'christmas' ? t('festival.hub.christmasStar') : t('festival.hub.holidayStar')))
const share = computed(() =>
  props.progress?.shares?.find((s) => s.kind === props.kind && (props.incoming ? s.code === props.incoming : s.own))
)
const guestLink = computed(() => props.incoming && !props.signed)
const invalid = computed(() => props.incoming && props.signed && !props.loading && !share.value)
const helper = computed(() => share.value && !share.value.own)
const capped = computed(() => (props.progress?.helped?.[props.kind] || 0) >= props.options.help_limit)
const count = computed(() => share.value?.count ?? 0)
const saved = computed(() => share.value?.saved ?? 0)
const target = computed(() => (share.value?.kind === 'cut' ? share.value.target : props.options.cut_cents))
const low = computed(() => (share.value?.kind === 'cut' ? share.value.low : props.options.cut_min))
const high = computed(() => (share.value?.kind === 'cut' ? share.value.high : props.options.cut_max))
const stars = computed(() => (share.value?.kind === 'boost' ? share.value.stars : props.options.boost_stars))
const limit = computed(() => (share.value?.kind === 'boost' ? share.value.limit : props.options.boost_limit))
const complete = computed(() => (isCut.value ? saved.value >= target.value : count.value >= limit.value))
const tag = computed(() => {
  if (invalid.value) return t('festival.social.tagInvalid')
  if (helper.value || guestLink.value) return t('festival.social.tagInvite')
  if (share.value?.claimed) return t('festival.social.tagClaimed')
  if (complete.value) return isCut.value ? t('festival.social.tagReached') : t('festival.social.tagFull')
  return share.value ? t('festival.social.tagActive') : t('festival.social.tagOnce')
})
const register = computed(() => ({ path: '/register', query: { festival: props.cfg.key, [props.kind]: props.incoming } }))

function selectLink(event: Event) {
  const input = event.target as HTMLInputElement
  input.select()
}
async function copyLink() {
  if (!share.value?.own) return
  const link = new URL('/festival', location.origin)
  link.searchParams.set('key', props.cfg.key)
  link.searchParams.set(props.kind, share.value.code)
  const copied = await copyToClipboard(link.href, isCut.value ? t('festival.social.copiedCut') : t('festival.social.copiedBoost'))
  manualLink.value = copied ? '' : link.href
  note.value = copied ? t('festival.social.copySuccessNote') : t('festival.social.copyManualNote')
  error.value = !copied
}
async function run(action: string) {
  if (locked.value) return
  busy.value = true
  error.value = false
  note.value = ''
  try {
    const r = await festivalAction(props.cfg, action, '', '', props.incoming)
    if (action === 'bargain') note.value = t('festival.social.claimedNote', { amount: money(r.cents) })
    else if (action === 'cut') note.value = t('festival.social.helpedCutNote', { amount: money(r.cut || 0) })
    else if (action === 'boost') note.value = t('festival.social.helpedBoostNote', { stars: r.boost || 0 })
    else note.value = t('festival.social.startedNote')
    emit('refresh')
  } catch (e) {
    note.value = festivalErrorMessage(e, t, te, t('festival.social.failedNote'))
    error.value = true
    emit('refresh')
  } finally {
    busy.value = false
  }
}
</script>

<style scoped>
.game{--accent:#0c624a;--tint:#dcf3e6;--edge:#bfe2cf;color:var(--accent);background:linear-gradient(135deg,#f1fbf5,#ffffff 70%);border:1px solid var(--edge);border-radius:22px;padding:24px 26px;display:flex;flex-direction:column;min-width:0;scroll-margin-top:86px;box-shadow:0 12px 30px #06281f0a}
.cut{--accent:#b92c25;--tint:#ffe5db;--edge:#f4cdb9;background:linear-gradient(135deg,#fff5ee,#ffffff 70%)}
.invited{box-shadow:inset 0 0 0 2px var(--accent),0 14px 34px #06281f14;order:-1}
header,.score,.actions,.actions button,.icon,.record{display:flex;align-items:center;gap:10px}
.icon{border-radius:14px;width:42px;height:42px;justify-content:center;background:var(--tint);flex-shrink:0}
h3{font-size:19px;font-weight:750;letter-spacing:-.4px;margin:0}
.tag{margin-left:auto;font-size:12px;font-weight:650;background:var(--tint);padding:4px 12px;border-radius:99px;white-space:nowrap}
.score,.record{justify-content:space-between;flex-wrap:wrap;gap:4px 10px}
strong{font-size:28px;letter-spacing:-.8px;line-height:1.35;margin:14px 0 8px;font-variant-numeric:tabular-nums}
small{font-size:13px;font-weight:600;letter-spacing:0}
progress{width:100%;height:9px;appearance:none;border:none;border-radius:99px;background:var(--tint);overflow:hidden;accent-color:var(--accent)}
progress::-webkit-progress-bar{background:var(--tint)}
progress::-webkit-progress-value{background:var(--accent);border-radius:99px;transition:width .3s}
progress::-moz-progress-bar{background:var(--accent)}
p{color:#4e5f56;font-size:13px;line-height:1.7;margin:12px 0 0}
.actions{flex-wrap:wrap;padding-top:18px;margin-top:auto}
button{font-weight:650;background:var(--accent);color:white;border-radius:99px;min-height:40px;padding:8px 18px;justify-content:center;transition:transform .15s,filter .2s;cursor:pointer;border:0}
button:enabled:hover{filter:brightness(1.1);transform:translateY(-1px)}button:disabled{cursor:not-allowed;opacity:.55}
button.plain{background:transparent;color:inherit;padding:6px 8px;gap:5px;font-size:13px}
.actions a{font-weight:650;color:var(--accent);text-decoration:underline;font-size:13px;padding:6px 8px}
button:focus-visible,summary:focus-visible,a:focus-visible{outline:2px solid var(--accent);outline-offset:3px}
input{margin-top:10px;background:white;padding:8px 11px;width:100%;border:1px solid var(--edge);border-radius:10px;font-size:13px;color:#17322a}
.note{font-weight:600;color:#0c624a}.error{color:#b92c25}
details{border-top:1px dashed var(--edge);margin-top:15px;padding-top:12px;font-size:13px}
summary{cursor:pointer;font-weight:600}.record{padding-top:8px;color:#536258}
@media(max-width:680px){.game{padding:18px}strong{font-size:23px;margin:0}.score{margin:10px 0 6px}h3{font-size:17px}.actions{gap:7px}}
:global(.dark) .game{--accent:#5cc494;--tint:rgba(16,185,129,.14);--edge:var(--ui-border,#2a2a2e);background:var(--ui-bg,#121213);box-shadow:none}
:global(.dark) .cut{--accent:#f08a84;--tint:rgba(239,68,68,.14);--edge:var(--ui-border,#2a2a2e);background:var(--ui-bg,#121213)}
:global(.dark) .game p,:global(.dark) .record{color:var(--ui-text-muted,#9e9ea4)}
:global(.dark) .game button:not(.plain){color:#090909}
:global(.dark) .game input{background:var(--ui-bg-elevated,#1e1e21);color:var(--ui-text-highlighted,#e6e6e9)}
:global(.dark) .note{color:#5cc494}:global(.dark) .error{color:#f08a84}
</style>
