<template>
  <div class="blog-editorial flex min-h-screen flex-col">
    <PublicSiteHeader :locale-paths="languagePaths" />

    <main class="flex-1 pb-16 md:pb-24">
      <!-- Loading state -->
      <section
        v-if="loading"
        data-testid="blog-article-loading"
        aria-busy="true"
        class="pt-8 md:pt-12"
      >
        <div class="blog-editorial-container">
          <div class="flex items-center justify-between border-b border-[var(--blog-line)] pb-3">
            <div class="blog-skeleton-block h-3.5 w-32 rounded" />
            <div class="blog-skeleton-block h-3.5 w-20 rounded" />
          </div>
          <div class="mt-10 max-w-3xl space-y-4 md:mt-14">
            <div class="blog-skeleton-block h-12 w-11/12 rounded sm:h-16" />
            <div class="blog-skeleton-block h-12 w-2/3 rounded sm:h-16" />
          </div>
          <div class="mt-10 grid gap-6 border-t border-[var(--blog-line)] pt-6 md:grid-cols-12">
            <div class="space-y-3 md:col-span-8">
              <div class="blog-skeleton-block h-5 w-full rounded" />
              <div class="blog-skeleton-block h-5 w-4/5 rounded" />
            </div>
            <div class="space-y-3 md:col-span-4 md:border-l md:border-[var(--blog-line)] md:pl-6">
              <div class="blog-skeleton-block h-4 w-28 rounded" />
              <div class="blog-skeleton-block h-4 w-20 rounded" />
            </div>
          </div>
        </div>

        <div class="mx-auto mt-10 w-full max-w-[1440px] px-2 md:mt-14 md:px-3">
          <div class="blog-skeleton-block h-[260px] w-full rounded-[22px] sm:h-[400px] md:h-[560px] md:rounded-[28px]" />
        </div>

        <div class="mx-auto mt-12 max-w-[740px] space-y-4 px-5 md:mt-16 md:px-10">
          <div class="blog-skeleton-block h-5 w-full rounded" />
          <div class="blog-skeleton-block h-5 w-11/12 rounded" />
          <div class="blog-skeleton-block h-5 w-5/6 rounded" />
          <div class="blog-skeleton-block mt-6 h-5 w-full rounded" />
          <div class="blog-skeleton-block h-5 w-10/12 rounded" />
        </div>
      </section>

      <!-- Error / 404 / 403 state -->
      <section
        v-else-if="problem || !article"
        data-testid="blog-article-error"
        class="blog-editorial-container pt-8 md:pt-12"
      >
        <div class="mb-8 border-b border-[var(--blog-fg)] pb-3 font-mono text-[11.5px] uppercase tracking-[0.08em]">
          <RouterLink
            :to="blogListPath"
            data-testid="blog-back-link"
            class="inline-flex items-center gap-1.5 text-[var(--blog-fg)] hover:underline hover:underline-offset-4"
            @pointerenter="prefetchPath(blogListPath)"
            @focus="prefetchPath(blogListPath)"
          >
            <UIcon name="i-kubai-arrow-left" class="size-3.5" aria-hidden="true" />
            <span>{{ t('blog.backToList') }}</span>
          </RouterLink>
        </div>

        <div
          class="mx-auto max-w-[740px] rounded-[22px] border border-[var(--blog-line)] bg-[var(--blog-surface-2)] px-6 py-16 text-center"
          role="alert"
        >
          <div class="mx-auto flex size-12 items-center justify-center rounded-full border border-[var(--blog-line)] bg-[var(--blog-bg)] text-[var(--blog-fg)]">
            <UIcon v-if="resultStatus === '404'" name="i-kubai-search-x" class="size-5" aria-hidden="true" />
            <UIcon v-else-if="resultStatus === '403'" name="i-kubai-shield-alert" class="size-5" aria-hidden="true" />
            <UIcon v-else name="i-kubai-circle-alert" class="size-5" aria-hidden="true" />
          </div>
          <p class="mt-4 font-mono text-[11.5px] uppercase tracking-[0.08em] text-[var(--blog-muted)]">
            {{ resultStatus === '404' ? '404' : resultStatus === '403' ? '403' : `${siteName} · ${t('blog.title')}` }}
          </p>
          <h1 class="mt-2 text-[24px] font-semibold tracking-[-0.03em] text-[var(--blog-fg)] sm:text-[28px]">
            {{ t(problemTitleKey) }}
          </h1>
          <p class="mx-auto mt-3 max-w-md text-[15px] leading-relaxed text-[var(--blog-muted)]">
            {{ t(problemDescriptionKey) }}
          </p>
          <div class="mt-7 flex flex-wrap items-center justify-center gap-2.5">
            <button
              v-if="problem === 'loadFailed'"
              type="button"
              data-testid="blog-article-retry"
              class="blog-btn blog-btn-primary"
              @click="reload"
            >
              {{ t('blog.retry') }}
            </button>
            <RouterLink
              :to="blogListPath"
              :class="['blog-btn', problem === 'loadFailed' ? 'blog-btn-ghost' : 'blog-btn-primary']"
              @pointerenter="prefetchPath(blogListPath)"
              @focus="prefetchPath(blogListPath)"
            >
              {{ t('blog.backToList') }}
            </RouterLink>
          </div>
        </div>
      </section>

      <!-- Editorial Article View -->
      <template v-else>
        <article data-testid="blog-article-body" :lang="articleLanguage?.tag">
          <!-- Oversized Editorial Header -->
          <header class="blog-editorial-container pt-8 md:pt-12">
            <div class="flex flex-wrap items-center gap-4 border-b border-[var(--blog-fg)] pb-3 font-mono text-[11.5px] uppercase tracking-[0.08em] text-[var(--blog-muted)]">
              <RouterLink
                :to="blogListPath"
                data-testid="blog-back-link"
                class="inline-flex items-center gap-1.5 text-[var(--blog-fg)] hover:underline hover:underline-offset-4"
                @pointerenter="prefetchPath(blogListPath)"
                @focus="prefetchPath(blogListPath)"
              >
                <UIcon name="i-kubai-arrow-left" class="size-3.5" aria-hidden="true" />
                <span>{{ t('blog.backToList') }}</span>
              </RouterLink>

              <div class="ml-auto flex items-center gap-4">
                <span class="hidden sm:inline">{{ siteName }}</span>
                <button
                  v-if="headings.length > 0"
                  type="button"
                  data-testid="blog-outline-toggle"
                  class="inline-flex items-center gap-1.5 text-[var(--blog-fg)] hover:underline hover:underline-offset-4 xl:hidden"
                  @click="outlineOpen = true"
                >
                  <UIcon name="i-lucide-list-tree" class="size-3.5" aria-hidden="true" />
                  <span>{{ t('blog.onThisPage') }}</span>
                </button>
              </div>
            </div>

            <h1
              class="blog-article-headline mt-8 md:mt-14"
              :class="{ 'is-cjk': cjk }"
            >
              {{ article.title }}
            </h1>

            <div
              v-if="article.description || formattedDate || readingMinutes > 0"
              class="mt-8 grid gap-6 border-t border-[var(--blog-line)] pt-6 md:mt-10 md:grid-cols-12"
            >
              <p
                v-if="article.description"
                class="text-[19px] leading-[1.52] tracking-[-0.01em] text-[var(--blog-body)] md:col-span-8 md:text-[23px]"
              >
                {{ article.description }}
              </p>

              <dl
                v-if="formattedDate || readingMinutes > 0"
                class="grid grid-cols-2 gap-4 font-mono text-[11.5px] uppercase tracking-[0.06em]"
                :class="
                  article.description
                    ? 'md:col-span-4 md:grid-cols-1 md:gap-3 md:border-l md:border-[var(--blog-line)] md:pl-6'
                    : 'md:col-span-12 md:flex md:flex-wrap md:gap-10'
                "
              >
                <div v-if="formattedDate">
                  <dt class="text-[var(--blog-subtle)]">{{ t('blog.editorial.publishedLabel') }}</dt>
                  <dd class="mt-0.5 text-[var(--blog-fg)]">
                    <time :datetime="article.published_at">{{ formattedDate }}</time>
                  </dd>
                </div>
                <div v-if="readingMinutes > 0" data-testid="blog-reading-time">
                  <dt class="text-[var(--blog-subtle)]">{{ t('blog.editorial.readingLabel') }}</dt>
                  <dd class="mt-0.5 tabular-nums text-[var(--blog-fg)]">
                    {{ t('blog.editorial.readingMinutes', { minutes: readingMinutes }) }}
                  </dd>
                </div>
              </dl>
            </div>
          </header>

          <!-- Panoramic Cover -->
          <div class="mx-auto w-full max-w-[1440px] px-2 pt-10 md:px-3 md:pt-14">
            <BlogCoverImage
              :cover="article.cover_image"
              :alt="article.title"
              variant="panoramic"
              priority
              data-testid="blog-article-cover"
            />
          </div>

          <!-- 740px Centered Reading Column + Quiet Desktop Margin TOC -->
          <div
            class="blog-reading-shell pt-12 md:pt-16"
            :class="{ 'has-toc': headings.length > 1 }"
          >
            <div class="hidden xl:block" aria-hidden="true" />

            <div id="blog-article-content" class="blog-reading-column min-w-0">
              <div class="blog-prose" :class="{ 'is-cjk': cjk }">
                <DocsMarkdown
                  blog
                  :key="article.id"
                  :markdown="article.markdown"
                  @headings="headings = $event"
                />
              </div>

              <!-- Editorial End Mark -->
              <div class="mt-14 flex items-center justify-center gap-3 text-[var(--blog-subtle)]" aria-hidden="true">
                <span class="h-px w-10 bg-[var(--blog-line)]" />
                <span class="size-2 rotate-45 bg-[var(--blog-fg)]" />
                <span class="h-px w-10 bg-[var(--blog-line)]" />
              </div>

              <!-- Editorial End Card -->
              <footer class="mt-10 rounded-[22px] bg-[var(--blog-surface-2)] p-6 ring-1 ring-[var(--blog-line)] md:p-8">
                <div class="flex items-center gap-3.5">
                  <span class="flex size-10 shrink-0 items-center justify-center rounded-[11px] bg-[var(--blog-bg)] p-1.5 ring-1 ring-[var(--blog-line)]">
                    <img :src="siteLogo || '/logo.svg'" alt="" class="size-full object-contain" />
                  </span>
                  <div class="min-w-0">
                    <div class="truncate text-[15px] font-semibold tracking-[-0.015em] text-[var(--blog-fg)]">
                      {{ siteName }}
                    </div>
                    <div class="text-[13.5px] leading-snug text-[var(--blog-muted)]">
                      {{ t('blog.description') }}
                    </div>
                  </div>
                </div>

                <div class="mt-6 flex flex-wrap items-center gap-2.5 border-t border-[var(--blog-line)] pt-6">
                  <a href="/blog/rss.xml" class="blog-btn blog-btn-primary">
                    <UIcon name="i-lucide-rss" class="size-3.5 shrink-0" aria-hidden="true" />
                    <span>{{ t('blog.editorial.subscribeRss') }}</span>
                  </a>

                  <RouterLink
                    :to="blogListPath"
                    class="blog-btn blog-btn-ghost"
                    @pointerenter="prefetchPath(blogListPath)"
                    @focus="prefetchPath(blogListPath)"
                  >
                    <span>{{ t('blog.editorial.allPosts') }}</span>
                  </RouterLink>

                  <button
                    type="button"
                    data-testid="blog-copy-link"
                    class="blog-btn blog-btn-ghost"
                    @click="copyArticleLink"
                  >
                    <UIcon v-if="linkCopied" name="i-kubai-check" class="size-3.5 shrink-0" aria-hidden="true" />
                    <UIcon v-else name="i-kubai-copy" class="size-3.5 shrink-0" aria-hidden="true" />
                    <span>{{ linkCopied ? t('blog.editorial.copiedLink') : t('blog.editorial.copyLink') }}</span>
                  </button>
                </div>
              </footer>
            </div>

            <!-- Quiet Desktop Margin TOC -->
            <aside
              v-if="headings.length > 1"
              class="blog-margin-toc hidden xl:block"
              :aria-label="t('blog.onThisPage')"
            >
              <div class="sticky top-24">
                <h2 class="mb-3 font-mono text-[11px] font-medium uppercase tracking-[0.08em] text-[var(--blog-subtle)]">
                  {{ t('blog.onThisPage') }}
                </h2>
                <nav class="space-y-0.5 border-l border-[var(--blog-line)]">
                  <a
                    v-for="heading in headings"
                    :key="heading.id"
                    :href="headingHref(heading.id)"
                    :aria-current="activeHeading === heading.id ? 'location' : undefined"
                    :class="['blog-toc-link', { 'is-active': activeHeading === heading.id }]"
                    :style="{ paddingInlineStart: `${12 + Math.max(0, heading.level - 2) * 10}px` }"
                    @click.prevent="jumpTo(heading.id)"
                  >
                    {{ heading.text }}
                  </a>
                </nav>
              </div>
            </aside>
          </div>
        </article>

        <!-- Alternate Language Editions (real clickable <a href> links outside <article>) -->
        <nav
          v-if="alternateLanguages.length > 0"
          data-testid="blog-alternate-languages"
          :aria-label="t('blog.translation.title')"
          class="blog-editorial-container mt-12"
        >
          <div class="flex flex-wrap items-center gap-3 border-t border-[var(--blog-line)] pt-5">
            <span class="font-mono text-[11.5px] uppercase tracking-[0.08em] text-[var(--blog-muted)]">
              {{ t('blog.translation.title') }}
            </span>
            <div class="flex flex-wrap items-center gap-2">
              <RouterLink
                v-for="lang in alternateLanguages"
                :key="lang.code"
                :to="lang.path"
                :hreflang="lang.tag"
                :lang="lang.tag"
                data-testid="blog-alternate-link"
                class="inline-flex min-h-[32px] items-center rounded-full border border-[var(--blog-line-strong)] bg-[var(--blog-bg)] px-3 py-1 text-[13px] font-medium text-[var(--blog-fg)] transition-colors hover:bg-[var(--blog-surface)]"
                @pointerenter="prefetchPath(lang.path)"
                @focus="prefetchPath(lang.path)"
              >
                {{ lang.name }}
              </RouterLink>
            </div>
          </div>
        </nav>

        <!-- Keep Reading (Latest Related Posts + Valid Editorial Navigation Cards) -->
        <section
          data-testid="blog-keep-reading"
          class="blog-editorial-container mt-20 md:mt-28"
          :aria-label="t('blog.editorial.keepReading')"
        >
          <div class="flex items-center gap-4 font-mono text-[11.5px] uppercase tracking-[0.08em] text-[var(--blog-fg)]">
            <span>{{ t('blog.editorial.keepReading') }}</span>
            <span class="h-px flex-1 bg-[var(--blog-line)]" aria-hidden="true" />
          </div>

          <div class="mt-8 grid gap-x-8 gap-y-10" :class="keepReadingGridClass">
            <BlogPostCard
              v-for="item in relatedPosts"
              :key="item.id"
              :post="item"
              :to="articlePath(item.slug)"
              compact
            />

            <RouterLink
              :to="localizedPublicPath('/docs', locale)"
              class="group flex flex-col justify-between rounded-[18px] bg-[var(--blog-surface-2)] p-6 ring-1 ring-[var(--blog-line)] transition-colors hover:ring-[var(--blog-line-strong)]"
            >
              <div class="font-mono text-[11.5px] uppercase tracking-[0.08em] text-[var(--blog-muted)]">
                {{ t('blog.editorial.backPagesDocsLabel') }}
              </div>
              <div class="mt-8">
                <UIcon name="i-lucide-book-open" class="size-6 text-[var(--blog-fg)]" aria-hidden="true" />
                <p class="mt-4 text-[19px] font-semibold leading-[1.25] tracking-[-0.025em] text-[var(--blog-fg)]">
                  {{ t('blog.editorial.backPagesDocsTitle', { siteName }) }}
                </p>
                <span class="blog-link-arrow mt-4">
                  <span>{{ t('blog.editorial.backPagesDocsAction') }}</span>
                  <UIcon name="i-kubai-arrow-right" class="blog-arrow-icon size-3.5" aria-hidden="true" />
                </span>
              </div>
            </RouterLink>

            <div class="flex flex-col justify-between rounded-[18px] p-6 ring-1 ring-[var(--blog-line)]">
              <div class="font-mono text-[11.5px] uppercase tracking-[0.08em] text-[var(--blog-muted)]">
                {{ t('blog.editorial.backPagesSupportLabel') }}
              </div>
              <div class="mt-8">
                <UIcon name="i-kubai-lifebuoy" class="size-6 text-[var(--blog-fg)]" aria-hidden="true" />
                <p class="mt-4 text-[19px] font-semibold leading-[1.25] tracking-[-0.025em] text-[var(--blog-fg)]">
                  {{ t('blog.editorial.backPagesSupportTitle', { siteName }) }}
                </p>
                <div class="mt-4 flex flex-wrap gap-x-5 gap-y-2">
                  <RouterLink :to="localizedPublicPath('/support', locale)" class="blog-link-arrow">
                    <span>{{ t('blog.editorial.backPagesSupportAction') }}</span>
                    <UIcon name="i-kubai-arrow-right" class="blog-arrow-icon size-3.5" aria-hidden="true" />
                  </RouterLink>
                  <RouterLink :to="localizedPublicPath('/quickstart', locale)" class="blog-link-arrow">
                    <span>{{ t('blog.editorial.backPagesQuickstartAction') }}</span>
                    <UIcon name="i-kubai-arrow-right" class="blog-arrow-icon size-3.5" aria-hidden="true" />
                  </RouterLink>
                </div>
              </div>
            </div>
          </div>
        </section>
      </template>
    </main>

    <USlideover
      v-model:open="outlineOpen"
      side="right"
      :title="t('blog.onThisPage')"
      :ui="{
        overlay: 'bg-elevated/75 dark:bg-black/68 backdrop-blur-none',
        content: 'max-w-[280px]'
      }"
    >
      <template #body>
        <nav class="space-y-0.5">
          <a
            v-for="heading in headings"
            :key="heading.id"
            :href="headingHref(heading.id)"
            :aria-current="activeHeading === heading.id ? 'location' : undefined"
            :class="['blog-toc-link', { 'is-active': activeHeading === heading.id }]"
            :style="{ paddingInlineStart: `${Math.max(0, heading.level - 2) * 12}px` }"
            @click.prevent="jumpTo(heading.id)"
          >
            {{ heading.text }}
          </a>
        </nav>
      </template>
    </USlideover>

    <PublicSiteFooter />
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import PublicSiteHeader from '@/components/public/PublicSiteHeader.vue'
import PublicSiteFooter from '@/components/public/PublicSiteFooter.vue'
import DocsMarkdown from '@/components/docs/DocsMarkdown.vue'
import type { DocHeading } from '@/components/docs/markdown'
import BlogCoverImage from '@/components/blog/BlogCoverImage.vue'
import BlogPostCard from '@/components/blog/BlogPostCard.vue'
import {
  copyTextQuietly,
  estimateReadingMinutes,
  formatBlogDate,
  isCjkLocale,
} from '@/components/blog/blogHelpers'
import '@/components/blog/blogEditorial.css'
import { blogAPI, BLOG_PUBLIC_PAGE_SIZE, blogCoverUrl, type BlogPublication, type BlogSummary } from '@/api/blog'
import { loadLocaleMessages, setLocale } from '@/i18n'
import { availableLocales, DEFAULT_LOCALE, isLocaleCode, localizedPublicPath, type LocaleCode } from '@/i18n/localeConfig'
import { indexablePublicQuery, writePageHead } from '@/utils/publicSeo'
import { sanitizeUrl } from '@/utils/url'
import { useAppStore } from '@/stores/app'
import { useOptionalPublicCacheStore } from '@/stores/publicCache'
import { prefetchPath } from '@/composables/useRoutePrefetch'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const app = useAppStore()
const publicCache = useOptionalPublicCacheStore()

