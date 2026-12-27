<template>
  <section class="w-full space-y-5">
    <header
      class="page-header mb-0 flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-default bg-default p-5 shadow-none sm:p-6"
    >
      <div class="min-w-0">
        <h2 class="page-title flex items-center gap-2 text-lg font-semibold text-highlighted">
          <span class="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-default bg-muted text-primary">
            <Icon name="chart" size="sm" />
          </span>
          {{ t('channelMonitorV2.settings.title') }}
        </h2>
        <p class="page-description mt-1.5 text-xs leading-5 text-muted">
          {{ t('channelMonitorV2.settings.description') }}
        </p>
      </div>
      <button
        type="button"
        class="btn btn-primary"
        :disabled="saving || !dirty"
        @click="save"
      >
        <Icon name="check" size="sm" />
        {{ t('channelMonitorV2.settings.save') }}
      </button>
    </header>

    <div
      v-if="!systemModeV2"
      class="rounded-xl border border-amber-200 bg-amber-50/90 px-4 py-3 text-sm text-amber-900 dark:border-amber-800/50 dark:bg-amber-900/20 dark:text-amber-100"
      role="status"
    >
      {{
        t('channelMonitorV2.settings.modeBanner', {
          mode: systemModeLabel,
          modeV2: t('channelMonitorV2.settings.modeV2'),
        })
      }}
      <router-link class="ml-1 font-medium underline" to="/admin/settings">{{ t('admin.settings.tabs.features') }}</router-link>
    </div>

    <div
      v-if="loading"
      class="card flex min-h-[200px] items-center justify-center !rounded-2xl border border-default bg-default text-sm text-muted shadow-none"
    >
      <span class="animate-pulse">{{ t('channelMonitorV2.settings.loading') }}</span>
    </div>

    <template v-else-if="draft">
      <div class="card divide-y divide-default !rounded-2xl border border-default bg-default shadow-none">
        <div class="flex flex-wrap items-center justify-between gap-4 px-5 py-4">
          <div>
            <strong class="text-sm font-semibold text-highlighted">{{ t('channelMonitorV2.settings.enableTitle') }}</strong>
            <p class="mt-0.5 text-xs text-muted">
              {{ t('channelMonitorV2.settings.enableHint') }}
            </p>
          </div>
          <Toggle v-model="draft.enabled" />
        </div>
        <div class="flex flex-wrap items-center justify-between gap-4 px-5 py-4">
          <div>
            <strong class="text-sm font-semibold text-highlighted">{{ t('channelMonitorV2.settings.refreshTitle') }}</strong>
            <p class="mt-0.5 text-xs text-muted">{{ t('channelMonitorV2.settings.refreshHint') }}</p>
          </div>
          <div class="tabs inline-flex w-auto" role="group" :aria-label="t('channelMonitorV2.settings.refreshAria')">
            <button
              type="button"
              class="tab"
              :class="draft.refresh_interval_seconds === 60 ? 'tab-active' : ''"
              @click="draft.refresh_interval_seconds = 60"
            >
              1 min
            </button>
            <button
              type="button"
              class="tab"
              :class="draft.refresh_interval_seconds === 300 ? 'tab-active' : ''"
              @click="draft.refresh_interval_seconds = 300"
            >
              5 min
            </button>
          </div>
        </div>
      </div>

      <div class="card overflow-hidden !rounded-2xl border border-default bg-default shadow-none">
        <div class="card-header border-b border-default !py-3">
          <h3 class="text-sm font-semibold text-highlighted">{{ t('channelMonitorV2.settings.platformsTitle') }}</h3>
          <p class="mt-0.5 text-xs text-muted">
            {{ t('channelMonitorV2.settings.platformsHint') }}
          </p>
          <div v-if="availablePlatforms.length" class="mt-3 flex flex-wrap items-center gap-2">
            <Select
              v-model="selectedPlatform"
              class="min-w-48"
              :options="availablePlatforms"
              :aria-label="t('channelMonitorV2.settings.selectPlatform')"
              :placeholder="t('channelMonitorV2.settings.selectPlatform')"
              :disabled="saving"
            />
            <button
              type="button"
              class="btn btn-secondary btn-sm"
              :disabled="saving || !selectedPlatform"
              @click="addPlatform"
            >
              {{ t('channelMonitorV2.settings.addPlatform') }}
            </button>
          </div>
        </div>
        <div class="divide-y divide-default">
          <div
            v-for="platform in draft.platforms"
            :key="platform.platform"
            class="grid grid-cols-1 items-center gap-3 px-5 py-3 sm:grid-cols-[auto_7rem_minmax(0,1fr)_auto]"
          >
            <Toggle v-model="platform.enabled" />
            <strong class="text-sm font-medium text-highlighted">{{ platformLabel(platform.platform) }}</strong>
            <input
              class="input"
              :value="platform.models.join(', ')"
              type="text"
              :aria-label="`${platformLabel(platform.platform)} ${t('channelMonitorV2.filters.model')}`"
              :placeholder="t('channelMonitorV2.settings.modelsPlaceholder')"
              @change="setModels(platform, $event)"
            />
            <span
              class="badge justify-self-start sm:justify-self-end"
              :class="platform.models.length ? 'badge-gray' : 'badge badge-primary'"
            >
              {{ platform.models.length ? t('channelMonitorV2.settings.badgeWhitelist') : t('channelMonitorV2.settings.badgeAllModels') }}
            </span>
          </div>
        </div>
      </div>

      <div class="card overflow-hidden !rounded-2xl border border-default bg-default shadow-none">
        <div class="card-header flex flex-wrap items-center justify-between gap-2 border-b border-default !py-3">
          <div>
            <h3 class="text-sm font-semibold text-highlighted">{{ t('channelMonitorV2.settings.groupsTitle') }}</h3>
            <p class="mt-0.5 text-xs text-muted">
              {{
                draft.group_ids.length
                  ? t('channelMonitorV2.settings.groupsSelected', { count: draft.group_ids.length })
                  : t('channelMonitorV2.settings.groupsAll')
              }}
            </p>
          </div>
          <button
            v-if="draft.group_ids.length"
            type="button"
            class="btn btn-ghost btn-sm"
            @click="draft.group_ids = []"
          >
            {{ t('channelMonitorV2.settings.groupsAll') }}
          </button>
        </div>
        <div class="max-h-[min(40vh,280px)] overflow-y-auto px-3 py-2 sm:px-4">
          <div class="grid grid-cols-1 gap-1 sm:grid-cols-2">
            <label
              v-for="group in groups"
              :key="group.id"
              class="flex cursor-pointer items-center gap-3 rounded-xl px-3 py-2.5 text-sm transition hover:bg-elevated"
            >
              <input
                type="checkbox"
                class="h-4 w-4 rounded border-accented text-primary focus:ring-primary/40"
                :checked="draft.group_ids.includes(group.id)"
                @change="toggleGroup(group.id)"
              />
              <span class="min-w-0 flex-1 truncate font-medium text-highlighted">{{ group.name }}</span>
              <small class="shrink-0 text-xs tabular-nums text-muted">{{ platformLabel(group.platform) }} · #{{ group.id }}</small>
            </label>
          </div>
          <p v-if="groups.length === 0" class="empty-state py-8 text-sm text-muted">{{ t('channelMonitorV2.settings.groupsEmpty') }}</p>
        </div>
      </div>

      <div class="card overflow-hidden !rounded-2xl border border-default bg-default shadow-none">
        <div class="card-header border-b border-default !py-3">
          <h3 class="text-sm font-semibold text-highlighted">{{ t('channelMonitorV2.settings.errorsTitle') }}</h3>
          <p class="mt-0.5 text-xs text-muted">
            {{ t('channelMonitorV2.settings.errorsHint') }}
          </p>
        </div>
        <div class="max-h-[min(40vh,320px)] overflow-y-auto px-3 py-2 sm:px-4">
          <div class="grid grid-cols-1 gap-1 sm:grid-cols-2">
            <label
              v-for="category in errorCategories"
              :key="category"
              class="flex cursor-pointer items-center gap-3 rounded-xl px-3 py-2.5 text-sm transition hover:bg-elevated"
            >
              <input
                type="checkbox"
                class="h-4 w-4 rounded border-accented text-primary focus:ring-primary/40"
                :checked="isCategoryIgnored(category)"
                @change="toggleIgnoredCategory(category)"
              />
              <span class="min-w-0 flex-1 truncate font-medium text-highlighted">
                {{ categoryLabel(category) }}
              </span>
              <small class="shrink-0 font-mono text-[10px] text-muted">{{ category }}</small>
            </label>
          </div>
        </div>
        <div class="border-t border-default px-5 py-3 text-xs tabular-nums text-muted">
          {{
            t('channelMonitorV2.settings.ignoredSummary', {
              ignored: draft.ignored_error_categories?.length || 0,
              counted: countedErrorCategoryCount,
            })
          }}
        </div>
      </div>

      <div class="card overflow-hidden !rounded-2xl border border-default bg-default shadow-none">
        <div class="card-header border-b border-default !py-3">
          <h3 class="text-sm font-semibold text-highlighted">{{ t('channelMonitorV2.settings.healthTitle') }}</h3>
          <p class="mt-0.5 text-xs text-muted">
            {{ t('channelMonitorV2.settings.healthHint') }}
          </p>
        </div>
        <div class="grid grid-cols-1 gap-4 px-5 py-4 sm:grid-cols-2 lg:grid-cols-4">
          <label class="block">
            <span class="input-label">{{ t('channelMonitorV2.settings.fields.minimumSample') }}</span>
            <input v-model.number="draft.health_thresholds.minimum_sample" class="input tabular-nums" type="number" min="1" max="10000" />
          </label>
          <label class="block">
            <span class="input-label">{{ t('channelMonitorV2.settings.fields.warningError') }}</span>
            <input v-model.number="warningErrorPercent" class="input tabular-nums" type="number" min="0" max="100" step="0.1" />
          </label>
          <label class="block">
            <span class="input-label">{{ t('channelMonitorV2.settings.fields.criticalError') }}</span>
            <input v-model.number="criticalErrorPercent" class="input tabular-nums" type="number" min="0" max="100" step="0.1" />
          </label>
          <label class="block">
            <span class="input-label">{{ t('channelMonitorV2.settings.fields.targetTtft') }}</span>
            <input v-model.number="draft.health_thresholds.target_ttft_ms" class="input tabular-nums" type="number" min="1" step="100" />
          </label>
          <label class="block">
            <span class="input-label">{{ t('channelMonitorV2.settings.fields.warningTtft') }}</span>
            <input v-model.number="draft.health_thresholds.warning_ttft_ms" class="input tabular-nums" type="number" min="1" step="100" />
          </label>
          <label class="block">
            <span class="input-label">{{ t('channelMonitorV2.settings.fields.criticalTtft') }}</span>
            <input v-model.number="draft.health_thresholds.critical_ttft_ms" class="input tabular-nums" type="number" min="1" step="100" />
          </label>
          <label class="block">
            <span class="input-label">{{ t('channelMonitorV2.settings.fields.warningCache') }}</span>
            <input v-model.number="warningCachePercent" class="input tabular-nums" type="number" min="0" max="100" step="0.1" />
          </label>
          <label class="block">
            <span class="input-label">{{ t('channelMonitorV2.settings.fields.criticalCache') }}</span>
            <input v-model.number="criticalCachePercent" class="input tabular-nums" type="number" min="0" max="100" step="0.1" />
          </label>
          <label class="block">
            <span class="input-label">{{ t('channelMonitorV2.settings.fields.warningGeneration') }}</span>
            <input v-model.number="draft.health_thresholds.warning_generation_ms" class="input tabular-nums" type="number" min="1" step="1000" />
          </label>
          <label class="block">
            <span class="input-label">{{ t('channelMonitorV2.settings.fields.criticalGeneration') }}</span>
            <input v-model.number="draft.health_thresholds.critical_generation_ms" class="input tabular-nums" type="number" min="1" step="1000" />
          </label>
        </div>
        <div class="space-y-4 border-t border-default px-5 py-4">
          <div class="flex flex-wrap items-start justify-between gap-3"><div><h4 class="text-sm font-semibold text-highlighted">{{ t('channelMonitorV2.settings.generationOverrides') }}</h4><p class="mt-1 text-xs leading-6 text-muted">{{ t('channelMonitorV2.settings.generationHint') }}</p></div><button type="button" class="btn btn-secondary btn-sm" :disabled="(draft.health_thresholds.generation_overrides?.length || 0) >= 200" @click="addGenerationOverride">{{ t('channelMonitorV2.settings.addOverride') }}</button></div>
          <div v-for="(rule, index) in draft.health_thresholds.generation_overrides || []" :key="index" class="grid gap-3 rounded-xl border border-default bg-muted/40 p-4 sm:grid-cols-2 lg:grid-cols-3">
            <label><span class="input-label">{{ t('channelMonitorV2.filters.platform') }}</span><select v-model="rule.platform" class="input"><option value="">{{ t('channelMonitorV2.settings.anyPlatform') }}</option><option v-for="option in CONCRETE_PLATFORM_OPTIONS" :key="option.value" :value="option.value">{{ platformLabel(option.value) }}</option></select></label>
            <label><span class="input-label">{{ t('channelMonitorV2.filters.model') }}</span><input v-model.trim="rule.model" class="input" :placeholder="t('channelMonitorV2.settings.exactModel')" maxlength="256" /></label>
            <label><span class="input-label">{{ t('channelMonitorV2.filters.group') }}</span><select v-model.number="rule.group_id" class="input"><option :value="undefined">{{ t('channelMonitorV2.availability.allGroups') }}</option><option v-for="group in groups" :key="group.id" :value="group.id">{{ group.name }}</option></select></label>
            <label><span class="input-label">{{ t('channelMonitorV2.settings.fields.warningGeneration') }}</span><input v-model.number="rule.warning_generation_ms" class="input tabular-nums" type="number" min="1" step="1000" /></label>
            <label><span class="input-label">{{ t('channelMonitorV2.settings.fields.criticalGeneration') }}</span><input v-model.number="rule.critical_generation_ms" class="input tabular-nums" type="number" min="1" step="1000" /></label>
            <button type="button" class="btn btn-ghost self-end" @click="draft.health_thresholds.generation_overrides?.splice(index, 1)">{{ t('channelMonitorV2.settings.removeOverride') }}</button>
          </div>
        </div>
      </div>

      <div class="space-y-2">
        <div class="rounded-2xl border border-primary/25 bg-primary/8 px-4 py-3 text-sm text-highlighted">
          <template v-if="namedModelCount === 0">
            {{ t('channelMonitorV2.settings.namedModelsEmpty') }}
          </template>
          <template v-else>
            {{ t('channelMonitorV2.settings.namedModelsCount', { count: namedModelCount }) }}
          </template>
        </div>
        <div class="rounded-2xl border border-default bg-muted px-4 py-3 text-xs text-muted">
          <p class="font-medium text-highlighted">{{ t('channelMonitorV2.settings.userContractTitle') }}</p>
          <ul class="mt-1.5 list-disc space-y-0.5 pl-4">
            <li>{{ t('channelMonitorV2.settings.userContract.health') }}</li>
            <li>{{ t('channelMonitorV2.settings.userContract.trend') }}</li>
            <li>{{ t('channelMonitorV2.settings.userContract.latency') }}</li>
            <li>{{ t('channelMonitorV2.settings.userContract.models') }}</li>
          </ul>
        </div>
      </div>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Select from '@/components/common/Select.vue'
