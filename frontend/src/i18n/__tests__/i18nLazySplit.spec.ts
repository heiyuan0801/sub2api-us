import { beforeEach, describe, expect, it, vi } from 'vitest'

import enPublic from '../locales/en/public'
import enConsole from '../locales/en/console'
import enFull from '../locales/en/index'
import zhPublic from '../locales/zh/public'
import zhConsole from '../locales/zh/console'
import zhFull from '../locales/zh/index'
import { deepMergeMessages } from '../locales/mergeMessages'

type LocaleValue = Record<string, unknown>

function flattenLeafKeys(value: unknown, prefix = ''): string[] {
  if (value === null || typeof value !== 'object' || Array.isArray(value)) {
    return prefix ? [prefix] : []
  }

  return Object.entries(value as LocaleValue).flatMap(([key, child]) => {
    const path = prefix ? `${prefix}.${key}` : key
    return flattenLeafKeys(child, path)
  })
}

describe('i18n public/console split', () => {
  it('keeps en/public and zh/public schemas identical', () => {
    const enKeys = new Set(flattenLeafKeys(enPublic))
    const zhKeys = new Set(flattenLeafKeys(zhPublic))
    expect([...enKeys].filter((key) => !zhKeys.has(key)).sort()).toEqual([])
    expect([...zhKeys].filter((key) => !enKeys.has(key)).sort()).toEqual([])
  })

  it('excludes heavy admin/console namespaces from public bundle', () => {
    const enKeys = new Set(flattenLeafKeys(enPublic))
    expect(enKeys.has('publicHome.documentTitle')).toBe(true)
    expect(enKeys.has('modelPlaza.title')).toBe(true)
    expect(enKeys.has('keys.title')).toBe(true)
    expect(enKeys.has('admin.channels.form.defaultPrices')).toBe(true)
    expect(enKeys.has('availableChannels.pricing.videoPrice')).toBe(true)
    expect(enKeys.has('availableChannels.pricing.unitPerSecond')).toBe(true)
    expect(enKeys.has('admin.settings.title')).toBe(false)
    expect(enKeys.has('dashboard.welcomeMessage')).toBe(false)
    expect(enKeys.has('payment.stripePay')).toBe(false)
  })

  it('produces identical message trees from deepMergeMessages(public, console) and index.ts', () => {
    expect(deepMergeMessages(enPublic, enConsole)).toEqual(enFull)
    expect(deepMergeMessages(zhPublic, zhConsole)).toEqual(zhFull)
  })
})

