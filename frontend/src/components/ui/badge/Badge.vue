<script setup lang="ts">
import { computed, type HTMLAttributes } from 'vue'
import UBadge from '@nuxt/ui/components/Badge.vue'
import { cn } from '@/lib/utils'
import type { BadgeVariant } from '.'

const props = withDefaults(
  defineProps<{
    variant?: BadgeVariant
    class?: HTMLAttributes['class']
  }>(),
  {
    variant: 'default',
  },
)

const badgeColor = computed<'primary' | 'neutral' | 'error'>(() => {
  switch (props.variant) {
    case 'destructive':
      return 'error'
    case 'secondary':
    case 'outline':
      return 'neutral'
    default:
      return 'primary'
  }
})

const badgeVariant = computed<'subtle' | 'outline'>(() =>
  props.variant === 'outline' ? 'outline' : 'subtle',
)
</script>

<template>
  <UBadge
    data-slot="badge"
    :color="badgeColor"
    :variant="badgeVariant"
    size="sm"
    :class="cn('font-medium', props.class)"
  >
    <slot />
  </UBadge>
</template>
