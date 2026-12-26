<template>
  <div>
    <div class="mb-1.5 flex items-center justify-between gap-2">
      <label class="input-label mb-0">{{ label }}</label>
      <div class="flex items-center gap-1.5">
        <div v-if="showAutoTranslate" ref="autoTranslateRef" class="relative">
          <button
            type="button"
            data-testid="group-i18n-auto-translate-trigger"
            class="flex items-center gap-1.5 rounded-lg px-2 py-1 text-xs font-medium transition-colors"
            :class="
              autoTranslateOpen || translating
                ? 'bg-primary-50 text-primary-600 dark:bg-primary-900/20 dark:text-primary-400'
                : 'text-gray-500 hover:bg-gray-100 hover:text-gray-700 dark:text-dark-400 dark:hover:bg-dark-700 dark:hover:text-gray-200'
            "
            :aria-expanded="autoTranslateOpen"
            @click="toggleAutoTranslatePanel"
          >
            <Icon
              :name="translating ? 'refresh' : 'sparkles'"
              size="sm"
              :class="{ 'animate-spin': translating }"
            />
            <span>{{ t('admin.groups.i18nField.autoTranslate') }}</span>
          </button>

          <div
            v-if="autoTranslateOpen"
            data-testid="group-i18n-auto-translate-panel"
            class="absolute right-0 z-50 mt-1 w-72 max-w-[calc(100vw-2rem)] rounded-lg border border-border bg-popover p-3 text-popover-foreground shadow-lg"
            @click.stop
          >
            <div class="flex items-center justify-between gap-2">
              <span class="text-xs font-semibold text-foreground">
                {{
                  translatesBothFields
                    ? t('admin.groups.i18nField.autoTranslateBothTitle')
                    : t('admin.groups.i18nField.autoTranslateTitle')
                }}
              </span>
              <div class="flex items-center gap-2 text-[11px]">
                <button
                  type="button"
                  data-testid="auto-translate-select-missing"
                  class="text-primary hover:underline"
                  @click="selectMissingLocales"
                >
                  {{ t('admin.groups.i18nField.selectMissing') }}
                </button>
                <button
                  type="button"
                  data-testid="auto-translate-select-all"
                  class="text-muted-foreground hover:text-foreground hover:underline"
                  @click="selectAllLocales"
                >
                  {{ t('admin.groups.i18nField.selectAll') }}
                </button>
              </div>
            </div>

            <p class="mt-1 text-[11px] leading-relaxed text-muted-foreground">
              {{ t('admin.groups.i18nField.autoTranslateHint') }}
            </p>

            <div class="mt-2.5 max-h-48 space-y-1 overflow-y-auto pr-0.5">
              <label
                v-for="locale in localeChecklist"
                :key="locale.code"
                class="flex cursor-pointer items-center justify-between gap-2 rounded-md px-2 py-1.5 text-xs transition-colors hover:bg-accent"
              >
                <span class="flex min-w-0 items-center gap-2">
                  <input
                    v-model="selectedLocales"
                    type="checkbox"
                    :value="locale.code"
                    :data-testid="`auto-translate-locale-${locale.code}`"
                    class="rounded border-input accent-primary"
                  />
                  <span class="truncate font-medium text-foreground">{{ locale.name }}</span>
                  <span class="shrink-0 font-mono text-[10px] text-muted-foreground">{{ locale.code }}</span>
                </span>
                <UBadge
                  size="xs"
                  :color="locale.hasMissing ? 'warning' : 'success'"
                  variant="subtle"
                  class="shrink-0"
                >
                  {{
                    locale.hasMissing
                      ? t('admin.groups.i18nField.statusMissing')
                      : t('admin.groups.i18nField.statusFilled')
                  }}
                </UBadge>
              </label>
            </div>

            <div class="mt-2.5 border-t border-border pt-2.5">
              <label class="flex cursor-pointer items-start gap-2 text-xs text-foreground">
                <input
                  v-model="overwriteExisting"
                  type="checkbox"
                  data-testid="auto-translate-overwrite"
                  class="mt-0.5 rounded border-input accent-primary"
                />
                <span>
                  <span class="block font-medium">
                    {{ t('admin.groups.i18nField.overwriteExisting') }}
                  </span>
                  <span class="block text-[11px] text-muted-foreground">
                    {{ t('admin.groups.i18nField.overwriteExistingHint') }}
                  </span>
                </span>
              </label>
            </div>

            <p
              v-if="feedbackMessage"
              data-testid="auto-translate-feedback"
              class="mt-2 rounded-md px-2 py-1.5 text-[11px] leading-snug"
              :class="
                feedbackTone === 'error'
                  ? 'bg-destructive/10 text-destructive'
                  : feedbackTone === 'success'
                    ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300'
                    : 'bg-muted text-muted-foreground'
              "
            >
              {{ feedbackMessage }}
            </p>

            <div class="mt-3 flex items-center justify-between gap-2">
              <button
                v-if="showSettingsAction"
                type="button"
                data-testid="auto-translate-open-settings"
                class="inline-flex items-center gap-1 text-xs font-medium text-muted-foreground transition-colors hover:text-foreground"
                @click="openSettings"
              >
                <Icon name="cog" size="xs" />
                <span>{{ t('admin.groups.i18nField.translationSettings') }}</span>
              </button>
              <span v-else />

              <button
                type="button"
                data-testid="auto-translate-submit"
                class="btn btn-primary btn-sm text-xs"
                :disabled="!canSubmitTranslation"
                @click="runAutoTranslate"
              >
                {{
                  translating
                    ? t('admin.groups.i18nField.translating')
                    : overwriteExisting
                      ? t('admin.groups.i18nField.refreshSelected')
                      : t('admin.groups.i18nField.generateMissing')
                }}
              </button>
            </div>
          </div>
        </div>

        <div ref="menuRef" class="relative">
          <button
            type="button"
            data-testid="group-i18n-menu"
            class="flex items-center gap-1.5 rounded-lg px-2 py-1 text-xs font-medium transition-colors"
            :class="
              activeLocale
                ? 'bg-primary-50 text-primary-600 dark:bg-primary-900/20 dark:text-primary-400'
                : 'text-gray-500 hover:bg-gray-100 hover:text-gray-700 dark:text-dark-400 dark:hover:bg-dark-700 dark:hover:text-gray-200'
            "
            :aria-expanded="menuOpen"
            @click="toggleLocaleMenu"
          >
            <Icon name="globe" size="sm" />
            <span>{{ activeLabel }}</span>
            <Icon
              name="chevronDown"
              size="xs"
              class="transition-transform duration-200"
              :class="{ 'rotate-180': menuOpen }"
            />
          </button>
          <div v-if="menuOpen" class="dropdown right-0 mt-1 min-w-[10rem]">
            <button
              v-for="option in options"
              :key="option.code"
              type="button"
              :data-locale="option.code || 'default'"
              class="dropdown-item w-full whitespace-nowrap text-left"
              :class="{
                'bg-primary-50 text-primary-600 dark:bg-primary-900/20 dark:text-primary-400':
                  option.active
              }"
              @click="selectLocale(option.code)"
            >
              <span>{{ option.label }}</span>
              <Icon v-if="option.active" name="check" size="sm" class="ml-auto text-primary-500" />
            </button>
          </div>
        </div>
      </div>
    </div>
    <div
      :class="
        activeLocale
          ? 'grid grid-cols-1 gap-2.5 sm:grid-cols-2 sm:items-start'
          : ''
      "
    >
      <div
        v-if="activeLocale"
        data-testid="group-i18n-source-preview"
        class="rounded-lg border border-border/80 bg-muted/40 px-3 py-2 text-xs"
      >
        <div class="mb-1 flex items-center justify-between gap-2 text-[11px] font-medium text-muted-foreground">
          <span>{{ t('admin.groups.i18nField.default') }}</span>
          <UBadge size="xs" color="primary" variant="subtle">{{ activeLocaleName }} ({{ activeLocale }})</UBadge>
        </div>
        <p class="whitespace-pre-wrap break-words text-sm text-foreground">
          {{ modelValue || '—' }}
        </p>
      </div>

      <div class="min-w-0">
        <textarea
          v-if="multiline"
          v-bind="$attrs"
          ref="controlRef"
          class="input"
          :value="currentValue"
          :required="required && !activeLocale"
          :placeholder="currentPlaceholder"
          @input="onInput"
        ></textarea>
        <input
          v-else
          v-bind="$attrs"
          ref="controlRef"
          type="text"
          class="input"
          :value="currentValue"
          :required="required && !activeLocale"
          :placeholder="currentPlaceholder"
          @input="onInput"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import UBadge from '@nuxt/ui/components/Badge.vue'
