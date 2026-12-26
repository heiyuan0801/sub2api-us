<template>
  <div class="blog-editorial flex min-h-screen flex-col">
    <PublicSiteHeader />

    <main class="flex-1 pb-16 md:pb-24">
      <!-- Editorial Masthead -->
      <header class="blog-editorial-container pt-8 md:pt-12">
        <div class="flex flex-wrap items-center gap-x-6 gap-y-2 pb-3 font-mono text-[11.5px] uppercase tracking-[0.08em] text-[var(--blog-muted)]">
          <span class="font-medium text-[var(--blog-fg)]">{{ siteName }}</span>
          <span>{{ t('blog.editorial.mastheadLabel') }}</span>
          <span
            v-if="!loading && !problem && currentPage === 1 && leadPostDate"
            class="ml-auto tabular-nums"
          >
            {{ t('blog.editorial.latestLabel') }}
            <time :datetime="leadPost!.published_at">{{ leadPostDate }}</time>
          </span>
          <span
            v-else-if="!loading && !problem && total > 0 && currentPage > 1"
            class="ml-auto tabular-nums"
          >
            {{ t('blog.pageOf', { page: currentPage, total: totalPages }) }}
          </span>
        </div>

        <div class="border-y-[3px] border-double border-[var(--blog-fg)] py-5 sm:py-6 md:py-8">
          <h1 class="blog-masthead-headline" :class="{ 'is-cjk': cjk }">
            {{ t('blog.editorial.mastheadHeadline') }}
          </h1>
        </div>

        <div class="flex flex-wrap items-center gap-x-6 gap-y-2.5 border-b border-[var(--blog-line)] py-3 text-[14px] text-[var(--blog-muted)]">
          <span>{{ t('blog.description') }}</span>
          <a
            href="/blog/rss.xml"
            data-testid="blog-rss-link"
            class="ml-auto inline-flex items-center gap-2 font-mono text-[12.5px] text-[var(--blog-fg)] underline decoration-[var(--blog-line-strong)] underline-offset-4 transition-colors hover:decoration-[var(--blog-fg)]"
          >
            <UIcon name="i-lucide-rss" class="size-3.5 shrink-0" aria-hidden="true" />
            <span>{{ t('blog.editorial.subscribeRss') }}</span>
          </a>
        </div>
      </header>

      <!-- Loading state -->
      <section
        v-if="loading"
        data-testid="blog-list-loading"
        aria-busy="true"
        class="blog-editorial-container mt-10 md:mt-14"
      >
        <div v-if="currentPage === 1" class="grid gap-8 lg:grid-cols-12 lg:gap-12">
          <div class="blog-skeleton-block aspect-[4/3] rounded-[22px] sm:aspect-[16/10] lg:col-span-8 md:rounded-[28px]" />
          <div class="flex flex-col justify-between gap-4 lg:col-span-4 lg:py-2">
            <div class="space-y-4">
              <div class="blog-skeleton-block h-3.5 w-24 rounded" />
              <div class="blog-skeleton-block h-10 w-11/12 rounded" />
              <div class="blog-skeleton-block h-10 w-3/4 rounded" />
              <div class="blog-skeleton-block h-4 w-full rounded" />
              <div class="blog-skeleton-block h-4 w-5/6 rounded" />
            </div>
            <div class="space-y-3 border-t border-[var(--blog-line)] pt-4">
              <div class="blog-skeleton-block h-3.5 w-32 rounded" />
              <div class="blog-skeleton-block h-4 w-28 rounded" />
            </div>
          </div>
        </div>

        <div
          class="grid gap-x-8 gap-y-12 md:grid-cols-2 lg:grid-cols-3 lg:gap-x-10"
          :class="currentPage === 1 ? 'mt-16 md:mt-24' : ''"
        >
          <div v-for="item in 3" :key="`blog-skeleton-${item}`" class="space-y-3">
            <div class="blog-skeleton-block aspect-[4/3] rounded-[18px]" />
            <div class="blog-skeleton-block mt-4 h-3 w-24 rounded" />
            <div class="blog-skeleton-block h-6 w-11/12 rounded" />
            <div class="blog-skeleton-block h-4 w-full rounded" />
            <div class="blog-skeleton-block h-4 w-2/3 rounded" />
          </div>
        </div>
      </section>

      <!-- Error / restricted state -->
      <section
        v-else-if="problem"
        data-testid="blog-list-error"
        class="blog-editorial-container mt-10 md:mt-14"
      >
        <div
          class="rounded-[22px] border border-[var(--blog-line)] bg-[var(--blog-surface-2)] px-6 py-16 text-center"
          role="alert"
        >
          <div class="mx-auto flex size-12 items-center justify-center rounded-full border border-[var(--blog-line)] bg-[var(--blog-bg)] text-[var(--blog-fg)]">
            <UIcon v-if="problem === 'unavailable'" name="i-kubai-shield-alert" class="size-5" aria-hidden="true" />
            <UIcon v-else name="i-kubai-circle-alert" class="size-5" aria-hidden="true" />
          </div>
          <p class="mt-4 font-mono text-[11.5px] uppercase tracking-[0.08em] text-[var(--blog-muted)]">
            {{ problem === 'unavailable' ? '403' : `${siteName} · ${t('blog.title')}` }}
          </p>
          <h2 class="mt-2 text-[24px] font-semibold tracking-[-0.03em] text-[var(--blog-fg)] sm:text-[28px]">
            {{ t(problem === 'unavailable' ? 'blog.unavailableTitle' : 'blog.loadFailedTitle') }}
          </h2>
          <p class="mx-auto mt-3 max-w-md text-[15px] leading-relaxed text-[var(--blog-muted)]">
            {{ t(problem === 'unavailable' ? 'blog.unavailableDescription' : 'blog.loadFailedDescription') }}
          </p>
          <div class="mt-7 flex flex-wrap items-center justify-center gap-2.5">
            <button
              v-if="problem === 'loadFailed'"
              type="button"
              data-testid="blog-list-retry"
              class="blog-btn blog-btn-primary"
              @click="reload"
            >
              {{ t('blog.retry') }}
            </button>
            <RouterLink :to="localizedPublicPath('/home', locale)" class="blog-btn blog-btn-ghost">
              {{ t('publicSite.market.home') }}
            </RouterLink>
          </div>
        </div>
      </section>

      <!-- Honest empty state (no fake published posts) -->
      <section
        v-else-if="posts.length === 0"
        data-testid="blog-list-empty"
        class="blog-editorial-container mt-10 md:mt-14"
      >
        <div class="rounded-[22px] border border-[var(--blog-line)] bg-[var(--blog-surface-2)] px-6 py-16 text-center">
          <p class="font-mono text-[11.5px] uppercase tracking-[0.08em] text-[var(--blog-muted)]">
            {{ siteName }} · {{ t('blog.title') }}
          </p>
          <h2 class="mt-3 text-[24px] font-semibold tracking-[-0.03em] text-[var(--blog-fg)] sm:text-[28px]">
            {{ t(total > 0 && currentPage > 1 ? 'blog.emptyPageTitle' : 'blog.emptyTitle') }}
          </h2>
          <p
            v-if="total === 0"
            class="mx-auto mt-3 max-w-md text-[15px] leading-relaxed text-[var(--blog-muted)]"
          >
            {{ t('blog.emptyDescription') }}
          </p>
          <div class="mt-7 flex flex-wrap items-center justify-center gap-3">
            <button
              v-if="total > 0 && currentPage > 1"
              type="button"
              class="blog-btn blog-btn-primary"
              @click="goToPage(1)"
            >
              {{ t('blog.backToFirstPage') }}
            </button>
            <RouterLink
              v-else
              :to="localizedPublicPath('/docs', locale)"
              class="blog-btn blog-btn-primary"
            >
              {{ t('blog.editorial.backPagesDocsAction') }}
            </RouterLink>
            <a href="/blog/rss.xml" class="blog-btn blog-btn-ghost">
              <UIcon name="i-lucide-rss" class="size-3.5" aria-hidden="true" />
              <span>{{ t('blog.editorial.rssFeed') }}</span>
            </a>
          </div>
        </div>
      </section>

      <!-- Published posts -->
      <template v-else>
        <!-- Page 1 lead / cover story (image left, title right) -->
        <section
          v-if="leadPost"
          data-testid="blog-cover-story"
          class="blog-editorial-container mt-10 md:mt-14"
          :aria-label="t('blog.editorial.coverStory')"
        >
          <RouterLink
            :to="articlePath(leadPost.slug)"
            :aria-label="leadPost.title"
            class="blog-lead-link group grid gap-8 rounded-[28px] focus-visible:outline-none lg:grid-cols-12 lg:gap-12"
            @pointerenter="prefetchPath(articlePath(leadPost.slug))"
            @focus="prefetchPath(articlePath(leadPost.slug))"
          >
            <BlogCoverImage
              :cover="leadPost.cover_image"
              :alt="leadPost.title"
              variant="lead"
              priority
              class="lg:col-span-8"
            />

            <div class="flex min-w-0 flex-col lg:col-span-4 lg:py-2">
              <div class="font-mono text-[11.5px] uppercase tracking-[0.08em] text-[var(--blog-fg)]">
                {{ t('blog.editorial.coverStory') }}
              </div>

              <h2 class="mt-4 text-balance text-[32px] font-semibold leading-[1.03] tracking-[-0.04em] text-[var(--blog-fg)] group-hover:underline group-hover:decoration-[var(--blog-line-strong)] group-hover:underline-offset-4 sm:text-[42px] md:mt-5 md:text-[50px]">
                {{ leadPost.title }}
              </h2>

              <p
                v-if="leadPost.description"
                class="mt-4 text-[17px] leading-[1.58] text-[var(--blog-body)] md:mt-5 md:text-[18px]"
              >
                {{ leadPost.description }}
              </p>

              <div
                v-if="leadPostDate"
                class="mt-8 border-t border-[var(--blog-line)] pt-4 font-mono text-[12px] uppercase tracking-[0.06em] text-[var(--blog-muted)] lg:mt-auto"
              >
                <time :datetime="leadPost.published_at">{{ leadPostDate }}</time>
              </div>

              <span class="mt-5 inline-flex items-center gap-2 text-[15px] font-medium text-[var(--blog-fg)]">
                <span>{{ t('blog.editorial.readStory') }}</span>
                <UIcon name="i-kubai-arrow-right" class="size-4 transition-transform duration-200 group-hover:translate-x-1" aria-hidden="true" />
              </span>
            </div>
          </RouterLink>
        </section>

        <!-- Remaining stories (page 1) or full page grid (page 2+, no duplicate lead) -->
        <section
          v-if="gridPosts.length > 0"
          data-testid="blog-post-grid"
          class="blog-editorial-container"
          :class="leadPost ? 'mt-20 md:mt-28' : 'mt-10 md:mt-14'"
          :aria-label="leadPost ? t('blog.editorial.moreStories') : t('blog.title')"
        >
          <div class="flex items-center gap-4 font-mono text-[11.5px] uppercase tracking-[0.08em] text-[var(--blog-fg)]">
            <span>{{ leadPost ? t('blog.editorial.moreStories') : t('blog.pageOf', { page: currentPage, total: totalPages }) }}</span>
            <span class="h-px flex-1 bg-[var(--blog-line)]" aria-hidden="true" />
            <span v-if="total > 0" class="tabular-nums text-[var(--blog-muted)]">
              {{ t('blog.totalPosts', total) }}
            </span>
          </div>

          <div class="mt-8 grid gap-x-8 gap-y-12 md:grid-cols-2 lg:grid-cols-3 lg:gap-x-10 lg:gap-y-14">
            <BlogPostCard
              v-for="post in gridPosts"
              :key="post.id"
              :post="post"
              :to="articlePath(post.slug)"
              :heading-tag="leadPost ? 'h3' : 'h2'"
            />
          </div>
        </section>

        <!-- Pagination -->
        <nav
          v-if="totalPages > 1"
          data-testid="blog-pagination"
          :aria-label="t('blog.title')"
          class="blog-editorial-container mt-14 md:mt-16"
        >
          <div class="border-y border-[var(--blog-line)] py-4">
            <div class="flex items-center justify-between gap-2 sm:hidden">
              <button
                type="button"
                class="blog-btn blog-btn-ghost !min-h-[34px] !px-3 !text-[13px]"
                :disabled="currentPage <= 1"
                @click="goToPage(currentPage - 1)"
              >
                {{ t('blog.prevPage') }}
              </button>
              <span class="font-mono text-[12px] tabular-nums text-[var(--blog-muted)]">
                {{ t('blog.pageOf', { page: currentPage, total: totalPages }) }}
              </span>
              <button
                type="button"
                class="blog-btn blog-btn-ghost !min-h-[34px] !px-3 !text-[13px]"
                :disabled="currentPage >= totalPages"
                @click="goToPage(currentPage + 1)"
              >
                {{ t('blog.nextPage') }}
              </button>
            </div>

            <div class="hidden items-center justify-between gap-4 sm:flex">
              <span class="font-mono text-[12px] uppercase tracking-[0.06em] tabular-nums text-[var(--blog-muted)]">
                {{ t('blog.pageOf', { page: currentPage, total: totalPages }) }} · {{ t('blog.totalPosts', total) }}
              </span>
              <UPagination
                :page="currentPage"
                :total="total"
                :items-per-page="pageSize"
                :sibling-count="1"
                show-edges
                @update:page="goToPage"
              />
            </div>
          </div>
        </nav>
      </template>

      <!-- Editorial Back Pages (valid internal routes + RSS) -->
      <section
        v-if="!problem"
        class="blog-editorial-container mt-20 md:mt-28"
        :aria-label="siteName"
      >
        <div class="grid border-t-[3px] border-double border-[var(--blog-fg)] md:grid-cols-3 md:divide-x md:divide-[var(--blog-line)]">
          <div class="py-8 md:pr-8">
            <div class="font-mono text-[11.5px] uppercase tracking-[0.08em] text-[var(--blog-fg)]">
              {{ t('blog.editorial.backPagesDocsLabel') }}
            </div>
            <p class="mt-5 text-[20px] font-semibold leading-[1.25] tracking-[-0.025em] text-[var(--blog-fg)] sm:text-[22px]">
              {{ t('blog.editorial.backPagesDocsTitle', { siteName }) }}
            </p>
            <RouterLink :to="localizedPublicPath('/docs', locale)" class="blog-link-arrow mt-5">
              <UIcon name="i-lucide-book-open" class="size-3.5 shrink-0" aria-hidden="true" />
              <span>{{ t('blog.editorial.backPagesDocsAction') }}</span>
              <UIcon name="i-kubai-arrow-right" class="blog-arrow-icon size-3.5 shrink-0" aria-hidden="true" />
            </RouterLink>
          </div>

          <div class="border-t border-[var(--blog-line)] py-8 md:border-t-0 md:px-8">
            <div class="font-mono text-[11.5px] uppercase tracking-[0.08em] text-[var(--blog-fg)]">
              {{ t('blog.editorial.backPagesSupportLabel') }}
            </div>
            <p class="mt-5 text-[20px] font-semibold leading-[1.25] tracking-[-0.025em] text-[var(--blog-fg)] sm:text-[22px]">
              {{ t('blog.editorial.backPagesSupportTitle', { siteName }) }}
            </p>
            <RouterLink :to="localizedPublicPath('/support', locale)" class="blog-link-arrow mt-5">
              <UIcon name="i-kubai-lifebuoy" class="size-3.5 shrink-0" aria-hidden="true" />
              <span>{{ t('blog.editorial.backPagesSupportAction') }}</span>
              <UIcon name="i-kubai-arrow-right" class="blog-arrow-icon size-3.5 shrink-0" aria-hidden="true" />
            </RouterLink>
          </div>

          <div class="border-t border-[var(--blog-line)] py-8 md:border-t-0 md:pl-8">
            <div class="font-mono text-[11.5px] uppercase tracking-[0.08em] text-[var(--blog-fg)]">
              {{ t('blog.editorial.backPagesSubscribeLabel') }}
            </div>
            <p class="mt-5 text-[15px] leading-relaxed text-[var(--blog-muted)]">
              {{ t('blog.editorial.backPagesSubscribeBody') }}
            </p>
            <a href="/blog/rss.xml" class="blog-btn blog-btn-primary mt-5">
              <UIcon name="i-lucide-rss" class="size-3.5 shrink-0" aria-hidden="true" />
              <span>{{ t('blog.editorial.rssFeed') }}</span>
            </a>
            <div class="mt-7 border-t border-[var(--blog-line)] pt-4 text-[14px] text-[var(--blog-muted)]">
              {{ t('blog.editorial.backPagesQuickstartPrompt', { siteName }) }}
              <RouterLink
                :to="localizedPublicPath('/quickstart', locale)"
                class="ml-1 text-[var(--blog-fg)] underline decoration-[var(--blog-line-strong)] underline-offset-4 transition-colors hover:decoration-[var(--blog-fg)]"
              >
                {{ t('blog.editorial.backPagesQuickstartAction') }}
              </RouterLink>
            </div>
          </div>
        </div>
      </section>
    </main>

    <PublicSiteFooter />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import PublicSiteHeader from '@/components/public/PublicSiteHeader.vue'
