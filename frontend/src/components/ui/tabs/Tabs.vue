<script lang="ts">
let tabsIdCounter = 0
</script>

<script setup lang="ts">
import { computed, provide, ref, type HTMLAttributes } from 'vue'
import { cn } from '@/lib/utils'
import { TABS_CONTEXT_KEY } from '.'

const props = withDefaults(
  defineProps<{
    modelValue?: string | number
    defaultValue?: string | number
    activationMode?: 'automatic' | 'manual'
    class?: HTMLAttributes['class']
  }>(),
  {
    activationMode: 'automatic',
  },
)

const emits = defineEmits<{
  (e: 'update:modelValue', value: string | number): void
}>()

const internalValue = ref<string | number | undefined>(props.defaultValue)
const activeValue = computed(() =>
  props.modelValue !== undefined ? props.modelValue : internalValue.value,
)
const activationMode = computed(() => props.activationMode)
const baseId = `ui-tabs-${++tabsIdCounter}`

function selectTab(value: string | number) {
  internalValue.value = value
  emits('update:modelValue', value)
}

provide(TABS_CONTEXT_KEY, {
  activeValue,
  activationMode,
  selectTab,
  baseId,
})
</script>

<template>
  <div
    data-slot="tabs"
    :class="cn('flex flex-col gap-2', props.class)"
  >
    <slot :model-value="activeValue" />
  </div>
</template>
