import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { reactive, ref } from 'vue'
import type { DocNavigation, DocPublication } from '@/api/docs'

const mocks = vi.hoisted(() => ({
  navigation: vi.fn<(signal?: AbortSignal, lang?: string) => Promise<DocNavigation>>(),
  article: vi.fn<(slug: string, signal?: AbortSignal, lang?: string) => Promise<DocPublication>>(),
  writePageHead: vi.fn(),
  fetchPublicSettings: vi.fn(),
}))

const routeState = reactive({
  name: 'DocsIndex',
  path: '/docs',
  fullPath: '/docs',
  params: {} as Record<string, string>,
  query: {} as Record<string, string>,
  hash: '',
})

const appState = reactive({
  siteName: 'Sub2API',
  siteLogo: '',
  backendModeEnabled: false,
  publicSettingsLoaded: true,
  fetchPublicSettings: mocks.fetchPublicSettings,
})

const authState = reactive({
  isAuthenticated: false,
  isAdmin: false,
  user: null as { id?: number } | null,
})

vi.mock('@/api/docs', () => ({
  docsAPI: {
    navigation: mocks.navigation,
    article: mocks.article,
    search: vi.fn().mockResolvedValue([]),
  },
}))

vi.mock('@/utils/publicSeo', () => ({
  indexablePublicQuery: () => true,
  writePageHead: mocks.writePageHead,
}))

vi.mock('@/stores/app', () => ({ useAppStore: () => appState }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => authState }))

vi.mock('vue-router', () => ({
  RouterLink: {
    props: ['to'],
    template: '<a :href="typeof to === \'string\' ? to : to.path"><slot /></a>',
  },
  useRoute: () => routeState,
  useRouter: () => ({
    push: vi.fn(),
    resolve: (to: { path?: string; hash?: string }) => ({ href: `${to.path || ''}${to.hash || ''}` }),
  }),
}))

const testLocale = ref('en')
vi.mock('vue-i18n', async (importOriginal) => ({
  ...(await importOriginal<typeof import('vue-i18n')>()),
  useI18n: () => ({
    locale: testLocale,
    t: (key: string) => key,
  }),
}))

import DocsView from '../DocsView.vue'

function sampleNavigation(): DocNavigation {
  return {
    categories: [
      { id: 1, name: 'Getting Started' },
      { id: 2, name: 'SDKs & Integrations' },
    ],
    articles: [
      {
        id: 10,
        category_id: 1,
        slug: 'quickstart-overview',
        title: 'Quickstart Overview',
        description: 'Send your first streaming call in minutes.',
        visibility: 'public',
      },
      {
        id: 11,
        category_id: 2,
        slug: 'openai-sdk',
        title: 'OpenAI SDK Reference',
        description: 'Drop-in OpenAI SDK configuration.',
        visibility: 'public',
      },
    ],
  }
}

function mountDocs() {
  return mount(DocsView, {
    global: {
      stubs: {
        LocaleSwitcher: true,
        DocsNavigation: true,
        DocsSearch: true,
        USlideover: true,
        RouterLink: {
          props: ['to'],
          template: '<a :href="typeof to === \'string\' ? to : (to.params?.slug ? `/docs/${to.params.slug}` : to.path)"><slot /></a>',
        },
      },
    },
  })
}

