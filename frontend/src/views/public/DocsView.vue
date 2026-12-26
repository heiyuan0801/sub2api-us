<template>
  <div class="docs-page min-h-screen bg-background text-foreground">
    <header class="sticky top-0 z-30 border-b border-border bg-background/95 backdrop-blur">
      <div class="mx-auto flex h-16 max-w-[1500px] items-center gap-2 px-4 sm:gap-4 sm:px-7">
        <RouterLink
          :to="localizedPublicPath('/home', activeLocale)"
          class="flex min-w-0 items-center gap-2.5"
          :aria-label="app.siteName"
          @pointerenter="prefetchPath(localizedPublicPath('/home', activeLocale))"
          @focus="prefetchPath(localizedPublicPath('/home', activeLocale))"
        >
          <img :src="logo" alt="" class="size-8 shrink-0 rounded-lg object-contain" />
          <span class="hidden max-w-40 truncate text-sm font-semibold sm:inline">{{ app.siteName }}</span>
        </RouterLink>
        <span class="text-muted-foreground" aria-hidden="true">/</span>
        <RouterLink
          :to="docsIndexPath"
          class="shrink-0 text-sm font-semibold"
          @pointerenter="prefetchPath(docsIndexPath)"
          @focus="prefetchPath(docsIndexPath)"
        >{{ t('docs.title') }}</RouterLink>
        <RouterLink
          :to="localizedPublicPath('/quickstart', activeLocale)"
          class="hidden shrink-0 text-xs font-medium text-muted-foreground transition-colors hover:text-foreground md:inline"
          @pointerenter="prefetchPath(localizedPublicPath('/quickstart', activeLocale))"
          @focus="prefetchPath(localizedPublicPath('/quickstart', activeLocale))"
        >
          {{ t('publicPortal.nav.quickstart') }}
        </RouterLink>
        <RouterLink
          :to="localizedPublicPath('/blog', activeLocale)"
          class="hidden shrink-0 text-xs font-medium text-muted-foreground transition-colors hover:text-foreground md:inline"
          @pointerenter="prefetchPath(localizedPublicPath('/blog', activeLocale))"
          @focus="prefetchPath(localizedPublicPath('/blog', activeLocale))"
        >
          {{ t('blog.title') }}
        </RouterLink>
        <RouterLink
          :to="localizedPublicPath('/status', activeLocale)"
          class="hidden shrink-0 text-xs font-medium text-muted-foreground transition-colors hover:text-foreground md:inline"
          @pointerenter="prefetchPath(localizedPublicPath('/status', activeLocale))"
          @focus="prefetchPath(localizedPublicPath('/status', activeLocale))"
        >
          {{ t('publicPortal.nav.serviceStatus') }}
        </RouterLink>
        <RouterLink
          :to="localizedPublicPath('/support', activeLocale)"
          class="hidden shrink-0 text-xs font-medium text-muted-foreground transition-colors hover:text-foreground md:inline"
          @pointerenter="prefetchPath(localizedPublicPath('/support', activeLocale))"
          @focus="prefetchPath(localizedPublicPath('/support', activeLocale))"
        >
          {{ t('publicPortal.nav.support') }}
        </RouterLink>
        <div class="ml-auto flex items-center gap-1 sm:gap-2">
          <Button variant="outline" size="sm" class="sm:w-52 sm:justify-start" @click="searchOpen = true" :aria-label="t('docs.search')">
            <UIcon name="i-kubai-search" class="size-4 shrink-0" aria-hidden="true" />
            <span class="hidden text-muted-foreground sm:inline">{{ t('docs.search') }}</span>
            <kbd class="ml-auto hidden rounded border px-1.5 text-[10px] text-muted-foreground sm:inline">⌘/Ctrl K</kbd>
          </Button>
          <LocaleSwitcher compact :locale-paths="languagePaths" />
          <Button variant="ghost" size="icon-sm" :aria-label="t(isDark ? 'nav.lightMode' : 'nav.darkMode')" @click="toggleTheme">
            <UIcon v-if="isDark" name="i-kubai-sun" class="size-4" aria-hidden="true" />
            <UIcon v-else name="i-kubai-moon" class="size-4" aria-hidden="true" />
          </Button>
          <Button as-child variant="ghost" size="sm">
            <RouterLink :to="auth.isAuthenticated ? consolePath : loginPath">
              {{ t(auth.isAuthenticated ? 'docs.console' : 'home.login') }} <UIcon name="i-kubai-arrow-up-right" class="size-3.5" aria-hidden="true" />
            </RouterLink>
          </Button>
        </div>
      </div>
      <div
        class="mx-auto flex max-w-[1500px] items-center justify-between gap-2 border-t border-border px-4 py-1.5"
        :class="headings.length ? 'xl:hidden' : 'lg:hidden'"
      >
        <Button variant="ghost" size="sm" class="lg:hidden" @click="navigationOpen = true"><UIcon name="i-kubai-menu" class="size-4" aria-hidden="true" /> {{ t('docs.categories') }}</Button>
        <Button v-if="headings.length" variant="ghost" size="sm" class="ml-auto" @click="outlineOpen = true"><UIcon name="i-lucide-list-tree" class="size-4" aria-hidden="true" /> {{ t('docs.onThisPage') }}</Button>
      </div>
    </header>

    <div class="docs-grid mx-auto grid max-w-[1500px] px-4 sm:px-7">
      <aside class="docs-left hidden border-r border-border pr-5 lg:block" :aria-label="t('docs.categories')">
        <DocsNavigation :navigation="navigation" :active="article?.slug" :lang="activeLocale" />
      </aside>

      <main id="docs-content" class="mx-auto w-full min-w-0 max-w-[800px] py-8 md:py-12 lg:px-10 2xl:px-14">
        <section v-if="loading && isIndex" class="space-y-10" aria-busy="true">
          <header class="border-b border-border pb-7">
            <div class="flex items-center gap-2 text-xs font-medium text-muted-foreground">
              <UIcon name="i-lucide-book-open" class="size-3.5" aria-hidden="true" />
              <span>{{ app.siteName }}</span>
            </div>
            <h1 class="mt-3 text-[2rem] font-semibold leading-tight tracking-tight sm:text-[2.5rem]">
              {{ t('seo.docs.title') }}
            </h1>
            <p class="mt-3 text-base leading-7 text-muted-foreground">
              {{ t('seo.docs.description') }}
            </p>
            <div class="mt-5 flex flex-wrap gap-2">
              <Button as-child variant="outline" size="sm">
                <RouterLink :to="localizedPublicPath('/quickstart', activeLocale)">
                  {{ t('publicPortal.nav.quickstart') }}
                  <UIcon name="i-kubai-arrow-right" class="size-3.5" aria-hidden="true" />
                </RouterLink>
              </Button>
              <Button as-child variant="ghost" size="sm">
                <RouterLink :to="localizedPublicPath('/blog', activeLocale)">
                  {{ t('blog.title') }}
                </RouterLink>
              </Button>
            </div>
          </header>
          <div class="grid gap-3.5 sm:grid-cols-2">
            <div v-for="item in 4" :key="`docs-card-skel-${item}`" class="docs-directory-card space-y-2.5">
              <div class="h-5 w-3/4 animate-pulse rounded bg-muted"></div>
              <div class="h-4 w-full animate-pulse rounded bg-muted"></div>
              <div class="h-4 w-2/3 animate-pulse rounded bg-muted"></div>
            </div>
          </div>
        </section>
        <section v-else-if="loading" class="min-h-[640px] space-y-4" aria-busy="true">
          <div class="h-4 w-28 animate-pulse rounded bg-muted"></div>
          <div class="h-11 w-4/5 animate-pulse rounded bg-muted"></div>
          <div class="h-5 w-3/5 animate-pulse rounded bg-muted"></div>
          <div class="my-7 border-t border-border"></div>
          <div class="space-y-3">
            <div class="h-4 w-full animate-pulse rounded bg-muted"></div>
            <div class="h-4 w-11/12 animate-pulse rounded bg-muted"></div>
            <div class="h-4 w-5/6 animate-pulse rounded bg-muted"></div>
          </div>
          <div class="mt-6 h-32 w-full animate-pulse rounded-xl bg-muted"></div>
          <div class="mt-6 space-y-3">
            <div class="h-4 w-full animate-pulse rounded bg-muted"></div>
            <div class="h-4 w-4/5 animate-pulse rounded bg-muted"></div>
          </div>
        </section>
        <section v-else-if="problem" class="rounded-xl border border-border p-6 sm:p-8">
          <UIcon name="i-lucide-book-open" class="mb-4 size-6 text-muted-foreground" aria-hidden="true" />
          <h1 class="text-xl font-semibold">{{ t(problem) }}</h1>
          <div class="mt-5 flex flex-wrap gap-2">
            <Button v-if="problem === 'docs.loadFailed'" variant="outline" @click="reload">{{ t('docs.retry') }}</Button>
            <Button as-child variant="outline"><RouterLink :to="localizedPublicPath('/quickstart', activeLocale)">{{ t('publicPortal.nav.quickstart') }}</RouterLink></Button>
            <Button v-if="!auth.isAuthenticated" as-child><RouterLink :to="loginPath">{{ t('home.login') }}</RouterLink></Button>
            <Button v-if="slug" as-child variant="outline"><RouterLink :to="docsIndexPath">{{ t('docs.back') }}</RouterLink></Button>
          </div>
        </section>
        <section v-else-if="isIndex" data-testid="docs-directory" class="space-y-10">
          <header class="border-b border-border pb-7">
            <div class="flex items-center gap-2 text-xs font-medium text-muted-foreground">
              <UIcon name="i-lucide-book-open" class="size-3.5" aria-hidden="true" />
              <span>{{ app.siteName }}</span>
            </div>
            <h1 class="mt-3 text-[2rem] font-semibold leading-tight tracking-tight sm:text-[2.5rem]">
              {{ t('seo.docs.title') }}
            </h1>
            <p class="mt-3 text-base leading-7 text-muted-foreground">
              {{ t('seo.docs.description') }}
            </p>
            <div class="mt-5 flex flex-wrap gap-2">
              <Button as-child variant="outline" size="sm">
                <RouterLink :to="localizedPublicPath('/quickstart', activeLocale)">
                  {{ t('publicPortal.nav.quickstart') }}
                  <UIcon name="i-kubai-arrow-right" class="size-3.5" aria-hidden="true" />
                </RouterLink>
              </Button>
              <Button as-child variant="ghost" size="sm">
                <RouterLink :to="localizedPublicPath('/blog', activeLocale)">
                  {{ t('blog.title') }}
                </RouterLink>
              </Button>
            </div>
          </header>

          <div v-if="!navigation.articles.length" class="rounded-xl border border-border p-6 sm:p-8">
            <UIcon name="i-lucide-book-open" class="mb-4 size-6 text-muted-foreground" aria-hidden="true" />
            <p class="text-base font-medium">{{ t('docs.empty') }}</p>
            <div class="mt-5 flex flex-wrap gap-2">
              <Button as-child variant="outline"><RouterLink :to="localizedPublicPath('/quickstart', activeLocale)">{{ t('publicPortal.nav.quickstart') }}</RouterLink></Button>
              <Button v-if="!auth.isAuthenticated" as-child><RouterLink :to="loginPath">{{ t('home.login') }}</RouterLink></Button>
            </div>
          </div>

          <div v-else class="space-y-9">
            <section v-for="group in directoryGroups" :key="group.key" class="space-y-3.5">
              <h2 v-if="group.name" class="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                {{ group.name }}
              </h2>
              <div class="grid gap-3.5 sm:grid-cols-2">
                <RouterLink
                  v-for="doc in group.articles"
                  :key="doc.id"
                  :to="articlePath(doc.slug)"
                  data-testid="docs-directory-link"
                  class="docs-directory-card group"
                  @pointerenter="prefetchPath(articlePath(doc.slug))"
                  @focus="prefetchPath(articlePath(doc.slug))"
                >
                  <div class="flex items-start justify-between gap-2">
                    <h3 class="min-w-0 break-words text-[15px] font-semibold leading-snug text-foreground group-hover:text-primary">
                      {{ doc.title || doc.slug }}
                    </h3>
                    <span class="flex shrink-0 items-center gap-1 text-muted-foreground">
                      <UIcon v-if="doc.visibility === 'authenticated'" name="i-lucide-lock-keyhole" class="size-3.5" aria-hidden="true" />
                      <UIcon name="i-kubai-arrow-right" class="size-4 transition-transform group-hover:translate-x-0.5 group-hover:text-primary" aria-hidden="true" />
                    </span>
                  </div>
                  <p v-if="doc.description" class="mt-2 line-clamp-2 break-words text-sm leading-6 text-muted-foreground">
                    {{ doc.description }}
                  </p>
                </RouterLink>
              </div>
            </section>
          </div>
        </section>
        <section v-else-if="!article" class="rounded-xl border border-border p-6 sm:p-8">
          <UIcon name="i-lucide-book-open" class="mb-4 size-6 text-muted-foreground" aria-hidden="true" />
          <h1 class="text-xl font-semibold">{{ t('docs.empty') }}</h1>
          <div class="mt-5 flex flex-wrap gap-2">
            <Button as-child variant="outline"><RouterLink :to="localizedPublicPath('/quickstart', activeLocale)">{{ t('publicPortal.nav.quickstart') }}</RouterLink></Button>
            <Button v-if="!auth.isAuthenticated" as-child><RouterLink :to="loginPath">{{ t('home.login') }}</RouterLink></Button>
            <Button v-if="slug" as-child variant="outline"><RouterLink :to="docsIndexPath">{{ t('docs.back') }}</RouterLink></Button>
          </div>
        </section>
        <template v-else>
          <article data-testid="docs-article-view" :lang="articleHtmlLang">
            <div class="flex flex-wrap items-center gap-2 text-xs font-medium text-muted-foreground">
              <RouterLink :to="docsIndexPath" class="inline-flex items-center gap-1.5 transition-colors hover:text-foreground">
                <UIcon name="i-lucide-book-open" class="size-3.5" aria-hidden="true" />
                <span>{{ t('docs.title') }}</span>
              </RouterLink>
              <span v-if="categoryName" aria-hidden="true">/</span>
              <span v-if="categoryName">{{ categoryName }}</span>
              <span v-if="article.visibility === 'authenticated'" class="inline-flex items-center gap-1 rounded-full border border-border px-2 py-0.5"><UIcon name="i-lucide-lock-keyhole" class="size-3" aria-hidden="true" />{{ t('docs.authenticated') }}</span>
            </div>
            <h1 class="mt-4 text-[2rem] font-semibold leading-tight tracking-tight sm:text-[2.65rem]">{{ article.title }}</h1>
            <p v-if="article.description" class="mt-4 text-base leading-7 text-muted-foreground">{{ article.description }}</p>
            <div class="my-7 border-t border-border"></div>
            <DocsMarkdown :key="`${article.id}:${article.locale || ''}`" :markdown="article.markdown" @headings="headings = $event" />
            <nav v-if="previous || next" :aria-label="t('docs.more')" class="mt-12 grid gap-3 sm:grid-cols-2">
              <RouterLink
                v-if="previous"
                :to="articlePath(previous.slug)"
                class="docs-neighbor"
                @pointerenter="prefetchPath(articlePath(previous.slug))"
                @focus="prefetchPath(articlePath(previous.slug))"
              >
                <span><UIcon name="i-kubai-arrow-left" class="size-3.5" aria-hidden="true" />{{ t('docs.previous') }}</span>
                <strong>{{ previous.title }}</strong>
              </RouterLink>
              <RouterLink
                v-if="next"
                :to="articlePath(next.slug)"
                class="docs-neighbor sm:col-start-2 sm:text-right"
                @pointerenter="prefetchPath(articlePath(next.slug))"
                @focus="prefetchPath(articlePath(next.slug))"
              >
                <span class="sm:justify-end">{{ t('docs.next') }}<UIcon name="i-kubai-arrow-right" class="size-3.5" aria-hidden="true" /></span>
                <strong>{{ next.title }}</strong>
              </RouterLink>
            </nav>
          </article>

          <nav
            v-if="alternateLanguages.length > 0"
            data-testid="docs-alternate-languages"
            :aria-label="t('docs.translation.availableLanguages')"
            class="mt-10 border-t border-border pt-5"
          >
            <div class="flex flex-wrap items-center gap-2.5">
              <span class="text-xs font-medium text-muted-foreground">
                {{ t('docs.translation.availableLanguages') }}
              </span>
              <div class="flex flex-wrap items-center gap-2">
                <RouterLink
                  v-for="lang in alternateLanguages"
                  :key="lang.code"
                  :to="lang.path"
                  :hreflang="lang.tag"
                  :lang="lang.tag"
                  data-testid="docs-alternate-link"
                  class="inline-flex min-h-[30px] items-center rounded-full border border-border bg-background px-3 py-1 text-xs font-medium text-foreground transition-colors hover:border-primary hover:text-primary"
                  @pointerenter="prefetchPath(lang.path)"
                  @focus="prefetchPath(lang.path)"
                >
                  {{ lang.name }}
                </RouterLink>
              </div>
            </div>
          </nav>
        </template>
      </main>

      <aside class="docs-right hidden pl-5 xl:block" :aria-label="t('docs.onThisPage')">
        <template v-if="headings.length">
          <h2 class="mb-3 flex items-center gap-2 text-sm font-semibold"><UIcon name="i-lucide-list-tree" class="size-4" aria-hidden="true" /> {{ t('docs.onThisPage') }}</h2>
          <nav class="border-l border-border">
            <a v-for="heading in headings" :key="heading.id" :href="headingHref(heading.id)" :aria-current="activeHeading === heading.id ? 'location' : undefined"
              :class="['docs-heading-link', { 'is-active': activeHeading === heading.id }]" :style="{ paddingInlineStart: `${12 + Math.max(0, heading.level - 2) * 10}px` }"
              @click.prevent="jumpTo(heading.id)">{{ heading.text }}</a>
          </nav>
        </template>
      </aside>
    </div>

    <USlideover
      v-model:open="navigationOpen"
      side="left"
      :title="t('docs.categories')"
      :ui="{
        overlay: 'bg-elevated/75 dark:bg-black/68 backdrop-blur-none',
        content: 'max-w-[300px]'
      }"
    >
      <template #body>
        <DocsNavigation :navigation="navigation" :active="article?.slug" :lang="activeLocale" @navigate="navigationOpen = false" />
      </template>
    </USlideover>
    <USlideover
      v-model:open="outlineOpen"
      side="right"
      :title="t('docs.onThisPage')"
      :ui="{
        overlay: 'bg-elevated/75 dark:bg-black/68 backdrop-blur-none',
        content: 'max-w-[280px]'
      }"
    >
      <template #body>
        <nav>
          <a v-for="heading in headings" :key="heading.id" :href="headingHref(heading.id)" class="docs-heading-link"
            :style="{ paddingInlineStart: `${Math.max(0, heading.level - 2) * 12}px` }" @click.prevent="jumpTo(heading.id)">{{ heading.text }}</a>
        </nav>
      </template>
    </USlideover>
    <DocsSearch :open="searchOpen" :lang="activeLocale" @close="searchOpen = false" />
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { getActivePinia } from 'pinia'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useThemeStore } from '@/stores/theme'
import { useOptionalPublicCacheStore } from '@/stores/publicCache'
import { prefetchPath } from '@/composables/useRoutePrefetch'
import { Button } from '@/components/ui/button'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import { indexablePublicQuery, writePageHead } from '@/utils/publicSeo'
import { availableLocales, DEFAULT_LOCALE, isLocaleCode, localizedPublicPath, type LocaleCode } from '@/i18n/localeConfig'
import { docsAPI, type DocNavigation, type DocPublication } from '@/api/docs'
import { sanitizeUrl } from '@/utils/url'
import DocsMarkdown from '@/components/docs/DocsMarkdown.vue'
import DocsNavigation from '@/components/docs/DocsNavigation.vue'
import DocsSearch from '@/components/docs/DocsSearch.vue'
import type { DocHeading } from '@/components/docs/markdown'

