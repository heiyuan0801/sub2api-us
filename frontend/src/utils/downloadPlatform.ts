import type { DownloadPackage, DownloadPackageId } from '@/api/downloads'

export type DetectedOS = 'macos' | 'windows' | 'linux' | 'android' | 'ios' | 'unknown'
export type DetectedArch = 'arm64' | 'x64' | 'unknown'

export interface DetectedClientPlatform {
  os: DetectedOS
  arch: DetectedArch
}

interface NavigatorUAData {
  platform?: string
  mobile?: boolean
  getHighEntropyValues?: (hints: string[]) => Promise<{
    architecture?: string
    platform?: string
    bitness?: string
  }>
}

export interface ClientNavigatorSnapshot {
  userAgent?: string
  platform?: string
  maxTouchPoints?: number
  userAgentData?: NavigatorUAData
}

function normalizeOS(rawPlatform: string, ua: string, maxTouchPoints: number): DetectedOS {
  const lowerPlatform = rawPlatform.toLowerCase()
  const lowerUA = ua.toLowerCase()

  if (lowerUA.includes('android') || lowerPlatform.includes('android')) {
    return 'android'
  }
  if (
    /iphone|ipad|ipod/.test(lowerUA) ||
    lowerPlatform === 'ios' ||
    (lowerPlatform.includes('mac') && maxTouchPoints > 1)
  ) {
    return 'ios'
  }
  if (lowerPlatform.includes('win') || lowerUA.includes('windows')) {
    return 'windows'
  }
  if (lowerPlatform.includes('mac') || lowerUA.includes('mac os x') || lowerUA.includes('macintosh')) {
    return 'macos'
  }
  if (lowerPlatform.includes('linux') || lowerUA.includes('linux') || lowerUA.includes('x11')) {
    return 'linux'
  }
  return 'unknown'
}

function normalizeArch(os: DetectedOS, ua: string, highEntropyArch?: string): DetectedArch {
  const arch = (highEntropyArch ?? '').trim().toLowerCase()
  if (arch === 'arm' || arch === 'arm64' || arch === 'aarch64') {
    return 'arm64'
  }
  if (arch === 'x86' || arch === 'x86_64' || arch === 'x64' || arch === 'amd64') {
    return 'x64'
  }

  // Note: On macOS, Safari/Firefox/Chromium UA strings historically report "Intel Mac OS X"
  // even on Apple Silicon Macs, so we MUST NOT infer Intel vs Apple Silicon from userAgent alone.
  if (os === 'macos') {
    return 'unknown'
  }
  if (os === 'windows') {
    if (/aarch64|arm64/i.test(ua)) return 'arm64'
    return /win64|wow64|x86_64|x64/i.test(ua) ? 'x64' : 'unknown'
  }
  if (os === 'linux') {
    if (/aarch64|arm64/i.test(ua)) return 'arm64'
    if (/x86_64|amd64|x64/i.test(ua)) return 'x64'
  }
  return 'unknown'
}

export async function detectClientPlatform(
  nav: ClientNavigatorSnapshot | undefined = typeof navigator !== 'undefined'
    ? (navigator as unknown as ClientNavigatorSnapshot)
    : undefined,
): Promise<DetectedClientPlatform> {
  if (!nav) {
    return { os: 'unknown', arch: 'unknown' }
  }

  const ua = nav.userAgent ?? ''
  let platformHint = nav.userAgentData?.platform || nav.platform || ''
  let archHint = ''

  if (typeof nav.userAgentData?.getHighEntropyValues === 'function') {
    try {
      const entropy = await nav.userAgentData.getHighEntropyValues(['architecture', 'platform'])
      if (entropy?.platform) platformHint = entropy.platform
      if (entropy?.architecture) archHint = entropy.architecture
    } catch {
      // Ignore permission/privacy refusal and fall back safely.
    }
  }

  const os = normalizeOS(platformHint, ua, nav.maxTouchPoints ?? 0)
  const arch = normalizeArch(os, ua, archHint)
  return { os, arch }
}