describe('DocsView directory index vs article detail', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    testLocale.value = 'en'
    routeState.name = 'DocsIndex'
    routeState.path = '/docs'
    routeState.fullPath = '/docs'
    routeState.params = {}
    routeState.query = {}
    routeState.hash = ''
    mocks.navigation.mockResolvedValue(sampleNavigation())
  })

  it('keeps /docs heading and intro visible while navigation loads to avoid CLS', async () => {
    let resolveNav!: (nav: DocNavigation) => void
    mocks.navigation.mockReturnValueOnce(new Promise<DocNavigation>((resolve) => {
      resolveNav = resolve
    }))

    const wrapper = mountDocs()
    expect(wrapper.find('h1').text()).toBe('seo.docs.title')
    expect(wrapper.text()).toContain('seo.docs.description')

    resolveNav(sampleNavigation())
    await flushPromises()
    expect(wrapper.find('[data-testid="docs-directory"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('renders Documentation Directory Index on /docs with clickable /docs/:slug links without auto-opening the first article', async () => {
    const wrapper = mountDocs()
    await flushPromises()

    expect(mocks.navigation).toHaveBeenCalledTimes(1)
    expect(mocks.article).not.toHaveBeenCalled()

    const directory = wrapper.get('[data-testid="docs-directory"]')
    expect(directory.text()).toContain('seo.docs.title')
    expect(directory.text()).toContain('Getting Started')
    expect(directory.text()).toContain('SDKs & Integrations')

    const links = directory.findAll('[data-testid="docs-directory-link"]')
    expect(links.map(node => node.attributes('href'))).toEqual([
      '/docs/quickstart-overview',
      '/docs/openai-sdk',
    ])
    expect(wrapper.find('[data-testid="docs-article-view"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('renders selected doc article with TechArticle SEO metadata on /docs/:slug', async () => {
    routeState.name = 'DocsArticle'
    routeState.path = '/docs/openai-sdk'
    routeState.fullPath = '/docs/openai-sdk'
    routeState.params = { slug: 'openai-sdk' }

    mocks.article.mockResolvedValueOnce({
      id: 11,
      category_id: 2,
      slug: 'openai-sdk',
      title: 'OpenAI SDK Reference',
      description: 'Drop-in OpenAI SDK configuration.',
      visibility: 'public',
      markdown: '## Setup\n\nConfigure your base URL.',
      seo_title: 'OpenAI SDK Reference',
      seo_description: 'Drop-in OpenAI SDK configuration.',
      published_at: '2026-12-01T00:00:00Z',
    })

    const wrapper = mountDocs()
    await flushPromises()

    expect(mocks.article).toHaveBeenCalledWith('openai-sdk', expect.any(AbortSignal), 'en')
    expect(wrapper.find('[data-testid="docs-directory"]').exists()).toBe(false)
    const articleView = wrapper.get('[data-testid="docs-article-view"]')
    expect(articleView.text()).toContain('OpenAI SDK Reference')
    expect(mocks.writePageHead).toHaveBeenLastCalledWith(expect.objectContaining({
      path: '/docs/openai-sdk',
      type: 'TechArticle',
      locale: 'en',
      noIndex: false,
    }))
    expect(document.documentElement.lang).toBe('en')
    wrapper.unmount()
  })

  it('detects Chinese doc content language, sets html lang="zh-Hans" and og/JSON-LD locale="zh" with zero hreflang, and restores html lang on unmount', async () => {
    document.documentElement.lang = 'en'
    routeState.name = 'DocsArticle'
    routeState.path = '/docs/quickstart'
    routeState.fullPath = '/docs/quickstart'
    routeState.params = { slug: 'quickstart' }

    mocks.article.mockResolvedValueOnce({
      id: 12,
      category_id: 1,
      slug: 'quickstart',
      title: '快速开始',
      description: '五分钟接入统一 AI API 网关。',
      visibility: 'public',
      markdown: '## 简介\n\n发送你的第一个请求。',
      seo_title: '快速开始指南',
      seo_description: '五分钟接入统一 AI API 网关。',
      published_at: '2026-12-01T00:00:00Z',
    })

    const wrapper = mountDocs()
    await flushPromises()

    expect(document.documentElement.lang).toBe('zh-Hans')
    expect(wrapper.get('[data-testid="docs-article-view"]').attributes('lang')).toBe('zh-Hans')
    const headPayload = mocks.writePageHead.mock.calls.at(-1)?.[0]
    expect(headPayload).toMatchObject({
      path: '/docs/quickstart',
      type: 'TechArticle',
      locale: 'zh',
      noIndex: false,
    })
    expect(headPayload).not.toHaveProperty('translated')
    expect(headPayload).not.toHaveProperty('alternates')

    wrapper.unmount()
    expect(document.documentElement.lang).toBe('en')
  })

  it('preserves ?lang=ja on /docs directory links and passes lang to docsAPI.navigation', async () => {
    testLocale.value = 'ja'
    routeState.name = 'DocsIndex'
    routeState.path = '/docs'
    routeState.fullPath = '/docs?lang=ja'
    routeState.query = { lang: 'ja' }

    const wrapper = mountDocs()
    await flushPromises()

    expect(mocks.navigation).toHaveBeenCalledWith(expect.any(AbortSignal), 'ja')
    const links = wrapper.get('[data-testid="docs-directory"]').findAll('[data-testid="docs-directory-link"]')
    expect(links.map(node => node.attributes('href'))).toEqual([
      '/docs/quickstart-overview?lang=ja',
      '/docs/openai-sdk?lang=ja',
    ])
    wrapper.unmount()
  })

  it('emits real published hreflang alternates and clickable alternate language links on multilingual /docs/:slug', async () => {
    testLocale.value = 'ja'
    routeState.name = 'DocsArticle'
    routeState.path = '/docs/quickstart'
    routeState.fullPath = '/docs/quickstart?lang=ja'
    routeState.params = { slug: 'quickstart' }
    routeState.query = { lang: 'ja' }

    mocks.article.mockResolvedValueOnce({
      id: 12,
      category_id: 1,
      slug: 'quickstart',
      title: 'クイックスタート',
      description: '数分で統一 AI API に接続。',
      visibility: 'public',
      markdown: '## はじめに\n\n最初のリクエストを送信します。',
      seo_title: 'クイックスタートガイド',
      seo_description: '数分で統一 AI API に接続。',
      published_at: '2026-12-01T00:00:00Z',
      locale: 'ja',
      original_locale: 'zh',
      available_locales: ['zh', 'en', 'ja'],
    })

    const wrapper = mountDocs()
    await flushPromises()

    expect(mocks.article).toHaveBeenCalledWith('quickstart', expect.any(AbortSignal), 'ja')
    expect(document.documentElement.lang).toBe('ja')
    expect(wrapper.get('[data-testid="docs-article-view"]').attributes('lang')).toBe('ja')

    const altNav = wrapper.get('[data-testid="docs-alternate-languages"]')
    const altLinks = altNav.findAll('[data-testid="docs-alternate-link"]')
    expect(altLinks.map(el => ({ href: el.attributes('href'), hreflang: el.attributes('hreflang') }))).toEqual([
      { href: '/docs/quickstart', hreflang: 'en' },
      { href: '/docs/quickstart?lang=zh', hreflang: 'zh-Hans' },
    ])

    const headPayload = mocks.writePageHead.mock.calls.at(-1)?.[0]
    expect(headPayload).toMatchObject({
      path: '/docs/quickstart?lang=ja',
      type: 'TechArticle',
      locale: 'ja',
      noIndex: false,
      alternates: [
        { lang: 'en', path: '/docs/quickstart' },
        { lang: 'zh-Hans', path: '/docs/quickstart?lang=zh' },
        { lang: 'ja', path: '/docs/quickstart?lang=ja' },
        { lang: 'x-default', path: '/docs/quickstart' },
      ],
    })
    expect(headPayload).not.toHaveProperty('translated')
    wrapper.unmount()
  })

  it('uses original_locale as bare canonical and x-default when en is not published (SSR/CSR parity)', async () => {
    testLocale.value = 'zh'
    routeState.name = 'DocsArticle'
    routeState.path = '/docs/quickstart'
    routeState.fullPath = '/docs/quickstart'
    routeState.params = { slug: 'quickstart' }
    routeState.query = {}

    mocks.article.mockResolvedValueOnce({
      id: 12,
      category_id: 1,
      slug: 'quickstart',
      title: '快速开始',
      description: '五分钟接入统一 AI API 网关。',
      visibility: 'public',
      markdown: '## 简介\n\n发送你的第一个请求。',
      seo_title: '快速开始指南',
      seo_description: '五分钟接入统一 AI API 网关。',
      published_at: '2026-12-01T00:00:00Z',
      locale: 'zh',
      original_locale: 'zh',
      available_locales: ['zh', 'ja'],
    })

    const wrapper = mountDocs()
    await flushPromises()

    const altLinks = wrapper.get('[data-testid="docs-alternate-languages"]').findAll('[data-testid="docs-alternate-link"]')
    expect(altLinks.map(el => ({ href: el.attributes('href'), hreflang: el.attributes('hreflang') }))).toEqual([
      { href: '/docs/quickstart?lang=ja', hreflang: 'ja' },
    ])

    const headPayload = mocks.writePageHead.mock.calls.at(-1)?.[0]
    expect(headPayload).toMatchObject({
      path: '/docs/quickstart',
      type: 'TechArticle',
      locale: 'zh',
      noIndex: false,
      alternates: [
        { lang: 'zh-Hans', path: '/docs/quickstart' },
        { lang: 'ja', path: '/docs/quickstart?lang=ja' },
        { lang: 'x-default', path: '/docs/quickstart' },
      ],
    })
    wrapper.unmount()
  })
})
