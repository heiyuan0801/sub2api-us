<template>
  <label>{{ label }}
    <input
      type="number" :value="modelValue / scale" :min="min" :max="max" :step="step" required
      @input="update"
    />
  </label>
</template>

<script setup lang="ts">
const props = withDefaults(defineProps<{
  label: string
  modelValue: number
  scale?: number
  step?: number
  min?: number
  max?: number
}>(), { scale: 100, min: 0, max: 1000000, step: 0.01 })
const emit = defineEmits<{ 'update:modelValue': [amount: number] }>()
function update(event: Event) {
  const el = event.target as HTMLInputElement
  if (el.validity.valid) {
    emit('update:modelValue', props.scale === 100 ? Math.round(el.valueAsNumber * 100) : el.valueAsNumber)
  }
}
</script>
