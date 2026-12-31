import { describe, expect, it } from 'vitest'
import {
  isTrustedGitHubReleaseUrl,
  OPENMO_GITHUB_RELEASES_URL,
  sanitizeDownloadsCatalog,
  type DownloadPackage,
  type DownloadsCatalog,
} from '@/api/downloads'
import {
  detectClientPlatform,
  formatByteSize,
  parseReleaseNoteBlocks,
  resolveRecommendation,
} from '@/utils/downloadPlatform'

const validSha = 'ca0d6f72a76061a601017e8d46ca1439865568e6d338d85b367d5bd20d6612ca'

function samplePackages(): DownloadPackage[] {
  return [
    {
      id: 'macos_arm64',
      channel: 'desktop',
      platform: 'macos',
      arch: 'arm64',
      format: 'dmg',
      status: 'available',
      version: '0.2.6',
      tag: 'v0.2.6',
      published_at: '2026-12-31T01:24:23Z',
      file_name: 'OpenMo-0.2.6-darwin-arm64.dmg',
      download_url: 'https://github.com/heiyuan0801/cindy/releases/download/v0.2.6/OpenMo-0.2.6-darwin-arm64.dmg',
      release_url: 'https://github.com/heiyuan0801/cindy/releases/tag/v0.2.6',
      checksum_url: 'https://github.com/heiyuan0801/cindy/releases/download/v0.2.6/SHA256SUMS.txt',
      size: 285508141,
      sha256: validSha,
    },
    {
      id: 'macos_x64',
      channel: 'desktop',
      platform: 'macos',
      arch: 'x64',
      format: 'dmg',
      status: 'available',
      version: '0.2.6',
      tag: 'v0.2.6',
      published_at: '2026-12-31T01:24:23Z',
      file_name: 'OpenMo-0.2.6-darwin-x64.dmg',
      download_url: 'https://github.com/heiyuan0801/cindy/releases/download/v0.2.6/OpenMo-0.2.6-darwin-x64.dmg',
      release_url: 'https://github.com/heiyuan0801/cindy/releases/tag/v0.2.6',
      checksum_url: 'https://github.com/heiyuan0801/cindy/releases/download/v0.2.6/SHA256SUMS.txt',
      size: 297865688,
    },
    {
      id: 'windows_x64',
      channel: 'desktop',
      platform: 'windows',
      arch: 'x64',
      format: 'exe',
      status: 'available',
      version: '0.2.6',
      tag: 'v0.2.6',
      published_at: '2026-12-31T01:24:23Z',
      file_name: 'OpenMo-0.2.6-win32-x64-Setup.exe',
      download_url: 'https://github.com/heiyuan0801/cindy/releases/download/v0.2.6/OpenMo-0.2.6-win32-x64-Setup.exe',
      size: 229382827,
    },
    {
      id: 'linux_amd64',
      channel: 'desktop',
      platform: 'linux',
      arch: 'amd64',
      format: 'deb',
      status: 'available',
      version: '0.2.6',
      tag: 'v0.2.6',
      file_name: 'OpenMo-0.2.6-linux-amd64.deb',
      download_url: 'https://github.com/heiyuan0801/cindy/releases/download/v0.2.6/OpenMo-0.2.6-linux-amd64.deb',
      size: 212851480,
    },
    {
      id: 'android_apk',
      channel: 'mobile',
      platform: 'android',
      arch: 'universal',
      format: 'apk',
      status: 'unavailable',
    },
    {
      id: 'ios',
      channel: 'mobile',
      platform: 'ios',
      arch: 'universal',
      status: 'coming_soon',
    },
  ]
}