import Icon from '@/components/icons/Icon.vue'
import { availableLocales } from '@/i18n'
import { groupsAPI } from '@/api/admin/groups'
import type { GroupI18n, GroupLocaleText } from '@/types'

// 透传的属性（rows、data-tour 等）落在输入控件上，而不是外层容器
defineOptions({ inheritAttrs: false })

type FieldName = 'name' | 'description'

const props = withDefaults(
  defineProps<{
    label: string
    /** 默认内容，即分组自身的 name / description */
    modelValue: string
    /** 全部语言的译文；本组件只读写其中的 field 字段（自动翻译时若传入关联源字段也会一并回填） */
    i18n: GroupI18n
    field: FieldName
    multiline?: boolean
    /** 仅约束默认内容，译文始终可留空 */
    required?: boolean
    placeholder?: string
    /** 可选：自动翻译时一并参与翻译与回填的分组默认名称（用于 description 字段） */
    sourceName?: string
    /** 可选：自动翻译时一并参与翻译与回填的分组默认描述（用于 name 字段） */
    sourceDescription?: string
    /** 是否展示自动生成译文交互 */
    showAutoTranslate?: boolean
    /** 是否在自动翻译面板底部展示翻译设置入口 */
    showSettingsAction?: boolean
  }>(),
  {
    multiline: false,
    required: false,
    placeholder: '',
    sourceName: undefined,
    sourceDescription: undefined,
    showAutoTranslate: true,
    showSettingsAction: false
  }
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
  'update:i18n': [value: GroupI18n]
  'open-settings': []
}>()

