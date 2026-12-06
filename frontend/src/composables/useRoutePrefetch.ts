/**
 * 路由预加载组合式函数
 * - 浏览器空闲时按邻接表预加载相邻页面 chunk
 * - 鼠标悬停 / 键盘聚焦导航链接时通过 `prefetchPath` 预加载 JS chunk 并预热 SWR 数据缓存
 *
 * 优化说明：
 * - 不使用静态 import() 映射表，避免增加入口文件大小
 * - 通过路由配置动态获取组件的 import 函数
 * - 只在实际需要预加载时才执行，且按会话去重、数据预热节流
 */
import { ref, readonly } from 'vue'
import { getActivePinia } from 'pinia'
import type { RouteLocationNormalized, Router, RouteRecordNormalized } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'

/**
 * 组件导入函数类型
 */
type ComponentImportFn = () => Promise<unknown>

/**
 * 预加载邻接表：定义每个路由应该预加载哪些相邻路由
 * 只存储路由路径，不存储 import 函数，避免打包问题
 */
const PREFETCH_ADJACENCY: Record<string, string[]> = {
  // Public routes
  '/home': ['/model-plaza', '/quickstart', '/docs', '/blog'],
  '/model-plaza': ['/models/:modelId(.+)', '/quickstart', '/home'],
  '/quickstart': ['/model-plaza', '/docs', '/keys'],
  '/docs': ['/quickstart', '/blog'],
  '/blog': ['/home', '/model-plaza'],
  // Admin routes - 预加载最常访问的相邻页面
  '/admin/dashboard': ['/admin/accounts', '/admin/users'],
  '/admin/accounts': ['/admin/dashboard', '/admin/users'],
  '/admin/users': ['/admin/groups', '/admin/dashboard'],
  '/admin/groups': ['/admin/subscriptions', '/admin/users'],
  '/admin/subscriptions': ['/admin/groups', '/admin/redeem'],
  // User routes
  '/dashboard': ['/keys', '/usage'],
  '/keys': ['/dashboard', '/usage', '/playground'],
  '/playground': ['/keys', '/model-plaza', '/dashboard'],
  '/teams': ['/dashboard', '/keys'],
  '/usage': ['/keys', '/redeem'],
  '/redeem': ['/usage', '/profile'],
  '/profile': ['/dashboard', '/keys'],
}

/**
 * requestIdleCallback 的返回类型
 */
type IdleCallbackHandle = number | ReturnType<typeof setTimeout>

/**
 * requestIdleCallback polyfill (Safari < 15)
 */
const scheduleIdleCallback = (
  callback: IdleRequestCallback,
  options?: IdleRequestOptions,
): IdleCallbackHandle => {
  if (typeof window.requestIdleCallback === 'function') {
    return window.requestIdleCallback(callback, options)
  }
  return setTimeout(() => {
    callback({ didTimeout: false, timeRemaining: () => 50 })
  }, 1000)
}

const cancelScheduledCallback = (handle: IdleCallbackHandle): void => {
  if (typeof window.cancelIdleCallback === 'function' && typeof handle === 'number') {
    window.cancelIdleCallback(handle)
  } else {
    clearTimeout(handle)
  }
}

// Session-level deduplication for chunk prefetches (scoped per router instance) & throttled data warmup
let registeredRouter: Router | null = null
const prefetchedChunkKeysByRouter = new WeakMap<Router, Set<string>>()
const lastDataWarmupAt = new Map<string, number>()
const DATA_WARMUP_THROTTLE_MS = 5_000

function getRouterChunkSet(router: Router): Set<string> {
  let set = prefetchedChunkKeysByRouter.get(router)
  if (!set) {
    set = new Set<string>()
    prefetchedChunkKeysByRouter.set(router, set)
  }
  return set
}

function isSaveDataEnabled(): boolean {
  if (typeof navigator === 'undefined') return false
  const connection = (navigator as { connection?: { saveData?: boolean } }).connection
  return connection?.saveData === true
}

