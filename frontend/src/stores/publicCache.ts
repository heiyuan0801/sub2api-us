/**
 * Shared Pinia SWR cache for public catalog, docs, and blog endpoints.
 *
 * Guarantees:
 * - Viewer isolation: auth-scoped payloads (model plaza, docs) are keyed by
 *   viewer identity (`authStore.user?.id || 'anon'`) and automatically invalidated
 *   (with active fetches aborted) whenever the signed-in user changes.
 * - Stale-While-Revalidate (SWR): fresh entries return immediately with zero
 *   network I/O; stale entries return immediately while silently revalidating.
 * - In-flight Promise deduplication: concurrent callers (e.g. hover prefetch +
 *   route mount) share a single network request while honoring per-caller aborts.
 * - Memory bounded: every bucket enforces an LRU cap.
 */

import { defineStore, getActivePinia } from 'pinia'
import { watch } from 'vue'
import {
  getModelPlaza as fetchModelPlazaApi,
  getPublicGroups as fetchPublicGroupsApi,
  type ModelPlazaResponse,
  type PublicGroupsResponse,
} from '@/api/modelPlaza'
import { docsAPI, type DocNavigation, type DocPublication } from '@/api/docs'
import {
  blogAPI,
  BLOG_PUBLIC_PAGE_SIZE,
  type BlogPage,
  type BlogPublication,
  type BlogSummary,
} from '@/api/blog'
import { useAuthStore } from '@/stores/auth'
import { getLocale } from '@/i18n'

export const MODEL_PLAZA_FRESH_TTL_MS = 45_000
export const MODEL_PLAZA_SWR_TTL_MS = 5 * 60_000
export const PUBLIC_GROUPS_FRESH_TTL_MS = 45_000
export const PUBLIC_GROUPS_SWR_TTL_MS = 5 * 60_000
export const DOCS_FRESH_TTL_MS = 60_000
export const DOCS_SWR_TTL_MS = 5 * 60_000
export const BLOG_FRESH_TTL_MS = 60_000
export const BLOG_SWR_TTL_MS = 5 * 60_000

const MAX_MODEL_PLAZA_ENTRIES = 8
const MAX_PUBLIC_GROUPS_ENTRIES = 8
const MAX_DOCS_NAV_ENTRIES = 8
const MAX_DOCS_ARTICLE_ENTRIES = 40
const MAX_BLOG_LIST_ENTRIES = 20
const MAX_BLOG_ARTICLE_ENTRIES = 30

export type PublicCacheScope = 'all' | 'modelPlaza' | 'publicGroups' | 'docs' | 'blog'

export interface SwrRequestOptions<T> {
  signal?: AbortSignal
  force?: boolean
  locale?: string
  onUpdate?: (data: T) => void
}

interface CacheEntry<T> {
  data: T
  updatedAt: number
}

interface InflightEntry<T> {
  promise: Promise<T>
  controller: AbortController
  epoch: number
}

function createAbortError(): Error {
  const err = new Error('The operation was aborted.')
  err.name = 'AbortError'
  return err
}

function raceWithSignal<T>(promise: Promise<T>, signal?: AbortSignal): Promise<T> {
  if (!signal) return promise
  if (signal.aborted) return Promise.reject(createAbortError())

  return new Promise<T>((resolve, reject) => {
    const onAbort = () => {
      reject(createAbortError())
    }
    signal.addEventListener('abort', onAbort, { once: true })
    promise.then(
      (value) => {
        signal.removeEventListener('abort', onAbort)
        resolve(value)
      },
      (error) => {
        signal.removeEventListener('abort', onAbort)
        reject(error)
      },
    )
  })
}

function setBounded<T>(
  map: Map<string, CacheEntry<T>>,
  key: string,
  entry: CacheEntry<T>,
  maxEntries: number,
): void {
  if (map.has(key)) {
    map.delete(key)
  }
  map.set(key, entry)
  while (map.size > maxEntries) {
    const oldestKey = map.keys().next().value
    if (oldestKey === undefined) break
    map.delete(oldestKey)
  }
}

interface SwrBucket<T> {
  peek(key: string): T | null
  get(
    key: string,
    fetcher: (signal: AbortSignal) => Promise<T>,
    options?: {
      signal?: AbortSignal
      force?: boolean
      onUpdate?: (data: T) => void
    },
  ): Promise<T>
  prefetch(key: string, fetcher: (signal: AbortSignal) => Promise<T>): Promise<void>
  clear(): void
  size(): number
}

