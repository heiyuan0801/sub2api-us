<template>
  <div class="s2a-date-range-picker relative inline-block" ref="containerRef">
    <ARangePicker
      :model-value="pickerModelValue"
      :popup-visible="isOpen"
      value-format="YYYY-MM-DD"
      format="YYYY-MM-DD"
      :allow-clear="false"
      :shortcuts="arcoShortcuts"
      shortcuts-position="left"
      :preview-shortcut="true"
      :show-confirm-btn="true"
      :clear-range-on-reselect="true"
      :disabled-date="isDateDisabled"
      :unmount-on-close="true"
      :trigger-props="triggerProps"
      @update:popup-visible="handlePopupVisibleChange"
      @select-shortcut="handleSelectShortcut"
      @ok="handleRangeApply"
    >
      <button
        type="button"
        :aria-expanded="isOpen"
        aria-haspopup="dialog"
        :class="['date-picker-trigger', isOpen && 'date-picker-trigger-open']"
      >
        <span class="date-picker-icon">
          <Icon name="calendar" size="sm" />
        </span>
        <span class="date-picker-value">
          {{ displayValue }}
        </span>
        <span class="date-picker-chevron">
          <Icon
            name="chevronDown"
            size="sm"
            :class="['transition-transform duration-200', isOpen && 'rotate-180']"
          />
        </span>
      </button>
    </ARangePicker>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { RangePicker as ARangePicker } from '@arco-design/web-vue/es/date-picker'
import '@arco-design/web-vue/es/date-picker/style/css.js'
import type { CalendarValue, ShortcutType } from '@arco-design/web-vue/es/date-picker/interface'
import Icon from '@/components/icons/Icon.vue'

interface DatePreset {
  labelKey: string
  value: string
  getRange: () => { start: string; end: string }
}

interface PresetShortcut extends ShortcutType {
  presetValue: string
}

interface Props {
  startDate: string
  endDate: string
}

