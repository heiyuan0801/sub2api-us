import type { RegistrationAttribution, RegistrationSource } from '@/types/operations'

const storageKey = 'sub2api_registration_utm'
const persistentTouchKey = 'sub2api_registration_touch_v1'
const oauthStorageKey = 'sub2api_oauth_registration_attribution'
const touchTTLMs = 30 * 24 * 60 * 60 * 1000 // 30-day first-touch attribution window

const utmKeys = ['utm_source', 'utm_medium', 'utm_campaign', 'utm_content', 'utm_term'] as const
const clickIdKeys = [
  'gclid',
  'gbraid',
  'wbraid',
  'msclkid',
  'fbclid',
  'ttclid',
  'yclid',
  'twclid',
  'rdt_cid',
  'li_fat_id',
] as const

type StoredTouch = Pick<
  RegistrationAttribution,
  | 'utm_source'
  | 'utm_medium'
  | 'utm_campaign'
  | 'utm_content'
  | 'utm_term'
  | 'referrer_host'
  | 'referrer_url'
  | 'landing_path'
  | 'click_id_type'
>

interface PersistentTouchRecord {
  captured_at: number
  touch: StoredTouch
}

export interface LandingCaptureOptions {
  pathname?: string
  referrer?: string
  currentHost?: string
  includeRootLanding?: boolean
  persistToLocalStorage?: boolean
}

function clean(value: string | null | undefined, length: number): string {
  return [...(value ?? '').replace(/\p{Cc}/gu, '').trim()].slice(0, length).join('')
}

export const registrationUTMValueLimit = 64

export function normalizeRegistrationUTMValue(value: string | null | undefined): string {
  return clean(value, registrationUTMValueLimit)
}

function normalizeHost(host: string): string {
  return host
    .toLowerCase()
    .trim()
    .replace(/\.$/, '')
    .replace(/^(www|m|mobile|l|lm|old|away)\./, '')
}

function isAuthInternalPath(path: string): boolean {
  const lower = path.toLowerCase()
  return (
    lower === '/login' ||
    lower === '/register' ||
    lower === '/email-verify' ||
    lower === '/forgot-password' ||
    lower === '/reset-password' ||
    lower.startsWith('/auth/')
  )
}