const slug = computed(() => (typeof route.params.slug === 'string' ? route.params.slug : ''))
const requestedLanguage = computed(() => isLocaleCode(route.query.lang) ? route.query.lang : undefined)

const initialCachedArticle = slug.value ? (publicCache?.peekBlogArticle(slug.value) ?? undefined) : undefined
const initialArticle = initialCachedArticle
const initialRelated =
  publicCache?.peekBlogPosts(1, BLOG_PUBLIC_PAGE_SIZE, locale.value)?.items ??
  publicCache?.peekBlogPosts(1, 4, locale.value)?.items ??
  []

const article = ref<BlogPublication | undefined>(initialArticle)
const latestPosts = ref<BlogSummary[]>(initialRelated)
const headings = ref<DocHeading[]>([])
const activeHeading = ref('')
const loading = ref(!initialArticle)
const problem = ref<'' | 'notFound' | 'unavailable' | 'loadFailed'>('')
const refreshTick = ref(0)
const outlineOpen = ref(false)
const linkCopied = ref(false)
let copyTimer: ReturnType<typeof setTimeout> | null = null
const blogListPath = computed(() => localizedPublicPath('/blog', locale.value))
const siteName = computed(() => app.cachedPublicSettings?.site_name || app.siteName.trim() || 'Sub2API')
const siteLogo = computed(() =>
  sanitizeUrl(app.cachedPublicSettings?.site_logo || app.siteLogo || '', {
    allowRelative: true,
    allowDataUrl: true,
  }),
)
const articleLanguage = computed(() => availableLocales.find(language => language.code === article.value?.locale))
const cjk = computed(() => isCjkLocale(articleLanguage.value?.code ?? locale.value))

