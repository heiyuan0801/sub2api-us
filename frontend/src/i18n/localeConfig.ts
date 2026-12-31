export const availableLocales = [
  { code: 'en', tag: 'en', name: 'English', flag: '🇺🇸', socialTag: 'en_US' },
  { code: 'zh', tag: 'zh-Hans', name: '简体中文', flag: '🇨🇳', socialTag: 'zh_CN' },
  { code: 'zh-TW', tag: 'zh-Hant', name: '繁體中文', flag: '🇨🇳', socialTag: 'zh_TW' },
  { code: 'ja', tag: 'ja', name: '日本語', flag: '🇯🇵', socialTag: 'ja_JP' },
  { code: 'ko', tag: 'ko', name: '한국어', flag: '🇰🇷', socialTag: 'ko_KR' },
  { code: 'es', tag: 'es', name: 'Español', flag: '🇪🇸', socialTag: 'es_ES' },
  { code: 'fr', tag: 'fr', name: 'Français', flag: '🇫🇷', socialTag: 'fr_FR' },
  { code: 'de', tag: 'de', name: 'Deutsch', flag: '🇩🇪', socialTag: 'de_DE' },
  { code: 'pt-BR', tag: 'pt-BR', name: 'Português (BR)', flag: '🇧🇷', socialTag: 'pt_BR' },
] as const

export type LocaleCode = typeof availableLocales[number]['code']
export const DEFAULT_LOCALE: LocaleCode = 'en'

export function isLocaleCode(value: unknown): value is LocaleCode {
  return availableLocales.some(locale => locale.code === value)
}

export function matchBrowserLocale(language: string | null | undefined): LocaleCode | undefined {
  const tag = (language ?? '').trim().replace(/_/g, '-').toLowerCase()
  if (!tag) return undefined
  if (/^zh-(?:hant|tw|hk|mo)(?:-|$)/.test(tag)) return 'zh-TW'
  if (/^pt(?:-|$)/.test(tag)) return 'pt-BR'
  const primary = tag.split('-')[0]
  return isLocaleCode(primary) ? primary : undefined
}

export function localeHasPublicUrl(path: string): boolean {
  return /^\/(?:home|model-plaza|model-market|models|plans|subscription-pricing|pricing|compare|guides|quickstart|download|status|support|terms|privacy|refund-policy|legal\/tokushoho|docs(?:\/[a-z0-9-]+)?)\/?$/.test(path)
    || /^\/models\/.+/.test(path)
    || /^\/pricing\/[a-z0-9_-]+\/?$/i.test(path)
    || /^\/compare\/[a-z0-9_-]+\/?$/i.test(path)
    || /^\/guides\/[a-z0-9_-]+\/?$/i.test(path)
    || /^\/blog(?:\/(?:[\p{L}\p{N}-]|%[\da-f]{2})+)?\/?$/iu.test(path)
}

function extractQueryString(searchOrFullPath: string): string {
  if (!searchOrFullPath) return ''
  const hashIndex = searchOrFullPath.indexOf('#')
  const withoutHash = hashIndex >= 0 ? searchOrFullPath.slice(0, hashIndex) : searchOrFullPath
  const qIndex = withoutHash.indexOf('?')
  if (qIndex >= 0) return withoutHash.slice(qIndex + 1)
  return withoutHash.startsWith('?') ? withoutHash.slice(1) : withoutHash
}

export function hasEmbeddedParam(searchOrFullPath: string): boolean {
  const query = extractQueryString(searchOrFullPath)
  if (!query || !query.includes('=')) return false
  return new URLSearchParams(query).get('embedded') === '1'
}

/**
 * Returns true for public SEO routes where language MUST be strictly URL-driven
 * (never overridden by browser Accept-Language or localStorage preference).
 * Excludes authenticated/embedded paths such as /docs/batch-image and ?embedded=1.
 */
export function isPublicSeoPath(pathname: string, searchOrFullPath = ''): boolean {
  if (hasEmbeddedParam(searchOrFullPath)) return false
  const normalized = pathname || '/'
  if (normalized === '/') return true
  if (/^\/docs\/batch-image\/?$/.test(normalized)) return false
  return localeHasPublicUrl(normalized)
}

/**
 * Resolves the URL-deterministic locale for a public SEO path:
 * explicit supported ?lang=<code> wins; otherwise defaults to DEFAULT_LOCALE ('en').
 * Returns undefined for non-SEO routes (console, auth, embedded).
 */
export function resolvePublicSeoLocale(
  pathname: string,
  searchOrFullPath = '',
  explicitLang?: unknown
): LocaleCode | undefined {
  if (!isPublicSeoPath(pathname, searchOrFullPath)) return undefined
  const requested = explicitLang !== undefined
    ? explicitLang
    : new URLSearchParams(extractQueryString(searchOrFullPath)).get('lang')
  return isLocaleCode(requested) ? requested : DEFAULT_LOCALE
}

/** Keeps existing query arguments and anchors when linking to a localized public page. */
export function localizedPublicPath(path: string, locale: string): string {
  const url = new URL(path, 'https://public.invalid')
  if (localeHasPublicUrl(url.pathname) && !/^\/docs\/batch-image\/?$/.test(url.pathname) && !hasEmbeddedParam(url.search) && isLocaleCode(locale)) {
    if (locale === DEFAULT_LOCALE) url.searchParams.delete('lang')
    else url.searchParams.set('lang', locale)
  }
  return url.pathname + url.search + url.hash
}