const { t, locale } = useI18n()
const app = useAppStore()
const auth = useAuthStore()
const publicCache = useOptionalPublicCacheStore()
const route = useRoute()
const router = useRouter()
const slug = computed(() => typeof route.params.slug === 'string' ? route.params.slug : '')
const isIndex = computed(() => !slug.value)
const activeLocale = computed<LocaleCode>(() => {
  if (isLocaleCode(route.query.lang)) return route.query.lang
  if (isLocaleCode(locale.value)) return locale.value
  return DEFAULT_LOCALE
})
const docsIndexPath = computed(() => localizedPublicPath('/docs', activeLocale.value))
const articlePath = (targetSlug: string) =>
  localizedPublicPath(`/docs/${encodeURIComponent(targetSlug)}`, activeLocale.value)

const initialCachedNav = publicCache?.peekDocsNavigation(activeLocale.value) ?? null
const initialNav = initialCachedNav ?? { categories: [], articles: [] }
const initialArticle = slug.value ? (publicCache?.peekDocsArticle(slug.value, activeLocale.value) ?? undefined) : undefined
const navigation = ref<DocNavigation>(initialNav)
const article = ref<DocPublication | undefined>(initialArticle)
const headings = ref<DocHeading[]>([])
const activeHeading = ref('')
const loading = ref(slug.value ? !initialArticle : !initialCachedNav)
const problem = ref('')
const refresh = ref(0)
const navigationOpen = ref(false)
const outlineOpen = ref(false)
const searchOpen = ref(false)
const themeStore = getActivePinia() ? useThemeStore() : null
const fallbackDark = ref(document.documentElement.classList.contains('dark'))
const isDark = computed(() => (themeStore ? themeStore.isDark : fallbackDark.value))
const logo = computed(() => sanitizeUrl(app.siteLogo, { allowRelative: true, allowDataUrl: true }) || '/logo.svg')
const loginPath = computed(() => ({ path: '/login', query: { redirect: route.fullPath } }))
const consolePath = computed(() => auth.isAdmin ? '/admin/dashboard' : '/dashboard')
const categoryName = computed(() => navigation.value.categories.find(item => item.id === article.value?.category_id)?.name)
const directoryGroups = computed(() => {
  const categoryIds = new Set(navigation.value.categories.map(category => category.id))
  const grouped = navigation.value.categories
    .map(category => ({
      key: `cat-${category.id}`,
      name: category.name,
      articles: navigation.value.articles.filter(item => item.category_id === category.id),
    }))
    .filter(group => group.articles.length > 0)
  const uncategorized = navigation.value.articles.filter(item => !categoryIds.has(item.category_id))
  if (uncategorized.length > 0) {
    grouped.push({ key: 'uncategorized', name: '', articles: uncategorized })
  }
  return grouped
})
const index = computed(() => navigation.value.articles.findIndex(item => item.id === article.value?.id))
const previous = computed(() => index.value > 0 ? navigation.value.articles[index.value - 1] : undefined)
const next = computed(() => index.value >= 0 ? navigation.value.articles[index.value + 1] : undefined)
const reload = () => { refresh.value++ }

