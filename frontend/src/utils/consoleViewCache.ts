import type { BatchApiKeyUsageStats, UserDashboardStats } from '@/api/usage'
import type { ApiKey, Group, ModelStat, PlatformQuotaItem, TrendDataPoint, UsageLog } from '@/types'

const CACHE_MAX_AGE_MS = 5 * 60 * 1000

export interface DashboardCacheEntry {
  userId: number
  updatedAt: number
  stats: UserDashboardStats | null
  chartsKey: string
  trendData: TrendDataPoint[]
  modelStats: ModelStat[]
  recentKey: string
  recentUsage: UsageLog[]
  platformQuotas: PlatformQuotaItem[] | null
}

export interface KeysCacheEntry {
  userId: number
  updatedAt: number
  queryKey: string
  apiKeys: ApiKey[]
  total: number
  pages: number
  usageStats: Record<string, BatchApiKeyUsageStats>
  groups: Group[] | null
  userGroupRates: Record<number, number> | null
}

let dashboardCache: DashboardCacheEntry | null = null
let keysCache: KeysCacheEntry | null = null

function isValidUserId(userId: number | null | undefined): userId is number {
  return typeof userId === 'number' && Number.isFinite(userId) && userId > 0
}

function isFresh(updatedAt: number, now = Date.now()): boolean {
  return now - updatedAt <= CACHE_MAX_AGE_MS
}

export function getDashboardCache(userId: number | null | undefined): DashboardCacheEntry | null {
  if (!isValidUserId(userId)) {
    dashboardCache = null
    return null
  }
  if (!dashboardCache || dashboardCache.userId !== userId || !isFresh(dashboardCache.updatedAt)) {
    dashboardCache = null
    return null
  }
  return dashboardCache
}

export function setDashboardCache(
  userId: number | null | undefined,
  patch: Partial<Omit<DashboardCacheEntry, 'userId' | 'updatedAt'>>
): void {
  if (!isValidUserId(userId)) return
  const now = Date.now()
  const base: DashboardCacheEntry =
    dashboardCache && dashboardCache.userId === userId && isFresh(dashboardCache.updatedAt, now)
      ? dashboardCache
      : {
          userId,
          updatedAt: now,
          stats: null,
          chartsKey: '',
          trendData: [],
          modelStats: [],
          recentKey: '',
          recentUsage: [],
          platformQuotas: null,
        }

  dashboardCache = {
    ...base,
    ...patch,
    userId,
    updatedAt: now,
  }
}

export function getKeysCache(userId: number | null | undefined): KeysCacheEntry | null {
  if (!isValidUserId(userId)) {
    keysCache = null
    return null
  }
  if (!keysCache || keysCache.userId !== userId || !isFresh(keysCache.updatedAt)) {
    keysCache = null
    return null
  }
  return keysCache
}

export function setKeysCache(
  userId: number | null | undefined,
  patch: Partial<Omit<KeysCacheEntry, 'userId' | 'updatedAt'>>
): void {
  if (!isValidUserId(userId)) return
  const now = Date.now()
  const base: KeysCacheEntry =
    keysCache && keysCache.userId === userId && isFresh(keysCache.updatedAt, now)
      ? keysCache
      : {
          userId,
          updatedAt: now,
          queryKey: '',
          apiKeys: [],
          total: 0,
          pages: 0,
          usageStats: {},
          groups: null,
          userGroupRates: null,
        }

  keysCache = {
    ...base,
    ...patch,
    userId,
    updatedAt: now,
  }
}

export function clearConsoleViewCaches(): void {
  dashboardCache = null
  keysCache = null
}
