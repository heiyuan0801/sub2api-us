/**
 * Theme System & Presets Store (Compatibility Bridge)
 *
 * Bridges legacy `useThemeStore` consumers to Gate 2A's `useSiteColorMode()` +
 * `useSiteTheme()` engine while preserving all existing exported types, constants,
 * store state/actions, and temporary `body[arco-theme="dark"]` synchronization
 * until Phase 4 removes Arco Design.
 */

import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { applySiteTheme, useSiteColorMode, useSiteTheme } from '@/composables/useSiteTheme'
import {
  DEFAULT_SITE_THEME,
  type SiteThemeSettings,
  type ThemeFont as SiteThemeFont,
  type ThemePrimary as SiteThemePrimary,
  type ThemeRadius as SiteThemeRadius,
} from '@/theme/settings'

export type ThemeMode = 'system' | 'light' | 'dark'
export type ThemePreset =
  | 'default'
  | 'anthropic'
  | 'rose-garden'
  | 'lake-view'
  | 'sunset-glow'
  | 'forest-whisper'
  | 'ocean-breeze'
  | 'lavender-dream'
  | 'neutral'
export type ThemeRadius = 'none' | 'sm' | 'md' | 'lg'
export type ThemeFont = 'system' | 'sans' | 'serif'
export type SidebarVariant = 'inset' | 'floating' | 'sidebar'

export const THEME_STORAGE_KEYS = {
  mode: 'theme',
  preset: 'theme_preset',
  radius: 'theme_radius',
  font: 'theme_font',
  sidebarVariant: 'sidebar_variant',
} as const

export const VALID_THEME_PRESETS: readonly ThemePreset[] = [
  'default',
  'anthropic',
  'rose-garden',
  'lake-view',
  'sunset-glow',
  'forest-whisper',
  'ocean-breeze',
  'lavender-dream',
  'neutral',
] as const

export const VALID_THEME_RADII: readonly ThemeRadius[] = ['none', 'sm', 'md', 'lg'] as const
export const VALID_THEME_FONTS: readonly ThemeFont[] = ['system', 'sans', 'serif'] as const
export const VALID_SIDEBAR_VARIANTS: readonly SidebarVariant[] = [
  'sidebar',
  'inset',
  'floating',
] as const

export const DEFAULT_SIDEBAR_VARIANT: SidebarVariant = 'sidebar'

const PRESET_TO_PRIMARY: Readonly<Record<ThemePreset, SiteThemePrimary>> = {
  default: 'blue',
  anthropic: 'orange',
  'rose-garden': 'rose',
  'lake-view': 'emerald',
  'sunset-glow': 'amber',
  'forest-whisper': 'green',
  'ocean-breeze': 'sky',
  'lavender-dream': 'violet',
  neutral: 'black',
}

const RADIUS_TO_REM: Readonly<Record<ThemeRadius, SiteThemeRadius>> = {
  none: 0,
  sm: 0.25,
  md: 0.375,
  lg: 0.5,
}

const FONT_TO_SITE_FONT: Readonly<Record<ThemeFont, SiteThemeFont>> = {
  system: 'system',
  sans: 'inter',
  serif: 'system',
}

function safeGetStorageItem(key: string): string | null {
  try {
    if (typeof localStorage === 'undefined') return null
    return localStorage.getItem(key)
  } catch {
    return null
  }
}

function safeSetStorageItem(key: string, value: string): void {
  try {
    if (typeof localStorage === 'undefined') return
    localStorage.setItem(key, value)
  } catch {
    // Ignore storage errors (private mode / quota / jsdom restrictions)
  }
}

function safeRemoveStorageItem(key: string): void {
  try {
    if (typeof localStorage === 'undefined') return
    localStorage.removeItem(key)
  } catch {
    // Ignore storage errors
  }
}

function readStoredPreset(): ThemePreset {
  const saved = safeGetStorageItem(THEME_STORAGE_KEYS.preset)
  if (saved && (VALID_THEME_PRESETS as readonly string[]).includes(saved)) {
    return saved as ThemePreset
  }
  return 'default'
}

function readStoredRadius(): ThemeRadius {
  const saved = safeGetStorageItem(THEME_STORAGE_KEYS.radius)
  if (saved && (VALID_THEME_RADII as readonly string[]).includes(saved)) {
    return saved as ThemeRadius
  }
  return 'md'
}

function readStoredFont(): ThemeFont {
  const saved = safeGetStorageItem(THEME_STORAGE_KEYS.font)
  if (saved && (VALID_THEME_FONTS as readonly string[]).includes(saved)) {
    return saved as ThemeFont
  }
  return 'system'
}

function readStoredSidebarVariant(): SidebarVariant {
  const saved = safeGetStorageItem(THEME_STORAGE_KEYS.sidebarVariant)
  if (saved && (VALID_SIDEBAR_VARIANTS as readonly string[]).includes(saved)) {
    return saved as SidebarVariant
  }
  return DEFAULT_SIDEBAR_VARIANT
}

function syncArcoThemeAttribute(shouldUseDark: boolean): void {
  // Temporary Phase 2–3 sync for remaining unmigrated Arco Design components.
  if (typeof document === 'undefined' || !document.body) return
  if (shouldUseDark) {
    document.body.setAttribute('arco-theme', 'dark')
  } else {
    document.body.removeAttribute('arco-theme')
  }
}

function syncLegacyDataAttributes(
  presetValue: ThemePreset,
  radiusValue: ThemeRadius,
  fontValue: ThemeFont,
): void {
  if (typeof document === 'undefined' || !document.documentElement) return
  const root = document.documentElement
  root.setAttribute('data-theme-preset', presetValue)
  root.setAttribute('data-theme-radius', radiusValue)
  root.setAttribute('data-theme-font', fontValue)
}