const articleLanguages = computed(() => {
  const current = article.value
  if (!current?.translations?.length) return []
  const slugs = new Map(current.translations.map(translation => [translation.locale, translation.slug]))
  if (current.original_locale && current.original_slug) slugs.set(current.original_locale, current.original_slug)
  return availableLocales.flatMap(language => {
    const slug = slugs.get(language.code)
    return slug ? [{ code: language.code, tag: language.tag, slug, path: localizedPublicPath(`/blog/${encodeURIComponent(slug)}`, language.code) }] : []
  })
})

const languagePaths = computed<Partial<Record<LocaleCode, string>>>(() =>
  Object.fromEntries(articleLanguages.value.map(language => [language.code, language.path])),
)

const alternateLanguages = computed(() =>
  articleLanguages.value
    .filter(language => language.slug !== article.value?.slug)
    .map(language => ({
      ...language,
      name: availableLocales.find(item => item.code === language.code)?.name ?? language.code,
    })),
)

const formattedDate = computed(() => formatBlogDate(article.value?.published_at, locale.value, 'long'))
const readingMinutes = computed(() => estimateReadingMinutes(article.value?.markdown))

const relatedPosts = computed(() => {
  return latestPosts.value.filter(item => item.id !== article.value?.id).slice(0, 2)
})

