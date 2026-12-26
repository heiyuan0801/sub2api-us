<template>
  <BaseDialog
    :show="true"
    :title="dialogTitle"
    width="full"
    :close-on-escape="!busy && !confirmAction"
    :show-close-button="!busy"
    @close="requestClose"
  >
    <form class="space-y-4" @submit.prevent="saveDraft">
      <!-- Status & revision summary bar -->
      <div class="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-default bg-elevated/60 px-3.5 py-2.5 text-xs shadow-none">
        <div class="flex flex-wrap items-center gap-2">
          <UBadge size="sm" variant="subtle" :color="statusTagColor">
            {{ statusLabel }}
          </UBadge>
          <UBadge v-if="form.id > 0" size="sm" color="primary" variant="subtle" class="tabular-nums">
            {{ t('blog.revisionBadge', { revision: form.revision }) }}
          </UBadge>
          <UBadge v-if="hasUnpublishedChanges" size="sm" color="warning" variant="subtle">
            {{ t('blog.unpublishedChanges') }}
          </UBadge>
          <span v-if="dirty" class="font-medium text-muted">
            {{ t('blog.unsaved') }}
          </span>
        </div>
        <span class="text-dimmed">
          {{ t('blog.draftIsolationHint') }}
        </span>
      </div>

      <!-- Error / conflict banner -->
      <UAlert
        v-if="error"
        :color="conflict ? 'warning' : 'error'"
        variant="subtle"
        :icon="conflict ? 'i-kubai-triangle-alert' : 'i-kubai-circle-alert'"
        orientation="horizontal"
        data-testid="blog-editor-alert"
      >
        <template #description>
          <span>{{ error }}</span>
        </template>
        <template v-if="conflict && form.id > 0" #actions>
          <UButton
            size="xs"
            color="neutral"
            variant="outline"
            :loading="busyAction === 'reload'"
            :disabled="busy"
            data-testid="blog-editor-reload-latest"
            @click="reloadLatest"
          >
            {{ t('blog.reloadLatest') }}
          </UButton>
        </template>
      </UAlert>

      <!-- Metadata fields -->
      <div class="grid gap-4 md:grid-cols-2">
        <div class="space-y-1.5" data-testid="blog-editor-title">
          <div class="flex items-center justify-between gap-2">
            <label for="blog-editor-title" class="block text-sm font-medium text-highlighted">
              {{ t('blog.fieldTitle') }} <span class="text-error">*</span>
            </label>
            <span class="text-[11px] tabular-nums text-dimmed">
              {{ [...form.title].length }}/{{ MAX_BLOG_TITLE_LENGTH }}
            </span>
          </div>
          <UInput
            id="blog-editor-title"
            v-model="form.title"
            class="w-full"
            :disabled="isMutating"
            :maxlength="MAX_BLOG_TITLE_LENGTH"
            :placeholder="t('blog.fieldTitlePlaceholder')"
          />
        </div>

        <div class="space-y-1.5" data-testid="blog-editor-slug">
          <label for="blog-editor-slug" class="block text-sm font-medium text-highlighted">
            {{ t('blog.fieldSlug') }} <span class="text-error">*</span>
          </label>
          <div class="flex items-stretch">
            <span class="inline-flex shrink-0 items-center rounded-l-lg border border-r-0 border-accented bg-elevated px-2.5 font-mono text-xs text-muted">
              /blog/
            </span>
            <UInput
              id="blog-editor-slug"
              v-model="form.slug"
              class="min-w-0 flex-1"
              :ui="{ base: 'rounded-l-none' }"
              :disabled="isMutating"
              :maxlength="MAX_BLOG_SLUG_LENGTH"
              :placeholder="t('blog.fieldSlugPlaceholder')"
            />
          </div>
          <p class="text-xs text-dimmed">{{ t('blog.fieldSlugHint') }}</p>
        </div>

        <div class="space-y-1.5 md:col-span-2" data-testid="blog-editor-description">
          <div class="flex items-center justify-between gap-2">
            <label for="blog-editor-description" class="block text-sm font-medium text-highlighted">
              {{ t('blog.fieldDescription') }}
            </label>
            <span class="text-[11px] tabular-nums text-dimmed">
              {{ [...form.description].length }}/{{ MAX_BLOG_DESCRIPTION_LENGTH }}
            </span>
          </div>
          <UTextarea
            id="blog-editor-description"
            v-model="form.description"
            class="w-full"
            :disabled="isMutating"
            :maxlength="MAX_BLOG_DESCRIPTION_LENGTH"
            :rows="2"
            :maxrows="3"
            autoresize
            :placeholder="t('blog.fieldDescriptionPlaceholder')"
          />
        </div>
      </div>

      <!-- Cover image management & authenticated preview -->
      <BlogCoverField
        :post-id="form.id"
        :cover-image="form.cover_image"
        :post-title="form.title"
        :disabled="isMutating"
        :uploading="uploadingCover"
        :error="coverError"
        @select-file="handleCoverFile"
        @remove="removeCover"
      />

      <!-- Split Markdown editor + sanitized live preview -->
      <div class="overflow-hidden rounded-xl border border-default bg-default shadow-none">
        <div class="flex flex-wrap items-center justify-between gap-2 border-b border-default bg-elevated/60 px-3.5 py-2">
          <div class="flex items-center gap-1.5">
            <UButton
              type="button"
              size="xs"
              class="lg:!hidden"
              :color="!mobilePreview ? 'primary' : 'neutral'"
              :variant="!mobilePreview ? 'solid' : 'ghost'"
              data-testid="blog-editor-write-tab"
              @click="mobilePreview = false"
            >
              {{ t('blog.writeTab') }}
            </UButton>
            <UButton
              type="button"
              size="xs"
              class="lg:!hidden"
              :color="mobilePreview ? 'primary' : 'neutral'"
              :variant="mobilePreview ? 'solid' : 'ghost'"
              data-testid="blog-editor-preview-tab"
              @click="mobilePreview = true"
            >
              {{ t('blog.previewTab') }}
            </UButton>
            <span class="hidden text-xs font-semibold text-highlighted lg:inline">
              {{ t('blog.fieldMarkdown') }}
            </span>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <span
              v-if="uploadingInline"
              aria-live="polite"
              data-testid="blog-editor-inline-uploading"
              class="text-xs font-medium text-primary"
            >
              {{
                uploadingInlineFiles > 1
                  ? t('blog.media.uploadingImagesCount', { count: uploadingInlineFiles })
                  : t('blog.media.uploadingImage')
              }}
            </span>
            <UButton
              type="button"
              size="xs"
              color="neutral"
              variant="outline"
              icon="i-lucide-image-plus"
              :loading="uploadingInline"
              :disabled="isMutating"
              :title="t('blog.media.insertImageHint')"
              data-testid="blog-editor-insert-image"
              @click="openInlineImagePicker"
            >
              {{ t('blog.media.insertImage') }}
            </UButton>
            <input
              ref="inlineImageInput"
              type="file"
              multiple
              tabindex="-1"
              class="hidden"
              :accept="BLOG_IMAGE_ACCEPT"
              :aria-label="t('blog.media.insertImage')"
              data-testid="blog-editor-image-input"
              @change="onInlineFileChange"
            />
            <span class="hidden text-xs font-semibold text-muted lg:inline">
              {{ t('blog.previewTab') }}
            </span>
          </div>
        </div>

        <div
          v-if="inlineMediaError"
          role="alert"
          data-testid="blog-editor-media-error"
          class="border-b border-error/20 bg-error/10 px-3.5 py-2 text-xs font-medium text-error"
        >
          {{ inlineMediaError }}
        </div>

        <div class="grid lg:grid-cols-2">
          <div
            data-testid="blog-editor-markdown-dropzone"
            :class="[
              'relative min-w-0 transition-colors',
              mobilePreview && 'hidden lg:block',
              markdownDragging && 'bg-primary/10',
            ]"
            @dragenter="onMarkdownDragEnter"
            @dragover="onMarkdownDragOver"
            @dragleave="onMarkdownDragLeave"
            @drop="onMarkdownDrop"
          >
            <textarea
              ref="markdownTextarea"
              v-model="form.markdown"
              data-testid="blog-editor-markdown"
              :readonly="isMutating"
              :aria-label="t('blog.fieldMarkdown')"
              :placeholder="t('blog.fieldMarkdownPlaceholder')"
              spellcheck="false"
              class="min-h-[340px] w-full resize-y bg-transparent p-4 font-mono text-sm leading-6 text-highlighted placeholder:text-dimmed outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-primary"
              @focus="syncTextareaSelection"
              @click="syncTextareaSelection"
              @keyup="syncTextareaSelection"
              @mouseup="syncTextareaSelection"
              @select="syncTextareaSelection"
              @input="syncTextareaSelection"
              @paste="handleMarkdownPaste"
            />
            <div
              v-if="markdownDragging"
              data-testid="blog-editor-drop-overlay"
              class="pointer-events-none absolute inset-2 flex items-center justify-center rounded-lg border-2 border-dashed border-primary bg-default/90 px-4 text-center text-sm font-medium text-primary"
            >
              {{ t('blog.media.dropImagesHint') }}
            </div>
          </div>

          <section
            data-testid="blog-editor-preview"
            :class="[
              'min-h-[340px] min-w-0 border-default p-4 lg:max-h-[520px] lg:overflow-y-auto lg:border-l',
              !mobilePreview && 'hidden lg:block',
            ]"
          >
            <DocsMarkdown
              v-if="previewMarkdown.trim()"
              blog
              preview
              :preview-article="form.id"
              :markdown="previewMarkdown"
            />
            <p v-else class="py-10 text-center text-sm text-dimmed">
              {{ t('blog.previewEmpty') }}
            </p>
          </section>
        </div>

        <div class="border-t border-default bg-elevated/60 px-3.5 py-1.5 text-xs text-dimmed">
          {{ t('blog.media.insertImageHint') }}
        </div>
      </div>
      <BlogTranslationPanel
        v-model:source-locale="translationLocale"
        :post-id="form.id"
        :revision="form.revision"
        :refresh-key="translationRefresh"
        :queueing="busyAction === 'translate'"
        :disabled="busy || !form.markdown.trim()"
        @queue="queueTranslations"
      />
    </form>

    <template #footer>
      <div class="flex w-full flex-wrap items-center justify-end gap-2">
        <div class="mr-auto flex flex-wrap items-center gap-2">
          <RouterLink
            v-if="liveSlug"
            :to="{ name: 'BlogArticle', params: { slug: liveSlug } }"
            target="_blank"
            data-testid="blog-editor-open-live"
            class="inline-flex items-center gap-1 text-xs font-medium text-primary hover:underline"
          >
            <span>{{ t('blog.openLive') }}</span>
            <UIcon name="i-kubai-arrow-up-right" class="size-3.5 shrink-0" aria-hidden="true" />
          </RouterLink>

          <UButton
            v-if="form.id > 0 && form.status === 'published'"
            type="button"
            color="warning"
            variant="outline"
            size="sm"
            :disabled="busy"
            data-testid="blog-editor-withdraw"
            @click="confirmAction = 'withdraw'"
          >
            {{ t('blog.withdraw') }}
          </UButton>
        </div>

        <UButton type="button" color="neutral" variant="outline" :disabled="busy" @click="requestClose">
          {{ t('common.cancel') }}
        </UButton>

        <UButton
          type="button"
          color="neutral"
          variant="outline"
          :loading="busyAction === 'draft'"
          :disabled="busy"
          data-testid="blog-editor-save-draft"
          @click="saveDraft"
        >
          {{ t('blog.saveDraft') }}
        </UButton>

        <UButton
          type="button"
          color="primary"
          variant="solid"
          :loading="busyAction === 'publish'"
          :disabled="busy || !form.markdown.trim()"
          data-testid="blog-editor-publish"
          @click="publishPost"
        >
          {{ t(form.status === 'published' ? 'blog.publishUpdate' : 'blog.publish') }}
        </UButton>
      </div>
    </template>
  </BaseDialog>

  <BaseDialog
    :show="confirmAction !== null"
    :title="t(confirmAction === 'discard' ? 'blog.discardChangesTitle' : 'blog.confirmWithdrawTitle')"
    width="narrow"
    :z-index="60"
    :close-on-escape="!busy"
    @close="!busy && (confirmAction = null)"
  >
    <p class="text-sm leading-6 text-default">
      {{
        confirmAction === 'discard'
          ? t('blog.discardChanges')
          : t('blog.confirmWithdrawMessage', { title: form.title || form.slug })
      }}
    </p>
    <template #footer>
      <UButton type="button" color="neutral" variant="outline" :disabled="busy" @click="confirmAction = null">
        {{ t('common.cancel') }}
      </UButton>
      <UButton
        v-if="confirmAction === 'discard'"
        type="button"
        color="error"
        variant="solid"
        :disabled="busy"
        data-testid="blog-editor-confirm-discard"
        @click="confirmDiscard"
      >
        {{ t('blog.discardAction') }}
      </UButton>
      <UButton
        v-else
        type="button"
        color="warning"
        variant="solid"
        :loading="busyAction === 'withdraw'"
        :disabled="busy"
        data-testid="blog-editor-confirm-withdraw"
        @click="withdrawPost"
      >
        {{ t('blog.withdraw') }}
      </UButton>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import DocsMarkdown from '@/components/docs/DocsMarkdown.vue'
