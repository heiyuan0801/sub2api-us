<template>
  <div class="space-y-4">
    <!-- Quick Amount Buttons -->
    <div>
      <label class="mb-2 block text-sm font-medium text-default">
        {{ t('payment.quickAmounts') }}
      </label>
      <div class="grid grid-cols-3 gap-x-3 gap-y-3.5 pt-2">
        <button
          v-for="amt in filteredAmounts"
          :key="amt"
          type="button"
          :class="[
            'relative rounded-lg border px-3 py-3 text-center font-medium tabular-nums shadow-none transition-colors',
            modelValue === amt
              ? 'border-primary bg-primary/8 text-primary ring-1 ring-inset ring-primary/30'
              : hasPromotion(amt)
                ? 'border-error/35 bg-default text-highlighted hover:border-error/60'
                : 'border-default bg-default text-highlighted hover:border-accented hover:bg-muted/40',
          ]"
          :data-testid="`quick-amount-${amt}`"
          @click="selectAmount(amt)"
        >
          <!-- 促销价签（单行）：仅命中档位或首充赠金的金额显示；红底白字、内圈点线、右侧圆孔、整体旋转 -->
          <span
            v-if="hasPromotion(amt)"
            class="pointer-events-none absolute -right-2 -top-3 z-10 rotate-12"
            data-testid="quick-amount-bonus-badge"
          >
            <span
              class="relative flex items-center gap-1 whitespace-nowrap rounded bg-red-600 py-0.5 pl-1.5 pr-1 text-[11px] font-extrabold leading-tight tracking-tight text-white shadow-none ring-2 ring-(--ui-bg) before:pointer-events-none before:absolute before:inset-[2px] before:rounded-sm before:border before:border-dotted before:border-white/70 dark:bg-red-500"
            >
              <span>{{ badgeText(amt) }}</span>
              <span class="h-1 w-1 shrink-0 rounded-full bg-white"></span>
            </span>
          </span>
          <span class="block">{{ amt }}</span>
          <!-- 配置了优惠阶梯或首充赠金时，所有按钮都显示第二行，保持高度一致 -->
          <span
            v-if="showSecondLine"
            :class="[
              'mt-0.5 block text-[11px] font-normal leading-tight tabular-nums',
              hasPromotion(amt) ? 'text-error' : 'text-muted',
            ]"
            data-testid="quick-amount-credited"
          >{{ secondLine(amt) }}</span>
        </button>
      </div>
    </div>

    <!-- Custom Amount Input -->
    <div>
      <label class="mb-2 block text-sm font-medium text-default">
        {{ t('payment.customAmount') }}
      </label>
      <div class="relative">
        <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-muted">
          $
        </span>
        <input
          type="text"
          inputmode="decimal"
          :value="customText"
          :placeholder="placeholderText"
          class="input w-full py-3 pl-8 pr-4 tabular-nums"
          @input="handleInput"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { RechargeBonusTier } from '@/types/payment'
import {
  formatRechargeBonusNumber,
  hasActiveFirstRechargeBonus as isFirstRechargeBonusActive,
  quoteRechargeBonus,
  type FirstRechargeBonusOption,
  type RechargeBonusMode,
} from '@/utils/rechargeBonus'
import { formatPaymentAmount } from './currency'

const props = withDefaults(defineProps<{
  amounts?: number[]
  modelValue: number | null
  min?: number
  max?: number
  /** 充值优惠阶梯（按 min_amount 升序）；为空时不显示价签与第二行 */
  bonusTiers?: RechargeBonusTier[]
  /** 阶梯模式：bonus 赠金 / discount 折扣 */
  bonusMode?: RechargeBonusMode
  /** 首充固定赠金配置（含当前用户资格） */
  firstRechargeBonus?: FirstRechargeBonusOption | null
  /** 充值倍率（1 支付币种 = multiplier USD），用于计算到账金额 */
  multiplier?: number
  /** 支付币种（折扣模式第二行实付金额的币种与精度） */
  currency?: string
}>(), {
  amounts: () => [10, 20, 50, 100, 200, 500, 1000, 2000, 5000],
  min: 0,
  max: 0,
  bonusTiers: () => [],
  bonusMode: 'bonus',
  firstRechargeBonus: null,
  multiplier: 1,
  currency: undefined,
})

