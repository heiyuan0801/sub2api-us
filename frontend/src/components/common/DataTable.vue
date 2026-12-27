<template>
  <div v-if="!isDesktopViewport" class="space-y-3">
    <template v-if="loading">
      <div v-for="i in 5" :key="i" class="rounded-lg bg-default p-4 ring ring-default">
        <div class="space-y-3">
          <div v-for="column in dataColumns" :key="column.key" class="flex justify-between">
            <div class="h-4 w-20 animate-pulse rounded-sm bg-elevated"></div>
            <div class="h-4 w-32 animate-pulse rounded-sm bg-elevated"></div>
          </div>
          <div v-if="hasActionsColumn" class="border-t border-default pt-3">
            <div class="h-8 w-full animate-pulse rounded-sm bg-elevated"></div>
          </div>
        </div>
      </div>
    </template>

    <template v-else-if="!data || data.length === 0">
      <div class="rounded-lg bg-default px-4 py-12 text-center ring ring-default">
        <slot name="empty">
          <div class="flex flex-col items-center gap-2">
            <UIcon name="i-kubai-inbox" class="size-8 text-dimmed" />
            <p class="text-sm text-muted">{{ t('empty.noData') }}</p>
          </div>
        </slot>
      </div>
    </template>

    <template v-else>
      <div
        v-if="sortableColumns.length > 0 || selectable"
        class="flex flex-wrap items-center justify-between gap-2 px-0.5"
        data-test="mobile-list-toolbar"
      >
        <div v-if="sortableColumns.length > 0" class="flex min-w-0 flex-1 items-center gap-2" data-test="mobile-sort-bar">
          <UIcon name="i-kubai-arrow-up-down" class="size-3.5 shrink-0 text-muted" aria-hidden="true" />
          <Select
            class="flex-1 min-w-0 max-w-44"
            :model-value="sortKey || ''"
            :options="mobileSortOptions"
            :placeholder="t('common.selectOption')"
            @change="onMobileSortSelect"
          />
          <UButton
            color="neutral"
            variant="outline"
            square
            class="shrink-0 justify-center max-md:h-11 max-md:w-11"
            :icon="sortOrder === 'desc' ? 'i-kubai-arrow-down' : 'i-kubai-arrow-up'"
            :disabled="!sortKey"
            :title="sortOrder === 'asc' ? t('common.sortAscending') : t('common.sortDescending')"
            :aria-label="sortOrder === 'asc' ? t('common.sortAscending') : t('common.sortDescending')"
            data-test="mobile-sort-direction"
            @click="toggleMobileSortDirection"
          />
        </div>
        <UCheckbox
          v-if="selectable"
          class="ml-auto shrink-0"
          :label="t('common.selectAll')"
          :model-value="headerCheckboxState"
          data-test="select-all-mobile"
          @update:model-value="toggleAllVisible(!!$event)"
        />
      </div>
      <div
        v-for="(row, index) in sortedData"
        :key="resolveRowKey(row, index)"
        data-mobile-card=""
        :data-selected="selectable && isRowSelected(row, index) ? 'true' : undefined"
        class="rounded-xl bg-default p-4 ring ring-default transition-colors sm:rounded-lg"
        :class="{
          'cursor-pointer': clickableRows,
          'bg-elevated/50 ring-accented': selectable && isRowSelected(row, index)
        }"
        @click="clickableRows && emit('rowClick', row)"
      >
        <slot
          name="mobile-card"
          :row="row"
          :index="index"
          :selected="selectable ? isRowSelected(row, index) : false"
          :set-selected="(val: boolean) => toggleRowSelection(row, index, val)"
          :aria-label="getRowSelectionLabel(row, index)"
        >
          <div class="space-y-3">
            <div v-if="selectable" class="flex justify-end">
              <UCheckbox
                :model-value="isRowSelected(row, index)"
                :aria-label="getRowSelectionLabel(row, index)"
                data-test="select-row"
                @click.stop
                @update:model-value="toggleRowSelection(row, index, !!$event)"
              />
            </div>
            <div
              v-for="column in visibleMobileColumns(row, index)"
              :key="column.key"
              :data-field="column.key"
              class="flex min-w-0 items-start justify-between gap-4"
            >
              <span class="shrink-0 whitespace-nowrap text-xs font-medium text-muted">
                {{ column.label }}
              </span>
              <div class="min-w-0 max-w-full wrap-anywhere text-right text-sm text-default">
                <slot :name="`cell-${column.key}`" :row="row" :value="row[column.key]" :expanded="actionsExpanded">
                  {{ column.formatter ? column.formatter(row[column.key], row) : row[column.key] }}
                </slot>
              </div>
            </div>
            <div v-if="hiddenMobileColumnCount > 0" class="pt-1">
              <UButton
                color="neutral"
                variant="ghost"
                size="sm"
                block
                class="min-h-11 justify-center text-xs text-muted"
                :trailing-icon="isMobileCardExpanded(row, index) ? 'i-kubai-chevron-up' : 'i-kubai-chevron-down'"
                :aria-expanded="isMobileCardExpanded(row, index) ? 'true' : 'false'"
                data-test="mobile-card-toggle-more"
                @click.stop="toggleMobileCardExpanded(row, index)"
              >
                {{ isMobileCardExpanded(row, index) ? t('common.collapse') : `${t('common.expand')} (+${hiddenMobileColumnCount})` }}
              </UButton>
            </div>
            <div v-if="hasActionsColumn" class="border-t border-default pt-3">
              <slot name="cell-actions" :row="row" :value="row['actions']" :expanded="actionsExpanded"></slot>
            </div>
          </div>
        </slot>
      </div>
    </template>
  </div>

  <!-- Desktop: Nuxt UI table (TanStack). Sorting, selection and windowing stay in this component. -->
  <UTable
    v-else
    ref="tableRef"
    :data="tableRows"
    :columns="tableColumns"
    :loading="loading"
    :get-row-id="getTableRowId"
    :row-selection="rowSelectionState"
    :sorting="sortingState"
    :sorting-options="{ manualSorting: true }"
    :watch-options="{ deep: false }"
    :meta="tableMeta"
    :ui="tableUi"
    data-data-table=""
    :data-clickable="clickableRows || undefined"
    :data-hidden-start="hiddenAtStart || undefined"
    :data-hidden-end="hiddenAtEnd || undefined"
    :style="pinOffsetStyle"
    @click="onTableClick"
  >
    <template v-if="selectable" #__select-header>
      <UCheckbox
        :model-value="headerCheckboxState"
        :aria-label="t('common.selectAll')"
        data-test="select-all"
        @update:model-value="toggleAllVisible(!!$event)"
      />
    </template>
    <template v-if="selectable" #__select-cell="{ row }">
      <div v-if="row.original.skeleton" class="size-4 animate-pulse rounded-sm bg-elevated"></div>
      <UCheckbox
        v-else
        :model-value="isRowSelected(row.original.row, row.original.index)"
        :aria-label="getRowSelectionLabel(row.original.row, row.original.index)"
        data-test="select-row"
        @click.stop
        @update:model-value="toggleRowSelection(row.original.row, row.original.index, !!$event)"
      />
    </template>
    <template v-for="column in columns" :key="`header-${column.key}`" #[`${column.key}-header`]>
      <div :class="['flex items-center', getHeaderContentAlignmentClass(column)]">
        <UButton
          v-if="column.sortable"
          color="neutral"
          variant="ghost"
          size="xs"
          :icon="getSortIcon(column.key)"
          :class="['data-table-sort whitespace-nowrap text-[length:inherit] leading-[inherit] font-semibold text-highlighted', getSortButtonClass(column)]"
          :ui="{
            base: 'gap-1 px-1.5 py-1',
            leadingIcon: sortKey === column.key ? 'size-3.5 text-highlighted' : 'size-3.5 text-dimmed'
          }"
          :data-sort="getColumnAriaSort(column.key)"
          @click="handleSort(column.key)"
        >
          <slot :name="`header-${column.key}`" :column="column" :sort-key="sortKey" :sort-order="sortOrder">
            {{ column.label }}
          </slot>
        </UButton>
        <slot v-else :name="`header-${column.key}`" :column="column" :sort-key="sortKey" :sort-order="sortOrder">
          <span>{{ column.label }}</span>
        </slot>
      </div>
    </template>

    <template v-for="column in columns" :key="`cell-${column.key}`" #[`${column.key}-cell`]="{ row }">
      <div v-if="row.original.skeleton" class="h-4 w-3/4 min-w-8 animate-pulse rounded-sm bg-elevated"></div>
      <slot
        v-else
        :name="`cell-${column.key}`"
        :row="row.original.row"
        :value="row.original.row[column.key]"
        :expanded="actionsExpanded"
      >
        {{ column.formatter
          ? column.formatter(row.original.row[column.key], row.original.row)
          : row.original.row[column.key] }}
      </slot>
    </template>

    <template #empty>
      <slot name="empty">
        <div class="flex flex-col items-center gap-2">
          <UIcon name="i-kubai-inbox" class="size-8 text-dimmed" />
          <p class="text-sm text-muted">{{ t('empty.noData') }}</p>
        </div>
      </slot>
    </template>

    <template v-if="virtualPaddingTop > 0 && !loading" #body-top>
      <tr aria-hidden="true">
        <td :colspan="tableColumnCount" :style="{ height: virtualPaddingTop + 'px', padding: 0, border: 'none' }"></td>
      </tr>
    </template>
    <template v-if="virtualPaddingBottom > 0 && !loading" #body-bottom>
      <tr aria-hidden="true">
        <td :colspan="tableColumnCount" :style="{ height: virtualPaddingBottom + 'px', padding: 0, border: 'none' }"></td>
      </tr>
    </template>
  </UTable>
