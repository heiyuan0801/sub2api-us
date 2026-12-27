<template>
  <div class="plaza-filters" data-testid="plaza-filters">
    <div class="plaza-toolbar">
      <div class="plaza-search">
        <SearchInput
          :model-value="search"
          :placeholder="t('modelPlaza.filters.searchPlaceholder')"
          :aria-label="t('modelPlaza.filters.modelLabel')"
          :debounce-ms="0"
          control-size="lg"
          class="plaza-search-input-wrap"
          @update:model-value="$emit('update:search', $event)"
        />
      </div>
      <Select
        :model-value="groupId"
        :options="groupSelectOptions"
        :aria-label="t('modelPlaza.filters.groupLabel')"
        class="plaza-select"
        @update:model-value="onGroupChange"
      />
      <Select
        :model-value="rate"
        :options="rateSelectOptions"
        :aria-label="t('modelPlaza.filters.rateLabel')"
        class="plaza-select plaza-select-rate"
        @update:model-value="onRateChange"
      />
      <UButton
        type="button"
        color="neutral"
        variant="outline"
        icon="i-kubai-download"
        :disabled="!canExportCsv"
        :title="t('publicSite.models.exportCsv')"
        :aria-label="t('publicSite.models.exportCsvLabel')"
        class="plaza-export-btn max-md:min-h-11"
        data-testid="plaza-export-csv"
        @click="$emit('exportCsv')"
      >
        <span class="hidden sm:inline">{{ t('publicSite.models.exportCsv') }}</span>
      </UButton>
      <UButton
        v-if="hasActiveFilters"
        type="button"
        color="neutral"
        variant="outline"
        icon="i-kubai-rotate-ccw"
        class="plaza-reset-btn max-md:min-h-11"
        data-testid="plaza-reset-filters"
        @click="$emit('reset')"
      >
        {{ t('modelPlaza.filters.resetFilters') }}
      </UButton>
    </div>

    <div
      ref="segWrapRef"
      v-bind="segFadeAttrs"
      :style="segFadeMaskStyle"
      class="plaza-seg-wrap"
    >
      <div
        class="plaza-seg"
        role="radiogroup"
        :aria-label="t('modelPlaza.filters.platformLabel')"
      >
        <button
          v-for="p in platformChoices"
          :key="`platform-${p}`"
          type="button"
          role="radio"
          class="plaza-seg-item"
          :aria-checked="platform === p"
          :class="{ 'plaza-seg-item--relaxed': p !== 'all' && !platformMatchesCurrent(p) }"
          @click="onPlatformClick(p)"
        >
          <PlatformIcon v-if="p !== 'all'" :platform="p as GroupPlatform" size="xs" />
          {{ p === 'all' ? t('modelPlaza.filters.all') : platformLabel(p) }}
        </button>
      </div>
    </div>

    <!-- Group Quick-Filter Strip: visible whenever 2+ groups match the active platform -->
    <div
      v-if="visibleQuickGroups.length >= 2"
      ref="groupWrapRef"
      v-bind="groupFadeAttrs"
      :style="groupFadeMaskStyle"
      class="plaza-group-nav-wrap"
    >
      <div
        class="plaza-group-nav"
        role="group"
        data-testid="group-navigation"
        :aria-label="t('modelPlaza.filters.groupLabel')"
      >
        <button
          type="button"
          class="plaza-group-pill"
          :aria-pressed="groupId === 'all'"
          @click="onGroupChange('all')"
        >
          <span>{{ t('modelPlaza.filters.allGroups') }}</span>
          <span class="plaza-group-pill-count">{{ visibleQuickGroups.length }}</span>
        </button>
        <button
          v-for="g in visibleQuickGroups"
          :key="`quick-group-${g.id}`"
          type="button"
          class="plaza-group-pill"
          :aria-pressed="groupId === g.id"
          @click="onQuickGroupClick(g.id)"
        >
          <PlatformIcon :platform="g.platform as GroupPlatform" size="xs" />
          <span class="plaza-group-pill-name">{{ g.name.trim() }}</span>
          <span class="plaza-group-pill-rate">{{ g.rate }}x</span>
          <span class="plaza-group-pill-count">{{ g.modelCount }}</span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useScrollFadeMask } from '@/composables/useScrollFadeMask'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import SearchInput from '@/components/common/SearchInput.vue'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import { useAppStore } from '@/stores/app'
import { platformLabel } from '@/utils/platformColors'
import type { GroupPlatform } from '@/types'

export interface PlazaFilterGroupOption {
  id: number
  name: string
  platform: string
  /** Concrete model platforms inside this group (used for composite groups). */
  platforms?: string[]
  rate: number
  modelCount: number
}

const props = withDefaults(defineProps<{
  /** 数据中出现的平台(去重排序后)。 */
  platforms: string[]
  /** 全量分组(含平台、生效倍率与模型数),点击冲突维度时自动放宽其他维为 all。 */
  groups: PlazaFilterGroupOption[]
  /** 全量生效倍率去重升序。 */
  rates: number[]
  platform: string
  groupId: number | 'all'
  rate: number | 'all'
  /** 模型名搜索词(纯前端过滤)。 */
  search: string
  /** 当前是否有可导出的模型行。 */
  canExportCsv?: boolean
}>(), {
  canExportCsv: false,
})

