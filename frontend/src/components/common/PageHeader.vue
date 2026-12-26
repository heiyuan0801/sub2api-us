<template>
  <header class="flex flex-col gap-3 border-b border-default pb-3 sm:flex-row sm:items-end sm:justify-between sm:pb-4">
    <div class="min-w-0 space-y-1">
      <div class="flex flex-wrap items-center gap-2.5">
        <h2 class="min-w-0 break-words text-xl font-semibold tracking-tight text-highlighted">
          {{ title }}
        </h2>
        <slot name="badge" />
      </div>
      <p v-if="description" class="text-[13px] leading-5 text-muted text-pretty">
        {{ description }}
      </p>
    </div>
    <div v-if="$slots.actions" class="flex shrink-0 flex-wrap items-center gap-2">
      <slot name="actions" />
    </div>
  </header>
</template>

<script setup lang="ts">
defineProps<{
  title: string
  description?: string
}>()
</script>
