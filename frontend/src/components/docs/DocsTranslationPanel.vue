<template>
  <section
    class="space-y-3 rounded-xl border border-border bg-card/60 p-4"
    aria-labelledby="docs-translation-title"
    data-testid="docs-translation-panel"
  >
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div class="min-w-0">
        <div class="flex items-center gap-2">
          <UIcon name="i-kubai-languages" class="size-4 text-primary" aria-hidden="true" />
          <h3 id="docs-translation-title" class="text-sm font-semibold text-foreground">
            {{ t('docs.translation.title') }}
          </h3>
        </div>
        <p class="mt-1 max-w-3xl text-xs leading-relaxed text-muted-foreground">
          {{ t('docs.translation.hint') }}
        </p>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <Button
          type="button"
          variant="outline"
          size="sm"
          :disabled="disabled"
          data-testid="docs-translation-open-settings"
          @click="$emit('open-settings')"
        >
          <UIcon name="i-kubai-settings" class="size-3.5" aria-hidden="true" />
          {{ t('docs.translation.settings') }}
        </Button>
        <Button
          type="button"
          size="sm"
          :disabled="disabled || queueing || targets.length === 0"
          data-testid="docs-queue-translations"
          @click="$emit('queue', targets)"
        >
          <UIcon v-if="queueing" name="i-kubai-loader-circle" class="size-3.5 animate-spin" aria-hidden="true" />
          <UIcon v-else name="i-kubai-sparkles" class="size-3.5" aria-hidden="true" />
          {{ queueing ? t('docs.translation.queueing') : t('docs.translation.queue') }}
        </Button>
      </div>
    </div>

    <div class="flex flex-wrap items-center gap-x-3 gap-y-2">
      <label for="docs-source-language" class="text-xs font-medium text-muted-foreground">
        {{ t('docs.translation.source') }}
      </label>
      <select
        id="docs-source-language"
        :value="sourceLocale"
        :disabled="disabled"
        data-testid="docs-source-language"
        class="input h-8 w-44 py-1 text-xs"
        @change="onSourceChange"
      >
        <option v-for="language in availableLocales" :key="language.code" :value="language.code">
          {{ language.name }} ({{ language.code }})
        </option>
      </select>
      <Button
        type="button"
        variant="ghost"
        size="sm"
        class="h-7 px-2 text-xs"
        :disabled="disabled"
        data-testid="docs-translation-toggle-all"
        @click="toggleAll"
      >
        {{ t(allSelected ? 'docs.translation.selectNone' : 'docs.translation.selectAll') }}
      </Button>
    </div>

    <div class="grid gap-2 sm:grid-cols-2 xl:grid-cols-4" aria-live="polite">
      <div
        v-for="language in languages"
        :key="language.code"
        class="min-w-0 rounded-lg border border-border/70 bg-muted/35 px-2.5 py-2"
        :data-testid="'docs-translation-' + language.code"
      >
        <div class="flex flex-wrap items-center justify-between gap-x-1.5 gap-y-1">
          <label class="flex min-w-0 cursor-pointer items-center gap-2 text-xs font-medium text-foreground">
            <input
              type="checkbox"
              :checked="selected.includes(language.code)"
              :disabled="disabled"
              :data-testid="'docs-translation-check-' + language.code"
              class="rounded border-input accent-primary"
              @change="toggleTarget(language.code)"
            />
            <span :lang="language.tag" class="truncate">{{ language.name }}</span>
          </label>
          <span
            class="inline-flex shrink-0 items-center rounded-full px-1.5 py-0.5 text-[10px] font-medium"
            :class="statusBadgeClass(language.code)"
            :data-testid="'docs-translation-status-' + language.code"
          >
            {{ statusLabel(language.code) }}
          </span>
        </div>

        <RouterLink
          v-if="statuses.get(language.code)?.published && publishedSlug"
          :to="localizedPublicPath('/docs/' + encodeURIComponent(publishedSlug), language.code)"
          target="_blank"
          :data-testid="'docs-translation-open-' + language.code"
          class="mt-1 inline-flex max-w-full items-center gap-1 truncate text-xs font-medium text-primary hover:underline"
        >
          <span class="truncate">{{ t('docs.translation.open') }}</span>
          <UIcon name="i-kubai-arrow-up-right" class="size-3 shrink-0" aria-hidden="true" />
        </RouterLink>
        <p
          v-else-if="statuses.get(language.code)?.state === 'failed' && statuses.get(language.code)?.last_error"
          class="mt-1 truncate text-[11px] text-destructive"
          :title="statuses.get(language.code)?.last_error"
        >
          {{ statuses.get(language.code)?.last_error }}
        </p>
        <p
          v-else-if="statuses.get(language.code)?.title"
          class="mt-1 truncate text-[11px] text-muted-foreground"
          :title="statuses.get(language.code)?.title"
        >
          {{ statuses.get(language.code)?.title }}
        </p>
      </div>
    </div>

    <p v-if="loadFailed" class="flex items-center gap-2 text-xs text-destructive" data-testid="docs-translation-error">
      <span>{{ t('docs.translation.statusFailed') }}</span>
      <Button type="button" variant="outline" size="sm" class="h-6 px-2 text-xs" @click="refresh++">
        {{ t('docs.retry') }}
      </Button>
    </p>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Button } from '@/components/ui/button'
