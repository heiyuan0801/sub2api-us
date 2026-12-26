<template>
  <div
    class="reward-wheel-stage relative mx-auto select-none"
    :style="{ width: `min(100%, ${size}px)` }"
  >
    <!-- Top Pointer Pin -->
    <div
      class="pointer-events-none absolute -top-2 left-1/2 z-20 -translate-x-1/2 drop-shadow-md"
      aria-hidden="true"
    >
      <svg width="28" height="32" viewBox="0 0 28 32" fill="none">
        <path
          d="M14 31L2.5 11.5C1.5 9.8 1.5 7.7 2.5 6C4.1 3.3 7.1 1.5 14 1.5C20.9 1.5 23.9 3.3 25.5 6C26.5 7.7 26.5 9.8 25.5 11.5L14 31Z"
          fill="#f59e0b"
          stroke="#ffffff"
          stroke-width="2.2"
        />
        <circle cx="14" cy="10" r="3.2" fill="#ffffff" />
      </svg>
    </div>

    <!-- Outer Bezel Ring -->
    <div
      class="relative aspect-square w-full rounded-full bg-gradient-to-b from-amber-400/90 via-amber-500/80 to-amber-700/90 p-2.5 shadow-lg ring-1 ring-amber-400/40 dark:from-amber-400/80 dark:via-amber-500/70 dark:to-amber-800/90"
    >
      <!-- Decorative Rim Dots -->
      <svg
        class="pointer-events-none absolute inset-0 h-full w-full"
        viewBox="0 0 260 260"
        aria-hidden="true"
      >
        <circle
          v-for="dot in rimDots"
          :key="dot.i"
          :cx="dot.x"
          :cy="dot.y"
          r="2.4"
          :fill="dot.alt ? '#fef3c7' : '#ffffff'"
          :class="spinning ? 'wheel-dot-pulse' : 'opacity-90'"
        />
      </svg>

      <!-- Rotating SVG Wheel -->
      <div
        class="reward-wheel-rotator relative h-full w-full overflow-hidden rounded-full bg-inverted shadow-inner ring-2 ring-white/80 dark:bg-elevated dark:ring-default"
        :class="{ 'is-spinning': spinning }"
        :style="{ transform: `rotate(${rotation}deg)` }"
      >
        <svg viewBox="0 0 200 200" class="h-full w-full" aria-hidden="true">
          <g v-for="slice in slices" :key="slice.index">
            <path
              :d="slice.path"
              :fill="slice.color"
              stroke="rgba(255,255,255,0.35)"
              stroke-width="1.2"
              :class="activeIndex === slice.index ? 'wheel-slice-active' : ''"
            />
            <g :transform="`rotate(${slice.midAngle} 100 100)`">
              <text
                x="100"
                :y="slice.labelY"
                text-anchor="middle"
                dominant-baseline="middle"
                fill="#ffffff"
                :font-size="slice.fontSize"
                font-weight="700"
                style="text-shadow: 0 1px 2px rgba(0, 0, 0, 0.4)"
              >
                {{ slice.primaryLabel }}
              </text>
              <text
                v-if="slice.secondaryLabel"
                x="100"
                :y="slice.subY"
                text-anchor="middle"
                dominant-baseline="middle"
                fill="rgba(255,255,255,0.86)"
                :font-size="slice.subFontSize"
                font-weight="500"
              >
                {{ slice.secondaryLabel }}
              </text>
            </g>
          </g>
        </svg>
      </div>

      <!-- Interactive Center Spin Hub -->
      <button
        v-if="interactive"
        type="button"
        class="absolute left-1/2 top-1/2 z-10 flex size-16 -translate-x-1/2 -translate-y-1/2 flex-col items-center justify-center rounded-full border-[3px] border-white bg-gradient-to-b from-amber-400 to-amber-600 text-xs font-bold tracking-wide text-white shadow-md transition-transform hover:scale-105 active:scale-95 disabled:cursor-not-allowed disabled:opacity-65 disabled:hover:scale-100 dark:border-slate-900"
        :disabled="disabled || spinning"
        :aria-label="spinAriaLabel"
        @click="$emit('spin')"
      >
        <Icon
          v-if="spinning"
          name="refresh"
          size="sm"
          :stroke-width="2.2"
          class="animate-spin"
        />
        <span v-else class="leading-none">{{ centerLabel }}</span>
      </button>
      <div
        v-else
        class="pointer-events-none absolute left-1/2 top-1/2 z-10 flex size-12 -translate-x-1/2 -translate-y-1/2 items-center justify-center rounded-full border-[3px] border-white bg-gradient-to-b from-amber-400 to-amber-600 text-white shadow-md dark:border-slate-900"
        aria-hidden="true"
      >
        <Icon name="sparkles" size="xs" :stroke-width="2.2" />
      </div>
    </div>
  </div>