const emit = defineEmits<{
  'update:modelValue': [value: number | null]
}>()

const { t } = useI18n()

const customText = ref('')

// 0 = no limit
const filteredAmounts = computed(() =>
  props.amounts.filter((a) => (props.min <= 0 || a >= props.min) && (props.max <= 0 || a <= props.max))
)

const hasActiveFirstRechargeBonus = computed(() => isFirstRechargeBonusActive(props.firstRechargeBonus))

const showSecondLine = computed(() => props.bonusTiers.length > 0 || hasActiveFirstRechargeBonus.value)

function currencyDigits(): number {
  if (!props.currency) return 2
  try {
    return new Intl.NumberFormat(undefined, { style: 'currency', currency: props.currency }).resolvedOptions().maximumFractionDigits ?? 2
  } catch {
    return 2
  }
}

function quoteFor(amt: number) {
  return quoteRechargeBonus(props.bonusTiers, amt, {
    multiplier: props.multiplier,
    mode: props.bonusMode,
    currencyDigits: currencyDigits(),
    firstRechargeBonus: props.firstRechargeBonus,
  })
}

function hasPromotion(amt: number): boolean {
  const quote = quoteFor(amt)
  return quote.percent > 0 || quote.firstRechargeBonus > 0
}

// 价签文案：赠金「+20%」、折扣「20% OFF」、首充按比例「+100%」、首充固定赠金「+$5」
function badgeText(amt: number): string {
  const quote = quoteFor(amt)
  const parts: string[] = []
  if (quote.percent > 0) {
    const percent = formatRechargeBonusNumber(quote.percent)
    parts.push(props.bonusMode === 'discount' ? `${percent}% OFF` : `+${percent}%`)
  }
  if (quote.firstRechargeBonus > 0) {
    if (quote.firstRechargeBonusPercent > 0) {
      parts.push(`+${formatRechargeBonusNumber(quote.firstRechargeBonusPercent)}%`)
    } else {
      parts.push(`+$${formatRechargeBonusNumber(quote.firstRechargeBonus)}`)
    }
  }
  return parts.join(' ')
}

function secondLine(amt: number): string {
  const quote = quoteFor(amt)
  if (props.bonusMode === 'discount' && quote.firstRechargeBonus <= 0) {
    return t('payment.rechargeBonus.payShort', { amount: formatPaymentAmount(quote.payBase, props.currency) })
  }
  return t('payment.rechargeBonus.creditedShort', { amount: '$' + quote.credited.toFixed(2) })
}

const placeholderText = computed(() => {
  if (props.min > 0 && props.max > 0) return `${props.min} - ${props.max}`
  if (props.min > 0) return `≥ ${props.min}`
  if (props.max > 0) return `≤ ${props.max}`
  return t('payment.enterAmount')
})

const AMOUNT_PATTERN = /^\d*(\.\d{0,2})?$/

function selectAmount(amt: number) {
  customText.value = String(amt)
  emit('update:modelValue', amt)
}

function handleInput(e: Event) {
  const input = e.target as HTMLInputElement
  const val = input.value
  if (!AMOUNT_PATTERN.test(val)) {
    input.value = customText.value
    return
  }
  customText.value = val
  if (val === '') {
    emit('update:modelValue', null)
    return
  }
  const num = parseFloat(val)
  if (!isNaN(num) && num > 0) {
    emit('update:modelValue', num)
  } else {
    emit('update:modelValue', null)
  }
}

watch(() => props.modelValue, (v) => {
  if (v !== null && String(v) !== customText.value) {
    customText.value = String(v)
  }
}, { immediate: true })
</script>
