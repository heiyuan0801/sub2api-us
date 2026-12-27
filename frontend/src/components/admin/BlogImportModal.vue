<template>
  <BaseDialog
    :show="true"
    :title="t('blog.import.title')"
    width="normal"
    :close-on-escape="!submitting"
    @close="!submitting && emit('close')"
  >
    <div class="space-y-4">
      <p class="text-xs leading-5 text-muted">
        {{ t('blog.import.subtitle') }}
      </p>

      <!-- File upload drop zone -->
      <div
        class="rounded-xl border border-dashed border-accented bg-elevated/60 p-4 text-center shadow-none"
        @dragover.prevent
        @drop.prevent="handleDrop"
      >
        <input
          ref="fileInput"
          type="file"
          multiple
          accept=".md,.markdown,.json,text/markdown,application/json"
          class="hidden"
          data-testid="blog-import-file-input"
          @change="handleFileSelect"
        />
        <div class="flex flex-col items-center gap-2">
          <UIcon name="i-kubai-upload" class="size-5 text-dimmed" aria-hidden="true" />
          <p class="text-xs text-muted">
            {{ t('blog.import.dropHint') }}
          </p>
          <UButton
            type="button"
            size="sm"
            color="neutral"
            variant="outline"
            :disabled="submitting"
            @click="fileInput?.click()"
          >
            {{ t('blog.import.chooseFiles') }}
          </UButton>
        </div>

        <div v-if="selectedFiles.length > 0" class="mt-3 flex flex-wrap justify-center gap-1.5">
          <span
            v-for="(file, idx) in selectedFiles"
            :key="`${file.name}-${idx}`"
            class="inline-flex items-center gap-1 rounded-full border border-default bg-default px-2.5 py-0.5 text-xs text-highlighted"
          >
            <UIcon name="i-kubai-file-text" class="size-3 shrink-0 text-dimmed" aria-hidden="true" />
            <span class="max-w-[200px] truncate">{{ file.name }}</span>
            <button
              type="button"
              class="ml-0.5 inline-flex items-center text-dimmed hover:text-error"
              :disabled="submitting"
              :aria-label="t('common.delete')"
              @click="removeFile(idx)"
            >
              <UIcon name="i-kubai-x" class="size-3" aria-hidden="true" />
            </button>
          </span>
        </div>
      </div>

      <!-- Optional paste textarea -->
      <div class="space-y-1.5">
        <label for="blog-import-raw" class="block text-xs font-medium text-highlighted">
          {{ t('blog.import.pasteLabel') }}
        </label>
        <UTextarea
          id="blog-import-raw"
          v-model="rawText"
          :rows="5"
          :disabled="submitting"
          :placeholder="t('blog.import.pastePlaceholder')"
          data-testid="blog-import-textarea"
          class="w-full"
          :ui="{ base: 'font-mono text-xs' }"
        />
      </div>

      <!-- Import options -->
      <div class="grid gap-3 rounded-xl border border-default bg-elevated/60 p-3.5 sm:grid-cols-2">
        <div class="space-y-1">
          <label for="blog-import-mode" class="block text-xs font-medium text-highlighted">
            {{ t('blog.import.modeLabel') }}
          </label>
          <Select
            id="blog-import-mode"
            :model-value="mode"
            :options="modeOptions"
            :disabled="submitting"
            :searchable="false"
            size="sm"
            data-testid="blog-import-mode"
            @update:model-value="onModeChange"
          />
        </div>

        <div class="flex flex-col justify-center gap-2">
          <UCheckbox
            v-model="publishImmediately"
            :disabled="submitting"
            size="sm"
            :label="t('blog.import.publishOption')"
            data-testid="blog-import-publish"
          />
          <UCheckbox
            v-model="autoTranslate"
            :disabled="submitting"
            size="sm"
            :label="t('blog.import.autoTranslateOption')"
            data-testid="blog-import-translate"
          />
        </div>
      </div>

      <!-- Error alert -->
      <UAlert
        v-if="errorMessage"
        color="error"
        variant="subtle"
        icon="i-kubai-circle-alert"
        :description="errorMessage"
        data-testid="blog-import-error"
      />

      <!-- Result summary -->
      <div
        v-if="summary"
        data-testid="blog-import-summary"
        class="space-y-2 rounded-xl border border-default bg-default p-3.5 shadow-none"
      >
        <div class="flex flex-wrap items-center gap-2 text-xs font-medium">
          <UBadge size="sm" color="success" variant="subtle">{{ t('blog.import.statCreated', { count: summary.created }) }}</UBadge>
          <UBadge size="sm" color="primary" variant="subtle">{{ t('blog.import.statUpdated', { count: summary.updated }) }}</UBadge>
          <UBadge v-if="summary.skipped > 0" size="sm" color="neutral" variant="subtle">
            {{ t('blog.import.statSkipped', { count: summary.skipped }) }}
          </UBadge>
          <UBadge v-if="summary.failed > 0" size="sm" color="error" variant="subtle">
            {{ t('blog.import.statFailed', { count: summary.failed }) }}
          </UBadge>
          <UBadge v-if="summary.published > 0" size="sm" color="success" variant="subtle">
            {{ t('blog.import.statPublished', { count: summary.published }) }}
          </UBadge>
          <UBadge v-if="summary.translations_queued > 0" size="sm" color="info" variant="subtle">
            {{ t('blog.import.statTranslated', { count: summary.translations_queued }) }}
          </UBadge>
        </div>
        <ul class="max-h-44 space-y-1.5 overflow-y-auto text-xs">
          <li
            v-for="item in summary.results"
            :key="`${item.index}-${item.slug}`"
            class="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-elevated px-2.5 py-1.5"
          >
            <div class="min-w-0">
              <code class="font-mono text-[11px] text-highlighted">/blog/{{ item.slug || '—' }}</code>
              <span v-if="item.error" class="ml-2 text-error">{{ item.error }}</span>
              <span v-else-if="item.translation_error" class="ml-2 text-warning">{{ item.translation_error }}</span>
            </div>
            <UBadge size="sm" variant="subtle" :color="actionColor(item.action)">{{ item.action }}</UBadge>
          </li>
        </ul>
      </div>
    </div>

    <template #footer>
      <UButton type="button" color="neutral" variant="outline" :disabled="submitting" @click="emit('close')">
        {{ t('common.close') }}
      </UButton>
      <UButton
        type="button"
        color="primary"
        variant="solid"
        :loading="submitting"
        :disabled="!hasInput"
        data-testid="blog-import-submit"
        @click="submitImport"
      >
        {{ t('blog.import.submit') }}
      </UButton>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import {
  blogAPI,
  type BlogImportItem,
  type BlogImportMarkdownFile,
  type BlogImportMode,
  type BlogImportRequest,
  type BlogImportSummary,
} from '@/api/blog'
import { useAppStore } from '@/stores/app'