const { t } = useI18n()

// 输入控件当前编辑的版本：空串为默认内容，其余为界面语言代码
const activeLocale = ref('')

const options = computed(() => [
  {
    code: '',
    label: t('admin.groups.i18nField.default'),
    active: activeLocale.value === ''
  },
  ...availableLocales.map((locale) => ({
    code: locale.code as string,
    label: t(
      props.i18n[locale.code]?.[props.field]
        ? 'admin.groups.i18nField.edit'
        : 'admin.groups.i18nField.add',
      { language: locale.name }
    ),
    active: activeLocale.value === locale.code
  }))
])

const activeLocaleName = computed(
  () => availableLocales.find((locale) => locale.code === activeLocale.value)?.name ?? ''
)

const activeLabel = computed(
  () => activeLocaleName.value || t('admin.groups.i18nField.default')
)

const currentValue = computed(() =>
  activeLocale.value ? (props.i18n[activeLocale.value]?.[props.field] ?? '') : props.modelValue
)

const currentPlaceholder = computed(() =>
  activeLocale.value
    ? t('admin.groups.i18nField.placeholder', { language: activeLocaleName.value })
    : props.placeholder
)

function onInput(event: Event) {
  const value = (event.target as HTMLInputElement | HTMLTextAreaElement).value
  if (!activeLocale.value) {
    emit('update:modelValue', value)
    return
  }
  emit('update:i18n', {
    ...props.i18n,
    [activeLocale.value]: { ...props.i18n[activeLocale.value], [props.field]: value }
  })
}

const controlRef = ref<HTMLInputElement | HTMLTextAreaElement | null>(null)

async function selectLocale(code: string) {
  menuOpen.value = false
  activeLocale.value = code
  await nextTick()
  controlRef.value?.focus()
}