export interface PrimaryDownloadRecommendation {
  kind: 'single' | 'macos_dual' | 'unavailable' | 'coming_soon' | 'browse'
  primary?: DownloadPackage
  secondary?: DownloadPackage
  showMacChipHint: boolean
}

export function resolveRecommendation(
  detected: DetectedClientPlatform,
  packages: DownloadPackage[],
): PrimaryDownloadRecommendation {
  const find = (id: DownloadPackageId) => packages.find(pkg => pkg.id === id)
  const available = (id: DownloadPackageId) => {
    const pkg = find(id)
    return pkg?.status === 'available' && pkg.download_url ? pkg : undefined
  }
  const unavailable = { kind: 'unavailable', showMacChipHint: false } as const
  if (detected.os === 'ios') {
    return { kind: 'coming_soon', primary: find('ios'), showMacChipHint: false }
  }
  if (detected.os === 'macos') {
    const arm = available('macos_arm64')
    const intel = available('macos_x64')
    if (detected.arch === 'unknown') {
      if (!arm && !intel) return unavailable
      return { kind: 'macos_dual', primary: arm, secondary: intel, showMacChipHint: true }
    }
    const [primary, secondary] = detected.arch === 'arm64' ? [arm, intel] : [intel, arm]
    return primary ? { kind: 'single', primary, secondary, showMacChipHint: true } : unavailable
  }
  if (detected.os === 'unknown') return { kind: 'browse', showMacChipHint: false }
  if (detected.os !== 'android' && detected.arch === 'arm64') return unavailable
  const platformIds = { linux: 'linux_amd64', windows: 'windows_x64', android: 'android_apk' } as const
  const primary = available(platformIds[detected.os])
  return primary ? { kind: 'single', primary, showMacChipHint: false } : unavailable
}

export function formatByteSize(bytes?: number | null): string {
  if (!bytes || !Number.isFinite(bytes) || bytes <= 0) return ''
  const units = ['B', 'KB', 'MB', 'GB']
  let value = bytes
  let idx = 0
  while (value >= 1024 && idx < units.length - 1) {
    value /= 1024
    idx++
  }
  const precision = idx >= 2 ? 1 : 0
  return `${value.toFixed(precision)} ${units[idx]}`
}

export function formatReleaseDate(iso?: string | null, locale = 'en'): string {
  if (!iso) return ''
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ''
  try {
    return new Intl.DateTimeFormat(locale, {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
    }).format(date)
  } catch {
    return iso.slice(0, 10)
  }
}

export interface ReleaseNoteBlock {
  type: 'heading' | 'bullet' | 'paragraph'
  text: string
}

/**
 * Safely parses GitHub release note markdown into plain structured lines without raw HTML.
 */
export function parseReleaseNoteBlocks(body?: string | null): ReleaseNoteBlock[] {
  if (!body || !body.trim()) return []
  const lines = body.replace(/\r\n/g, '\n').replace(/\r/g, '\n').split('\n')
  const blocks: ReleaseNoteBlock[] = []
  for (const rawLine of lines) {
    const line = rawLine.trim()
    if (!line) continue
    if (/^#{1,6}\s+SHA-256 Checksums/i.test(line)) break
    if (/^```/.test(line) || /^[0-9a-f]{64}\s/i.test(line)) continue
    const headingMatch = line.match(/^#{1,4}\s+(.+)$/)
    if (headingMatch) {
      blocks.push({ type: 'heading', text: headingMatch[1].trim() })
      continue
    }
    const bulletMatch = line.match(/^[-*•]\s+(.+)$/)
    if (bulletMatch) {
      blocks.push({ type: 'bullet', text: bulletMatch[1].trim() })
      continue
    }
    blocks.push({ type: 'paragraph', text: line })
  }
  return blocks
}