const keepReadingGridClass = computed(() => {
  if (relatedPosts.value.length === 0) return 'md:grid-cols-2'
  if (relatedPosts.value.length === 1) return 'md:grid-cols-3'
  return 'md:grid-cols-2 lg:grid-cols-4'
})

const resultStatus = computed<'404' | '403' | 'error'>(() => {
  if (problem.value === 'notFound' || (!problem.value && !article.value)) return '404'
  if (problem.value === 'unavailable') return '403'
  return 'error'
})

const problemTitleKey = computed(() => {
  if (problem.value === 'unavailable') return 'blog.unavailableTitle'
  if (problem.value === 'loadFailed') return 'blog.loadFailedTitle'
  return 'blog.notFoundTitle'
})

const problemDescriptionKey = computed(() => {
  if (problem.value === 'unavailable') return 'blog.unavailableDescription'
  if (problem.value === 'loadFailed') return 'blog.loadFailedDescription'
  return 'blog.notFoundDescription'
})

function articlePath(targetSlug: string) {
  return localizedPublicPath(`/blog/${encodeURIComponent(targetSlug)}`, locale.value)
}

function reload() {
  refreshTick.value++
}

async function copyArticleLink() {
  const post = article.value
  const targetPath = (post?.locale && languagePaths.value[post.locale]) || articlePath(post?.slug || slug.value)
  const shareUrl =
    typeof window !== 'undefined' && window.location?.origin
      ? new URL(targetPath, window.location.origin).href
      : targetPath
  const ok = await copyTextQuietly(shareUrl)
  if (!ok) return
  linkCopied.value = true
  if (copyTimer) clearTimeout(copyTimer)
  copyTimer = setTimeout(() => {
    linkCopied.value = false
  }, 2000)
}

