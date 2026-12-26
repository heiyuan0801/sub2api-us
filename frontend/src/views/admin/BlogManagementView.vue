<template>
  <AppLayout>
    <div class="mx-auto max-w-7xl space-y-5">
      <PageHeader :title="t('blog.adminTitle')" :description="t('blog.adminDescription')">
        <template #actions>
          <UButton
            to="/blog"
            target="_blank"
            color="neutral"
            variant="outline"
            size="md"
            trailing-icon="i-kubai-arrow-up-right"
          >
            {{ t('blog.openPublic') }}
          </UButton>
          <UButton
            color="neutral"
            variant="outline"
            size="md"
            icon="i-kubai-rotate-cw"
            :loading="loading"
            :disabled="busy"
            @click="loadPosts"
          >
            {{ t('blog.refresh') }}
          </UButton>
          <UButton
            color="neutral"
            variant="outline"
            size="md"
            icon="i-kubai-upload"
            :disabled="busy"
            data-testid="admin-blog-import"
            @click="importOpen = true"
          >
            {{ t('blog.import.button') }}
          </UButton>
          <UButton
            color="primary"
            variant="solid"
            size="md"
            icon="i-kubai-plus"
            :disabled="busy"
            data-testid="admin-blog-new"
            @click="openNewPost"
          >
            {{ t('blog.newPost') }}
          </UButton>
        </template>
      </PageHeader>

      <!-- List error / conflict banner -->
      <UAlert
        v-if="error"
        :color="conflict ? 'warning' : 'error'"
        variant="subtle"
        :icon="conflict ? 'i-kubai-triangle-alert' : 'i-kubai-circle-alert'"
        orientation="horizontal"
        data-testid="admin-blog-alert"
      >
        <template #description>
          <span>{{ error }}</span>
        </template>
        <template #actions>
          <UButton size="xs" color="neutral" variant="outline" @click="loadPosts">
            {{ t(conflict ? 'blog.reloadLatest' : 'blog.retry') }}
          </UButton>
        </template>
      </UAlert>

      <section class="overflow-hidden rounded-xl border border-default bg-default shadow-none">
        <!-- Initial loading skeleton -->
        <div v-if="loading && posts.length === 0" data-testid="admin-blog-loading" class="space-y-4 p-5">
          <div v-for="item in 4" :key="`admin-blog-sk-${item}`" class="space-y-2">
            <USkeleton class="h-4 w-[45%]" />
            <USkeleton class="h-4 w-[75%]" />
          </div>
        </div>

        <!-- Empty state -->
        <div v-else-if="!loading && !error && posts.length === 0" data-testid="admin-blog-empty">
          <EmptyState
            icon="i-kubai-file-text"
            :title="t('blog.adminEmpty')"
            :description="t('blog.adminEmptyDescription')"
            :action-text="t('blog.newPost')"
            @action="openNewPost"
          />
        </div>

        <template v-else-if="posts.length > 0">
          <DataTable
            :columns="columns"
            :data="posts"
            :loading="loading"
            row-key="id"
            :sticky-first-column="false"
            :sticky-actions-column="false"
          >
            <template #cell-title="{ row }">
              <div class="min-w-0 space-y-1">
                <button
                  type="button"
                  class="block max-w-full truncate text-left text-sm font-medium text-highlighted hover:text-primary hover:underline"
                  :disabled="busy"
                  @click="openEditPost(row.id)"
                >
                  {{ row.title }}
                </button>
                <div class="flex flex-wrap items-center gap-1.5">
                  <code class="inline-block max-w-full truncate rounded border border-default bg-elevated px-1.5 py-0.5 font-mono text-[11px] text-muted">
                    /blog/{{ row.slug }}
                  </code>
                  <span
                    v-if="row.published_slug && row.published_slug !== row.slug"
                    class="text-[11px] text-dimmed"
                  >
                    {{ t('blog.liveSlugHint', { slug: row.published_slug }) }}
                  </span>
                </div>
                <p v-if="row.description" class="line-clamp-1 text-xs text-muted">
                  {{ row.description }}
                </p>
              </div>
            </template>

            <template #cell-status="{ row }">
              <div class="flex flex-wrap items-center gap-1.5">
                <UBadge size="sm" variant="subtle" :color="statusColor(row.status)">
                  {{ statusText(row.status) }}
                </UBadge>
                <UBadge v-if="hasUnpublishedChanges(row)" size="sm" color="warning" variant="subtle">
                  {{ t('blog.unpublishedChanges') }}
                </UBadge>
              </div>
            </template>

            <template #cell-revision="{ row }">
              <div class="flex flex-col gap-0.5 text-xs tabular-nums">
                <span class="font-medium text-highlighted">
                  {{ t('blog.revisionBadge', { revision: row.revision }) }}
                </span>
                <span
                  v-if="row.status === 'published' && row.published_revision > 0"
                  class="text-dimmed"
                >
                  {{ t('blog.publishedRevisionBadge', { revision: row.published_revision }) }}
                </span>
              </div>
            </template>

            <template #cell-updated="{ row }">
              <span class="text-xs tabular-nums text-muted">
                {{ formatUpdated(row.updated_at) }}
              </span>
            </template>

            <template #cell-actions="{ row }">
              <div class="flex flex-wrap items-center justify-end gap-1.5">
                <UButton
                  size="xs"
                  color="neutral"
                  variant="outline"
                  :disabled="busy"
                  :data-testid="`admin-blog-edit-${row.id}`"
                  @click="openEditPost(row.id)"
                >
                  {{ t('blog.edit') }}
                </UButton>
                <UButton
                  v-if="canPublish(row)"
                  size="xs"
                  color="primary"
                  variant="solid"
                  :disabled="busy"
                  :data-testid="`admin-blog-publish-${row.id}`"
                  @click="publishFromList(row)"
                >
                  {{ t(row.status === 'published' ? 'blog.publishUpdate' : 'blog.publish') }}
                </UButton>
                <UButton
                  v-if="row.status === 'published'"
                  size="xs"
                  color="warning"
                  variant="outline"
                  :disabled="busy"
                  :data-testid="`admin-blog-withdraw-${row.id}`"
                  @click="openConfirm('withdraw', row)"
                >
                  {{ t('blog.withdraw') }}
                </UButton>
                <UButton
                  v-if="row.status === 'published'"
                  :to="{ name: 'BlogArticle', params: { slug: row.published_slug || row.slug } }"
                  target="_blank"
                  size="xs"
                  color="neutral"
                  variant="ghost"
                  square
                  icon="i-kubai-arrow-up-right"
                  :aria-label="t('blog.openLive')"
                  :title="t('blog.openLive')"
                />
                <UButton
                  size="xs"
                  color="error"
                  variant="ghost"
                  square
                  icon="i-kubai-trash"
                  :disabled="busy"
                  :aria-label="`${t('blog.delete')} ${row.title}`"
                  :data-testid="`admin-blog-delete-${row.id}`"
                  @click="openConfirm('delete', row)"
                />
              </div>
            </template>

            <template #mobile-card="{ row }">
              <div class="space-y-3">
                <div class="space-y-1.5">
                  <div class="flex flex-wrap items-center gap-1.5">
                    <UBadge size="sm" variant="subtle" :color="statusColor(row.status)">
                      {{ statusText(row.status) }}
                    </UBadge>
                    <UBadge v-if="hasUnpublishedChanges(row)" size="sm" color="warning" variant="subtle">
                      {{ t('blog.unpublishedChanges') }}
                    </UBadge>
                    <span class="ml-auto text-xs tabular-nums text-dimmed">
                      {{ t('blog.revisionBadge', { revision: row.revision }) }}
                    </span>
                  </div>

                  <button
                    type="button"
                    class="block text-left text-sm font-semibold text-highlighted hover:text-primary hover:underline"
                    :disabled="busy"
                    @click="openEditPost(row.id)"
                  >
                    {{ row.title }}
                  </button>
                  <code class="inline-block max-w-full truncate rounded border border-default bg-elevated px-1.5 py-0.5 font-mono text-[11px] text-muted">
                    /blog/{{ row.slug }}
                  </code>
                  <p v-if="row.description" class="line-clamp-2 text-xs text-muted">
                    {{ row.description }}
                  </p>
                  <p class="text-[11px] tabular-nums text-dimmed">
                    {{ t('blog.updatedAt') }}: {{ formatUpdated(row.updated_at) }}
                  </p>
                </div>

                <div class="flex flex-wrap items-center gap-2 border-t border-default pt-3">
                  <UButton
                    size="xs"
                    color="neutral"
                    variant="outline"
                    :disabled="busy"
                    :data-testid="`admin-blog-edit-${row.id}`"
                    @click="openEditPost(row.id)"
                  >
                    {{ t('blog.edit') }}
                  </UButton>
                  <UButton
                    v-if="canPublish(row)"
                    size="xs"
                    color="primary"
                    variant="solid"
                    :disabled="busy"
                    :data-testid="`admin-blog-publish-${row.id}`"
                    @click="publishFromList(row)"
                  >
                    {{ t(row.status === 'published' ? 'blog.publishUpdate' : 'blog.publish') }}
                  </UButton>
                  <UButton
                    v-if="row.status === 'published'"
                    size="xs"
                    color="warning"
                    variant="outline"
                    :disabled="busy"
                    :data-testid="`admin-blog-withdraw-${row.id}`"
                    @click="openConfirm('withdraw', row)"
                  >
                    {{ t('blog.withdraw') }}
                  </UButton>
                  <UButton
                    v-if="row.status === 'published'"
                    :to="{ name: 'BlogArticle', params: { slug: row.published_slug || row.slug } }"
                    target="_blank"
                    size="xs"
                    color="neutral"
                    variant="ghost"
                    trailing-icon="i-kubai-arrow-up-right"
                  >
                    {{ t('blog.openLive') }}
                  </UButton>
                  <UButton
                    size="xs"
                    color="error"
                    variant="ghost"
                    :disabled="busy"
                    :data-testid="`admin-blog-delete-${row.id}`"
                    @click="openConfirm('delete', row)"
                  >
                    {{ t('blog.delete') }}
                  </UButton>
                </div>
              </div>
            </template>
          </DataTable>

          <Pagination
            v-if="total > 0"
            :total="total"
            :page="page"
            :page-size="pageSize"
            @update:page="handlePageChange"
            @update:page-size="handlePageSizeChange"
          />
        </template>
      </section>
    </div>

    <BlogEditorModal
      v-if="editorOpen"
      :key="editorKey"
      :post="editingPost"
      @close="editorOpen = false"
      @changed="loadPosts"
    />

    <BlogImportModal
      v-if="importOpen"
      @close="importOpen = false"
      @imported="loadPosts"
    />

    <BaseDialog
      :show="Boolean(confirmTarget)"
      :title="t(confirmTarget?.kind === 'withdraw' ? 'blog.confirmWithdrawTitle' : 'blog.confirmDeleteTitle')"
      width="narrow"
      :close-on-escape="!busy"
      @close="!busy && (confirmTarget = null)"
    >
      <p v-if="confirmTarget" class="text-sm leading-6 text-default">
        {{
          t(
            confirmTarget.kind === 'withdraw'
              ? 'blog.confirmWithdrawMessage'
              : 'blog.confirmDeleteMessage',
            { title: confirmTarget.title }
          )
        }}
      </p>
      <UAlert
        v-if="dialogError"
        :color="dialogConflict ? 'warning' : 'error'"
        variant="subtle"
        :icon="dialogConflict ? 'i-kubai-triangle-alert' : 'i-kubai-circle-alert'"
        orientation="horizontal"
        class="mt-3"
        data-testid="admin-blog-confirm-alert"
      >
        <template #description>
          <span>{{ dialogError }}</span>
        </template>
        <template v-if="dialogConflict" #actions>
          <UButton
            size="xs"
            color="neutral"
            variant="outline"
            data-testid="admin-blog-confirm-reload"
            @click="reloadAfterDialogConflict"
          >
            {{ t('blog.reloadLatest') }}
          </UButton>
        </template>
      </UAlert>
      <template #footer>
        <UButton type="button" color="neutral" variant="outline" :disabled="busy" @click="confirmTarget = null">
          {{ t('common.cancel') }}
        </UButton>
        <UButton
          type="button"
          :color="confirmTarget?.kind === 'withdraw' ? 'warning' : 'error'"
          variant="solid"
          :loading="busy"
          data-testid="admin-blog-confirm-submit"
          @click="applyConfirm"
        >
          {{ t(confirmTarget?.kind === 'withdraw' ? 'blog.withdraw' : 'blog.delete') }}
        </UButton>
      </template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import Pagination from '@/components/common/Pagination.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import DataTable from '@/components/common/DataTable.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import type { Column } from '@/components/common/types'