interface QueuedFile {
  name: string
  content: string
}

const emit = defineEmits<{
  close: []
  imported: []
}>()

const { t } = useI18n()
const app = useAppStore()

const fileInput = ref<HTMLInputElement | null>(null)
const selectedFiles = ref<QueuedFile[]>([])
const rawText = ref('')
const mode = ref<BlogImportMode>('upsert')
const publishImmediately = ref(false)
const autoTranslate = ref(true)
const submitting = ref(false)
const errorMessage = ref('')
const summary = ref<BlogImportSummary | null>(null)

const modeOptions = computed(() => [
  { value: 'upsert', label: t('blog.import.modeUpsert') },
  { value: 'skip', label: t('blog.import.modeSkip') },
  { value: 'create_only', label: t('blog.import.modeCreateOnly') },
])

function onModeChange(value: unknown) {
  if (value === 'upsert' || value === 'skip' || value === 'create_only') {
    mode.value = value
  }
}

const hasInput = computed(() => selectedFiles.value.length > 0 || rawText.value.trim().length > 0)

function actionColor(action: string): 'success' | 'primary' | 'neutral' | 'error' {
  if (action === 'created') return 'success'
  if (action === 'updated') return 'primary'
  if (action === 'skipped') return 'neutral'
  return 'error'
}