import { CONCRETE_PLATFORM_OPTIONS } from '@/constants/platforms'
import Toggle from '@/components/common/Toggle.vue'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import { getChannelMonitorMode, isChannelMonitorV2Mode } from '@/utils/featureFlags'
import {
  getConfig,
  updateConfig,
  MONITOR_ERROR_CATEGORIES,
  type MonitorConfig,
} from '@/api/channelMonitorV2'
import { adminAPI } from '@/api/admin'
import type { AdminGroup } from '@/types'

const { t, te } = useI18n()
const appStore = useAppStore()
const loading = ref(true)
const saving = ref(false)
const draft = ref<MonitorConfig | null>(null)
const original = ref('')
const groups = ref<AdminGroup[]>([])
const selectedPlatform = ref('')
const availablePlatforms = computed(() =>
  CONCRETE_PLATFORM_OPTIONS.filter(
    (option) => !draft.value?.platforms.some((platform) => platform.platform === option.value)
  )
)

function addPlatform() {
  if (!draft.value || !availablePlatforms.value.some((option) => option.value === selectedPlatform.value)) return
  draft.value.platforms.push({ platform: selectedPlatform.value, enabled: true, models: [] })
  selectedPlatform.value = ''
}

const dirty = computed(() => (draft.value ? JSON.stringify(draft.value) !== original.value : false))
const namedModelCount = computed(
  () => draft.value?.platforms.filter((p) => p.enabled).reduce((sum, p) => sum + p.models.length, 0) || 0
)
const errorCategories = MONITOR_ERROR_CATEGORIES
const countedErrorCategoryCount = computed(
  () => errorCategories.length - (draft.value?.ignored_error_categories?.length || 0)
)
/** System settings mode must be v2 for aggregation to run; config remains editable for prep. */
const systemModeV2 = computed(() => isChannelMonitorV2Mode())
const systemModeLabel = computed(() => {
  if (!appStore.cachedPublicSettings?.channel_monitor_enabled) {
    return t('channelMonitorV2.settings.modeClosed')
  }
  return getChannelMonitorMode() === 'v1'
    ? t('channelMonitorV2.settings.modeV1')
    : t('channelMonitorV2.settings.modeV2')
})
const defaultThresholds = {
  minimum_sample: 50,
  warning_error_rate: 0.05,
  critical_error_rate: 0.20,
  target_ttft_ms: 3000,
  warning_ttft_ms: 3000,
  critical_ttft_ms: 10000,
  warning_cache_rate: 0,
  critical_cache_rate: 0,
  warning_generation_ms: 60000,
  critical_generation_ms: 180000,
  error_weight: 0.60,
  ttft_weight: 0.20,
  cache_weight: 0.20,
}

