<template>
  <main class="festival" :class="{ gala: cfg?.theme === 'celebration', christmas }">
    <template v-if="cfg && data">
      <!-- Sticky Frosted Topbar -->
      <header class="topbar-shell">
        <nav class="wrap topbar" :aria-label="cfg.title">
          <RouterLink class="brand" to="/home">
            <img :src="siteLogo || '/logo.svg'" width="30" height="30" alt="" />
            <strong>{{ app.siteName }}</strong>
          </RouterLink>

          <div class="links">
            <a v-if="check?.enabled || wheel?.enabled" href="#play">{{ t('festival.nav.daily') }}</a>
            <a v-if="cfg.ops" href="#stars" @click="hub?.openShop()">{{ t('festival.nav.shop') }}</a>
            <a v-if="games.length" href="#social">
              {{
                games.length === 2
                  ? t('festival.nav.social')
                  : games[0] === 'cut'
                    ? t('festival.nav.socialCut')
                    : t('festival.nav.socialBoost')
              }}
            </a>
            <a v-if="cfg.invite && data.affiliate_enabled" href="#invite">{{ t('festival.nav.invite') }}</a>
            <a v-if="cfg.recharge && data.payment_enabled" href="#recharge">{{ t('festival.nav.recharge') }}</a>
            <a v-if="cfg.card" href="#card">{{ t('festival.nav.card') }}</a>
          </div>

          <div class="topbar-actions">
            <label class="lang-picker" :aria-label="t('festival.nav.language')">
              <UIcon name="i-kubai-globe" class="size-3.5 shrink-0" aria-hidden="true" />
              <select :value="locale" :aria-label="t('festival.nav.language')" @change="onLocaleChange">
                <option v-for="item in availableLocales" :key="item.code" :value="item.code">
                  {{ item.flag }} {{ item.name }}
                </option>
              </select>
            </label>
            <button
              v-if="cfg.ops?.snow !== false"
              type="button"
              class="snow-toggle"
              :title="snow ? t('festival.hero.snowOn') : t('festival.hero.snowOff')"
              :aria-label="snow ? t('festival.hero.snowOn') : t('festival.hero.snowOff')"
              @click="toggleSnow"
            >
              <UIcon name="i-lucide-snowflake" class="size-[15px] shrink-0" aria-hidden="true" />
            </button>
            <RouterLink class="console" :to="auth.isAuthenticated ? '/dashboard' : login">
              <span>{{ auth.isAuthenticated ? t('festival.nav.dashboard') : t('festival.nav.signIn') }}</span>
              <UIcon name="i-kubai-arrow-up-right" class="size-[15px] shrink-0" aria-hidden="true" />
            </RouterLink>
          </div>
        </nav>
      </header>

      <!-- Christmas Night-Sky Hero -->
      <section
        class="sky"
        :style="background ? { background: 'linear-gradient(125deg,#041a15cc 0%,#06261f99 45%,transparent),' + background } : undefined"
      >
        <div v-if="cfg.ops?.snow !== false && snow" class="flakes" aria-hidden="true" />
        <div class="aurora" aria-hidden="true" />
        <div class="wrap hero">
          <div class="copy">
            <div class="overline">
              <UIcon name="i-kubai-sparkles" class="size-[13px] shrink-0" aria-hidden="true" />
              <span>{{ christmas ? t('festival.hero.christmasBadge') : t('festival.hero.celebrationBadge') }}</span>
            </div>
            <h1 :class="{ long: cfg.title.length > 14 }">
              {{ cfg.title }}
            </h1>
            <p class="subtitle">{{ cfg.subtitle }}</p>

            <!-- Segmented Countdown Banner -->
            <div class="countdown-box">
              <span class="countdown-label">
                <UIcon name="i-kubai-clock" class="size-3.5 shrink-0" aria-hidden="true" />
                {{
                  preview
                    ? t('festival.hero.preview')
                    : ended
                      ? t('festival.hero.ended')
                      : before
                        ? t('festival.hero.startsIn')
                        : t('festival.hero.endsIn')
                }}
              </span>
              <div v-if="!ended && !preview" class="countdown-tiles">
                <div v-for="(unit, i) in clockUnits" :key="unit" class="tile">
                  <b>{{ clock[i] }}</b>
                  <small>{{ unit }}</small>
                </div>
              </div>
            </div>

            <div class="hero-cta-row">
              <a
                v-if="before && data.warmup_invite && cfg.invite && data.affiliate_enabled"
                href="#invite"
                class="hero-primary"
              >
                <UIcon name="i-kubai-gift" class="size-[17px] shrink-0" aria-hidden="true" />
                {{ t('festival.hero.preheatCta') }}
              </a>
              <a v-else-if="check?.enabled || wheel?.enabled" href="#play" class="hero-primary">
                <UIcon name="i-kubai-gift" class="size-[17px] shrink-0" aria-hidden="true" />
                {{ t('festival.hero.exploreNow') }}
              </a>
              <button type="button" class="rules-btn" @click="show('rules')">
                <UIcon name="i-kubai-file-text" class="size-[15px] shrink-0" aria-hidden="true" />
                {{ t('festival.hero.rules') }}
                <UIcon name="i-kubai-chevron-right" class="size-3.5 shrink-0" aria-hidden="true" />
              </button>
            </div>
          </div>

          <div class="hero-visual">
            <div class="scene-frame">
              <WinterScene v-if="christmas" class="scene" />
              <img v-else class="scene celebration" :src="parcel" alt="" />
            </div>
          </div>
        </div>

        <svg class="hills" viewBox="0 0 1440 84" preserveAspectRatio="none" aria-hidden="true">
          <path d="M0 10Q210 56 470 40T960 48T1440 12V84H0Z" fill="#dcece2" />
          <path d="M0 24Q210 66 510 46T910 54T1440 20V84H0Z" fill="#faf7ef" />
        </svg>
      </section>

      <!-- Main Event Content -->
      <div class="wrap content">
        <!-- Floating Personal Holiday Metrics Ribbon -->
        <section class="summary panel">
          <div v-for="stat in stats" :key="stat.name" class="stat">
            <span class="stat-icon" :class="stat.tone"><UIcon :name="stat.icon" class="size-5 shrink-0" aria-hidden="true" /></span>
            <div>
              <small>{{ stat.name }}</small>
              <strong>{{ auth.isAuthenticated ? stat.value : '—' }}</strong>
            </div>
          </div>
          <button type="button" class="history" @click="openHistory">
            <UIcon name="i-kubai-file-text" class="size-4 shrink-0" aria-hidden="true" />
            <span>{{ t('festival.stats.myRewards') }}</span>
            <UIcon name="i-kubai-chevron-right" class="size-3.5 shrink-0" aria-hidden="true" />
          </button>
        </section>

        <!-- Notices -->
        <div v-if="notice" class="notice" role="status">
          <span>{{ notice }}</span>
          <button type="button" @click="load">{{ t('festival.notices.refresh') }}</button>
        </div>
        <div v-if="cfg.paused" class="notice">{{ t('festival.notices.paused') }}</div>
        <div v-else-if="data.exhausted && live" class="notice">{{ t('festival.notices.exhausted') }}</div>

        <!-- Christmas Preheat & Invite Bonus Showcase -->
        <section v-if="cfg.invite && data.affiliate_enabled" id="invite" class="panel invite-card">
          <header class="card-head">
            <span class="stamp gold-stamp"><UIcon name="i-kubai-users" class="size-5 shrink-0" aria-hidden="true" /></span>
            <div>
              <span v-if="before && data.warmup_invite" class="phase-pill">
                <UIcon name="i-kubai-sparkles" class="size-3 shrink-0" aria-hidden="true" /> {{ t('festival.phases.warmup.title') }}
              </span>
              <h2>{{ before && data.warmup_invite ? t('festival.invite.warmupTitle') : t('festival.invite.title') }}</h2>
            </div>
          </header>

          <div class="invite-lines">
            <div class="invite-rules">
              <div v-for="item in invitation" :key="item.title" class="reward-row">
                <strong>{{ item.title }}</strong>
                <div class="reward-pills">
                  <span v-if="item.pair.inviter" class="pill inviter">
                    {{ t('festival.invite.youGet') }} <b>${{ item.pair.inviter }}</b>
                  </span>
                  <span v-if="item.pair.invitee" class="pill invitee">
                    {{ t('festival.invite.friendGet') }} <b>${{ item.pair.invitee }}</b>
                  </span>
                </div>
              </div>
              <p v-if="before" class="muted-note">
                {{ data.warmup_invite ? t('festival.invite.warmupHintLive') : t('festival.invite.warmupHintWait') }}
              </p>
              <p class="muted-note">
                {{ t('festival.invite.policyNote') }}
                <RouterLink to="/affiliate">{{ t('festival.invite.viewRecords') }} ↗</RouterLink>
              </p>
            </div>

            <div class="invite-actions">
              <button type="button" class="action" :disabled="!canInvite" @click="copyInvite()">
                <UIcon name="i-kubai-copy" class="size-4 shrink-0" aria-hidden="true" />
                {{ auth.isAuthenticated ? t('festival.invite.copyLink') : t('festival.invite.loginToInvite') }}
              </button>
              <button v-if="auth.isAuthenticated" type="button" class="action message" :disabled="!canInvite" @click="copyInvite(true)">
                <UIcon name="i-lucide-mail-open" class="size-4 shrink-0" aria-hidden="true" />
                {{ t('festival.invite.copyMessage') }}
              </button>
            </div>
          </div>

          <p v-if="data.exhausted" class="invite-hint">{{ t('festival.invite.budgetExhausted') }}</p>
          <p v-else-if="app.cachedPublicSettings?.registration_enabled === false" class="invite-hint">
            {{ t('festival.invite.registrationClosed') }}
          </p>

          <div v-if="canInvite && auth.isAuthenticated" class="invite-preview">
            <small>{{ personalLink ? t('festival.invite.previewReady') : t('festival.invite.previewHint') }}</small>
            <p>{{ formattedInviteMessage(personalLink || t('festival.invite.linkPlaceholder')) }}</p>
            <textarea
              v-if="manualCopy"
              :aria-label="t('festival.invite.manualCopyLabel')"
              :value="manualCopy"
              readonly
              @focus="($event.target as HTMLTextAreaElement).select()"
            />
          </div>
        </section>

        <!-- Daily Gift Box & Lucky Wheel -->
        <section v-if="check?.enabled || wheel?.enabled" id="play" class="panels">
          <article v-if="check?.enabled" class="panel play play-box">
            <header class="card-head">
              <span class="stamp red-stamp"><UIcon name="i-lucide-calendar-check" class="size-[19px] shrink-0" aria-hidden="true" /></span>
              <h2>{{ t('festival.daily.boxTitle') }}</h2>
              <span class="head-chip">{{ t('festival.daily.boxOnce') }}</span>
            </header>
            <div class="activity">
              <div class="art parcel" :class="{ shake: busy === 'check_in' }">
                <img :src="parcel" :alt="t('festival.daily.boxAlt')" />
              </div>
              <div class="detail">
                <p class="eyebrow-text">{{ t('festival.daily.boxThreshold', { amount: money(check.threshold_cents) }) }}</p>
                <strong class="prize-figure">{{ money(check.min_reward_cents) }} – {{ money(check.max_reward_cents) }}</strong>
                <div class="track">
                  <i :style="{ width: Math.min(100, (spent / Math.max(1, check.threshold_cents)) * 100) + '%' }" />
                </div>
                <small class="hint-text">
                  {{
                    status?.checked_in
                      ? t('festival.daily.boxClaimedHint')
                      : checkGap
                        ? t('festival.daily.boxGapHint', { amount: money(checkGap) })
                        : t('festival.daily.boxReadyHint')
                  }}
                </small>
                <button
                  type="button"
                  class="action red"
                  :disabled="blocked || (auth.isAuthenticated && (!!status?.checked_in || checkGap > 0))"
                  @click="participate('check_in')"
                >
                  <UIcon name="i-kubai-gift" class="size-[17px] shrink-0" aria-hidden="true" />
                  {{ actionLabel('check_in') }}
                </button>
              </div>
            </div>
          </article>

          <article v-if="wheel?.enabled" class="panel play play-wheel">
            <header class="card-head">
              <span class="stamp green-stamp"><UIcon name="i-kubai-ticket" class="size-5 shrink-0" aria-hidden="true" /></span>
              <h2>{{ t('festival.daily.wheelTitle') }}</h2>
              <span class="head-chip">{{ t('festival.daily.wheelLimit', { limit: wheel.daily_limit }) }}</span>
            </header>
            <div class="activity">
              <div class="art wheel" aria-hidden="true">
                <div class="wheel-bezel">
                  <div class="spinning" :style="{ background: gradient, transform: 'rotate(' + rotation + 'deg)' }">
                    <div
                      v-for="(p, i) in wheel.prizes"
                      :key="i"
                      class="slice"
                      :style="{ transform: 'rotate(' + i * sector + 'deg)' }"
                    >
                      <b :class="{ tiny: wheel.prizes.length > 7 || p.reward_cents >= 10000 }">
                        {{ p.reward_cents ? '$' + p.reward_cents / 100 : t('festival.daily.wheelRetry') }}
                      </b>
                      <UIcon v-if="wheel.prizes.length <= 7" name="i-kubai-star" class="size-2.5 shrink-0" aria-hidden="true" />
                    </div>
                  </div>
                </div>
                <i class="pin" />
                <div class="center"><UIcon name="i-kubai-star" class="size-[18px] shrink-0" aria-hidden="true" /></div>
              </div>
              <div class="detail">
                <p class="eyebrow-text">{{ t('festival.daily.wheelThreshold', { amount: money(wheel.threshold_cents) }) }}</p>
                <strong class="prize-figure">{{ t('festival.daily.wheelMaxPrize', { amount: money(maxPrize) }) }}</strong>
                <small class="hint-text">{{ wheelHint }}</small>
                <button
                  type="button"
                  class="action"
                  :disabled="blocked || (auth.isAuthenticated && !draws)"
                  @click="participate('wheel')"
                >
                  <UIcon name="i-kubai-rotate-cw" class="size-4 shrink-0" aria-hidden="true" />
                  {{ actionLabel('wheel') }}
                </button>
              </div>
            </div>
          </article>
        </section>

        <!-- Winners Ticker -->
        <div v-if="wheel?.enabled && data.stats.winners?.length" class="winners">
          <strong><UIcon name="i-lucide-megaphone" class="size-4 shrink-0" aria-hidden="true" /> {{ t('festival.daily.winnersTitle') }}</strong>
          <div class="winner-list">
            <span v-for="(entry, i) in data.stats.winners.slice(0, 4)" :key="i">
              {{ t('festival.daily.winnerEntry', { time: formatFestivalTime(entry.time, locale, true), amount: money(entry.cents) }) }}
            </span>
          </div>
        </div>

        <!-- Friend Boost & Bargain Red-Packet Arena -->
        <section
          v-if="social && (games.length || shared)"
          id="social"
          ref="socialRef"
          class="social-games"
          :aria-label="t('festival.nav.social')"
        >
          <div v-if="shared && !games.includes(shared.kind)" class="notice">{{ t('festival.notices.socialInactive') }}</div>
          <FestivalShareCard
            v-for="game in games"
            :key="cfg.key + game + (shared?.code || '')"
            :kind="game"
            :cfg="cfg"
            :options="social"
            :progress="progress"
            :incoming="shared?.kind === game ? shared.code : ''"
            :signed="auth.isAuthenticated"
            :login="login"
            :preview="preview"
            :loading="loading"
            :registration="!!app.cachedPublicSettings?.registration_enabled"
            :disabled="preview || !!busy || loading || !live || !!cfg.paused || !!notice"
            :exhausted="data.exhausted"
            @refresh="refreshHub"
          />
        </section>

        <!-- Christmas Star Hub (Advent Calendar, Tasks, Star Shop, Red-Packet Rain, Leaderboard, Ledger) -->
        <FestivalHub
          v-if="cfg.ops"
          :key="cfg.key"
          ref="hub"
          :cfg="cfg"
          :o="cfg.ops"
          :progress="progress"
          :now="now"
          :disabled="preview || !!busy || loading || !live || !!cfg.paused || !!notice"
          :signed="auth.isAuthenticated"
          :invite="cfg.invite && data.affiliate_enabled"
          :can-invite="canInvite"
          :login="login"
          @refresh="refreshHub"
          @invite="copyInvite"
        />

        <!-- Christmas Top-Up Bonus Tiers -->
        <section v-if="cfg.recharge && data.payment_enabled" id="recharge" class="panel extra recharge-card">
          <header class="card-head">
            <span class="stamp green-stamp"><UIcon name="i-kubai-wallet" class="size-[19px] shrink-0" aria-hidden="true" /></span>
            <h2>{{ t('festival.recharge.title') }}</h2>
            <RouterLink v-if="live && !preview" to="/purchase" class="head-cta">
              {{ data.exhausted || cfg.paused ? t('festival.recharge.normalTopUp') : t('festival.recharge.topUpNow') }}
              <UIcon name="i-kubai-arrow-up-right" class="size-[15px] shrink-0" aria-hidden="true" />
            </RouterLink>
          </header>
          <p v-if="data.exhausted || cfg.paused" class="muted-note">{{ t('festival.recharge.pausedNotice') }}</p>
          <div v-else class="tiers">
            <div
              v-for="(tier, idx) in cfg.tiers"
              :key="tier.min_amount"
              class="tier-card"
              :class="{ featured: idx === cfg.tiers.length - 1 && cfg.tiers.length > 1 }"
            >
              <span v-if="idx === cfg.tiers.length - 1 && cfg.tiers.length > 1" class="tier-badge">
                {{ t('festival.recharge.bestValue') }}
              </span>
              <strong>+{{ tier.bonus_percent }}%</strong>
              <span>{{ t('festival.recharge.singleMin', { amount: tier.min_amount }) }}</span>
            </div>
          </div>
          <small class="footnote">{{ t('festival.recharge.footnote') }}</small>
        </section>

        <!-- Christmas Share Poster Generator -->
        <ChristmasPosterCard
          v-if="cfg.card"
          :cfg="cfg"
          :site-name="app.siteName || 'OpenMo'"
          :signed="auth.isAuthenticated"
          :can-invite="canInvite"
          :login="login"
          :christmas="christmas"
        />

        <footer class="event-footer">
          <span>{{ t('festival.footer.schedule', { period }) }}</span>
          <button type="button" @click="show('rules')">{{ t('festival.footer.rules') }}</button>
        </footer>
      </div>

      <!-- Rules / History / Prize Modal -->
      <dialog ref="modal" class="panel modal" aria-labelledby="dialog-title" @click.self="modal?.close()">
        <section>
          <button type="button" class="close" :aria-label="t('festival.modal.close')" @click="modal?.close()">
            <UIcon name="i-kubai-x" class="size-[19px]" aria-hidden="true" />
          </button>
          <h2 id="dialog-title">{{ dialogTitle }}</h2>

          <template v-if="mode === 'rules'">
            <p>{{ t('festival.modal.rulesPeriod', { period }) }}</p>
            <p v-if="check?.enabled || wheel?.enabled">{{ t('festival.modal.rulesSpend') }}</p>
            <p v-if="wheel?.enabled">
              {{ t('festival.modal.rulesPrizes', { prizes: wheel.prizes.map((p) => p.name + ' ' + money(p.reward_cents)).join(' · ') }) }}
            </p>
            <p v-if="social?.boost_enabled">{{ t('festival.modal.rulesBoost') }}</p>
            <p v-if="social?.cut_enabled">{{ t('festival.modal.rulesCut') }}</p>
            <p v-if="social && games.length">{{ t('festival.modal.rulesSocialCap', { limit: social.help_limit }) }}</p>
            <p v-if="cfg.invite && data.affiliate_enabled">
              {{ cfg.rewards.every_recharge ? t('festival.modal.rulesInviteEvery') : t('festival.modal.rulesInviteFirst') }}
            </p>
            <p>{{ t('festival.modal.rulesBudget') }}</p>
          </template>

          <template v-else-if="mode === 'history'">
            <p>{{ t('festival.modal.historySummary', { amount: money(data.stats.earned) }) }}</p>
            <div v-for="(entry, i) in data.stats.entries" :key="i" class="entry">
              <span>{{ grantLabel(entry.kind) }}</span>
              <small>{{ formatFestivalTime(entry.time, locale, true) }}</small>
              <b>+{{ money(entry.cents) }}</b>
            </div>
            <p v-if="!data.stats.entries?.length">{{ t('festival.modal.historyEmpty') }}</p>
          </template>

          <template v-else-if="result">
            <img :src="parcel" class="result-art" alt="" />
            <strong class="won">{{ money(result.reward_cents) }}</strong>
            <p class="result-note">
              {{ result.reward_cents ? t('festival.modal.resultCredited') : t('festival.modal.resultRetry') }}
            </p>
            <button type="button" class="action" @click="modal?.close()">{{ t('festival.modal.gotIt') }}</button>
          </template>
        </section>
      </dialog>
    </template>

    <!-- Loading / Empty State -->
    <div v-else class="blank">
      <div class="blank-card">
        <UIcon name="i-kubai-gift" class="blank-icon size-11" aria-hidden="true" />
        <h2>{{ loading ? t('festival.empty.loading') : notice || t('festival.empty.noEvent') }}</h2>
        <div class="blank-actions">
          <button v-if="notice" type="button" class="action" @click="load">{{ t('festival.empty.retry') }}</button>
          <RouterLink to="/home" class="back-link">{{ t('festival.empty.backHome') }}</RouterLink>
        </div>
      </div>
    </div>
  </main>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, nextTick, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import ChristmasPosterCard from '@/components/festival/ChristmasPosterCard.vue'
