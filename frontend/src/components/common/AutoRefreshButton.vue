<template>
  <div class="relative" ref="dropdownRef">
    <UButton
      color="neutral"
      variant="outline"
      size="xs"
      class="gap-1.5 tabular-nums"
      :title="t('common.autoRefresh.title')"
      @click="showDropdown = !showDropdown"
    >
      <UIcon
        name="i-kubai-rotate-cw"
        class="size-3.5 shrink-0"
        :class="enabled ? 'animate-spin' : ''"
        aria-hidden="true"
      />
      <span>
        {{ enabled
          ? t('common.autoRefresh.countdown', { seconds: countdown })
          : t('common.autoRefresh.title')
        }}
      </span>
    </UButton>

    <div
      v-if="showDropdown"
      class="absolute right-0 z-20 mt-1.5 w-44 rounded-xl border border-default bg-default p-1 shadow-(--app-shadow-popover)"
    >
      <button
        type="button"
        @click="$emit('update:enabled', !enabled)"
        class="flex w-full items-center justify-between rounded-lg px-2.5 py-1.5 text-sm text-default transition-colors hover:bg-elevated hover:text-highlighted"
      >
        <span>{{ t('common.autoRefresh.enable') }}</span>
        <UIcon v-if="enabled" name="i-kubai-check" class="size-4 text-primary" aria-hidden="true" />
      </button>
      <div class="my-1 border-t border-default"></div>
      <button
        v-for="sec in intervals"
        :key="sec"
        type="button"
        @click="$emit('update:interval', sec)"
        class="flex w-full items-center justify-between rounded-lg px-2.5 py-1.5 text-sm text-default tabular-nums transition-colors hover:bg-elevated hover:text-highlighted"
      >
        <span>{{ t('common.autoRefresh.seconds', { n: sec }) }}</span>
        <UIcon v-if="intervalSeconds === sec" name="i-kubai-check" class="size-4 text-primary" aria-hidden="true" />
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'

defineProps<{
  enabled: boolean
  intervalSeconds: number
  countdown: number
  intervals: readonly number[]
}>()

defineEmits<{
  (e: 'update:enabled', value: boolean): void
  (e: 'update:interval', value: number): void
}>()

const { t } = useI18n()
const showDropdown = ref(false)
const dropdownRef = ref<HTMLElement | null>(null)

function handleClickOutside(event: MouseEvent) {
  if (dropdownRef.value && !dropdownRef.value.contains(event.target as Node)) {
    showDropdown.value = false
  }
}

onMounted(() => document.addEventListener('click', handleClickOutside))
onBeforeUnmount(() => document.removeEventListener('click', handleClickOutside))
</script>
