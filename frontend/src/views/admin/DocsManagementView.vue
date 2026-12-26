<template>
  <AppLayout>
    <div class="mx-auto max-w-7xl space-y-6">
      <PageHeader :title="t('docs.adminTitle')">
        <template #actions>
          <UButton
            color="neutral"
            variant="outline"
            size="md"
            icon="i-kubai-settings"
            data-testid="docs-translation-settings-btn"
            @click="translationSettingsOpen = true"
          >
            {{ t('docs.translation.settings') }}
          </UButton>
          <RouterLink to="/docs" target="_blank" class="inline-flex">
            <UButton
              as="span"
              color="neutral"
              variant="outline"
              size="md"
              trailing-icon="i-kubai-arrow-up-right"
            >
              {{ t('docs.title') }}
            </UButton>
          </RouterLink>
          <UButton
            color="primary"
            variant="solid"
            size="md"
            icon="i-kubai-plus"
            :disabled="!selectedCategory || busy"
            @click="newArticle"
          >
            {{ t('docs.newArticle') }}
          </UButton>
        </template>
      </PageHeader>

      <UAlert
        v-if="error"
        color="error"
        variant="subtle"
        icon="i-kubai-circle-alert"
        orientation="horizontal"
        role="alert"
      >
        <template #description>
          <span>{{ error }}</span>
        </template>
        <template #actions>
          <UButton color="neutral" variant="outline" size="xs" @click="load">{{ t('docs.retry') }}</UButton>
        </template>
      </UAlert>

      <div class="grid gap-5 lg:grid-cols-[260px_minmax(0,1fr)]">
        <aside class="self-start rounded-xl border border-default bg-default shadow-none">
          <div class="flex items-center justify-between gap-2 border-b border-default px-4 py-3">
            <h3 class="text-sm font-semibold tracking-tight text-highlighted">{{ t('docs.categories') }}</h3>
            <div class="flex items-center gap-1">
              <span
                v-if="translatingCategories && categoryTranslateProgress"
                data-testid="docs-categories-translate-progress"
                class="mr-1 text-[11px] font-medium tabular-nums text-muted"
              >
                {{ categoryTranslateProgress.current }}/{{ categoryTranslateProgress.total }}
              </span>
              <UButton
                color="neutral"
                variant="outline"
                size="xs"
                square
                data-testid="docs-categories-auto-translate-btn"
                :aria-label="
                  translatingCategories && categoryTranslateProgress
                    ? t('docs.categoryTranslateProgress', categoryTranslateProgress)
                    : t('docs.categoryTranslateAll')
                "
                :title="
                  translatingCategories && categoryTranslateProgress
                    ? t('docs.categoryTranslateProgress', categoryTranslateProgress)
                    : t('docs.categoryTranslateAll')
                "
                :disabled="busy || translatingCategories || !categories.length"
                @click="translateAllCategories"
              >
                <UIcon
                  :name="translatingCategories ? 'i-kubai-loader-circle' : 'i-kubai-sparkles'"
                  :class="['size-3.5', translatingCategories && 'animate-spin']"
                  aria-hidden="true"
                />
              </UButton>
              <UButton
                color="neutral"
                variant="outline"
                size="xs"
                square
                icon="i-kubai-plus"
                :aria-label="t('docs.newCategory')"
                :title="t('docs.newCategory')"
                :disabled="busy"
                @click="editCategory()"
              />
            </div>
          </div>
          <div v-if="loading && !categories.length" class="space-y-1.5 p-2.5">
            <USkeleton v-for="i in 4" :key="`cat-sk-${i}`" class="h-9 w-full rounded-lg" />
          </div>
          <VueDraggable
            v-else
            v-model="categories"
            handle=".category-drag"
            :animation="150"
            :disabled="busy"
            class="space-y-1 p-2"
            @end="reorderCategories"
          >
            <div
              v-for="category in categories"
              :key="category.id"
              :class="[
                'flex min-w-0 items-center rounded-lg transition-colors',
                selected === category.id
                  ? 'bg-elevated font-medium text-highlighted'
                  : 'text-muted hover:bg-elevated/60 hover:text-highlighted'
              ]"
            >
              <span
                class="category-drag cursor-grab px-1.5 py-2 text-dimmed transition-colors hover:text-highlighted"
                :title="t('docs.ordering')"
              >
                <UIcon name="i-kubai-grip-vertical" class="size-4" aria-hidden="true" />
              </span>
              <button
                type="button"
                :aria-pressed="selected === category.id"
                class="min-w-0 flex-1 break-words py-2 pr-1 text-left text-sm"
                @click="selected = category.id"
              >
                {{ category.name }}
              </button>
              <UButton
                color="neutral"
                variant="ghost"
                size="xs"
                square
                icon="i-kubai-pencil"
                :aria-label="t('docs.edit') + ' ' + category.name"
                :disabled="busy"
                @click="editCategory(category)"
              />
              <UButton
                color="neutral"
                variant="ghost"
                size="xs"
                square
                icon="i-kubai-trash"
                :aria-label="t('docs.deleteCategory') + ' ' + category.name"
                :disabled="busy"
                @click="confirm = { kind: 'category', id: category.id, name: category.name, revision: 0 }"
              />
            </div>
          </VueDraggable>
          <div v-if="selectedCategory" class="flex justify-end gap-1 border-t border-default px-2.5 py-2">
            <UButton color="neutral" variant="ghost" size="xs" square icon="i-kubai-chevron-up" :disabled="busy || categoryIndex <= 0" :aria-label="t('docs.moveUp')" @click="moveCategory(-1)" />
            <UButton color="neutral" variant="ghost" size="xs" square icon="i-kubai-chevron-down" :disabled="busy || categoryIndex >= categories.length - 1" :aria-label="t('docs.moveDown')" @click="moveCategory(1)" />
          </div>
        </aside>

        <section class="min-w-0 overflow-hidden rounded-xl border border-default bg-default shadow-none">
          <div class="flex items-center justify-between gap-3 border-b border-default px-5 py-3.5">
            <h3 class="min-w-0 break-words text-sm font-semibold tracking-tight text-highlighted">
              {{ selectedCategory?.name || t('docs.articles') }}
            </h3>
            <UBadge color="neutral" variant="subtle" size="sm" class="tabular-nums">
              {{ currentArticles.length }}
            </UBadge>
          </div>
          <div v-if="loading" class="divide-y divide-default">
            <div v-for="i in 4" :key="`art-sk-${i}`" class="flex items-center gap-3 px-4 py-3.5">
              <USkeleton class="size-4 rounded" />
              <div class="min-w-0 flex-1 space-y-1.5">
                <USkeleton class="h-4 w-48" />
                <USkeleton class="h-3.5 w-32" />
              </div>
              <USkeleton class="h-5 w-16 rounded-md" />
            </div>
          </div>
          <p v-else-if="!currentArticles.length" class="py-12 text-center text-sm text-muted">
            {{ t(selectedCategory ? 'docs.noArticles' : 'docs.selectCategory') }}
          </p>
          <VueDraggable
            v-else
            v-model="currentArticles"
            handle=".article-drag"
            :animation="150"
            :disabled="busy"
            class="divide-y divide-default"
            @end="reorderArticles"
          >
            <div
              v-for="(article, index) in currentArticles"
              :key="article.id"
              class="flex flex-wrap items-center gap-x-3 gap-y-2 px-3.5 py-3.5 transition-colors hover:bg-elevated/40 sm:flex-nowrap sm:px-5"
            >
              <span
                class="article-drag cursor-grab text-dimmed transition-colors hover:text-highlighted"
                :title="t('docs.ordering')"
              >
                <UIcon name="i-kubai-grip-vertical" class="size-4" aria-hidden="true" />
              </span>
              <button type="button" class="min-w-0 flex-1 break-words text-left" :disabled="busy" @click="editArticle(article.id)">
                <span class="block text-sm font-medium text-highlighted hover:text-primary hover:underline">{{ article.title }}</span>
                <code class="mt-1 inline-block max-w-full truncate rounded border border-default bg-elevated px-1.5 py-0.5 font-mono text-[11px] text-muted">
                  /docs/{{ article.slug }}
                </code>
              </button>
              <div class="flex flex-wrap items-center gap-1.5">
                <UBadge
                  size="sm"
                  variant="subtle"
                  :color="article.status === 'published' ? 'success' : 'neutral'"
                >
                  {{ t('docs.' + article.status) }}
                </UBadge>
                <UBadge
                  v-if="article.published_revision && article.published_revision !== article.revision"
                  size="sm"
                  color="warning"
                  variant="subtle"
                >
                  {{ t('docs.unpublishedChanges') }}
                </UBadge>
                <UIcon
                  v-if="article.visibility === 'authenticated'"
                  name="i-lucide-lock-keyhole"
                  class="size-3.5 text-dimmed"
                  :aria-label="t('docs.authenticated')"
                />
              </div>
              <div class="ml-auto flex shrink-0 items-center gap-0.5">
                <UButton color="neutral" variant="ghost" size="xs" square icon="i-kubai-chevron-up" :disabled="busy || index === 0" :aria-label="t('docs.moveUp') + ' ' + article.title" @click="moveArticle(index, -1)" />
                <UButton color="neutral" variant="ghost" size="xs" square icon="i-kubai-chevron-down" :disabled="busy || index === currentArticles.length - 1" :aria-label="t('docs.moveDown') + ' ' + article.title" @click="moveArticle(index, 1)" />
                <UButton v-if="article.published_slug" color="neutral" variant="ghost" size="xs" square icon="i-kubai-eye-off" :disabled="busy" :aria-label="t('docs.takeOffline') + ' ' + article.title" :title="t('docs.takeOffline')" @click="setConfirm('offline', article)" />
                <UButton color="error" variant="ghost" size="xs" square icon="i-kubai-trash" :disabled="busy" :aria-label="t('docs.deleteArticle') + ' ' + article.title" :title="t('docs.deleteArticle')" @click="setConfirm('article', article)" />
              </div>
            </div>
          </VueDraggable>
        </section>
      </div>
    </div>

    <DocsEditor
      v-if="editorOpen"
      :key="editorKey"
      :article="editingArticle"
      :category="selected"
      :categories="categories"
      @close="editorOpen = false"
      @changed="load"
      @open-settings="translationSettingsOpen = true"
    />

    <BaseDialog :show="categoryOpen" :title="t(categoryForm.id ? 'docs.edit' : 'docs.newCategory')" width="normal" :close-on-escape="!busy && !translatingSingleCategory" @close="!busy && !translatingSingleCategory && (categoryOpen = false)">
      <form id="docs-category-form" class="space-y-4" @submit.prevent="saveCategory">
        <label class="block">
          <span class="input-label">{{ t('docs.categoryName') }}</span>
          <input v-model.trim="categoryForm.name" class="input w-full" maxlength="100" required />
        </label>

        <div class="space-y-2.5 rounded-xl border border-default bg-elevated/60 p-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <span class="text-xs font-semibold text-highlighted">{{ t('docs.categoryI18nTitle') }}</span>
              <p class="text-[11px] text-dimmed">{{ t('docs.categoryI18nHint') }}</p>
            </div>
            <UButton
              type="button"
              color="neutral"
              variant="outline"
              size="xs"
              data-testid="docs-category-auto-translate-btn"
              :disabled="busy || translatingSingleCategory || !categoryForm.name.trim()"
              @click="autoTranslateSingleCategory"
            >
              <UIcon
                :name="translatingSingleCategory ? 'i-kubai-loader-circle' : 'i-kubai-sparkles'"
                :class="['size-3.5', translatingSingleCategory && 'animate-spin']"
                aria-hidden="true"
              />
              {{ translatingSingleCategory ? t('docs.categoryTranslating') : t('docs.categoryAutoTranslate') }}
            </UButton>
          </div>

          <div class="grid max-h-60 grid-cols-1 gap-2 overflow-y-auto pr-0.5 sm:grid-cols-2">
            <label v-for="loc in availableLocales" :key="loc.code" class="block">
              <span class="mb-1 flex items-center justify-between text-[11px] font-medium text-muted">
                <span>{{ loc.name }}</span>
                <span class="font-mono text-[10px]">{{ loc.code }}</span>
              </span>
              <input
                v-model="categoryForm.name_i18n[loc.code]"
                type="text"
                maxlength="100"
                :data-testid="'docs-category-i18n-' + loc.code"
                :placeholder="categoryForm.name"
                class="input h-8 w-full text-xs"
              />
            </label>
          </div>
        </div>

        <p v-if="dialogError" role="alert" class="mt-3 text-sm text-error">{{ dialogError }}</p>
      </form>
      <template #footer>
        <UButton type="button" color="neutral" variant="outline" :disabled="busy || translatingSingleCategory" @click="categoryOpen = false">{{ t('common.cancel') }}</UButton>
        <UButton type="submit" form="docs-category-form" color="primary" variant="solid" :disabled="busy || translatingSingleCategory || !categoryForm.name">{{ t('common.save') }}</UButton>
      </template>
    </BaseDialog>

    <BaseDialog :show="!!confirm" :title="t(confirm?.kind === 'category' ? 'docs.deleteCategory' : confirm?.kind === 'offline' ? 'docs.takeOffline' : 'docs.deleteArticle')" width="narrow" :close-on-escape="!busy" @close="!busy && (confirm = null)">
      <p v-if="confirm" class="text-sm text-default">{{ t(confirm.kind === 'category' ? 'docs.confirmCategory' : confirm.kind === 'offline' ? 'docs.confirmOffline' : 'docs.confirmArticle', { name: confirm.name }) }}</p>
      <p v-if="dialogError" role="alert" class="mt-3 text-sm text-error">{{ dialogError }}</p>
      <template #footer>
        <UButton type="button" color="neutral" variant="outline" :disabled="busy" @click="confirm = null">{{ t('common.cancel') }}</UButton>
        <UButton type="button" color="error" variant="solid" :disabled="busy" @click="applyConfirm">{{ t('common.confirm') }}</UButton>
      </template>
    </BaseDialog>

    <GroupTranslationSettingsDialog
      :show="translationSettingsOpen"
      :z-index="70"
      @close="translationSettingsOpen = false"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { VueDraggable } from 'vue-draggable-plus'