</template>

<script setup lang="ts">
import { computed, ref, onMounted, onUnmounted, watch, nextTick } from 'vue'
import type { TableColumn } from '@nuxt/ui'
import { useVirtualizer, observeElementRect as observeElementRectDefault } from '@tanstack/vue-virtual'
import { useI18n } from 'vue-i18n'
import type { Column } from './types'
import Select, { type SelectOption } from './Select.vue'

const { t } = useI18n()

const desktopViewportQuery = '(min-width: 768px)'
const isDesktopViewport = ref(
  typeof window === 'undefined' ? true : window.matchMedia(desktopViewportQuery).matches
)

const emit = defineEmits<{
  sort: [key: string, order: 'asc' | 'desc']
  rowClick: [row: any]
  'update:selectedKeys': [keys: Array<string | number>]
  selectionChange: [keys: Array<string | number>]
}>()

const tableRef = ref<{ $el?: HTMLElement } | null>(null)
const tableWrapperRef = computed<HTMLElement | null>(() => tableRef.value?.$el ?? null)
const isScrollable = ref(false)

const estimatedViewportHeight = () => {
  if (typeof window === 'undefined') return 600
  return Math.max(window.innerHeight - 320, 400)
}

const observeElementRectNonZero = (
  instance: any,
  cb: (rect: { width: number; height: number }) => void
) => observeElementRectDefault(instance, (rect) => {
  if (rect.height > 0) cb(rect)
})

