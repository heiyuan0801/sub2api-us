import { createI18n } from 'vue-i18n'
import { availableLocales, DEFAULT_LOCALE, isLocaleCode, localeHasPublicUrl, matchBrowserLocale, type LocaleCode } from './localeConfig'
import { deepMergeMessages } from './locales/mergeMessages'

export { availableLocales } from './localeConfig'

type LocaleMessages = Record<string, any>
const LOCALE_KEY = 'sub2api_locale'

// Locales split into lightweight public + lazy console/admin bundles.
// Both have complete schema parity enforced by localeKeyCompleteness.spec.ts.
const FULL_SPLIT_LOCALES = new Set<LocaleCode>(['en', 'zh'])

const publicLocaleLoaders: Record<LocaleCode, () => Promise<{ default: LocaleMessages }>> = {
  en: () => import('./locales/en/public'),
  zh: () => import('./locales/zh/public'),
  'zh-TW': () => import('./locales/zh-TW'),
  ja: () => import('./locales/ja'),
  ko: () => import('./locales/ko'),
  es: () => import('./locales/es'),
  fr: () => import('./locales/fr'),
  de: () => import('./locales/de'),
  'pt-BR': () => import('./locales/pt-BR')
}

const consoleLocaleLoaders: Partial<Record<LocaleCode, () => Promise<{ default: LocaleMessages }>>> = {
  en: () => import('./locales/en/console'),
  zh: () => import('./locales/zh/console')
}

function hasEmbeddedParam(searchOrFullPath: string): boolean {
  if (!searchOrFullPath) return false
  const hashIndex = searchOrFullPath.indexOf('#')
  const withoutHash = hashIndex >= 0 ? searchOrFullPath.slice(0, hashIndex) : searchOrFullPath
  const qIndex = withoutHash.indexOf('?')
  const query = qIndex >= 0
    ? withoutHash.slice(qIndex + 1)
    : (withoutHash.startsWith('?') ? withoutHash.slice(1) : withoutHash)
  if (!query || !query.includes('=')) return false
  return new URLSearchParams(query).get('embedded') === '1'
}

/**
 * Returns true only for standalone public routes that render strictly from the
 * lightweight public locale bundle (without console/admin shell strings).
 */
export function isPublicLocalePath(pathname: string, searchOrFullPath = ''): boolean {
  if (hasEmbeddedParam(searchOrFullPath)) return false
  const normalized = pathname || '/'
  if (normalized === '/') return true
  if (/^\/docs\/batch-image\/?$/.test(normalized)) return false
  if (/^\/legal\/[^/]+\/?$/.test(normalized)) return true
  return localeHasPublicUrl(normalized)
}

function getDefaultLocale(): LocaleCode {
  const requested = new URLSearchParams(window.location.search).get('lang')
  if (localeHasPublicUrl(window.location.pathname) && isLocaleCode(requested)) return requested
  return getPreferredLocale()
}

export function getPreferredLocale(): LocaleCode {
  const saved = localStorage.getItem(LOCALE_KEY)
  if (isLocaleCode(saved)) return saved

  for (const language of navigator.languages?.length ? navigator.languages : [navigator.language]) {
    const match = matchBrowserLocale(language)
    if (match) return match
  }
  return DEFAULT_LOCALE
}

export const i18n = createI18n({
  legacy: false,
  locale: getDefaultLocale(),
  fallbackLocale: {
    'zh-TW': [DEFAULT_LOCALE],
    'pt-BR': [DEFAULT_LOCALE],
    default: [DEFAULT_LOCALE]
  },
  messages: {},
  // Additional languages cover the public site. Untranslated console strings fall back to English.
  missingWarn: false,
  fallbackWarn: false,
  warnHtmlMessage: false
})

const loadedPublicMessages = new Map<LocaleCode, LocaleMessages>()
const loadedConsoleMessages = new Map<LocaleCode, LocaleMessages>()
const inFlightPublic = new Map<LocaleCode, Promise<void>>()
const inFlightConsole = new Map<LocaleCode, Promise<void>>()

function syncLocaleMessages(locale: LocaleCode): void {
  const pub = loadedPublicMessages.get(locale)
  const cons = loadedConsoleMessages.get(locale)
  if (pub && cons) {
    i18n.global.setLocaleMessage(locale, deepMergeMessages(pub, cons))
  } else if (pub) {
    i18n.global.setLocaleMessage(locale, pub)
  } else if (cons) {
    i18n.global.setLocaleMessage(locale, cons)
  }
}

async function loadPublicLocaleMessages(locale: LocaleCode): Promise<void> {
  if (loadedPublicMessages.has(locale)) return
  const pending = inFlightPublic.get(locale)
  if (pending) return pending

  const promise = publicLocaleLoaders[locale]()
    .then((module) => {
      loadedPublicMessages.set(locale, module.default)
      syncLocaleMessages(locale)
    })
    .finally(() => {
      inFlightPublic.delete(locale)
    })

  inFlightPublic.set(locale, promise)
  return promise
}

async function loadConsoleLocaleMessages(locale: LocaleCode): Promise<void> {
  const loader = consoleLocaleLoaders[locale]
  if (!loader || loadedConsoleMessages.has(locale)) return
  const pending = inFlightConsole.get(locale)
  if (pending) return pending

  const promise = loader()
    .then((module) => {
      loadedConsoleMessages.set(locale, module.default)
      syncLocaleMessages(locale)
    })
    .finally(() => {
      inFlightConsole.delete(locale)
    })

  inFlightConsole.set(locale, promise)
  return promise
}

export async function loadLocaleMessages(locale: LocaleCode): Promise<void> {
  await loadPublicLocaleMessages(locale)
}

/**
 * Ensures full public + console/admin messages are loaded for the given (or active) locale.
 * Partial locales automatically load English console/admin messages as fallback.
 * Idempotent and deduplicated for concurrent callers.
 */
export async function ensureFullLocaleLoaded(locale?: string): Promise<void> {
  const target: LocaleCode = locale && isLocaleCode(locale) ? locale : getLocale()
  const tasks: Promise<void>[] = [loadPublicLocaleMessages(target)]
  if (consoleLocaleLoaders[target]) {
    tasks.push(loadConsoleLocaleMessages(target))
  } else {
    tasks.push(loadPublicLocaleMessages(DEFAULT_LOCALE), loadConsoleLocaleMessages(DEFAULT_LOCALE))
  }
  await Promise.all(tasks)
}

export async function initI18n(): Promise<void> {
  await setLocale(getLocale(), { persist: false })
}

let localeSwitchSeq = 0

export async function setLocale(
  locale: string,
  options: { persist?: boolean; full?: boolean } = {}
): Promise<void> {
  if (!isLocaleCode(locale)) return
  const seq = ++localeSwitchSeq
  const needsFull = options.full ?? !isPublicLocalePath(window.location.pathname, window.location.search)
  if (needsFull) {
    await ensureFullLocaleLoaded(locale)
  } else if (FULL_SPLIT_LOCALES.has(locale)) {
    await loadPublicLocaleMessages(locale)
  } else {
    await Promise.all([loadPublicLocaleMessages(locale), loadPublicLocaleMessages(DEFAULT_LOCALE)])
  }
  if (seq !== localeSwitchSeq) return
  i18n.global.locale.value = locale
  if (options.persist !== false) localStorage.setItem(LOCALE_KEY, locale)
  document.documentElement.lang = availableLocales.find(item => item.code === locale)?.tag ?? locale
}

export function getLocale(): LocaleCode {
  const current = i18n.global.locale.value
  return isLocaleCode(current) ? current : DEFAULT_LOCALE
}

export default i18n
