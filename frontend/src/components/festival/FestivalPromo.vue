<template>
  <div v-if="cfg && phase" class="festival-promo">
    <RouterLink v-if="cfg.ops?.banner && home" class="ribbon" :to="link">
      <UIcon name="i-kubai-gift" class="size-4 shrink-0" aria-hidden="true" />
      <strong>{{ cfg.ops.banner_text || cfg.title }}</strong>
      <span>{{ timer }}</span>
      <UIcon name="i-kubai-chevron-right" class="size-[15px] shrink-0" aria-hidden="true" />
    </RouterLink>

    <aside v-if="r?.floating && phase !== 'warmup' && !folded" class="parcel">
      <RouterLink :to="link" :aria-label="t('festival.promo.viewEvent', { title: cfg.title })">
        <img :src="parcel" alt="" />
        <span>{{ r.floating_text || t('festival.promo.defaultGiftLabel') }}</span>
      </RouterLink>
      <button type="button" :aria-label="t('festival.promo.foldGift')" @click="fold">
        <UIcon name="i-kubai-x" class="size-[13px]" aria-hidden="true" />
      </button>
    </aside>
    <button
      v-else-if="r?.floating && phase !== 'warmup'"
      class="handle"
      :aria-label="t('festival.promo.unfoldGift')"
      @click="unfold"
    >
      <UIcon name="i-kubai-gift" class="size-[18px]" aria-hidden="true" />
    </button>

    <dialog ref="dialog" aria-labelledby="festival-title" aria-describedby="festival-text" @click.self="close">
      <article>
        <div class="art" :style="cfg.ops?.background ? { backgroundColor: cfg.ops.background } : {}">
          <button class="close" type="button" :aria-label="t('festival.promo.closePopup')" @click="close">
            <UIcon name="i-kubai-x" class="size-[17px]" aria-hidden="true" />
          </button>
          <WinterScene v-if="cfg.theme === 'christmas'" />
          <img v-else :src="parcel" alt="" />
        </div>
        <div class="body">
          <strong class="badge"><UIcon name="i-kubai-sparkles" class="size-[13px] shrink-0" aria-hidden="true" /> {{ label }}</strong>
          <h2 id="festival-title">{{ cfg.title }}</h2>
          <p id="festival-text">{{ rule?.text || cfg.ops?.popup_text || cfg.subtitle }}</p>
          <div
            v-if="
              phase === 'warmup' &&
              info?.warmup_invite &&
              !info.exhausted &&
              app.cachedPublicSettings?.registration_enabled !== false &&
              cfg.rewards.signup.invitee > 0
            "
            class="bonus"
          >
            {{ t('festival.promo.warmupBonus', { amount: cfg.rewards.signup.invitee.toFixed(2) }) }}
          </div>
          <b class="clock"><UIcon name="i-kubai-clock" class="size-3.5 shrink-0" aria-hidden="true" />{{ timer }}</b>
          <RouterLink :to="link" class="cta" @click="close">
            {{
              phase === 'warmup'
                ? t('festival.promo.ctaWarmup')
                : phase === 'ending'
                  ? t('festival.promo.ctaEnding')
                  : t('festival.promo.ctaStarted')
            }}
            <UIcon name="i-kubai-arrow-right" class="size-[17px] shrink-0" aria-hidden="true" />
          </RouterLink>
          <button class="mute" type="button" @click="mute">{{ t('festival.promo.muteToday') }}</button>
        </div>
      </article>
    </dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch, onMounted, onUnmounted, nextTick } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import { useAnnouncementStore } from '@/stores/announcements'
import { getFestival, type Festival } from '@/api/festival'
import WinterScene from './WinterScene.vue'
import { phaseAt, phases } from './promotion'
import parcel from '@/assets/festival/parcel.svg'