const hiddenAtStart = ref(false)
const hiddenAtEnd = ref(false)
let lastScrollLeft = -1
let scrollEdgeFrame = 0

const updateScrollEdges = () => {
  const el = tableWrapperRef.value
  if (!el) return
  lastScrollLeft = el.scrollLeft
  hiddenAtStart.value = lastScrollLeft > 0
  hiddenAtEnd.value = lastScrollLeft + el.clientWidth < el.scrollWidth - 1
}

const handleTableScroll = () => {
  const el = tableWrapperRef.value
  if (!el) return
  if (el.scrollLeft === lastScrollLeft) return
  if (typeof window === 'undefined' || typeof requestAnimationFrame !== 'function') {
    updateScrollEdges()
    return
  }
  if (scrollEdgeFrame) return
  scrollEdgeFrame = requestAnimationFrame(() => {
    scrollEdgeFrame = 0
    updateScrollEdges()
  })
}

const checkScrollable = () => {
  if (tableWrapperRef.value) {
    isScrollable.value = tableWrapperRef.value.scrollWidth - tableWrapperRef.value.clientWidth > 1
    updateScrollEdges()
    syncPinOffset()
  }
}

let resizeObserver: ResizeObserver | null = null
let resizeHandler: (() => void) | null = null
let desktopViewportMediaQuery: MediaQueryList | null = null
let desktopViewportListener: ((event: MediaQueryListEvent) => void) | null = null
let scrollTrackedEl: HTMLElement | null = null
let scrollStateFrame = 0

const refreshScrollState = () => {
  if (typeof window === 'undefined' || scrollStateFrame) return
  scrollStateFrame = requestAnimationFrame(() => {
    scrollStateFrame = 0
    checkScrollable()
  })
}

const detachDesktopTableTracking = () => {
  if (typeof window === 'undefined') return
  resizeObserver?.disconnect()
  resizeObserver = null
  if (resizeHandler) {
    window.removeEventListener('resize', resizeHandler)
    resizeHandler = null
  }
  scrollTrackedEl?.removeEventListener('scroll', handleTableScroll)
  scrollTrackedEl = null
  lastScrollLeft = -1
  if (scrollEdgeFrame) {
    cancelAnimationFrame(scrollEdgeFrame)
    scrollEdgeFrame = 0
  }
  if (scrollStateFrame) {
    cancelAnimationFrame(scrollStateFrame)
    scrollStateFrame = 0
  }
}

const attachDesktopTableTracking = () => {
  if (typeof window === 'undefined') return
  checkScrollable()
  scrollTrackedEl = tableWrapperRef.value
  scrollTrackedEl?.addEventListener('scroll', handleTableScroll, { passive: true })
  if (tableWrapperRef.value && typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(() => {
      refreshScrollState()
    })
    resizeObserver.observe(tableWrapperRef.value)
  } else {
    resizeHandler = () => {
      refreshScrollState()
    }
    window.addEventListener('resize', resizeHandler)
  }
}

onMounted(() => {
  if (typeof window !== 'undefined') {
    desktopViewportMediaQuery = window.matchMedia(desktopViewportQuery)
    isDesktopViewport.value = desktopViewportMediaQuery.matches
    desktopViewportListener = (event: MediaQueryListEvent) => {
      isDesktopViewport.value = event.matches
    }
    if (typeof desktopViewportMediaQuery.addEventListener === 'function') {
      desktopViewportMediaQuery.addEventListener('change', desktopViewportListener)
    } else {
      desktopViewportMediaQuery.addListener(desktopViewportListener)
    }
  }
})

onUnmounted(() => {
  detachDesktopTableTracking()
  if (desktopViewportMediaQuery && desktopViewportListener) {
    if (typeof desktopViewportMediaQuery.removeEventListener === 'function') {
      desktopViewportMediaQuery.removeEventListener('change', desktopViewportListener)
    } else {
      desktopViewportMediaQuery.removeListener(desktopViewportListener)
    }
    desktopViewportListener = null
  }
  desktopViewportMediaQuery = null
})

interface Props {
  columns: Column[]
  data: any[]
  loading?: boolean
  stickyFirstColumn?: boolean
  stickyActionsColumn?: boolean
  expandableActions?: boolean
  actionsCount?: number
  rowKey?: string | ((row: any) => string | number)
  defaultSortKey?: string
  defaultSortOrder?: 'asc' | 'desc'
  sortStorageKey?: string
  serverSideSort?: boolean
  clickableRows?: boolean
  estimateRowHeight?: number
  overscan?: number
  virtualizeThreshold?: number
  selectable?: boolean
  selectedKeys?: Array<string | number>
  selectionLabel?: string | ((row: any) => string)
}

const props = withDefaults(defineProps<Props>(), {
  loading: false,
  stickyFirstColumn: true,
  stickyActionsColumn: true,
  expandableActions: true,
  defaultSortOrder: 'asc',
  serverSideSort: false,
  selectable: false,
  selectedKeys: () => []
})

