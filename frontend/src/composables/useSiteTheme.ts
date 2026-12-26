import { computed, nextTick, readonly, ref } from 'vue'
import { THEME_SWITCHING_ATTR } from '@/theme/switching'
import {
  PALETTE_SHADES,
  paletteColor,
  paletteHex,
  paletteRgbChannels,
  type ChromaticPaletteName,
  type PaletteName,
  type PaletteShade
} from '@/theme/palettes'
import { DEFAULT_SITE_THEME, THEME_MODE_OPTIONS, normalizeSiteTheme, pick, type SiteThemeSettings, type ThemeFont, type ThemeMode } from '@/theme/settings'
import { getAppRuntimeContext } from '@runtime/context'
export * from '@/theme/settings'

const SYSTEM_FONT_STACK = "system-ui, -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', sans-serif"

/**
 * Font-family stacks only; this module writes no @font-face and fetches nothing.
 * Public Sans and Inter are self-hosted, latin only, by src/styles/fonts.css;
 * Chinese text falls through to PingFang SC / Microsoft YaHei.
 */
export const THEME_FONT_STACKS: Readonly<Record<ThemeFont, string | null>> = {
  system: null,
  'public-sans': `'Public Sans', ${SYSTEM_FONT_STACK}`,
  inter: `'Inter', ${SYSTEM_FONT_STACK}`,
  'noto-sans-sc': `'Noto Sans SC', ${SYSTEM_FONT_STACK}`
}

export const SITE_THEME_STYLE_ID = 'site-theme-vars'

const CONSOLE_SCOPE = ':is(.console-signal, body.has-console-signal > .modal-overlay, body.has-console-signal > .dialog-overlay, body.has-console-signal > .select-dropdown-portal, body.has-console-signal > .account-popover)'
const LIGHT = 'html:root:not(.dark)'
const DARK = 'html:root.dark'

type Vars = Record<string, string>

function rule(selector: string, vars: Vars): string {
  return `${selector}{${Object.entries(vars).map(([name, value]) => `${name}:${value};`).join('')}}`
}

function scale(prefix: string, palette: PaletteName, value: (palette: PaletteName, shade: PaletteShade) => string): Vars {
  return Object.fromEntries(PALETTE_SHADES.map((shade) => [`${prefix}-${shade}`, value(palette, shade)]))
}

