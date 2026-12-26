<template>
  <UCard :ui="{ root: 'ring-1 ring-default bg-default shadow-none', body: 'p-4 sm:p-5' }">
    <div class="flex items-center justify-between gap-3">
      <p class="truncate text-[11px] font-medium uppercase tracking-[0.02em] text-muted">{{ title }}</p>
      <div
        v-if="icon"
        :class="['flex size-8 shrink-0 items-center justify-center rounded-lg ring-1 ring-inset ring-default', iconClass]"
      >
        <component :is="icon" class="size-4" aria-hidden="true" />
      </div>
    </div>
    <div class="mt-2.5 flex items-baseline justify-between gap-2">
      <p
        class="truncate text-xl font-semibold tracking-[-0.02em] text-highlighted tabular-nums sm:text-2xl"
        :title="String(formattedValue)"
      >
        {{ formattedValue }}
      </p>
      <UBadge
        v-if="change !== undefined"
        :color="trendColor"
        variant="subtle"
        size="xs"
        class="shrink-0 gap-0.5 tabular-nums"
      >
        <Icon
          v-if="changeType !== 'neutral'"
          name="arrowUp"
          size="xs"
          :class="changeType === 'down' && 'rotate-180'"
        />
        {{ formattedChange }}
      </UBadge>
    </div>
  </UCard>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { Component } from 'vue'
import UCard from '@nuxt/ui/components/Card.vue'
import Icon from '@/components/icons/Icon.vue'

type ChangeType = 'up' | 'down' | 'neutral'
type IconVariant = 'primary' | 'success' | 'warning' | 'danger'

interface Props {
  title: string
  value: number | string
  icon?: Component
  iconVariant?: IconVariant
  change?: number
  changeType?: ChangeType
  formatValue?: (value: number | string) => string
}

const props = withDefaults(defineProps<Props>(), {
  changeType: 'neutral',
  iconVariant: 'primary'
})

const formattedValue = computed(() => {
  if (props.formatValue) {
    return props.formatValue(props.value)
  }
  if (typeof props.value === 'number') {
    return props.value.toLocaleString()
  }
  return props.value
})

const formattedChange = computed(() => {
  if (props.change === undefined) return ''
  const absChange = Math.abs(props.change)
  return `${absChange}%`
})

const iconClass = computed(() => {
  const classes: Record<IconVariant, string> = {
    primary: 'bg-elevated/80 text-muted',
    success: 'bg-success/10 text-success',
    warning: 'bg-warning/10 text-warning',
    danger: 'bg-error/10 text-error'
  }
  return classes[props.iconVariant]
})

const trendColor = computed<'success' | 'error' | 'neutral'>(() => {
  const colors: Record<ChangeType, 'success' | 'error' | 'neutral'> = {
    up: 'success',
    down: 'error',
    neutral: 'neutral'
  }
  return colors[props.changeType]
})
</script>
