import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import {
  DEFAULT_SIDEBAR_VARIANT,
  THEME_STORAGE_KEYS,
  applyStoredThemeToDom,
  useThemeStore,
} from '@/stores/theme'
import {
  SITE_THEME_STYLE_ID,
  applySiteTheme,
  useSiteColorMode,
  useSiteTheme,
} from '@/composables/useSiteTheme'
import { DEFAULT_SITE_THEME } from '@/theme/settings'

function mockMatchMedia(prefersDark: boolean) {
  window.matchMedia = vi.fn().mockImplementation((query: string) => ({
    matches: query === '(prefers-color-scheme: dark)' ? prefersDark : false,
    media: query,
    onchange: null,
    addListener: vi.fn(),
    removeListener: vi.fn(),
    addEventListener: vi.fn(),
    removeEventListener: vi.fn(),
    dispatchEvent: vi.fn(),
  })) as unknown as typeof window.matchMedia
}

describe('useThemeStore bridge to useSiteColorMode & useSiteTheme', () => {
  beforeEach(() => {
    localStorage.clear()
    document.documentElement.classList.remove('dark')
    document.documentElement.removeAttribute('data-theme-preset')
    document.documentElement.removeAttribute('data-theme-radius')
    document.documentElement.removeAttribute('data-theme-font')
    document.body.removeAttribute('arco-theme')
    document.getElementById(SITE_THEME_STYLE_ID)?.remove()
    mockMatchMedia(false)
    applySiteTheme(DEFAULT_SITE_THEME, { colorMode: true })
    setActivePinia(createPinia())
  })

  afterEach(() => {
    localStorage.clear()
    document.documentElement.classList.remove('dark')
    document.body.removeAttribute('arco-theme')
  })

  it('syncs dark mode bidirectionally with useSiteColorMode and body[arco-theme="dark"]', () => {
    const store = useThemeStore()
    const colorMode = useSiteColorMode()

    store.init()
    expect(store.mode).toBe('system')
    expect(store.isDark).toBe(false)
    expect(document.documentElement.classList.contains('dark')).toBe(false)
    expect(document.body.hasAttribute('arco-theme')).toBe(false)

    store.setMode('dark')
    expect(store.mode).toBe('dark')
    expect(store.isDark).toBe(true)
    expect(colorMode.preference.value).toBe('dark')
    expect(colorMode.isDark.value).toBe(true)
    expect(document.documentElement.classList.contains('dark')).toBe(true)
    expect(document.body.getAttribute('arco-theme')).toBe('dark')
    expect(localStorage.getItem(THEME_STORAGE_KEYS.mode)).toBe('dark')

    // External toggle through useSiteColorMode stays reflected in useThemeStore.
    colorMode.toggle()
    expect(store.mode).toBe('light')
    expect(store.isDark).toBe(false)
    expect(document.documentElement.classList.contains('dark')).toBe(false)
    expect(document.body.hasAttribute('arco-theme')).toBe(false)

    // Store toggleDark delegates back through useSiteColorMode.
    store.toggleDark()
    expect(store.mode).toBe('dark')
    expect(store.isDark).toBe(true)
    expect(colorMode.isDark.value).toBe(true)
    expect(document.body.getAttribute('arco-theme')).toBe('dark')
  })

  it('bridges legacy preset, radius, and font updates into useSiteTheme CSS vars', () => {
    const store = useThemeStore()
    const siteTheme = useSiteTheme()

    store.init()
    store.setPreset('rose-garden')
    store.setRadius('lg')
    store.setFont('sans')

    expect(siteTheme.theme.value.theme_primary).toBe('rose')
    expect(siteTheme.theme.value.theme_radius).toBe(0.5)
    expect(siteTheme.theme.value.theme_font).toBe('inter')

    const styleEl = document.getElementById(SITE_THEME_STYLE_ID)
    expect(styleEl?.textContent).toContain('--ui-radius:0.5rem;')
    expect(styleEl?.textContent).toContain("'Inter'")
    expect(document.documentElement.getAttribute('data-theme-preset')).toBe('rose-garden')
    expect(document.documentElement.getAttribute('data-theme-radius')).toBe('lg')
    expect(document.documentElement.getAttribute('data-theme-font')).toBe('sans')
  })

  it('preserves sidebarVariant, commandMenuOpen, configDrawerOpen, and resetAll', () => {
    const store = useThemeStore()
    const siteTheme = useSiteTheme()

    store.init()
    store.setMode('dark')
    store.setPreset('neutral')
    store.setRadius('none')
    store.setFont('serif')
    store.setSidebarVariant('floating')
    store.setCommandMenuOpen(true)
    store.setConfigDrawerOpen(true)

    expect(store.sidebarVariant).toBe('floating')
    expect(store.commandMenuOpen).toBe(true)
    expect(store.configDrawerOpen).toBe(true)

    store.resetAll()
    expect(store.mode).toBe('system')
    expect(store.isDark).toBe(false)
    expect(store.preset).toBe('default')
    expect(store.radius).toBe('md')
    expect(store.font).toBe('system')
    expect(store.sidebarVariant).toBe(DEFAULT_SIDEBAR_VARIANT)
    expect(siteTheme.theme.value).toEqual(DEFAULT_SITE_THEME)
    expect(localStorage.getItem(THEME_STORAGE_KEYS.mode)).toBeNull()
    expect(localStorage.getItem(THEME_STORAGE_KEYS.preset)).toBeNull()
    expect(document.body.hasAttribute('arco-theme')).toBe(false)
  })

  it('hydrates stored theme cleanly via applyStoredThemeToDom', () => {
    localStorage.setItem(THEME_STORAGE_KEYS.mode, 'dark')
    localStorage.setItem(THEME_STORAGE_KEYS.preset, 'ocean-breeze')
    localStorage.setItem(THEME_STORAGE_KEYS.radius, 'sm')
    localStorage.setItem(THEME_STORAGE_KEYS.font, 'sans')

    applyStoredThemeToDom()

    expect(document.documentElement.classList.contains('dark')).toBe(true)
    expect(document.body.getAttribute('arco-theme')).toBe('dark')
    expect(document.documentElement.getAttribute('data-theme-preset')).toBe('ocean-breeze')
    expect(document.documentElement.getAttribute('data-theme-radius')).toBe('sm')
    expect(document.documentElement.getAttribute('data-theme-font')).toBe('sans')
    expect(document.getElementById(SITE_THEME_STYLE_ID)?.textContent).toContain('--ui-radius:0.25rem;')
  })
})
