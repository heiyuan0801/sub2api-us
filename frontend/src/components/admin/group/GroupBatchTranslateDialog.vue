<template>
  <BaseDialog
    :show="show"
    :title="t('admin.groups.batchTranslate.title')"
    width="normal"
    :z-index="zIndex"
    :close-on-escape="true"
    :show-close-button="true"
    @close="handleClose"
  >
    <div class="space-y-4">
      <p class="text-sm text-muted-foreground">
        {{ t('admin.groups.batchTranslate.description') }}
      </p>

      <div class="space-y-2">
        <div class="flex items-center justify-between gap-2">
          <span class="input-label mb-0">
            {{ t('admin.groups.batchTranslate.targetLocales') }}
          </span>
          <div class="flex items-center gap-3 text-xs">
            <button
              type="button"
              data-testid="batch-translate-select-all"
              class="text-primary hover:underline disabled:opacity-50"
              :disabled="running"
              @click="selectAllLocales"
            >
              {{ t('admin.groups.batchTranslate.selectAll') }}
            </button>
            <button
              type="button"
              data-testid="batch-translate-clear-all"
              class="text-muted-foreground hover:text-foreground hover:underline disabled:opacity-50"
              :disabled="running"
              @click="clearLocales"
            >
              {{ t('admin.groups.batchTranslate.clearSelection') }}
            </button>
          </div>
        </div>

        <div class="grid grid-cols-1 gap-1.5 sm:grid-cols-2">
          <label
            v-for="locale in availableLocales"
            :key="locale.code"
            class="flex cursor-pointer items-center justify-between gap-2 rounded-lg border border-border/80 bg-card px-3 py-2 text-xs transition-colors hover:bg-accent/50"
          >
            <span class="flex min-w-0 items-center gap-2">
              <input
                v-model="selectedLocales"
                type="checkbox"
                :value="locale.code"
                :disabled="running"
                :data-testid="`batch-translate-locale-${locale.code}`"
                class="rounded border-input accent-primary"
              />
              <span class="truncate font-medium text-foreground">{{ locale.name }}</span>
            </span>
            <span class="shrink-0 font-mono text-[10px] text-muted-foreground">{{ locale.code }}</span>
          </label>
        </div>
      </div>

      <div class="rounded-lg border border-border bg-muted/30 p-3">
        <label class="flex cursor-pointer items-start gap-2.5 text-xs text-foreground">
          <input
            v-model="overwrite"
            type="checkbox"
            :disabled="running"
            data-testid="batch-translate-overwrite"
            class="mt-0.5 rounded border-input accent-primary"
          />
          <span>
            <span class="block font-medium">
              {{ t('admin.groups.batchTranslate.overwriteLabel') }}
            </span>
            <span class="mt-0.5 block text-[11px] text-muted-foreground">
              {{ t('admin.groups.batchTranslate.overwriteHint') }}
            </span>
          </span>
        </label>
      </div>

      <AAlert v-if="errorMessage" type="error" data-testid="batch-translate-error" :show-icon="true">
        {{ errorMessage }}
      </AAlert>

      <div
        v-if="running && progress"
        data-testid="batch-translate-progress"
        class="space-y-2 rounded-xl border border-primary/20 bg-primary/5 p-3"
      >
        <div class="flex items-center justify-between gap-2 text-xs">
          <span class="min-w-0 truncate font-medium text-foreground">
            {{
              progress.currentGroupName
                ? t('admin.groups.batchTranslate.progressCurrent', {
                    current: progress.current,
                    total: progress.total,
                    name: progress.currentGroupName
                  })
                : t('admin.groups.batchTranslate.running')
            }}
          </span>
          <span class="shrink-0 font-mono text-[11px] font-semibold tabular-nums text-primary">
            {{ progress.current }} / {{ progress.total }}
          </span>
        </div>
        <div class="h-1.5 w-full overflow-hidden rounded-full bg-muted">
          <div
            class="h-full rounded-full bg-primary transition-all duration-200"
            :style="{ width: `${progressPercent}%` }"
          />
        </div>
      </div>

      <div
        v-if="result"
        data-testid="batch-translate-summary"
        class="space-y-3 rounded-xl border border-border bg-muted/30 p-3.5"
      >
        <div class="flex items-center justify-between gap-2">
          <span class="text-xs font-semibold text-foreground">
            {{ t('admin.groups.batchTranslate.summaryTitle') }}
          </span>
          <ATag size="small" :color="result.failed > 0 ? 'orange' : 'green'" bordered>
            {{
              t('admin.groups.batchTranslate.summaryTotal', {
                total: result.total
              })
            }}
          </ATag>
        </div>

        <div class="grid grid-cols-3 gap-2 text-center">
          <div class="rounded-lg border border-border/70 bg-background px-2 py-2">
            <div class="text-base font-semibold tabular-nums text-emerald-600 dark:text-emerald-400">
              {{ result.translated }}
            </div>
            <div class="text-[11px] text-muted-foreground">
              {{ t('admin.groups.batchTranslate.statTranslated') }}
            </div>
          </div>
          <div class="rounded-lg border border-border/70 bg-background px-2 py-2">
            <div class="text-base font-semibold tabular-nums text-muted-foreground">
              {{ result.skipped }}
            </div>
            <div class="text-[11px] text-muted-foreground">
              {{ t('admin.groups.batchTranslate.statSkipped') }}
            </div>
          </div>
          <div class="rounded-lg border border-border/70 bg-background px-2 py-2">
            <div
              class="text-base font-semibold tabular-nums"
              :class="result.failed > 0 ? 'text-destructive' : 'text-muted-foreground'"
            >
              {{ result.failed }}
            </div>
            <div class="text-[11px] text-muted-foreground">
              {{ t('admin.groups.batchTranslate.statFailed') }}
            </div>
          </div>
        </div>

        <div v-if="result.errors?.length" data-testid="batch-translate-errors" class="space-y-1.5">
          <p class="text-xs font-medium text-destructive">
            {{ t('admin.groups.batchTranslate.errorsTitle') }}
          </p>
          <ul class="max-h-36 space-y-1 overflow-y-auto rounded-lg border border-destructive/30 bg-destructive/5 p-2 text-xs">
            <li
              v-for="item in result.errors"
              :key="item.group_id"
              class="flex flex-col gap-0.5 text-destructive"
            >
              <span class="font-medium">{{ item.group_name }} (#{{ item.group_id }})</span>
              <span class="text-[11px] opacity-90">{{ item.error }}</span>
            </li>
          </ul>
        </div>
      </div>
    </div>

    <template #footer>
      <div class="flex w-full items-center justify-between gap-2">
        <button
          type="button"
          data-testid="batch-translate-open-settings"
          class="inline-flex items-center gap-1 text-xs font-medium text-muted-foreground transition-colors hover:text-foreground disabled:opacity-50"
          :disabled="running"
          @click="openSettings"
        >
          <Icon name="cog" size="xs" />
          <span>{{ t('admin.groups.i18nField.translationSettings') }}</span>
        </button>

        <div class="flex items-center gap-2">
          <button
            type="button"
            data-testid="batch-translate-cancel"
            class="btn btn-secondary"
            @click="handleClose"
          >
            {{ running ? t('common.cancel') : result ? t('common.close') : t('common.cancel') }}
          </button>
          <button
            type="button"
            data-testid="batch-translate-submit"
            class="btn btn-primary"
            :disabled="running || selectedLocales.length === 0"
            @click="runBatchTranslate"
          >
            <Icon
              :name="running ? 'refresh' : 'sparkles'"
              size="sm"
              :class="{ 'animate-spin': running }"
            />
            <span>
              {{
                running
                  ? t('admin.groups.batchTranslate.running')
                  : t('admin.groups.batchTranslate.start')
              }}
            </span>
          </button>
        </div>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AAlert from '@arco-design/web-vue/es/alert'
import ATag from '@arco-design/web-vue/es/tag'
import '@arco-design/web-vue/es/alert/style/css.js'
import '@arco-design/web-vue/es/tag/style/css.js'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import { availableLocales } from '@/i18n/localeConfig'
import { groupsAPI } from '@/api/admin/groups'
import { useAppStore } from '@/stores/app'
import type { AdminGroup, TranslateGroupsBatchError, TranslateGroupsBatchResponse } from '@/types'

const props = withDefaults(
  defineProps<{
    show: boolean
    zIndex?: number
    groups?: AdminGroup[]
  }>(),
  { zIndex: 60 }
)

const emit = defineEmits<{
  close: []
  completed: [result: TranslateGroupsBatchResponse]
  'open-settings': []
}>()

const { t } = useI18n()
const appStore = useAppStore()

interface BatchTranslateProgress {
  current: number
  total: number
  currentGroupName: string
}

const selectedLocales = ref<string[]>(availableLocales.map((l) => l.code))
const overwrite = ref(false)
const running = ref(false)
const errorMessage = ref('')
const progress = ref<BatchTranslateProgress | null>(null)
const result = ref<TranslateGroupsBatchResponse | null>(null)

const progressPercent = computed(() => {
  if (!progress.value || progress.value.total <= 0) return 0
  return Math.min(100, Math.round((progress.value.current / progress.value.total) * 100))
})

let abortController: AbortController | null = null

function selectAllLocales() {
  selectedLocales.value = availableLocales.map((l) => l.code)
}

function clearLocales() {
  selectedLocales.value = []
}

function openSettings() {
  if (running.value) return
  emit('open-settings')
}

function handleClose() {
  const wasRunning = running.value
  abortController?.abort()
  if (wasRunning && result.value && result.value.translated > 0) {
    emit('completed', result.value)
  }
  emit('close')
}

function groupNeedsTranslation(
  group: AdminGroup,
  targetLocales: string[],
  shouldOverwrite: boolean
): boolean {
  const name = (group.name ?? '').trim()
  if (!name) return false
  if (shouldOverwrite) return targetLocales.length > 0

  const desc = (group.description ?? '').trim()
  const existingByLower = new Map<string, { name?: string; description?: string }>()
  if (group.i18n) {
    for (const [rawLoc, entry] of Object.entries(group.i18n)) {
      existingByLower.set(rawLoc.trim().toLowerCase(), entry ?? {})
    }
  }

  for (const loc of targetLocales) {
    const entry = existingByLower.get(loc.trim().toLowerCase())
    const needsName = !(entry?.name ?? '').trim()
    const needsDesc = desc !== '' && !(entry?.description ?? '').trim()
    if (needsName || needsDesc) {
      return true
    }
  }
  return false
}

async function runBatchTranslate() {
  if (running.value || selectedLocales.value.length === 0) return

  abortController?.abort()
  const controller = new AbortController()
  abortController = controller

  running.value = true
  errorMessage.value = ''
  progress.value = null
  result.value = null

  const orderedLocales = availableLocales
    .map((l) => l.code as string)
    .filter((code) => selectedLocales.value.includes(code))

  try {
    const targetGroups =
      props.groups !== undefined
        ? [...props.groups]
        : await groupsAPI.getAll(undefined, { signal: controller.signal })
    if (controller.signal.aborted) return

    const errors: TranslateGroupsBatchError[] = []
    let translated = 0
    let skipped = 0
    let failed = 0
    const total = targetGroups.length

    const publishSnapshot = () => {
      result.value = errors.length
        ? { total, translated, skipped, failed, errors: [...errors] }
        : { total, translated, skipped, failed }
    }

    progress.value = { current: 0, total, currentGroupName: '' }
    publishSnapshot()

    for (let i = 0; i < targetGroups.length; i++) {
      if (controller.signal.aborted) return
      const group = targetGroups[i]
      progress.value = {
        current: i + 1,
        total,
        currentGroupName: group.name
      }

      if (!groupNeedsTranslation(group, orderedLocales, overwrite.value)) {
        skipped++
        publishSnapshot()
        continue
      }

      try {
        const single = await groupsAPI.translateGroupsBatch(
          {
            group_ids: [group.id],
            locales: orderedLocales,
            overwrite: overwrite.value
          },
          { signal: controller.signal }
        )
        if (controller.signal.aborted) return

        translated += single.translated ?? 0
        skipped += single.skipped ?? 0
        failed += single.failed ?? 0
        if (single.errors?.length) {
          errors.push(...single.errors)
        }
      } catch (error: any) {
        if (controller.signal.aborted || error?.code === 'ERR_CANCELED') return
        failed++
        errors.push({
          group_id: group.id,
          group_name: group.name,
          error: error?.message || t('admin.groups.batchTranslate.failed')
        })
      }
      publishSnapshot()
    }

    if (controller.signal.aborted) return

    const finalResponse: TranslateGroupsBatchResponse = errors.length
      ? { total, translated, skipped, failed, errors: [...errors] }
      : { total, translated, skipped, failed }
    result.value = finalResponse

    if (finalResponse.translated > 0) {
      emit('completed', finalResponse)
    }
    if (finalResponse.failed > 0) {
      appStore.showError(
        t('admin.groups.batchTranslate.completedWithErrors', {
          translated: finalResponse.translated,
          skipped: finalResponse.skipped,
          failed: finalResponse.failed
        })
      )
    } else {
      appStore.showSuccess(
        t('admin.groups.batchTranslate.completedSuccess', {
          translated: finalResponse.translated,
          skipped: finalResponse.skipped
        })
      )
    }
  } catch (error: any) {
    if (controller.signal.aborted || error?.code === 'ERR_CANCELED') return
    errorMessage.value = error?.message || t('admin.groups.batchTranslate.failed')
  } finally {
    if (abortController === controller) {
      abortController = null
    }
    progress.value = null
    running.value = false
  }
}

watch(
  () => props.show,
  (visible) => {
    if (visible) {
      selectedLocales.value = availableLocales.map((l) => l.code)
      overwrite.value = false
      errorMessage.value = ''
      progress.value = null
      result.value = null
    } else {
      abortController?.abort()
    }
  }
)

onBeforeUnmount(() => {
  abortController?.abort()
})
</script>
