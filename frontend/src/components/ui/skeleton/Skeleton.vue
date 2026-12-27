<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import USkeleton from '@nuxt/ui/components/Skeleton.vue'
import { cn } from '@/lib/utils'

const props = defineProps<{
  class?: HTMLAttributes['class']
}>()
</script>

<template>
  <USkeleton
    data-slot="skeleton"
    role="presentation"
    aria-hidden="true"
    :class="cn('rounded-md bg-elevated', props.class)"
  >
    <slot />
  </USkeleton>
</template>