export function buildSiteThemeCss(input: unknown): string {
  const theme = normalizeSiteTheme(input)
  const neutral = theme.theme_neutral
  const chromatic: ChromaticPaletteName | null = theme.theme_primary === 'black' ? null : theme.theme_primary
  const primary: PaletteName = chromatic ?? neutral
  const neutralScale = scale('--ui-color-neutral', neutral, paletteColor)
  const lightPrimary = chromatic
    ? 'color-mix(in oklab, var(--ui-color-primary-600) 84%, var(--ui-color-neutral-600))'
    : paletteColor(neutral, 800)
  const darkPrimary = chromatic
    ? 'color-mix(in oklab, var(--ui-color-primary-400) 84%, var(--ui-color-neutral-400))'
    : '#e6e6e9'
  const light: Vars = {
    ...scale('--ui-color-primary', primary, paletteColor),
    ...neutralScale,
    '--ui-primary': lightPrimary
  }
  const dark: Vars = {
    ...scale('--ui-color-primary', primary, paletteColor),
    ...neutralScale,
    '--ui-primary': darkPrimary
  }
  if (neutral !== DEFAULT_SITE_THEME.theme_neutral) {
    Object.assign(dark, {
      '--app-page-bg': 'color-mix(in oklab, var(--ui-color-neutral-950) 32%, #090909)',
      '--app-sidebar-bg': 'color-mix(in oklab, var(--ui-color-neutral-950) 36%, #0c0c0c)',
      '--ui-bg': 'color-mix(in oklab, var(--ui-color-neutral-950) 38%, #121213)',
      '--ui-bg-muted': 'color-mix(in oklab, var(--ui-color-neutral-900) 32%, #171719)',
      '--ui-bg-elevated': 'color-mix(in oklab, var(--ui-color-neutral-900) 36%, #1e1e21)',
      '--ui-bg-accented': 'color-mix(in oklab, var(--ui-color-neutral-800) 36%, #27272b)',
      '--ui-border': 'color-mix(in oklab, var(--ui-color-neutral-700) 32%, #2a2a2e)',
      '--ui-border-muted': 'color-mix(in oklab, var(--ui-color-neutral-800) 28%, #1c1c1e)',
      '--ui-border-accented': 'color-mix(in oklab, var(--ui-color-neutral-700) 36%, #343438)'
    })
  }
  light['--ui-radius'] = dark['--ui-radius'] = `${theme.theme_radius}rem`
  const fontStack = THEME_FONT_STACKS[theme.theme_font]
  if (fontStack) light['--font-sans'] = dark['--font-sans'] = fontStack

  const rules: string[] = []
  if (chromatic) {
    const lightHex = (shade: PaletteShade) => paletteHex(chromatic, shade)
    const lightRgb = (shade: PaletteShade, alpha: number) => `rgb(${paletteRgbChannels(chromatic, shade)} / ${alpha})`
    const darkHex = (shade: PaletteShade) => paletteHex(chromatic, shade)
    const darkRgb = (shade: PaletteShade, alpha: number) => `rgb(${paletteRgbChannels(chromatic, shade)} / ${alpha})`
    Object.assign(dark, scale('--c-primary', chromatic, paletteRgbChannels))
    Object.assign(light, scale('--c-primary', chromatic, paletteRgbChannels), {
      '--ui-sakura': lightHex(500),
      '--ui-halo': `0 0 0 3px ${lightRgb(500, 0.2)}`,
      '--ui-btn': `linear-gradient(180deg, ${lightHex(600)} 0%, ${lightHex(700)} 100%)`,
      '--ui-btn-hover': `linear-gradient(180deg, ${lightHex(500)} 0%, ${lightHex(600)} 100%)`
    })
    rules.push(rule(`${LIGHT} ${CONSOLE_SCOPE}`, {
      '--signal-accent': lightPrimary,
      '--signal-command': lightPrimary,
      '--signal-command-hover': lightHex(700),
      '--signal-sakura': lightHex(500),
      '--signal-hero-mark': lightPrimary
    }))
    rules.push(rule(`${DARK} ${CONSOLE_SCOPE}`, {
      '--signal-accent': darkPrimary,
      '--signal-on-accent': 'var(--ui-text-inverted)',
      '--signal-accent-soft': darkRgb(400, 0.13),
      '--signal-command': darkPrimary,
      '--signal-command-text': 'var(--ui-text-inverted)',
      '--signal-command-hover': darkHex(300),
      '--signal-nav-active': 'var(--ui-bg-elevated)',
      '--signal-nav-active-text': 'var(--ui-text-highlighted)',
      '--signal-nav-brand': 'var(--ui-text-highlighted)',
      '--signal-hero-mark': darkPrimary,
      '--signal-sakura': darkPrimary
    }))
  } else {
    Object.assign(light, scale('--c-primary', neutral, paletteRgbChannels))
    Object.assign(dark, scale('--c-primary', neutral, paletteRgbChannels))
    rules.push(rule(`${LIGHT} ${CONSOLE_SCOPE}`, {
      '--signal-accent': paletteHex(neutral, 800),
      '--signal-command': paletteHex(neutral, 800),
      '--signal-command-hover': paletteHex(neutral, 700),
      '--signal-sakura': paletteHex(neutral, 500),
      '--signal-hero-mark': paletteHex(neutral, 800)
    }))
    rules.push(rule(`${DARK} ${CONSOLE_SCOPE}`, {
      '--signal-accent': '#e6e6e9',
      '--signal-on-accent': 'var(--ui-text-inverted)',
      '--signal-accent-soft': 'rgb(230 230 233 / 0.11)',
      '--signal-command': '#e6e6e9',
      '--signal-command-text': 'var(--ui-text-inverted)',
      '--signal-command-hover': '#ffffff',
      '--signal-nav-active': 'var(--ui-bg-elevated)',
      '--signal-nav-active-text': 'var(--ui-text-highlighted)',
      '--signal-nav-brand': 'var(--ui-text-highlighted)',
      '--signal-hero-mark': 'var(--ui-text-highlighted)',
      '--signal-sakura': 'var(--ui-text)'
    }))
  }
  rules.unshift(rule(LIGHT, light), rule(DARK, dark))
  if (fontStack) rules.push(`html:root,html:root ${CONSOLE_SCOPE}{font-family:var(--font-sans);}`)
  return rules.join('\n')
}

