/**
 * Lightweight, privacy-respecting device signal helper for registration anti-abuse.
 *
 * Layer 1: Persistent browser device ID (localStorage + SameSite=Lax cookie, mirrored
 *          server-side into an HttpOnly 1-year cookie).
 * Layer 2: Deterministic hardware/rendering fingerprint hash (WebGL GPU + Canvas +
 *          screen geometry + hardware threads/memory + timezone -> 64-char hex digest)
 *          that stays stable across incognito windows and proxy IP switches.
 */

const DEVICE_ID_STORAGE_KEY = 'festival-device'
const DEVICE_ID_COOKIE = 'sub2api_device_id'
const DEVICE_FP_COOKIE = 'sub2api_device_fp'
const ONE_YEAR_SEC = 365 * 24 * 3600
const ONE_DAY_SEC = 24 * 3600

let cachedDeviceId = ''
let cachedFingerprint = ''
let fingerprintPromise: Promise<string> | null = null

function readCookie(name: string): string {
  if (typeof document === 'undefined' || !document.cookie) return ''
  const prefix = `${name}=`
  for (const part of document.cookie.split(';')) {
    const trimmed = part.trim()
    if (trimmed.startsWith(prefix)) {
      return decodeURIComponent(trimmed.slice(prefix.length)).trim()
    }
  }
  return ''
}

function writeCookie(name: string, value: string, maxAgeSec: number): void {
  if (typeof document === 'undefined' || !value) return
  try {
    const secure =
      typeof window !== 'undefined' && window.location?.protocol === 'https:' ? '; Secure' : ''
    document.cookie = `${name}=${encodeURIComponent(value)}; Path=/; Max-Age=${maxAgeSec}; SameSite=Lax${secure}`
  } catch {
    // Ignore cookie write failures in sandboxed contexts
  }
}

function generateRandomId(): string {
  try {
    if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
      return crypto.randomUUID()
    }
    if (typeof crypto !== 'undefined' && typeof crypto.getRandomValues === 'function') {
      const bytes = new Uint8Array(16)
      crypto.getRandomValues(bytes)
      return Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('')
    }
  } catch {
    // Fall through to timestamp+random fallback
  }
  return `${Date.now().toString(16)}-${Math.random().toString(16).slice(2)}-${Math.random().toString(16).slice(2)}`
}

export function getOrCreateDeviceId(): string {
  if (cachedDeviceId) return cachedDeviceId

  let id = ''
  try {
    id = (typeof localStorage !== 'undefined' ? localStorage.getItem(DEVICE_ID_STORAGE_KEY) : '') || ''
  } catch {
    id = ''
  }
  if (!id) {
    id = readCookie(DEVICE_ID_COOKIE)
  }
  if (!id || id.length < 8) {
    id = generateRandomId()
  }

  cachedDeviceId = id
  try {
    if (typeof localStorage !== 'undefined') {
      localStorage.setItem(DEVICE_ID_STORAGE_KEY, id)
    }
  } catch {
    // Incognito or storage-disabled browser: cookie still works
  }
  writeCookie(DEVICE_ID_COOKIE, id, ONE_YEAR_SEC)
  return id
}

function collectCanvasSignal(): string {
  if (typeof document === 'undefined') return ''
  try {
    const canvas = document.createElement('canvas')
    canvas.width = 240
    canvas.height = 48
    const ctx = canvas.getContext('2d')
    if (!ctx) return ''
    ctx.textBaseline = 'top'
    ctx.font = '14px Arial, sans-serif'
    ctx.fillStyle = '#f60'
    ctx.fillRect(10, 4, 96, 20)
    ctx.fillStyle = '#069'
    ctx.fillText('sub2api-fp:0123456789', 2, 6)
    ctx.fillStyle = 'rgba(102, 204, 0, 0.7)'
    ctx.beginPath()
    ctx.arc(160, 24, 14, 0, Math.PI * 2)
    ctx.fill()
    return canvas.toDataURL()
  } catch {
    return ''
  }
}

