<template>
  <div>
    <!-- Multi-select Dropdown -->
    <div class="relative mb-3">
      <div
        @click="toggleDropdown"
        class="cursor-pointer rounded-lg border border-gray-300 bg-white px-3 py-2 dark:border-dark-500 dark:bg-dark-700"
      >
        <div class="grid grid-cols-2 gap-1.5">
          <span
            v-for="model in modelValue"
            :key="model"
            :title="getModelChipTitle(model)"
            :class="[
              'inline-flex items-center justify-between gap-1 rounded px-2 py-1 text-xs transition-colors',
              getModelChipClass(model)
            ]"
          >
            <span class="flex items-center gap-1 truncate">
              <ModelIcon :model="model" size="14px" />
              <span class="truncate">{{ model }}</span>
              <span
                v-if="isVideoPlatform && getVideoVendor(model)"
                :class="['shrink-0 rounded px-1 py-px text-[10px] font-medium', getVideoVendor(model)!.badgeClass]"
              >
                {{ getVideoVendorLabel(getVideoVendor(model)!, activeLocale) }}
              </span>
              <span
                v-if="modelTestResults[model]?.status === 'testing'"
                class="h-2 w-2 shrink-0 animate-pulse rounded-full bg-indigo-500"
                aria-hidden="true"
              />
              <span
                v-else-if="modelTestResults[model]?.status === 'success'"
                class="h-2 w-2 shrink-0 rounded-full bg-emerald-500"
                aria-hidden="true"
              />
              <span
                v-else-if="modelTestResults[model]?.status === 'failed'"
                class="h-2 w-2 shrink-0 rounded-full bg-red-500"
                aria-hidden="true"
              />
            </span>
            <button
              type="button"
              @click.stop="removeModel(model)"
              class="shrink-0 rounded-full hover:bg-gray-200 dark:hover:bg-dark-500"
            >
              <Icon name="x" size="xs" class="h-3.5 w-3.5" :stroke-width="2" />
            </button>
          </span>
        </div>
        <div class="mt-2 flex items-center justify-between border-t border-gray-200 pt-2 dark:border-dark-600">
          <span class="text-xs text-gray-400">{{ t('admin.accounts.modelCount', { count: modelValue.length }) }}</span>
          <svg class="h-5 w-5 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
          </svg>
        </div>
      </div>
      <!-- Dropdown List -->
      <div
        v-if="showDropdown"
        class="absolute left-0 right-0 top-full z-50 mt-1 rounded-lg border border-gray-200 bg-white shadow-lg dark:border-dark-600 dark:bg-dark-700"
      >
        <div class="sticky top-0 border-b border-gray-200 bg-white p-2 dark:border-dark-600 dark:bg-dark-700">
          <input
            v-model="searchQuery"
            type="text"
            class="input w-full text-sm"
            :placeholder="t('admin.accounts.searchModels')"
            @click.stop
          />
        </div>
        <div class="max-h-52 overflow-auto">
          <div
            v-for="model in filteredModels"
            :key="model.value"
            data-testid="model-option"
            class="group flex items-center hover:bg-gray-100 dark:hover:bg-dark-600"
          >
            <button
              type="button"
              data-testid="select-model"
              class="flex min-w-0 flex-1 items-center gap-2 px-3 py-2 text-left text-sm"
              @click="toggleModel(model.value)"
            >
              <span
                :class="[
                  'flex h-4 w-4 shrink-0 items-center justify-center rounded border',
                  modelValue.includes(model.value)
                    ? 'border-primary-500 bg-primary-500 text-white'
                    : 'border-gray-300 dark:border-dark-500'
                ]"
              >
                <svg v-if="modelValue.includes(model.value)" class="h-3 w-3" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="3" d="M5 13l4 4L19 7" />
                </svg>
              </span>
              <ModelIcon :model="model.value" size="18px" />
              <span class="truncate text-gray-900 dark:text-white">{{ model.value }}</span>
              <span
                v-if="isVideoPlatform && getVideoVendor(model.value)"
                :class="['ml-auto shrink-0 rounded px-1.5 py-0.5 text-[10px] font-medium', getVideoVendor(model.value)!.badgeClass]"
              >
                {{ getVideoVendorLabel(getVideoVendor(model.value)!, activeLocale) }}
              </span>
            </button>
            <button
              type="button"
              data-testid="copy-model-id"
              class="mr-2 rounded p-1.5 text-gray-400 opacity-70 transition-colors hover:bg-gray-200 hover:text-primary-600 focus-visible:opacity-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 group-hover:opacity-100 dark:text-gray-500 dark:hover:bg-dark-500 dark:hover:text-primary-400"
              :title="`${t('common.copy')} ${model.value}`"
              :aria-label="`${t('common.copy')} ${model.value}`"
              @click="copyModelId(model.value)"
            >
              <Icon name="copy" size="sm" />
            </button>
          </div>
          <div v-if="filteredModels.length === 0" class="px-3 py-4 text-center text-sm text-gray-500">
            {{ t('admin.accounts.noMatchingModels') }}
          </div>
        </div>
      </div>
    </div>

    <!-- Multi-Vendor Quick-Toggle Pills for AI Video -->
    <div v-if="isVideoPlatform" class="mb-3 flex flex-wrap items-center gap-1.5" data-testid="video-vendor-quick-select">
      <button
        v-for="vendor in videoVendorGroups"
        :key="vendor.id"
        type="button"
        @click="toggleVideoVendor(vendor.id)"
        :class="[
          'inline-flex items-center gap-1 rounded-full border px-2.5 py-1 text-xs font-medium transition-colors',
          vendor.allSelected
            ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-500 dark:bg-primary-900/30 dark:text-primary-300'
            : vendor.selectedCount > 0
              ? 'border-gray-300 bg-gray-100 text-gray-800 dark:border-dark-500 dark:bg-dark-600 dark:text-gray-200'
              : 'border-gray-200 bg-white text-gray-600 hover:bg-gray-50 dark:border-dark-600 dark:bg-dark-700 dark:text-gray-400 dark:hover:bg-dark-600'
        ]"
      >
        <span>{{ vendor.label }}</span>
        <span class="text-[10px] opacity-75">{{ vendor.selectedCount }}/{{ vendor.totalCount }}</span>
      </button>
    </div>

    <!-- Quick Actions -->
    <div class="mb-4 flex flex-wrap gap-2">
      <button
        type="button"
        @click="fillRelated"
        class="rounded-lg border border-blue-200 px-3 py-1.5 text-sm text-blue-600 hover:bg-blue-50 dark:border-blue-800 dark:text-blue-400 dark:hover:bg-blue-900/30"
      >
        {{ t('admin.accounts.fillRelatedModels') }}
      </button>
      <button
        v-if="canSyncUpstream && showSyncButton"
        type="button"
        data-testid="sync-upstream-models"
        @click="syncUpstreamModels"
        :disabled="isSyncingUpstream || isTestingModels"
        class="rounded-lg border border-emerald-200 px-3 py-1.5 text-sm text-emerald-600 hover:bg-emerald-50 disabled:cursor-not-allowed disabled:opacity-60 dark:border-emerald-800 dark:text-emerald-400 dark:hover:bg-emerald-900/30"
      >
        {{ isSyncingUpstream ? t('admin.accounts.syncUpstreamModelsLoading') : t('admin.accounts.syncUpstreamModels') }}
      </button>
      <button
        type="button"
        @click="clearAll"
        :disabled="isTestingModels"
        class="rounded-lg border border-red-200 px-3 py-1.5 text-sm text-red-600 hover:bg-red-50 disabled:cursor-not-allowed disabled:opacity-60 dark:border-red-800 dark:text-red-400 dark:hover:bg-red-900/30"
      >
        {{ t('admin.accounts.clearAllModels') }}
      </button>
      <button
        v-if="canTestModels && !isTestingModels"
        type="button"
        data-testid="test-whitelist-models"
        @click="testWhitelistModels()"
        :disabled="isSyncingUpstream || modelValue.length === 0"
        class="rounded-lg border border-indigo-200 px-3 py-1.5 text-sm text-indigo-600 hover:bg-indigo-50 disabled:cursor-not-allowed disabled:opacity-60 dark:border-indigo-800 dark:text-indigo-400 dark:hover:bg-indigo-900/30"
      >
        {{ t('admin.accounts.testWhitelistModels') }}
      </button>
      <button
        v-else-if="canTestModels && isTestingModels"
        type="button"
        data-testid="stop-test-whitelist-models"
        @click="stopModelTesting"
        class="rounded-lg border border-amber-300 bg-amber-50 px-3 py-1.5 text-sm text-amber-700 hover:bg-amber-100 dark:border-amber-700 dark:bg-amber-900/30 dark:text-amber-300 dark:hover:bg-amber-900/50"
      >
        {{ t('admin.accounts.stopTestWhitelistModels', { completed: testCompletedCount, total: testTotalCount }) }}
      </button>
    </div>

    <!-- Batch Model Test Results Panel -->
    <div
      v-if="hasTestResults"
      data-testid="model-test-results-panel"
      class="mb-4 rounded-lg border border-gray-200 bg-gray-50 p-3 dark:border-dark-600 dark:bg-dark-800/60"
    >
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex flex-wrap items-center gap-2 text-xs">
          <span class="font-medium text-gray-800 dark:text-gray-200">
            {{
              isTestingModels
                ? t('admin.accounts.modelTestProgress', { completed: testCompletedCount, total: testTotalCount })
                : t('admin.accounts.modelTestFinished')
            }}
          </span>
          <span
            data-testid="model-test-passed-count"
            class="rounded-full bg-emerald-100 px-2 py-0.5 font-medium text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300"
          >
            {{ t('admin.accounts.modelTestPassedBadge', { count: passedModels.length }) }}
          </span>
          <span
            data-testid="model-test-failed-count"
            class="rounded-full bg-red-100 px-2 py-0.5 font-medium text-red-700 dark:bg-red-900/30 dark:text-red-300"
          >
            {{ t('admin.accounts.modelTestFailedBadge', { count: failedModels.length }) }}
          </span>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <button
            v-if="failedModels.length > 0 && !isTestingModels"
            type="button"
            data-testid="toggle-select-all-failed"
            @click="toggleSelectAllFailed"
            class="text-xs text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-gray-200"
          >
            {{
              allFailedSelected
                ? t('admin.accounts.deselectAllFailedModels')
                : t('admin.accounts.selectAllFailedModels')
            }}
          </button>
          <button
            v-if="failedModels.length > 0 && !isTestingModels"
            type="button"
            data-testid="retry-failed-models"
            @click="retryFailedModels"
            class="rounded border border-indigo-200 bg-white px-2 py-1 text-xs font-medium text-indigo-600 hover:bg-indigo-50 dark:border-indigo-800 dark:bg-dark-700 dark:text-indigo-400 dark:hover:bg-indigo-900/30"
          >
            {{ t('admin.accounts.retryFailedModels') }}
          </button>
          <button
            v-if="failedModels.length > 0"
            type="button"
            data-testid="remove-selected-failed-models"
            :disabled="isTestingModels || selectedFailedModels.length === 0"
            @click="removeSelectedFailedModels"
            class="rounded bg-red-600 px-2.5 py-1 text-xs font-medium text-white hover:bg-red-700 disabled:cursor-not-allowed disabled:opacity-50"
          >
            {{ t('admin.accounts.removeSelectedFailedModels', { count: selectedFailedModels.length }) }}
          </button>
          <button
            v-if="!isTestingModels"
            type="button"
            data-testid="dismiss-model-test-results"
            @click="clearTestResults"
            class="rounded p-1 text-gray-400 hover:bg-gray-200 hover:text-gray-600 dark:hover:bg-dark-600 dark:hover:text-gray-300"
            :title="t('common.close')"
            :aria-label="t('common.close')"
          >
            <Icon name="x" size="xs" class="h-3.5 w-3.5" :stroke-width="2" />
          </button>
        </div>
      </div>

      <!-- Failed Models Selectable List -->
      <div
        v-if="failedModels.length > 0"
        class="mt-2.5 max-h-44 space-y-1.5 overflow-y-auto border-t border-gray-200 pt-2.5 dark:border-dark-600"
      >
        <div
          v-for="item in failedModels"
          :key="item.model"
          data-testid="failed-model-row"
          class="flex items-center justify-between gap-2 rounded-md border border-red-200/80 bg-white px-2.5 py-1.5 text-xs dark:border-red-900/50 dark:bg-dark-700"
        >
          <label class="flex min-w-0 flex-1 cursor-pointer items-center gap-2">
            <input
              type="checkbox"
              :checked="selectedFailedModels.includes(item.model)"
              :disabled="isTestingModels"
              class="h-3.5 w-3.5 shrink-0 rounded border-gray-300 text-red-600 focus:ring-red-500"
              @change="toggleFailedSelection(item.model)"
            />
            <span class="shrink-0 font-mono font-medium text-gray-900 dark:text-gray-100">
              {{ item.model }}
            </span>
            <span
              v-if="item.latencyMs !== undefined"
              class="shrink-0 text-[11px] text-gray-400"
            >
              {{ item.latencyMs }}ms
            </span>
            <span
              v-if="item.error"
              :title="item.error"
              class="truncate text-[11px] text-red-600 dark:text-red-400"
            >
              {{ item.error }}
            </span>
          </label>
          <button
            type="button"
            :disabled="isTestingModels"
            @click="removeModel(item.model)"
            class="shrink-0 rounded p-0.5 text-gray-400 hover:bg-red-50 hover:text-red-600 disabled:opacity-50 dark:hover:bg-red-900/30 dark:hover:text-red-400"
            :title="t('common.delete')"
            :aria-label="`${t('common.delete')} ${item.model}`"
          >
            <Icon name="x" size="xs" class="h-3.5 w-3.5" :stroke-width="2" />
          </button>
        </div>
      </div>

      <!-- All Passed Notice -->
      <div
        v-else-if="!isTestingModels && passedModels.length > 0"
        data-testid="model-test-all-passed"
        class="mt-2 border-t border-gray-200 pt-2 text-xs text-emerald-700 dark:border-dark-600 dark:text-emerald-300"
      >
        {{ t('admin.accounts.modelTestAllPassed', { count: passedModels.length }) }}
      </div>
    </div>

    <!-- Custom Model Input -->
    <div class="mb-3">
      <label class="mb-1.5 block text-sm font-medium text-gray-700 dark:text-gray-300">{{ t('admin.accounts.customModelName') }}</label>
      <div class="flex gap-2">
        <input
          v-model="customModel"
          type="text"
          class="input flex-1"
          :placeholder="t('admin.accounts.enterCustomModelName')"
          @keydown.enter.prevent="handleEnter"
          @compositionstart="isComposing = true"
          @compositionend="isComposing = false"
        />
        <button
          type="button"
          @click="addCustom"
          class="rounded-lg bg-primary-50 px-4 py-2 text-sm font-medium text-primary-600 hover:bg-primary-100 dark:bg-primary-900/30 dark:text-primary-400 dark:hover:bg-primary-900/50"
        >
          {{ t('admin.accounts.addModel') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { accountsAPI } from '@/api/admin/accounts'
import type { SyncUpstreamPreviewParams } from '@/api/admin/accounts'
import { useClipboard } from '@/composables/useClipboard'
import ModelIcon from '@/components/common/ModelIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import { allModels, getModelsByPlatform } from '@/composables/useModelWhitelist'
import { supportsUpstreamModelSync } from '@/constants/platformCatalog'
import { extractApiErrorMessage } from '@/utils/apiError'
import {
  VIDEO_VENDORS,
  getVideoModelsByVendor,
  getVideoVendor,
  getVideoVendorLabel,
  matchesVideoVendorQuery,
  type VideoVendorId
} from '@/utils/videoModels'

type ModelProbeStatus = 'pending' | 'testing' | 'success' | 'failed'

interface ModelProbeEntry {
  status: ModelProbeStatus
  latencyMs?: number
  error?: string
}

const MODEL_TEST_CONCURRENCY = 3

const { t, locale } = useI18n()
const activeLocale = computed(() => String(locale.value || 'en'))

const props = withDefaults(defineProps<{
  modelValue: string[]
  modelMappings?: { from: string; to: string }[]
  platform?: string
  platforms?: string[]
  accountId?: number
  syncCredentials?: {
    platform: string
    type: string
    base_url?: string
    api_key: string
    proxy_id?: number | null
  }
  testOverrides?: {
    base_url?: string
    api_key?: string
  }
  showSyncButton?: boolean
}>(), { showSyncButton: true })

const emit = defineEmits<{
  'update:modelValue': [value: string[]]
  'upstream-synced': []
  'upstream-sync-finished': []
}>()

const appStore = useAppStore()
const { copyToClipboard } = useClipboard()

const showDropdown = ref(false)
const searchQuery = ref('')
const customModel = ref('')
const isComposing = ref(false)
const isSyncingUpstream = ref(false)
let upstreamSyncVersion = 0

const isTestingModels = ref(false)
const modelTestResults = ref<Record<string, ModelProbeEntry>>({})
const selectedFailedModels = ref<string[]>([])
let modelTestVersion = 0
let modelTestAbortController: AbortController | null = null

const stopModelTesting = () => {
  modelTestVersion += 1
  if (modelTestAbortController) {
    modelTestAbortController.abort()
    modelTestAbortController = null
  }
  isTestingModels.value = false
  // Clear pending/testing entries that were aborted before completion.
  const next: Record<string, ModelProbeEntry> = {}
  for (const [model, entry] of Object.entries(modelTestResults.value)) {
    if (entry.status === 'success' || entry.status === 'failed') {
      next[model] = entry
    }
  }
  modelTestResults.value = next
}

const clearTestResults = () => {
  stopModelTesting()
  modelTestResults.value = {}
  selectedFailedModels.value = []
}

watch(
  () => props.accountId,
  () => {
    upstreamSyncVersion += 1
    isSyncingUpstream.value = false
    clearTestResults()
  }
)

watch(
  () => props.modelValue,
  (models) => {
    const activeSet = new Set(models)
    const currentEntries = Object.entries(modelTestResults.value)
    if (currentEntries.some(([m]) => !activeSet.has(m))) {
      const pruned: Record<string, ModelProbeEntry> = {}
      for (const [m, entry] of currentEntries) {
        if (activeSet.has(m)) {
          pruned[m] = entry
        }
      }
      modelTestResults.value = pruned
    }
    if (selectedFailedModels.value.some(m => !activeSet.has(m))) {
      selectedFailedModels.value = selectedFailedModels.value.filter(m => activeSet.has(m))
    }
  }
)

onUnmounted(() => {
  upstreamSyncVersion += 1
  stopModelTesting()
})

const normalizedPlatforms = computed(() => {
  const rawPlatforms =
    props.platforms && props.platforms.length > 0
      ? props.platforms
      : props.platform
        ? [props.platform]
        : []

  return Array.from(
    new Set(
      rawPlatforms
        .map(platform => platform?.trim())
        .filter((platform): platform is string => Boolean(platform))
    )
  )
})

const canSyncUpstream = computed(() => {
  if (props.accountId) {
    if (normalizedPlatforms.value.length === 0) return true
    return normalizedPlatforms.value.some(supportsUpstreamModelSync)
  }
  if (props.syncCredentials) {
    return supportsUpstreamModelSync(props.syncCredentials.platform)
  }
  return false
})

const canTestModels = computed(() => Boolean(props.accountId || props.syncCredentials))

const hasTestResults = computed(() => Object.keys(modelTestResults.value).length > 0)

const testTotalCount = computed(() => Object.keys(modelTestResults.value).length)

const testCompletedCount = computed(() =>
  Object.values(modelTestResults.value).filter(r => r.status === 'success' || r.status === 'failed').length
)

const passedModels = computed(() =>
  props.modelValue
    .filter(m => modelTestResults.value[m]?.status === 'success')
    .map(m => ({ model: m, ...modelTestResults.value[m] }))
)

const failedModels = computed(() =>
  props.modelValue
    .filter(m => modelTestResults.value[m]?.status === 'failed')
    .map(m => ({ model: m, ...modelTestResults.value[m] }))
)

const allFailedSelected = computed(
  () =>
    failedModels.value.length > 0 &&
    failedModels.value.every(item => selectedFailedModels.value.includes(item.model))
)

const getModelChipClass = (model: string) => {
  const status = modelTestResults.value[model]?.status
  if (status === 'success') {
    return 'bg-emerald-50 text-emerald-700 ring-1 ring-emerald-200 dark:bg-emerald-900/25 dark:text-emerald-300 dark:ring-emerald-800'
  }
  if (status === 'failed') {
    return 'bg-red-50 text-red-700 ring-1 ring-red-200 dark:bg-red-900/25 dark:text-red-300 dark:ring-red-800'
  }
  if (status === 'testing') {
    return 'bg-indigo-50 text-indigo-700 ring-1 ring-indigo-200 dark:bg-indigo-900/25 dark:text-indigo-300 dark:ring-indigo-800'
  }
  return 'bg-gray-100 text-gray-700 dark:bg-dark-600 dark:text-gray-300'
}

const getModelChipTitle = (model: string): string | undefined => {
  const entry = modelTestResults.value[model]
  if (!entry) return undefined
  if (entry.status === 'success') {
    return entry.latencyMs !== undefined ? `${model} (${entry.latencyMs}ms)` : model
  }
  if (entry.status === 'failed') {
    return entry.error ? `${model}: ${entry.error}` : model
  }
  return undefined
}

const availableOptions = computed(() => {
  if (normalizedPlatforms.value.length === 0) {
    return allModels
  }

  const allowedModels = new Set<string>()
  for (const platform of normalizedPlatforms.value) {
    for (const model of getModelsByPlatform(platform)) {
      allowedModels.add(model)
    }
  }

  return allModels.filter(model => allowedModels.has(model.value))
})

const isVideoPlatform = computed(() => normalizedPlatforms.value.includes('video'))

const videoVendorGroups = computed(() => {
  if (!isVideoPlatform.value) return []
  const selected = new Set(props.modelValue)
  return VIDEO_VENDORS.map(vendor => {
    const models = getVideoModelsByVendor(vendor.id)
    const selectedCount = models.filter(m => selected.has(m)).length
    return {
      id: vendor.id,
      label: getVideoVendorLabel(vendor, activeLocale.value),
      models,
      selectedCount,
      totalCount: models.length,
      allSelected: models.length > 0 && selectedCount === models.length
    }
  }).filter(v => v.totalCount > 0)
})

const toggleVideoVendor = (vendorId: VideoVendorId) => {
  const vendorModels = getVideoModelsByVendor(vendorId)
  const selected = new Set(props.modelValue)
  const allSelected = vendorModels.every(m => selected.has(m))
  if (allSelected) {
    const removeSet = new Set(vendorModels)
    emit('update:modelValue', props.modelValue.filter(m => !removeSet.has(m)))
    return
  }
  const merged = [...props.modelValue]
  for (const m of vendorModels) {
    if (!selected.has(m)) merged.push(m)
  }
  emit('update:modelValue', merged)
}

const filteredModels = computed(() => {
  const query = searchQuery.value.toLowerCase().trim()
  if (!query) return availableOptions.value
  return availableOptions.value.filter(
    m =>
      m.value.toLowerCase().includes(query) ||
      m.label.toLowerCase().includes(query) ||
      (isVideoPlatform.value && matchesVideoVendorQuery(m.value, query))
  )
})

const toggleDropdown = () => {
  showDropdown.value = !showDropdown.value
  if (!showDropdown.value) searchQuery.value = ''
}

const removeModel = (model: string) => {
  emit('update:modelValue', props.modelValue.filter(m => m !== model))
}

const toggleModel = (model: string) => {
  if (props.modelValue.includes(model)) {
    removeModel(model)
  } else {
    emit('update:modelValue', [...props.modelValue, model])
  }
}

const copyModelId = async (model: string) => {
  await copyToClipboard(model)
}

const addCustom = () => {
  const model = customModel.value.trim()
  if (!model) return
  if (model.includes('*')) {
    appStore.showInfo(t('admin.accounts.modelWildcardNotSupported'))
    return
  }
  if (props.modelValue.includes(model)) {
    appStore.showInfo(t('admin.accounts.modelExists'))
    return
  }
  const conflict = props.modelMappings?.find(mapping => mapping.from.trim() === model && mapping.to.trim() && mapping.to.trim() !== model)
  if (conflict) {
    appStore.showInfo(t('admin.accounts.modelMappingConflict', { from: model, to: conflict.to.trim() }))
    return
  }
  emit('update:modelValue', [...props.modelValue, model])
  customModel.value = ''
}

const handleEnter = () => {
  if (!isComposing.value) addCustom()
}

const fillRelated = () => {
  const newModels = [...props.modelValue]
  for (const platform of normalizedPlatforms.value) {
    for (const model of getModelsByPlatform(platform)) {
      if (!newModels.includes(model)) {
        newModels.push(model)
      }
    }
  }
  emit('update:modelValue', newModels)
}

const syncUpstreamModels = async () => {
  if (isSyncingUpstream.value || !canSyncUpstream.value) return

  const syncVersion = upstreamSyncVersion
  const accountId = props.accountId
  const previewCredentials = props.syncCredentials
  const isCurrentSync = () => syncVersion === upstreamSyncVersion
  isSyncingUpstream.value = true
  try {
    let result
    if (accountId) {
      result = await accountsAPI.syncUpstreamModels(accountId)
    } else if (previewCredentials) {
      result = await accountsAPI.syncUpstreamModelsPreview(previewCredentials as SyncUpstreamPreviewParams)
    } else {
      return
    }
    if (!isCurrentSync()) return

    if (result.discovery_source === 'configured_fallback') {
      appStore.showWarning(t('admin.accounts.grokModelDiagnostics.configuredFallback'))
      return
    }

    const upstreamModels = result.models.map(model => model.trim()).filter(Boolean)
    if (upstreamModels.length === 0) {
      appStore.showInfo(t('admin.accounts.syncUpstreamModelsEmpty'))
      return
    }

    if (!accountId) {
      emit('upstream-synced')
    }

    const newModels = [...props.modelValue]
    let addedCount = 0
    for (const model of upstreamModels) {
      if (!newModels.includes(model)) {
        newModels.push(model)
        addedCount += 1
      }
    }

    emit('update:modelValue', newModels)
    const warnings = result.warnings ?? []
    const hasPartialMetadata = warnings.some(
      warning => warning.code === 'upstream_model_metadata_partial'
    )
    const hasIncompleteMetadata = warnings.some(
      warning => warning.code === 'upstream_model_metadata_incomplete'
    )
    if (hasIncompleteMetadata) {
      appStore.showWarning(t('admin.accounts.syncUpstreamModelsMetadataIncomplete'))
      return
    }
    if (addedCount > 0) {
      appStore.showSuccess(t('admin.accounts.syncUpstreamModelsSuccess', { count: addedCount, total: upstreamModels.length }))
    } else {
      appStore.showInfo(t('admin.accounts.syncUpstreamModelsNoChanges', { count: upstreamModels.length }))
    }
    if (hasPartialMetadata) {
      appStore.showWarning(t('admin.accounts.syncUpstreamModelsMetadataPartial'))
    }
  } catch (error) {
    if (!isCurrentSync()) return
    const message = extractApiErrorMessage(error, t('admin.accounts.syncUpstreamModelsFailed'))
    appStore.showError(t('admin.accounts.syncUpstreamModelsError', { message }))
  } finally {
    if (isCurrentSync()) {
      isSyncingUpstream.value = false
      if (accountId) {
        emit('upstream-sync-finished')
      }
    }
  }
}

const testWhitelistModels = async (targetModels?: string[]) => {
  if (isTestingModels.value || !canTestModels.value) return
  const modelsToTest = (targetModels ?? props.modelValue).map(m => m.trim()).filter(Boolean)
  if (modelsToTest.length === 0) return

  const currentVersion = ++modelTestVersion
  const isCurrentRun = () => currentVersion === modelTestVersion
  const accountId = props.accountId
  const previewCredentials = props.syncCredentials
  const overrides = props.testOverrides

  const controller = new AbortController()
  modelTestAbortController = controller
  isTestingModels.value = true

  // Preserve previous passed results when retrying failed models only; reset on full run.
  const nextResults: Record<string, ModelProbeEntry> = targetModels
    ? { ...modelTestResults.value }
    : {}
  for (const model of modelsToTest) {
    nextResults[model] = { status: 'pending' }
  }
  modelTestResults.value = nextResults
  selectedFailedModels.value = targetModels
    ? selectedFailedModels.value.filter(m => !modelsToTest.includes(m))
    : []

  let cursor = 0
  const runWorker = async () => {
    while (isCurrentRun()) {
      const idx = cursor++
      if (idx >= modelsToTest.length) break
      const model = modelsToTest[idx]

      modelTestResults.value = {
        ...modelTestResults.value,
        [model]: { status: 'testing' }
      }

      try {
        let result
        if (accountId) {
          result = await accountsAPI.testAccountModel(
            accountId,
            {
              model_id: model,
              ...(overrides?.base_url ? { base_url: overrides.base_url } : {}),
              ...(overrides?.api_key ? { api_key: overrides.api_key } : {})
            },
            { signal: controller.signal }
          )
        } else if (previewCredentials) {
          result = await accountsAPI.testAccountModelPreview(
            {
              platform: previewCredentials.platform,
              type: previewCredentials.type,
              base_url: previewCredentials.base_url,
              api_key: previewCredentials.api_key,
              proxy_id: previewCredentials.proxy_id,
              model_id: model
            },
            { signal: controller.signal }
          )
        } else {
          return
        }

        if (!isCurrentRun()) return

        const passed = result.status === 'success'
        modelTestResults.value = {
          ...modelTestResults.value,
          [model]: {
            status: passed ? 'success' : 'failed',
            latencyMs: result.latency_ms,
            error: passed ? undefined : result.error || t('admin.accounts.modelTestUnknownError')
          }
        }
        if (!passed && !selectedFailedModels.value.includes(model)) {
          selectedFailedModels.value = [...selectedFailedModels.value, model]
        }
      } catch (error: unknown) {
        if (!isCurrentRun() || controller.signal.aborted) return
        const message = extractApiErrorMessage(error, t('admin.accounts.modelTestUnknownError'))
        modelTestResults.value = {
          ...modelTestResults.value,
          [model]: {
            status: 'failed',
            error: message
          }
        }
        if (!selectedFailedModels.value.includes(model)) {
          selectedFailedModels.value = [...selectedFailedModels.value, model]
        }
      }
    }
  }

  const workerCount = Math.min(MODEL_TEST_CONCURRENCY, modelsToTest.length)
  try {
    await Promise.all(Array.from({ length: workerCount }, () => runWorker()))
  } finally {
    if (isCurrentRun()) {
      isTestingModels.value = false
      if (modelTestAbortController === controller) {
        modelTestAbortController = null
      }
      const passedCount = passedModels.value.length
      const failedCount = failedModels.value.length
      if (failedCount === 0 && passedCount > 0) {
        appStore.showSuccess(t('admin.accounts.modelTestAllPassed', { count: passedCount }))
      } else if (failedCount > 0) {
        appStore.showWarning(
          t('admin.accounts.modelTestPartialToast', { passed: passedCount, failed: failedCount })
        )
      }
    }
  }
}

const retryFailedModels = async () => {
  const targets = failedModels.value.map(item => item.model)
  if (targets.length === 0) return
  await testWhitelistModels(targets)
}

const toggleFailedSelection = (model: string) => {
  if (selectedFailedModels.value.includes(model)) {
    selectedFailedModels.value = selectedFailedModels.value.filter(m => m !== model)
  } else {
    selectedFailedModels.value = [...selectedFailedModels.value, model]
  }
}

const toggleSelectAllFailed = () => {
  if (allFailedSelected.value) {
    selectedFailedModels.value = []
  } else {
    selectedFailedModels.value = failedModels.value.map(item => item.model)
  }
}

const removeSelectedFailedModels = () => {
  if (selectedFailedModels.value.length === 0) return
  const toRemove = new Set(selectedFailedModels.value)
  const remaining = props.modelValue.filter(m => !toRemove.has(m))
  const removedCount = props.modelValue.length - remaining.length
  emit('update:modelValue', remaining)
  selectedFailedModels.value = []
  if (removedCount > 0) {
    appStore.showSuccess(
      t('admin.accounts.removedFailedModelsSuccess', {
        removed: removedCount,
        kept: remaining.length
      })
    )
  }
}

defineExpose({
  syncUpstreamModels,
  isSyncingUpstream,
  testWhitelistModels,
  stopModelTesting,
  isTestingModels
})

const clearAll = () => {
  clearTestResults()
  emit('update:modelValue', [])
}

</script>