function sanitizeLandingPath(rawPath: string | undefined, includeRootLanding: boolean): string {
  const cleaned = clean(rawPath, 240).split(/[?#]/)[0].trim()
  if (!cleaned || !cleaned.startsWith('/')) return ''
  const normalized = cleaned.length > 1 ? cleaned.replace(/\/+$/, '') : '/'
  if (isAuthInternalPath(normalized)) return ''
  if (!includeRootLanding && normalized === '/') return ''
  return normalized
}

function parseExternalReferrer(
  rawReferrer: string | undefined,
  currentHost: string | undefined
): { referrer_host?: string; referrer_url?: string } {
  const trimmed = clean(rawReferrer, 320)
  if (!trimmed) return {}
  try {
    const parsed = new URL(trimmed)
    if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') return {}
    const refHost = normalizeHost(parsed.hostname)
    if (!refHost || !refHost.includes('.')) return {}
    const selfHost = normalizeHost(currentHost || '')
    if (selfHost && (refHost === selfHost || refHost.endsWith(`.${selfHost}`) || selfHost.endsWith(`.${refHost}`))) {
      return {}
    }
    const sanitizedUrl = clean(`${parsed.protocol}//${parsed.host}${parsed.pathname}`, 320)
    return {
      referrer_host: clean(refHost, 160),
      referrer_url: sanitizedUrl || undefined,
    }
  } catch {
    return {}
  }
}

function extractTouch(search: string, options: LandingCaptureOptions): StoredTouch {
  const params = new URLSearchParams(search)
  const touch: StoredTouch = {}

  for (const key of utmKeys) {
    const value = normalizeRegistrationUTMValue(params.get(key))
    if (value) touch[key] = value
  }

  // Detect ad/platform click IDs (gclid, fbclid, yclid, msclkid, ttclid, etc.)
  for (const cid of clickIdKeys) {
    if (clean(params.get(cid), 120)) {
      touch.click_id_type = cid
      break
    }
  }

  // Fallback for ?ref=foo or ?via=foo when explicit utm_source is absent
  if (!touch.utm_source) {
    const refParam = normalizeRegistrationUTMValue(params.get('ref') || params.get('via'))
    if (refParam && !/^[0-9a-f]{8,}$/i.test(refParam)) {
      touch.utm_source = refParam
      if (!touch.click_id_type) {
        touch.click_id_type = 'ref'
      }
    }
  }

  const referrerRaw = options.referrer !== undefined
    ? options.referrer
    : (typeof document !== 'undefined' ? document.referrer : '')
  const currentHostRaw = options.currentHost !== undefined
    ? options.currentHost
    : (typeof window !== 'undefined' ? window.location.hostname : '')
  const externalRef = parseExternalReferrer(referrerRaw, currentHostRaw)
  if (externalRef.referrer_host) {
    touch.referrer_host = externalRef.referrer_host
    if (externalRef.referrer_url) {
      touch.referrer_url = externalRef.referrer_url
    }
  }

  const pathnameRaw = options.pathname !== undefined
    ? options.pathname
    : (typeof window !== 'undefined' ? window.location.pathname : '')
  const landingPath = sanitizeLandingPath(pathnameRaw, Boolean(options.includeRootLanding))
  if (landingPath) {
    touch.landing_path = landingPath
  }

  return touch
}

function hasStrongExternalSignal(touch: StoredTouch | null | undefined): boolean {
  if (!touch) return false
  return Boolean(touch.utm_source || touch.click_id_type || touch.referrer_host)
}

function readPersistentTouch(): StoredTouch | null {
  try {
    const raw = localStorage.getItem(persistentTouchKey)
    if (!raw) return null
    const parsed = JSON.parse(raw) as Partial<PersistentTouchRecord>
    if (typeof parsed.captured_at !== 'number' || !parsed.touch || typeof parsed.touch !== 'object') {
      return null
    }
    if (Date.now() - parsed.captured_at > touchTTLMs) {
      localStorage.removeItem(persistentTouchKey)
      return null
    }
    return parsed.touch
  } catch {
    return null
  }
}

function writePersistentTouch(touch: StoredTouch): void {
  try {
    const record: PersistentTouchRecord = {
      captured_at: Date.now(),
      touch,
    }
    localStorage.setItem(persistentTouchKey, JSON.stringify(record))
  } catch { /* storage quota or private mode */ }
}

function readSessionTouch(): StoredTouch | null {
  try {
    const raw = sessionStorage.getItem(storageKey)
    if (!raw) return null
    const parsed = JSON.parse(raw)
    return parsed && typeof parsed === 'object' ? (parsed as StoredTouch) : null
  } catch {
    return null
  }
}

function writeSessionTouch(touch: StoredTouch): void {
  try {
    sessionStorage.setItem(storageKey, JSON.stringify(touch))
  } catch { /* optional */ }
}

function mergeTouch(existing: StoredTouch | null, incoming: StoredTouch): StoredTouch {
  if (!existing) return incoming
  // First-touch wins when existing already has a strong external signal;
  // otherwise upgrade a weak/direct touch with a newly arrived external/UTM signal.
  if (hasStrongExternalSignal(existing)) {
    return {
      ...incoming,
      ...existing,
    }
  }
  if (hasStrongExternalSignal(incoming)) {
    return {
      ...existing,
      ...incoming,
    }
  }
  return existing.landing_path ? existing : { ...existing, ...incoming }
}

function captureTouch(search: string, options: LandingCaptureOptions): void {
  try {
    const incoming = extractTouch(search, options)
    const existingSession = readSessionTouch()
    const existingPersistent = options.persistToLocalStorage ? readPersistentTouch() : null
    const existing = existingSession || existingPersistent

    if (!Object.keys(incoming).length) {
      if (existingPersistent && !existingSession) {
        writeSessionTouch(existingPersistent)
      }
      return
    }

    const merged = mergeTouch(existing, incoming)
    if (Object.keys(merged).length) {
      writeSessionTouch(merged)
      if (options.persistToLocalStorage) {
        writePersistentTouch(merged)
      }
    }
  } catch { /* attribution is optional */ }
}

/**
 * Called once during app bootstrap (main.ts) to capture the user's true first-touch
 * landing page, external referrer, ad click ID, and UTM parameters with 30-day persistence.
 */
export function captureInitialLandingAttribution(
  search?: string,
  options?: Omit<LandingCaptureOptions, 'includeRootLanding' | 'persistToLocalStorage'>
): void {
  const effectiveSearch = search !== undefined
    ? search
    : (typeof window !== 'undefined' ? window.location.search : '')
  captureTouch(effectiveSearch, {
    ...options,
    includeRootLanding: true,
    persistToLocalStorage: true,
  })
}

export function captureRegistrationCampaign(search: string, options?: LandingCaptureOptions): void {
  captureTouch(search, {
    includeRootLanding: false,
    persistToLocalStorage: false,
    ...options,
  })
}

export function buildRegistrationAttribution(
  source?: RegistrationSource | '',
  note?: string
): RegistrationAttribution | undefined {
  captureRegistrationCampaign(typeof window !== 'undefined' ? window.location.search : '')
  const result: RegistrationAttribution = {}
  try {
    const cached: StoredTouch = readSessionTouch() || readPersistentTouch() || {}
    for (const key of utmKeys) {
      const value = typeof cached[key] === 'string' ? normalizeRegistrationUTMValue(cached[key]) : ''
      if (value) result[key] = value
    }
    if (typeof cached.referrer_host === 'string' && clean(cached.referrer_host, 160)) {
      result.referrer_host = clean(cached.referrer_host, 160)
    }
    if (typeof cached.referrer_url === 'string' && clean(cached.referrer_url, 320)) {
      result.referrer_url = clean(cached.referrer_url, 320)
    }
    if (typeof cached.landing_path === 'string' && clean(cached.landing_path, 240)) {
      result.landing_path = clean(cached.landing_path, 240)
    }
    if (typeof cached.click_id_type === 'string' && clean(cached.click_id_type, 32)) {
      result.click_id_type = clean(cached.click_id_type, 32)
    }
  } catch { /* still accept the manually selected source */ }
  if (source) {
    result.selected_source = source
    const sourceNote = source === 'other' ? clean(note, 140) : ''
    if (sourceNote) result.source_note = sourceNote
  }
  return Object.keys(result).length ? result : undefined
}

export function clearRegistrationCampaign(): void {
  try {
    sessionStorage.removeItem(storageKey)
    sessionStorage.removeItem(oauthStorageKey)
    localStorage.removeItem(persistentTouchKey)
  } catch { /* optional */ }
}

export function storeOAuthRegistrationAttribution(value?: RegistrationAttribution) {
  try {
    if (value) sessionStorage.setItem(oauthStorageKey, JSON.stringify(value))
    else sessionStorage.removeItem(oauthStorageKey)
  } catch { /* optional */ }
}

export function oauthRegistrationAttributionPayload(): { registration_attribution?: RegistrationAttribution } {
  try {
    const attribution = sessionStorage.getItem(oauthStorageKey)
    if (attribution) return { registration_attribution: JSON.parse(attribution) }
  } catch { /* optional */ }
  return {}
}