/** Factory ignored categories (matches backend DefaultChannelMonitorV2IgnoredErrorCategories). */
const defaultIgnoredErrorCategories = [
  'authentication',
  'client_cancelled',
  'content_policy',
  'context_limit',
  'group_access',
  'model_unsupported',
  'not_found',
  'quota_or_balance',
] as const
function addGenerationOverride() {
  if (!draft.value) return
  const thresholds = draft.value.health_thresholds
  if (!thresholds.generation_overrides) thresholds.generation_overrides = []
  thresholds.generation_overrides.push({ platform: '', model: '', warning_generation_ms: thresholds.warning_generation_ms || 60000, critical_generation_ms: thresholds.critical_generation_ms || 180000 })
}
function validGenerationThresholds(config: MonitorConfig) {
  const thresholds = config.health_thresholds
  const validPair = (warning: unknown, critical: unknown) => typeof warning === 'number' && Number.isSafeInteger(warning) && warning > 0 && typeof critical === 'number' && Number.isSafeInteger(critical) && critical > warning
  if (!validPair(thresholds.warning_generation_ms, thresholds.critical_generation_ms)) return false
  const seen = new Set<string>()
  for (const rule of thresholds.generation_overrides || []) {
    const platform = rule.platform?.trim() || ''
    const model = rule.model?.trim() || ''
    if ((!platform && !model && !rule.group_id) || !validPair(rule.warning_generation_ms, rule.critical_generation_ms)) return false
    const selector = JSON.stringify([platform, model, rule.group_id || 0])
    if (seen.has(selector)) return false
    seen.add(selector)
  }
  return true
}
function percentModel(key: 'warning_error_rate' | 'critical_error_rate' | 'warning_cache_rate' | 'critical_cache_rate') {
  return computed({
    get: () => ((draft.value?.health_thresholds?.[key] ?? defaultThresholds[key]) * 100),
    set: (value: number) => {
      if (!draft.value) return
      draft.value.health_thresholds[key] = Math.max(0, Math.min(100, Number(value) || 0)) / 100
    },
  })
}
const warningErrorPercent = percentModel('warning_error_rate')
const criticalErrorPercent = percentModel('critical_error_rate')
const warningCachePercent = percentModel('warning_cache_rate')
const criticalCachePercent = percentModel('critical_cache_rate')