watch(
  [slug, requestedLanguage, refreshTick],
  async ([currentSlug, requested, tick], previous, cleanup) => {
    const controller = new AbortController()
    cleanup(() => controller.abort())
    const force = previous !== undefined && tick !== previous[2]
    problem.value = ''
    headings.value = []
    linkCopied.value = false
    if (!currentSlug) {
      article.value = undefined
      latestPosts.value = []
      problem.value = 'notFound'
      loading.value = false
      return
    }

    const cachedArticle = !force ? (publicCache?.peekBlogArticle(currentSlug) ?? null) : null
    if (cachedArticle) {
      article.value = cachedArticle
      loading.value = false
    } else {
      loading.value = true
      article.value = undefined
    }

    try {
      const result = publicCache
        ? await publicCache.getBlogArticle(currentSlug, {
            signal: controller.signal,
            force,
            onUpdate: (fresh) => {
              if (!controller.signal.aborted && slug.value === currentSlug) {
                article.value = fresh
              }
            },
          })
        : await blogAPI.publication(currentSlug, controller.signal)
      if (controller.signal.aborted) return

      // Never auto-redirect an article URL based on browser or localStorage locale.
      // Render the article at this URL using explicit ?lang= or the article's own locale.
      const articleLocale = isLocaleCode(result.locale) ? result.locale : undefined
      const language: LocaleCode = requested ?? articleLocale ?? DEFAULT_LOCALE
      if (language !== locale.value) {
        try {
          await loadLocaleMessages(language)
          if (!controller.signal.aborted) await setLocale(language, { persist: false })
        } catch {
          // The article is still available when a UI locale bundle cannot load.
        }
      }
      if (!controller.signal.aborted) article.value = result
    } catch (error) {
      if (controller.signal.aborted) return
      const status = (error as { status?: number })?.status
      article.value = undefined
      latestPosts.value = []
      problem.value = status === 404 ? 'notFound' : status === 403 ? 'unavailable' : 'loadFailed'
    } finally {
      if (!controller.signal.aborted) loading.value = false
    }

    if (controller.signal.aborted || !article.value) return
    try {
      const cachedIndex = publicCache?.peekBlogPosts(1, BLOG_PUBLIC_PAGE_SIZE, locale.value)
      if (cachedIndex && Array.isArray(cachedIndex.items) && cachedIndex.items.length > 0) {
        latestPosts.value = cachedIndex.items
        return
      }
      const list = publicCache
        ? await publicCache.getBlogPosts(1, 4, locale.value, {
            signal: controller.signal,
            onUpdate: (fresh) => {
              if (!controller.signal.aborted && Array.isArray(fresh?.items)) {
                latestPosts.value = fresh.items
              }
            },
          })
        : await blogAPI.publicPosts(1, 4, controller.signal, locale.value)
      if (!controller.signal.aborted && Array.isArray(list?.items)) {
        latestPosts.value = list.items
      }
    } catch {
      // Keep reading falls back to editorial docs & support cards when list fetch is unavailable.
    }
  },
  { immediate: true },
)

