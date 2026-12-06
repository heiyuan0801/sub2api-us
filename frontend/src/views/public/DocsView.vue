<template>
  <div class="docs-page min-h-screen bg-background text-foreground">
    <header class="sticky top-0 z-30 border-b border-border bg-background/95 backdrop-blur">
      <div class="mx-auto flex h-16 max-w-[1500px] items-center gap-2 px-4 sm:gap-4 sm:px-7">
        <RouterLink
          to="/home"
          class="flex min-w-0 items-center gap-2.5"
          :aria-label="app.siteName"
          @pointerenter="prefetchPath('/home')"
          @focus="prefetchPath('/home')"
        >
          <img :src="logo" alt="" class="size-8 shrink-0 rounded-lg object-contain" />
          <span class="hidden max-w-40 truncate text-sm font-semibold sm:inline">{{ app.siteName }}</span>
        </RouterLink>
        <span class="text-muted-foreground" aria-hidden="true">/</span>
        <RouterLink
          to="/docs"
          class="shrink-0 text-sm font-semibold"
          @pointerenter="prefetchPath('/docs')"
          @focus="prefetchPath('/docs')"
        >{{ t('docs.title') }}</RouterLink>
        <RouterLink
          :to="localizedPublicPath('/quickstart', locale)"
          class="hidden shrink-0 text-xs font-medium text-muted-foreground transition-colors hover:text-foreground md:inline"
          @pointerenter="prefetchPath(localizedPublicPath('/quickstart', locale))"
          @focus="prefetchPath(localizedPublicPath('/quickstart', locale))"
        >
          {{ t('publicPortal.nav.quickstart') }}
        </RouterLink>
        <RouterLink
          :to="localizedPublicPath('/blog', locale)"
          class="hidden shrink-0 text-xs font-medium text-muted-foreground transition-colors hover:text-foreground md:inline"
          @pointerenter="prefetchPath(localizedPublicPath('/blog', locale))"
          @focus="prefetchPath(localizedPublicPath('/blog', locale))"
        >
          {{ t('blog.title') }}
        </RouterLink>
        <RouterLink
          :to="localizedPublicPath('/status', locale)"
          class="hidden shrink-0 text-xs font-medium text-muted-foreground transition-colors hover:text-foreground md:inline"
          @pointerenter="prefetchPath(localizedPublicPath('/status', locale))"
          @focus="prefetchPath(localizedPublicPath('/status', locale))"
        >
          {{ t('publicPortal.nav.serviceStatus') }}
        </RouterLink>
        <RouterLink
          :to="localizedPublicPath('/support', locale)"
          class="hidden shrink-0 text-xs font-medium text-muted-foreground transition-colors hover:text-foreground md:inline"
          @pointerenter="prefetchPath(localizedPublicPath('/support', locale))"
          @focus="prefetchPath(localizedPublicPath('/support', locale))"
        >
          {{ t('publicPortal.nav.support') }}
        </RouterLink>
        <div class="ml-auto flex items-center gap-1 sm:gap-2">
          <Button variant="outline" size="sm" class="sm:w-52 sm:justify-start" @click="searchOpen = true" :aria-label="t('docs.search')">
            <Search />
            <span class="hidden text-muted-foreground sm:inline">{{ t('docs.search') }}</span>
            <kbd class="ml-auto hidden rounded border px-1.5 text-[10px] text-muted-foreground sm:inline">⌘/Ctrl K</kbd>
          </Button>
          <LocaleSwitcher compact />
          <Button variant="ghost" size="icon-sm" :aria-label="t(isDark ? 'nav.lightMode' : 'nav.darkMode')" @click="toggleTheme">
            <Sun v-if="isDark" /><Moon v-else />
          </Button>
          <Button as-child variant="ghost" size="sm">
            <RouterLink :to="auth.isAuthenticated ? consolePath : loginPath">
              {{ t(auth.isAuthenticated ? 'docs.console' : 'home.login') }} <ArrowUpRight />
            </RouterLink>
          </Button>
        </div>
      </div>
      <div class="mx-auto flex max-w-[1500px] items-center justify-between gap-2 border-t border-border px-4 py-1.5 xl:hidden">
        <Button variant="ghost" size="sm" class="lg:hidden" @click="navigationOpen = true"><Menu /> {{ t('docs.categories') }}</Button>
        <Button v-if="headings.length" variant="ghost" size="sm" class="ml-auto" @click="outlineOpen = true"><ListTree /> {{ t('docs.onThisPage') }}</Button>
      </div>
    </header>

    <div class="docs-grid mx-auto grid max-w-[1500px] px-4 sm:px-7">
      <aside class="docs-left hidden border-r border-border pr-5 lg:block" :aria-label="t('docs.categories')">
        <DocsNavigation :navigation="navigation" :active="article?.slug" />
      </aside>

      <main id="docs-content" class="mx-auto w-full min-w-0 max-w-[800px] py-8 md:py-12 lg:px-10 2xl:px-14">
        <section v-if="loading" class="space-y-4" aria-busy="true">
          <div class="h-4 w-28 animate-pulse rounded bg-muted"></div><div class="h-11 w-4/5 animate-pulse rounded bg-muted"></div>
          <div class="h-4 w-3/5 animate-pulse rounded bg-muted"></div>
        </section>
        <section v-else-if="problem || !article" class="rounded-xl border border-border p-6 sm:p-8">
          <BookOpen class="mb-4 size-6 text-muted-foreground" />
          <h1 class="text-xl font-semibold">{{ t(problem || 'docs.empty') }}</h1>
          <div class="mt-5 flex flex-wrap gap-2">
            <Button v-if="problem === 'docs.loadFailed'" variant="outline" @click="reload">{{ t('docs.retry') }}</Button>
            <Button as-child variant="outline"><RouterLink :to="localizedPublicPath('/quickstart', locale)">{{ t('publicPortal.nav.quickstart') }}</RouterLink></Button>
            <Button v-if="!auth.isAuthenticated" as-child><RouterLink :to="loginPath">{{ t('home.login') }}</RouterLink></Button>
            <Button v-if="slug" as-child variant="outline"><RouterLink to="/docs">{{ t('docs.back') }}</RouterLink></Button>
          </div>
        </section>
        <article v-else>
          <div class="flex items-center gap-2 text-xs font-medium text-muted-foreground">
            <BookOpen class="size-3.5" aria-hidden="true" />
            <span>{{ categoryName }}</span>
            <span v-if="article.visibility === 'authenticated'" class="inline-flex items-center gap-1 rounded-full border border-border px-2 py-0.5"><LockKeyhole class="size-3" />{{ t('docs.authenticated') }}</span>
          </div>
          <h1 class="mt-4 text-[2rem] font-semibold leading-tight tracking-tight sm:text-[2.65rem]">{{ article.title }}</h1>
          <p v-if="article.description" class="mt-4 text-base leading-7 text-muted-foreground">{{ article.description }}</p>
          <div class="my-7 border-t border-border"></div>
          <DocsMarkdown :key="article.id" :markdown="article.markdown" @headings="headings = $event" />
          <nav v-if="previous || next" :aria-label="t('docs.more')" class="mt-12 grid gap-3 sm:grid-cols-2">
            <RouterLink
              v-if="previous"
              :to="articleRoute(previous.slug)"
              class="docs-neighbor"
              @pointerenter="prefetchPath(`/docs/${previous.slug}`)"
              @focus="prefetchPath(`/docs/${previous.slug}`)"
            >
              <span><ArrowLeft class="size-3.5" />{{ t('docs.previous') }}</span>
              <strong>{{ previous.title }}</strong>
            </RouterLink>
            <RouterLink
              v-if="next"
              :to="articleRoute(next.slug)"
              class="docs-neighbor sm:col-start-2 sm:text-right"
              @pointerenter="prefetchPath(`/docs/${next.slug}`)"
              @focus="prefetchPath(`/docs/${next.slug}`)"
            >
              <span class="sm:justify-end">{{ t('docs.next') }}<ArrowRight class="size-3.5" /></span>
              <strong>{{ next.title }}</strong>
            </RouterLink>
          </nav>
        </article>
      </main>

      <aside class="docs-right hidden pl-5 xl:block" :aria-label="t('docs.onThisPage')">
        <template v-if="headings.length">
          <h2 class="mb-3 flex items-center gap-2 text-sm font-semibold"><ListTree class="size-4" /> {{ t('docs.onThisPage') }}</h2>
          <nav class="border-l border-border">
            <a v-for="heading in headings" :key="heading.id" :href="headingHref(heading.id)" :aria-current="activeHeading === heading.id ? 'location' : undefined"
              :class="['docs-heading-link', { 'is-active': activeHeading === heading.id }]" :style="{ paddingInlineStart: `${12 + Math.max(0, heading.level - 2) * 10}px` }"
              @click.prevent="jumpTo(heading.id)">{{ heading.text }}</a>
          </nav>
        </template>
      </aside>
    </div>

    <ADrawer
      v-model:visible="navigationOpen"
      placement="left"
      :width="300"
      :title="t('docs.categories')"
      :footer="false"
      :unmount-on-close="true"
    >
      <DocsNavigation :navigation="navigation" :active="article?.slug" @navigate="navigationOpen = false" />
    </ADrawer>
    <ADrawer
      v-model:visible="outlineOpen"
      placement="right"
      :width="280"
      :title="t('docs.onThisPage')"
      :footer="false"
      :unmount-on-close="true"
    >
      <nav>
        <a v-for="heading in headings" :key="heading.id" :href="headingHref(heading.id)" class="docs-heading-link"
          :style="{ paddingInlineStart: `${Math.max(0, heading.level - 2) * 12}px` }" @click.prevent="jumpTo(heading.id)">{{ heading.text }}</a>
      </nav>
    </ADrawer>
    <DocsSearch :open="searchOpen" @close="searchOpen = false" />
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { getActivePinia } from 'pinia'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import ADrawer from '@arco-design/web-vue/es/drawer'
import '@arco-design/web-vue/es/drawer/style/css.js'
import { ArrowLeft, ArrowRight, ArrowUpRight, BookOpen, ListTree, LockKeyhole, Menu, Moon, Search, Sun } from '@lucide/vue'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useThemeStore } from '@/stores/theme'
import { useOptionalPublicCacheStore } from '@/stores/publicCache'
import { prefetchPath } from '@/composables/useRoutePrefetch'
import { Button } from '@/components/ui/button'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import { indexablePublicQuery, writePageHead } from '@/utils/publicSeo'
import { localizedPublicPath } from '@/i18n/localeConfig'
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
const initialNav = publicCache?.peekDocsNavigation(locale.value) ?? { categories: [], articles: [] }
const initialTargetSlug = slug.value || initialNav.articles[0]?.slug || ''
const initialArticle = initialTargetSlug ? (publicCache?.peekDocsArticle(initialTargetSlug, locale.value) ?? undefined) : undefined
const navigation = ref<DocNavigation>(initialNav)
const article = ref<DocPublication | undefined>(initialArticle)
const headings = ref<DocHeading[]>([])
const activeHeading = ref('')
const loading = ref(!initialArticle)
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
const index = computed(() => navigation.value.articles.findIndex(item => item.id === article.value?.id))
const previous = computed(() => index.value > 0 ? navigation.value.articles[index.value - 1] : undefined)
const next = computed(() => index.value >= 0 ? navigation.value.articles[index.value + 1] : undefined)
const articleRoute = (slug: string) => ({ name: 'DocsArticle', params: { slug } })
const reload = () => { refresh.value++ }