import { docsAPI, type DocTranslation } from '@/api/docs'
import { availableLocales, isLocaleCode, localizedPublicPath, type LocaleCode } from '@/i18n/localeConfig'

const props = defineProps<{
  articleId: number
  publishedSlug?: string
  revision: number
  sourceLocale: LocaleCode
  refreshKey: number
  queueing: boolean
  disabled: boolean
}>()

const emit = defineEmits<{
  'update:sourceLocale': [locale: LocaleCode]
  queue: [locales: LocaleCode[]]
  'open-settings': []
}>()

const { t } = useI18n()
const languages = computed(() => availableLocales.filter(language => language.code !== props.sourceLocale))
const selected = ref<LocaleCode[]>(availableLocales.map(language => language.code))
const targets = computed(() =>
  languages.value.map(language => language.code).filter(code => selected.value.includes(code)),
)
const allSelected = computed(() => targets.value.length === languages.value.length)

const items = ref<DocTranslation[]>([])
const statuses = computed(() => new Map(items.value.map(job => [job.locale, job])))
const refresh = ref(0)
const loadFailed = ref(false)

function onSourceChange(event: Event) {
  const value = (event.target as HTMLSelectElement).value
  if (isLocaleCode(value)) emit('update:sourceLocale', value)
}

function toggleAll() {
  selected.value = allSelected.value ? [] : availableLocales.map(language => language.code)
}

function toggleTarget(code: LocaleCode) {
  selected.value = selected.value.includes(code)
    ? selected.value.filter(value => value !== code)
    : [...selected.value, code]
}

function statusLabel(code: LocaleCode): string {
  const entry = statuses.value.get(code)
  if (!entry) return t('docs.translation.missing')
  if (entry.state === 'queued' && entry.last_error) return t('docs.translation.retrying')
  if (entry.state === 'ready' && entry.current_is_live) return t('docs.translation.live')
  return t('docs.translation.' + entry.state)
}

function statusBadgeClass(code: LocaleCode): string {
  const entry = statuses.value.get(code)
  if (!entry) return 'bg-muted text-muted-foreground'
  if (entry.state === 'failed') return 'bg-destructive/15 text-destructive'
  if (entry.state === 'ready' && entry.current_is_live) {
    return 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
  }
  if (entry.state === 'ready') return 'bg-sky-500/15 text-sky-700 dark:text-sky-300'
  if (entry.state === 'stale') return 'bg-amber-500/15 text-amber-700 dark:text-amber-300'
  if (entry.state === 'queued' || entry.state === 'running') {
    return 'bg-primary/15 text-primary'
  }
  return 'bg-muted text-muted-foreground'
}

watch(
  [() => props.articleId, () => props.revision, () => props.refreshKey, refresh],
  ([id], previous, cleanup) => {
    if (id !== previous?.[0]) items.value = []
    loadFailed.value = false
    if (id <= 0) return

    const controller = new AbortController()
    let timer: ReturnType<typeof setTimeout> | undefined
    cleanup(() => {
      controller.abort()
      if (timer !== undefined) clearTimeout(timer)
    })

    async function load() {
      try {
        const latest = await docsAPI.getTranslations(id, controller.signal)
        if (controller.signal.aborted) return
        items.value = latest
        loadFailed.value = false
      } catch {
        if (controller.signal.aborted) return
        loadFailed.value = true
      }
      if (!controller.signal.aborted && items.value.some(job => job.state === 'queued' || job.state === 'running')) {
        timer = setTimeout(() => {
          void load()
        }, 4000)
      }
    }

    void load()
  },
  { immediate: true },
)
</script>