import { docsAPI, type DocAdminSummary, type DocArticle, type DocCategory } from '@/api/docs'
import { availableLocales } from '@/i18n/localeConfig'
import PageHeader from '@/components/common/PageHeader.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import DocsEditor from '@/components/docs/DocsEditor.vue'
import GroupTranslationSettingsDialog from '@/components/admin/group/GroupTranslationSettingsDialog.vue'
import { useAppStore } from '@/stores/app'

const { t } = useI18n()
const app = useAppStore()
const categories = ref<DocCategory[]>([])
const articles = ref<DocAdminSummary[]>([])
const currentArticles = ref<DocAdminSummary[]>([])
const selected = ref(0)
const categoryIndex = computed(() => categories.value.findIndex(category => category.id === selected.value))
const selectedCategory = computed(() => categories.value[categoryIndex.value])
const loading = ref(true)
const busy = ref(false)
const translatingCategories = ref(false)
const categoryTranslateProgress = ref<{ current: number; total: number } | null>(null)
const translatingSingleCategory = ref(false)
let categoryTranslateAbortController: AbortController | null = null
const translationSettingsOpen = ref(false)
const error = ref('')
const dialogError = ref('')
const editorOpen = ref(false)
const editingArticle = ref<DocArticle>()
const editorKey = ref(0)
const categoryOpen = ref(false)
const categoryForm = ref<{ id: number; name: string; name_i18n: Record<string, string> }>({
  id: 0,
  name: '',
  name_i18n: {},
})
const confirm = ref<{ kind: 'category' | 'article' | 'offline'; id: number; name: string; revision: number } | null>(null)
let loadSequence = 0

