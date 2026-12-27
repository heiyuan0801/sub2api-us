<template>
  <Teleport v-if="frame" defer :to="target">
    <slot />
  </Teleport>
  <div v-else v-bind="$attrs" class="page-navbar-inline">
    <slot />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useMediaQuery } from '@vueuse/core'
import { FRAME_TARGETS, NAVBAR_ACTIONS_QUERY, selector, useDashboardFrame } from './dashboardFrame'

defineOptions({ inheritAttrs: false })

const props = withDefaults(defineProps<{
  /** Keep the content in the navbar on every width (one or two icon buttons). */
  pinned?: boolean
}>(), { pinned: false })

const frame = useDashboardFrame()
const wide = useMediaQuery(NAVBAR_ACTIONS_QUERY)
const target = computed(() => selector(props.pinned || wide.value ? FRAME_TARGETS.actions : FRAME_TARGETS.toolbarEnd))
</script>

<style scoped>
.page-navbar-inline {
  position: relative;
  z-index: 20;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
}
</style>
