import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { reactive } from 'vue'
import type { ModelPlazaResponse, PublicGroupsResponse } from '@/api/modelPlaza'
import type { DocNavigation, DocPublication } from '@/api/docs'
import type { BlogPage, BlogPublication, BlogSummary } from '@/api/blog'

const mocks = vi.hoisted(() => ({
  getModelPlaza: vi.fn(),
  getPublicGroups: vi.fn(),
  docsNavigation: vi.fn(),
  docsArticle: vi.fn(),
  blogPublicPosts: vi.fn(),
  blogPublication: vi.fn(),
  locale: 'en',
}))

const authState = reactive({
  isAuthenticated: false,
  user: null as { id: number; email?: string } | null,
})

vi.mock('@/api/modelPlaza', () => ({
  getModelPlaza: mocks.getModelPlaza,
  getPublicGroups: mocks.getPublicGroups,
}))

vi.mock('@/api/docs', () => ({
  docsAPI: {
    navigation: mocks.docsNavigation,
    article: mocks.docsArticle,
  },
}))

vi.mock('@/api/blog', () => ({
  BLOG_PUBLIC_PAGE_SIZE: 12,
  blogAPI: {
    publicPosts: mocks.blogPublicPosts,
    publication: mocks.blogPublication,
  },
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => authState,
}))

vi.mock('@/i18n', () => ({
  getLocale: () => mocks.locale,
}))

import {
  MODEL_PLAZA_FRESH_TTL_MS,
  MODEL_PLAZA_SWR_TTL_MS,
  PUBLIC_GROUPS_FRESH_TTL_MS,
  usePublicCacheStore,
} from '../publicCache'

function createDeferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

function makePlaza(tag: string): ModelPlazaResponse {
  return {
    description: tag,
    groups: [],
    latest_models: [{ name: `model-${tag}`, platform: 'openai', first_listed_at: '2026-01-01T00:00:00Z' }],
  }
}

function makePublicGroups(name: string, rate: number, userRate?: number): PublicGroupsResponse {
  return {
    groups: [
      {
        id: 1,
        name,
        description: '',
        platform: 'anthropic',
        subscription_type: 'standard',
        rate_multiplier: rate,
        ...(userRate !== undefined ? { user_rate_multiplier: userRate } : {}),
        peak_rate_enabled: false,
        peak_start: '',
        peak_end: '',
        peak_rate_multiplier: 1,
        is_exclusive: false,
        image_rate_independent: false,
        image_rate_multiplier: 1,
        video_rate_independent: false,
        video_rate_multiplier: 1,
        long_context_pricing_enabled: true,
        models: [],
      },
    ],
  }
}

function makeDocNav(title: string): DocNavigation {
  return {
    categories: [{ id: 1, name: 'Guides' }],
    articles: [{ id: 1, category_id: 1, slug: 'intro', title, description: '', visibility: 'public' }],
  }
}

function makeDocArticle(slug: string, title: string): DocPublication {
  return {
    id: 1,
    category_id: 1,
    slug,
    title,
    description: '',
    visibility: 'public',
    markdown: `# ${title}`,
    seo_title: title,
    seo_description: '',
    published_at: '2026-01-01T00:00:00Z',
  }
}

function makeBlogPage(page: number, title: string): BlogPage<BlogSummary> {
  return {
    items: [
      {
        id: page,
        slug: `post-${page}`,
        title,
        description: 'Summary',
        published_at: '2026-01-01T00:00:00Z',
      },
    ],
    total: 24,
    page,
    page_size: 12,
  }
}

function makeBlogArticle(slug: string, title: string): BlogPublication {
  return {
    id: 10,
    slug,
    title,
    description: 'Article summary',
    published_at: '2026-01-01T00:00:00Z',
    markdown: `# ${title}`,
  }
}