function localeHtmlTag(code: string): string {
  return availableLocales.find(item => item.code === code)?.tag ?? code
}

function detectDocContentLocale(item: DocPublication | undefined): LocaleCode {
  if (!item) return DEFAULT_LOCALE
  if (isLocaleCode(item.locale)) return item.locale
  const sample = `${item.seo_title || item.title || ''}\n${item.markdown || item.description || ''}`
  return /\p{Script=Han}/u.test(sample) ? 'zh' : 'en'
}

const articleLocale = computed<LocaleCode | undefined>(() =>
  article.value ? detectDocContentLocale(article.value) : undefined,
)

const articleHtmlLang = computed(() =>
  articleLocale.value ? localeHtmlTag(articleLocale.value) : undefined,
)

function resolveDocPublishedLocales(current: DocPublication | undefined): LocaleCode[] {
  if (!current) return []
  const codes = new Set<LocaleCode>()
  for (const raw of current.available_locales ?? []) {
    if (isLocaleCode(raw)) codes.add(raw)
  }
  if (isLocaleCode(current.original_locale)) codes.add(current.original_locale)
  if (isLocaleCode(current.locale)) codes.add(current.locale)
  return availableLocales.flatMap(language => (codes.has(language.code) ? [language.code] : []))
}

function resolveDocDefaultLocale(
  originalLocale: string | undefined,
  publishedLocales: LocaleCode[],
): LocaleCode {
  if (publishedLocales.includes('en')) return 'en'
  if (isLocaleCode(originalLocale)) return originalLocale
  if (publishedLocales.length > 0) return publishedLocales[0]
  return DEFAULT_LOCALE
}