const sortKey = ref<string>('')
const sortOrder = ref<'asc' | 'desc'>('asc')
const actionsExpanded = ref(false)

type PersistedSortState = {
  key: string
  order: 'asc' | 'desc'
}

const collator = new Intl.Collator(undefined, {
  numeric: true,
  sensitivity: 'base'
})

const getSortableKeys = () => {
  const keys = new Set<string>()
  for (const col of props.columns) {
    if (col.sortable) keys.add(col.key)
  }
  return keys
}

const normalizeSortKey = (candidate: string) => {
  if (!candidate) return ''
  const sortableKeys = getSortableKeys()
  return sortableKeys.has(candidate) ? candidate : ''
}

const normalizeSortOrder = (candidate: any): 'asc' | 'desc' => {
  return candidate === 'desc' ? 'desc' : 'asc'
}

const readPersistedSortState = (): PersistedSortState | null => {
  if (!props.sortStorageKey) return null
  try {
    const raw = localStorage.getItem(props.sortStorageKey)
    if (!raw) return null
    const parsed = JSON.parse(raw) as Partial<PersistedSortState>
    const key = normalizeSortKey(typeof parsed.key === 'string' ? parsed.key : '')
    if (!key) return null
    return { key, order: normalizeSortOrder(parsed.order) }
  } catch (e) {
    console.error('[DataTable] Failed to read persisted sort state:', e)
    return null
  }
}

const writePersistedSortState = (state: PersistedSortState) => {
  if (!props.sortStorageKey) return
  try {
    localStorage.setItem(props.sortStorageKey, JSON.stringify(state))
  } catch (e) {
    console.error('[DataTable] Failed to persist sort state:', e)
  }
}

const resolveInitialSortState = (): PersistedSortState | null => {
  const persisted = readPersistedSortState()
  if (persisted) return persisted

  const key = normalizeSortKey(props.defaultSortKey || '')
  if (!key) return null
  return { key, order: normalizeSortOrder(props.defaultSortOrder) }
}

const applySortState = (state: PersistedSortState | null) => {
  if (!state) return
  sortKey.value = state.key
  sortOrder.value = state.order
}

const getColumnAriaSort = (key: string) => {
  if (sortKey.value !== key) return 'none'
  return sortOrder.value === 'asc' ? 'ascending' : 'descending'
}

const getSortIcon = (key: string) => {
  if (sortKey.value !== key) return 'i-kubai-arrow-up-down'
  return sortOrder.value === 'asc' ? 'i-kubai-arrow-up' : 'i-kubai-arrow-down'
}

const getColumnAlignment = (column: Column): 'start' | 'center' | 'end' => {
  const className = column.class || ''
  if (className.includes('text-center')) return 'center'
  if (className.includes('text-right')) return 'end'
  return 'start'
}

const getHeaderContentAlignmentClass = (column: Column) => {
  const alignment = getColumnAlignment(column)
  if (alignment === 'center') return 'justify-center'
  if (alignment === 'end') return 'justify-end'
  return 'justify-start'
}

const getSortButtonClass = (column: Column) => {
  const alignment = getColumnAlignment(column)
  if (alignment === 'center') return '-mx-1.5'
  if (alignment === 'end') return '-me-1.5'
  return '-ms-1.5'
}

const isNullishOrEmpty = (value: any) => value === null || value === undefined || value === ''

const toFiniteNumberOrNull = (value: any): number | null => {
  if (typeof value === 'number') return Number.isFinite(value) ? value : null
  if (typeof value === 'boolean') return value ? 1 : 0
  if (typeof value === 'string') {
    const trimmed = value.trim()
    if (!trimmed) return null
    const n = Number(trimmed)
    return Number.isFinite(n) ? n : null
  }
  return null
}

const toSortableString = (value: any): string => {
  if (value === null || value === undefined) return ''
  if (typeof value === 'string') return value
  if (typeof value === 'number' || typeof value === 'boolean') return String(value)
  if (value instanceof Date) return value.toISOString()
  try {
    return JSON.stringify(value)
  } catch {
    return String(value)
  }
}

const compareSortValues = (a: any, b: any): number => {
  const aEmpty = isNullishOrEmpty(a)
  const bEmpty = isNullishOrEmpty(b)
  if (aEmpty && bEmpty) return 0
  if (aEmpty) return 1
  if (bEmpty) return -1

  const aNum = toFiniteNumberOrNull(a)
  const bNum = toFiniteNumberOrNull(b)
  if (aNum !== null && bNum !== null) {
    if (aNum === bNum) return 0
    return aNum < bNum ? -1 : 1
  }

  const aStr = toSortableString(a)
  const bStr = toSortableString(b)
  const res = collator.compare(aStr, bStr)
  if (res === 0) return 0
  return res < 0 ? -1 : 1
}

const resolveStableRowKey = (row: any): string | number | undefined => {
  if (typeof props.rowKey === 'function') {
    const key = props.rowKey(row)
    return key ?? undefined
  }
  if (typeof props.rowKey === 'string' && props.rowKey) {
    const key = row?.[props.rowKey]
    return key ?? undefined
  }
  const key = row?.id
  return key ?? undefined
}

const resolveRowKey = (row: any, index: number) => resolveStableRowKey(row) ?? index

