import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { reactive, ref } from 'vue'
import { createI18n } from 'vue-i18n'
import enBlog from '@/i18n/locales/en/blog'
import zhBlog from '@/i18n/locales/zh/blog'
import zhTW from '@/i18n/locales/zh-TW'
import ja from '@/i18n/locales/ja'
import ko from '@/i18n/locales/ko'
import es from '@/i18n/locales/es'
import fr from '@/i18n/locales/fr'
import de from '@/i18n/locales/de'
import ptBR from '@/i18n/locales/pt-BR'
import { DEFAULT_BLOG_COVER } from '@/api/blog'
import { estimateReadingMinutes } from '@/components/blog/blogHelpers'

const mocks = vi.hoisted(() => ({
  publicPosts: vi.fn(),
  publication: vi.fn(),
  writePageHead: vi.fn(),
  indexablePublicQuery: vi.fn(() => true),
  routerPush: vi.fn(),
  routerReplace: vi.fn(),
  preferredLocale: vi.fn(() => 'en'),
  routerResolve: vi.fn((to: { path?: string; hash?: string }) => ({ href: `${to.path || ''}${to.hash || ''}` })),
  fetchPublicSettings: vi.fn(),
}))

const routeState = reactive({
  name: 'BlogIndex',
  path: '/blog',
  fullPath: '/blog',
  params: {} as Record<string, string>,
  query: {} as Record<string, string>,
  hash: '',
})

const appState = reactive({
  siteName: 'Sub2API',
  siteLogo: 'https://cdn.example.com/logo.png',
  backendModeEnabled: false,
  publicSettingsLoaded: true,
  cachedPublicSettings: { site_name: 'Sub2API', site_logo: 'https://cdn.example.com/logo.png' },
  fetchPublicSettings: mocks.fetchPublicSettings,
})

vi.mock('@/api/blog', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/api/blog')>()),
  blogAPI: {
    publicPosts: mocks.publicPosts,
    publication: mocks.publication,
  },
}))

vi.mock('@/utils/publicSeo', () => ({
  indexablePublicQuery: mocks.indexablePublicQuery,
  writePageHead: mocks.writePageHead,
}))

vi.mock('@/i18n', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/i18n')>()),
  getPreferredLocale: mocks.preferredLocale,
  loadLocaleMessages: vi.fn().mockResolvedValue(undefined),
  setLocale: vi.fn(async (value: string) => { testLocale.value = value }),
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => appState,
}))

vi.mock('vue-router', () => ({
  RouterLink: {
    props: ['to'],
    template: '<a :href="typeof to === \'string\' ? to : to.path"><slot /></a>',
  },
  useRoute: () => routeState,
  useRouter: () => ({
    push: mocks.routerPush,
    replace: mocks.routerReplace,
    resolve: mocks.routerResolve,
  }),
}))

const testLocale = ref('en')

vi.mock('vue-i18n', async (importOriginal) => ({
  ...(await importOriginal<typeof import('vue-i18n')>()),
  useI18n: () => ({
    locale: testLocale,
    t: (key: string, paramsOrCount?: number | Record<string, unknown>) =>
      `${key}${
        typeof paramsOrCount === 'number'
          ? ` count=${paramsOrCount}`
          : paramsOrCount
            ? ` ${Object.entries(paramsOrCount).map(([k, v]) => `${k}=${v}`).join(' ')}`
            : ''
      }`,
  }),
}))

import BlogIndexView from '../BlogIndexView.vue'
import BlogArticleView from '../BlogArticleView.vue'

const VALID_COVER_1 = '/api/v1/blog/images/11111111-2222-3333-4444-555555555555'
const VALID_COVER_2 = '/api/v1/blog/images/aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee'