function parsePrefetchTarget(
  target: string | { path?: string; query?: Record<string, unknown> } | null | undefined,
): { pathname: string; lang?: string } | null {
  if (!target) return null
  let rawPath = ''
  let explicitLang: string | undefined

  if (typeof target === 'string') {
    rawPath = target.trim()
  } else if (typeof target === 'object' && typeof target.path === 'string') {
    rawPath = target.path.trim()
    if (typeof target.query?.lang === 'string') {
      explicitLang = target.query.lang
    }
  }

  if (!rawPath || /^(?:https?:|mailto:|tel:|#)/i.test(rawPath)) {
    return null
  }

  try {
    const parsed = new URL(rawPath, 'https://prefetch.invalid')
    const pathname = parsed.pathname.replace(/\/+$/, '') || '/'
    const lang = explicitLang || parsed.searchParams.get('lang') || undefined
    return { pathname, lang }
  } catch {
    const clean = rawPath.split(/[?#]/)[0].replace(/\/+$/, '') || '/'
    return { pathname: clean, lang: explicitLang }
  }
}

function findMatchingRouteImporters(
  router: Router,
  pathname: string,
): Array<{ key: string; importer: ComponentImportFn }> {
  const results: Array<{ key: string; importer: ComponentImportFn }> = []
  const seen = new Set<string>()

  const pushRecord = (record: RouteRecordNormalized | undefined) => {
    if (!record || record.name === 'NotFound' || record.path === '/:pathMatch(.*)*') return
    const component = record.components?.default
    if (typeof component === 'function' && !seen.has(record.path)) {
      seen.add(record.path)
      results.push({ key: record.path, importer: component as ComponentImportFn })
    }
  }

  if (typeof router.resolve === 'function') {
    try {
      const resolved = router.resolve(pathname)
      if (Array.isArray(resolved?.matched) && resolved.matched.length > 0) {
        for (const record of resolved.matched) {
          pushRecord(record)
        }
        if (results.length > 0) return results
      }
    } catch {
      // Fall back to getRoutes() lookup below.
    }
  }

  if (typeof router.getRoutes === 'function') {
    const routes = router.getRoutes()
    const exact = routes.find((r) => r.path === pathname)
    if (exact) {
      pushRecord(exact)
      return results
    }
    if (pathname.startsWith('/models/')) {
      pushRecord(routes.find((r) => r.path === '/models/:modelId(.+)'))
    } else if (pathname.startsWith('/docs/') && pathname !== '/docs/batch-image') {
      pushRecord(routes.find((r) => r.path === '/docs/:slug([a-z0-9-]+)'))
    } else if (pathname.startsWith('/blog/')) {
      pushRecord(routes.find((r) => r.path === '/blog/:slug([a-z0-9%-]+)'))
    }
  }

  return results
}

function shouldWarmData(warmupKey: string): boolean {
  const now = Date.now()
  const prev = lastDataWarmupAt.get(warmupKey)
  if (prev !== undefined && now - prev < DATA_WARMUP_THROTTLE_MS) {
    return false
  }
  lastDataWarmupAt.set(warmupKey, now)
  return true
}

let publicCacheModulePromise: Promise<typeof import('@/stores/publicCache')> | null = null

function withOptionalPublicCache(
  callback: (publicCache: NonNullable<ReturnType<(typeof import('@/stores/publicCache'))['useOptionalPublicCacheStore']>>) => void,
): void {
  const activePinia = getActivePinia() as { _s?: Map<string, unknown> } | undefined
  if (!activePinia || !(activePinia._s instanceof Map)) return

  if (!publicCacheModulePromise) {
    publicCacheModulePromise = import('@/stores/publicCache').catch((error) => {
      publicCacheModulePromise = null
      throw error
    })
  }

  void publicCacheModulePromise
    .then(({ useOptionalPublicCacheStore }) => {
      const publicCache = useOptionalPublicCacheStore()
      if (publicCache) {
        callback(publicCache)
      }
    })
    .catch(() => {
      // Silent prefetch warmup failure
    })
}

function warmRouteData(pathname: string, lang?: string): void {
  if (isSaveDataEnabled()) return

  const isModelPlazaPath =
    pathname === '/model-plaza' ||
    pathname === '/models' ||
    pathname === '/model-market' ||
    pathname.startsWith('/models/')
  const isDocsPath =
    pathname === '/docs' || (pathname.startsWith('/docs/') && pathname !== '/docs/batch-image')
  const isBlogIndexPath = pathname === '/blog'
  const isBlogArticlePath = pathname.startsWith('/blog/')

  if (!isModelPlazaPath && !isDocsPath && !isBlogIndexPath && !isBlogArticlePath) {
    return
  }

  const activePinia = getActivePinia() as { _s?: Map<string, unknown> } | undefined
  if (!activePinia || !(activePinia._s instanceof Map)) return

  let backendBlocked = false
  let modelPlazaAllowed = true
  let viewerKey = 'anon'
  try {
    const appStore = useAppStore()
    const authStore = useAuthStore()
    const userId = authStore.user?.id
    viewerKey =
      userId != null && userId !== 0 ? String(userId) : authStore.isAuthenticated ? 'auth' : 'anon'
    backendBlocked = appStore.backendModeEnabled && !authStore.isAdmin
    const settings = appStore.cachedPublicSettings
    if (settings?.model_plaza_enabled === false) {
      modelPlazaAllowed = false
    } else if (settings?.model_plaza_require_auth === true && !authStore.isAuthenticated) {
      modelPlazaAllowed = false
    }
  } catch {
    // Store unavailable in isolated test harness; skip data warmup safely.
    return
  }

  if (backendBlocked) return

  if (isModelPlazaPath) {
    if (!modelPlazaAllowed) return
    const key = `plaza:${viewerKey}:${lang ?? ''}`
    if (shouldWarmData(key)) {
      withOptionalPublicCache((publicCache) => {
        void publicCache.prefetchModelPlaza(lang)
      })
    }
    return
  }

  if (isDocsPath) {
    const warmNav = shouldWarmData(`docs-nav:${viewerKey}:${lang ?? ''}`)
    let slug = ''
    if (pathname.startsWith('/docs/')) {
      const rawSlug = pathname.slice('/docs/'.length)
      slug = rawSlug
      try {
        slug = decodeURIComponent(rawSlug)
      } catch {
        // Keep raw slug if malformed
      }
    }
    const warmArticle =
      Boolean(slug) && shouldWarmData(`docs-article:${viewerKey}:${lang ?? ''}:${slug}`)
    if (warmNav || warmArticle) {
      withOptionalPublicCache((publicCache) => {
        if (warmNav) void publicCache.prefetchDocsNav(lang)
        if (warmArticle) void publicCache.prefetchDocsArticle(slug, lang)
      })
    }
    return
  }

  if (isBlogIndexPath) {
    const blogKey = `blog-index:${lang ?? ''}`
    if (shouldWarmData(blogKey)) {
      withOptionalPublicCache((publicCache) => {
        void publicCache.prefetchBlogIndex(lang)
      })
    }
    return
  }

  if (isBlogArticlePath) {
    const rawSlug = pathname.slice('/blog/'.length)
    let slug = rawSlug
    try {
      slug = decodeURIComponent(rawSlug)
    } catch {
      // Keep raw slug if malformed
    }
    if (slug && shouldWarmData(`blog-article:${slug}`)) {
      withOptionalPublicCache((publicCache) => {
        void publicCache.prefetchBlogArticle(slug)
      })
    }
  }
}

/**
 * Prefetch the lazy route chunk (deduplicated per session) and warm SWR data
 * cache (throttled) for a target path on pointerenter / focus.
 */
export function prefetchPath(
  target: string | { path?: string; query?: Record<string, unknown> } | null | undefined,
  explicitRouter?: Router,
): void {
  const parsed = parsePrefetchTarget(target)
  if (!parsed) return

  const router = explicitRouter ?? registeredRouter
  if (router) {
    const chunkSet = getRouterChunkSet(router)
    const importers = findMatchingRouteImporters(router, parsed.pathname)
    for (const { key, importer } of importers) {
      if (chunkSet.has(key)) continue
      chunkSet.add(key)
      void importer().catch((error) => {
        chunkSet.delete(key)
        if (import.meta.env.DEV) {
          console.debug('[Prefetch] Failed to prefetch route chunk:', key, error)
        }
      })
    }
  }

  warmRouteData(parsed.pathname, parsed.lang)
}

/**
 * 路由预加载组合式函数
 *
 * @param router - Vue Router 实例，用于获取路由组件
 */
export function useRoutePrefetch(router?: Router) {
  if (router) {
    registeredRouter = router
  }

  // 当前挂起的预加载任务句柄
  const pendingPrefetchHandle = ref<IdleCallbackHandle | null>(null)

  // 已预加载的路由集合
  const prefetchedRoutes = ref<Set<string>>(new Set())

  /**
   * 从路由配置中获取组件的 import 函数
   */
  const getComponentImporter = (path: string): ComponentImportFn | null => {
    if (!router) return null

    const routes = router.getRoutes()
    const route = routes.find((r) => r.path === path)

    if (route && route.components?.default) {
      const component = route.components.default
      // 检查是否是懒加载组件（函数形式）
      if (typeof component === 'function') {
        return component as ComponentImportFn
      }
    }
    return null
  }

  /**
   * 获取当前路由应该预加载的路由路径列表
   */
  const getPrefetchPaths = (route: RouteLocationNormalized): string[] => {
    if (PREFETCH_ADJACENCY[route.path]) {
      return PREFETCH_ADJACENCY[route.path]
    }
    if (route.path.startsWith('/docs/') && route.path !== '/docs/batch-image') {
      return PREFETCH_ADJACENCY['/docs'] || []
    }
    if (route.path.startsWith('/blog/')) {
      return PREFETCH_ADJACENCY['/blog'] || []
    }
    if (route.path.startsWith('/models/')) {
      return PREFETCH_ADJACENCY['/model-plaza'] || []
    }
    return []
  }

  /**
   * 执行单个组件的预加载
   */
  const prefetchComponent = async (importFn: ComponentImportFn): Promise<void> => {
    try {
      await importFn()
    } catch (error) {
      // 静默处理预加载错误
      if (import.meta.env.DEV) {
        console.debug('[Prefetch] Failed to prefetch component:', error)
      }
    }
  }

  /**
   * 取消挂起的预加载任务
   */
  const cancelPendingPrefetch = (): void => {
    if (pendingPrefetchHandle.value !== null) {
      cancelScheduledCallback(pendingPrefetchHandle.value)
      pendingPrefetchHandle.value = null
    }
  }

  /**
   * 触发路由预加载
   */
  const triggerPrefetch = (route: RouteLocationNormalized): void => {
    cancelPendingPrefetch()

    const prefetchPaths = getPrefetchPaths(route)
    if (prefetchPaths.length === 0) return

    pendingPrefetchHandle.value = scheduleIdleCallback(
      () => {
        pendingPrefetchHandle.value = null

        const routePath = route.path
        if (prefetchedRoutes.value.has(routePath)) return

        // 获取需要预加载的组件 import 函数
        const chunkSet = router ? getRouterChunkSet(router) : null
        const importFns: ComponentImportFn[] = []
        for (const path of prefetchPaths) {
          if (chunkSet?.has(path)) continue
          const importFn = getComponentImporter(path)
          if (importFn) {
            chunkSet?.add(path)
            importFns.push(importFn)
          }
        }

        if (importFns.length > 0) {
          Promise.all(importFns.map(prefetchComponent)).then(() => {
            prefetchedRoutes.value.add(routePath)
          })
        } else if (router) {
          prefetchedRoutes.value.add(routePath)
        }
      },
      { timeout: 2000 },
    )
  }

  /**
   * 重置预加载状态
   */
  const resetPrefetchState = (): void => {
    cancelPendingPrefetch()
    prefetchedRoutes.value.clear()
    if (router) {
      prefetchedChunkKeysByRouter.get(router)?.clear()
    }
    lastDataWarmupAt.clear()
  }

  /**
   * 判断是否为管理员路由
   */
  const isAdminRoute = (path: string): boolean => {
    return path.startsWith('/admin')
  }

  /**
   * 获取预加载配置（兼容旧 API）
   */
  const getPrefetchConfig = (route: RouteLocationNormalized): ComponentImportFn[] => {
    const paths = getPrefetchPaths(route)
    const importFns: ComponentImportFn[] = []
    for (const path of paths) {
      const importFn = getComponentImporter(path)
      if (importFn) importFns.push(importFn)
    }
    return importFns
  }

  return {
    prefetchedRoutes: readonly(prefetchedRoutes),
    triggerPrefetch,
    cancelPendingPrefetch,
    resetPrefetchState,
    prefetchPath: (
      target: string | { path?: string; query?: Record<string, unknown> } | null | undefined,
    ) => prefetchPath(target, router),
    _getPrefetchConfig: getPrefetchConfig,
    _isAdminRoute: isAdminRoute,
  }
}

// 兼容旧测试的导出
export const _adminPrefetchMap = PREFETCH_ADJACENCY
export const _userPrefetchMap = PREFETCH_ADJACENCY
