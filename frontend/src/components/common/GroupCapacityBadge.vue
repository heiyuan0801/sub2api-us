<template>
  <div class="flex flex-col gap-1">
    <!-- 并发槽位 -->
    <div class="flex items-center gap-1">
      <UBadge
        :color="capacityColor(concurrencyUsed, concurrencyMax)"
        variant="subtle"
        size="xs"
        class="gap-1 font-mono"
      >
        <UIcon name="i-kubai-grid" class="size-2.5 shrink-0" aria-hidden="true" />
        <span>{{ concurrencyUsed }}</span>
        <span class="opacity-50">/</span>
        <span>{{ concurrencyMax }}</span>
      </UBadge>
    </div>

    <!-- 会话数 -->
    <div v-if="sessionsMax > 0" class="flex items-center gap-1">
      <UBadge
        :color="capacityColor(sessionsUsed, sessionsMax)"
        variant="subtle"
        size="xs"
        class="gap-1 font-mono"
      >
        <UIcon name="i-kubai-users" class="size-2.5 shrink-0" aria-hidden="true" />
        <span>{{ sessionsUsed }}</span>
        <span class="opacity-50">/</span>
        <span>{{ sessionsMax }}</span>
      </UBadge>
    </div>

    <!-- RPM -->
    <div v-if="rpmMax > 0" class="flex items-center gap-1">
      <UBadge
        :color="capacityColor(rpmUsed, rpmMax)"
        variant="subtle"
        size="xs"
        class="gap-1 font-mono"
      >
        <UIcon name="i-kubai-clock" class="size-2.5 shrink-0" aria-hidden="true" />
        <span>{{ rpmUsed }}</span>
        <span class="opacity-50">/</span>
        <span>{{ rpmMax }}</span>
      </UBadge>
    </div>
  </div>
</template>

<script setup lang="ts">
interface Props {
  concurrencyUsed: number
  concurrencyMax: number
  sessionsUsed: number
  sessionsMax: number
  rpmUsed: number
  rpmMax: number
}

withDefaults(defineProps<Props>(), {
  concurrencyUsed: 0,
  concurrencyMax: 0,
  sessionsUsed: 0,
  sessionsMax: 0,
  rpmUsed: 0,
  rpmMax: 0
})

function capacityColor(used: number, max: number): 'error' | 'warning' | 'neutral' {
  if (max > 0 && used >= max) {
    return 'error'
  }
  if (used > 0) {
    return 'warning'
  }
  return 'neutral'
}
</script>