describe('detectClientPlatform', () => {
  it('keeps macOS architecture unknown when only UA string is present (even with Intel Mac OS X token)', async () => {
    const result = await detectClientPlatform({
      userAgent: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 Safari/605.1.15',
      platform: 'MacIntel',
      maxTouchPoints: 0,
    })
    expect(result).toEqual({ os: 'macos', arch: 'unknown' })
  })

  it('detects macOS arm64 via userAgentData high-entropy values', async () => {
    const result = await detectClientPlatform({
      userAgent: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)',
      platform: 'MacIntel',
      userAgentData: {
        platform: 'macOS',
        getHighEntropyValues: async () => ({ architecture: 'arm', platform: 'macOS' }),
      },
    })
    expect(result).toEqual({ os: 'macos', arch: 'arm64' })
  })

  it('detects iPadOS masquerading as MacIntel via maxTouchPoints', async () => {
    const result = await detectClientPlatform({
      userAgent: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)',
      platform: 'MacIntel',
      maxTouchPoints: 5,
    })
    expect(result).toEqual({ os: 'ios', arch: 'unknown' })
  })

  it('detects Windows, Linux, Android, and iPhone', async () => {
    expect(await detectClientPlatform({ userAgent: 'Mozilla/5.0 (Windows NT 10.0; Win64; x64)', platform: 'Win32' }))
      .toEqual({ os: 'windows', arch: 'x64' })
    expect(await detectClientPlatform({ userAgent: 'Mozilla/5.0 (X11; Linux x86_64)', platform: 'Linux x86_64' }))
      .toEqual({ os: 'linux', arch: 'x64' })
    expect(await detectClientPlatform({ userAgent: 'Mozilla/5.0 (Linux; Android 14; Pixel 8)', platform: 'Linux armv8l' }))
      .toEqual({ os: 'android', arch: 'unknown' })
    expect(await detectClientPlatform({ userAgent: 'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X)', platform: 'iPhone' }))
      .toEqual({ os: 'ios', arch: 'unknown' })
  })
})

describe('resolveRecommendation', () => {
  it('offers both Apple Silicon and Intel on macOS when architecture cannot be determined', () => {
    const rec = resolveRecommendation({ os: 'macos', arch: 'unknown' }, samplePackages())
    expect(rec.kind).toBe('macos_dual')
    expect(rec.primary?.id).toBe('macos_arm64')
    expect(rec.secondary?.id).toBe('macos_x64')
    expect(rec.showMacChipHint).toBe(true)
  })

  it('returns single recommended package with sibling on macOS arm64', () => {
    const rec = resolveRecommendation({ os: 'macos', arch: 'arm64' }, samplePackages())
    expect(rec.kind).toBe('single')
    expect(rec.primary?.id).toBe('macos_arm64')
    expect(rec.secondary?.id).toBe('macos_x64')
    expect(rec.showMacChipHint).toBe(true)
  })

  it('does not recommend the wrong Mac architecture when its own installer is missing', () => {
    const packages = samplePackages().filter(pkg => pkg.id !== 'macos_x64')
    expect(resolveRecommendation({ os: 'macos', arch: 'x64' }, packages).kind).toBe('unavailable')
  })

  it('does not recommend an x64 installer for an ARM Linux host', () => {
    expect(resolveRecommendation({ os: 'linux', arch: 'arm64' }, samplePackages()).kind).toBe('unavailable')
  })

  it('omits raw GitHub checksum blocks from the release summary', () => {
    expect(parseReleaseNoteBlocks('New release\n### SHA-256 Checksums\n```text\n' + 'b'.repeat(64) + '  app.dmg\n```'))
      .toEqual([{ type: 'paragraph', text: 'New release' }])
  })

  it('returns unavailable on Android when no public release APK exists yet', () => {
    const rec = resolveRecommendation({ os: 'android', arch: 'unknown' }, samplePackages())
    expect(rec.kind).toBe('unavailable')
    expect(rec.primary).toBeUndefined()
  })

  it('returns coming_soon on iOS', () => {
    const rec = resolveRecommendation({ os: 'ios', arch: 'unknown' }, samplePackages())
    expect(rec.kind).toBe('coming_soon')
    expect(rec.primary?.id).toBe('ios')
  })
})

