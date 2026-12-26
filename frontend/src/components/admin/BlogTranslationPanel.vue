<template>
  <section class="space-y-3 rounded-xl border border-default bg-default p-3.5 shadow-none" aria-labelledby="blog-translation-title">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <h3 id="blog-translation-title" class="text-sm font-semibold text-highlighted">
          {{ t('blog.translation.title') }}
        </h3>
        <p class="mt-1 max-w-3xl text-xs leading-relaxed text-dimmed">
          {{ t('blog.translation.hint') }}
        </p>
      </div>
      <UButton
        type="button"
        color="primary"
        variant="solid"
        size="sm"
        :loading="queueing"
        :disabled="disabled || targets.length === 0"
        data-testid="blog-queue-translations"
        @click="$emit('queue', targets)"
      >
        {{ t('blog.translation.queue') }}
      </UButton>
    </div>

    <div class="flex flex-wrap items-center gap-x-3 gap-y-2">
      <label for="blog-source-language" class="text-xs font-medium text-muted">
        {{ t('blog.translation.source') }}
      </label>
      <Select
        id="blog-source-language"
        :model-value="sourceLocale"
        :options="sourceOptions"
        :disabled="disabled"
        :searchable="false"
        size="sm"
        class="w-40"
        @update:model-value="setSource"
      />
      <UButton type="button" color="neutral" variant="ghost" size="xs" :disabled="disabled" @click="toggleAll">
        {{ t(allSelected ? 'blog.translation.selectNone' : 'blog.translation.selectAll') }}
      </UButton>
    </div>

    <div class="grid gap-2 sm:grid-cols-2 xl:grid-cols-4" aria-live="polite">
      <div
        v-for="language in languages"
        :key="language.code"
        class="min-w-0 rounded-lg border border-default/60 bg-elevated/60 px-2.5 py-1.5"
        :data-testid="'blog-translation-' + language.code"
      >
        <div class="flex flex-wrap items-center justify-between gap-x-1 gap-y-0.5">
          <UCheckbox
            :model-value="selected.includes(language.code)"
            :disabled="disabled"
            size="sm"
            @update:model-value="setTarget(language.code, $event)"
          >
            <template #label>
              <span :lang="language.tag" class="text-xs text-default">{{ language.name }}</span>
            </template>
          </UCheckbox>
          <span
            class="text-[11px] text-dimmed"
            :class="{ '!text-error': statuses.get(language.code)?.state === 'failed' }"
          >
            {{ statusLabel(language.code) }}
          </span>
        </div>
        <RouterLink
          v-if="statuses.get(language.code)?.published_slug"
          :to="localizedPublicPath('/blog/' + statuses.get(language.code)?.published_slug, language.code)"
          target="_blank"
          class="block w-fit max-w-full truncate text-xs font-medium text-primary hover:underline"
        >
          {{ t('blog.translation.open') }}
        </RouterLink>
        <p
          v-else-if="statuses.get(language.code)?.state === 'ready'"
          class="truncate font-mono text-[11px] text-dimmed"
          :title="statuses.get(language.code)?.title"
        >
          /blog/{{ statuses.get(language.code)?.slug }}
        </p>
      </div>
    </div>

    <p v-if="loadFailed" class="text-xs text-error">
      {{ t('blog.translation.statusFailed') }}
      <UButton type="button" color="neutral" variant="link" size="xs" @click="refresh++">{{ t('blog.retry') }}</UButton>
    </p>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import Select from '@/components/common/Select.vue'
import { blogAPI, type BlogTranslation } from '@/api/blog'
import { availableLocales, isLocaleCode, localizedPublicPath, type LocaleCode } from '@/i18n/localeConfig'

const props = defineProps<{
  postId: number
  revision: number
  sourceLocale: LocaleCode
  refreshKey: number
  queueing: boolean
  disabled: boolean
}>()
const emit = defineEmits<{
  'update:sourceLocale': [locale: LocaleCode]
  queue: [locales: LocaleCode[]]
}>()

const { t } = useI18n()
const sourceOptions = availableLocales.map(language => ({ label: language.name, value: language.code }))
const languages = computed(() => availableLocales.filter(language => language.code !== props.sourceLocale))
const selected = ref<LocaleCode[]>(availableLocales.map(language => language.code))
const targets = computed(() => languages.value.map(language => language.code).filter(code => selected.value.includes(code)))
const allSelected = computed(() => targets.value.length === languages.value.length)

const items = ref<BlogTranslation[]>([])
const statuses = computed(() => new Map(items.value.map(job => [job.locale, job])))
const refresh = ref(0)
const loadFailed = ref(false)

function setSource(value: unknown) {
  if (isLocaleCode(value)) emit('update:sourceLocale', value)
}

function toggleAll() {
  selected.value = allSelected.value ? [] : availableLocales.map(language => language.code)
}

function setTarget(code: LocaleCode, checked: boolean | 'indeterminate') {
  const include = Boolean(checked)
  if (include) {
    if (!selected.value.includes(code)) {
      selected.value = [...selected.value, code]
    }
  } else {
    selected.value = selected.value.filter(value => value !== code)
  }
}

function statusLabel(code: LocaleCode) {
  const entry = statuses.value.get(code)
  if (!entry) return t('blog.translation.missing')
  if (entry.state === 'queued' && entry.last_error) return t('blog.translation.retrying')
  if (entry.state === 'ready' && entry.current_is_live) return t('blog.translation.live')
  return t('blog.translation.' + entry.state)
}

watch(
  [() => props.postId, () => props.revision, () => props.refreshKey, refresh],
  ([id], previous, cleanup) => {
    if (id !== previous?.[0]) items.value = []
    loadFailed.value = false
    if (id <= 0) return

    const controller = new AbortController()
    let timer: ReturnType<typeof setTimeout>
    cleanup(() => {
      controller.abort()
      clearTimeout(timer)
    })

    async function load() {
      try {
        const latest = await blogAPI.translations(id, controller.signal)
        if (controller.signal.aborted) return
        items.value = latest
        loadFailed.value = false
      } catch {
        if (controller.signal.aborted) return
        loadFailed.value = true
      }
      if (items.value.some(job => job.state === 'queued' || job.state === 'running')) {
        timer = setTimeout(load, 4000)
      }
    }

    void load()
  },
  { immediate: true },
)
</script>
