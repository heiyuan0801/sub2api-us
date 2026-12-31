import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { ref } from 'vue'
import DownloadView from '../public/DownloadView.vue'
import { OPENMO_GITHUB_RELEASES_URL, type DownloadsCatalog } from '@/api/downloads'
import type { DetectedClientPlatform } from '@/utils/downloadPlatform'

const mocks = vi.hoisted(() => ({
  getPublicDownloads: vi.fn(),
  detectClientPlatform: vi.fn<() => Promise<DetectedClientPlatform>>(),
  copyToClipboard: vi.fn(),
  appStore: {
    cachedPublicSettings: { site_name: 'OpenMo' } as Record<string, unknown>,
    siteName: 'OpenMo',
    siteLogo: '',
    backendModeEnabled: false,
    publicSettingsLoaded: true,
    fetchPublicSettings: vi.fn(),
  },
}))

vi.mock('@/api/downloads', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/api/downloads')>()
  return {
    ...actual,
    getPublicDownloads: mocks.getPublicDownloads,
  }
})

vi.mock('@/utils/downloadPlatform', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/utils/downloadPlatform')>()
  return {
    ...actual,
    detectClientPlatform: mocks.detectClientPlatform,
  }
})

vi.mock('@/stores/app', () => ({ useAppStore: () => mocks.appStore }))
vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({ copied: ref(false), copyToClipboard: mocks.copyToClipboard }),
}))
vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({ t: (key: string, params?: Record<string, unknown>) => (params ? `${key}:${JSON.stringify(params)}` : key), locale: ref('en') }),
  }
})

const validSha = 'ca0d6f72a76061a601017e8d46ca1439865568e6d338d85b367d5bd20d6612ca'

function buildCatalog(overrides: Partial<DownloadsCatalog> = {}): DownloadsCatalog {
  return {
    repository: 'heiyuan0801/cindy',
    releases_url: OPENMO_GITHUB_RELEASES_URL,
    fetched_at: '2026-12-31T12:00:00Z',
    stale: false,
    packages: [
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
        alternates: [
          {
            kind: 'zip',
            file_name: 'OpenMo-0.2.6-darwin-arm64.zip',
            download_url: 'https://github.com/heiyuan0801/cindy/releases/download/v0.2.6/OpenMo-0.2.6-darwin-arm64.zip',
            size: 261921665,
          },
        ],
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
        published_at: '2026-12-31T01:24:23Z',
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
    ],
    releases: [
      {
        channel: 'desktop',
        version: '0.2.6',
        tag: 'v0.2.6',
        name: 'OpenMo 0.2.6',
        published_at: '2026-12-31T01:24:23Z',
        release_url: 'https://github.com/heiyuan0801/cindy/releases/tag/v0.2.6',
        checksum_url: 'https://github.com/heiyuan0801/cindy/releases/download/v0.2.6/SHA256SUMS.txt',
        body: '## OpenMo 0.2.6\n- macos-arm64: Developer ID signed + Apple notarized',
      },
    ],
    ...overrides,
  }
}

function mountView() {
  return mount(DownloadView, {
    global: {
      stubs: {
        RouterLink: RouterLinkStub,
        PublicSiteHeader: { template: '<header data-testid="public-header" />' },
        PublicSiteFooter: { template: '<footer data-testid="public-footer" />' },
        UIcon: { template: '<span />' },
      },
    },
  })
}

describe('DownloadView', () => {
  beforeEach(() => {
    mocks.getPublicDownloads.mockReset()
    mocks.detectClientPlatform.mockReset()
    mocks.copyToClipboard.mockReset()
  })

  it('shows both Apple Silicon and Intel downloads with chip hint when macOS arch is unknown', async () => {
    mocks.detectClientPlatform.mockResolvedValue({ os: 'macos', arch: 'unknown' })
    mocks.getPublicDownloads.mockResolvedValue(buildCatalog())

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.get('[data-testid="primary-download-macos-arm64"]').attributes('href'))
      .toBe('https://github.com/heiyuan0801/cindy/releases/download/v0.2.6/OpenMo-0.2.6-darwin-arm64.dmg')
    expect(wrapper.get('[data-testid="primary-download-macos-x64"]').attributes('href'))
      .toBe('https://github.com/heiyuan0801/cindy/releases/download/v0.2.6/OpenMo-0.2.6-darwin-x64.dmg')
    expect(wrapper.find('[data-testid="mac-arch-hint"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="download-alt-macos_arm64-zip"]').attributes('href'))
      .toBe('https://github.com/heiyuan0801/cindy/releases/download/v0.2.6/OpenMo-0.2.6-darwin-arm64.zip')
    expect(wrapper.find('[data-testid="download-link-android_apk"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="download-link-ios"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="download-release-notes"]').text()).toContain('OpenMo 0.2.6')
  })

  it('shows honest coming soon state on iOS without any IPA download link', async () => {
    mocks.detectClientPlatform.mockResolvedValue({ os: 'ios', arch: 'unknown' })
    mocks.getPublicDownloads.mockResolvedValue(buildCatalog())

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[data-testid="hero-ios-coming-soon"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="download-link-ios"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="download-link-macos_arm64"]').exists()).toBe(true)
  })

  it('shows honest unavailable state on Android when no public release APK exists yet', async () => {
    mocks.detectClientPlatform.mockResolvedValue({ os: 'android', arch: 'unknown' })
    mocks.getPublicDownloads.mockResolvedValue(buildCatalog())

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[data-testid="hero-platform-unavailable"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="download-link-android_apk"]').exists()).toBe(false)
  })

  it('renders error fallback with official GitHub Releases link and recovers on retry', async () => {
    mocks.detectClientPlatform.mockResolvedValue({ os: 'windows', arch: 'x64' })
    mocks.getPublicDownloads
      .mockRejectedValueOnce(new Error('503'))
      .mockResolvedValueOnce(buildCatalog())

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[data-testid="download-error"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="download-fallback-releases-link"]').attributes('href'))
      .toBe(OPENMO_GITHUB_RELEASES_URL)

    await wrapper.get('[data-testid="download-retry-btn"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="download-error"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="primary-download-windows_x64"]').attributes('href'))
      .toBe('https://github.com/heiyuan0801/cindy/releases/download/v0.2.6/OpenMo-0.2.6-win32-x64-Setup.exe')
  })

  it('displays stale banner when backend returns cached fallback and copies SHA-256 on click', async () => {
    mocks.detectClientPlatform.mockResolvedValue({ os: 'macos', arch: 'arm64' })
    mocks.getPublicDownloads.mockResolvedValue(buildCatalog({ stale: true }))

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[data-testid="download-stale-banner"]').exists()).toBe(true)
    await wrapper.get('[data-testid="copy-sha256-macos_arm64"]').trigger('click')
    expect(mocks.copyToClipboard).toHaveBeenCalledWith(validSha)
  })
})