watch(
  [
    article,
    problem,
    loading,
    locale,
    () => app.siteName,
    () => app.siteLogo,
    () => app.cachedPublicSettings,
    () => app.backendModeEnabled,
    () => route.fullPath,
  ],
  ([item, currentProblem, busy]) => {
    if (route.name !== 'BlogArticle' || busy) return
    const currentSiteName = app.siteName.trim() || 'Sub2API'
    if (item && !currentProblem) {
      const indexable = !app.backendModeEnabled && indexablePublicQuery(route.query)
      if (indexable) {
        writePageHead({
          title: `${item.title} · ${currentSiteName}`,
          headline: item.title,
          ...(item.published_at ? { publishedAt: item.published_at } : {}),
          description: item.description || undefined,
          siteName: currentSiteName,
          siteLogo: blogCoverUrl(item.cover_image),
          ...(app.cachedPublicSettings?.support_email ? { supportEmail: app.cachedPublicSettings.support_email } : {}),
          ...(app.cachedPublicSettings?.support_discord_url
            ? { supportDiscordUrl: app.cachedPublicSettings.support_discord_url }
            : {}),
          path: `/blog/${encodeURIComponent(item.slug || slug.value)}`,
          type: 'BlogPosting',
          ...(item.locale ? { locale: item.locale } : {}),
          ...(item.original_slug && articleLanguages.value.length > 0
            ? { alternates: [
                { lang: 'x-default', path: `/blog/${encodeURIComponent(item.original_slug)}` },
                ...articleLanguages.value.map(language => ({ lang: language.tag, path: `/blog/${encodeURIComponent(language.slug)}` })),
              ] }
            : {}),
        })
        return
      }
      writePageHead({
        title: `${item.title} · ${currentSiteName}`,
        siteName: currentSiteName,
        noIndex: true,
      })
      return
    }

    writePageHead({
      title: `${t('blog.title')} · ${currentSiteName}`,
      siteName: currentSiteName,
      noIndex: true,
    })
  },
  { immediate: true, flush: 'post' },
)

