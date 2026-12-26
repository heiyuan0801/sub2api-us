<template>
  <section id="card" class="poster-section">
    <div class="poster-layout">
      <div class="poster-controls">
        <header class="poster-head">
          <span class="poster-stamp"><UIcon name="i-lucide-share-2" class="size-5 shrink-0" aria-hidden="true" /></span>
          <div>
            <h2>{{ t('festival.card.title') }}</h2>
            <p class="poster-desc">{{ t('festival.card.desc') }}</p>
          </div>
        </header>

        <div class="qr-status" :class="{ personal: !!affCode }">
          <UIcon name="i-lucide-qr-code" class="size-[15px] shrink-0" aria-hidden="true" />
          <span>{{ affCode ? t('festival.card.personalQrActive') : t('festival.card.eventQrActive') }}</span>
        </div>

        <div class="control-block">
          <span class="control-label">{{ t('festival.card.styleLabel') }}</span>
          <div class="style-pills">
            <button
              v-for="item in styles"
              :key="item.id"
              type="button"
              class="style-pill"
              :class="{ active: themeId === item.id }"
              @click="themeId = item.id"
            >
              <i :style="{ background: item.swatch }" />
              <span>{{ t(item.labelKey) }}</span>
            </button>
          </div>
        </div>

        <label class="control-block">
          <span class="control-label">{{ t('festival.card.wishLabel') }}</span>
          <textarea
            v-model="customWish"
            rows="2"
            maxlength="140"
            :placeholder="t('festival.card.wishPlaceholder')"
          />
        </label>

        <div class="poster-actions">
          <button type="button" class="btn-gold" :disabled="rendering" @click="downloadPoster">
            <UIcon name="i-kubai-download" class="size-[17px] shrink-0" aria-hidden="true" />
            <span>{{ t('festival.card.cta') }}</span>
          </button>
          <button type="button" class="btn-glass" :disabled="rendering" @click="sharePoster">
            <UIcon name="i-lucide-share-2" class="size-4 shrink-0" aria-hidden="true" />
            <span>{{ t('festival.card.shareBtn') }}</span>
          </button>
          <button v-if="signed" type="button" class="btn-glass" @click="copyShareLink">
            <UIcon name="i-kubai-copy" class="size-4 shrink-0" aria-hidden="true" />
            <span>{{ t('festival.card.copyLinkBtn') }}</span>
          </button>
          <RouterLink v-else :to="login" class="btn-glass">
            <UIcon name="i-kubai-sparkles" class="size-4 shrink-0" aria-hidden="true" />
            <span>{{ t('festival.card.signInPersonalQr') }}</span>
          </RouterLink>
        </div>

        <p v-if="statusNote" class="status-note" role="status">{{ statusNote }}</p>
      </div>

      <div class="poster-stage">
        <div class="canvas-shell">
          <canvas
            ref="canvasRef"
            width="900"
            height="1200"
            class="poster-canvas"
            :aria-label="cfg.title"
          />
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import QRCode from 'qrcode'
import { formatFestivalTime, money, type FestivalConfig } from '@/api/festival'
import { getAffiliateDetail } from '@/api/user'
import { registrationLink } from './promotion'
import { useClipboard } from '@/composables/useClipboard'

type PosterThemeId = 'emerald' | 'crimson' | 'midnight'

const props = defineProps<{
  cfg: FestivalConfig
  siteName: string
  signed: boolean
  canInvite: boolean
  login: string
  christmas: boolean
}>()

const { t, locale } = useI18n()
const { copyToClipboard } = useClipboard()

const canvasRef = ref<HTMLCanvasElement>()
const themeId = ref<PosterThemeId>(props.christmas ? 'emerald' : 'crimson')
const affCode = ref('')
const customWish = ref('')
const rendering = ref(false)
const statusNote = ref('')