watch([slug, () => auth.isAuthenticated, () => auth.user?.id, refresh], async ([currentSlug, isAuthed, userId, refreshCount], previous, cleanup) => {
  const controller = new AbortController()
  cleanup(() => controller.abort())
  const force = previous !== undefined && refreshCount !== previous[3]
  const viewerChanged = previous !== undefined && (isAuthed !== previous[1] || userId !== previous[2])

  // Keep existing sidebar navigation visible across slug switches; only reset on auth viewer change.
  if (viewerChanged) {
    navigation.value = { categories: [], articles: [] }
  }

  problem.value = ''
  const activeLocale = locale.value
  const cachedNav = !force && !viewerChanged ? (publicCache?.peekDocsNavigation(activeLocale) ?? null) : null
  if (cachedNav) {
    navigation.value = cachedNav
  }

  const resolvedSlug = currentSlug || cachedNav?.articles[0]?.slug || navigation.value.articles[0]?.slug || ''
  const cachedArticle = !force && !viewerChanged && resolvedSlug
    ? (publicCache?.peekDocsArticle(resolvedSlug, activeLocale) ?? null)
    : null

  if (cachedArticle) {
    article.value = cachedArticle
    headings.value = []
    loading.value = false
  } else {
    loading.value = true
    article.value = undefined
    headings.value = []
  }

  const fetchNav = () =>
    publicCache
      ? publicCache.getDocsNavigation(activeLocale, {
          signal: controller.signal,
          force,
          onUpdate: (freshNav) => {
            if (!controller.signal.aborted) navigation.value = freshNav
          },
        })
      : docsAPI.navigation(controller.signal)

  const fetchArticle = (target: string) =>
    publicCache
      ? publicCache.getDocsArticle(target, activeLocale, {
          signal: controller.signal,
          force,
          onUpdate: (freshArticle) => {
            if (
              !controller.signal.aborted &&
              (slug.value === target || (!slug.value && navigation.value.articles[0]?.slug === target))
            ) {
              article.value = freshArticle
            }
          },
        })
      : docsAPI.article(target, controller.signal)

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
      const target = nav.articles[0]?.slug
      if (target) {
        const result = await fetchArticle(target)
        if (!controller.signal.aborted) article.value = result
      }
    }
  } catch (error) {
    if (controller.signal.aborted) return
    const status = (error as { status?: number }).status
    problem.value = status === 404 ? 'docs.notFound' : status === 403 ? 'docs.unavailable' : 'docs.loadFailed'
    article.value = undefined
  } finally {
    if (!controller.signal.aborted) loading.value = false
  }
}, { immediate: true })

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
  return document.querySelector<HTMLElement>(`#docs-content .docs-markdown [id="${CSS.escape('doc-' + id)}"]`)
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
  if (fallbackDark.value) document.body.setAttribute('arco-theme', 'dark')
  else document.body.removeAttribute('arco-theme')
  localStorage.setItem('theme', fallbackDark.value ? 'dark' : 'light')
}

