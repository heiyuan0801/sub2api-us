<template>
  <AppLayout>
    <div class="mx-auto max-w-7xl space-y-5">
      <PageHeader :title="t('blog.adminTitle')" :description="t('blog.adminDescription')">
        <template #actions>
          <RouterLink
            to="/blog"
            target="_blank"
            class="arco-btn arco-btn-outline arco-btn-shape-square arco-btn-size-medium arco-btn-status-normal inline-flex items-center gap-1.5"
          >
            <span>{{ t('blog.openPublic') }}</span>
            <ArrowUpRight class="size-4" aria-hidden="true" />
          </RouterLink>
          <AButton type="outline" :loading="loading" :disabled="busy" @click="loadPosts">
            <template #icon>
              <RefreshCw class="size-4" aria-hidden="true" />
            </template>
            {{ t('blog.refresh') }}
          </AButton>
          <AButton type="outline" :disabled="busy" data-testid="admin-blog-import" @click="importOpen = true">
            <template #icon>
              <Upload class="size-4" aria-hidden="true" />
            </template>
            {{ t('blog.import.button') }}
          </AButton>
          <AButton type="primary" :disabled="busy" data-testid="admin-blog-new" @click="openNewPost">
            <template #icon>
              <Plus class="size-4" aria-hidden="true" />
            </template>
            {{ t('blog.newPost') }}
          </AButton>
        </template>
      </PageHeader>

      <!-- List error / conflict banner -->
      <AAlert
        v-if="error"
        :type="conflict ? 'warning' : 'error'"
        data-testid="admin-blog-alert"
        show-icon
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <span>{{ error }}</span>
          <AButton size="mini" type="outline" @click="loadPosts">
            {{ t(conflict ? 'blog.reloadLatest' : 'blog.retry') }}
          </AButton>
        </div>
      </AAlert>

      <section class="overflow-hidden rounded-2xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)]">
        <!-- Initial loading skeleton -->
        <div v-if="loading && posts.length === 0" data-testid="admin-blog-loading" class="space-y-4 p-5">
          <ASkeleton v-for="item in 4" :key="`admin-blog-sk-${item}`" animation>
            <ASkeletonLine :rows="2" :widths="['45%', '75%']" :line-height="16" />
          </ASkeleton>
        </div>

        <!-- Empty state -->
        <div v-else-if="!loading && !error && posts.length === 0" data-testid="admin-blog-empty" class="px-6 py-14 text-center">
          <AEmpty :description="t('blog.adminEmpty')" />
          <p class="mx-auto mt-2 max-w-md text-sm text-[var(--app-text-secondary)]">
            {{ t('blog.adminEmptyDescription') }}
          </p>
          <div class="mt-5">
            <AButton type="primary" @click="openNewPost">
              <template #icon>
                <Plus class="size-4" aria-hidden="true" />
              </template>
              {{ t('blog.newPost') }}
            </AButton>
          </div>
        </div>

        <template v-else-if="posts.length > 0">
          <!-- Desktop table -->
          <div class="hidden md:block">
            <ATable
              :data="posts"
              :loading="loading"
              :pagination="false"
              :bordered="false"
              row-key="id"
            >
              <template #columns>
                <ATableColumn :title="t('blog.colTitle')" :min-width="280">
                  <template #cell="{ record }">
                    <div class="min-w-0 space-y-1">
                      <button
                        type="button"
                        class="block max-w-full truncate text-left text-sm font-medium text-[var(--app-text-primary)] hover:text-[rgb(var(--primary-6))] hover:underline"
                        :disabled="busy"
                        @click="openEditPost(record.id)"
                      >
                        {{ record.title }}
                      </button>
                      <div class="flex flex-wrap items-center gap-1.5">
                        <code class="inline-block max-w-full truncate rounded border border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)] px-1.5 py-0.5 font-mono text-[11px] text-[var(--app-text-secondary)]">
                          /blog/{{ record.slug }}
                        </code>
                        <span
                          v-if="record.published_slug && record.published_slug !== record.slug"
                          class="text-[11px] text-[var(--app-text-muted)]"
                        >
                          {{ t('blog.liveSlugHint', { slug: record.published_slug }) }}
                        </span>
                      </div>
                      <p v-if="record.description" class="line-clamp-1 text-xs text-[var(--app-text-secondary)]">
                        {{ record.description }}
                      </p>
                    </div>
                  </template>
                </ATableColumn>

                <ATableColumn :title="t('blog.colStatus')" :width="190">
                  <template #cell="{ record }">
                    <div class="flex flex-wrap items-center gap-1.5">
                      <ATag size="small" :color="statusColor(record.status)">
                        {{ statusText(record.status) }}
                      </ATag>
                      <ATag v-if="hasUnpublishedChanges(record)" size="small" color="gold">
                        {{ t('blog.unpublishedChanges') }}
                      </ATag>
                    </div>
                  </template>
                </ATableColumn>

                <ATableColumn :title="t('blog.colRevision')" :width="140">
                  <template #cell="{ record }">
                    <div class="flex flex-col gap-0.5 text-xs tabular-nums">
                      <span class="font-medium text-[var(--app-text-primary)]">
                        {{ t('blog.revisionBadge', { revision: record.revision }) }}
                      </span>
                      <span
                        v-if="record.status === 'published' && record.published_revision > 0"
                        class="text-[var(--app-text-muted)]"
                      >
                        {{ t('blog.publishedRevisionBadge', { revision: record.published_revision }) }}
                      </span>
                    </div>
                  </template>
                </ATableColumn>

                <ATableColumn :title="t('blog.colUpdated')" :width="175">
                  <template #cell="{ record }">
                    <span class="text-xs tabular-nums text-[var(--app-text-secondary)]">
                      {{ formatUpdated(record.updated_at) }}
                    </span>
                  </template>
                </ATableColumn>

                <ATableColumn :title="t('blog.colActions')" :width="280" align="right">
                  <template #cell="{ record }">
                    <div class="flex flex-wrap items-center justify-end gap-1.5">
                      <AButton
                        size="mini"
                        type="outline"
                        :disabled="busy"
                        :data-testid="`admin-blog-edit-${record.id}`"
                        @click="openEditPost(record.id)"
                      >
                        {{ t('blog.edit') }}
                      </AButton>
                      <AButton
                        v-if="canPublish(record)"
                        size="mini"
                        type="primary"
                        :disabled="busy"
                        :data-testid="`admin-blog-publish-${record.id}`"
                        @click="publishFromList(record)"
                      >
                        {{ t(record.status === 'published' ? 'blog.publishUpdate' : 'blog.publish') }}
                      </AButton>
                      <AButton
                        v-if="record.status === 'published'"
                        size="mini"
                        type="outline"
                        status="warning"
                        :disabled="busy"
                        :data-testid="`admin-blog-withdraw-${record.id}`"
                        @click="openConfirm('withdraw', record)"
                      >
                        {{ t('blog.withdraw') }}
                      </AButton>
                      <RouterLink
                        v-if="record.status === 'published'"
                        :to="{ name: 'BlogArticle', params: { slug: record.published_slug || record.slug } }"
                        target="_blank"
                        :aria-label="t('blog.openLive')"
                        :title="t('blog.openLive')"
                        class="arco-btn arco-btn-text arco-btn-shape-square arco-btn-size-mini arco-btn-status-normal inline-flex items-center justify-center"
                      >
                        <ArrowUpRight class="size-3.5" aria-hidden="true" />
                      </RouterLink>
                      <AButton
                        size="mini"
                        type="text"
                        status="danger"
                        :disabled="busy"
                        :aria-label="`${t('blog.delete')} ${record.title}`"
                        :data-testid="`admin-blog-delete-${record.id}`"
                        @click="openConfirm('delete', record)"
                      >
                        <template #icon>
                          <Trash2 class="size-3.5" aria-hidden="true" />
                        </template>
                      </AButton>
                    </div>
                  </template>
                </ATableColumn>
              </template>
            </ATable>
          </div>

          <!-- Mobile card list -->
          <div class="divide-y divide-[var(--app-border-subtle)] md:hidden">
            <div v-for="post in posts" :key="`mobile-${post.id}`" class="space-y-3 p-4">
              <div class="space-y-1.5">
                <div class="flex flex-wrap items-center gap-1.5">
                  <ATag size="small" :color="statusColor(post.status)">
                    {{ statusText(post.status) }}
                  </ATag>
                  <ATag v-if="hasUnpublishedChanges(post)" size="small" color="gold">
                    {{ t('blog.unpublishedChanges') }}
                  </ATag>
                  <span class="ml-auto text-xs tabular-nums text-[var(--app-text-muted)]">
                    {{ t('blog.revisionBadge', { revision: post.revision }) }}
                  </span>
                </div>

                <button
                  type="button"
                  class="block text-left text-sm font-semibold text-[var(--app-text-primary)] hover:underline"
                  :disabled="busy"
                  @click="openEditPost(post.id)"
                >
                  {{ post.title }}
                </button>
                <code class="inline-block max-w-full truncate rounded border border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)] px-1.5 py-0.5 font-mono text-[11px] text-[var(--app-text-secondary)]">
                  /blog/{{ post.slug }}
                </code>
                <p v-if="post.description" class="line-clamp-2 text-xs text-[var(--app-text-secondary)]">
                  {{ post.description }}
                </p>
                <p class="text-[11px] tabular-nums text-[var(--app-text-muted)]">
                  {{ t('blog.updatedAt') }}: {{ formatUpdated(post.updated_at) }}
                </p>
              </div>

              <div class="flex flex-wrap items-center gap-2">
                <AButton size="mini" type="outline" :disabled="busy" @click="openEditPost(post.id)">
                  {{ t('blog.edit') }}
                </AButton>
                <AButton
                  v-if="canPublish(post)"
                  size="mini"
                  type="primary"
                  :disabled="busy"
                  @click="publishFromList(post)"
                >
                  {{ t(post.status === 'published' ? 'blog.publishUpdate' : 'blog.publish') }}
                </AButton>
                <AButton
                  v-if="post.status === 'published'"
                  size="mini"
                  type="outline"
                  status="warning"
                  :disabled="busy"
                  @click="openConfirm('withdraw', post)"
                >
                  {{ t('blog.withdraw') }}
                </AButton>
                <RouterLink
                  v-if="post.status === 'published'"
                  :to="{ name: 'BlogArticle', params: { slug: post.published_slug || post.slug } }"
                  target="_blank"
                  class="arco-btn arco-btn-text arco-btn-shape-square arco-btn-size-mini arco-btn-status-normal inline-flex items-center gap-1"
                >
                  <span>{{ t('blog.openLive') }}</span>
                  <ArrowUpRight class="size-3.5" aria-hidden="true" />
                </RouterLink>
                <AButton
                  size="mini"
                  type="text"
                  status="danger"
                  :disabled="busy"
                  @click="openConfirm('delete', post)"
                >
                  {{ t('blog.delete') }}
                </AButton>
              </div>
            </div>
          </div>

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
      <p v-if="confirmTarget" class="text-sm leading-6 text-[var(--app-text-primary)]">
        {{
          t(
            confirmTarget.kind === 'withdraw'
              ? 'blog.confirmWithdrawMessage'
              : 'blog.confirmDeleteMessage',
            { title: confirmTarget.title }
          )
        }}
      </p>
      <AAlert
        v-if="dialogError"
        :type="dialogConflict ? 'warning' : 'error'"
        class="mt-3"
        data-testid="admin-blog-confirm-alert"
        show-icon
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <span>{{ dialogError }}</span>
          <AButton
            v-if="dialogConflict"
            size="mini"
            type="outline"
            data-testid="admin-blog-confirm-reload"
            @click="reloadAfterDialogConflict"
          >
            {{ t('blog.reloadLatest') }}
          </AButton>
        </div>
      </AAlert>
      <template #footer>
        <AButton html-type="button" type="outline" :disabled="busy" @click="confirmTarget = null">
          {{ t('common.cancel') }}
        </AButton>
        <AButton
          html-type="button"
          type="primary"
          :status="confirmTarget?.kind === 'withdraw' ? 'warning' : 'danger'"
          :loading="busy"
          data-testid="admin-blog-confirm-submit"
          @click="applyConfirm"
        >
          {{ t(confirmTarget?.kind === 'withdraw' ? 'blog.withdraw' : 'blog.delete') }}
        </AButton>
      </template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AAlert from '@arco-design/web-vue/es/alert'
import '@arco-design/web-vue/es/alert/style/css.js'
import AButton from '@arco-design/web-vue/es/button'
import AEmpty from '@arco-design/web-vue/es/empty'
import '@arco-design/web-vue/es/empty/style/css.js'
import ASkeleton from '@arco-design/web-vue/es/skeleton'
import '@arco-design/web-vue/es/skeleton/style/css.js'
import ATable from '@arco-design/web-vue/es/table'
import '@arco-design/web-vue/es/table/style/css.js'
import ATag from '@arco-design/web-vue/es/tag'
import '@arco-design/web-vue/es/tag/style/css.js'
import { ArrowUpRight, Plus, RefreshCw, Trash2, Upload } from '@lucide/vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import Pagination from '@/components/common/Pagination.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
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

const ASkeletonLine = ASkeleton.Line
const ATableColumn = ATable.Column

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

function statusColor(status: BlogStatus): string {
  if (status === 'published') return 'green'
  if (status === 'offline') return 'orangered'
  return 'gray'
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