function createSwrBucket<T>(freshMs: number, staleMs: number, maxEntries: number): SwrBucket<T> {
  const cache = new Map<string, CacheEntry<T>>()
  const inflight = new Map<string, InflightEntry<T>>()
  let epoch = 0

  function startFetch(key: string, fetcher: (signal: AbortSignal) => Promise<T>): Promise<T> {
    const existing = inflight.get(key)
    if (existing && existing.epoch === epoch && !existing.controller.signal.aborted) {
      return existing.promise
    }

    const controller = new AbortController()
    const requestEpoch = epoch
    const promise = fetcher(controller.signal)
      .then((data) => {
        if (requestEpoch === epoch && !controller.signal.aborted) {
          setBounded(cache, key, { data, updatedAt: Date.now() }, maxEntries)
        }
        return data
      })
      .finally(() => {
        const current = inflight.get(key)
        if (current && current.promise === promise) {
          inflight.delete(key)
        }
      })

    inflight.set(key, { promise, controller, epoch: requestEpoch })
    return promise
  }

  function peek(key: string): T | null {
    const entry = cache.get(key)
    if (!entry) return null
    const age = Date.now() - entry.updatedAt
    if (age > staleMs) {
      cache.delete(key)
      return null
    }
    // Refresh recency for LRU ordering
    cache.delete(key)
    cache.set(key, entry)
    return entry.data
  }

  function get(
    key: string,
    fetcher: (signal: AbortSignal) => Promise<T>,
    options?: {
      signal?: AbortSignal
      force?: boolean
      onUpdate?: (data: T) => void
    },
  ): Promise<T> {
    if (options?.signal?.aborted) {
      return Promise.reject(createAbortError())
    }

    const entry = cache.get(key)
    if (!options?.force && entry) {
      const age = Date.now() - entry.updatedAt
      if (age <= freshMs) {
        cache.delete(key)
        cache.set(key, entry)
        return Promise.resolve(entry.data)
      }
      if (age <= staleMs) {
        cache.delete(key)
        cache.set(key, entry)
        const requestEpoch = epoch
        void startFetch(key, fetcher)
          .then((fresh) => {
            if (requestEpoch === epoch && !options?.signal?.aborted) {
              options?.onUpdate?.(fresh)
            }
          })
          .catch(() => {
            // Silent background SWR failure; keep serving stale snapshot until expiry.
          })
        return Promise.resolve(entry.data)
      }
      cache.delete(key)
    }

    const shared = startFetch(key, fetcher)
    return raceWithSignal(shared, options?.signal)
  }

  function prefetch(key: string, fetcher: (signal: AbortSignal) => Promise<T>): Promise<void> {
    const entry = cache.get(key)
    if (entry && Date.now() - entry.updatedAt <= freshMs) {
      return Promise.resolve()
    }
    return startFetch(key, fetcher).then(
      () => undefined,
      () => undefined,
    )
  }

  function clear(): void {
    epoch++
    for (const entry of inflight.values()) {
      entry.controller.abort()
    }
    inflight.clear()
    cache.clear()
  }

  function size(): number {
    return cache.size
  }

  return { peek, get, prefetch, clear, size }
}