const { t } = useI18n()
const auth = useAuthStore()
const app = useAppStore()
const inbox = useAnnouncementStore()
const route = useRoute()
const home = computed(() => route.path === '/' || route.path === '/home')
const info = ref<Festival | null>(null)
const cfg = computed(() => info.value?.config)
const link = computed(() => '/festival?key=' + encodeURIComponent(cfg.value?.key ?? ''))
const r = computed(() => cfg.value?.ops?.reminders)
const now = ref(Date.now())
const phase = computed(() => phaseAt(cfg.value, now.value))
const rule = computed(() => (phase.value ? r.value?.[phase.value] : undefined))
const label = computed(() => {
  const item = phases.find((p) => p.key === phase.value)
  return item ? t(item.labelKey) : ''
})
const dialog = ref<HTMLDialogElement>()
const visible = ref(!document.hidden)
const day = computed(() => new Date(now.value + 8 * 3600000).toISOString().slice(0, 10))
const scope = computed(() => 'festival:' + (auth.user?.id || 'guest') + ':' + cfg.value?.key)
const key = computed(() => scope.value + ':' + phase.value)
const canShow = computed(
  () => !!phase.value && !!rule.value?.popup && (home.value ? r.value?.home : !!auth.user?.id && cfg.value?.ops?.popup)
)
const timer = computed(() => {
  if (!cfg.value) return ''
  const before = phase.value === 'warmup'
  const seconds = Math.max(0, Math.ceil((Date.parse(before ? cfg.value.starts_at : cfg.value.ends_at) - now.value) / 1000))
  const clock = [Math.floor(seconds / 3600) % 24, Math.floor(seconds / 60) % 60, seconds % 60]
    .map((i) => String(i).padStart(2, '0'))
    .join(':')
  const days = Math.floor(seconds / 86400)
  return before
    ? t('festival.promo.countdownStart', { days, clock })
    : t('festival.promo.countdownEnd', { days, clock })
})

// Browsers that reject persistent storage can still dismiss a prompt for the visit.
const fallback = new Map<string, string>()
function read(name: string, session = false) {
  try {
    return (session ? sessionStorage : localStorage).getItem(name) ?? fallback.get(name)
  } catch {
    return fallback.get(name)
  }
}
function save(name: string, value: string, session = false) {
  fallback.set(name, value)
  try {
    const storage = session ? sessionStorage : localStorage
    storage.setItem(name, value)
  } catch {
    /* private browsing */
  }
}
const folded = ref(false)
watch(
  scope,
  (value) => {
    folded.value = read(value + ':fold', true) === '1'
  },
  { immediate: true }
)
function fold() {
  folded.value = true
  save(scope.value + ':fold', '1', true)
}
function unfold() {
  folded.value = false
  save(scope.value + ':fold', '0', true)
}
function close() {
  if (dialog.value?.open) dialog.value.close()
}
function mute() {
  save(key.value + ':mute', day.value)
  close()
}

let shownVisit = ''
let retry: number | undefined
function showIfNeeded() {
  window.clearTimeout(retry)
  if (!visible.value || !canShow.value || !dialog.value || !rule.value || dialog.value.open) return
  const frequency = rule.value.frequency
  const onceKey = key.value + ':' + frequency
  if (read(key.value + ':mute') === day.value || shownVisit === key.value) return
  if (frequency === 'once' && read(onceKey)) return
  if (frequency === 'daily' && read(onceKey) === day.value) return
  if (frequency === 'session' && read(onceKey, true)) return
  if (document.querySelector('dialog[open], [role="dialog"][aria-modal="true"]')) {
    retry = window.setTimeout(showIfNeeded, 1200)
    return
  }
  dialog.value.showModal()
  shownVisit = key.value
  if (frequency !== 'visit') save(onceKey, day.value, frequency === 'session')
}
watch([key, canShow, () => route.path], async () => {
  close()
  shownVisit = ''
  await nextTick()
  showIfNeeded()
})
watch(day, () => {
  if (rule.value?.frequency === 'daily') {
    shownVisit = ''
    showIfNeeded()
  }
})