watch([articles, selected], () => {
  currentArticles.value = articles.value.filter(article => article.category_id === selected.value)
}, { immediate: true })

function failure(err: unknown) {
  const reason = (err as { reason?: string }).reason
  return t(reason === 'DOC_CONFLICT' ? 'docs.conflict' : reason === 'DOC_INVALID' ? 'docs.invalid'
    : reason === 'DOC_CATEGORY_NOT_EMPTY' ? 'docs.categoryNotEmpty' : 'docs.changeFailed')
}

async function load() {
  const sequence = ++loadSequence
  error.value = ''
  try {
    const nav = await docsAPI.adminNavigation()
    if (sequence !== loadSequence) return
    categories.value = nav.categories
    articles.value = nav.articles
    if (!nav.categories.some(category => category.id === selected.value)) selected.value = nav.categories[0]?.id ?? 0
  } catch {
    if (sequence === loadSequence) error.value = t('docs.loadFailed')
  } finally {
    if (sequence === loadSequence) loading.value = false
  }
}

function newArticle() {
  editingArticle.value = undefined
  editorKey.value++
  editorOpen.value = true
}

async function editArticle(id: number) {
  busy.value = true
  error.value = ''
  try {
    editingArticle.value = await docsAPI.adminArticle(id)
    editorKey.value++
    editorOpen.value = true
  } catch (err) {
    error.value = failure(err)
  } finally {
    busy.value = false
  }
}