const emit = defineEmits<{
  'update:platform': [value: string]
  'update:groupId': [value: number | 'all']
  'update:rate': [value: number | 'all']
  'update:search': [value: string]
  exportCsv: []
  reset: []
}>()

const { t } = useI18n()
function tryUseAppStore() {
  try {
    return useAppStore()
  } catch {
    return null
  }
}
const appStore = tryUseAppStore()

const segWrapRef = ref<HTMLElement | null>(null)
const {
  fadeAttrs: segFadeAttrs,
  fadeMaskStyle: segFadeMaskStyle,
  scrollActiveIntoView: scrollActivePlatformIntoView,
  update: updateSegFade,
} = useScrollFadeMask(segWrapRef)

const groupWrapRef = ref<HTMLElement | null>(null)
const {
  fadeAttrs: groupFadeAttrs,
  fadeMaskStyle: groupFadeMaskStyle,
  scrollActiveIntoView: scrollActiveGroupIntoView,
  update: updateGroupFade,
} = useScrollFadeMask(groupWrapRef)

const platformChoices = computed(() => ['all', ...props.platforms])

function groupSupportsPlatform(g: PlazaFilterGroupOption, p: string): boolean {
  if (p === 'all') return true
  if (g.platform === p) return true
  return Boolean(g.platforms?.includes(p))
}

const visibleQuickGroups = computed(() =>
  props.groups.filter((g) => groupSupportsPlatform(g, props.platform))
)

watch(
  () => props.platform,
  () => {
    void scrollActivePlatformIntoView('[role="radio"][aria-checked="true"]')
    void nextTick(updateGroupFade)
  },
  { immediate: true, flush: 'post' }
)

watch(
  () => props.groupId,
  () => {
    void scrollActiveGroupIntoView('[aria-pressed="true"]')
  },
  { flush: 'post' }
)

watch(platformChoices, () => {
  void nextTick(updateSegFade)
})

watch(visibleQuickGroups, () => {
  void nextTick(updateGroupFade)
})

const hasActiveFilters = computed(
  () =>
    props.platform !== 'all' ||
    props.groupId !== 'all' ||
    props.rate !== 'all' ||
    props.search.trim() !== ''
)

const groupSelectOptions = computed<SelectOption[]>(() => [
  { value: 'all', label: t('modelPlaza.filters.allGroups') },
  ...props.groups.map((g) => ({
    value: g.id,
    label: g.name.trim()
  }))
])

const rateSelectOptions = computed<SelectOption[]>(() => [
  { value: 'all', label: t('modelPlaza.filters.allRates') },
  ...props.rates.map((r) => ({
    value: r,
    label: `${r}x`
  }))
])

function platformMatchesCurrent(p: string): boolean {
  return props.groups.some(
    (g) =>
      groupSupportsPlatform(g, p) &&
      (props.groupId === 'all' || g.id === props.groupId) &&
      (props.rate === 'all' || g.rate === props.rate)
  )
}

function notifyRelaxed() {
  appStore?.showInfo(t('modelPlaza.filters.autoRelaxedHint'))
}

function onPlatformClick(p: string) {
  emit('update:platform', p)
  if (p === 'all') return
  let relaxed = false
  if (props.groupId !== 'all') {
    const selectedGroup = props.groups.find((g) => g.id === props.groupId)
    if (selectedGroup && !groupSupportsPlatform(selectedGroup, p)) {
      emit('update:groupId', 'all')
      relaxed = true
    }
  }
  if (props.rate !== 'all') {
    const hasMatchWithRate = props.groups.some(
      (g) => groupSupportsPlatform(g, p) && g.rate === props.rate
    )
    if (!hasMatchWithRate) {
      emit('update:rate', 'all')
      relaxed = true
    }
  }
  if (relaxed) notifyRelaxed()
}

function onGroupChange(value: string | number | boolean | null) {
  const nextGroupId = value === 'all' || value === null ? 'all' : Number(value)
  emit('update:groupId', nextGroupId)
  if (nextGroupId === 'all') return
  const target = props.groups.find((g) => g.id === nextGroupId)
  if (!target) return
  let relaxed = false
  if (props.platform !== 'all' && !groupSupportsPlatform(target, props.platform)) {
    emit('update:platform', 'all')
    relaxed = true
  }
  if (props.rate !== 'all' && target.rate !== props.rate) {
    emit('update:rate', 'all')
    relaxed = true
  }
  if (relaxed) notifyRelaxed()
}

function onQuickGroupClick(id: number) {
  onGroupChange(props.groupId === id ? 'all' : id)
}