describe('usePublicCacheStore', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-12-06T12:00:00Z'))
    vi.clearAllMocks()
    mocks.locale = 'en'
    authState.isAuthenticated = false
    authState.user = null
    setActivePinia(createPinia())
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('returns fresh Model Plaza cache immediately without extra network calls and revalidates silently when stale (SWR)', async () => {
    const store = usePublicCacheStore()
    const v1 = makePlaza('v1')
    const v2 = makePlaza('v2')
    const v3 = makePlaza('v3')

    mocks.getModelPlaza.mockResolvedValueOnce(v1)
    const first = await store.getModelPlaza({ locale: 'en' })
    expect(first).toEqual(v1)
    expect(store.peekModelPlaza('en')).toEqual(v1)
    expect(mocks.getModelPlaza).toHaveBeenCalledTimes(1)

    // Still within 45s fresh TTL -> instant hit, zero network calls
    vi.advanceTimersByTime(MODEL_PLAZA_FRESH_TTL_MS - 1_000)
    const second = await store.getModelPlaza({ locale: 'en' })
    expect(second).toEqual(v1)
    expect(mocks.getModelPlaza).toHaveBeenCalledTimes(1)

    // Between 45s and 5m -> SWR returns stale v1 immediately and silently fetches v2
    vi.advanceTimersByTime(2_000)
    const deferredReval = createDeferred<ModelPlazaResponse>()
    mocks.getModelPlaza.mockReturnValueOnce(deferredReval.promise)
    const onUpdate = vi.fn()

    const staleInstant = await store.getModelPlaza({ locale: 'en', onUpdate })
    expect(staleInstant).toEqual(v1)
    expect(mocks.getModelPlaza).toHaveBeenCalledTimes(2)
    expect(onUpdate).not.toHaveBeenCalled()

    deferredReval.resolve(v2)
    for (let i = 0; i < 6; i++) await Promise.resolve()

    expect(onUpdate).toHaveBeenCalledWith(v2)
    expect(store.peekModelPlaza('en')).toEqual(v2)

    // Beyond 5m SWR expiry -> cache evicted, waits for fresh network response
    vi.advanceTimersByTime(MODEL_PLAZA_SWR_TTL_MS + 1_000)
    expect(store.peekModelPlaza('en')).toBeNull()
    mocks.getModelPlaza.mockResolvedValueOnce(v3)
    const afterExpiry = await store.getModelPlaza({ locale: 'en' })
    expect(afterExpiry).toEqual(v3)
    expect(mocks.getModelPlaza).toHaveBeenCalledTimes(3)
  })

  it('deduplicates concurrent in-flight requests and isolates individual caller aborts', async () => {
    const store = usePublicCacheStore()
    const deferred = createDeferred<ModelPlazaResponse>()
    mocks.getModelPlaza.mockReturnValueOnce(deferred.promise)

    const controllerA = new AbortController()
    const controllerB = new AbortController()

    const reqA = store.getModelPlaza({ locale: 'en', signal: controllerA.signal })
    const reqB = store.getModelPlaza({ locale: 'en', signal: controllerB.signal })
    const prefetchReq = store.prefetchModelPlaza('en')

    expect(mocks.getModelPlaza).toHaveBeenCalledTimes(1)

    // Aborting caller A must reject A immediately without canceling the shared fetch for B
    controllerA.abort()
    await expect(reqA).rejects.toMatchObject({ name: 'AbortError' })

    const payload = makePlaza('deduped')
    deferred.resolve(payload)

    await expect(reqB).resolves.toEqual(payload)
    await expect(prefetchReq).resolves.toBeUndefined()
    expect(store.peekModelPlaza('en')).toEqual(payload)
  })

  it('strictly isolates anonymous vs signed-in users and auto-invalidates on auth viewer change', async () => {
    const store = usePublicCacheStore()
    const anonPayload = makePlaza('anon-public')
    const user1Payload = makePlaza('user-1-private')
    const user2Payload = makePlaza('user-2-private')

    // 1. Anonymous user populates cache
    expect(store.getViewerKey()).toBe('anon')
    mocks.getModelPlaza.mockResolvedValueOnce(anonPayload)
    expect(await store.getModelPlaza({ locale: 'en' })).toEqual(anonPayload)
    expect(store.peekModelPlaza('en')).toEqual(anonPayload)

    // 2. User 1 logs in -> cache auto-clears synchronously, never leaks anon catalog
    authState.isAuthenticated = true
    authState.user = { id: 101 }
    expect(store.getViewerKey()).toBe('101')
    expect(store.peekModelPlaza('en')).toBeNull()

    mocks.getModelPlaza.mockResolvedValueOnce(user1Payload)
    expect(await store.getModelPlaza({ locale: 'en' })).toEqual(user1Payload)

    // 3. Start an in-flight request for User 1, then switch to User 2 before it settles
    const staleUser1Request = createDeferred<ModelPlazaResponse>()
    let capturedSignal: AbortSignal | undefined
    mocks.getModelPlaza.mockImplementationOnce((opts?: { signal?: AbortSignal }) => {
      capturedSignal = opts?.signal
      return staleUser1Request.promise
    })
    const pendingUser1 = store.getModelPlaza({ locale: 'zh' })
    expect(capturedSignal?.aborted).toBe(false)

    // Switch to User 2 -> aborts User 1 in-flight request and clears cache
    authState.user = { id: 202 }
    expect(store.getViewerKey()).toBe('202')
    expect(capturedSignal?.aborted).toBe(true)
    expect(store.peekModelPlaza('en')).toBeNull()

    // Even if User 1's stale promise resolves late, it MUST NOT pollute User 2's cache
    staleUser1Request.resolve(user1Payload)
    await pendingUser1.catch(() => undefined)
    expect(store.peekModelPlaza('zh')).toBeNull()

    mocks.getModelPlaza.mockResolvedValueOnce(user2Payload)
    expect(await store.getModelPlaza({ locale: 'en' })).toEqual(user2Payload)

    // 4. Logout -> auto-clears User 2 private catalog immediately
    authState.isAuthenticated = false
    authState.user = null
    expect(store.getViewerKey()).toBe('anon')
    expect(store.peekModelPlaza('en')).toBeNull()
  })

  it('caches Docs navigation and per-slug articles with viewer isolation and prefetch support', async () => {
    const store = usePublicCacheStore()
    const publicNav = makeDocNav('Public Intro')
    const authNav = makeDocNav('Private Guide')
    const introArticle = makeDocArticle('intro', 'Public Intro')

    mocks.docsNavigation.mockResolvedValueOnce(publicNav)
    await store.prefetchDocsNav('en')
    expect(mocks.docsNavigation).toHaveBeenCalledTimes(1)

    // Subsequent getDocsNavigation hits cache instantly
    expect(await store.getDocsNavigation('en')).toEqual(publicNav)
    expect(mocks.docsNavigation).toHaveBeenCalledTimes(1)

    // Per-slug article cache + dedup
    mocks.docsArticle.mockResolvedValueOnce(introArticle)
    const [a1, a2] = await Promise.all([
      store.getDocsArticle('intro', 'en'),
      store.getDocsArticle('intro', 'en'),
    ])
    expect(a1).toEqual(introArticle)
    expect(a2).toEqual(introArticle)
    expect(mocks.docsArticle).toHaveBeenCalledTimes(1)

    // Signing in invalidates docs cache so authenticated-visibility docs are fetched fresh
    authState.isAuthenticated = true
    authState.user = { id: 7 }
    expect(store.peekDocsNavigation('en')).toBeNull()
    expect(store.peekDocsArticle('intro', 'en')).toBeNull()

    mocks.docsNavigation.mockResolvedValueOnce(authNav)
    expect(await store.getDocsNavigation('en')).toEqual(authNav)
    expect(mocks.docsNavigation).toHaveBeenCalledTimes(2)
  })

  it('caches Blog index pages and articles, supports prefetch, enforces memory bounds, and does not cache errors', async () => {
    const store = usePublicCacheStore()
    const page1En = makeBlogPage(1, 'Hello EN')
    const page1Zh = makeBlogPage(1, '你好 ZH')
    const article = makeBlogArticle('hello-world', 'Hello World')

    // Failed request is never cached
    mocks.blogPublicPosts.mockRejectedValueOnce({ status: 500 })
    await expect(store.getBlogPosts(1, 12, 'en')).rejects.toEqual({ status: 500 })
    expect(store.peekBlogPosts(1, 12, 'en')).toBeNull()

    // Prefetch blog index then instant read
    mocks.blogPublicPosts.mockResolvedValueOnce(page1En)
    await store.prefetchBlogIndex('en')
    expect(await store.getBlogPosts(1, 12, 'en')).toEqual(page1En)
    expect(mocks.blogPublicPosts).toHaveBeenCalledTimes(2)

    // Separate cache slot per locale
    mocks.blogPublicPosts.mockResolvedValueOnce(page1Zh)
    expect(await store.getBlogPosts(1, 12, 'zh')).toEqual(page1Zh)
    expect(mocks.blogPublicPosts).toHaveBeenCalledTimes(3)

    // Blog article cache
    mocks.blogPublication.mockResolvedValueOnce(article)
    expect(await store.getBlogArticle('hello-world')).toEqual(article)
    expect(store.peekBlogArticle('hello-world')).toEqual(article)
    expect(await store.getBlogArticle('hello-world')).toEqual(article)
    expect(mocks.blogPublication).toHaveBeenCalledTimes(1)

    // Scoped invalidation clears only blog
    mocks.getModelPlaza.mockResolvedValueOnce(makePlaza('kept'))
    await store.getModelPlaza({ locale: 'en' })
    store.invalidate('blog')
    expect(store.peekBlogPosts(1, 12, 'en')).toBeNull()
    expect(store.peekBlogArticle('hello-world')).toBeNull()
    expect(store.peekModelPlaza('en')).not.toBeNull()

    // Memory bound check: inserting >30 blog articles evicts oldest
    for (let i = 0; i < 35; i++) {
      const slug = `article-${i}`
      mocks.blogPublication.mockResolvedValueOnce(makeBlogArticle(slug, `Title ${i}`))
      await store.getBlogArticle(slug)
    }
    expect(store.peekBlogArticle('article-0')).toBeNull()
    expect(store.peekBlogArticle('article-34')).not.toBeNull()
  })

  it('caches Public Groups by locale and auth viewer with SWR revalidation and strict login/logout isolation', async () => {
    const store = usePublicCacheStore()
    const anonEn = makePublicGroups('Claude EN', 0.8)
    const anonZh = makePublicGroups('Claude 中文', 0.8)
    const anonEnUpdated = makePublicGroups('Claude EN Updated', 0.7)
    const userVip = makePublicGroups('Claude VIP', 0.8, 0.5)

    // Anonymous EN fetch -> cached
    mocks.getPublicGroups.mockResolvedValueOnce(anonEn)
    expect(await store.getPublicGroups({ locale: 'en' })).toEqual(anonEn)
    expect(store.peekPublicGroups('en')).toEqual(anonEn)
    expect(mocks.getPublicGroups).toHaveBeenCalledTimes(1)

    // Separate cache slot per locale
    mocks.getPublicGroups.mockResolvedValueOnce(anonZh)
    expect(await store.getPublicGroups({ locale: 'zh' })).toEqual(anonZh)
    expect(store.peekPublicGroups('zh')).toEqual(anonZh)
    expect(mocks.getPublicGroups).toHaveBeenCalledTimes(2)

    // SWR revalidation after fresh TTL
    vi.advanceTimersByTime(PUBLIC_GROUPS_FRESH_TTL_MS + 1_000)
    const revalDeferred = createDeferred<PublicGroupsResponse>()
    mocks.getPublicGroups.mockReturnValueOnce(revalDeferred.promise)
    const onUpdate = vi.fn()
    expect(await store.getPublicGroups({ locale: 'en', onUpdate })).toEqual(anonEn)
    revalDeferred.resolve(anonEnUpdated)
    for (let i = 0; i < 6; i++) await Promise.resolve()
    expect(onUpdate).toHaveBeenCalledWith(anonEnUpdated)
    expect(store.peekPublicGroups('en')).toEqual(anonEnUpdated)

    // Login -> synchronously clears anonymous cache so user_rate_multiplier is fetched fresh
    authState.isAuthenticated = true
    authState.user = { id: 88 }
    expect(store.peekPublicGroups('en')).toBeNull()
    expect(store.peekPublicGroups('zh')).toBeNull()

    mocks.getPublicGroups.mockResolvedValueOnce(userVip)
    expect(await store.getPublicGroups({ locale: 'en' })).toEqual(userVip)

    // Logout -> synchronously clears user-scoped multiplier cache
    authState.isAuthenticated = false
    authState.user = null
    expect(store.peekPublicGroups('en')).toBeNull()
  })
})
