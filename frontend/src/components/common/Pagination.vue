<template>
  <div class="arco-pagination-bar flex items-center justify-between bg-[var(--app-surface-card)] px-4 py-2.5 sm:px-5">
    <nav class="flex flex-1 items-center justify-between gap-2 sm:hidden">
      <AButton size="small" type="outline" :disabled="page <= 1" @click="goToPage(page - 1)">
        {{ t('pagination.previous') }}
      </AButton>
      <span class="text-xs tabular-nums text-[var(--app-text-secondary)]">
        {{ totalIsLowerBound
          ? t('pagination.pageOfAtLeast', { page, total: totalPages })
          : t('pagination.pageOf', { page, total: totalPages }) }}
      </span>
      <AButton size="small" type="outline" :disabled="page >= totalPages" @click="goToPage(page + 1)">
        {{ t('pagination.next') }}
      </AButton>
    </nav>

    <div class="hidden sm:flex sm:flex-1 sm:flex-wrap sm:items-center sm:justify-between sm:gap-3">
      <div class="flex flex-wrap items-center gap-3.5">
        <p class="text-xs tabular-nums text-[var(--app-text-secondary)]">
          {{ t('pagination.showing') }}
          <strong class="text-[var(--app-text-primary)]">{{ fromItem }}</strong>
          {{ t('pagination.to') }}
          <strong class="text-[var(--app-text-primary)]">{{ toItem }}</strong>
          {{ totalIsLowerBound ? t('pagination.ofAtLeast') : t('pagination.of') }}
          <strong class="text-[var(--app-text-primary)]">{{ total }}</strong>
          {{ t('pagination.results') }}
        </p>

        <div v-if="showPageSizeSelector" class="flex items-center gap-2">
          <span class="text-xs text-[var(--app-text-muted)]">{{ t('pagination.perPage') }}</span>
          <ASelect
            size="small"
            class="w-20"
            :aria-label="t('pagination.perPage')"
            :model-value="pageSize"
            :options="pageSizeSelectOptions"
            @change="handlePageSizeChange"
          />
        </div>

        <div v-if="showJump" class="flex items-center gap-1.5">
          <span class="text-xs text-[var(--app-text-muted)]">{{ t('pagination.jumpTo') }}</span>
          <AInput
            v-model="jumpPage"
            size="small"
            class="!w-16"
            :input-attrs="{ type: 'number', min: 1, max: totalPages, 'aria-label': t('pagination.jumpTo') }"
            :placeholder="t('pagination.jumpPlaceholder')"
            @keyup.enter="submitJump"
          />
          <AButton size="small" type="outline" data-test="pagination-jump" @click="submitJump">
            {{ t('pagination.jumpAction') }}
          </AButton>
        </div>
      </div>

      <APagination
        size="small"
        :total="total"
        :current="page"
        :page-size="pageSize"
        :base-size="7"
        :buffer-size="2"
        :auto-adjust="false"
        @change="goToPage"
      >
        <template #page-item="{ page: pageNumber }">
          <button
            type="button"
            class="pagination-item-button"
            :aria-label="t('pagination.goToPage', { page: pageNumber })"
            :aria-current="pageNumber === page ? 'page' : undefined"
          >{{ pageNumber }}</button>
        </template>
        <template #page-item-step="{ type }">
          <button
            type="button"
            class="pagination-item-button"
            :disabled="type === 'next' ? page >= totalPages : page <= 1"
            :aria-label="t(type === 'next' ? 'pagination.next' : 'pagination.previous')"
          >
            <Icon :name="type === 'next' ? 'chevronRight' : 'chevronLeft'" size="sm" aria-hidden="true" />
          </button>
        </template>
      </APagination>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AButton from '@arco-design/web-vue/es/button'
import AInput from '@arco-design/web-vue/es/input'
import APagination from '@arco-design/web-vue/es/pagination'
import ASelect from '@arco-design/web-vue/es/select'
import '@arco-design/web-vue/es/pagination/style/css.js'
import Icon from '@/components/icons/Icon.vue'
import { getConfiguredTablePageSizeOptions, normalizeTablePageSize } from '@/utils/tablePreferences'
import { setPersistedPageSize } from '@/composables/usePersistedPageSize'

const { t } = useI18n()

const props = withDefaults(defineProps<{
  total: number
  totalIsLowerBound?: boolean
  page: number
  pageSize: number
  pageSizeOptions?: number[]
  showPageSizeSelector?: boolean
  showJump?: boolean
}>(), {
  totalIsLowerBound: false,
  pageSizeOptions: () => getConfiguredTablePageSizeOptions(),
  showPageSizeSelector: true,
  showJump: false
})

const emit = defineEmits<{
  (e: 'update:page', page: number): void
  (e: 'update:pageSize', pageSize: number): void
}>()

const totalPages = computed(() => Math.max(1, Math.ceil(props.total / props.pageSize)))
const fromItem = computed(() => props.total === 0 ? 0 : (props.page - 1) * props.pageSize + 1)
const toItem = computed(() => Math.min(props.page * props.pageSize, props.total))
const pageSizeSelectOptions = computed(() =>
  [...new Set([...props.pageSizeOptions, props.pageSize])]
    .sort((a, b) => a - b)
    .map((size) => ({ value: size, label: String(size) }))
)

const jumpPage = ref('')

function goToPage(newPage: number) {
  if (newPage >= 1 && newPage <= totalPages.value && newPage !== props.page) {
    emit('update:page', newPage)
  }
}

function handlePageSizeChange(value: unknown) {
  if (typeof value !== 'number') return
  const newPageSize = normalizeTablePageSize(value)
  setPersistedPageSize(newPageSize)
  emit('update:pageSize', newPageSize)
}

function submitJump() {
  const pageNum = Number.parseInt(jumpPage.value.trim(), 10)
  if (Number.isNaN(pageNum)) return
  jumpPage.value = ''
  goToPage(Math.min(Math.max(pageNum, 1), totalPages.value))
}
</script>

<style scoped>
.arco-pagination-bar {
  border: 1px solid var(--app-border-subtle);
  border-radius: var(--app-radius-xl, 12px);
}

.pagination-item-button {
  display: inline-grid;
  min-width: 1.5rem;
  height: 100%;
  place-items: center;
  border-radius: var(--app-radius-sm);
}

.pagination-item-button:focus-visible {
  outline: 2px solid rgb(var(--primary-6));
  outline-offset: -2px;
}
</style>

<style>
:where(.table-page-layout, .arco-table-panel, .card, .rounded-2xl) .arco-pagination-bar {
  border: 0;
  border-top: 1px solid var(--app-border-subtle);
  border-radius: 0;
}

.table-page-layout.mobile-mode .layout-section-pagination .arco-pagination-bar {
  border-top: 0;
}
</style>