function headingHref(id: string) {
  return router.resolve({ path: route.path, query: route.query, hash: `#${id}` }).href
}

function headingElement(id: string) {
  const escaped =
    typeof CSS !== 'undefined' && typeof CSS.escape === 'function'
      ? CSS.escape(`doc-${id}`)
      : `doc-${id}`.replace(/"/g, '\\"')
  return document.querySelector<HTMLElement>(`#blog-article-content .docs-markdown [id="${escaped}"]`)
}

function scrollToHeading(id: string) {
  headingElement(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

function jumpTo(id: string) {
  outlineOpen.value = false
  if (route.hash === `#${id}`) {
    scrollToHeading(id)
  } else {
    void router.push({ path: route.path, query: route.query, hash: `#${id}` })
  }
}

function trackHeading() {
  let current = ''
  for (const heading of headings.value) {
    const node = headingElement(heading.id)
    if (node && node.getBoundingClientRect().top <= 135) {
      current = heading.id
    } else {
      break
    }
  }
  activeHeading.value = current
}

watch(
  [() => route.hash, headings, loading],
  async ([hash]) => {
    await nextTick()
    if (hash) {
      scrollToHeading(hash.slice(1))
      activeHeading.value = hash.slice(1)
    } else {
      trackHeading()
    }
  },
  { flush: 'post' },
)

onMounted(() => {
  if (!app.publicSettingsLoaded) {
    void app.fetchPublicSettings()
  }
  window.addEventListener('scroll', trackHeading, { passive: true })
})

onUnmounted(() => {
  window.removeEventListener('scroll', trackHeading)
  if (copyTimer) clearTimeout(copyTimer)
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

.blog-reading-shell {
  width: 100%;
  padding-inline: 1.25rem;
}

.blog-reading-column {
  width: 100%;
  max-width: 740px;
  margin-inline: auto;
}

@media (min-width: 768px) {
  .blog-reading-shell {
    padding-inline: 2.5rem;
  }
}

@media (min-width: 1280px) {
  .blog-reading-shell.has-toc {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 740px) minmax(0, 1fr);
    align-items: start;
    column-gap: 2.5rem;
  }

  .blog-reading-shell.has-toc .blog-reading-column {
    max-width: none;
    margin-inline: 0;
  }

  .blog-margin-toc {
    width: 100%;
    max-width: 220px;
    justify-self: start;
  }
}

.blog-toc-link {
  display: block;
  padding: 0.34rem 0.5rem;
  font-size: 0.8125rem;
  line-height: 1.4;
  color: var(--blog-muted);
  overflow-wrap: anywhere;
  transition: color 0.15s ease;
}

.blog-toc-link:hover,
.blog-toc-link.is-active {
  color: var(--blog-fg);
}

.blog-toc-link.is-active {
  font-weight: 600;
  box-shadow: -2px 0 var(--blog-fg);
}
</style>