interface Emits {
  (e: 'update:startDate', value: string): void
  (e: 'update:endDate', value: string): void
  (e: 'change', range: { startDate: string; endDate: string; preset: string | null }): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const { t, locale } = useI18n()

const isOpen = ref(false)
const containerRef = ref<HTMLElement | null>(null)
const activePreset = ref<string | null>(null)
const clockTick = ref(0)

const draftPreset = ref<{ start: string; end: string; preset: string } | null>(null)
let applyingShortcut = false

// Helper function to format date to YYYY-MM-DD using local timezone
const formatDateToString = (date: Date): string => {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

const today = () => formatDateToString(new Date())

// Tomorrow's date - used for max selectable date to handle timezone differences
// When user is in a timezone behind the server, "today" on server might be "tomorrow" locally
const tomorrow = () => {
  const d = new Date()
  d.setDate(d.getDate() + 1)
  return formatDateToString(d)
}

const presets: DatePreset[] = [
  {
    labelKey: 'dates.today',
    value: 'today',
    getRange: () => {
      const current = today()
      return { start: current, end: current }
    }
  },
  {
    labelKey: 'dates.yesterday',
    value: 'yesterday',
    getRange: () => {
      const d = new Date()
      d.setDate(d.getDate() - 1)
      const yesterday = formatDateToString(d)
      return { start: yesterday, end: yesterday }
    }
  },
  {
    labelKey: 'dates.last24Hours',
    value: 'last24Hours',
    getRange: () => {
      const end = new Date()
      const start = new Date(end.getTime() - 24 * 60 * 60 * 1000)
      return {
        start: formatDateToString(start),
        end: formatDateToString(end)
      }
    }
  },
  {
    labelKey: 'dates.last7Days',
    value: '7days',
    getRange: () => {
      const end = today()
      const d = new Date()
      d.setDate(d.getDate() - 6)
      return { start: formatDateToString(d), end }
    }
  },
  {
    labelKey: 'dates.last14Days',
    value: '14days',
    getRange: () => {
      const end = today()
      const d = new Date()
      d.setDate(d.getDate() - 13)
      return { start: formatDateToString(d), end }
    }
  },
  {
    labelKey: 'dates.last30Days',
    value: '30days',
    getRange: () => {
      const end = today()
      const d = new Date()
      d.setDate(d.getDate() - 29)
      return { start: formatDateToString(d), end }
    }
  },
  {
    labelKey: 'dates.thisMonth',
    value: 'thisMonth',
    getRange: () => {
      const now = new Date()
      const start = formatDateToString(new Date(now.getFullYear(), now.getMonth(), 1))
      return { start, end: today() }
    }
  },
  {
    labelKey: 'dates.lastMonth',
    value: 'lastMonth',
    getRange: () => {
      const now = new Date()
      const start = formatDateToString(new Date(now.getFullYear(), now.getMonth() - 1, 1))
      const end = formatDateToString(new Date(now.getFullYear(), now.getMonth(), 0))
      return { start, end }
    }
  }
]

const detectPreset = (start: string, end: string): string | null => {
  if (!start || !end) return null
  for (const preset of presets) {
    const range = preset.getRange()
    if (range.start === start && range.end === end) {
      return preset.value
    }
  }
  return null
}

const syncActivePreset = () => {
  // Keep explicit preset when dates still match it (e.g. thisMonth on the 1st of a month)
  if (activePreset.value) {
    const current = presets.find((p) => p.value === activePreset.value)
    if (current) {
      const range = current.getRange()
      if (range.start === props.startDate && range.end === props.endDate) {
        return
      }
    }
  }
  activePreset.value = detectPreset(props.startDate, props.endDate)
}

const pickerModelValue = computed<string[] | undefined>(() => {
  if (draftPreset.value) return [draftPreset.value.start, draftPreset.value.end]
  if (props.startDate && props.endDate) {
    return [props.startDate, props.endDate]
  }
  return undefined
})

const arcoShortcuts = computed<PresetShortcut[]>(() => {
  void clockTick.value
  return presets.map((preset) => ({
    label: t(preset.labelKey),
    presetValue: preset.value,
    value: () => {
      const range = preset.getRange()
      return [range.start, range.end]
    }
  }))
})

const isDateDisabled = (current: Date): boolean => {
  void clockTick.value
  return formatDateToString(current) > tomorrow()
}

const triggerProps = computed(() => ({
  clickToClose: true,
  autoFitPosition: true,
  updateAtScroll: true,
  contentClass: 's2a-date-range-popup'
}))

const formatDate = (dateStr: string): string => {
  const date = new Date(dateStr + 'T00:00:00')
  const dateLocale = locale.value === 'zh' ? 'zh-CN' : 'en-US'
  return date.toLocaleDateString(dateLocale, { month: 'short', day: 'numeric' })
}

const displayValue = computed(() => {
  void clockTick.value
  if (activePreset.value) {
    const preset = presets.find((p) => p.value === activePreset.value)
    if (preset) return t(preset.labelKey)
  }

  if (props.startDate && props.endDate) {
    if (props.startDate === props.endDate) {
      return formatDate(props.startDate)
    }
    return `${formatDate(props.startDate)} - ${formatDate(props.endDate)}`
  }

  return t('dates.selectDateRange')
})

const emitRange = (startDate: string, endDate: string, preset: string | null) => {
  activePreset.value = preset
  emit('update:startDate', startDate)
  emit('update:endDate', endDate)
  emit('change', { startDate, endDate, preset })
}

const handlePopupVisibleChange = (visible: boolean) => {
  if (!visible && applyingShortcut) return
  if (visible) {
    clockTick.value++
    syncActivePreset()
  } else {
    draftPreset.value = null
  }
  isOpen.value = visible
}

const handleSelectShortcut = (shortcut: ShortcutType) => {
  const presetValue = (shortcut as Partial<PresetShortcut>).presetValue ?? null
  const preset = presetValue ? presets.find((p) => p.value === presetValue) : undefined
  if (!preset) return

  const range = preset.getRange()
  // Arco confirms its shortcuts immediately. Keep its requested range as a
  // draft and submit only when the panel's confirmation button emits ok.
  applyingShortcut = true
  draftPreset.value = { ...range, preset: preset.value }
  void nextTick(() => { applyingShortcut = false })
}

const normalizeCalendarStr = (val: CalendarValue | undefined): string => {
  if (!val) return ''
  if (val instanceof Date) return formatDateToString(val)
  if (typeof val === 'number') return formatDateToString(new Date(val))
  return String(val)
}

const handleRangeApply = (
  value: (CalendarValue | undefined)[] | undefined,
  _date: (Date | undefined)[] | undefined,
  dateString: (string | undefined)[] | undefined
) => {
  const start = dateString?.[0] || normalizeCalendarStr(value?.[0])
  const end = dateString?.[1] || normalizeCalendarStr(value?.[1])
  if (!start || !end) return

  const draft = draftPreset.value
  const preset = draft && draft.start === start && draft.end === end ? draft.preset : detectPreset(start, end)
  emitRange(start, end, preset)
}

const handleEscape = (event: KeyboardEvent) => {
  if (event.key === 'Escape' && isOpen.value) {
    event.preventDefault()
    event.stopPropagation()
    handlePopupVisibleChange(false)
    containerRef.value?.querySelector('button')?.focus()
  }
}

watch(
  () => [props.startDate, props.endDate],
  () => {
    syncActivePreset()
  },
  { immediate: true }
)

onMounted(() => {
  document.addEventListener('keydown', handleEscape, true)
})

onUnmounted(() => {
  document.removeEventListener('keydown', handleEscape, true)
})
</script>

<style scoped>
@reference "../../style.css";
.date-picker-trigger {
  @apply flex h-[34px] items-center gap-2;
  @apply rounded-[var(--app-radius-md,6px)] border px-3 text-[13px];
  border-color: var(--app-border-subtle);
  background-color: var(--app-surface-card);
  color: var(--app-text-primary);
  @apply transition-colors duration-150;
  @apply cursor-pointer;
}

.date-picker-trigger:hover {
  border-color: var(--app-border-strong);
  background-color: var(--app-surface-subtle);
}

.date-picker-trigger:focus,
.date-picker-trigger-open {
  border-color: rgb(var(--primary-6));
  background-color: var(--app-surface-card);
  outline: none;
  box-shadow: 0 0 0 2px rgb(var(--primary-6) / 14%);
}

.date-picker-icon {
  color: var(--app-text-muted);
}

.date-picker-value {
  @apply font-medium tabular-nums;
}

.date-picker-chevron {
  color: var(--app-text-muted);
}
</style>

<style>
.s2a-date-range-popup .arco-picker-range-container {
  border-radius: var(--app-radius-lg, 8px);
  border: 1px solid var(--app-border-subtle);
  background-color: var(--app-surface-elevated);
  color: var(--app-text-primary);
  box-shadow: 0 8px 24px rgba(15, 23, 42, 0.14);
  overflow: hidden;
}

.dark .s2a-date-range-popup .arco-picker-range-container {
  box-shadow: 0 10px 28px rgba(0, 0, 0, 0.42);
}

.s2a-date-range-popup .arco-picker-shortcuts {
  border-color: var(--app-border-subtle);
  background-color: var(--app-surface-subtle);
  padding: 10px 8px;
  gap: 4px;
}

.s2a-date-range-popup .arco-picker-shortcuts .arco-btn {
  justify-content: flex-start;
  border-radius: var(--app-radius-md, 6px);
  color: var(--app-text-secondary);
  background-color: transparent;
  font-size: 12px;
  height: 28px;
  padding: 0 10px;
}

.s2a-date-range-popup .arco-picker-shortcuts .arco-btn:hover {
  background-color: var(--app-surface-card);
  color: rgb(var(--primary-6));
}

.s2a-date-range-popup .arco-picker-header,
.s2a-date-range-popup .arco-picker-footer,
.s2a-date-range-popup .arco-panel-date {
  border-color: var(--app-border-subtle);
}

.s2a-date-range-popup .arco-picker-cell-in-view .arco-picker-date-value {
  color: var(--app-text-primary);
}

.s2a-date-range-popup .arco-picker-cell-selected .arco-picker-date-value,
.s2a-date-range-popup .arco-picker-cell-range-start .arco-picker-date-value,
.s2a-date-range-popup .arco-picker-cell-range-end .arco-picker-date-value {
  background-color: rgb(var(--primary-6));
  color: #ffffff;
}

.s2a-date-range-popup .arco-picker-cell-in-range .arco-picker-date {
  background-color: rgba(var(--primary-6), 0.12);
}

.dark .s2a-date-range-popup .arco-picker-cell-in-range .arco-picker-date {
  background-color: rgba(var(--primary-6), 0.22);
}

/* Mobile responsiveness: prevent dual calendar + sidebar from overflowing 390px viewports */
@media (max-width: 767px) {
  .s2a-date-range-popup {
    max-width: calc(100vw - 16px);
  }

  .s2a-date-range-popup .arco-picker-range-container {
    flex-direction: column;
    max-width: calc(100vw - 16px);
  }

  .s2a-date-range-popup .arco-picker-shortcuts {
    display: flex;
    flex-direction: row;
    flex-wrap: wrap;
    width: 100%;
    border-right: 0;
    border-bottom: 1px solid var(--app-border-subtle);
    padding: 8px;
  }

  .s2a-date-range-popup .arco-picker-range-panel-wrapper {
    width: 100%;
    max-width: 100%;
    overflow-x: auto;
  }

  .s2a-date-range-popup .arco-picker-range-wrapper {
    flex-direction: column;
  }
}
</style>