export const usePublicCacheStore = defineStore('publicCache', () => {
  const authStore = useAuthStore()

  const modelPlazaBucket = createSwrBucket<ModelPlazaResponse>(
    MODEL_PLAZA_FRESH_TTL_MS,
    MODEL_PLAZA_SWR_TTL_MS,
    MAX_MODEL_PLAZA_ENTRIES,
  )
  const publicGroupsBucket = createSwrBucket<PublicGroupsResponse>(
    PUBLIC_GROUPS_FRESH_TTL_MS,
    PUBLIC_GROUPS_SWR_TTL_MS,
    MAX_PUBLIC_GROUPS_ENTRIES,
  )
  const docsNavBucket = createSwrBucket<DocNavigation>(
    DOCS_FRESH_TTL_MS,
    DOCS_SWR_TTL_MS,
    MAX_DOCS_NAV_ENTRIES,
  )
  const docsArticleBucket = createSwrBucket<DocPublication>(
    DOCS_FRESH_TTL_MS,
    DOCS_SWR_TTL_MS,
    MAX_DOCS_ARTICLE_ENTRIES,
  )
  const blogPostsBucket = createSwrBucket<BlogPage<BlogSummary>>(
    BLOG_FRESH_TTL_MS,
    BLOG_SWR_TTL_MS,
    MAX_BLOG_LIST_ENTRIES,
  )
  const blogArticleBucket = createSwrBucket<BlogPublication>(
    BLOG_FRESH_TTL_MS,
    BLOG_SWR_TTL_MS,
    MAX_BLOG_ARTICLE_ENTRIES,
  )

  function getViewerKey(): string {
    const userId = authStore.user?.id
    if (userId != null && userId !== 0) {
      return String(userId)
    }
    return authStore.isAuthenticated ? 'auth' : 'anon'
  }

  function currentViewerSignature(): string {
    return `${authStore.isAuthenticated ? '1' : '0'}:${authStore.user?.id ?? ''}`
  }

  let lastViewerSignature = currentViewerSignature()

  function invalidate(scope: PublicCacheScope = 'all'): void {
    if (scope === 'all' || scope === 'modelPlaza') {
      modelPlazaBucket.clear()
    }
    if (scope === 'all' || scope === 'publicGroups') {
      publicGroupsBucket.clear()
    }
    if (scope === 'all' || scope === 'docs') {
      docsNavBucket.clear()
      docsArticleBucket.clear()
    }
    if (scope === 'all' || scope === 'blog') {
      blogPostsBucket.clear()
      blogArticleBucket.clear()
    }
  }

  function syncViewerIsolation(): void {
    const nextSignature = currentViewerSignature()
    if (nextSignature !== lastViewerSignature) {
      lastViewerSignature = nextSignature
      invalidate('all')
    }
  }

  watch(
    () => [authStore.isAuthenticated, authStore.user?.id ?? null],
    () => {
      syncViewerIsolation()
    },
    { flush: 'sync' },
  )

  function resolveLocale(locale?: string): string {
    return locale && locale.trim() ? locale.trim() : getLocale()
  }

  function modelPlazaKey(locale?: string): string {
    return `${getViewerKey()}:${resolveLocale(locale)}`
  }

  function publicGroupsKey(locale?: string): string {
    return `${getViewerKey()}:${resolveLocale(locale)}`
  }

  function docsNavKey(locale?: string): string {
    return `${getViewerKey()}:${resolveLocale(locale)}`
  }

  function docsArticleKey(slug: string, locale?: string): string {
    return `${getViewerKey()}:${resolveLocale(locale)}:${slug}`
  }

  function blogPostsKey(page: number, pageSize: number, locale?: string): string {
    return `${page}:${pageSize}:${resolveLocale(locale)}`
  }

  // ==================== Model Plaza ====================

  function peekModelPlaza(locale?: string): ModelPlazaResponse | null {
    syncViewerIsolation()
    return modelPlazaBucket.peek(modelPlazaKey(locale))
  }

  function getModelPlaza(opts?: SwrRequestOptions<ModelPlazaResponse>): Promise<ModelPlazaResponse> {
    syncViewerIsolation()
    const key = modelPlazaKey(opts?.locale)
    return modelPlazaBucket.get(
      key,
      (signal) => fetchModelPlazaApi({ signal }),
      {
        signal: opts?.signal,
        force: opts?.force,
        onUpdate: opts?.onUpdate,
      },
    )
  }

  function prefetchModelPlaza(locale?: string): Promise<void> {
    syncViewerIsolation()
    const key = modelPlazaKey(locale)
    return modelPlazaBucket.prefetch(key, (signal) => fetchModelPlazaApi({ signal }))
  }

  // ==================== Public Groups ====================

  function peekPublicGroups(locale?: string): PublicGroupsResponse | null {
    syncViewerIsolation()
    return publicGroupsBucket.peek(publicGroupsKey(locale))
  }

  function getPublicGroups(opts?: SwrRequestOptions<PublicGroupsResponse>): Promise<PublicGroupsResponse> {
    syncViewerIsolation()
    const key = publicGroupsKey(opts?.locale)
    return publicGroupsBucket.get(
      key,
      (signal) => fetchPublicGroupsApi({ signal }),
      {
        signal: opts?.signal,
        force: opts?.force,
        onUpdate: opts?.onUpdate,
      },
    )
  }

  function prefetchPublicGroups(locale?: string): Promise<void> {
    syncViewerIsolation()
    const key = publicGroupsKey(locale)
    return publicGroupsBucket.prefetch(key, (signal) => fetchPublicGroupsApi({ signal }))
  }

  // ==================== Docs ====================

  function peekDocsNavigation(locale?: string): DocNavigation | null {
    syncViewerIsolation()
    return docsNavBucket.peek(docsNavKey(locale))
  }

  function getDocsNavigation(
    locale?: string,
    opts?: Omit<SwrRequestOptions<DocNavigation>, 'locale'>,
  ): Promise<DocNavigation> {
    syncViewerIsolation()
    const resolvedLocale = resolveLocale(locale)
    const key = docsNavKey(resolvedLocale)
    return docsNavBucket.get(key, (signal) => docsAPI.navigation(signal, resolvedLocale), opts)
  }

  function prefetchDocsNav(locale?: string): Promise<void> {
    syncViewerIsolation()
    const resolvedLocale = resolveLocale(locale)
    const key = docsNavKey(resolvedLocale)
    return docsNavBucket.prefetch(key, (signal) => docsAPI.navigation(signal, resolvedLocale))
  }

  function peekDocsArticle(slug: string, locale?: string): DocPublication | null {
    syncViewerIsolation()
    if (!slug) return null
    return docsArticleBucket.peek(docsArticleKey(slug, locale))
  }

  function getDocsArticle(
    slug: string,
    locale?: string,
    opts?: Omit<SwrRequestOptions<DocPublication>, 'locale'>,
  ): Promise<DocPublication> {
    syncViewerIsolation()
    const resolvedLocale = resolveLocale(locale)
    const key = docsArticleKey(slug, resolvedLocale)
    return docsArticleBucket.get(key, (signal) => docsAPI.article(slug, signal, resolvedLocale), opts)
  }

  function prefetchDocsArticle(slug: string, locale?: string): Promise<void> {
    syncViewerIsolation()
    if (!slug) return Promise.resolve()
    const resolvedLocale = resolveLocale(locale)
    const key = docsArticleKey(slug, resolvedLocale)
    return docsArticleBucket.prefetch(key, (signal) => docsAPI.article(slug, signal, resolvedLocale))
  }

  // ==================== Blog ====================

  function peekBlogPosts(
    page = 1,
    pageSize = BLOG_PUBLIC_PAGE_SIZE,
    locale?: string,
  ): BlogPage<BlogSummary> | null {
    syncViewerIsolation()
    return blogPostsBucket.peek(blogPostsKey(page, pageSize, locale))
  }

  function getBlogPosts(
    page = 1,
    pageSize = BLOG_PUBLIC_PAGE_SIZE,
    locale?: string,
    opts?: Omit<SwrRequestOptions<BlogPage<BlogSummary>>, 'locale'>,
  ): Promise<BlogPage<BlogSummary>> {
    syncViewerIsolation()
    const resolvedLocale = resolveLocale(locale)
    const key = blogPostsKey(page, pageSize, resolvedLocale)
    return blogPostsBucket.get(
      key,
      (signal) => blogAPI.publicPosts(page, pageSize, signal, resolvedLocale),
      opts,
    )
  }

  function prefetchBlogIndex(
    locale?: string,
    page = 1,
    pageSize = BLOG_PUBLIC_PAGE_SIZE,
  ): Promise<void> {
    syncViewerIsolation()
    const resolvedLocale = resolveLocale(locale)
    const key = blogPostsKey(page, pageSize, resolvedLocale)
    return blogPostsBucket.prefetch(key, (signal) =>
      blogAPI.publicPosts(page, pageSize, signal, resolvedLocale),
    )
  }

  function peekBlogArticle(slug: string): BlogPublication | null {
    syncViewerIsolation()
    if (!slug) return null
    return blogArticleBucket.peek(slug)
  }

  function getBlogArticle(
    slug: string,
    opts?: Omit<SwrRequestOptions<BlogPublication>, 'locale'>,
  ): Promise<BlogPublication> {
    syncViewerIsolation()
    return blogArticleBucket.get(slug, (signal) => blogAPI.publication(slug, signal), opts)
  }

  function prefetchBlogArticle(slug: string): Promise<void> {
    syncViewerIsolation()
    if (!slug) return Promise.resolve()
    return blogArticleBucket.prefetch(slug, (signal) => blogAPI.publication(slug, signal))
  }

  return {
    getViewerKey,
    invalidate,
    peekModelPlaza,
    getModelPlaza,
    prefetchModelPlaza,
    peekPublicGroups,
    getPublicGroups,
    prefetchPublicGroups,
    peekDocsNavigation,
    getDocsNavigation,
    prefetchDocsNav,
    peekDocsArticle,
    getDocsArticle,
    prefetchDocsArticle,
    peekBlogPosts,
    getBlogPosts,
    prefetchBlogIndex,
    peekBlogArticle,
    getBlogArticle,
    prefetchBlogArticle,
  }
})

/**
 * Safe helper for views and composables that may be mounted in isolated unit
 * tests without an active (or real) Pinia instance.
 */
export function useOptionalPublicCacheStore(): ReturnType<typeof usePublicCacheStore> | null {
  const activePinia = getActivePinia() as { _s?: Map<string, unknown> } | undefined
  if (!activePinia || !(activePinia._s instanceof Map)) {
    return null
  }
  try {
    return usePublicCacheStore()
  } catch {
    return null
  }
}