describe('URL validation and catalog sanitization', () => {
  it('accepts only https://github.com/heiyuan0801/cindy/releases/... URLs', () => {
    expect(isTrustedGitHubReleaseUrl('https://github.com/heiyuan0801/cindy/releases/download/v0.2.6/OpenMo-0.2.6-darwin-arm64.dmg')).toBe(true)
    expect(isTrustedGitHubReleaseUrl('https://github.com/other/cindy/releases/download/v0.2.6/OpenMo.dmg')).toBe(false)
    expect(isTrustedGitHubReleaseUrl('https://evil.example/heiyuan0801/cindy/releases/download/v0.2.6/a.dmg')).toBe(false)
    expect(isTrustedGitHubReleaseUrl('http://github.com/heiyuan0801/cindy/releases')).toBe(false)
    expect(isTrustedGitHubReleaseUrl('https://github.com/heiyuan0801/cindy/releases/download/v0.2.6/a.dmg?token=1')).toBe(false)
  })

  it('keeps matching installer links but rejects mismatched platforms, update archives and test APKs', () => {
    const packages = samplePackages()
    const catalog: DownloadsCatalog = {
      repository: 'heiyuan0801/cindy', releases_url: OPENMO_GITHUB_RELEASES_URL,
      fetched_at: '', stale: false, packages, releases: [],
    }
    expect(sanitizeDownloadsCatalog(catalog).packages[0].download_url).toBe(packages[0].download_url)
    packages[0] = { ...packages[0], file_name: packages[1].file_name, download_url: packages[1].download_url }
    packages[2] = {
      ...packages[2], file_name: 'OpenMo-0.2.6-win32-x64-update.zip',
      download_url: OPENMO_GITHUB_RELEASES_URL + '/download/v0.2.6/OpenMo-0.2.6-win32-x64-update.zip',
    }
    packages[4] = {
      ...packages[4], tag: 'openmo-mobile-v0.2.6', status: 'available', version: '0.2.6', size: 123,
      file_name: 'OpenMo-0.2.6-android-test.apk',
      download_url: OPENMO_GITHUB_RELEASES_URL + '/download/openmo-mobile-v0.2.6/OpenMo-0.2.6-android-test.apk',
    }
    const clean = sanitizeDownloadsCatalog(catalog)
    for (const i of [0, 2, 4]) expect(clean.packages[i].download_url).toBeUndefined()
  })

  it('downgrades untrusted asset links and always keeps iOS coming_soon without download_url', () => {
    const dirty: DownloadsCatalog = {
      repository: 'evil/repo',
      releases_url: 'https://evil.example/releases',
      fetched_at: '2026-12-31T12:00:00Z',
      stale: false,
      packages: [
        {
          id: 'windows_x64',
          channel: 'desktop',
          platform: 'windows',
          arch: 'x64',
          format: 'exe',
          status: 'available',
          version: '0.2.6',
          file_name: 'OpenMo.exe',
          download_url: 'https://evil.example/OpenMo.exe',
          size: 1000,
        },
        {
          id: 'ios',
          channel: 'mobile',
          platform: 'ios',
          arch: 'universal',
          status: 'available',
          download_url: 'https://github.com/heiyuan0801/cindy/releases/download/openmo-mobile-v0.1.0/OpenMo.ipa',
          size: 1000,
        },
      ],
      releases: [
        {
          channel: 'desktop',
          version: '0.2.6',
          tag: 'v0.2.6',
          release_url: 'https://evil.example/tag/v0.2.6',
          body: 'bad',
        },
      ],
    }

    const clean = sanitizeDownloadsCatalog(dirty)
    expect(clean.releases_url).toBe(OPENMO_GITHUB_RELEASES_URL)
    expect(clean.packages[0].status).toBe('unavailable')
    expect(clean.packages[0].download_url).toBeUndefined()
    expect(clean.packages[1].status).toBe('coming_soon')
    expect(clean.packages[1].download_url).toBeUndefined()
    expect(clean.releases).toEqual([])
  })

  it('formats byte sizes and safely parses release note markdown blocks', () => {
    expect(formatByteSize(285508141)).toBe('272.3 MB')
    expect(formatByteSize(0)).toBe('')
    expect(parseReleaseNoteBlocks('## OpenMo 0.2.6\n\n- macos-arm64: signed\nPlain line')).toEqual([
      { type: 'heading', text: 'OpenMo 0.2.6' },
      { type: 'bullet', text: 'macos-arm64: signed' },
      { type: 'paragraph', text: 'Plain line' },
    ])
  })
})
