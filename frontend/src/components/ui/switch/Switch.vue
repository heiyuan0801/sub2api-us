<script setup lang="ts">
import { computed, useAttrs, type HTMLAttributes } from 'vue'
import USwitch from '@nuxt/ui/components/Switch.vue'
import { cn } from '@/lib/utils'

defineOptions({ inheritAttrs: false })

const props = withDefaults(
  defineProps<{
    modelValue?: boolean
    defaultValue?: boolean
    disabled?: boolean
    size?: 'xs' | 'sm' | 'md' | 'lg' | 'xl'
    class?: HTMLAttributes['class']
  }>(),
  {
    modelValue: undefined,
    defaultValue: undefined,
    disabled: undefined,
    size: 'md',
  },
)

const emits = defineEmits<{
  (e: 'update:modelValue', payload: boolean): void
}>()

const attrs = useAttrs()

const isDisabled = computed(() => {
  if (props.disabled !== undefined) return props.disabled
  return Boolean(attrs.disabled) && attrs.disabled !== 'false'
})

const forwardedAttrs = computed<Record<string, unknown>>(() => {
  const out: Record<string, unknown> = {}
  for (const [key, value] of Object.entries(attrs)) {
    if (key !== 'disabled') out[key] = value
  }
  if (props.modelValue !== undefined) {
    out.modelValue = Boolean(props.modelValue)
  }
  if (props.defaultValue !== undefined) {
    out.defaultValue = Boolean(props.defaultValue)
  }
  return out
})

function handleChange(value: boolean | string | number) {
  emits('update:modelValue', Boolean(value))
}
</script>

<template>
  <USwitch
    data-slot="switch"
    v-bind="forwardedAttrs"
    color="primary"
    :size="size"
    :disabled="isDisabled"
    :class="cn(props.class)"
    @update:model-value="handleChange"
  />
</template>