import BlogCoverField from '@/components/admin/BlogCoverField.vue'
import BlogTranslationPanel from '@/components/admin/BlogTranslationPanel.vue'
import { DEFAULT_LOCALE, isLocaleCode, type LocaleCode } from '@/i18n/localeConfig'
import {
  blogAPI,
  blogImageId,
  isBlogConflictError,
  isBlogInvalidError,
  isBlogNotFoundError,
  isValidBlogSlug,
  MAX_BLOG_DESCRIPTION_LENGTH,
  MAX_BLOG_MARKDOWN_BYTES,
  MAX_BLOG_SLUG_LENGTH,
  MAX_BLOG_TITLE_LENGTH,
  type BlogInput,
  type BlogPost,
} from '@/api/blog'
import {
  BLOG_IMAGE_ACCEPT,
  blogImageValidationErrorKey,
  deriveBlogImageAlt,
  extractClipboardImageFiles,
  extractDroppedFiles,
  formatBlogImageMarkdown,
  hasDraggedFiles,
  rebaseTextRange,
  resolveBlogImageUploadErrorKey,
  validateBlogImageFile,
  type BlogImageValidationError,
  type TextSelectionRange,
} from '@/composables/useBlogEditorMedia'
import { useAppStore } from '@/stores/app'

interface TrackedAnchor extends TextSelectionRange {
  hadUserEdit: boolean
}