function createCategoryI18nMap(source?: Record<string, string>): Record<string, string> {
  const result: Record<string, string> = {}
  for (const loc of availableLocales) {
    result[loc.code] = source?.[loc.code] ?? ''
  }
  return result
}

function editCategory(category?: DocCategory) {
  dialogError.value = ''
  categoryForm.value = category
    ? { id: category.id, name: category.name, name_i18n: createCategoryI18nMap(category.name_i18n) }
    : { id: 0, name: '', name_i18n: createCategoryI18nMap() }
  categoryOpen.value = true
}

async function autoTranslateSingleCategory() {
  const name = categoryForm.value.name.trim()
  if (!name || translatingSingleCategory.value) return
  translatingSingleCategory.value = true
  dialogError.value = ''
  try {
    const res = await docsAPI.translateCategories({ name })
    const translated = res.name_i18n ?? {}
    const hasMissing = availableLocales.some(loc => !(categoryForm.value.name_i18n[loc.code] ?? '').trim())
    const next = { ...categoryForm.value.name_i18n }
    for (const loc of availableLocales) {
      const value = translated[loc.code]?.trim()
      if (!value) continue
      if (!hasMissing || !(next[loc.code] ?? '').trim()) {
        next[loc.code] = value
      }
    }
    categoryForm.value.name_i18n = next
    app.showSuccess(t('docs.categoryTranslateSuccess'))
  } catch (err: any) {
    dialogError.value = err?.message || t('docs.categoryTranslateFailed')
  } finally {
    translatingSingleCategory.value = false
  }
}