const styles: { id: PosterThemeId; labelKey: string; swatch: string }[] = [
  { id: 'emerald', labelKey: 'festival.card.styleEmerald', swatch: 'linear-gradient(135deg,#094435,#d8a84a)' },
  { id: 'crimson', labelKey: 'festival.card.styleCrimson', swatch: 'linear-gradient(135deg,#9b1f22,#f0c56d)' },
  { id: 'midnight', labelKey: 'festival.card.styleMidnight', swatch: 'linear-gradient(135deg,#10264c,#c9dcf5)' },
]

const palettes: Record<
  PosterThemeId,
  {
    bgTop: string
    bgMid: string
    bgBot: string
    glow: string
    accent: string
    accentSoft: string
    badgeBg: string
    badgeText: string
    cardBg: string
    cardInk: string
    treeBack: string
    treeFront: string
  }
> = {
  emerald: {
    bgTop: '#041f18',
    bgMid: '#0a4334',
    bgBot: '#0e5b46',
    glow: 'rgba(246, 213, 122, 0.28)',
    accent: '#f6d57a',
    accentSoft: 'rgba(246, 213, 122, 0.24)',
    badgeBg: 'rgba(246, 213, 122, 0.16)',
    badgeText: '#fde8a8',
    cardBg: '#fffdf7',
    cardInk: '#123128',
    treeBack: '#083328',
    treeFront: '#0d4d3c',
  },
  crimson: {
    bgTop: '#3e0e16',
    bgMid: '#7d1920',
    bgBot: '#a52625',
    glow: 'rgba(255, 224, 150, 0.30)',
    accent: '#ffdf91',
    accentSoft: 'rgba(255, 223, 145, 0.26)',
    badgeBg: 'rgba(255, 223, 145, 0.16)',
    badgeText: '#fff0c4',
    cardBg: '#fffcf6',
    cardInk: '#4d1418',
    treeBack: '#5e121a',
    treeFront: '#881b21',
  },
  midnight: {
    bgTop: '#09142b',
    bgMid: '#132a52',
    bgBot: '#1c3e73',
    glow: 'rgba(182, 217, 255, 0.28)',
    accent: '#f7dc94',
    accentSoft: 'rgba(196, 223, 255, 0.25)',
    badgeBg: 'rgba(247, 220, 148, 0.16)',
    badgeText: '#f9e7b2',
    cardBg: '#ffffff',
    cardInk: '#102446',
    treeBack: '#0d1f3f',
    treeFront: '#173361',
  },
}

const defaultWish = computed(() =>
  props.christmas
    ? t('festival.card.defaultWishChristmas', { site: props.siteName })
    : t('festival.card.defaultWishCelebration', { site: props.siteName })
)

const activeWish = computed(() => customWish.value.trim() || defaultWish.value)

const shareUrl = computed(() => {
  if (affCode.value && props.cfg.invite) {
    return registrationLink(props.cfg, affCode.value)
  }
  const url = new URL('/christmas', location.origin)
  if (props.cfg.key) url.searchParams.set('key', props.cfg.key)
  return url.href
})

const perks = computed(() => {
  const list: string[] = []
  if (props.cfg.invite && props.cfg.rewards?.signup?.invitee > 0) {
    list.push(t('festival.card.perkSignup', { amount: props.cfg.rewards.signup.invitee.toFixed(2) }))
  }
  if (props.cfg.recharge && props.cfg.tiers?.length) {
    const maxPct = Math.max(...props.cfg.tiers.map((tier) => tier.bonus_percent))
    if (maxPct > 0) list.push(t('festival.card.perkTopup', { percent: maxPct }))
  }
  if (props.cfg.activities?.wheel?.enabled && props.cfg.activities.wheel.prizes?.length) {
    const maxPrize = Math.max(...props.cfg.activities.wheel.prizes.map((p) => p.reward_cents))
    if (maxPrize > 0) list.push(t('festival.card.perkWheel', { amount: money(maxPrize) }))
  }
  return list.slice(0, 3)
})