const props = defineProps<{ post?: BlogPost }>()
const emit = defineEmits<{ close: []; changed: [post?: BlogPost] }>()

const { t, locale } = useI18n()
const app = useAppStore()

function createFormState(post?: BlogPost): BlogPost {
  if (post) {
    return {
      ...post,
      cover_image: post.cover_image ?? '',
      published_slug: post.published_slug ?? '',
    }
  }
  return {
    id: 0,
    cover_image: '',
    slug: '',
    title: '',
    description: '',
    markdown: '',
    revision: 0,
    status: 'draft',
    published_revision: 0,
    published_slug: '',
    updated_at: '',
  }
}

function editableSnapshot(
  state: Pick<BlogPost, 'slug' | 'title' | 'description' | 'markdown' | 'cover_image' | 'locale'>
): string {
  return JSON.stringify({
    slug: state.slug,
    title: state.title,
    description: state.description,
    markdown: state.markdown,
    cover_image: state.cover_image ?? '',
    locale: state.locale,
  })
}

const form = ref<BlogPost>(createFormState(props.post))
const savedBaseline = ref(editableSnapshot(form.value))
const dirty = computed(() => editableSnapshot(form.value) !== savedBaseline.value)

const busyAction = ref<'' | 'draft' | 'publish' | 'withdraw' | 'reload' | 'translate'>('')
const isMutating = computed(() => busyAction.value !== '')
const uploadingCoverCount = ref(0)
const uploadingInlineCount = ref(0)
const uploadingInlineFiles = ref(0)
const uploadingCover = computed(() => uploadingCoverCount.value > 0)
const uploadingInline = computed(() => uploadingInlineCount.value > 0)
const uploading = computed(() => uploadingCover.value || uploadingInline.value)
const busy = computed(() => isMutating.value || uploading.value)
const translationRefresh = ref(0)
const translationLocale = computed<LocaleCode>({
  get: () => form.value.locale ?? (isLocaleCode(locale.value) ? locale.value : DEFAULT_LOCALE),
  set: value => { form.value.locale = value },
})