function buildStoredSiteThemeOverrides(base: Readonly<SiteThemeSettings>): SiteThemeSettings {
  const next: SiteThemeSettings = { ...base }
  const storedPreset = safeGetStorageItem(THEME_STORAGE_KEYS.preset)
  if (storedPreset && (VALID_THEME_PRESETS as readonly string[]).includes(storedPreset)) {
    next.theme_primary = PRESET_TO_PRIMARY[storedPreset as ThemePreset]
  }
  const storedRadius = safeGetStorageItem(THEME_STORAGE_KEYS.radius)
  if (storedRadius && (VALID_THEME_RADII as readonly string[]).includes(storedRadius)) {
    next.theme_radius = RADIUS_TO_REM[storedRadius as ThemeRadius]
  }
  const storedFont = safeGetStorageItem(THEME_STORAGE_KEYS.font)
  if (storedFont && (VALID_THEME_FONTS as readonly string[]).includes(storedFont)) {
    next.theme_font = FONT_TO_SITE_FONT[storedFont as ThemeFont]
  }
  return next
}

export function applyStoredThemeToDom(): void {
  if (typeof document === 'undefined' || !document.documentElement) return

  const presetValue = readStoredPreset()
  const radiusValue = readStoredRadius()
  const fontValue = readStoredFont()

  applySiteTheme(buildStoredSiteThemeOverrides(DEFAULT_SITE_THEME), { colorMode: true })
  syncLegacyDataAttributes(presetValue, radiusValue, fontValue)
  syncArcoThemeAttribute(document.documentElement.classList.contains('dark'))
}

export const useThemeStore = defineStore('theme', () => {
  const colorMode = useSiteColorMode()
  const siteTheme = useSiteTheme()

  // ==================== State ====================

  const preset = ref<ThemePreset>(readStoredPreset())
  const radius = ref<ThemeRadius>(readStoredRadius())
  const font = ref<ThemeFont>(readStoredFont())
  const sidebarVariant = ref<SidebarVariant>(readStoredSidebarVariant())
  const commandMenuOpen = ref<boolean>(false)
  const configDrawerOpen = ref<boolean>(false)

  // ==================== Computed ====================

  const mode = computed<ThemeMode>(() => colorMode.preference.value)
  const isDark = computed<boolean>(() => colorMode.isDark.value)

  // ==================== Helpers ====================

  function syncDom(): void {
    syncLegacyDataAttributes(preset.value, radius.value, font.value)
    syncArcoThemeAttribute(isDark.value)
  }

  // ==================== Actions ====================

  function init(): void {
    preset.value = readStoredPreset()
    radius.value = readStoredRadius()
    font.value = readStoredFont()
    sidebarVariant.value = readStoredSidebarVariant()

    siteTheme.apply(buildStoredSiteThemeOverrides(siteTheme.theme.value), { colorMode: true })
    syncDom()
  }

  function setMode(m: ThemeMode): void {
    colorMode.setPreference(m)
    syncArcoThemeAttribute(isDark.value)
  }

  function toggleDark(): void {
    colorMode.toggle()
    syncArcoThemeAttribute(isDark.value)
  }

  function setPreset(p: ThemePreset): void {
    preset.value = p
    safeSetStorageItem(THEME_STORAGE_KEYS.preset, p)
    siteTheme.apply({
      ...siteTheme.theme.value,
      theme_primary: PRESET_TO_PRIMARY[p],
    })
    syncDom()
  }

  function setRadius(r: ThemeRadius): void {
    radius.value = r
    safeSetStorageItem(THEME_STORAGE_KEYS.radius, r)
    siteTheme.apply({
      ...siteTheme.theme.value,
      theme_radius: RADIUS_TO_REM[r],
    })
    syncDom()
  }

  function setFont(f: ThemeFont): void {
    font.value = f
    safeSetStorageItem(THEME_STORAGE_KEYS.font, f)
    siteTheme.apply({
      ...siteTheme.theme.value,
      theme_font: FONT_TO_SITE_FONT[f],
    })
    syncDom()
  }

  function setSidebarVariant(v: SidebarVariant): void {
    sidebarVariant.value = v
    safeSetStorageItem(THEME_STORAGE_KEYS.sidebarVariant, v)
  }

  function setCommandMenuOpen(v: boolean): void {
    commandMenuOpen.value = v
  }

  function setConfigDrawerOpen(v: boolean): void {
    configDrawerOpen.value = v
  }

  function resetAll(): void {
    preset.value = 'default'
    radius.value = 'md'
    font.value = 'system'
    sidebarVariant.value = DEFAULT_SIDEBAR_VARIANT

    safeRemoveStorageItem(THEME_STORAGE_KEYS.mode)
    safeRemoveStorageItem(THEME_STORAGE_KEYS.preset)
    safeRemoveStorageItem(THEME_STORAGE_KEYS.radius)
    safeRemoveStorageItem(THEME_STORAGE_KEYS.font)
    safeRemoveStorageItem(THEME_STORAGE_KEYS.sidebarVariant)

    siteTheme.apply(DEFAULT_SITE_THEME, { colorMode: true })
    syncDom()
  }

  return {
    // State
    mode,
    preset,
    radius,
    font,
    sidebarVariant,
    commandMenuOpen,
    configDrawerOpen,

    // Computed
    isDark,

    // Actions
    init,
    setMode,
    toggleDark,
    setPreset,
    setRadius,
    setFont,
    setSidebarVariant,
    setCommandMenuOpen,
    setConfigDrawerOpen,
    resetAll,
  }
})