const menuOpen = ref(false)
const menuRef = ref<HTMLElement | null>(null)

const autoTranslateOpen = ref(false)
const autoTranslateRef = ref<HTMLElement | null>(null)
const selectedLocales = ref<string[]>([])
const overwriteExisting = ref(false)
const translating = ref(false)
const feedbackMessage = ref('')
const feedbackTone = ref<'info' | 'success' | 'error'>('info')

let translateRequestSeq = 0
let translateAbortController: AbortController | null = null

const effectiveSourceName = computed(() =>
  props.field === 'name' ? props.modelValue : (props.sourceName ?? '')
)

const effectiveSourceDescription = computed(() =>
  props.field === 'description' ? props.modelValue : (props.sourceDescription ?? '')
)

const targetFields = computed<FieldName[]>(() => {
  const fields: FieldName[] = [props.field]
  if (props.field === 'name' && props.sourceDescription !== undefined) {
    fields.push('description')
  } else if (props.field === 'description' && props.sourceName !== undefined) {
    fields.push('name')
  }
  return fields
})

const translatesBothFields = computed(() => targetFields.value.length > 1)

function getSourceForField(field: FieldName): string {
  return field === 'name' ? effectiveSourceName.value : effectiveSourceDescription.value
}

function isFieldMissing(locale: string, field: FieldName): boolean {
  const source = getSourceForField(field).trim()
  if (!source) return false
  return !(props.i18n[locale]?.[field] ?? '').trim()
}

function localeHasMissingFields(locale: string): boolean {
  const activeSourceFields = targetFields.value.filter((f) => getSourceForField(f).trim() !== '')
  if (activeSourceFields.length === 0) {
    return targetFields.value.some((f) => !(props.i18n[locale]?.[f] ?? '').trim())
  }
  return activeSourceFields.some((f) => isFieldMissing(locale, f))
}

const localeChecklist = computed(() =>
  availableLocales.map((locale) => ({
    code: locale.code as string,
    name: locale.name,
    hasMissing: localeHasMissingFields(locale.code)
  }))
)

const hasAnySourceText = computed(() =>
  targetFields.value.some((f) => getSourceForField(f).trim() !== '')
)

const canSubmitTranslation = computed(
  () => !translating.value && hasAnySourceText.value && selectedLocales.value.length > 0
)

function selectMissingLocales() {
  selectedLocales.value = localeChecklist.value.filter((item) => item.hasMissing).map((item) => item.code)
}

function selectAllLocales() {
  selectedLocales.value = availableLocales.map((l) => l.code)
}

function toggleLocaleMenu() {
  autoTranslateOpen.value = false
  menuOpen.value = !menuOpen.value
}

function toggleAutoTranslatePanel() {
  menuOpen.value = false
  autoTranslateOpen.value = !autoTranslateOpen.value
  if (autoTranslateOpen.value) {
    feedbackMessage.value = ''
    overwriteExisting.value = false
    selectMissingLocales()
  }
}

function openSettings() {
  autoTranslateOpen.value = false
  emit('open-settings')
}