function setModels(platform: MonitorConfig['platforms'][number], event: Event) {
  platform.models = [
    ...new Set(
      (event.target as HTMLInputElement).value
        .split(',')
        .map((v) => v.trim())
        .filter(Boolean)
    ),
  ].sort()
}

function toggleGroup(id: number) {
  if (!draft.value) return
  draft.value.group_ids = draft.value.group_ids.includes(id)
    ? draft.value.group_ids.filter((value) => value !== id)
    : [...draft.value.group_ids, id].sort((a, b) => a - b)
}

function isCategoryIgnored(category: string): boolean {
  return Boolean(draft.value?.ignored_error_categories?.includes(category))
}

function toggleIgnoredCategory(category: string) {
  if (!draft.value) return
  const current = new Set(draft.value.ignored_error_categories || [])
  if (current.has(category)) current.delete(category)
  else current.add(category)
  draft.value.ignored_error_categories = [...current].sort()
}

function categoryLabel(category: string) {
  const key = `channelMonitorV2.errorCategories.${category}`
  return te(key) ? t(key) : category
}

function platformLabel(value: string) {
  return (
    {
      anthropic: 'Claude',
      openai: 'OpenAI',
      grok: 'Grok',
      kiro: 'Kiro',
      gemini: 'Gemini',
      antigravity: 'Antigravity',
      kimi: 'Kimi',
      zhipu: 'Zhipu GLM',
      deepseek: 'DeepSeek',
      minimax: 'MiniMax',
      composite: 'Composite',
    } as Record<string, string>
  )[value] || value
}