const error = ref('')
const coverError = ref('')
const inlineMediaError = ref('')
const conflict = ref(false)
const mobilePreview = ref(false)
const previewMarkdown = ref(form.value.markdown)
const confirmAction = ref<null | 'withdraw' | 'discard'>(null)

const markdownTextarea = ref<HTMLTextAreaElement>()
const inlineImageInput = ref<HTMLInputElement>()
const lastSelection = ref<TextSelectionRange | null>(null)
const markdownDragging = ref(false)
let markdownDragDepth = 0

let sessionToken = 0
let isDisposed = false
const activeAnchors = new Set<TrackedAnchor>()

const dialogTitle = computed(() =>
  form.value.id > 0
    ? `${t('blog.editPost')} · ${form.value.title || form.value.slug}`
    : t('blog.newPost')
)

const liveSlug = computed(() => {
  if (form.value.status !== 'published') return ''
  return form.value.published_slug || form.value.slug
})

const hasUnpublishedChanges = computed(
  () =>
    form.value.status === 'published' &&
    form.value.published_revision > 0 &&
    form.value.published_revision !== form.value.revision
)

const statusTagColor = computed<'success' | 'warning' | 'neutral'>(() => {
  if (form.value.status === 'published') return 'success'
  if (form.value.status === 'offline') return 'warning'
  return 'neutral'
})