function docLocalePath(basePath: string, code: LocaleCode, defaultLocale: LocaleCode): string {
  return code === defaultLocale ? basePath : `${basePath}?lang=${encodeURIComponent(code)}`
}

const docLanguages = computed(() => {
  const current = article.value
  const publishedCodes = resolveDocPublishedLocales(current)
  if (!current || publishedCodes.length <= 1) return []
  const basePath = `/docs/${encodeURIComponent(current.slug || slug.value)}`
  const defaultLocale = resolveDocDefaultLocale(current.original_locale, publishedCodes)
  return availableLocales.flatMap(language =>
    publishedCodes.includes(language.code)
      ? [{
          code: language.code,
          tag: language.tag,
          name: language.name,
          path: docLocalePath(basePath, language.code, defaultLocale),
        }]
      : [],
  )
})

const languagePaths = computed<Partial<Record<LocaleCode, string>>>(() =>
  Object.fromEntries(docLanguages.value.map(language => [language.code, language.path])),
)

const alternateLanguages = computed(() => {
  if (docLanguages.value.length <= 1) return []
  const currentCode = articleLocale.value
  return docLanguages.value.filter(language => language.code !== currentCode)
})

watch(
  [slug, activeLocale, () => auth.isAuthenticated, () => auth.user?.id, refresh],
  async ([currentSlug, lang, isAuthed, userId, refreshCount], previousValues, cleanup) => {
    const controller = new AbortController()
    cleanup(() => controller.abort())
    const force = previousValues !== undefined && refreshCount !== previousValues[4]
    const viewerChanged =
      previousValues !== undefined && (isAuthed !== previousValues[2] || userId !== previousValues[3])
    const slugChanged = previousValues === undefined || currentSlug !== previousValues[0]

    // Keep existing sidebar navigation visible across slug/locale switches; only reset on auth viewer change.
    if (viewerChanged) {
      navigation.value = { categories: [], articles: [] }
    }

    problem.value = ''
    const cachedNav = !force && !viewerChanged ? (publicCache?.peekDocsNavigation(lang) ?? null) : null
    if (cachedNav) {
      navigation.value = cachedNav
    }

    const cachedArticle = !force && !viewerChanged && currentSlug
      ? (publicCache?.peekDocsArticle(currentSlug, lang) ?? null)
      : null

    if (!currentSlug) {
      article.value = undefined
      headings.value = []
      loading.value = !cachedNav && navigation.value.articles.length === 0
    } else if (cachedArticle) {
      article.value = cachedArticle
      headings.value = []
      loading.value = false
    } else if (slugChanged || viewerChanged || !article.value) {
      loading.value = true
      article.value = undefined
      headings.value = []
    }

    const fetchNav = () =>
      publicCache
        ? publicCache.getDocsNavigation(lang, {
            signal: controller.signal,
            force,
            onUpdate: (freshNav) => {
              if (!controller.signal.aborted && activeLocale.value === lang) navigation.value = freshNav
            },
          })
        : docsAPI.navigation(controller.signal, lang)

    const fetchArticle = (target: string) =>
      publicCache
        ? publicCache.getDocsArticle(target, lang, {
            signal: controller.signal,
            force,
            onUpdate: (freshArticle) => {
              if (!controller.signal.aborted && slug.value === target && activeLocale.value === lang) {
                article.value = freshArticle
              }
            },
          })
        : docsAPI.article(target, controller.signal, lang)

    try {
      if (currentSlug) {
        // Fetch sidebar navigation and article in parallel (no sequential waterfall!)
        const [navResult, articleResult] = await Promise.allSettled([
          fetchNav(),
          fetchArticle(currentSlug),
        ])
        if (controller.signal.aborted) return
        if (navResult.status === 'fulfilled') {
          navigation.value = navResult.value
        }
        if (articleResult.status === 'fulfilled') {
          article.value = articleResult.value
        } else {
          throw articleResult.reason
        }
      } else {
        const nav = await fetchNav()
        if (controller.signal.aborted) return
        navigation.value = nav
        article.value = undefined
      }
    } catch (error) {
      if (controller.signal.aborted) return
      const status = (error as { status?: number }).status
      problem.value = status === 404 ? 'docs.notFound' : status === 403 ? 'docs.unavailable' : 'docs.loadFailed'
      article.value = undefined
    } finally {
      if (!controller.signal.aborted) loading.value = false
    }
  },
  { immediate: true },
)