import PublicSiteFooter from '@/components/public/PublicSiteFooter.vue'
import BlogCoverImage from '@/components/blog/BlogCoverImage.vue'
import BlogPostCard from '@/components/blog/BlogPostCard.vue'
import { formatBlogDate, isCjkLocale } from '@/components/blog/blogHelpers'
import '@/components/blog/blogEditorial.css'
import { blogAPI, BLOG_PUBLIC_PAGE_SIZE, type BlogSummary } from '@/api/blog'
import { localizedPublicPath } from '@/i18n/localeConfig'
import { useAppStore } from '@/stores/app'
import { useOptionalPublicCacheStore } from '@/stores/publicCache'
import { prefetchPath } from '@/composables/useRoutePrefetch'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const appStore = useAppStore()
const publicCache = useOptionalPublicCacheStore()

const currentPage = computed(() => {
  const raw = Array.isArray(route.query.page) ? route.query.page[0] : route.query.page
  const parsed = Number.parseInt(String(raw ?? ''), 10)
  return Number.isFinite(parsed) && parsed > 0 ? parsed : 1
})

const initialCached = publicCache?.peekBlogPosts(currentPage.value, BLOG_PUBLIC_PAGE_SIZE, locale.value) ?? null
const posts = ref<BlogSummary[]>(initialCached?.items ?? [])
const total = ref(initialCached?.total ?? 0)
const pageSize = ref(initialCached?.page_size || BLOG_PUBLIC_PAGE_SIZE)
const loading = ref(!initialCached)
const problem = ref<'' | 'unavailable' | 'loadFailed'>('')
const refreshTick = ref(0)

