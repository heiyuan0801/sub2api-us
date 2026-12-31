/**
 * Public OpenMo Downloads API (unauthenticated).
 * Fetches cached GitHub Releases metadata for heiyuan0801/cindy via the website backend
 * so visitors never hit GitHub API rate limits or cross-origin CSP blocks.
 */

import { apiClient } from './client'

export const OPENMO_GITHUB_RELEASES_URL = 'https://github.com/heiyuan0801/cindy/releases'
export const OPENMO_GITHUB_REPO = 'heiyuan0801/cindy'

export type DownloadPackageId =
  | 'macos_arm64'
  | 'macos_x64'
  | 'windows_x64'
  | 'linux_amd64'
  | 'android_apk'
  | 'ios'

export type DownloadPackageStatus = 'available' | 'unavailable' | 'coming_soon'

export interface DownloadAlternate {
  kind: string
  file_name: string
  download_url: string
  size: number
  sha256?: string
}

export interface DownloadPackage {
  id: DownloadPackageId
  channel: 'desktop' | 'mobile'
  platform: 'macos' | 'windows' | 'linux' | 'android' | 'ios'
  arch: 'arm64' | 'x64' | 'amd64' | 'universal'
  format?: string
  status: DownloadPackageStatus
  version?: string
  tag?: string
  published_at?: string
  file_name?: string
  download_url?: string
  release_url?: string
  checksum_url?: string
  size?: number
  sha256?: string
  alternates?: DownloadAlternate[]
}

export interface DownloadReleaseNote {
  channel: 'desktop' | 'mobile'
  version: string
  tag: string
  name?: string
  published_at?: string
  release_url: string
  checksum_url?: string
  body?: string
}

export interface DownloadsCatalog {
  repository: string
  releases_url: string
  fetched_at: string
  stale: boolean
  packages: DownloadPackage[]
  releases: DownloadReleaseNote[]
}

const RELEASE_PREFIX = OPENMO_GITHUB_RELEASES_URL + '/'
const SHA256_HEX_RE = /^[0-9a-f]{64}$/i
const INSTALLERS = {
  macos_arm64: 'darwin-arm64.dmg',
  macos_x64: 'darwin-x64.dmg',
  windows_x64: 'win32-x64-Setup.exe',
  linux_amd64: 'linux-amd64.deb',
  android_apk: 'android-release.apk',
} as const

export function isTrustedGitHubReleaseUrl(raw?: string | null): boolean {
  if (typeof raw !== 'string' || !raw.startsWith(RELEASE_PREFIX)) return false
  const path = raw.slice(RELEASE_PREFIX.length)
  return !path.includes('..') && /^(?:tag\/(?:openmo-mobile-)?v\d+\.\d+\.\d+|download\/(?:openmo-mobile-)?v\d+\.\d+\.\d+\/[\w.-]+)$/.test(path)
}

function trustedAsset(raw: string | undefined, tag: string | undefined, file: string | undefined) {
  return isTrustedGitHubReleaseUrl(raw) && raw === RELEASE_PREFIX + 'download/' + tag + '/' + file
}

function normalizeHash(value?: string) {
  return typeof value === 'string' && SHA256_HEX_RE.test(value) ? value.toLowerCase() : undefined
}

function checksumUrl(url?: string, tag?: string) {
  return ['SHA256SUMS.txt', 'SHA256SUMS-android.txt'].some(file => trustedAsset(url, tag, file))
    ? url : undefined
}

export function sanitizeDownloadsCatalog(raw: DownloadsCatalog): DownloadsCatalog {
  if (!Array.isArray(raw?.packages)) throw new Error('Missing download catalog')
  const packages = raw.packages.map((pkg): DownloadPackage => {
    if (pkg.status === 'coming_soon' || pkg.id === 'ios') {
      return {
        id: pkg.id,
        channel: pkg.channel,
        platform: pkg.platform,
        arch: pkg.arch,
        status: 'coming_soon',
      }
    }
    const expectedTag = (pkg.id === 'android_apk' ? 'openmo-mobile-v' : 'v') + pkg.version
    if (
      pkg.status !== 'available' || !pkg.size || pkg.size <= 0 ||
      !pkg.file_name || pkg.tag !== expectedTag || !trustedAsset(pkg.download_url, pkg.tag, pkg.file_name) ||
      pkg.file_name !== 'OpenMo-' + pkg.version + '-' + INSTALLERS[pkg.id]
    ) {
      return {
        id: pkg.id,
        channel: pkg.channel,
        platform: pkg.platform,
        arch: pkg.arch,
        format: pkg.format,
        status: 'unavailable',
      }
    }
    const zip = pkg.file_name.replace(/\.dmg$/, '.zip')
    const alternates = (pkg.alternates ?? [])
      .filter(alt => pkg.platform === 'macos' && alt?.kind === 'zip' && alt.size > 0 &&
        alt.file_name === zip && trustedAsset(alt.download_url, pkg.tag, zip))
      .map(alt => ({ ...alt, sha256: normalizeHash(alt.sha256) }))
    return {
      ...pkg,
      release_url: isTrustedGitHubReleaseUrl(pkg.release_url) ? pkg.release_url!.trim() : undefined,
      checksum_url: checksumUrl(pkg.checksum_url, pkg.tag),
      sha256: normalizeHash(pkg.sha256),
      alternates: alternates.length > 0 ? alternates : undefined,
    }
  })

  const releases = (Array.isArray(raw.releases) ? raw.releases : [])
    .filter((rel) => rel && isTrustedGitHubReleaseUrl(rel.release_url))
    .map((rel) => ({
      ...rel,
      release_url: rel.release_url.trim(),
      checksum_url: checksumUrl(rel.checksum_url, rel.tag),
    }))

  return {
    repository: OPENMO_GITHUB_REPO,
    releases_url: OPENMO_GITHUB_RELEASES_URL,
    fetched_at: typeof raw.fetched_at === 'string' ? raw.fetched_at : '',
    stale: raw.stale === true,
    packages,
    releases,
  }
}

export async function getPublicDownloads(signal?: AbortSignal): Promise<DownloadsCatalog> {
  const { data } = await apiClient.get<DownloadsCatalog>('/public/downloads', {
    signal,
    timeout: 12000,
  })
  return sanitizeDownloadsCatalog(data)
}