let tick: number
let offset = 0
let refreshing = false
let disposed = false
async function refresh() {
  if (refreshing || disposed || document.hidden) return
  refreshing = true
  try {
    const data = await getFestival()
    if (disposed) return
    if (data) {
      offset = Date.parse(data.now) - Date.now()
      now.value = Date.now() + offset
    }
    info.value = data
    if (auth.isAuthenticated && rule.value?.notify) void inbox.fetchAnnouncements()
  } catch {
    /* A temporary network error shouldn't reset dismissal state. */
  } finally {
    refreshing = false
  }
}
function visibility() {
  visible.value = !document.hidden
  if (visible.value) {
    now.value = Date.now() + offset
    void refresh().then(showIfNeeded)
  }
}
onMounted(() => {
  void refresh()
  document.addEventListener('visibilitychange', visibility)
  let seconds = 0
  tick = window.setInterval(() => {
    const previous = phase.value
    now.value = Date.now() + offset
    if (++seconds % 60 === 0 || phase.value !== previous) void refresh()
  }, 1000)
})
onUnmounted(() => {
  disposed = true
  window.clearInterval(tick)
  window.clearTimeout(retry)
  document.removeEventListener('visibilitychange', visibility)
})
</script>

<style scoped>
.festival-promo{font:14px/1.5 Inter,"PingFang SC","Microsoft YaHei",sans-serif}
.ribbon,.clock,.cta,.badge,.close,.handle,.parcel button{display:flex;align-items:center;justify-content:center;gap:8px}
.ribbon{flex-wrap:wrap;background:linear-gradient(90deg,#06352c,#0d5342,#8c211d);color:#fff3c8;padding:9px 15px;position:relative;z-index:2;border-bottom:1px solid #f6d57a33}
.ribbon span{font-size:12px;font-variant-numeric:tabular-nums;background:#00000033;padding:2px 9px;border-radius:99px}
dialog{margin:auto;width:min(410px,92vw);padding:0;border:0;max-height:92dvh;overflow:auto;outline:none;background:#fffaf0;color:#113d33;border-radius:26px;box-shadow:0 28px 90px #041a1752;overscroll-behavior:contain}
dialog::backdrop{background:#021d1b8f;backdrop-filter:blur(6px)}
.art{height:clamp(122px,24vh,202px);display:flex;justify-content:center;background-color:#0b4d41;background-image:radial-gradient(ellipse at bottom,#31876b,transparent 77%),radial-gradient(circle,#fff6cd96 1px,transparent 1.5px);background-size:auto,46px 45px;position:relative;overflow:hidden}
.art>svg,.art img{height:100%;width:100%;object-fit:contain}
.art img{padding:13px}
.art:after{content:"";width:130%;height:38px;border-radius:50%;position:absolute;bottom:-25px;background:#fffaf0}
.close{position:absolute;right:14px;top:14px;z-index:1;width:32px;height:32px;border-radius:50%;background:#12332e88;color:#fff;border:1px solid #fff5}
.body{text-align:center;padding:12px 28px 17px;overflow-wrap:anywhere}
.badge{font-size:12px;color:#ae6813;letter-spacing:1px}
h2{font-size:clamp(22px,5vw,28px);font-weight:750;line-height:1.25;margin:9px 0}
p{color:#51665d;white-space:pre-wrap;line-height:1.7;font-size:14px}
.bonus{color:#b1382e;margin-top:9px;font-size:13px;font-weight:600}
.clock{margin:15px auto 18px;font-size:14px;font-variant-numeric:tabular-nums}
.cta{min-height:46px;background:linear-gradient(135deg,#095c46,#127358);color:white;border-radius:14px;font-weight:650;font-size:15px}
.mute{color:#64756b;font-size:12px;padding:12px 14px 4px}
.parcel,.handle{position:fixed;right:20px;bottom:calc(104px + env(safe-area-inset-bottom));z-index:35}
.parcel a{display:flex;flex-direction:column;align-items:center;filter:drop-shadow(0 6px 9px #531c1526)}
.parcel img{width:74px}
.parcel span{background:#9c271f;color:#fff6d0;font-weight:650;font-size:12px;padding:4px 12px;border-radius:18px;margin-top:-11px;max-width:136px;text-align:center;overflow-wrap:anywhere}
.parcel button,.handle{background:#fff;border:1px solid #153c3326;color:#225945;border-radius:50%}
.parcel button{position:absolute;top:-8px;right:-9px;width:24px;height:24px}
.handle{right:0;padding:10px 8px;border-radius:14px 0 0 14px}
@media(max-width:540px){.parcel img{width:59px}.body{padding-inline:20px}.parcel{right:14px}.ribbon{font-size:12px;gap:5px}}
</style>
