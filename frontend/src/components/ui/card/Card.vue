<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import UCard from '@nuxt/ui/components/Card.vue'
import { cn } from '@/lib/utils'

const props = defineProps<{
  class?: HTMLAttributes['class']
}>()
</script>

<template>
  <UCard
    data-slot="card"
    variant="outline"
    :ui="{
      root: 'divide-y-0 rounded-xl border border-default bg-default text-highlighted ring-0 shadow-none',
      body: 'contents',
    }"
    :class="cn(props.class)"
  >
    <slot />
  </UCard>
</template>