const periodShort = computed(() => {
  return (
    formatFestivalTime(props.cfg.starts_at, locale.value, true) +
    ' – ' +
    formatFestivalTime(props.cfg.ends_at, locale.value, true)
  )
})

function drawRoundedRect(
  ctx: CanvasRenderingContext2D,
  x: number,
  y: number,
  w: number,
  h: number,
  r: number
) {
  ctx.beginPath()
  ctx.moveTo(x + r, y)
  ctx.arcTo(x + w, y, x + w, y + h, r)
  ctx.arcTo(x + w, y + h, x, y + h, r)
  ctx.arcTo(x, y + h, x, y, r)
  ctx.arcTo(x, y, x + w, y, r)
  ctx.closePath()
}

function wrapLines(ctx: CanvasRenderingContext2D, text: string, maxWidth: number, maxLines: number): string[] {
  const chars = Array.from(text.replace(/\s+/g, ' ').trim())
  const lines: string[] = []
  let line = ''

  for (let i = 0; i < chars.length; i++) {
    const ch = chars[i]
    const next = line + ch
    if (ctx.measureText(next).width > maxWidth && line.length > 0) {
      // Break nicely at the last space for Latin text if available
      const lastSpace = line.lastIndexOf(' ')
      if (lastSpace > line.length * 0.45 && ch !== ' ') {
        lines.push(line.slice(0, lastSpace).trim())
        line = line.slice(lastSpace + 1) + ch
      } else {
        lines.push(line.trim())
        line = ch === ' ' ? '' : ch
      }
      if (lines.length >= maxLines) break
    } else {
      line = next
    }
  }
  if (line.trim() && lines.length < maxLines) {
    lines.push(line.trim())
  }
  if (lines.length === maxLines && chars.length > lines.join('').length + 2) {
    const last = lines[maxLines - 1]
    lines[maxLines - 1] = last.slice(0, Math.max(1, last.length - 1)) + '…'
  }
  return lines
}

function drawStar(ctx: CanvasRenderingContext2D, cx: number, cy: number, outerR: number, innerR: number, color: string) {
  ctx.save()
  ctx.fillStyle = color
  ctx.beginPath()
  for (let i = 0; i < 10; i++) {
    const angle = (Math.PI / 5) * i - Math.PI / 2
    const r = i % 2 === 0 ? outerR : innerR
    const x = cx + Math.cos(angle) * r
    const y = cy + Math.sin(angle) * r
    if (i === 0) ctx.moveTo(x, y)
    else ctx.lineTo(x, y)
  }
  ctx.closePath()
  ctx.fill()
  ctx.restore()
}

function drawPineTree(ctx: CanvasRenderingContext2D, cx: number, baseY: number, scale: number, color: string) {
  ctx.save()
  ctx.fillStyle = color
  const tiers = [
    { topY: -220, botY: -120, halfW: 54 },
    { topY: -155, botY: -55, halfW: 80 },
    { topY: -90, botY: 0, halfW: 108 },
  ]
  for (const tier of tiers) {
    ctx.beginPath()
    ctx.moveTo(cx, baseY + tier.topY * scale)
    ctx.lineTo(cx - tier.halfW * scale, baseY + tier.botY * scale)
    ctx.lineTo(cx + tier.halfW * scale, baseY + tier.botY * scale)
    ctx.closePath()
    ctx.fill()
  }
  ctx.restore()
}