const dataColumns = computed(() => props.columns.filter((column) => column.key !== 'actions'))
const MOBILE_PRIMARY_COLUMN_LIMIT = 5
type MobileExpandKey = string | number | object
const expandedMobileCardKeys = ref(new Set<MobileExpandKey>())
const hiddenMobileColumnCount = computed(() => Math.max(0, dataColumns.value.length - MOBILE_PRIMARY_COLUMN_LIMIT))
const resolveMobileExpandKey = (row: any, index: number): MobileExpandKey => {
  const stableKey = resolveStableRowKey(row)
  if (stableKey !== undefined) return stableKey
  if (row !== null && typeof row === 'object') return row
  return `idx:${index}`
}
const isMobileCardExpanded = (row: any, index: number) =>
  expandedMobileCardKeys.value.has(resolveMobileExpandKey(row, index))
const toggleMobileCardExpanded = (row: any, index: number) => {
  const key = resolveMobileExpandKey(row, index)
  const next = new Set(expandedMobileCardKeys.value)
  if (next.has(key)) next.delete(key)
  else next.add(key)
  expandedMobileCardKeys.value = next
}
const visibleMobileColumns = (row: any, index: number) =>
  hiddenMobileColumnCount.value === 0 || isMobileCardExpanded(row, index)
    ? dataColumns.value
    : dataColumns.value.slice(0, MOBILE_PRIMARY_COLUMN_LIMIT)

watch(
  () => props.data,
  (rows) => {
    if (expandedMobileCardKeys.value.size === 0) return
    const activeKeys = new Set<MobileExpandKey>(
      (rows ?? []).map((row, idx) => resolveMobileExpandKey(row, idx))
    )
    const next = new Set<MobileExpandKey>()
    for (const key of expandedMobileCardKeys.value) {
      if (typeof key === 'string' && key.startsWith('idx:')) continue
      if (activeKeys.has(key)) next.add(key)
    }
    expandedMobileCardKeys.value = next
  }
)

const columnsSignature = computed(() =>
  props.columns.map((column) => `${column.key}:${column.sortable ? '1' : '0'}`).join('|')
)

watch(
  isDesktopViewport,
  async (isDesktop) => {
    if (typeof window === 'undefined') return
    detachDesktopTableTracking()
    if (!isDesktop) return
    await nextTick()
    attachDesktopTableTracking()
  },
  { immediate: true, flush: 'post' }
)

watch(
  [() => props.data.length, columnsSignature],
  async () => {
    await nextTick()
    refreshScrollState()
  },
  { flush: 'post' }
)

watch(actionsExpanded, async () => {
  await nextTick()
  checkScrollable()
})

const handleSort = (key: string) => {
  let newOrder: 'asc' | 'desc' = 'asc'
  if (sortKey.value === key) {
    newOrder = sortOrder.value === 'asc' ? 'desc' : 'asc'
  }

  if (props.serverSideSort) {
    sortKey.value = key
    sortOrder.value = newOrder
    emit('sort', key, newOrder)
  } else {
    sortKey.value = key
    sortOrder.value = newOrder
  }
}

const sortableColumns = computed(() => props.columns.filter((column) => column.sortable))
const mobileSortOptions = computed<SelectOption[]>(() =>
  sortableColumns.value.map((column) => ({ value: column.key, label: column.label }))
)

const onMobileSortSelect = (value: string | number | boolean | null) => {
  const key = typeof value === 'string' ? value : ''
  if (!key || key === sortKey.value) return
  handleSort(key)
}

const toggleMobileSortDirection = () => {
  if (sortKey.value) handleSort(sortKey.value)
}

const sortedData = computed(() => {
  if (props.serverSideSort || !sortKey.value || !props.data) return props.data

  const key = sortKey.value
  const order = sortOrder.value

  return props.data
    .map((row, index) => ({ row, index }))
    .sort((a, b) => {
      const cmp = compareSortValues(a.row?.[key], b.row?.[key])
      if (cmp !== 0) return order === 'asc' ? cmp : -cmp
      return a.index - b.index
    })
    .map(item => item.row)
})

const tableColumnCount = computed(() => props.columns.length + (props.selectable ? 1 : 0))
const selectedKeySet = computed(() => new Set(props.selectedKeys))
const visibleRowKeys = computed(() =>
  (sortedData.value ?? []).map((row, index) => resolveRowKey(row, index))
)
const allVisibleSelected = computed(() =>
  visibleRowKeys.value.length > 0
  && visibleRowKeys.value.every((key) => selectedKeySet.value.has(key))
)
const someVisibleSelected = computed(() => {
  if (allVisibleSelected.value) return false
  return visibleRowKeys.value.some((key) => selectedKeySet.value.has(key))
})
const headerCheckboxState = computed<boolean | 'indeterminate'>(() =>
  allVisibleSelected.value ? true : someVisibleSelected.value ? 'indeterminate' : false
)

const emitSelection = (next: Set<string | number>) => {
  const keys = Array.from(next)
  emit('update:selectedKeys', keys)
  emit('selectionChange', keys)
}

const isRowSelected = (row: any, index: number) =>
  selectedKeySet.value.has(resolveRowKey(row, index))

const getRowSelectionLabel = (row: any, index: number) => {
  if (typeof props.selectionLabel === 'function') return props.selectionLabel(row)
  if (props.selectionLabel) return props.selectionLabel
  return `${t('common.selectOption')} ${resolveRowKey(row, index)}`
}

const toggleRowSelection = (row: any, index: number, checked: boolean) => {
  const next = new Set(props.selectedKeys)
  const key = resolveRowKey(row, index)
  if (checked) next.add(key)
  else next.delete(key)
  emitSelection(next)
}