function onRateChange(value: string | number | boolean | null) {
  const nextRate = value === 'all' || value === null ? 'all' : Number(value)
  emit('update:rate', nextRate)
  if (nextRate === 'all') return
  let relaxed = false
  if (props.groupId !== 'all') {
    const selectedGroup = props.groups.find((g) => g.id === props.groupId)
    if (selectedGroup && selectedGroup.rate !== nextRate) {
      emit('update:groupId', 'all')
      relaxed = true
    }
  }
  if (props.platform !== 'all') {
    const hasMatchWithPlatform = props.groups.some(
      (g) => g.rate === nextRate && groupSupportsPlatform(g, props.platform)
    )
    if (!hasMatchWithPlatform) {
      emit('update:platform', 'all')
      relaxed = true
    }
  }
  if (relaxed) notifyRelaxed()
}
</script>

<style scoped>
.plaza-filters {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-width: 0;
}

.plaza-toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: stretch;
}

.plaza-search {
  flex: 1 1 220px;
  min-width: 0;
}

.plaza-select {
  flex: 0 1 200px;
  min-width: 156px;
}

.plaza-select-rate {
  flex: 0 1 140px;
  min-width: 112px;
}

.plaza-export-btn,
.plaza-reset-btn {
  flex: 0 0 auto;
  justify-content: center;
}

.plaza-seg-wrap {
  min-width: 0;
  overflow-x: auto;
  scrollbar-width: none;
  -webkit-overflow-scrolling: touch;
}

.plaza-seg-wrap::-webkit-scrollbar {
  display: none;
}

.plaza-seg {
  display: inline-flex;
  min-width: 100%;
  min-height: 36px;
  padding: 2px 0 0;
  border-bottom: 1px solid var(--signal-line, var(--ui-border));
  gap: 6px;
}

.plaza-seg-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 34px;
  margin-bottom: -1px;
  padding: 0 12px;
  border: 0;
  border-bottom: 2px solid transparent;
  border-radius: 0;
  background: transparent;
  color: var(--signal-muted, var(--ui-text-muted));
  font-size: 13px;
  font-weight: 500;
  line-height: 18px;
  white-space: nowrap;
  cursor: pointer;
  transition: color 140ms ease, border-color 140ms ease, opacity 140ms ease;
}

@media (hover: hover) and (pointer: fine) {
  .plaza-seg-item:hover {
    color: var(--signal-text, var(--ui-text-highlighted));
  }
}

.plaza-seg-item--relaxed {
  opacity: 0.72;
}

.plaza-seg-item[aria-checked='true'] {
  border-bottom-color: var(--signal-accent, var(--ui-primary));
  color: var(--signal-text, var(--ui-text-highlighted));
  opacity: 1;
}

.plaza-group-nav-wrap {
  min-width: 0;
  overflow-x: auto;
  scrollbar-width: none;
  -webkit-overflow-scrolling: touch;
}

.plaza-group-nav-wrap::-webkit-scrollbar {
  display: none;
}

.plaza-group-nav {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.plaza-group-pill {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 6px;
  min-height: 30px;
  padding: 4px 10px;
  border: 1px solid var(--signal-line, var(--ui-border));
  border-radius: 999px;
  background: var(--signal-surface, var(--ui-bg));
  color: var(--signal-text, var(--ui-text));
  font-size: 12.5px;
  font-weight: 500;
  line-height: 18px;
  white-space: nowrap;
  cursor: pointer;
  transition: border-color 140ms ease, background-color 140ms ease, color 140ms ease;
}

@media (hover: hover) and (pointer: fine) {
  .plaza-group-pill:hover {
    border-color: var(--signal-control-line, var(--ui-border-accented));
    background: var(--signal-hover, var(--ui-bg-elevated));
  }
}

.plaza-group-pill[aria-pressed='true'] {
  border-color: var(--signal-accent, var(--ui-primary));
  background: var(--signal-accent-soft, color-mix(in oklab, var(--ui-primary) 10%, transparent));
  color: var(--signal-accent, var(--ui-primary));
}

.plaza-group-pill-name {
  max-width: 200px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.plaza-group-pill-rate {
  padding: 0 6px;
  border-radius: 999px;
  background: var(--signal-raised, var(--ui-bg-muted));
  color: var(--signal-text, var(--ui-text-highlighted));
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 11px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  line-height: 18px;
}

.plaza-group-pill[aria-pressed='true'] .plaza-group-pill-rate {
  background: var(--signal-accent, var(--ui-primary));
  color: var(--signal-on-accent, var(--ui-text-inverted));
}

.plaza-group-pill-count {
  font-size: 11px;
  color: var(--signal-muted, var(--ui-text-muted));
  font-variant-numeric: tabular-nums;
}

.plaza-group-pill[aria-pressed='true'] .plaza-group-pill-count {
  color: var(--signal-accent, var(--ui-primary));
}

@media (max-width: 767px) {
  .plaza-toolbar {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  }

  .plaza-search,
  .plaza-reset-btn {
    grid-column: 1 / -1;
  }

  .plaza-export-btn {
    grid-column: 1 / -1;
  }

  .plaza-search :deep(input) {
    min-height: 44px;
  }

  .plaza-select,
  .plaza-select-rate {
    min-width: 0;
  }

  .plaza-seg-item {
    min-height: 44px;
  }

  .plaza-group-nav {
    flex-wrap: nowrap;
  }

  .plaza-group-pill {
    min-height: 36px;
  }
}
</style>