const statusLabel = computed(() => {
  if (form.value.status === 'published') return t('blog.statusPublished')
  if (form.value.status === 'offline') return t('blog.statusOffline')
  return t('blog.statusDraft')
})

watch(
  () => form.value.markdown,
  (nextText, prevText) => {
    if (activeAnchors.size === 0 || nextText === prevText) return
    for (const anchor of activeAnchors) {
      const rebased = rebaseTextRange(anchor, prevText, nextText)
      anchor.start = rebased.start
      anchor.end = rebased.end
      anchor.hadUserEdit = true
    }
  },
  { flush: 'sync' }
)

watch(
  () => form.value.markdown,
  (text, _, cleanup) => {
    const timer = setTimeout(() => {
      previewMarkdown.value = text
    }, 120)
    cleanup(() => clearTimeout(timer))
  }
)

onBeforeUnmount(() => {
  isDisposed = true
  sessionToken += 1
  activeAnchors.clear()
})

function syncTextareaSelection() {
  const el = markdownTextarea.value
  if (!el) return
  const textLen = form.value.markdown.length
  const start = Math.max(0, Math.min(el.selectionStart ?? textLen, textLen))
  const end = Math.max(start, Math.min(el.selectionEnd ?? start, textLen))
  lastSelection.value = { start, end }
}

function captureSelectionRange(source: 'picker' | 'paste' | 'drop'): TextSelectionRange {
  const textLen = form.value.markdown.length
  const el = markdownTextarea.value
  if (el && (source === 'paste' || document.activeElement === el)) {
    const start = Math.max(0, Math.min(el.selectionStart ?? textLen, textLen))
    const end = Math.max(start, Math.min(el.selectionEnd ?? start, textLen))
    return { start, end }
  }
  if (lastSelection.value) {
    const start = Math.max(0, Math.min(lastSelection.value.start, textLen))
    const end = Math.max(start, Math.min(lastSelection.value.end, textLen))
    return { start, end }
  }
  if (el) {
    const selStart = el.selectionStart ?? 0
    const selEnd = el.selectionEnd ?? 0
    if (selStart > 0 || selEnd > 0) {
      const start = Math.max(0, Math.min(selStart, textLen))
      const end = Math.max(start, Math.min(selEnd, textLen))
      return { start, end }
    }
  }
  return { start: textLen, end: textLen }
}

function requestClose() {
  if (busy.value) return
  if (dirty.value) {
    confirmAction.value = 'discard'
    return
  }
  emit('close')
}

function confirmDiscard() {
  confirmAction.value = null
  emit('close')
}

function applyServerPost(post: BlogPost, preserveUnsavedFields = false) {
  if (preserveUnsavedFields && dirty.value) {
    form.value = {
      ...form.value,
      id: post.id,
      revision: post.revision,
      status: post.status,
      published_revision: post.published_revision,
      published_slug: post.published_slug ?? '',
      updated_at: post.updated_at,
    }
    return
  }
  form.value = createFormState(post)
  savedBaseline.value = editableSnapshot(form.value)
  previewMarkdown.value = form.value.markdown
}

function setRequestError(err: unknown) {
  if (isBlogConflictError(err)) {
    conflict.value = true
    error.value = t('blog.conflictError')
    return
  }
  conflict.value = false
  if (isBlogInvalidError(err)) {
    error.value = t('blog.invalidError')
  } else if (isBlogNotFoundError(err)) {
    error.value = t('blog.notFoundError')
  } else {
    error.value = t('blog.actionFailed')
  }
}