import BlogEditorModal from '@/components/admin/BlogEditorModal.vue'
import BlogImportModal from '@/components/admin/BlogImportModal.vue'
import {
  blogAPI,
  BLOG_ADMIN_PAGE_SIZE,
  isBlogConflictError,
  isBlogInvalidError,
  isBlogNotFoundError,
  type BlogAdminSummary,
  type BlogPost,
  type BlogStatus,
} from '@/api/blog'
import { formatDate } from '@/utils/format'
import { useAppStore } from '@/stores/app'

const { t } = useI18n()
const app = useAppStore()

const posts = ref<BlogAdminSummary[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(BLOG_ADMIN_PAGE_SIZE)
const loading = ref(true)
const busy = ref(false)
const error = ref('')
const conflict = ref(false)

const editorOpen = ref(false)
const editingPost = ref<BlogPost>()
const editorKey = ref(0)
const importOpen = ref(false)

const confirmTarget = ref<{
  kind: 'withdraw' | 'delete'
  id: number
  revision: number
  title: string
} | null>(null)
const dialogError = ref('')
const dialogConflict = ref(false)

let loadSequence = 0

const columns = computed<Column[]>(() => [
  { key: 'title', label: t('blog.colTitle'), class: 'min-w-[280px]' },
  { key: 'status', label: t('blog.colStatus'), class: 'w-[190px]' },
  { key: 'revision', label: t('blog.colRevision'), class: 'w-[140px]' },
  { key: 'updated', label: t('blog.colUpdated'), class: 'w-[175px]' },
  { key: 'actions', label: t('blog.colActions'), class: 'w-[280px] text-right' },
])

function statusColor(status: BlogStatus): 'success' | 'warning' | 'neutral' {
  if (status === 'published') return 'success'
  if (status === 'offline') return 'warning'
  return 'neutral'
}

function statusText(status: BlogStatus): string {
  if (status === 'published') return t('blog.statusPublished')
  if (status === 'offline') return t('blog.statusOffline')
  return t('blog.statusDraft')
}

function hasUnpublishedChanges(post: BlogAdminSummary): boolean {
  return post.status === 'published' && post.published_revision > 0 && post.published_revision !== post.revision
}

function canPublish(post: BlogAdminSummary): boolean {
  return post.status !== 'published' || hasUnpublishedChanges(post)
}

function formatUpdated(value: string): string {
  return formatDate(value)
}

function resolveErrorMessage(err: unknown): { message: string; isConflict: boolean } {
  if (isBlogConflictError(err)) {
    return { message: t('blog.conflictError'), isConflict: true }
  }
  if (isBlogInvalidError(err)) {
    return { message: t('blog.invalidError'), isConflict: false }
  }
  if (isBlogNotFoundError(err)) {
    return { message: t('blog.notFoundError'), isConflict: false }
  }
  return { message: t('blog.actionFailed'), isConflict: false }
}

async function loadPosts() {
  const sequence = ++loadSequence
  loading.value = true
  error.value = ''
  conflict.value = false
  try {
    const result = await blogAPI.adminPosts(page.value, pageSize.value)
    if (sequence !== loadSequence) return
    posts.value = result.items
    total.value = result.total
    page.value = result.page
    pageSize.value = result.page_size || pageSize.value
  } catch {
    if (sequence !== loadSequence) return
    error.value = t('blog.loadFailedTitle')
  } finally {
    if (sequence === loadSequence) loading.value = false
  }
}

function openNewPost() {
  editingPost.value = undefined
  editorKey.value++
  editorOpen.value = true
}

async function openEditPost(id: number) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  conflict.value = false
  try {
    editingPost.value = await blogAPI.adminPost(id)
    editorKey.value++
    editorOpen.value = true
  } catch (err) {
    const resolved = resolveErrorMessage(err)
    error.value = resolved.message
    conflict.value = resolved.isConflict
  } finally {
    busy.value = false
  }
}

