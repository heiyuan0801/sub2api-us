<template>
  <div class="mt-4 grid grid-cols-2 gap-2">
    <div
      class="rounded-xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)]/70 p-3"
    >
      <div
        class="flex items-center gap-1.5 text-[10px] font-semibold uppercase tracking-wider text-[var(--app-text-muted)]"
      >
        <Icon :name="primaryIcon" size="xs" />
        <span class="truncate">{{ primaryLabel }}</span>
      </div>
      <div
        class="mt-1.5 font-mono text-lg font-bold tabular-nums leading-none"
        :class="primaryToneClass || 'text-[var(--app-text-primary)]'"
      >
        {{ primaryValue }}<span
          v-if="showUnit(primaryValue, primaryUnit)"
          class="ml-0.5 text-xs font-normal text-[var(--app-text-muted)]"
        >{{ primaryUnit }}</span>
      </div>
    </div>
    <div
      class="rounded-xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)]/70 p-3"
    >
      <div
        class="flex items-center gap-1.5 text-[10px] font-semibold uppercase tracking-wider text-[var(--app-text-muted)]"
      >
        <Icon :name="secondaryIcon" size="xs" />
        <span class="truncate">{{ secondaryLabel }}</span>
      </div>
      <div
        class="mt-1.5 font-mono text-lg font-bold tabular-nums leading-none"
        :class="secondaryToneClass || 'text-[var(--app-text-primary)]'"
      >
        {{ secondaryValue }}<span
          v-if="showUnit(secondaryValue, secondaryUnit)"
          class="ml-0.5 text-xs font-normal text-[var(--app-text-muted)]"
        >{{ secondaryUnit }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import Icon from '@/components/icons/Icon.vue'

defineProps<{
  primaryLabel: string
  primaryValue: string
  primaryUnit: string
  primaryIcon: 'bolt' | 'globe' | 'clock' | 'link'
  primaryToneClass?: string
  secondaryLabel: string
  secondaryValue: string
  secondaryUnit: string
  secondaryIcon: 'bolt' | 'globe' | 'clock' | 'link'
  secondaryToneClass?: string
}>()

function showUnit(val: string, unit: string): boolean {
  return Boolean(unit) && val !== '-' && val !== ''
}
</script>