const standaloneTheme = ref<SiteThemeSettings>({ ...DEFAULT_SITE_THEME })
const standaloneVisitorMode = ref<ThemeMode | null>(savedVisitorMode())

function currentTheme() {
  const runtime = getAppRuntimeContext()
  return runtime ? (runtime.siteTheme ??= ref({ ...DEFAULT_SITE_THEME })) : standaloneTheme
}

function currentVisitorMode() {
  const runtime = getAppRuntimeContext()
  return runtime ? (runtime.visitorMode ??= ref<ThemeMode | null>(savedVisitorMode())) : standaloneVisitorMode
}

function writeTheme(theme: SiteThemeSettings): void {
  if (typeof document === 'undefined') return
  const css = buildSiteThemeCss(theme)
  let style = document.getElementById(SITE_THEME_STYLE_ID)
  if (!(style instanceof HTMLStyleElement)) {
    style?.remove()
    style = document.createElement('style')
    style.id = SITE_THEME_STYLE_ID
    document.head.appendChild(style)
  }
  if (style.textContent === css) return
  style.textContent = css
  if (theme.theme_neutral !== DEFAULT_SITE_THEME.theme_neutral && lastSyncedDark !== null) {
    scheduleResolvedThemeColorSync(lastSyncedDark)
  }
}

function savedVisitorMode(): ThemeMode | null {
  try {
    const saved = localStorage.getItem('theme')
    return saved === 'light' || saved === 'dark' || saved === 'system' ? saved : null
  } catch {
    return null
  }
}

const DARK_QUERY = '(prefers-color-scheme: dark)'

const DEFAULT_THEME_COLOR_LIGHT = '#f6f6f7'
const DEFAULT_THEME_COLOR_DARK = '#090909'
let lastSyncedDark: boolean | null = null
let themeColorRafId = 0

function writeThemeColorMeta(color: string): void {
  if (typeof document === 'undefined') return
  let tags = document.querySelectorAll<HTMLMetaElement>('meta[name="theme-color"]')
  if (tags.length === 0) {
    const tag = document.createElement('meta')
    tag.name = 'theme-color'
    document.head.appendChild(tag)
    tags = document.querySelectorAll<HTMLMetaElement>('meta[name="theme-color"]')
  }
  tags.forEach((tag) => {
    if (tag.content !== color) tag.content = color
  })
}

function scheduleResolvedThemeColorSync(expectedDark: boolean): void {
  if (typeof document === 'undefined' || typeof requestAnimationFrame !== 'function') return
  if (themeColorRafId && typeof cancelAnimationFrame === 'function') {
    cancelAnimationFrame(themeColorRafId)
  }
  themeColorRafId = requestAnimationFrame(() => {
    themeColorRafId = 0
    if (typeof document === 'undefined') return
    if (document.documentElement.classList.contains('dark') !== expectedDark) return
    const resolved = getComputedStyle(document.documentElement).getPropertyValue('--app-page-bg').trim()
    if (resolved) writeThemeColorMeta(resolved)
  })
}

export function syncThemeColor(darkMode?: boolean): void {
  if (typeof document === 'undefined') return
  const dark = darkMode ?? document.documentElement.classList.contains('dark')
  lastSyncedDark = dark
  const fallback = dark ? DEFAULT_THEME_COLOR_DARK : DEFAULT_THEME_COLOR_LIGHT
  writeThemeColorMeta(fallback)
  if (currentTheme().value.theme_neutral !== DEFAULT_SITE_THEME.theme_neutral) {
    scheduleResolvedThemeColorSync(dark)
  }
}