function isCategoryFullyTranslated(category: DocCategory): boolean {
  const map = category.name_i18n
  if (!map) return false
  const byLower = new Map<string, string>()
  for (const [key, value] of Object.entries(map)) {
    byLower.set(key.trim().toLowerCase(), value)
  }
  return availableLocales.every((loc) => Boolean((map[loc.code] ?? byLower.get(loc.code.toLowerCase()) ?? '').trim()))
}

async function translateAllCategories() {
  if (busy.value || translatingCategories.value || !categories.value.length) return
  categoryTranslateAbortController?.abort()
  const controller = new AbortController()
  categoryTranslateAbortController = controller

  translatingCategories.value = true
  error.value = ''

  const snapshot = [...categories.value]
  const total = snapshot.length
  let translated = 0
  let skipped = 0
  let failed = 0
  let lastError = ''

  categoryTranslateProgress.value = { current: 0, total }

  try {
    for (let i = 0; i < snapshot.length; i++) {
      if (controller.signal.aborted) return
      const cat = snapshot[i]
      categoryTranslateProgress.value = { current: i + 1, total }

      if (isCategoryFullyTranslated(cat)) {
        skipped++
        continue
      }

      try {
        const res = await docsAPI.translateCategories(
          { category_id: cat.id, overwrite: false },
          controller.signal,
        )
        if (controller.signal.aborted) return
        translated += res.translated ?? 0
        skipped += res.skipped ?? 0
        failed += res.failed ?? 0
        const updated = res.categories?.find((item) => item.id === cat.id)
        if (updated) {
          const idx = categories.value.findIndex((item) => item.id === cat.id)
          if (idx >= 0) {
            categories.value[idx] = updated
          }
        }
      } catch (err: any) {
        if (controller.signal.aborted || err?.code === 'ERR_CANCELED') return
        failed++
        lastError = err?.message || t('docs.categoryTranslateFailed')
      }
    }

    if (controller.signal.aborted) return

    if (failed > 0) {
      if (translated === 0 && skipped === 0 && lastError) {
        error.value = lastError
      }
      app.showError(
        t('docs.categoryTranslateAllWithErrors', {
          translated,
          skipped,
          failed,
        }),
      )
    } else {
      app.showSuccess(
        t('docs.categoryTranslateAllSuccess', {
          translated,
          skipped,
        }),
      )
    }
  } finally {
    if (categoryTranslateAbortController === controller) {
      categoryTranslateAbortController = null
    }
    translatingCategories.value = false
    categoryTranslateProgress.value = null
  }
}

