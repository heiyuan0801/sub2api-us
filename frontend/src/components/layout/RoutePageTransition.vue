<template>
  <RouterView v-slot="{ Component, route: current }">
    <Transition
      name="page"
      :duration="PAGE_TRANSITION_MS"
      @leave="onInstantLeave"
    >
      <component :is="Component" :key="consolePageKey(current)" />
    </Transition>
  </RouterView>
</template>

<script setup lang="ts">
import { RouterView } from 'vue-router'
import { consolePageKey } from '@/utils/consoleShell'

const PREFERS_REDUCED_MOTION =
  typeof window !== 'undefined' && typeof window.matchMedia === 'function'
    ? window.matchMedia('(prefers-reduced-motion: reduce)').matches
    : false
const PAGE_TRANSITION_MS = PREFERS_REDUCED_MOTION ? { enter: 60, leave: 0 } : { enter: 105, leave: 0 }

function onInstantLeave(_el: Element, done: () => void): void {
  done()
}
</script>
