<template>
  <UBadge
    :color="badgeColor"
    variant="subtle"
    size="sm"
    class="inline-flex items-center gap-1.5 font-medium"
  >
    <span
      class="size-1.5 shrink-0 rounded-full"
      :class="dotClass"
      aria-hidden="true"
    />
    <span>{{ label }}</span>
  </UBadge>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  status: string
  label: string
}>()

const badgeColor = computed<'success' | 'warning' | 'error' | 'primary' | 'neutral'>(() => {
  switch (props.status) {
    case 'active':
    case 'success':
      return 'success'
    case 'disabled':
    case 'inactive':
    case 'warning':
      return 'warning'
    case 'error':
    case 'danger':
      return 'error'
    case 'processing':
      return 'primary'
    default:
      return 'neutral'
  }
})

const dotClass = computed(() => {
  switch (badgeColor.value) {
    case 'success':
      return 'bg-success'
    case 'warning':
      return 'bg-warning'
    case 'error':
      return 'bg-error'
    case 'primary':
      return 'bg-primary animate-pulse motion-reduce:animate-none'
    default:
      return 'bg-dimmed'
  }
})
</script>