function headingHref(id: string) {
  return router.resolve({ path: route.path, query: route.query, hash: '#' + id }).href
}
function jumpTo(id: string) {
  outlineOpen.value = false
  if (route.hash === '#' + id) scrollToHeading(id)
  else void router.push({ path: route.path, query: route.query, hash: '#' + id })
}

watch([() => route.hash, headings, loading], async ([hash]) => {
  await nextTick()
  if (hash) {
    scrollToHeading(hash.slice(1))
    activeHeading.value = hash.slice(1)
  } else {
    trackHeading()
  }
}, { flush: 'post' })

function headingElement(id: string) {
  const escaped =
    typeof CSS !== 'undefined' && typeof CSS.escape === 'function'
      ? CSS.escape(`doc-${id}`)
      : `doc-${id}`.replace(/"/g, '\\"')
  return document.querySelector<HTMLElement>(`#docs-content .docs-markdown [id="${escaped}"]`)
}
function scrollToHeading(id: string) {
  headingElement(id)?.scrollIntoView()
}
function trackHeading() {
  let current = ''
  for (const heading of headings.value) {
    const node = headingElement(heading.id)
    if (node && node.getBoundingClientRect().top <= 135) current = heading.id
    else break
  }
  activeHeading.value = current
}

function toggleTheme() {
  if (themeStore) {
    themeStore.toggleDark()
    return
  }
  fallbackDark.value = !fallbackDark.value
  document.documentElement.classList.toggle('dark', fallbackDark.value)
  localStorage.setItem('theme', fallbackDark.value ? 'dark' : 'light')
}

watch(
  [article, loading, activeLocale, () => app.siteName, () => app.siteLogo, () => app.backendModeEnabled, () => route.fullPath],
  ([item, busy]) => {
    if (route.name !== 'DocsArticle') {
      document.documentElement.lang = localeHtmlTag(activeLocale.value)
      return
    }
    if (busy) return
    const isPublic = item?.visibility === 'public' && !app.backendModeEnabled && indexablePublicQuery(route.query)
    const siteName = app.siteName.trim() || 'Sub2API'
    const docLocale = isPublic ? detectDocContentLocale(item) : undefined
    document.documentElement.lang = localeHtmlTag(docLocale ?? activeLocale.value)
    const basePath = `/docs/${encodeURIComponent(item?.slug || slug.value)}`
    const publishedCodes = resolveDocPublishedLocales(item)
    const hasAlternates = isPublic && docLanguages.value.length > 1
    const defaultLocale = resolveDocDefaultLocale(item?.original_locale, publishedCodes)
    const canonicalPath = hasAlternates && docLocale
      ? docLocalePath(basePath, docLocale, defaultLocale)
      : basePath
    const alternates = hasAlternates
      ? [
          ...docLanguages.value.map(language => ({ lang: language.tag, path: language.path })),
          { lang: 'x-default', path: basePath },
        ]
      : undefined
    writePageHead({
      title: `${(isPublic && item.seo_title) || item?.title || t('docs.title')} · ${siteName}`,
      description: isPublic ? item.seo_description || item.description : undefined,
      siteName,
      siteLogo: app.siteLogo,
      path: canonicalPath,
      type: 'TechArticle',
      ...(docLocale ? { locale: docLocale } : {}),
      ...(alternates ? { alternates } : {}),
      noIndex: !isPublic,
    })
  },
  { immediate: true, flush: 'post' },
)

function onKey(event: KeyboardEvent) {
  if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k') {
    event.preventDefault()
    searchOpen.value = !searchOpen.value
  }
}