const toggleAllVisible = (checked: boolean) => {
  const next = new Set(props.selectedKeys)
  for (const key of visibleRowKeys.value) {
    if (checked) next.add(key)
    else next.delete(key)
  }
  emitSelection(next)
}

const shouldVirtualize = computed(() =>
  isDesktopViewport.value && (sortedData.value?.length ?? 0) > (props.virtualizeThreshold ?? 100)
)

const rowVirtualizer = useVirtualizer(computed(() => ({
  count: shouldVirtualize.value ? (sortedData.value?.length ?? 0) : 0,
  getScrollElement: () => tableWrapperRef.value,
  getItemKey: (index: number) => {
    const row = sortedData.value?.[index]
    return row != null ? resolveRowKey(row, index) : index
  },
  estimateSize: () => props.estimateRowHeight ?? 56,
  overscan: props.overscan ?? 5,
  initialRect: { width: 0, height: estimatedViewportHeight() },
  observeElementRect: observeElementRectNonZero,
  useAnimationFrameWithResizeObserver: true,
})))

const virtualItems = computed(() => rowVirtualizer.value.getVirtualItems())

const virtualPaddingTop = computed(() => {
  const items = virtualItems.value
  return items.length > 0 ? items[0].start : 0
})

const virtualPaddingBottom = computed(() => {
  const items = virtualItems.value
  if (items.length === 0) return 0
  return rowVirtualizer.value.getTotalSize() - items[items.length - 1].end
})

type RowIdentityToken = string | number | object | symbol

const rowIdentityKeys = computed<RowIdentityToken[]>(() =>
  (sortedData.value ?? []).map((row) => {
    const stableKey = resolveStableRowKey(row)
    if (stableKey !== undefined) return stableKey
    return row !== null && typeof row === 'object' ? row : Symbol('unstable-row')
  })
)

const hasSameRowIdentitySet = (
  current: RowIdentityToken[],
  previous: RowIdentityToken[]
) => {
  if (current.length !== previous.length) return false
  const currentKeys = new Set(current)
  const previousKeys = new Set(previous)
  if (currentKeys.size !== current.length || previousKeys.size !== previous.length) return false
  return [...currentKeys].every(key => previousKeys.has(key))
}

watch(
  rowIdentityKeys,
  (current, previous) => {
    if (hasSameRowIdentitySet(current, previous)) return
    rowVirtualizer.value.measureElement(null)
    rowVirtualizer.value.measure()
  },
  { flush: 'post' }
)

const renderRows = computed<Array<{ index: number; row: any; measure: boolean }>>(() => {
  const data = sortedData.value ?? []
  if (shouldVirtualize.value) {
    return virtualItems.value.map(vr => ({ index: vr.index, row: data[vr.index], measure: true }))
  }
  return data.map((row, index) => ({ index, row, measure: false }))
})

const hasActionsColumn = computed(() => {
  return props.columns.some(column => column.key === 'actions')
})

const hasSelectColumn = computed(() => {
  return props.columns.length > 0 && props.columns[0].key === 'select'
})

interface TableRow {
  index: number
  row: any
  measure: boolean
  skeleton?: boolean
}

const skeletonRows: TableRow[] = Array.from({ length: 5 }, (_, index) => ({ index, row: {}, measure: false, skeleton: true }))

const tableRows = computed<TableRow[]>(() => (props.loading ? skeletonRows : renderRows.value))

const getTableRowId = (item: TableRow) =>
  item.skeleton ? `__skeleton-${item.index}` : String(resolveRowKey(item.row, item.index))

const rowSelectionState = computed(() => {
  const state: Record<string, boolean> = {}
  if (!props.selectable || props.loading) return state
  for (const key of props.selectedKeys) state[String(key)] = true
  return state
})

const sortingState = computed(() =>
  sortKey.value ? [{ id: sortKey.value, desc: sortOrder.value === 'desc' }] : []
)

const cellPaddingClass = computed(() => {
  const columnCount = props.columns.length
  if (columnCount >= 10) return 'px-2!'
  if (columnCount >= 7) return 'px-3!'
  if (columnCount >= 5) return 'px-4!'
  return 'px-6!'
})

const selectCellPaddingClass = computed(() => {
  const columnCount = props.columns.length
  if (columnCount >= 10) return 'ps-2! pe-0!'
  if (columnCount >= 7) return 'ps-3! pe-0!'
  if (columnCount >= 5) return 'ps-4! pe-0!'
  return 'ps-6! pe-0!'
})

type PinSide = 'left-first' | 'left-second' | 'right' | null

const pinFirstPair = computed(() => props.stickyFirstColumn && (props.selectable || hasSelectColumn.value))

const getColumnPin = (column: Column, index: number): PinSide => {
  if (props.stickyActionsColumn && column.key === 'actions') return 'right'
  if (!props.stickyFirstColumn) return null
  if (props.selectable) return index === 0 ? 'left-second' : null
  if (hasSelectColumn.value) {
    if (index === 0) return 'left-first'
    if (index === 1) return 'left-second'
    return null
  }
  return index === 0 ? 'left-first' : null
}

const pinClass = (pin: PinSide) => {
  if (pin === 'left-first') return pinFirstPair.value ? 'data-table-pin sticky left-0' : 'data-table-pin data-table-pin-start sticky left-0'
  if (pin === 'left-second') return 'data-table-pin data-table-pin-start sticky left-(--data-table-pin-offset)'
  if (pin === 'right') return 'data-table-pin data-table-pin-end sticky right-0'
  return ''
}