function buildValidatedInput(requireMarkdown: boolean): BlogInput | null {
  const slug = form.value.slug.trim().toLowerCase()
  const title = form.value.title.trim()
  const description = form.value.description.trim()
  const markdown = form.value.markdown
  const markdownBytes = new TextEncoder().encode(markdown).length

  if (
    !title ||
    [...title].length > MAX_BLOG_TITLE_LENGTH ||
    !isValidBlogSlug(slug) ||
    [...description].length > MAX_BLOG_DESCRIPTION_LENGTH ||
    markdownBytes > MAX_BLOG_MARKDOWN_BYTES
  ) {
    conflict.value = false
    error.value = t('blog.invalidError')
    return null
  }

  if (requireMarkdown && !markdown.trim()) {
    conflict.value = false
    error.value = t('blog.markdownRequiredToPublish')
    return null
  }

  const input: BlogInput = {
    slug,
    title,
    description,
    markdown,
    revision: form.value.id > 0 ? form.value.revision : 0,
    ...(form.value.locale ? { locale: form.value.locale } : {}),
  }

  if (form.value.id > 0 || form.value.cover_image) {
    input.cover_image = form.value.cover_image ?? ''
  }

  return input
}

async function ensureDraftIdForUpload(opToken: number): Promise<number | null> {
  if (form.value.id > 0) {
    return form.value.id
  }

  const slug = form.value.slug.trim().toLowerCase()
  const title = form.value.title.trim()
  if (!title || [...title].length > MAX_BLOG_TITLE_LENGTH || !isValidBlogSlug(slug)) {
    conflict.value = false
    error.value = t('blog.media.titleSlugRequiredForUpload')
    return null
  }

  const input = buildValidatedInput(false)
  if (!input) {
    return null
  }

  busyAction.value = 'draft'
  error.value = ''
  conflict.value = false
  try {
    const saved = await blogAPI.savePost(input, undefined)
    if (isDisposed || opToken !== sessionToken) {
      return null
    }
    applyServerPost(saved)
    emit('changed', saved)
    return saved.id
  } catch (err) {
    if (!isDisposed && opToken === sessionToken) {
      setRequestError(err)
    }
    return null
  } finally {
    if (busyAction.value === 'draft') {
      busyAction.value = ''
    }
  }
}

async function handleCoverFile(file: File) {
  if (isMutating.value || uploadingCover.value) return
  coverError.value = ''

  const validation = validateBlogImageFile(file)
  if (!validation.ok) {
    coverError.value = t(blogImageValidationErrorKey(validation.reason))
    return
  }

  const opToken = sessionToken
  uploadingCoverCount.value += 1
  try {
    const postId = await ensureDraftIdForUpload(opToken)
    if (!postId || isDisposed || opToken !== sessionToken) return

    const uploadedPath = await blogAPI.uploadImage(postId, file)
    if (isDisposed || opToken !== sessionToken || form.value.id !== postId) return

    if (!blogImageId(uploadedPath)) {
      coverError.value = t('blog.media.uploadFailed')
      return
    }

    form.value.cover_image = uploadedPath
    app.showSuccess(t('blog.media.coverUploaded'))
  } catch (err) {
    if (isDisposed || opToken !== sessionToken) return
    coverError.value = t(resolveBlogImageUploadErrorKey(err))
  } finally {
    uploadingCoverCount.value = Math.max(0, uploadingCoverCount.value - 1)
  }
}

function removeCover() {
  if (isMutating.value || uploadingCover.value) return
  coverError.value = ''
  form.value.cover_image = ''
}

function openInlineImagePicker() {
  if (isMutating.value) return
  inlineImageInput.value?.click()
}

function onInlineFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  const files = input.files ? Array.from(input.files) : []
  input.value = ''
  if (files.length === 0 || isMutating.value) return
  void handleInlineImageFiles(files, 'picker')
}

function handleMarkdownPaste(event: ClipboardEvent) {
  const files = extractClipboardImageFiles(event.clipboardData)
  if (files.length === 0) return
  event.preventDefault()
  if (isMutating.value) return
  void handleInlineImageFiles(files, 'paste')
}

function onMarkdownDragEnter(event: DragEvent) {
  if (isMutating.value || !hasDraggedFiles(event.dataTransfer)) return
  event.preventDefault()
  markdownDragDepth += 1
  markdownDragging.value = true
}

function onMarkdownDragOver(event: DragEvent) {
  if (isMutating.value || !hasDraggedFiles(event.dataTransfer)) return
  event.preventDefault()
  if (event.dataTransfer) {
    event.dataTransfer.dropEffect = 'copy'
  }
  markdownDragging.value = true
}

function onMarkdownDragLeave(event: DragEvent) {
  if (!markdownDragging.value) return
  event.preventDefault()
  markdownDragDepth = Math.max(0, markdownDragDepth - 1)
  if (markdownDragDepth === 0) {
    markdownDragging.value = false
  }
}