import FestivalShareCard from '@/components/festival/FestivalShareCard.vue'
import FestivalHub from '@/components/festival/FestivalHub.vue'
import {
  formatFestivalTime,
  getProgress,
  type SocialGame,
  type FestivalProgress,
  grantNames,
  themes,
  getFestival,
  manageFestival,
  money,
  type Festival,
} from '@/api/festival'
import { claimReward, getRewardActivityStatus, type RewardActivityClaim, type RewardActivityKind, type RewardActivityStatus } from '@/api/rewardActivities'
import { getAffiliateDetail } from '@/api/user'
import { festivalErrorMessage, inviteMessage, registrationLink } from '@/components/festival/promotion'
import { availableLocales, setLocale } from '@/i18n'
import { isLocaleCode } from '@/i18n/localeConfig'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useClipboard } from '@/composables/useClipboard'
import { sanitizeUrl } from '@/utils/url'
import { extractApiErrorMessage } from '@/utils/apiError'
import WinterScene from '@/components/festival/WinterScene.vue'
import parcel from '@/assets/festival/parcel.svg'

const { t, te, locale } = useI18n()
const app = useAppStore()
const siteLogo = computed(() => sanitizeUrl(app.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const auth = useAuthStore()
const router = useRouter()
const route = useRoute()
const preview = route.name === 'AdminFestivalPreview'
const key = computed(() => String(route.query?.key || ''))
const shared = computed(() => {
  if (preview) return null
  for (const kind of ['boost', 'cut'] as const) {
    const code = route.query?.[kind]
    if (typeof code === 'string' && code) return { kind, code: code.slice(0, 64) }
  }
  return null
})
const socialRef = ref<HTMLElement>()
const social = computed(() => cfg.value?.ops?.social)
const games = computed<SocialGame[]>(() => {
  const out: SocialGame[] = []
  if (social.value?.boost_enabled) out.push('boost')
  if (social.value?.cut_enabled) out.push('cut')
  return out
})
const snow = ref(localStorage.getItem('festival-snow') !== 'off')
const hub = ref<InstanceType<typeof FestivalHub>>()
const progress = ref<FestivalProgress>()
const draws = computed(() => (status.value?.draws_available ?? 0) + (progress.value?.draws || 0))
const background = computed(() => cfg.value?.ops?.background || themes[cfg.value?.theme || 'christmas']?.[1])

function toggleSnow() {
  snow.value = !snow.value
  localStorage.setItem('festival-snow', snow.value ? 'on' : 'off')
}
function onLocaleChange(event: Event) {
  const next = (event.target as HTMLSelectElement).value
  if (isLocaleCode(next)) {
    void setLocale(next)
  }
}
function refreshHub() {
  void load()
  void auth.refreshUser().catch(() => {})
}
const login = computed(() => {
  const args = new URLSearchParams()
  if (key.value) args.set('key', key.value)
  if (shared.value) args.set(shared.value.kind, shared.value.code)
  return '/login?redirect=/christmas' + (args.size ? encodeURIComponent('?' + args.toString()) : '')
})
const { copyToClipboard } = useClipboard()
const data = ref<Festival | null>(null)
const cfg = computed(() => data.value?.config)
const christmas = computed(() => cfg.value?.theme === 'christmas')
const check = computed(() => cfg.value?.activities.check_in)
const wheel = computed(() => cfg.value?.activities.wheel)
const status = ref<RewardActivityStatus>()
const notice = ref('')
const busy = ref<RewardActivityKind>()
const loading = ref(true)
const now = ref(Date.now())
let skew = 0
const start = computed(() => (cfg.value ? Date.parse(cfg.value.starts_at) : 0))
const end = computed(() => (cfg.value ? Date.parse(cfg.value.ends_at) : 0))
const before = computed(() => now.value < start.value)
const ended = computed(() => now.value >= end.value)
const live = computed(() => !before.value && !ended.value)
const blocked = computed(
  () => preview || !!cfg.value?.paused || !!busy.value || loading.value || !!notice.value || !live.value || data.value?.exhausted
)
const period = computed(() =>
  cfg.value
    ? formatFestivalTime(cfg.value.starts_at, locale.value) + ' – ' + formatFestivalTime(cfg.value.ends_at, locale.value)
    : ''
)
const clock = computed(() => {
  const sec = Math.max(0, Math.floor(((before.value ? start.value : end.value) - now.value) / 1000))
  return [Math.floor(sec / 86400), Math.floor(sec / 3600) % 24, Math.floor(sec / 60) % 60, sec % 60].map((n) =>
    String(n).padStart(2, '0')
  )
})
const clockUnits = computed(() => [
  t('festival.hero.days'),
  t('festival.hero.hours'),
  t('festival.hero.minutes'),
  t('festival.hero.seconds'),
])
const spent = computed(() => status.value?.spent_cents || 0)
const checkGap = computed(() => Math.max(0, (check.value?.threshold_cents || 0) - spent.value))
const stats = computed(() => [
  { name: t('festival.stats.todaySpend'), value: money(spent.value), icon: 'i-kubai-wallet', tone: 'emerald' },
  { name: t('festival.stats.availableSpins'), value: t('festival.stats.spinsValue', { count: draws.value }), icon: 'i-kubai-ticket', tone: 'crimson' },
  {
    name: t('festival.stats.invitedFriends'),
    value: t('festival.stats.friendsValue', { count: data.value?.stats.invited ?? 0 }),
    icon: 'i-kubai-users',
    tone: 'gold',
  },
  { name: t('festival.stats.totalRewards'), value: money(data.value?.stats.earned ?? 0), icon: 'i-kubai-coins', tone: 'emerald' },
])
const invitation = computed(() => {
  const r = cfg.value!.rewards
  return [
    { title: t('festival.invite.signupRule'), pair: r.signup },
    {
      title: r.every_recharge
        ? t('festival.invite.rechargeRuleEvery', { amount: r.min_recharge })
        : t('festival.invite.rechargeRuleFirst', { amount: r.min_recharge }),
      pair: r.recharge,
    },
  ].filter((i) => i.pair.inviter || i.pair.invitee)
})
const rotation = ref(0)
const sector = computed(() => 360 / (wheel.value?.prizes.length || 1))
const gradient = computed(() => {
  const colors = ['#c8322b', '#0f6a52', '#d9932e', '#b52824', '#145a47', '#ca8221']
  return (
    'conic-gradient(from -' +
    sector.value / 2 +
    'deg,' +
    (wheel.value?.prizes || [])
      .map((_, i) => colors[i % 6] + ' ' + i * sector.value + 'deg ' + (i + 1) * sector.value + 'deg')
      .join(',') +
    ')'
  )
})
const maxPrize = computed(() => Math.max(0, ...(wheel.value?.prizes || []).map((p) => p.reward_cents)))
const wheelHint = computed(() => {
  const s = status.value
  if (!s || !wheel.value) return t('festival.daily.wheelResetHint')
  if (progress.value?.draws)
    return t('festival.daily.wheelDrawsWithBonus', { total: draws.value, extra: progress.value.draws })
  if (s.draws_used >= wheel.value.daily_limit) return t('festival.daily.wheelLimitReached')
  if (s.draws_available) return t('festival.daily.wheelDrawsReady', { count: s.draws_available })
  return t('festival.daily.wheelGapHint', {
    amount: money(wheel.value.threshold_cents - Math.max(0, spent.value - s.draw_spend_used_cents)),
  })
})
const modal = ref<HTMLDialogElement>()
const mode = ref<'rules' | 'history' | 'result'>('rules')
const result = ref<RewardActivityClaim>()
function grantLabel(kind: string) {
  const keyName = 'festival.grants.' + kind
  const translated = t(keyName)
  return translated !== keyName ? translated : grantNames[kind] || kind
}
const dialogTitle = computed(() =>
  mode.value === 'rules'
    ? t('festival.modal.rulesTitle')
    : mode.value === 'history'
      ? t('festival.modal.historyTitle')
      : result.value?.prize_name || t('festival.modal.defaultWonTitle')
)
async function show(tab: typeof mode.value) {
  mode.value = tab
  await nextTick()
  modal.value?.showModal()
}
function openHistory() {
  if (!auth.isAuthenticated) return router.push(login.value)
  void show('history')
}
function actionLabel(kind: RewardActivityKind) {
  if (preview) return t('festival.daily.actionPreview')
  if (!live.value) return before.value ? t('festival.daily.actionUpcoming') : t('festival.daily.actionEnded')
  if (data.value?.exhausted) return t('festival.daily.actionExhausted')
  if (!auth.isAuthenticated) return t('festival.daily.actionSignIn')
  if (busy.value === kind) return kind === 'wheel' ? t('festival.daily.actionSpinning') : t('festival.daily.actionOpening')
  return kind === 'wheel'
    ? t('festival.daily.actionSpin')
    : status.value?.checked_in
      ? t('festival.daily.actionClaimed')
      : t('festival.daily.actionOpenBox')
}

let loadingSequence = 0
let visitedKey: string | undefined
async function load() {
  const seq = ++loadingSequence
  const selected = key.value
  loading.value = true
  notice.value = ''
  try {
    const next = preview
      ? await manageFestival(undefined, selected)
      : await getFestival(auth.isAuthenticated, selected, visitedKey !== selected)
    if (seq !== loadingSequence) return
    if (next?.config.key !== cfg.value?.key) {
      progress.value = undefined
      status.value = undefined
    }
    data.value = next
    if (!next) return
    visitedKey = selected
    skew = Date.parse(next.now) - Date.now()
    now.value = Date.now() + skew
    const personal = !preview && auth.isAuthenticated
    const [current, details] = await Promise.all([
      personal && live.value ? getRewardActivityStatus() : undefined,
      personal && next.config.ops ? getProgress(next.config.key, shared.value?.code) : undefined,
    ])
    if (seq === loadingSequence) {
      status.value = current
      progress.value = details
    }
  } catch (e) {
    if (seq === loadingSequence) notice.value = festivalErrorMessage(e, t, te, t('festival.notices.loadFailed'))
  } finally {
    if (seq === loadingSequence) loading.value = false
  }
}

const pending: Partial<Record<RewardActivityKind, string>> = {}
async function participate(kind: RewardActivityKind) {
  if (!auth.isAuthenticated) return router.push(login.value)
  if (blocked.value || !cfg.value) return
  busy.value = kind
  try {
    const id = (pending[kind] ??= crypto.randomUUID())
    const claim = await claimReward(kind, id, cfg.value.revision)
    delete pending[kind]
    result.value = claim
    if (kind === 'wheel') rotation.value = (Math.floor(rotation.value / 360) + 5) * 360 - claim.prize_index * sector.value
    if (!matchMedia('(prefers-reduced-motion: reduce)').matches) {
      await new Promise((resolve) => setTimeout(resolve, kind === 'wheel' ? 2350 : 580))
    }
    void auth.refreshUser().catch(() => {})
    await show('result')
  } catch (e) {
    const code = (e as { status?: number }).status
    if (code && code >= 400 && code < 500) delete pending[kind]
    app.showError(festivalErrorMessage(e, t, te, t('festival.notices.claimFailed')))
  } finally {
    await load()
    busy.value = undefined
  }
}

const copying = ref(false)
const manualCopy = ref('')
const personalLink = ref('')
const canInvite = computed(
  () =>
    !preview &&
    !cfg.value?.paused &&
    !data.value?.exhausted &&
    !notice.value &&
    !copying.value &&
    !!cfg.value?.invite &&
    !!data.value?.affiliate_enabled &&
    app.cachedPublicSettings?.registration_enabled !== false &&
    (live.value || (before.value && !!data.value.warmup_invite))
)
watch([key, () => cfg.value?.key, () => auth.user?.id], () => {
  manualCopy.value = ''
  personalLink.value = ''
})

function formattedInviteMessage(link: string) {
  if (!cfg.value) return link
  const reward = cfg.value.rewards.signup.invitee
  const key = reward > 0 ? 'festival.invite.defaultMessageWithReward' : 'festival.invite.defaultMessage'
  return inviteMessage(cfg.value, link, {
    locale: locale.value,
    formatDefault: (values) => t(key, values),
  })
}

async function copyInvite(withMessage = false) {
  if (!canInvite.value || !cfg.value) return
  if (!auth.isAuthenticated) return router.push(login.value)
  const campaign = cfg.value
  const uid = auth.user?.id
  copying.value = true
  manualCopy.value = ''
  try {
    const detail = await getAffiliateDetail()
    if (!detail.aff_code || uid !== auth.user?.id || campaign.key !== cfg.value?.key) {
      throw new Error(t('festival.invite.changedError'))
    }
    const link = registrationLink(campaign, detail.aff_code)
    personalLink.value = link
    const text = withMessage ? formattedInviteMessage(link) : link
    if (
      !(await copyToClipboard(
        text,
        withMessage ? t('festival.invite.copiedMessage') : t('festival.invite.copiedLink')
      ))
    ) {
      manualCopy.value = text
    }
  } catch (e) {
    app.showError(extractApiErrorMessage(e, t('festival.invite.copyFailed')))
  } finally {
    copying.value = false
  }
}

let timer: ReturnType<typeof setInterval>
let nextLoad = 0
watch([key, shared], () => {
  progress.value = undefined
  status.value = undefined
  void load()
})
watch(
  [socialRef, shared],
  async ([el, link]) => {
    if (el && (link || route.hash === '#social')) {
      await nextTick()
      el.scrollIntoView?.({ block: 'start' })
    }
  },
  { flush: 'post' }
)
onMounted(() => {
  const queryLang = route.query?.lang
  if (typeof queryLang === 'string' && isLocaleCode(queryLang) && queryLang !== locale.value) {
    void setLocale(queryLang, { persist: false })
  }
  void load()
  nextLoad = Date.now() + 60000
  timer = setInterval(() => {
    const wasLive = live.value
    now.value = Date.now() + skew
    if (!busy.value && !loading.value && (wasLive !== live.value || (Date.now() >= nextLoad && !document.hidden))) {
      nextLoad = Date.now() + 60000
      void load()
    }
  }, 1000)
})
onUnmounted(() => clearInterval(timer))
</script>

<style scoped src="./festival.css"></style>