function normalizeConfig(value: MonitorConfig): MonitorConfig {
  const ignored = value.ignored_error_categories
  return {
    ...value,
    health_thresholds: { ...defaultThresholds, ...(value.health_thresholds || {}) },
    // Preserve explicit empty arrays from the server (operator cleared all).
    ignored_error_categories: [
      ...(ignored == null ? [...defaultIgnoredErrorCategories] : ignored),
    ].sort(),
  }
}

async function load() {
  loading.value = true
  try {
    const [value, groupRows] = await Promise.all([getConfig(), adminAPI.groups.getAllIncludingInactive()])
    const normalized = normalizeConfig(value)
    draft.value = structuredClone(normalized)
    groups.value = groupRows
    original.value = JSON.stringify(normalized)
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('channelMonitorV2.settings.loadFailed')))
  } finally {
    loading.value = false
  }
}

async function save() {
  if (!draft.value) return
  if (!validGenerationThresholds(draft.value)) {
    appStore.showError(t('channelMonitorV2.settings.invalidGeneration'))
    return
  }
  saving.value = true
  try {
    const payload = normalizeConfig(draft.value)
    const value = await updateConfig(payload)
    const normalized = normalizeConfig(value)
    draft.value = structuredClone(normalized)
    original.value = JSON.stringify(normalized)
    appStore.showSuccess(t('channelMonitorV2.settings.saveSuccess'))
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('channelMonitorV2.settings.saveFailed')))
    await load()
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>