async function saveCategory() {
  if (busy.value) return
  busy.value = true
  dialogError.value = ''
  try {
    const cleanedI18n: Record<string, string> = {}
    for (const [code, raw] of Object.entries(categoryForm.value.name_i18n)) {
      const trimmed = raw.trim()
      if (trimmed) cleanedI18n[code] = trimmed
    }
    const result = await docsAPI.saveCategory(
      categoryForm.value.name,
      categoryForm.value.id || undefined,
      cleanedI18n,
    )
    categoryOpen.value = false
    selected.value = result.id
    await load()
  } catch (err) {
    dialogError.value = failure(err)
  } finally {
    busy.value = false
  }
}

function setConfirm(kind: 'article' | 'offline', article: DocAdminSummary) {
  dialogError.value = ''
  confirm.value = { kind, id: article.id, revision: article.revision, name: article.title }
}
watch(confirm, () => { dialogError.value = '' })

async function applyConfirm() {
  const action = confirm.value
  if (!action || busy.value) return
  busy.value = true
  dialogError.value = ''
  try {
    if (action.kind === 'category') await docsAPI.deleteCategory(action.id)
    else if (action.kind === 'article') await docsAPI.deleteArticle(action.id, action.revision)
    else {
      await docsAPI.publish(action.id, action.revision, false)
      app.showSuccess(t('docs.offlineSuccess'))
    }
    confirm.value = null
    await load()
  } catch (err) {
    dialogError.value = failure(err)
  } finally {
    busy.value = false
  }
}

async function persistOrder(write: () => Promise<unknown>) {
  if (busy.value) return
  busy.value = true
  try {
    await write()
    await load()
  } catch (err) {
    await load()
    error.value = failure(err)
  } finally {
    busy.value = false
  }
}
function reorderCategories() {
  return persistOrder(() => docsAPI.sortCategories(categories.value.map(item => item.id)))
}
function reorderArticles() {
  return persistOrder(() => docsAPI.sortArticles(selected.value, currentArticles.value.map(item => item.id)))
}
function move<T>(items: T[], from: number, delta: number) {
  const to = from + delta
  if (from < 0 || to < 0 || to >= items.length) return false
  const item = items[from]
  items.splice(from, 1)
  items.splice(to, 0, item)
  return true
}
function moveCategory(delta: number) {
  if (move(categories.value, categoryIndex.value, delta)) void reorderCategories()
}
function moveArticle(index: number, delta: number) {
  if (move(currentArticles.value, index, delta)) void reorderArticles()
}
onMounted(load)
onBeforeUnmount(() => {
  categoryTranslateAbortController?.abort()
})
</script>
