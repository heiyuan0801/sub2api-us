<script setup lang="ts">
import { ref, type HTMLAttributes } from 'vue'
import { cn } from '@/lib/utils'

const props = defineProps<{
  class?: HTMLAttributes['class']
}>()

const listRef = ref<HTMLElement | null>(null)

function handleKeydown(event: KeyboardEvent) {
  const container = listRef.value
  if (!container) return
  const triggers = Array.from(
    container.querySelectorAll<HTMLButtonElement>('[role="tab"]:not([disabled])'),
  )
  if (!triggers.length) return
  const currentIndex = triggers.indexOf(document.activeElement as HTMLButtonElement)
  if (currentIndex < 0) return

  let nextIndex = -1
  if (event.key === 'ArrowRight' || event.key === 'ArrowDown') {
    nextIndex = (currentIndex + 1) % triggers.length
  } else if (event.key === 'ArrowLeft' || event.key === 'ArrowUp') {
    nextIndex = (currentIndex - 1 + triggers.length) % triggers.length
  } else if (event.key === 'Home') {
    nextIndex = 0
  } else if (event.key === 'End') {
    nextIndex = triggers.length - 1
  }

  if (nextIndex >= 0) {
    event.preventDefault()
    triggers[nextIndex]?.focus()
    if (triggers[nextIndex]?.dataset.activationMode !== 'manual') {
      triggers[nextIndex]?.click()
    }
  }
}
</script>

<template>
  <div
    ref="listRef"
    role="tablist"
    data-slot="tabs-list"
    :class="
      cn(
        'inline-flex h-9 w-fit items-center justify-center rounded-xl bg-elevated/95 p-1 text-muted ring-1 ring-default',
        props.class,
      )
    "
    @keydown="handleKeydown"
  >
    <slot />
  </div>
</template>