async function runAutoTranslate() {
  if (!canSubmitTranslation.value) return

  const requestedOverwrite = overwriteExisting.value
  const activeFields = targetFields.value.filter((f) => getSourceForField(f).trim() !== '')
  if (activeFields.length === 0) {
    feedbackTone.value = 'error'
    feedbackMessage.value = t('admin.groups.i18nField.sourceRequired')
    return
  }

  const chosenLocales = availableLocales
    .map((l) => l.code as string)
    .filter((code) => selectedLocales.value.includes(code))

  const localesToTranslate = requestedOverwrite
    ? chosenLocales
    : chosenLocales.filter((code) => activeFields.some((f) => isFieldMissing(code, f)))

  if (localesToTranslate.length === 0) {
    feedbackTone.value = 'info'
    feedbackMessage.value = t('admin.groups.i18nField.nothingMissing')
    return
  }

  // 快照请求发起时的源文本与目标字段值，防止异步返回覆盖用户在等待期间的新输入
  const snapshotSource: Record<FieldName, string> = {
    name: effectiveSourceName.value,
    description: effectiveSourceDescription.value
  }
  const snapshotI18n: Record<string, GroupLocaleText> = {}
  for (const code of localesToTranslate) {
    snapshotI18n[code] = {
      name: props.i18n[code]?.name ?? '',
      description: props.i18n[code]?.description ?? ''
    }
  }

  translateAbortController?.abort()
  const controller = new AbortController()
  translateAbortController = controller
  const requestSeq = ++translateRequestSeq

  translating.value = true
  feedbackMessage.value = ''

  try {
    const response = await groupsAPI.translateGroupI18n(
      {
        name: activeFields.includes('name') ? snapshotSource.name : '',
        description: activeFields.includes('description') ? snapshotSource.description : '',
        locales: localesToTranslate
      },
      { signal: controller.signal }
    )

    if (requestSeq !== translateRequestSeq || controller.signal.aborted) {
      return
    }

    const translatedMap = response?.i18n ?? {}
    const nextI18n: GroupI18n = { ...props.i18n }
    let appliedFields = 0
    let skippedConcurrentEdits = 0

    for (const code of localesToTranslate) {
      const translatedEntry = translatedMap[code]
      if (!translatedEntry) continue

      const currentEntry: GroupLocaleText = { ...(nextI18n[code] ?? {}) }
      let localeChanged = false

      for (const field of activeFields) {
        const currentSource = getSourceForField(field)
        // 若源文本在请求期间被用户修改，不再回填过期的译文
        if (currentSource !== snapshotSource[field]) {
          skippedConcurrentEdits++
          continue
        }

        const candidate = translatedEntry[field]?.trim() ?? ''
        if (!candidate) continue

        const currentVal = currentEntry[field] ?? ''
        const snapshotVal = snapshotI18n[code]?.[field] ?? ''

        // 若用户在等待译文期间手动修改了该语言字段，严禁被异步结果覆盖
        if (currentVal !== snapshotVal) {
          skippedConcurrentEdits++
          continue
        }

        // 默认只补缺项，保留已有手填译文；仅在明确开启覆盖刷新时替换
        if (!requestedOverwrite && currentVal.trim() !== '') {
          continue
        }

        currentEntry[field] = candidate
        localeChanged = true
        appliedFields++
      }

      if (localeChanged) {
        nextI18n[code] = currentEntry
      }
    }

    if (appliedFields > 0) {
      emit('update:i18n', nextI18n)
      feedbackTone.value = 'success'
      feedbackMessage.value =
        skippedConcurrentEdits > 0
          ? t('admin.groups.i18nField.translatedWithSkipped', {
              count: appliedFields,
              skipped: skippedConcurrentEdits
            })
          : t('admin.groups.i18nField.translatedSuccess', { count: appliedFields })
    } else if (skippedConcurrentEdits > 0) {
      feedbackTone.value = 'info'
      feedbackMessage.value = t('admin.groups.i18nField.skippedDueToNewInput')
    } else {
      feedbackTone.value = 'info'
      feedbackMessage.value = t('admin.groups.i18nField.noTranslationsReturned')
    }
  } catch (error: any) {
    if (requestSeq !== translateRequestSeq || controller.signal.aborted || error?.code === 'ERR_CANCELED') {
      return
    }
    feedbackTone.value = 'error'
    feedbackMessage.value = error?.message || t('admin.groups.i18nField.translateFailed')
  } finally {
    if (requestSeq === translateRequestSeq) {
      translating.value = false
    }
  }
}

function handleClickOutside(event: MouseEvent) {
  const target = event.target as Node
  if (menuRef.value && !menuRef.value.contains(target)) {
    menuOpen.value = false
  }
  if (autoTranslateRef.value && !autoTranslateRef.value.contains(target)) {
    autoTranslateOpen.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onBeforeUnmount(() => {
  translateAbortController?.abort()
  document.removeEventListener('click', handleClickOutside)
})
</script>