function systemPrefersDark(): boolean {
  return typeof window !== 'undefined' && typeof window.matchMedia === 'function' && window.matchMedia(DARK_QUERY).matches
}

function modeIsDark(mode: ThemeMode): boolean {
  return mode === 'system' ? systemPrefersDark() : mode === 'dark'
}

export function resolveSiteThemeDark(theme: SiteThemeSettings): boolean {
  return modeIsDark(savedVisitorMode() ?? theme.theme_default_mode)
}

const htmlDark = ref(typeof document !== 'undefined' && document.documentElement.classList.contains('dark'))
let colorModeWatched = false

type ViewTransitionLike = { ready: Promise<unknown>; finished: Promise<unknown> }
type ViewTransitionDocument = Document & { startViewTransition?: (update: () => Promise<void>) => ViewTransitionLike }

let activeTransitions = 0
let requestedDark: boolean | null = null
let instantSwitchRafId = 0
let instantSwitchInnerRafId = 0

function clearInstantSwitchRaf(): void {
  if (typeof cancelAnimationFrame === 'function') {
    if (instantSwitchRafId) cancelAnimationFrame(instantSwitchRafId)
    if (instantSwitchInnerRafId) cancelAnimationFrame(instantSwitchInnerRafId)
  }
  instantSwitchRafId = 0
  instantSwitchInnerRafId = 0
}

function prefersReducedMotion(): boolean {
  return document.documentElement.classList.contains('motion-reduce') ||
    (typeof window.matchMedia === 'function' && window.matchMedia('(prefers-reduced-motion: reduce)').matches)
}

function syncArcoBodyTheme(dark: boolean): void {
  // Temporary Phase 2–3 sync for remaining unmigrated Arco Design components.
  if (typeof document === 'undefined' || !document.body) return
  if (dark) {
    document.body.setAttribute('arco-theme', 'dark')
  } else {
    document.body.removeAttribute('arco-theme')
  }
}

function applyDarkClass(dark: boolean): void {
  document.documentElement.classList.toggle('dark', dark)
  syncArcoBodyTheme(dark)
  htmlDark.value = dark
  if (dark !== lastSyncedDark) syncThemeColor(dark)
}

function applyDarkInstant(dark: boolean): void {
  const root = document.documentElement
  clearInstantSwitchRaf()
  root.setAttribute(THEME_SWITCHING_ATTR, '')
  applyDarkClass(dark)
  if (typeof requestAnimationFrame === 'function') {
    instantSwitchRafId = requestAnimationFrame(() => {
      instantSwitchRafId = 0
      instantSwitchInnerRafId = requestAnimationFrame(() => {
        instantSwitchInnerRafId = 0
        if (activeTransitions === 0) root.removeAttribute(THEME_SWITCHING_ATTR)
      })
    })
  } else if (activeTransitions === 0) {
    root.removeAttribute(THEME_SWITCHING_ATTR)
  }
}

function effectiveDark(): boolean {
  if (typeof document === 'undefined') return false
  return activeTransitions > 0 && requestedDark !== null ? requestedDark : document.documentElement.classList.contains('dark')
}

function startSwitch(doc: ViewTransitionDocument, dark: boolean): boolean {
  const root = document.documentElement
  clearInstantSwitchRaf()
  activeTransitions++
  let transition: ViewTransitionLike
  try {
    transition = doc.startViewTransition!(async () => {
      if (activeTransitions > 0) root.setAttribute(THEME_SWITCHING_ATTR, '')
      applyDarkClass(requestedDark ?? dark)
      await nextTick()
    })
  } catch {
    activeTransitions = Math.max(0, activeTransitions - 1)
    return false
  }
  const settle = () => {
    activeTransitions = Math.max(0, activeTransitions - 1)
    if (activeTransitions === 0) root.removeAttribute(THEME_SWITCHING_ATTR)
  }
  transition.ready.catch(() => {})
  transition.finished.then(settle, settle)
  return true
}