const pinOffset = ref(0)
const pinOffsetStyle = computed(() => ({ '--data-table-pin-offset': `${pinOffset.value}px` }))

const tableColumns = computed<TableColumn<TableRow>[]>(() => {
  const defs: TableColumn<TableRow>[] = []
  if (props.selectable) {
    const cls = ['w-px', selectCellPaddingClass.value, pinClass(props.stickyFirstColumn ? 'left-first' : null)].join(' ')
    defs.push({ id: '__select', enableSorting: false, meta: { class: { th: cls, td: cls } } })
  }
  props.columns.forEach((column, index) => {
    const cls = [cellPaddingClass.value, pinClass(getColumnPin(column, index)), column.class].filter(Boolean).join(' ')
    defs.push({
      id: column.key,
      accessorFn: (item: TableRow) => item.row?.[column.key],
      header: column.label,
      enableSorting: !!column.sortable,
      meta: { class: { th: column.sortable ? `${cls} cursor-pointer` : cls, td: cls } }
    })
  })
  return defs
})

const tableMeta = {
  class: {
    tr: () => (props.clickableRows ? 'cursor-pointer hover:bg-elevated/50' : '')
  }
}

const tableUi = {
  root: 'relative flex-1 min-h-0 overflow-auto overscroll-x-contain isolate',
  base: 'w-full min-w-max border-separate border-spacing-0',
  thead: 'sticky top-0 z-2 [&>tr]:after:content-none',
  tbody: '[&>tr]:last:[&>td]:border-b-0!',
  th: 'py-2! text-sm! font-semibold! whitespace-nowrap text-highlighted! border-y border-default! first:border-s last:border-e first:rounded-s-lg last:rounded-e-lg',
  td: 'py-4! text-sm! text-muted! border-b border-default!',
  separator: 'h-0',
  empty: 'py-12! text-sm text-muted',
  loading: 'py-12!'
}

const rowElementData = new WeakMap<Element, any>()
const measuredRowElements = new WeakSet<Element>()
let cachedTableElement: HTMLTableElement | null = null

const syncPinOffset = (table?: HTMLTableElement | null) => {
  if (!pinFirstPair.value) {
    if (pinOffset.value !== 0) pinOffset.value = 0
    return
  }
  const root = tableWrapperRef.value
  const target = table ?? (cachedTableElement && root?.contains(cachedTableElement)
    ? cachedTableElement
    : root?.querySelector<HTMLTableElement>('table'))
  const firstHeader = target?.tHead?.rows[0]?.cells[0]
  const width = firstHeader?.offsetWidth ?? 0
  if (width && width !== pinOffset.value) pinOffset.value = width
}

const syncRenderedRows = (measureAll = false) => {
  const root = tableWrapperRef.value
  if (!root || !isDesktopViewport.value) return
  const table = cachedTableElement && root.contains(cachedTableElement)
    ? cachedTableElement
    : root.querySelector<HTMLTableElement>('table')
  if (!table) return
  cachedTableElement = table
  const rowEls = table.tBodies[0]?.rows
  if (!rowEls || rowEls.length === 0) return
  const rows = tableRows.value
  let position = 0
  for (let i = 0; i < rowEls.length; i += 1) {
    const el = rowEls[i]
    if (el.dataset.slot !== 'tr') continue
    const item = rows[position]
    position += 1
    if (!item || item.skeleton) {
      if (el.hasAttribute('data-row-id')) el.removeAttribute('data-row-id')
      if (el.hasAttribute('data-index')) el.removeAttribute('data-index')
      rowElementData.delete(el)
      measuredRowElements.delete(el)
      continue
    }
    const rowID = String(resolveRowKey(item.row, item.index))
    if (el.getAttribute('data-row-id') !== rowID) el.setAttribute('data-row-id', rowID)
    const rowIndex = String(item.index)
    if (el.getAttribute('data-index') !== rowIndex) el.setAttribute('data-index', rowIndex)
    if (rowElementData.get(el) !== item.row) {
      rowElementData.set(el, item.row)
      measuredRowElements.delete(el)
    }
    if (item.measure && (measureAll || !measuredRowElements.has(el))) {
      measuredRowElements.add(el)
      rowVirtualizer.value.measureElement(el)
    }
  }
  if (pinFirstPair.value && (measureAll || pinOffset.value === 0)) {
    syncPinOffset(table)
  }
}

onMounted(() => syncRenderedRows(true))

const renderedRowRefs = computed(() => renderRows.value.map(item => item.row))
watch(
  renderedRowRefs,
  (current, previous) => {
    if (
      previous
      && current.length === previous.length
      && current.every((row, index) => row === previous[index])
    ) return
    syncRenderedRows()
  },
  { flush: 'post' }
)

watch(() => props.data, () => syncRenderedRows(true), { flush: 'post' })

const onTableClick = (event: MouseEvent) => {
  const target = event.target as Element | null
  if (!target) return
  const headerCell = target.closest('th')
  if (headerCell?.parentElement?.parentElement?.tagName === 'THEAD') {
    if (target.closest('.data-table-sort')) return
    const columnId = tableColumns.value[headerCell.cellIndex]?.id
    const column = props.columns.find((candidate) => candidate.key === columnId)
    if (column?.sortable) handleSort(column.key)
    return
  }
  if (!props.clickableRows) return
  const rowEl = target.closest('tr[data-slot="tr"]')
  if (!rowEl || !rowElementData.has(rowEl)) return
  emit('rowClick', rowElementData.get(rowEl))
}