</template>

<script lang="ts">
export interface WheelPrizeItem {
  name: string
  reward_cents: number
}

export const WHEEL_SLICE_COLORS = [
  '#059669', // emerald-600
  '#4f46e5', // indigo-600
  '#d97706', // amber-600
  '#e11d48', // rose-600
  '#0891b2', // cyan-600
  '#7c3aed', // violet-600
  '#0d9488', // teal-600
  '#ea580c', // orange-600
]
</script>

<script setup lang="ts">
import { computed } from 'vue'
import Icon from '@/components/icons/Icon.vue'

const props = withDefaults(
  defineProps<{
    prizes: WheelPrizeItem[]
    rotation?: number
    spinning?: boolean
    disabled?: boolean
    interactive?: boolean
    activeIndex?: number | null
    size?: number
    centerLabel?: string
    spinAriaLabel?: string
    noPrizeLabel?: string
  }>(),
  {
    rotation: 0,
    spinning: false,
    disabled: false,
    interactive: true,
    activeIndex: null,
    size: 256,
    centerLabel: 'SPIN',
    spinAriaLabel: 'Spin the wheel',
    noPrizeLabel: '—',
  }
)

defineEmits<{
  (e: 'spin'): void
}>()

const rimDots = computed(() => {
  const count = 16
  const cx = 130
  const cy = 130
  const r = 124
  return Array.from({ length: count }, (_, i) => {
    const rad = ((i * 360) / count - 90) * (Math.PI / 180)
    return {
      i,
      x: cx + r * Math.cos(rad),
      y: cy + r * Math.sin(rad),
      alt: i % 2 === 1,
    }
  })
})

function formatCompactUsd(cents: number): string {
  const dollars = cents / 100
  if (Number.isInteger(dollars)) return `$${dollars}`
  return `$${dollars.toFixed(2)}`
}

function polarToCartesian(cx: number, cy: number, r: number, angleDeg: number) {
  const rad = ((angleDeg - 90) * Math.PI) / 180
  return {
    x: cx + r * Math.cos(rad),
    y: cy + r * Math.sin(rad),
  }
}

const slices = computed(() => {
  const list = props.prizes
  const count = Math.max(list.length, 1)
  const sweep = 360 / count
  const cx = 100
  const cy = 100
  const r = 100
  const largeArc = sweep > 180 ? 1 : 0

  return list.map((prize, index) => {
    const startAngle = index * sweep
    const endAngle = (index + 1) * sweep
    const midAngle = startAngle + sweep / 2
    const start = polarToCartesian(cx, cy, r, startAngle)
    const end = polarToCartesian(cx, cy, r, endAngle)
    const path =
      count === 1
        ? `M ${cx} ${cy - r} A ${r} ${r} 0 1 1 ${cx - 0.01} ${cy - r} Z`
        : `M ${cx} ${cy} L ${start.x.toFixed(2)} ${start.y.toFixed(2)} A ${r} ${r} 0 ${largeArc} 1 ${end.x.toFixed(2)} ${end.y.toFixed(2)} Z`

    const isPositive = prize.reward_cents > 0
    const primaryLabel = isPositive ? formatCompactUsd(prize.reward_cents) : props.noPrizeLabel
    const trimmedName = (prize.name || '').trim()
    const secondaryLabel =
      count <= 6 && trimmedName && trimmedName !== primaryLabel
        ? trimmedName.length > 10
          ? `${trimmedName.slice(0, 9)}…`
          : trimmedName
        : ''

    const fontSize = count >= 9 ? 9.5 : count >= 7 ? 11 : primaryLabel.length >= 6 ? 11.5 : 13
    const subFontSize = count >= 6 ? 7 : 7.8

    return {
      index,
      path,
      midAngle,
      color: WHEEL_SLICE_COLORS[index % WHEEL_SLICE_COLORS.length],
      primaryLabel,
      secondaryLabel,
      labelY: secondaryLabel ? 36 : 40,
      subY: 50,
      fontSize,
      subFontSize,
    }
  })
})
</script>

<style scoped>
.reward-wheel-rotator {
  transition: transform 2.6s cubic-bezier(0.12, 0.78, 0.16, 1);
  will-change: transform;
}

.wheel-slice-active {
  filter: brightness(1.18);
}

.wheel-dot-pulse {
  animation: wheel-dot-blink 0.5s ease-in-out infinite alternate;
}

@keyframes wheel-dot-blink {
  from {
    opacity: 0.45;
  }
  to {
    opacity: 1;
  }
}

@media (prefers-reduced-motion: reduce) {
  .reward-wheel-rotator {
    transition: none;
  }
  .wheel-dot-pulse {
    animation: none;
  }
}
</style>