watch([article, loading, locale, () => app.siteName, () => app.siteLogo, () => app.backendModeEnabled, () => route.fullPath], ([item, busy]) => {
  if (route.name !== 'DocsArticle' || busy) return
  const isPublic = item?.visibility === 'public' && !app.backendModeEnabled && indexablePublicQuery(route.query)
  const siteName = app.siteName.trim() || 'Sub2API'
  writePageHead({
    title: `${(isPublic && item.seo_title) || item?.title || t('docs.title')} · ${siteName}`,
    description: isPublic ? item.seo_description || item.description : undefined,
    siteName,
    siteLogo: app.siteLogo,
    path: `/docs/${slug.value}`,
    type: 'TechArticle',
    noIndex: !isPublic,
  })
}, { immediate: true, flush: 'post' })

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
.docs-heading-link { display: block; padding: .36rem .4rem; font-size: .81rem; color: hsl(var(--muted-foreground)); overflow-wrap: anywhere; }
.docs-heading-link:hover, .docs-heading-link.is-active { color: hsl(var(--foreground)); }
.docs-heading-link.is-active { font-weight: 600; color: hsl(var(--primary)); box-shadow: -2px 0 hsl(var(--primary)); }
.docs-neighbor { display: flex; min-width: 0; flex-direction: column; gap: .4rem; border: 1px solid hsl(var(--border)); border-radius: .75rem; padding: .85rem 1rem; transition: background .15s; }
.docs-neighbor:hover { background: hsl(var(--muted)); }
.docs-neighbor span { display: flex; align-items: center; gap: .35rem; font-size: .75rem; color: hsl(var(--muted-foreground)); }
.docs-neighbor strong { font-size: .9rem; font-weight: 600; overflow-wrap: anywhere; }
</style>