async function readFiles(fileList: FileList | null) {
  if (!fileList || fileList.length === 0) return
  errorMessage.value = ''
  for (const file of Array.from(fileList)) {
    const content = await file.text()
    selectedFiles.value.push({ name: file.name, content })
  }
}

async function handleFileSelect(event: Event) {
  const input = event.target as HTMLInputElement
  await readFiles(input.files)
  input.value = ''
}

async function handleDrop(event: DragEvent) {
  await readFiles(event.dataTransfer?.files ?? null)
}

function removeFile(index: number) {
  selectedFiles.value.splice(index, 1)
}

function parseJsonIntoLists(
  text: string,
  posts: BlogImportItem[],
  markdownFiles: BlogImportMarkdownFile[],
): boolean {
  const parsed: unknown = JSON.parse(text)
  if (Array.isArray(parsed)) {
    for (const item of parsed) {
      if (item && typeof item === 'object') posts.push(item as BlogImportItem)
    }
    return true
  }
  if (parsed && typeof parsed === 'object') {
    const obj = parsed as Record<string, unknown>
    if (Array.isArray(obj.posts) || Array.isArray(obj.markdown_files)) {
      if (Array.isArray(obj.posts)) {
        for (const item of obj.posts) {
          if (item && typeof item === 'object') posts.push(item as BlogImportItem)
        }
      }
      if (Array.isArray(obj.markdown_files)) {
        for (const item of obj.markdown_files) {
          if (item && typeof item === 'object') markdownFiles.push(item as BlogImportMarkdownFile)
        }
      }
      return true
    }
    if (typeof obj.markdown === 'string' || typeof obj.slug === 'string' || typeof obj.title === 'string') {
      posts.push(obj as unknown as BlogImportItem)
      return true
    }
  }
  return false
}

async function submitImport() {
  if (!hasInput.value || submitting.value) return
  errorMessage.value = ''
  summary.value = null

  const posts: BlogImportItem[] = []
  const markdownFiles: BlogImportMarkdownFile[] = []

  try {
    for (const file of selectedFiles.value) {
      const trimmed = file.content.trim()
      if (!trimmed) continue
      if (file.name.toLowerCase().endsWith('.json') || trimmed.startsWith('{') || trimmed.startsWith('[')) {
        if (!parseJsonIntoLists(trimmed, posts, markdownFiles)) {
          errorMessage.value = t('blog.import.invalidFormat')
          return
        }
      } else {
        markdownFiles.push({ filename: file.name, content: file.content })
      }
    }

    const pasted = rawText.value.trim()
    if (pasted) {
      if (pasted.startsWith('{') || pasted.startsWith('[')) {
        if (!parseJsonIntoLists(pasted, posts, markdownFiles)) {
          errorMessage.value = t('blog.import.invalidFormat')
          return
        }
      } else {
        markdownFiles.push({ filename: 'pasted.md', content: pasted })
      }
    }
  } catch {
    errorMessage.value = t('blog.import.invalidFormat')
    return
  }

  if (posts.length === 0 && markdownFiles.length === 0) {
    errorMessage.value = t('blog.import.emptyInput')
    return
  }

  const payload: BlogImportRequest = {
    mode: mode.value,
    publish: publishImmediately.value,
    auto_translate: autoTranslate.value,
    posts: posts.length > 0 ? posts : undefined,
    markdown_files: markdownFiles.length > 0 ? markdownFiles : undefined,
  }

  submitting.value = true
  try {
    const res = await blogAPI.importPosts(payload)
    summary.value = res
    if (res.created + res.updated > 0) {
      app.showSuccess(t('blog.import.successToast', { count: res.created + res.updated }))
      emit('imported')
    }
  } catch {
    errorMessage.value = t('blog.actionFailed')
  } finally {
    submitting.value = false
  }
}
</script>
