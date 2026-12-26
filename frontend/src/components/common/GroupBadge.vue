<template>
  <!-- Quiet token-driven badge: platform logo carries brand color, chips only flag state. -->
  <UBadge
    color="neutral"
    variant="soft"
    size="md"
    :class="[
      'min-w-0 gap-1.5 px-2 py-0.5 transition-colors',
      badgeClass,
      (displayTags?.length || customDisplayTags?.length) ? 'flex-wrap' : ''
    ]"
  >
    <!-- Platform logo -->
    <PlatformIcon v-if="platform" :platform="platform" size="sm" />
    <!-- Group name -->
    <span :class="truncate ? 'truncate' : 'min-w-0 whitespace-normal [overflow-wrap:anywhere]'">{{ name }}</span>
    <!-- Right side label -->
    <span v-if="showLabel" :class="labelClass">
      <template v-if="hasCustomRate">
        <span class="mr-0.5 line-through opacity-50">{{ rateMultiplier }}x</span>
        <span class="font-bold">{{ userRateMultiplier }}x</span>
      </template>
      <template v-else>
        {{ labelText }}
      </template>
    </span>
    <span v-if="hasPeakRate" :class="peakRateClass" :title="peakRateTitle">
      {{ peakRateText }}
    </span>
    <GroupDisplayTags :tags="displayTags" :custom-tags="customDisplayTags" />
  </UBadge>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { SubscriptionType, GroupPlatform } from '@/types'
import { useAppStore } from '@/stores/app'
import { formatPeakRateWindow, serverTimezoneLabel } from '@/utils/peak-rate'
import type { CustomGroupDisplayTag, GroupDisplayTag } from '@/constants/groupDisplayTags'
import GroupDisplayTags from './GroupDisplayTags.vue'
import PlatformIcon from './PlatformIcon.vue'

interface Props {
  name: string
  displayTags?: GroupDisplayTag[] | null
  customDisplayTags?: CustomGroupDisplayTag[] | null
  platform?: GroupPlatform
  subscriptionType?: SubscriptionType
  rateMultiplier?: number
  userRateMultiplier?: number | null
  peakRateEnabled?: boolean
  peakStart?: string
  peakEnd?: string
  peakRateMultiplier?: number
  showRate?: boolean
  truncate?: boolean
  daysRemaining?: number | null
  alwaysShowRate?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  subscriptionType: 'standard',
  showRate: true,
  truncate: true,
  daysRemaining: null,
  userRateMultiplier: null,
  peakRateEnabled: false,
  alwaysShowRate: false
})

const { t } = useI18n()

const isSubscription = computed(() => props.subscriptionType === 'subscription')

const hasCustomRate = computed(() => {
  return (
    props.userRateMultiplier !== null &&
    props.userRateMultiplier !== undefined &&
    props.rateMultiplier !== undefined &&
    props.userRateMultiplier !== props.rateMultiplier
  )
})

const appStore = useAppStore()

const hasPeakRate = computed(() => {
  return Boolean(props.showRate && props.peakRateEnabled && props.peakStart && props.peakEnd)
})

const peakRateText = computed(() => {
  return formatPeakRateWindow(
    {
      peak_rate_enabled: props.peakRateEnabled,
      peak_start: props.peakStart,
      peak_end: props.peakEnd,
      peak_rate_multiplier: props.peakRateMultiplier
    },
    serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset)
  )
})

const peakRateTitle = computed(() => {
  return t('common.peakRateTooltip', { window: peakRateText.value })
})

const showLabel = computed(() => {
  if (!props.showRate) return false
  if (isSubscription.value) return true
  return props.rateMultiplier !== undefined || hasCustomRate.value
})

const labelText = computed(() => {
  const rateLabel = props.rateMultiplier !== undefined ? `${props.rateMultiplier}x` : ''
  if (isSubscription.value && !props.alwaysShowRate) {
    if (props.daysRemaining !== null && props.daysRemaining !== undefined) {
      if (props.daysRemaining <= 0) {
        return t('admin.users.expired')
      }
      return t('admin.users.daysRemaining', { days: props.daysRemaining })
    }
    return t('groups.subscription')
  }
  return rateLabel
})

const labelClass = computed(() => {
  const base = 'px-1.5 py-0.5 rounded-sm text-[10px] font-semibold whitespace-nowrap shrink-0 tabular-nums'

  if (!isSubscription.value) {
    return `${base} bg-accented/60 text-default`
  }

  if (props.daysRemaining !== null && props.daysRemaining !== undefined) {
    if (props.daysRemaining <= 0 || props.daysRemaining <= 3) {
      return `${base} bg-error/15 text-error`
    }
    if (props.daysRemaining <= 7) {
      return `${base} bg-warning/15 text-warning`
    }
  }

  return `${base} bg-primary/10 text-primary-700 dark:text-primary-300`
})

const peakRateClass = computed(() => {
  return 'px-1.5 py-0.5 rounded-sm text-[10px] font-semibold whitespace-nowrap shrink-0 tabular-nums bg-warning/15 text-warning'
})

const badgeClass = computed(() => {
  return isSubscription.value ? 'bg-elevated text-highlighted ring ring-inset ring-default' : 'bg-elevated/70 text-default'
})
</script>