let renderSeq = 0
async function renderPoster() {
  const canvas = canvasRef.value
  if (!canvas) return
  let ctx: CanvasRenderingContext2D | null = null
  try {
    ctx = canvas.getContext('2d')
  } catch {
    return
  }
  if (!ctx) return

  const seq = ++renderSeq
  rendering.value = true
  try {
    const W = 900
    const H = 1200
    const p = palettes[themeId.value]

    // Background sky gradient
    const bg = ctx.createLinearGradient(0, 0, W, H)
    bg.addColorStop(0, p.bgTop)
    bg.addColorStop(0.55, p.bgMid)
    bg.addColorStop(1, p.bgBot)
    ctx.fillStyle = bg
    ctx.fillRect(0, 0, W, H)

    // Warm festive radial glow
    const glow = ctx.createRadialGradient(W * 0.5, 250, 20, W * 0.5, 250, 440)
    glow.addColorStop(0, p.glow)
    glow.addColorStop(1, 'rgba(0,0,0,0)')
    ctx.fillStyle = glow
    ctx.fillRect(0, 0, W, H)

    // Subtle pine silhouettes behind lower half
    drawPineTree(ctx, 130, 825, 1.05, p.treeBack)
    drawPineTree(ctx, 785, 845, 1.15, p.treeBack)
    drawPineTree(ctx, 250, 860, 0.72, p.treeFront)
    drawPineTree(ctx, 660, 865, 0.78, p.treeFront)

    // Decorative snowfall dots & stars
    const flakes = [
      [110, 120, 4], [220, 95, 2.5], [340, 155, 3], [570, 110, 3.5], [715, 145, 4.5],
      [810, 220, 3], [92, 310, 3], [790, 385, 2.5], [140, 520, 3.5], [760, 540, 4],
      [285, 650, 2.5], [645, 630, 3], [165, 725, 3], [730, 710, 2.5],
    ]
    ctx.fillStyle = 'rgba(255,255,255,0.65)'
    for (const [fx, fy, fr] of flakes) {
      ctx.beginPath()
      ctx.arc(fx, fy, fr, 0, Math.PI * 2)
      ctx.fill()
    }
    drawStar(ctx, 162, 182, 13, 5, p.accent)
    drawStar(ctx, 742, 178, 16, 6.5, p.accent)
    drawStar(ctx, 450, 116, 20, 8, p.accent)

    // Outer double gold frame
    ctx.strokeStyle = p.accentSoft
    ctx.lineWidth = 3
    drawRoundedRect(ctx, 36, 36, W - 72, H - 72, 34)
    ctx.stroke()

    // Top badge pill
    const badgeText = (props.christmas ? t('festival.hero.christmasBadge') : t('festival.hero.celebrationBadge')).toUpperCase()
    ctx.font = '700 22px Inter, -apple-system, BlinkMacSystemFont, "PingFang SC", sans-serif'
    const badgeW = Math.min(540, ctx.measureText(badgeText).width + 64)
    ctx.fillStyle = p.badgeBg
    drawRoundedRect(ctx, (W - badgeW) / 2, 166, badgeW, 50, 25)
    ctx.fill()
    ctx.strokeStyle = p.accentSoft
    ctx.lineWidth = 1.5
    ctx.stroke()
    ctx.fillStyle = p.badgeText
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.fillText(badgeText, W / 2, 192)

    // Brand name
    ctx.fillStyle = '#fff9e8'
    ctx.font = '700 28px Inter, -apple-system, BlinkMacSystemFont, "PingFang SC", sans-serif'
    ctx.fillText(props.siteName || 'OpenMo', W / 2, 260)

    // Campaign Title (up to 2 lines)
    ctx.fillStyle = '#ffffff'
    ctx.font = '800 58px Inter, -apple-system, BlinkMacSystemFont, "PingFang SC", sans-serif'
    const titleLines = wrapLines(ctx, props.cfg.title || 'Christmas Holiday Gala', W - 150, 2)
    let cursorY = 345
    for (const line of titleLines) {
      ctx.fillText(line, W / 2, cursorY)
      cursorY += 70
    }

    // Custom Holiday Wish (up to 3 lines)
    ctx.fillStyle = 'rgba(255, 247, 226, 0.90)'
    ctx.font = '500 27px Inter, -apple-system, BlinkMacSystemFont, "PingFang SC", sans-serif'
    const wishLines = wrapLines(ctx, activeWish.value, W - 170, 3)
    cursorY += 12
    for (const line of wishLines) {
      ctx.fillText(line, W / 2, cursorY)
      cursorY += 42
    }

    // Highlight Perk Chips
    const activePerks = perks.value
    if (activePerks.length) {
      cursorY += 22
      ctx.font = '700 22px Inter, -apple-system, BlinkMacSystemFont, "PingFang SC", sans-serif'
      const chipPadX = 28
      const chipGap = 14
      const chipH = 50
      const widths = activePerks.map((label) => Math.min(360, ctx!.measureText(label).width + chipPadX * 2))
      const totalRowW = widths.reduce((sum, w) => sum + w, 0) + chipGap * (widths.length - 1)
      if (totalRowW <= W - 120) {
        let startX = (W - totalRowW) / 2
        for (let i = 0; i < activePerks.length; i++) {
          ctx.fillStyle = p.badgeBg
          drawRoundedRect(ctx, startX, cursorY, widths[i], chipH, 25)
          ctx.fill()
          ctx.strokeStyle = p.accentSoft
          ctx.lineWidth = 1.5
          ctx.stroke()
          ctx.fillStyle = p.accent
          ctx.fillText(activePerks[i], startX + widths[i] / 2, cursorY + chipH / 2 + 1)
          startX += widths[i] + chipGap
        }
      } else {
        for (let i = 0; i < activePerks.length; i++) {
          const w = widths[i]
          const x = (W - w) / 2
          const y = cursorY + i * (chipH + 10)
          ctx.fillStyle = p.badgeBg
          drawRoundedRect(ctx, x, y, w, chipH, 25)
          ctx.fill()
          ctx.strokeStyle = p.accentSoft
          ctx.lineWidth = 1.5
          ctx.stroke()
          ctx.fillStyle = p.accent
          ctx.fillText(activePerks[i], W / 2, y + chipH / 2 + 1)
        }
      }
    }

    // Bottom White QR Card
    const cardX = 84
    const cardY = 820
    const cardW = W - 168
    const cardH = 296
    ctx.save()
    ctx.shadowColor = 'rgba(0, 0, 0, 0.28)'
    ctx.shadowBlur = 32
    ctx.shadowOffsetY = 12
    ctx.fillStyle = p.cardBg
    drawRoundedRect(ctx, cardX, cardY, cardW, cardH, 28)
    ctx.fill()
    ctx.restore()

    // Generate QR code offscreen canvas and draw inside card
    const qrCanvas = document.createElement('canvas')
    await QRCode.toCanvas(qrCanvas, shareUrl.value, {
      width: 220,
      margin: 1,
      color: { dark: p.cardInk, light: '#ffffff' },
    })
    if (seq !== renderSeq) return
    ctx.drawImage(qrCanvas, cardX + 36, cardY + 38, 220, 220)

    // Right side of QR card: scan CTA + period + clean domain
    const textX = cardX + 290
    ctx.textAlign = 'left'
    ctx.fillStyle = p.cardInk
    ctx.font = '800 32px Inter, -apple-system, BlinkMacSystemFont, "PingFang SC", sans-serif'
    const scanLines = wrapLines(ctx, t('festival.card.scanToJoin'), cardW - 320, 2)
    let cardTextY = cardY + 92
    for (const line of scanLines) {
      ctx.fillText(line, textX, cardTextY)
      cardTextY += 42
    }

    ctx.fillStyle = '#5c6c64'
    ctx.font = '600 21px Inter, -apple-system, BlinkMacSystemFont, "PingFang SC", sans-serif'
    const periodLines = wrapLines(ctx, periodShort.value, cardW - 320, 2)
    cardTextY += 8
    for (const line of periodLines) {
      ctx.fillText(line, textX, cardTextY)
      cardTextY += 30
    }

    ctx.fillStyle = '#0c624a'
    ctx.font = '700 22px Inter, -apple-system, BlinkMacSystemFont, "PingFang SC", sans-serif'
    ctx.fillText(location.host || props.siteName, textX, cardY + cardH - 46)
  } catch {
    // Canvas or QR rendering is non-blocking in headless test environments.
  } finally {
    if (seq === renderSeq) rendering.value = false
  }
}

