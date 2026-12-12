<template>
  <BaseDialog
    :show="true"
    :title="t('blog.import.title')"
    width="normal"
    :close-on-escape="!submitting"
    @close="!submitting && emit('close')"
  >
    <div class="space-y-4">
      <p class="text-xs leading-5 text-[var(--app-text-secondary)]">
        {{ t('blog.import.subtitle') }}
      </p>

      <!-- File upload drop zone -->
      <div
        class="rounded-xl border border-dashed border-[var(--app-border-strong)] bg-[var(--app-surface-subtle)] p-4 text-center"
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
          <Upload class="size-5 text-[var(--app-text-muted)]" aria-hidden="true" />
          <p class="text-xs text-[var(--app-text-secondary)]">
            {{ t('blog.import.dropHint') }}
          </p>
          <AButton
            html-type="button"
            size="small"
            type="outline"
            :disabled="submitting"
            @click="fileInput?.click()"
          >
            {{ t('blog.import.chooseFiles') }}
          </AButton>
        </div>

        <div v-if="selectedFiles.length > 0" class="mt-3 flex flex-wrap justify-center gap-1.5">
          <span
            v-for="(file, idx) in selectedFiles"
            :key="`${file.name}-${idx}`"
            class="inline-flex items-center gap-1 rounded-full border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] px-2.5 py-0.5 text-xs text-[var(--app-text-primary)]"
          >
            <FileText class="size-3 text-[var(--app-text-muted)]" aria-hidden="true" />
            <span class="max-w-[200px] truncate">{{ file.name }}</span>
            <button
              type="button"
              class="ml-0.5 text-[var(--app-text-muted)] hover:text-red-500"
              :disabled="submitting"
              :aria-label="t('common.delete')"
              @click="removeFile(idx)"
            >
              ×
            </button>
          </span>
        </div>
      </div>

      <!-- Optional paste textarea -->
      <div class="space-y-1.5">
        <label for="blog-import-raw" class="block text-xs font-medium text-[var(--app-text-primary)]">
          {{ t('blog.import.pasteLabel') }}
        </label>
        <textarea
          id="blog-import-raw"
          v-model="rawText"
          rows="5"
          :disabled="submitting"
          :placeholder="t('blog.import.pastePlaceholder')"
          data-testid="blog-import-textarea"
          class="w-full rounded-lg border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] p-2.5 font-mono text-xs text-[var(--app-text-primary)] focus:border-[rgb(var(--primary-6))] focus:outline-none"
        />
      </div>

      <!-- Import options -->
      <div class="grid gap-3 rounded-xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)] p-3.5 sm:grid-cols-2">
        <label class="space-y-1">
          <span class="block text-xs font-medium text-[var(--app-text-primary)]">
            {{ t('blog.import.modeLabel') }}
          </span>
          <select
            v-model="mode"
            :disabled="submitting"
            data-testid="blog-import-mode"
            class="w-full rounded-lg border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] px-2.5 py-1.5 text-xs text-[var(--app-text-primary)]"
          >
            <option value="upsert">{{ t('blog.import.modeUpsert') }}</option>
            <option value="skip">{{ t('blog.import.modeSkip') }}</option>
            <option value="create_only">{{ t('blog.import.modeCreateOnly') }}</option>
          </select>
        </label>

        <div class="flex flex-col justify-center gap-2">
          <label class="inline-flex items-center gap-2 text-xs text-[var(--app-text-primary)]">
            <input
              v-model="publishImmediately"
              type="checkbox"
              :disabled="submitting"
              data-testid="blog-import-publish"
              class="rounded border-[var(--app-border-strong)]"
            />
            <span>{{ t('blog.import.publishOption') }}</span>
          </label>
          <label class="inline-flex items-center gap-2 text-xs text-[var(--app-text-primary)]">
            <input
              v-model="autoTranslate"
              type="checkbox"
              :disabled="submitting"
              data-testid="blog-import-translate"
              class="rounded border-[var(--app-border-strong)]"
            />
            <span>{{ t('blog.import.autoTranslateOption') }}</span>
          </label>
        </div>
      </div>

      <!-- Error alert -->
      <AAlert v-if="errorMessage" type="error" show-icon data-testid="blog-import-error">
        {{ errorMessage }}
      </AAlert>

      <!-- Result summary -->
      <div
        v-if="summary"
        data-testid="blog-import-summary"
        class="space-y-2 rounded-xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] p-3.5"
      >
        <div class="flex flex-wrap items-center gap-2 text-xs font-medium">
          <ATag size="small" color="green">{{ t('blog.import.statCreated', { count: summary.created }) }}</ATag>
          <ATag size="small" color="arcoblue">{{ t('blog.import.statUpdated', { count: summary.updated }) }}</ATag>
          <ATag v-if="summary.skipped > 0" size="small" color="gray">
            {{ t('blog.import.statSkipped', { count: summary.skipped }) }}
          </ATag>
          <ATag v-if="summary.failed > 0" size="small" color="red">
            {{ t('blog.import.statFailed', { count: summary.failed }) }}
          </ATag>
          <ATag v-if="summary.published > 0" size="small" color="lime">
            {{ t('blog.import.statPublished', { count: summary.published }) }}
          </ATag>
          <ATag v-if="summary.translations_queued > 0" size="small" color="purple">
            {{ t('blog.import.statTranslated', { count: summary.translations_queued }) }}
          </ATag>
        </div>
        <ul class="max-h-44 space-y-1.5 overflow-y-auto text-xs">
          <li
            v-for="item in summary.results"
            :key="`${item.index}-${item.slug}`"
            class="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-[var(--app-surface-subtle)] px-2.5 py-1.5"
          >
            <div class="min-w-0">
              <code class="font-mono text-[11px] text-[var(--app-text-primary)]">/blog/{{ item.slug || '—' }}</code>
              <span v-if="item.error" class="ml-2 text-red-500">{{ item.error }}</span>
              <span v-else-if="item.translation_error" class="ml-2 text-amber-600">{{ item.translation_error }}</span>
            </div>
            <ATag size="small" :color="actionColor(item.action)">{{ item.action }}</ATag>
          </li>
        </ul>
      </div>
    </div>

    <template #footer>
      <AButton html-type="button" type="outline" :disabled="submitting" @click="emit('close')">
        {{ t('common.close') }}
      </AButton>
      <AButton
        html-type="button"
        type="primary"
        :loading="submitting"
        :disabled="!hasInput"
        data-testid="blog-import-submit"
        @click="submitImport"
      >
        {{ t('blog.import.submit') }}
      </AButton>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AAlert from '@arco-design/web-vue/es/alert'
import '@arco-design/web-vue/es/alert/style/css.js'
import AButton from '@arco-design/web-vue/es/button'
import ATag from '@arco-design/web-vue/es/tag'
import '@arco-design/web-vue/es/tag/style/css.js'
import { FileText, Upload } from '@lucide/vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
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

const hasInput = computed(() => selectedFiles.value.length > 0 || rawText.value.trim().length > 0)

function actionColor(action: string): string {
  if (action === 'created') return 'green'
  if (action === 'updated') return 'arcoblue'
  if (action === 'skipped') return 'gray'
  return 'red'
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