async function publishFromList(post: BlogAdminSummary) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  conflict.value = false
  try {
    await blogAPI.setPublished(post.id, post.revision, true)
    app.showSuccess(t('blog.publishSuccess'))
    await loadPosts()
  } catch (err) {
    const resolved = resolveErrorMessage(err)
    error.value = resolved.message
    conflict.value = resolved.isConflict
  } finally {
    busy.value = false
  }
}

function openConfirm(kind: 'withdraw' | 'delete', post: BlogAdminSummary) {
  dialogError.value = ''
  dialogConflict.value = false
  confirmTarget.value = {
    kind,
    id: post.id,
    revision: post.revision,
    title: post.title,
  }
}

watch(confirmTarget, () => {
  dialogError.value = ''
  dialogConflict.value = false
})

async function applyConfirm() {
  const target = confirmTarget.value
  if (!target || busy.value) return
  busy.value = true
  dialogError.value = ''
  dialogConflict.value = false
  try {
    if (target.kind === 'withdraw') {
      await blogAPI.setPublished(target.id, target.revision, false)
      app.showSuccess(t('blog.withdrawSuccess'))
    } else {
      await blogAPI.deletePost(target.id, target.revision)
      app.showSuccess(t('blog.deleteSuccess'))
      if (posts.value.length <= 1 && page.value > 1) {
        page.value -= 1
      }
    }
    confirmTarget.value = null
    await loadPosts()
  } catch (err) {
    const resolved = resolveErrorMessage(err)
    dialogError.value = resolved.message
    dialogConflict.value = resolved.isConflict
  } finally {
    busy.value = false
  }
}

async function reloadAfterDialogConflict() {
  confirmTarget.value = null
  await loadPosts()
}

function handlePageChange(nextPage: number) {
  page.value = nextPage
  void loadPosts()
}

function handlePageSizeChange(nextSize: number) {
  pageSize.value = nextSize
  page.value = 1
  void loadPosts()
}

onMounted(loadPosts)
</script>