function canvasToBlob(): Promise<Blob | null> {
  return new Promise((resolve) => {
    const canvas = canvasRef.value
    if (!canvas || typeof canvas.toBlob !== 'function') {
      resolve(null)
      return
    }
    canvas.toBlob((blob) => resolve(blob), 'image/png')
  })
}

async function downloadPoster() {
  await renderPoster()
  const canvas = canvasRef.value
  if (!canvas) return
  const link = document.createElement('a')
  link.download = `${props.cfg.key || 'christmas'}-poster.png`
  link.href = canvas.toDataURL('image/png')
  link.click()
  statusNote.value = t('festival.card.downloaded')
}

async function sharePoster() {
  await renderPoster()
  const blob = await canvasToBlob()
  if (blob) {
    const file = new File([blob], `${props.cfg.key || 'christmas'}-poster.png`, { type: 'image/png' })
    const nav = navigator as Navigator & {
      canShare?: (data?: { files?: File[]; title?: string; text?: string; url?: string }) => boolean
    }
    if (typeof nav.share === 'function' && (!nav.canShare || nav.canShare({ files: [file] }))) {
      try {
        await nav.share({
          files: [file],
          title: props.cfg.title,
          text: activeWish.value,
          url: shareUrl.value,
        })
        statusNote.value = t('festival.card.shared')
        return
      } catch {
        // User cancelled or file share rejected; fall through to clipboard.
      }
    }
    if (typeof ClipboardItem !== 'undefined' && navigator.clipboard?.write) {
      try {
        await navigator.clipboard.write([new ClipboardItem({ 'image/png': blob })])
        statusNote.value = t('festival.card.copiedImage')
        return
      } catch {
        // Fall back to copying share link text.
      }
    }
  }
  await copyToClipboard(`${activeWish.value}\n${shareUrl.value}`, t('festival.card.copiedFallback'))
  statusNote.value = t('festival.card.copiedFallback')
}