const didInitSort = ref(false)

onMounted(() => {
  const initial = resolveInitialSortState()
  applySortState(initial)
  didInitSort.value = true
})

watch(
  [() => props.defaultSortKey, () => props.defaultSortOrder],
  ([nextKey, nextOrder]) => {
    if (!props.serverSideSort || props.sortStorageKey) return
    const normalized = normalizeSortKey(nextKey || '')
    if (!normalized) return
    sortKey.value = normalized
    sortOrder.value = normalizeSortOrder(nextOrder)
  }
)

watch(
  columnsSignature,
  () => {
    const normalized = normalizeSortKey(sortKey.value)
    if (!sortKey.value) {
      const initial = resolveInitialSortState()
      applySortState(initial)
      return
    }

    if (!normalized) {
      const fallback = resolveInitialSortState()
      if (fallback) {
        applySortState(fallback)
      } else {
        sortKey.value = ''
        sortOrder.value = 'asc'
      }
    }
  },
  { flush: 'post' }
)

watch(
  [sortKey, sortOrder],
  ([nextKey, nextOrder]) => {
    if (!didInitSort.value) return
    if (!props.sortStorageKey) return
    const key = normalizeSortKey(nextKey)
    if (!key) return
    writePersistedSortState({ key, order: normalizeSortOrder(nextOrder) })
  },
  { flush: 'post' }
)

defineExpose({
  virtualizer: rowVirtualizer,
  shouldVirtualize,
  sortedData,
  resolveRowKey,
  tableWrapperEl: tableWrapperRef,
})
</script>

<style>
[data-data-table] > table > thead > tr > th {
  background-color: color-mix(in srgb, var(--ui-bg-elevated) 50%, var(--ui-bg));
}

[data-data-table] > table > tbody > tr > td {
  transition: background-color 140ms cubic-bezier(0.23, 1, 0.32, 1);
}

[data-data-table] > table > thead > tr > th.data-table-pin {
  z-index: 1;
}

[data-data-table] > table > tbody > tr > td.data-table-pin {
  z-index: 1;
  background-color: var(--signal-page-surface, var(--ui-bg));
}

[data-data-table] > table > tbody > tr[data-selected='true'] > td.data-table-pin {
  background-color: color-mix(in srgb, var(--ui-bg-elevated) 50%, var(--signal-page-surface, var(--ui-bg)));
}

@media (hover: hover) and (pointer: fine) {
  [data-data-table] > table > tbody > tr[data-row-id]:hover > td,
  [data-data-table] > table > tbody > tr[data-row-id]:hover > td.data-table-pin {
    background-color: color-mix(in srgb, var(--ui-bg-elevated) 50%, var(--signal-page-surface, var(--ui-bg)));
  }

  [data-data-table] > table > tbody > tr[data-row-id][data-selected='true']:hover > td,
  [data-data-table] > table > tbody > tr[data-row-id][data-selected='true']:hover > td.data-table-pin {
    background-color: color-mix(in srgb, var(--ui-bg-elevated) 72%, var(--signal-page-surface, var(--ui-bg)));
  }
}

[data-data-table] > table > * > tr > .data-table-pin-start::after,
[data-data-table] > table > * > tr > .data-table-pin-end::before {
  content: '';
  position: absolute;
  top: 0;
  bottom: 0;
  width: 10px;
  pointer-events: none;
  opacity: 0;
  transition: opacity 150ms cubic-bezier(0.23, 1, 0.32, 1);
}

[data-data-table] > table > * > tr > .data-table-pin-start::after {
  right: -10px;
  border-left: 1px solid var(--ui-border);
  background: linear-gradient(to right, rgb(0 0 0 / 0.08), transparent);
}

html.dark [data-data-table] > table > * > tr > .data-table-pin-start::after {
  border-left-color: var(--ui-border-accented);
  background: linear-gradient(to right, rgb(0 0 0 / 0.32), transparent);
}

[data-data-table] > table > * > tr > .data-table-pin-end::before {
  left: -10px;
  border-right: 1px solid var(--ui-border);
  background: linear-gradient(to left, rgb(0 0 0 / 0.08), transparent);
}

html.dark [data-data-table] > table > * > tr > .data-table-pin-end::before {
  border-right-color: var(--ui-border-accented);
  background: linear-gradient(to left, rgb(0 0 0 / 0.32), transparent);
}

[data-data-table][data-hidden-start] > table > * > tr > .data-table-pin-start::after,
[data-data-table][data-hidden-end] > table > * > tr > .data-table-pin-end::before {
  opacity: 1;
}

@media (prefers-reduced-motion: reduce) {
  [data-data-table] > table > tbody > tr > td,
  [data-data-table] > table > * > tr > .data-table-pin-start::after,
  [data-data-table] > table > * > tr > .data-table-pin-end::before {
    transition: none;
  }
}

:is(.card, .surface-card, .table-scroll-container) [data-data-table] > table > thead > tr > th {
  border-top-width: 0;
  border-inline-width: 0;
  border-radius: 0;
}

[data-data-table] {
  scrollbar-width: thin;
  scrollbar-color: color-mix(in srgb, var(--ui-text-dimmed) 60%, transparent) transparent;
}
</style>