const siteName = computed(() => appStore.cachedPublicSettings?.site_name || appStore.siteName || 'Sub2API')
const cjk = computed(() => isCjkLocale(locale.value))

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / Math.max(1, pageSize.value))))

const leadPost = computed<BlogSummary | null>(() =>
  currentPage.value === 1 ? (posts.value[0] ?? null) : null,
)

const leadPostDate = computed(() =>
  leadPost.value ? formatBlogDate(leadPost.value.published_at, locale.value, 'short') : '',
)

const gridPosts = computed<BlogSummary[]>(() =>
  currentPage.value === 1 ? posts.value.slice(1) : posts.value,
)

function articlePath(slug: string) {
  return localizedPublicPath(`/blog/${encodeURIComponent(slug)}`, locale.value)
}

function goToPage(nextPage: number) {
  const safePage = Math.max(1, Math.floor(nextPage))
  if (safePage === currentPage.value) return
  const nextQuery = { ...route.query }
  if (safePage <= 1) {
    delete nextQuery.page
  } else {
    nextQuery.page = String(safePage)
  }
  void router.push({ name: 'BlogIndex', query: nextQuery })
}

function reload() {
  refreshTick.value++
}

watch(
  [currentPage, refreshTick, locale],
  async ([page, tick, language], previous, cleanup) => {
    const controller = new AbortController()
    cleanup(() => controller.abort())
    const force = previous !== undefined && tick !== previous[1]
    const cached = !force
      ? (publicCache?.peekBlogPosts(page, BLOG_PUBLIC_PAGE_SIZE, language) ?? null)
      : null

    if (cached) {
      posts.value = cached.items
      total.value = cached.total
      pageSize.value = cached.page_size || BLOG_PUBLIC_PAGE_SIZE
      problem.value = ''
      loading.value = false
    } else {
      loading.value = true
      problem.value = ''
    }

    try {
      const response = publicCache
        ? await publicCache.getBlogPosts(page, BLOG_PUBLIC_PAGE_SIZE, language, {
            signal: controller.signal,
            force,
            onUpdate: (fresh) => {
              if (controller.signal.aborted) return
              posts.value = fresh.items
              total.value = fresh.total
              pageSize.value = fresh.page_size || BLOG_PUBLIC_PAGE_SIZE
              problem.value = ''
            },
          })
        : await blogAPI.publicPosts(page, BLOG_PUBLIC_PAGE_SIZE, controller.signal, language)
      if (controller.signal.aborted) return
      posts.value = response.items
      total.value = response.total
      pageSize.value = response.page_size || BLOG_PUBLIC_PAGE_SIZE
    } catch (error) {
      if (controller.signal.aborted) return
      const status = (error as { status?: number })?.status
      posts.value = []
      total.value = 0
      problem.value = status === 403 ? 'unavailable' : 'loadFailed'
    } finally {
      if (!controller.signal.aborted) loading.value = false
    }
  },
  { immediate: true },
)

onMounted(() => {
  if (!appStore.publicSettingsLoaded) {
    void appStore.fetchPublicSettings()
  }
})
</script>

<style scoped>
.blog-editorial,
:global(.dark) .blog-editorial {
  --blog-bg: var(--app-page-bg);
  --blog-fg: var(--ui-text-highlighted);
  --blog-body: var(--ui-text);
  --blog-muted: var(--ui-text-muted);
  --blog-subtle: var(--ui-text-dimmed);
  --blog-line: var(--ui-border);
  --blog-line-strong: var(--ui-border-accented);
  --blog-surface: var(--ui-bg);
  --blog-surface-2: var(--ui-bg-muted);
  --blog-inverse: var(--ui-bg-inverted);
  --blog-inverse-fg: var(--ui-text-inverted);
  --blog-focus: var(--ui-primary);
}

.blog-lead-link:focus-visible :deep(.blog-cover-frame) {
  outline: 2px solid var(--blog-focus);
  outline-offset: 3px;
}
</style>
