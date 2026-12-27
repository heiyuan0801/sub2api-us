<script setup lang="ts">
import { computed, inject, type HTMLAttributes } from 'vue'
import { cn } from '@/lib/utils'
import { TABS_CONTEXT_KEY } from '.'

const props = defineProps<{
  value: string | number
  disabled?: boolean
  class?: HTMLAttributes['class']
}>()

const ctx = inject(TABS_CONTEXT_KEY, null)
const isActive = computed(() => ctx?.activeValue.value === props.value)
const tabId = computed(() => `${ctx?.baseId ?? 'tabs'}-trigger-${String(props.value)}`)
const panelId = computed(() => `${ctx?.baseId ?? 'tabs'}-content-${String(props.value)}`)

function handleClick() {
  if (props.disabled) return
  ctx?.selectTab(props.value)
}
</script>

<template>
  <button
    :id="tabId"
    type="button"
    role="tab"
    data-slot="tabs-trigger"
    :data-state="isActive ? 'active' : 'inactive'"
    :data-activation-mode="ctx?.activationMode.value ?? 'automatic'"
    :aria-selected="isActive"
    :aria-controls="panelId"
    :tabindex="isActive ? 0 : -1"
    :disabled="disabled"
    :class="
      cn(
        'inline-flex flex-1 cursor-pointer items-center justify-center gap-1.5 rounded-lg px-3 py-1 text-sm font-medium whitespace-nowrap shadow-none transition-colors outline-none focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary disabled:pointer-events-none disabled:opacity-50',
        isActive
          ? 'bg-default text-highlighted ring-1 ring-accented/70'
          : 'text-muted hover:text-highlighted',
        props.class,
      )
    "
    @click="handleClick"
  >
    <slot />
  </button>
</template>
