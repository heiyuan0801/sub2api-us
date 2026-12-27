<script setup lang="ts">
import { computed, useAttrs, useTemplateRef, type HTMLAttributes } from 'vue'
import UInput from '@nuxt/ui/components/Input.vue'
import { cn } from '@/lib/utils'

defineOptions({ inheritAttrs: false })

const props = defineProps<{
  defaultValue?: string | number
  modelValue?: string | number
  disabled?: boolean
  readonly?: boolean
  placeholder?: string
  class?: HTMLAttributes['class']
}>()

const emits = defineEmits<{
  (e: 'update:modelValue', payload: string | number): void
}>()

const attrs = useAttrs()
const nuxtInputRef = useTemplateRef<{ inputRef?: HTMLInputElement | null }>('nuxtInputRef')

const WRAPPER_CLASS_RE =
  /^(?:[a-z0-9-]+:)*!?-?(?:m[trblxy]?|w|min-w|max-w|flex|grow|shrink|basis|col-span|row-span|self|order|justify-self)-/

const parsedClass = computed(() => {
  const tokens = cn(props.class).split(/\s+/).filter(Boolean)
  let hasInputErrorClass = false
  const rootTokens: string[] = []
  const baseTokens: string[] = []

  for (const token of tokens) {
    if (token === 'input') continue
    if (token === 'input-error') {
      hasInputErrorClass = true
      continue
    }
    if (WRAPPER_CLASS_RE.test(token)) {
      rootTokens.push(token)
    } else {
      baseTokens.push(token)
    }
  }

  return {
    hasInputErrorClass,
    rootClass: rootTokens.join(' '),
    baseClass: baseTokens.join(' '),
  }
})

const showError = computed(
  () =>
    attrs['aria-invalid'] === true ||
    attrs['aria-invalid'] === 'true' ||
    parsedClass.value.hasInputErrorClass,
)

const inputBindings = computed<Record<string, unknown>>(() => {
  const result: Record<string, unknown> = { ...attrs }
  if (props.modelValue !== undefined) {
    result.modelValue = props.modelValue
  }
  if (props.defaultValue !== undefined) {
    result.defaultValue = props.defaultValue
  }
  if (props.readonly !== undefined) {
    result.readonly = props.readonly || undefined
  }
  if (attrs['aria-invalid'] === undefined && showError.value) {
    result['aria-invalid'] = 'true'
  }
  return result
})

function handleUpdate(value: unknown) {
  if (typeof value === 'number' || typeof value === 'string') {
    emits('update:modelValue', value)
    return
  }
  emits('update:modelValue', value == null ? '' : String(value))
}

defineExpose({
  inputRef: computed(() => nuxtInputRef.value?.inputRef ?? null),
})
</script>

<template>
  <UInput
    ref="nuxtInputRef"
    data-slot="input"
    v-bind="inputBindings"
    :disabled="disabled"
    :placeholder="placeholder"
    :color="showError ? 'error' : 'primary'"
    :highlight="showError"
    variant="outline"
    size="md"
    :ui="{
      root: cn('w-full', parsedClass.rootClass),
      base: cn('rounded-lg shadow-none', parsedClass.baseClass),
    }"
    @update:model-value="handleUpdate"
  >
    <template v-if="$slots.leading" #leading="slotProps">
      <slot name="leading" v-bind="slotProps" />
    </template>
    <template v-if="$slots.default" #default="slotProps">
      <slot v-bind="slotProps" />
    </template>
    <template v-if="$slots.trailing" #trailing="slotProps">
      <slot name="trailing" v-bind="slotProps" />
    </template>
  </UInput>
</template>