describe('i18n lazy loading behavior', () => {
  beforeEach(() => {
    vi.resetModules()
    localStorage.clear()
    window.history.replaceState({}, '', '/home')
  })

  it('classifies standalone public paths vs console/auth/embedded paths', async () => {
    const { isPublicLocalePath } = await import('../index')

    expect(isPublicLocalePath('/')).toBe(true)
    expect(isPublicLocalePath('/home')).toBe(true)
    expect(isPublicLocalePath('/model-plaza')).toBe(true)
    expect(isPublicLocalePath('/plans')).toBe(true)
    expect(isPublicLocalePath('/subscription-pricing')).toBe(true)
    expect(isPublicLocalePath('/models/claude-sonnet-4')).toBe(true)
    expect(isPublicLocalePath('/quickstart')).toBe(true)
    expect(isPublicLocalePath('/docs')).toBe(true)
    expect(isPublicLocalePath('/docs/getting-started')).toBe(true)
    expect(isPublicLocalePath('/blog')).toBe(true)
    expect(isPublicLocalePath('/blog/launch-post')).toBe(true)
    expect(isPublicLocalePath('/status')).toBe(true)
    expect(isPublicLocalePath('/support')).toBe(true)
    expect(isPublicLocalePath('/terms')).toBe(true)
    expect(isPublicLocalePath('/privacy')).toBe(true)
    expect(isPublicLocalePath('/refund-policy')).toBe(true)
    expect(isPublicLocalePath('/legal/tokushoho')).toBe(true)
    expect(isPublicLocalePath('/legal/custom-policy')).toBe(true)

    expect(isPublicLocalePath('/model-plaza', '?embedded=1')).toBe(false)
    expect(isPublicLocalePath('/model-plaza', '/model-plaza?embedded=1')).toBe(false)
    expect(isPublicLocalePath('/model-plaza', '/model-plaza?embedded=1#pricing')).toBe(false)
    expect(isPublicLocalePath('/docs/batch-image')).toBe(false)
    expect(isPublicLocalePath('/login')).toBe(false)
    expect(isPublicLocalePath('/register')).toBe(false)
    expect(isPublicLocalePath('/dashboard')).toBe(false)
    expect(isPublicLocalePath('/keys')).toBe(false)
    expect(isPublicLocalePath('/admin/settings')).toBe(false)
  })

  it('loads only zh/public on public routes without downloading en or console strings, then expands via ensureFullLocaleLoaded', async () => {
    const { i18n, setLocale, ensureFullLocaleLoaded } = await import('../index')

    await setLocale('zh', { persist: false })

    expect(i18n.global.locale.value).toBe('zh')
    expect(i18n.global.te('publicHome.documentTitle', 'zh')).toBe(true)
    expect(i18n.global.te('modelPlaza.title', 'zh')).toBe(true)
    expect(i18n.global.te('keys.title', 'zh')).toBe(true)
    expect(i18n.global.te('admin.channels.form.defaultPrices', 'zh')).toBe(true)
    expect(i18n.global.te('dashboard.welcomeMessage', 'zh')).toBe(false)
    expect(i18n.global.te('admin.settings.title', 'zh')).toBe(false)
    // Should NOT eagerly load en when zh is active on a public route
    expect(i18n.global.te('publicHome.documentTitle', 'en')).toBe(false)

    await Promise.all([ensureFullLocaleLoaded('zh'), ensureFullLocaleLoaded('zh')])

    expect(i18n.global.te('publicHome.documentTitle', 'zh')).toBe(true)
    expect(i18n.global.te('dashboard.welcomeMessage', 'zh')).toBe(true)
    expect(i18n.global.te('admin.settings.title', 'zh')).toBe(true)
    expect(i18n.global.te('keys.createKey', 'zh')).toBe(true)
  })

  it('loads en/public fallback (not en/console) for partial locales on public routes, and expands en/console on ensureFullLocaleLoaded', async () => {
    const { i18n, setLocale, ensureFullLocaleLoaded } = await import('../index')

    await setLocale('ja', { persist: false })

    expect(i18n.global.locale.value).toBe('ja')
    expect(i18n.global.te('publicHome.documentTitle', 'ja')).toBe(true)
    expect(i18n.global.te('publicHome.documentTitle', 'en')).toBe(true)
    expect(i18n.global.te('admin.settings.title', 'en')).toBe(false)

    await ensureFullLocaleLoaded('ja')

    expect(i18n.global.te('admin.settings.title', 'en')).toBe(true)
    expect(i18n.global.te('dashboard.welcomeMessage', 'en')).toBe(true)
  })

  it('loads full console messages immediately when setLocale runs on a console route', async () => {
    window.history.replaceState({}, '', '/dashboard')
    const { i18n, setLocale } = await import('../index')

    await setLocale('en', { persist: false })

    expect(i18n.global.te('publicHome.documentTitle', 'en')).toBe(true)
    expect(i18n.global.te('dashboard.welcomeMessage', 'en')).toBe(true)
    expect(i18n.global.te('admin.settings.title', 'en')).toBe(true)
  })

  it('deterministically defaults public SEO routes to en regardless of Chinese browser/storage, while keeping console routes preference-driven', async () => {
    localStorage.setItem('sub2api_locale', 'zh')
    const languagesSpy = vi.spyOn(navigator, 'languages', 'get').mockReturnValue(['zh-CN', 'zh'])
    try {
      window.history.replaceState({}, '', '/home')
      const { i18n, resolveRouteLocale } = await import('../index')

      expect(i18n.global.locale.value).toBe('en')
      expect(resolveRouteLocale('/home', '')).toBe('en')
      expect(resolveRouteLocale('/model-plaza', '')).toBe('en')
      expect(resolveRouteLocale('/models/claude-sonnet-4-6', '')).toBe('en')
      expect(resolveRouteLocale('/quickstart', '')).toBe('en')
      expect(resolveRouteLocale('/docs', '')).toBe('en')
      expect(resolveRouteLocale('/docs/getting-started', '')).toBe('en')
      expect(resolveRouteLocale('/blog', '')).toBe('en')
      expect(resolveRouteLocale('/blog/reduce-claude-code-api-cost-guide', '')).toBe('en')
      expect(resolveRouteLocale('/status', '')).toBe('en')
      expect(resolveRouteLocale('/support', '')).toBe('en')
      expect(resolveRouteLocale('/terms', '')).toBe('en')
      expect(resolveRouteLocale('/privacy', '')).toBe('en')
      expect(resolveRouteLocale('/refund-policy', '')).toBe('en')
      expect(resolveRouteLocale('/legal/tokushoho', '')).toBe('en')

      expect(resolveRouteLocale('/home', '?lang=zh')).toBe('zh')
      expect(resolveRouteLocale('/models/claude-sonnet-4-6', '?lang=ja')).toBe('ja')

      expect(resolveRouteLocale('/login', '')).toBe('zh')
      expect(resolveRouteLocale('/register', '')).toBe('zh')
      expect(resolveRouteLocale('/dashboard', '')).toBe('zh')
      expect(resolveRouteLocale('/admin/settings', '')).toBe('zh')
      expect(resolveRouteLocale('/model-plaza', '?embedded=1')).toBe('zh')
    } finally {
      languagesSpy.mockRestore()
    }
  })
})