describe('Public blog views', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mocks.preferredLocale.mockReturnValue('en')
    testLocale.value = 'en'
    routeState.name = 'BlogIndex'
    routeState.path = '/blog'
    routeState.fullPath = '/blog'
    routeState.params = {}
    routeState.query = {}
    routeState.hash = ''
    appState.siteName = 'Sub2API'
    appState.siteLogo = 'https://cdn.example.com/logo.png'
    appState.cachedPublicSettings = { site_name: 'Sub2API', site_logo: 'https://cdn.example.com/logo.png' }
    appState.backendModeEnabled = false
    mocks.indexablePublicQuery.mockReturnValue(true)
  })

  it('BlogIndexView renders honest empty state without fake posts when backend returns empty list', async () => {
    mocks.publicPosts.mockResolvedValueOnce({ items: [], total: 0, page: 1, page_size: 12 })

    const wrapper = mount(BlogIndexView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()

    expect(mocks.publicPosts).toHaveBeenCalledWith(1, 12, expect.any(AbortSignal), 'en')
    expect(mocks.publication).not.toHaveBeenCalled()
    expect(wrapper.find('[data-testid="blog-list-empty"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="blog-cover-story"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="blog-post-grid"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('blog.emptyTitle')
    expect(wrapper.get('[data-testid="blog-rss-link"]').attributes('href')).toBe('/blog/rss.xml')
    expect(mocks.writePageHead).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('BlogIndexView renders page 1 cover story plus remaining illustrated grid, handles cover fallback, retry, and pagination', async () => {
    mocks.publicPosts.mockRejectedValueOnce({ status: 500 })

    const wrapper = mount(BlogIndexView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()

    expect(wrapper.find('[data-testid="blog-list-error"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('blog.loadFailedTitle')

    mocks.publicPosts.mockResolvedValueOnce({
      items: [
        {
          id: 1,
          slug: 'launch-post',
          title: 'Launch Post',
          description: 'Real published summary',
          cover_image: VALID_COVER_1,
          published_at: '2026-12-01T12:00:00Z',
        },
        {
          id: 2,
          slug: 'second-post',
          title: 'Second Story',
          description: 'Another real post',
          cover_image: '',
          published_at: '2026-11-28T12:00:00Z',
        },
      ],
      total: 15,
      page: 1,
      page_size: 12,
    })

    await wrapper.get('[data-testid="blog-list-retry"]').trigger('click')
    await flushPromises()

    // Never fetches full articles on list view
    expect(mocks.publication).not.toHaveBeenCalled()

    // Lead story is shown prominently on page 1
    const coverStory = wrapper.get('[data-testid="blog-cover-story"]')
    expect(coverStory.text()).toContain('Launch Post')
    expect(coverStory.text()).toContain('Real published summary')
    const leadLink = coverStory.get('a')
    expect(leadLink.attributes('href')).toBe('/blog/launch-post')
    expect(leadLink.attributes('aria-label')).toBe('Launch Post')

    // Valid cover_image renders directly with eager high-priority dimensions, and falls back to default cover on img error
    const leadImg = coverStory.get('img')
    expect(leadImg.attributes('src')).toBe(VALID_COVER_1)
    expect(leadImg.attributes('loading')).toBe('eager')
    expect(leadImg.attributes('decoding')).toBe('sync')
    expect(leadImg.attributes('fetchpriority')).toBe('high')
    expect(leadImg.attributes('width')).toBe('1200')
    expect(leadImg.attributes('height')).toBe('750')
    await leadImg.trigger('error')
    expect(leadImg.attributes('src')).toBe(DEFAULT_BLOG_COVER)

    // Remaining stories appear in grid without duplicating lead story
    const postGrid = wrapper.get('[data-testid="blog-post-grid"]')
    expect(postGrid.text()).toContain('Second Story')
    expect(postGrid.text()).not.toContain('Launch Post')
    const gridLinks = postGrid.findAll('a')
    expect(gridLinks).toHaveLength(1)
    expect(gridLinks[0].attributes('href')).toBe('/blog/second-post')
    expect(postGrid.get('img').attributes('src')).toBe(DEFAULT_BLOG_COVER)

    // Pagination works
    expect(wrapper.find('[data-testid="blog-pagination"]').exists()).toBe(true)
    const nextButton = wrapper.findAll('[data-testid="blog-pagination"] button').find((btn) =>
      btn.text().includes('blog.nextPage'),
    )
    expect(nextButton).toBeDefined()
    await nextButton!.trigger('click')
    expect(mocks.routerPush).toHaveBeenCalledWith({ name: 'BlogIndex', query: { page: '2' } })
    wrapper.unmount()
  })

  it('BlogIndexView omits lead cover story on later pages so there is no duplicate lead', async () => {
    routeState.query = { page: '2' }
    mocks.publicPosts.mockResolvedValueOnce({
      items: [
        {
          id: 13,
          slug: 'page-two-first',
          title: 'Page Two First',
          description: 'Archive story one',
          cover_image: VALID_COVER_2,
          published_at: '2026-10-10T12:00:00Z',
        },
        {
          id: 14,
          slug: 'page-two-second',
          title: 'Page Two Second',
          description: 'Archive story two',
          published_at: '2026-10-08T12:00:00Z',
        },
      ],
      total: 14,
      page: 2,
      page_size: 12,
    })

    const wrapper = mount(BlogIndexView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()

    expect(mocks.publicPosts).toHaveBeenCalledWith(2, 12, expect.any(AbortSignal), 'en')
    expect(wrapper.find('[data-testid="blog-cover-story"]').exists()).toBe(false)
    const gridLinks = wrapper.findAll('[data-testid="blog-post-grid"] a')
    expect(gridLinks).toHaveLength(2)
    expect(gridLinks[0].attributes('href')).toBe('/blog/page-two-first')
    expect(gridLinks[1].attributes('href')).toBe('/blog/page-two-second')
    wrapper.unmount()
  })

  it('uses the article language for the header and SEO without an inline language list', async () => {
    testLocale.value = 'fr'
    routeState.name = 'BlogArticle'
    routeState.path = '/blog/premier-appel-fr'
    routeState.fullPath = '/blog/premier-appel-fr?lang=fr'
    routeState.query = { lang: 'fr' }
    routeState.params = { slug: 'premier-appel-fr' }
    mocks.publication.mockResolvedValueOnce({
      id: 25,
      slug: 'premier-appel-fr',
      title: 'Premier appel',
      locale: 'fr',
      original_slug: 'first-request',
      original_locale: 'zh',
      translations: [{ locale: 'fr', slug: 'premier-appel-fr' }, { locale: 'ja', slug: '最初のリクエスト-ja' }],
      markdown: 'Envoyez une requête depuis un terminal.',
    })
    mocks.publicPosts.mockResolvedValueOnce({ items: [] })
    const wrapper = mount(BlogArticleView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()
    expect(wrapper.get('[data-testid="blog-article-body"]').attributes('lang')).toBe('fr')
    expect(wrapper.findAll('article a[hreflang]')).toHaveLength(0)
    const japanesePath = '/blog/' + encodeURIComponent('最初のリクエスト-ja')
    expect(wrapper.getComponent({ name: 'PublicSiteHeader' }).props('localePaths')).toEqual({
      zh: '/blog/first-request?lang=zh',
      fr: '/blog/premier-appel-fr?lang=fr',
      ja: japanesePath + '?lang=ja',
    })
    expect(mocks.writePageHead).toHaveBeenLastCalledWith(expect.objectContaining({
      locale: 'fr',
      path: '/blog/premier-appel-fr',
      alternates: expect.arrayContaining([
        { lang: 'x-default', path: '/blog/first-request' },
        { lang: 'ja', path: japanesePath },
      ]),
    }))
    wrapper.unmount()
  })

  it('never auto-redirects an English blog article URL to -zh on a Chinese browser and exposes explicit translation paths', async () => {
    testLocale.value = 'zh'
    mocks.preferredLocale.mockReturnValue('zh')
    routeState.name = 'BlogArticle'
    routeState.path = '/blog/reduce-claude-code-api-cost-guide'
    routeState.fullPath = '/blog/reduce-claude-code-api-cost-guide'
    routeState.query = {}
    routeState.hash = ''
    routeState.params = { slug: 'reduce-claude-code-api-cost-guide' }
    mocks.publication.mockResolvedValueOnce({
      id: 25,
      slug: 'reduce-claude-code-api-cost-guide',
      title: 'How to Reduce Claude Code API Costs',
      locale: 'en',
      original_slug: 'reduce-claude-code-api-cost-guide',
      original_locale: 'en',
      translations: [{ locale: 'zh', slug: 'reduce-claude-code-api-cost-guide-zh' }],
      markdown: '## Overview\n\nSave on Claude Code tokens.',
    })
    mocks.publicPosts.mockResolvedValueOnce({ items: [] })
    const wrapper = mount(BlogArticleView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()

    expect(mocks.routerReplace).not.toHaveBeenCalled()
    expect(testLocale.value).toBe('en')
    expect(wrapper.get('[data-testid="blog-article-body"]').text()).toContain('How to Reduce Claude Code API Costs')
    expect(wrapper.get('[data-testid="blog-article-body"]').attributes('lang')).toBe('en')
    expect(wrapper.getComponent({ name: 'PublicSiteHeader' }).props('localePaths')).toEqual({
      en: '/blog/reduce-claude-code-api-cost-guide',
      zh: '/blog/reduce-claude-code-api-cost-guide-zh?lang=zh',
    })
    // Alternate-language edition is rendered as a real clickable <a href> link outside <article>
    expect(wrapper.findAll('article a[hreflang]')).toHaveLength(0)
    const altLinks = wrapper.findAll('[data-testid="blog-alternate-languages"] a[data-testid="blog-alternate-link"]')
    expect(altLinks).toHaveLength(1)
    expect(altLinks[0].attributes('href')).toBe('/blog/reduce-claude-code-api-cost-guide-zh?lang=zh')
    expect(altLinks[0].attributes('hreflang')).toBe('zh-Hans')
    wrapper.unmount()
  })

  it.each([
    { slug: 'first-request', requested: 'zh', preferred: 'fr', expected: 'zh' },
    { slug: 'first-request', requested: '', preferred: 'ja', expected: 'zh' },
    { slug: 'premier-appel-fr', requested: '', preferred: 'ja', expected: 'fr' },
  ])('uses $expected content for $slug with URL preference $requested and browser preference $preferred', async ({
    slug, requested, preferred, expected,
  }) => {
    mocks.preferredLocale.mockReturnValue(preferred)
    testLocale.value = requested || preferred
    routeState.name = 'BlogArticle'
    routeState.path = '/blog/' + slug
    routeState.fullPath = routeState.path + (requested ? '?lang=' + requested : '')
    routeState.query = requested ? { lang: requested } : {}
    routeState.params = { slug }
    mocks.publication.mockResolvedValueOnce({
      id: 25,
      slug,
      title: 'Article',
      locale: expected,
      original_slug: 'first-request',
      original_locale: 'zh',
      translations: [{ locale: 'fr', slug: 'premier-appel-fr' }],
      markdown: 'Article',
    })
    mocks.publicPosts.mockResolvedValueOnce({ items: [] })
    const wrapper = mount(BlogArticleView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()
    expect(mocks.routerReplace).not.toHaveBeenCalled()
    expect(wrapper.get('[data-testid="blog-article-body"]').attributes('lang')).toBe(expected === 'zh' ? 'zh-Hans' : expected)
    wrapper.unmount()
  })

  it('BlogArticleView renders sanitized markdown, panoramic cover, reading time, copy link, Keep reading, and sets OG siteLogo to cover', async () => {
    routeState.name = 'BlogArticle'
    routeState.path = '/blog/safe-markdown'
    routeState.fullPath = '/blog/safe-markdown'
    routeState.params = { slug: 'safe-markdown' }

    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.defineProperty(navigator, 'clipboard', {
      value: { writeText },
      configurable: true,
    })

    mocks.publication.mockResolvedValueOnce({
      id: 42,
      slug: 'safe-markdown',
      title: 'Safe Markdown Guide',
      description: 'How we sanitize user content',
      cover_image: VALID_COVER_1,
      published_at: '2026-12-02T08:00:00Z',
      markdown:
        '## Overview\n\nHello [link](https://example.com) and [bad](javascript:alert(1)).\n\n<script>window.__xss=1</script><img src=x onerror=alert(1)>\n\n## Details\n\nMore reading content here.',
    })
    mocks.publicPosts.mockResolvedValueOnce({
      items: [
        {
          id: 42,
          slug: 'safe-markdown',
          title: 'Safe Markdown Guide',
          description: 'How we sanitize user content',
          cover_image: VALID_COVER_1,
          published_at: '2026-12-02T08:00:00Z',
        },
        {
          id: 43,
          slug: 'release-notes',
          title: 'December Release Notes',
          description: 'What shipped this month',
          cover_image: VALID_COVER_2,
          published_at: '2026-12-01T08:00:00Z',
        },
      ],
      total: 2,
      page: 1,
      page_size: 4,
    })

    const wrapper = mount(BlogArticleView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()

    const body = wrapper.get('[data-testid="blog-article-body"]')
    expect(body.text()).toContain('Safe Markdown Guide')
    expect(body.html()).toContain('https://example.com')
    expect(body.html()).not.toMatch(/<script|onerror|javascript:/i)
    expect(wrapper.find('[data-testid="blog-reading-time"]').exists()).toBe(true)

    // Panoramic cover image has eager high-priority attributes + explicit dimensions + onerror fallback
    const coverImg = wrapper.get('[data-testid="blog-article-cover"] img')
    expect(coverImg.attributes('src')).toBe(VALID_COVER_1)
    expect(coverImg.attributes('loading')).toBe('eager')
    expect(coverImg.attributes('decoding')).toBe('sync')
    expect(coverImg.attributes('fetchpriority')).toBe('high')
    expect(coverImg.attributes('width')).toBe('1440')
    expect(coverImg.attributes('height')).toBe('560')
    await coverImg.trigger('error')
    expect(coverImg.attributes('src')).toBe(DEFAULT_BLOG_COVER)

    // Client OG siteLogo uses selected cover
    expect(mocks.writePageHead).toHaveBeenCalledWith({
      title: 'Safe Markdown Guide · Sub2API',
      headline: 'Safe Markdown Guide',
      publishedAt: '2026-12-02T08:00:00Z',
      description: 'How we sanitize user content',
      siteName: 'Sub2API',
      siteLogo: VALID_COVER_1,
      path: '/blog/safe-markdown',
      type: 'BlogPosting',
    })
    const lastHeadCall = mocks.writePageHead.mock.calls.at(-1)?.[0]
    expect(lastHeadCall).not.toHaveProperty('locale')
    expect(lastHeadCall).not.toHaveProperty('noIndex')

    // Copy link button copies URL and updates label
    const copyButton = wrapper.get('[data-testid="blog-copy-link"]')
    expect(copyButton.text()).toContain('blog.editorial.copyLink')
    await copyButton.trigger('click')
    await flushPromises()
    expect(writeText).toHaveBeenCalledWith(expect.stringContaining('/blog/safe-markdown'))
    expect(copyButton.text()).toContain('blog.editorial.copiedLink')

    // Keep reading includes other published post (not current slug) + docs/support links
    const keepReading = wrapper.get('[data-testid="blog-keep-reading"]')
    expect(keepReading.text()).toContain('December Release Notes')
    expect(keepReading.text()).not.toContain('Safe Markdown Guide')
    expect(keepReading.find('a[href="/blog/release-notes"]').exists()).toBe(true)
    expect(keepReading.find('a[href="/docs"]').exists()).toBe(true)
    expect(keepReading.find('a[href="/support"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('BlogArticleView falls back to default cover in writePageHead when article has no cover_image', async () => {
    routeState.name = 'BlogArticle'
    routeState.path = '/blog/default-cover-post'
    routeState.fullPath = '/blog/default-cover-post'
    routeState.params = { slug: 'default-cover-post' }

    mocks.publication.mockResolvedValueOnce({
      id: 99,
      slug: 'default-cover-post',
      title: 'Default Cover Post',
      description: 'Uses default art',
      published_at: '2026-12-03T08:00:00Z',
      markdown: 'Body text here.',
    })

    const wrapper = mount(BlogArticleView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()

    expect(wrapper.get('[data-testid="blog-article-cover"] img').attributes('src')).toBe(DEFAULT_BLOG_COVER)
    expect(mocks.writePageHead).toHaveBeenLastCalledWith({
      title: 'Default Cover Post · Sub2API',
      headline: 'Default Cover Post',
      publishedAt: '2026-12-03T08:00:00Z',
      description: 'Uses default art',
      siteName: 'Sub2API',
      siteLogo: DEFAULT_BLOG_COVER,
      path: '/blog/default-cover-post',
      type: 'BlogPosting',
    })
    wrapper.unmount()
  })

  it('BlogArticleView marks head noIndex in backend mode, non-indexable queries, and on 404 errors', async () => {
    routeState.name = 'BlogArticle'
    routeState.path = '/blog/missing-post'
    routeState.fullPath = '/blog/missing-post'
    routeState.params = { slug: 'missing-post' }

    mocks.publication.mockRejectedValueOnce({ status: 404 })
    const wrapper = mount(BlogArticleView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()

    expect(wrapper.find('[data-testid="blog-article-error"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('blog.notFoundTitle')
    expect(mocks.writePageHead).toHaveBeenLastCalledWith({
      title: 'blog.title · Sub2API',
      siteName: 'Sub2API',
      noIndex: true,
    })

    mocks.writePageHead.mockClear()
    appState.backendModeEnabled = true
    mocks.publication.mockResolvedValueOnce({
      id: 12,
      slug: 'internal-post',
      title: 'Internal Post',
      description: 'Desc',
      published_at: '2026-12-02T08:00:00Z',
      markdown: 'Body',
    })
    routeState.params = { slug: 'internal-post' }
    routeState.path = '/blog/internal-post'
    routeState.fullPath = '/blog/internal-post'
    await flushPromises()

    expect(mocks.writePageHead).toHaveBeenLastCalledWith({
      title: 'Internal Post · Sub2API',
      siteName: 'Sub2API',
      noIndex: true,
    })
    wrapper.unmount()
  })

  it('pluralizes English blog.totalPosts correctly and ships complete blog.editorial copy across all 9 locales', () => {
    const i18n = createI18n({
      legacy: false,
      locale: 'en',
      messages: { en: { blog: enBlog } },
    })
    expect(i18n.global.t('blog.totalPosts', 1)).toBe('1 article')
    expect(i18n.global.t('blog.totalPosts', 2)).toBe('2 articles')

    const expectedKeys = Object.keys(enBlog.editorial).sort()
    const allLocales: Record<string, Record<string, string>> = {
      en: enBlog.editorial,
      zh: zhBlog.editorial,
      'zh-TW': zhTW.blog.editorial,
      ja: ja.blog.editorial,
      ko: ko.blog.editorial,
      es: es.blog.editorial,
      fr: fr.blog.editorial,
      de: de.blog.editorial,
      'pt-BR': ptBR.blog.editorial,
    }

    for (const [code, editorial] of Object.entries(allLocales)) {
      expect(Object.keys(editorial).sort(), `${code} blog.editorial keys`).toEqual(expectedKeys)
      for (const [key, value] of Object.entries(editorial)) {
        expect(typeof value === 'string' && value.trim().length > 0, `${code}.blog.editorial.${key}`).toBe(true)
      }
    }
  })

  it('estimateReadingMinutes estimates Latin and CJK reading time accurately', () => {
    expect(estimateReadingMinutes('')).toBe(0)
    expect(estimateReadingMinutes('Short paragraph with a few words.')).toBe(1)
    expect(estimateReadingMinutes('word '.repeat(660))).toBe(3)
    expect(estimateReadingMinutes('测试中文内容阅读时长计算'.repeat(100))).toBe(3)
  })
})