function setDark(dark: boolean, animate = false): void {
  if (typeof document === 'undefined') return
  const inFlight = activeTransitions > 0
  const wasDark = effectiveDark()
  requestedDark = dark
  if (wasDark === dark) {
    if (!inFlight) applyDarkClass(dark)
    return
  }
  const doc = document as ViewTransitionDocument
  if (animate) {
    if (typeof doc.startViewTransition === 'function' && !prefersReducedMotion() && startSwitch(doc, dark)) return
    applyDarkInstant(dark)
    return
  }
  applyDarkClass(dark)
}

function watchColorMode(): void {
  if (colorModeWatched || typeof document === 'undefined') return
  colorModeWatched = true
  const root = document.documentElement
  htmlDark.value = root.classList.contains('dark')
  syncArcoBodyTheme(htmlDark.value)
  if (htmlDark.value !== lastSyncedDark) syncThemeColor(htmlDark.value)
  if (typeof MutationObserver === 'function') {
    new MutationObserver(() => {
      const dark = root.classList.contains('dark')
      syncArcoBodyTheme(dark)
      if (dark === htmlDark.value && dark === lastSyncedDark) return
      htmlDark.value = dark
      if (dark !== lastSyncedDark) syncThemeColor(dark)
    }).observe(root, { attributes: true, attributeFilter: ['class'] })
  }
  const query = typeof window.matchMedia === 'function' ? window.matchMedia(DARK_QUERY) : null
  query?.addEventListener?.('change', () => {
    if ((savedVisitorMode() ?? currentTheme().value.theme_default_mode) === 'system') setDark(systemPrefersDark(), true)
  })
}

export interface ApplySiteThemeOptions {
  colorMode?: boolean
}

export function applySiteTheme(input: unknown, options: ApplySiteThemeOptions = {}): SiteThemeSettings {
  const theme = normalizeSiteTheme(input)
  currentTheme().value = theme
  writeTheme(theme)
  if (options.colorMode) {
    watchColorMode()
    currentVisitorMode().value = savedVisitorMode()
    setDark(resolveSiteThemeDark(theme))
  }
  return theme
}

export function previewSiteTheme(input: unknown): SiteThemeSettings {
  const theme = normalizeSiteTheme(input)
  writeTheme(theme)
  return theme
}

export function previewSiteThemeMode(mode: unknown): void {
  setDark(modeIsDark(pick(THEME_MODE_OPTIONS, mode, DEFAULT_SITE_THEME.theme_default_mode)), true)
}

export function restoreSiteTheme(options: ApplySiteThemeOptions = {}): SiteThemeSettings {
  return applySiteTheme(currentTheme().value, options)
}

export function useSiteTheme() {
  return {
    theme: readonly(currentTheme()),
    apply: applySiteTheme,
    preview: previewSiteTheme,
    previewMode: previewSiteThemeMode,
    restore: restoreSiteTheme
  }
}

export function setColorModePreference(mode: ThemeMode): void {
  const next = pick(THEME_MODE_OPTIONS, mode, DEFAULT_SITE_THEME.theme_default_mode)
  try {
    localStorage.setItem('theme', next)
    document.cookie = `theme=${next}; Path=/; SameSite=Lax; Max-Age=31536000`
  } catch {
    // Private mode: the choice still applies to this page.
  }
  currentVisitorMode().value = next
  setDark(modeIsDark(next), true)
}

export function toggleColorMode(): void {
  setColorModePreference(effectiveDark() ? 'light' : 'dark')
}

export function useSiteColorMode() {
  watchColorMode()
  currentVisitorMode().value = savedVisitorMode()
  return {
    isDark: readonly(htmlDark),
    preference: computed<ThemeMode>(() => currentVisitorMode().value ?? currentTheme().value.theme_default_mode),
    setPreference: setColorModePreference,
    toggle: toggleColorMode
  }
}