async function copyShareLink() {
  await copyToClipboard(shareUrl.value, t('festival.invite.copiedLink'))
  statusNote.value = t('festival.invite.copiedLink')
}

async function loadAffiliateCode() {
  if (!props.signed || !props.canInvite) {
    affCode.value = ''
    return
  }
  try {
    const detail = await getAffiliateDetail()
    affCode.value = detail.aff_code || ''
  } catch {
    affCode.value = ''
  }
}

watch(
  [() => props.signed, () => props.canInvite, () => props.cfg.key],
  async () => {
    await loadAffiliateCode()
    await renderPoster()
  }
)

watch([themeId, customWish, locale, () => props.cfg.title, () => props.cfg.starts_at, () => props.cfg.ends_at], () => {
  void renderPoster()
})

onMounted(async () => {
  await loadAffiliateCode()
  await renderPoster()
})
</script>

<style scoped>
.poster-section {
  margin-top: 24px;
  padding: 28px 30px;
  border-radius: 24px;
  background: linear-gradient(135deg, #072f25 0%, #0d4b3c 55%, #125c48 100%);
  border: 1px solid rgba(245, 212, 122, 0.34);
  color: #fff7e2;
  box-shadow: 0 18px 44px rgba(5, 29, 23, 0.24);
  scroll-margin-top: 86px;
}

.poster-layout {
  display: grid;
  grid-template-columns: minmax(0, 1.15fr) minmax(240px, 320px);
  gap: 28px;
  align-items: center;
}

.poster-controls {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.poster-head {
  display: flex;
  align-items: flex-start;
  gap: 14px;
}

.poster-stamp {
  width: 44px;
  height: 44px;
  border-radius: 14px;
  background: rgba(245, 212, 122, 0.18);
  border: 1px solid rgba(245, 212, 122, 0.36);
  color: #f6d57a;
  display: grid;
  place-items: center;
  flex-shrink: 0;
}

.poster-head h2 {
  margin: 0;
  font-size: 22px;
  font-weight: 800;
  color: #fffaf0;
  line-height: 1.25;
}

.poster-desc {
  margin: 6px 0 0;
  font-size: 13.5px;
  line-height: 1.65;
  color: rgba(255, 247, 226, 0.84);
}

.qr-status {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  align-self: flex-start;
  padding: 6px 13px;
  border-radius: 99px;
  background: rgba(255, 255, 255, 0.1);
  border: 1px solid rgba(255, 255, 255, 0.2);
  font-size: 12.5px;
  font-weight: 600;
  color: #f9e6b2;
}

.qr-status.personal {
  background: rgba(246, 213, 122, 0.18);
  border-color: rgba(246, 213, 122, 0.45);
  color: #ffe89e;
}

.control-block {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.control-label {
  font-size: 12.5px;
  font-weight: 650;
  color: rgba(255, 244, 212, 0.86);
  letter-spacing: 0.3px;
}

.style-pills {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.style-pill {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 7px 14px;
  border-radius: 99px;
  border: 1px solid rgba(255, 255, 255, 0.22);
  background: rgba(255, 255, 255, 0.08);
  color: #fff6dc;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: border-color 0.15s, background 0.15s;
}

.style-pill i {
  width: 15px;
  height: 15px;
  border-radius: 50%;
  border: 1.5px solid rgba(255, 255, 255, 0.7);
}

.style-pill.active {
  border-color: #f6d57a;
  background: rgba(246, 213, 122, 0.2);
  color: #fffdf5;
}

textarea {
  width: 100%;
  padding: 10px 13px;
  border-radius: 12px;
  border: 1px solid rgba(255, 245, 214, 0.26);
  background: rgba(3, 24, 19, 0.46);
  color: #fffaf0;
  font: inherit;
  font-size: 13.5px;
  line-height: 1.55;
  resize: vertical;
  outline: none;
}

textarea::placeholder {
  color: rgba(255, 245, 214, 0.48);
}

textarea:focus {
  border-color: #f6d57a;
}

.poster-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 2px;
}

.btn-gold,
.btn-glass {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  min-height: 43px;
  padding: 9px 20px;
  border-radius: 99px;
  font-weight: 700;
  font-size: 14px;
  cursor: pointer;
  text-decoration: none;
  transition: transform 0.15s, filter 0.15s, background 0.15s;
}

.btn-gold {
  border: 0;
  background: linear-gradient(135deg, #f6d57a, #df9f32);
  color: #162e23;
  box-shadow: 0 10px 24px rgba(223, 159, 50, 0.34);
}

.btn-gold:enabled:hover {
  filter: brightness(1.06);
  transform: translateY(-1px);
}

.btn-glass {
  border: 1px solid rgba(255, 245, 214, 0.34);
  background: rgba(255, 255, 255, 0.1);
  color: #fff7e2;
}

.btn-glass:hover {
  background: rgba(255, 255, 255, 0.18);
}

button:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.status-note {
  margin: 0;
  font-size: 13px;
  font-weight: 600;
  color: #fde8a8;
}

.poster-stage {
  display: flex;
  justify-content: center;
}

.canvas-shell {
  width: 100%;
  max-width: 300px;
  border-radius: 20px;
  padding: 8px;
  background: rgba(255, 255, 255, 0.1);
  border: 1px solid rgba(246, 213, 122, 0.34);
  box-shadow: 0 20px 44px rgba(2, 16, 12, 0.42);
}

.poster-canvas {
  display: block;
  width: 100%;
  height: auto;
  border-radius: 14px;
}

@media (max-width: 820px) {
  .poster-section {
    padding: 20px;
  }
  .poster-layout {
    grid-template-columns: 1fr;
  }
  .canvas-shell {
    max-width: 260px;
  }
}
</style>
