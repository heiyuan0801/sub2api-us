<template>
  <div class="min-w-0" :class="compact ? 'w-32' : 'w-44'">
    <UPopover
      v-model:open="isOpen"
      :content="{ align: 'start', collisionPadding: 8 }"
      :ui="{ content: 'z-50 p-1.5 rounded-xl border border-default bg-default shadow-(--app-shadow-popover)' }"
    >
      <UButton
        ref="triggerRef"
        color="neutral"
        variant="outline"
        size="sm"
        class="monitor-dimension-trigger w-full"
        :aria-label="label"
        :aria-expanded="isOpen"
        :aria-controls="isOpen ? panelId : undefined"
        @keydown.esc.stop.prevent="closeAndRestoreFocus"
      >
        <span class="min-w-0 truncate">
          {{ t('channelMonitorV2.filters.labelValue', { label, value: selectionLabel }) }}
        </span>
        <template #trailing>
          <Icon name="chevronDown" size="sm" class="shrink-0 text-muted" aria-hidden="true" />
        </template>
      </UButton>

      <template #content>
        <fieldset
          :id="panelId"
          ref="panelRef"
          class="monitor-dimension-options"
          @keydown.esc.stop.prevent="closeAndRestoreFocus"
        >
          <legend class="sr-only">{{ label }}</legend>
          <UButton
            color="neutral"
            variant="ghost"
            size="xs"
            class="w-full justify-between"
            :aria-pressed="modelValue.length === 0"
            @click="emit('update:modelValue', [])"
          >
            <span class="truncate">{{ allLabel }}</span>
            <Icon v-if="modelValue.length === 0" name="check" size="sm" class="text-primary" aria-hidden="true" />
          </UButton>

          <UCheckbox
            v-for="option in options"
            :key="option.value"
            :model-value="modelValue.includes(option.value)"
            class="w-full rounded-lg px-2 py-1.5 transition-colors hover:bg-elevated"
            :ui="{ wrapper: 'min-w-0 flex-1', label: 'w-full cursor-pointer' }"
            @update:model-value="toggle(option.value)"
          >
            <template #label>
              <span class="flex items-center justify-between gap-3">
                <span class="min-w-0 truncate">{{ option.label }}</span>
                <small v-if="option.count != null" class="shrink-0 tabular-nums text-muted">
                  {{ formatCount(option.count) }}
                </small>
              </span>
            </template>
          </UCheckbox>
          <p v-if="options.length === 0" class="px-2 py-3 text-center text-xs text-muted">
            {{ t('channelMonitorV2.filters.empty') }}
          </p>
        </fieldset>
      </template>
    </UPopover>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { monitorIntlLocale } from '@/features/channel-monitor-v2/monitorFormat'

interface FilterOption {
  value: string
  label: string
  count?: number
}

const props = defineProps<{
  label: string
  allLabel: string
  modelValue: string[]
  options: FilterOption[]
  compact?: boolean
}>()
const emit = defineEmits<{ 'update:modelValue': [value: string[]] }>()
const { t, locale } = useI18n()

const panelId = useId()
const panelRef = ref<HTMLElement | null>(null)
const triggerRef = ref<{ $el?: HTMLElement } | null>(null)
const isOpen = ref(false)

const selectionLabel = computed(() => {
  if (props.modelValue.length === 0) return props.allLabel
  if (props.modelValue.length === 1) {
    return props.options.find((item) => item.value === props.modelValue[0])?.label || props.modelValue[0]
  }
  return t('channelMonitorV2.filters.selectedCount', { count: props.modelValue.length })
})

function toggle(value: string) {
  const selected = new Set(props.modelValue)
  if (selected.has(value)) selected.delete(value)
  else selected.add(value)
  emit('update:modelValue', [...selected])
}

function closeAndRestoreFocus() {
  if (!isOpen.value) return
  isOpen.value = false
  triggerRef.value?.$el?.focus()
}

function formatCount(value: number) {
  return Intl.NumberFormat(locale.value || monitorIntlLocale(), {
    notation: value >= 10000 ? 'compact' : 'standard',
  }).format(value)
}

watch(isOpen, async (open) => {
  if (!open) return
  await nextTick()
  panelRef.value?.querySelector('button')?.focus()
}, { flush: 'post' })
</script>

<style scoped>
.monitor-dimension-trigger {
  justify-content: space-between;
  gap: .25rem;
  padding-inline: .5rem;
}

.monitor-dimension-options {
  width: min(15rem, calc(100vw - 3rem));
  max-height: min(45dvh, 22rem);
  overflow-y: auto;
}
</style>