function onMarkdownDrop(event: DragEvent) {
  const hadFiles = hasDraggedFiles(event.dataTransfer)
  markdownDragDepth = 0
  markdownDragging.value = false
  if (!hadFiles) return
  event.preventDefault()
  if (isMutating.value) return
  const files = extractDroppedFiles(event.dataTransfer)
  if (files.length > 0) {
    void handleInlineImageFiles(files, 'drop')
  }
}

async function handleInlineImageFiles(files: File[], source: 'picker' | 'paste' | 'drop') {
  if (isMutating.value || files.length === 0) return
  inlineMediaError.value = ''

  const validFiles: File[] = []
  const rejectedReasons: BlogImageValidationError[] = []
  for (const file of files) {
    const validation = validateBlogImageFile(file)
    if (validation.ok) {
      validFiles.push(file)
    } else {
      rejectedReasons.push(validation.reason)
    }
  }

  if (validFiles.length === 0) {
    inlineMediaError.value = t(blogImageValidationErrorKey(rejectedReasons[0] ?? 'unsupportedType'))
    return
  }

  const opToken = sessionToken
  const initialRange = captureSelectionRange(source)
  const anchor: TrackedAnchor = {
    start: initialRange.start,
    end: initialRange.end,
    hadUserEdit: false,
  }
  activeAnchors.add(anchor)

  uploadingInlineCount.value += 1
  uploadingInlineFiles.value += validFiles.length

  try {
    const postId = await ensureDraftIdForUpload(opToken)
    if (!postId || isDisposed || opToken !== sessionToken) return

    const uploaded: Array<{ alt: string; path: string }> = []
    let failedCount = 0
    let firstUploadErrorKey = ''

    for (const file of validFiles) {
      if (isDisposed || opToken !== sessionToken || form.value.id !== postId) return
      try {
        const path = await blogAPI.uploadImage(postId, file)
        if (isDisposed || opToken !== sessionToken || form.value.id !== postId) return
        if (!blogImageId(path)) {
          failedCount += 1
          if (!firstUploadErrorKey) firstUploadErrorKey = 'blog.media.uploadFailed'
          continue
        }
        uploaded.push({
          alt: deriveBlogImageAlt(file.name, t('blog.media.defaultImageAlt')),
          path,
        })
      } catch (err) {
        if (isDisposed || opToken !== sessionToken) return
        failedCount += 1
        if (!firstUploadErrorKey) {
          firstUploadErrorKey = resolveBlogImageUploadErrorKey(err)
        }
      }
    }

    if (isDisposed || opToken !== sessionToken || form.value.id !== postId) return

    if (uploaded.length > 0) {
      const currentText = form.value.markdown
      const insertStart = Math.max(0, Math.min(anchor.start, currentText.length))
      const insertEnd = Math.max(insertStart, Math.min(anchor.end, currentText.length))
      const beforeText = currentText.slice(0, insertStart)
      const afterText = currentText.slice(insertEnd)
      const snippet = formatBlogImageMarkdown(uploaded, beforeText, afterText)

      const el = markdownTextarea.value
      const isTextareaFocused = Boolean(el && document.activeElement === el)
      const userCaretBeforeInsert =
        isTextareaFocused && el
          ? {
              start: el.selectionStart ?? currentText.length,
              end: el.selectionEnd ?? currentText.length,
            }
          : null

      activeAnchors.delete(anchor)

      form.value.markdown = beforeText + snippet + afterText
      previewMarkdown.value = form.value.markdown

      const caretAfterSnippet = insertStart + snippet.length
      const delta = snippet.length - (insertEnd - insertStart)

      if (!anchor.hadUserEdit) {
        mobilePreview.value = false
      }

      await nextTick()
      if (isDisposed || opToken !== sessionToken) return

      if (el && userCaretBeforeInsert && anchor.hadUserEdit) {
        const nextStart =
          userCaretBeforeInsert.start >= insertEnd
            ? userCaretBeforeInsert.start + delta
            : userCaretBeforeInsert.start <= insertStart
              ? userCaretBeforeInsert.start
              : caretAfterSnippet
        const nextEnd =
          userCaretBeforeInsert.end >= insertEnd
            ? userCaretBeforeInsert.end + delta
            : userCaretBeforeInsert.end <= insertStart
              ? userCaretBeforeInsert.end
              : caretAfterSnippet
        el.setSelectionRange(nextStart, nextEnd)
        lastSelection.value = { start: nextStart, end: nextEnd }
      } else if (el) {
        el.focus()
        el.setSelectionRange(caretAfterSnippet, caretAfterSnippet)
        lastSelection.value = { start: caretAfterSnippet, end: caretAfterSnippet }
      }
    }

    const totalFailures = failedCount + rejectedReasons.length
    if (totalFailures > 0) {
      if (uploaded.length > 0) {
        inlineMediaError.value = t('blog.media.partialUploadError', {
          uploaded: uploaded.length,
          failed: totalFailures,
        })
      } else {
        inlineMediaError.value = t(
          firstUploadErrorKey || blogImageValidationErrorKey(rejectedReasons[0] ?? 'unsupportedType')
        )
        if (!anchor.hadUserEdit) {
          const textLen = form.value.markdown.length
          const start = Math.max(0, Math.min(anchor.start, textLen))
          const end = Math.max(start, Math.min(anchor.end, textLen))
          lastSelection.value = { start, end }
          const el = markdownTextarea.value
          if (el) {
            await nextTick()
            if (!isDisposed && opToken === sessionToken && !anchor.hadUserEdit) {
              el.setSelectionRange(start, end)
            }
          }
        }
      }
    }
  } finally {
    activeAnchors.delete(anchor)
    uploadingInlineCount.value = Math.max(0, uploadingInlineCount.value - 1)
    uploadingInlineFiles.value = Math.max(0, uploadingInlineFiles.value - validFiles.length)
  }
}