function collectWebGLSignal(): string {
  if (typeof document === 'undefined') return ''
  try {
    const canvas = document.createElement('canvas')
    const gl =
      (canvas.getContext('webgl') as WebGLRenderingContext | null) ||
      (canvas.getContext('experimental-webgl') as WebGLRenderingContext | null)
    if (!gl) return ''
    const debugInfo = gl.getExtension('WEBGL_debug_renderer_info')
    const vendor = debugInfo
      ? String(gl.getParameter(debugInfo.UNMASKED_VENDOR_WEBGL) || '')
      : String(gl.getParameter(gl.VENDOR) || '')
    const renderer = debugInfo
      ? String(gl.getParameter(debugInfo.UNMASKED_RENDERER_WEBGL) || '')
      : String(gl.getParameter(gl.RENDERER) || '')
    const maxTex = String(gl.getParameter(gl.MAX_TEXTURE_SIZE) || '')
    return `${vendor}|${renderer}|${maxTex}`
  } catch {
    return ''
  }
}

function buildHardwarePayload(): string {
  const parts: string[] = []
  try {
    if (typeof screen !== 'undefined') {
      parts.push(`s:${screen.width}x${screen.height}x${screen.colorDepth}`)
    }
  } catch { /* ignore */ }
  try {
    if (typeof window !== 'undefined') {
      parts.push(`dpr:${window.devicePixelRatio || 1}`)
    }
  } catch { /* ignore */ }
  try {
    if (typeof navigator !== 'undefined') {
      const nav = navigator as Navigator & { deviceMemory?: number }
      parts.push(`hc:${nav.hardwareConcurrency || 0}`)
      parts.push(`dm:${nav.deviceMemory || 0}`)
      parts.push(`tp:${nav.maxTouchPoints || 0}`)
      parts.push(`pl:${nav.platform || ''}`)
    }
  } catch { /* ignore */ }
  try {
    const tz = Intl.DateTimeFormat().resolvedOptions().timeZone || ''
    parts.push(`tz:${tz}`)
  } catch { /* ignore */ }

  const webgl = collectWebGLSignal()
  if (webgl) parts.push(`gl:${webgl}`)
  const canvas = collectCanvasSignal()
  if (canvas) parts.push(`cv:${canvas}`)

  return parts.join('||')
}

function fallbackHexDigest64(input: string): string {
  // Deterministic 256-bit (64 hex chars) non-crypto fallback when crypto.subtle
  // is unavailable (e.g. plain HTTP dev origins or test environments).
  const seeds = [0x811c9dc5, 0x9e3779b9, 0x85ebca6b, 0xc2b2ae35, 0x27d4eb2f, 0x165667b1, 0xd3a2646c, 0xfd7046c5]
  const out = seeds.slice()
  for (let i = 0; i < input.length; i++) {
    const code = input.charCodeAt(i)
    for (let lane = 0; lane < out.length; lane++) {
      let h = out[lane] ^ (code + lane * 31 + i)
      h = Math.imul(h, 0x01000193)
      h ^= h >>> 13
      out[lane] = h >>> 0
    }
  }
  return out.map((n) => n.toString(16).padStart(8, '0')).join('')
}

async function sha256Hex(input: string): Promise<string> {
  try {
    if (typeof crypto !== 'undefined' && crypto.subtle && typeof TextEncoder !== 'undefined') {
      const encoded = new TextEncoder().encode(input)
      const buf = await crypto.subtle.digest('SHA-256', encoded)
      return Array.from(new Uint8Array(buf), (b) => b.toString(16).padStart(2, '0')).join('')
    }
  } catch {
    // Fall back cleanly on insecure HTTP origins
  }
  return fallbackHexDigest64(input)
}

export async function collectHardwareFingerprint(): Promise<string> {
  if (cachedFingerprint) return cachedFingerprint
  if (fingerprintPromise) return fingerprintPromise

  fingerprintPromise = (async () => {
    const payload = buildHardwarePayload()
    if (!payload) return ''
    const digest = await sha256Hex(payload)
    if (digest) {
      cachedFingerprint = digest
      writeCookie(DEVICE_FP_COOKIE, digest, ONE_DAY_SEC)
    }
    return digest
  })()

  return fingerprintPromise
}

export function getCachedDeviceFingerprint(): string {
  return cachedFingerprint || readCookie(DEVICE_FP_COOKIE)
}

export async function warmDeviceSignals(): Promise<void> {
  if (typeof window === 'undefined') return
  getOrCreateDeviceId()
  try {
    await collectHardwareFingerprint()
  } catch {
    // Best-effort: never block auth flows
  }
}

export function __resetDeviceSignalsCacheForTest(): void {
  cachedDeviceId = ''
  cachedFingerprint = ''
  fingerprintPromise = null
}