onMounted(() => {
  if (!app.publicSettingsLoaded) {
    void app.fetchPublicSettings()
  }
  window.addEventListener('keydown', onKey)
  window.addEventListener('scroll', trackHeading, { passive: true })
})
onUnmounted(() => {
  window.removeEventListener('keydown', onKey)
  window.removeEventListener('scroll', trackHeading)
  document.documentElement.lang = localeHtmlTag(locale.value)
})
</script>

<style scoped>
.docs-grid { grid-template-columns: minmax(0, 1fr); }
@media (min-width: 1024px) {
  .docs-grid { grid-template-columns: 225px minmax(0, 1fr); }
}
@media (min-width: 1280px) {
  .docs-grid { grid-template-columns: 225px minmax(0, 1fr) 205px; }
}
.docs-left, .docs-right { position: sticky; top: 4rem; align-self: start; max-height: calc(100dvh - 4rem); overflow-y: auto; padding-top: 2rem; padding-bottom: 2rem; }
.docs-left { min-height: calc(100dvh - 4rem); }
.docs-heading-link { display: block; padding: .36rem .4rem; font-size: .81rem; color: var(--ui-text-muted); overflow-wrap: anywhere; }
.docs-heading-link:hover, .docs-heading-link.is-active { color: var(--ui-text-highlighted); }
.docs-heading-link.is-active { font-weight: 600; color: var(--ui-primary); box-shadow: -2px 0 var(--ui-primary); }
.docs-neighbor { display: flex; min-width: 0; flex-direction: column; gap: .4rem; border: 1px solid var(--ui-border); border-radius: .75rem; background: var(--ui-bg); padding: .85rem 1rem; transition: background-color .15s, border-color .15s; }
.docs-neighbor:hover { border-color: var(--ui-border-accented); background: var(--ui-bg-elevated); }
.docs-neighbor span { display: flex; align-items: center; gap: .35rem; font-size: .75rem; color: var(--ui-text-muted); }
.docs-neighbor strong { font-size: .9rem; font-weight: 600; color: var(--ui-text-highlighted); overflow-wrap: anywhere; }
.docs-directory-card { display: flex; min-width: 0; flex-direction: column; justify-content: space-between; border: 1px solid var(--ui-border); border-radius: .85rem; padding: 1.05rem 1.15rem; background: var(--ui-bg); transition: border-color .15s, background-color .15s; }
.docs-directory-card:hover { border-color: var(--ui-primary); background: var(--ui-bg-muted); }
</style>