async function saveDraft() {
  if (busy.value) return
  const input = buildValidatedInput(false)
  if (!input) return

  busyAction.value = 'draft'
  error.value = ''
  coverError.value = ''
  inlineMediaError.value = ''
  conflict.value = false
  try {
    const saved = await blogAPI.savePost(input, form.value.id || undefined)
    applyServerPost(saved)
    emit('changed', saved)
    app.showSuccess(t('blog.draftSaved'))
  } catch (err) {
    setRequestError(err)
  } finally {
    busyAction.value = ''
  }
}

async function queueTranslations(locales: LocaleCode[]) {
  if (busy.value || locales.length === 0) return
  form.value.locale = translationLocale.value
  const input = buildValidatedInput(true)
  if (!input) return

  busyAction.value = 'translate'
  error.value = ''
  conflict.value = false
  try {
    if (form.value.id === 0 || dirty.value) {
      const draft = await blogAPI.savePost(input, form.value.id || undefined)
      applyServerPost(draft)
      emit('changed', draft)
    }
    await blogAPI.queueTranslations(form.value.id, form.value.revision, locales)
    translationRefresh.value++
    app.showSuccess(t('blog.translation.queuedToast'))
  } catch (err) {
    setRequestError(err)
  } finally {
    busyAction.value = ''
  }
}

async function publishPost() {
  if (busy.value) return
  const input = buildValidatedInput(true)
  if (!input) return

  busyAction.value = 'publish'
  error.value = ''
  coverError.value = ''
  inlineMediaError.value = ''
  conflict.value = false
  try {
    if (form.value.id === 0 || dirty.value) {
      const saved = await blogAPI.savePost(input, form.value.id || undefined)
      applyServerPost(saved)
      emit('changed', saved)
    }
    const published = await blogAPI.setPublished(form.value.id, form.value.revision, true)
    applyServerPost(published)
    emit('changed', published)
    app.showSuccess(t('blog.publishSuccess'))
  } catch (err) {
    setRequestError(err)
  } finally {
    busyAction.value = ''
  }
}

async function withdrawPost() {
  if (busy.value || form.value.id <= 0) return
  confirmAction.value = null
  busyAction.value = 'withdraw'
  error.value = ''
  conflict.value = false
  try {
    const withdrawn = await blogAPI.setPublished(form.value.id, form.value.revision, false)
    applyServerPost(withdrawn, true)
    emit('changed', withdrawn)
    app.showSuccess(t('blog.withdrawSuccess'))
  } catch (err) {
    setRequestError(err)
  } finally {
    busyAction.value = ''
  }
}

async function reloadLatest() {
  if (busy.value || form.value.id <= 0) return
  busyAction.value = 'reload'
  error.value = ''
  coverError.value = ''
  inlineMediaError.value = ''
  try {
    const latest = await blogAPI.adminPost(form.value.id)
    sessionToken += 1
    activeAnchors.clear()
    applyServerPost(latest)
    conflict.value = false
    emit('changed', latest)
    app.showSuccess(t('blog.reloadedLatest'))
  } catch (err) {
    setRequestError(err)
  } finally {
    busyAction.value = ''
  }
}
</script>
