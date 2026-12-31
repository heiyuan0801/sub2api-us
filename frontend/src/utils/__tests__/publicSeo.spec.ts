import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { indexablePublicQuery, publicRouteSeo, writePageHead } from '@/utils/publicSeo'
import enPublic from '@/i18n/locales/en/public'
import zhPublic from '@/i18n/locales/zh/public'
import zhTW from '@/i18n/locales/zh-TW'
import ja from '@/i18n/locales/ja'
import ko from '@/i18n/locales/ko'
import es from '@/i18n/locales/es'
import fr from '@/i18n/locales/fr'
import de from '@/i18n/locales/de'
import ptBR from '@/i18n/locales/pt-BR'

vi.mock('@/i18n', () => ({ i18n: { global: { t: (key: string) => key } } }))

const originTag = '<meta name="public-site-origin" content="https://gateway.example/portal">'
const canonical = () => document.querySelector<HTMLLinkElement>('link[rel="canonical"]')?.href
const rssLink = () => document.querySelector<HTMLLinkElement>('link[rel="alternate"][type="application/rss+xml"]')?.href
const metadata = (name: string) => document.querySelector<HTMLMetaElement>(`meta[name="${name}"]`)?.content
const property = (name: string) => document.querySelector<HTMLMetaElement>(`meta[property="${name}"]`)?.content

let initialHead: string
beforeEach(() => {
  initialHead = document.head.innerHTML
  document.head.innerHTML = originTag
})
afterEach(() => { document.head.innerHTML = initialHead })

describe('public page SEO', () => {
  it('registers public routes so App.vue never clobbers portal/trust pages to noindex', () => {
    const expected: Record<string, { key: string; path: string; type: string; translated: boolean }> = {
      Home: { key: 'home', path: '/home', type: 'WebPage', translated: true },
      ModelPlaza: { key: 'market', path: '/model-plaza', type: 'CollectionPage', translated: true },
      DocsIndex: { key: 'docs', path: '/docs', type: 'CollectionPage', translated: true },
      BlogIndex: { key: 'blog', path: '/blog', type: 'Blog', translated: false },
      Quickstart: { key: 'quickstart', path: '/quickstart', type: 'WebPage', translated: true },
      Download: { key: 'download', path: '/download', type: 'WebPage', translated: true },
      ServiceStatus: { key: 'status', path: '/status', type: 'WebPage', translated: true },
      Support: { key: 'support', path: '/support', type: 'WebPage', translated: true },
      CustomerTerms: { key: 'terms', path: '/terms', type: 'WebPage', translated: true },
      PrivacyPolicy: { key: 'privacy', path: '/privacy', type: 'WebPage', translated: true },
      RefundPolicy: { key: 'refundPolicy', path: '/refund-policy', type: 'WebPage', translated: true },
      JapanTokushoho: { key: 'tokushoho', path: '/legal/tokushoho', type: 'WebPage', translated: true },
    }
    for (const [routeName, config] of Object.entries(expected)) {
      expect(publicRouteSeo(routeName)).toEqual(config)
    }
    expect(publicRouteSeo('Login')).toBeUndefined()
    expect(publicRouteSeo('Dashboard')).toBeUndefined()
    expect(publicRouteSeo('AdminDashboard')).toBeUndefined()
  })

  it('canonicalizes the translated market and advertises every localized URL', () => {
    writePageHead({
      title: 'AIモデル料金比較・API価格', description: 'AIモデルの料金を比較', siteName: 'Gateway',
      path: '/model-plaza', type: 'CollectionPage', locale: 'ja', urlLocale: 'ja', translated: true,
    })
    expect(canonical()).toBe('https://gateway.example/portal/model-plaza?lang=ja')
    expect(rssLink()).toBe('https://gateway.example/portal/blog/rss.xml')
    const alternates = [...document.querySelectorAll<HTMLLinkElement>('link[hreflang]')]
    expect(alternates.map(link => link.hreflang)).toEqual([
      'en', 'zh-Hans', 'zh-Hant', 'ja', 'ko', 'es', 'fr', 'de', 'pt-BR', 'x-default',
    ])
    expect(alternates.find(link => link.hreflang === 'zh-Hant')?.href).toBe('https://gateway.example/portal/model-plaza?lang=zh-TW')
    const script = document.getElementById('public-seo-jsonld')
    expect(script?.getAttribute('type')).toBe('application/ld+json')
    expect(JSON.parse(script?.textContent ?? '{}')['@graph'][1]).toMatchObject({ '@type': 'CollectionPage', url: canonical() })
    expect(metadata('robots')).toBeUndefined()
  })

  it('falls back to 1200x630 /og-default.png when siteLogo is empty, SVG, or data URI', () => {
    for (const badLogo of [undefined, '', '/logo.svg', 'https://cdn.example/brand.SVG', 'data:image/png;base64,abc']) {
      writePageHead({
        title: 'Privacy · Gateway',
        description: 'Zero Data Retention',
        siteName: 'Gateway',
        siteLogo: badLogo,
        path: '/privacy',
        type: 'WebPage',
        locale: 'en',
        translated: true,
      })
      expect(property('og:image')).toBe('https://gateway.example/og-default.png')
      expect(property('og:image:width')).toBe('1200')
      expect(property('og:image:height')).toBe('630')
      expect(metadata('twitter:card')).toBe('summary_large_image')
      expect(metadata('twitter:title')).toBe('Privacy · Gateway')
      expect(metadata('twitter:description')).toBe('Zero Data Retention')
      expect(metadata('twitter:image')).toBe('https://gateway.example/og-default.png')
    }
  })

  it('emits Organization, SoftwareApplication, and localized FAQPage JSON-LD on /home', () => {
    writePageHead({
      title: 'Unified AI API Gateway · Gateway',
      description: 'Access Claude, GPT, and Gemini',
      siteName: 'Gateway',
      supportEmail: 'support@gateway.example',
      supportDiscordUrl: 'https://discord.gg/gateway',
      path: '/home',
      type: 'WebPage',
      locale: 'ja',
      urlLocale: 'ja',
      translated: true,
    })
    const graph = JSON.parse(document.getElementById('public-seo-jsonld')!.textContent!)['@graph'] as Record<string, unknown>[]
    expect(graph[0]).toMatchObject({ '@type': 'WebSite', name: 'Gateway' })
    expect(graph[1]).toMatchObject({ '@type': 'WebPage', url: 'https://gateway.example/portal/home?lang=ja' })
    expect(graph[2]).toMatchObject({
      '@type': 'Organization',
      name: 'Gateway',
      email: 'support@gateway.example',
      contactPoint: { '@type': 'ContactPoint', email: 'support@gateway.example' },
      sameAs: ['https://discord.gg/gateway'],
    })
    expect(graph[3]).toMatchObject({
      '@type': 'SoftwareApplication',
      applicationCategory: 'DeveloperApplication',
      name: 'Gateway',
    })
    expect(graph[4]).toMatchObject({
      '@type': 'FAQPage',
      '@id': 'https://gateway.example/portal/home?lang=ja#faq',
      url: 'https://gateway.example/portal/home?lang=ja',
      inLanguage: 'ja',
    })
    const mainEntity = (graph[4] as { mainEntity: Array<{ '@type': string; name: string; acceptedAnswer: { '@type': string; text: string } }> }).mainEntity
    expect(mainEntity).toHaveLength(4)
    expect(mainEntity[0]).toMatchObject({ '@type': 'Question', acceptedAnswer: { '@type': 'Answer' } })
    expect(mainEntity[0].name).toContain('最初のリクエスト')

    // Custom home (translated=false, locale=undefined) omits FAQPage to match SSR.
    writePageHead({
      title: 'Gateway',
      description: 'Custom landing',
      siteName: 'Gateway',
      path: '/home',
      type: 'WebPage',
      translated: false,
    })
    const customGraph = JSON.parse(document.getElementById('public-seo-jsonld')!.textContent!)['@graph'] as Record<string, unknown>[]
    expect(customGraph.some(node => node['@type'] === 'FAQPage')).toBe(false)
  })

  it('clears metadata, RSS link, and structured data when a navigation switches to a private route', () => {
    writePageHead({ title: 'Home', siteName: 'Gateway', path: '/home', translated: true, type: 'WebPage' })
    writePageHead({ title: 'Dashboard', siteName: 'Gateway', noIndex: true })
    expect(canonical()).toBeUndefined()
    expect(rssLink()).toBeUndefined()
    expect(document.querySelectorAll('link[hreflang], meta[property^="og:"], meta[name^="twitter:"], #public-seo-jsonld')).toHaveLength(0)
    expect(metadata('robots')).toBe('noindex')
    expect(metadata('public-site-origin')).toBe('https://gateway.example/portal')
  })

  it('shares a blog article using its published URL regardless of interface language', () => {
    writePageHead({
      title: 'First API call · Gateway',
      headline: 'First API call',
      publishedAt: '2026-12-03T08:00:00Z',
      siteName: 'Gateway',
      description: 'Example',
      siteLogo: '/blog-assets/default-cover.webp',
      path: '/blog/first-api-call',
      type: 'BlogPosting',
    })
    expect(canonical()).toBe('https://gateway.example/portal/blog/first-api-call')
    expect(property('og:type')).toBe('article')
    expect(property('og:image')).toBe('https://gateway.example/blog-assets/default-cover.webp')
    expect(property('og:image:width')).toBeUndefined()
    expect(property('og:image:height')).toBeUndefined()
    expect(document.querySelectorAll('link[hreflang]')).toHaveLength(0)
    expect(metadata('twitter:card')).toBe('summary_large_image')
    expect(metadata('twitter:image')).toBe('https://gateway.example/blog-assets/default-cover.webp')
    expect(JSON.parse(document.getElementById('public-seo-jsonld')!.textContent!)['@graph'][1]).toMatchObject({
      '@type': 'BlogPosting',
      headline: 'First API call',
      datePublished: '2026-12-03T08:00:00Z',
      author: { '@id': 'https://gateway.example/portal/#organization' },
      publisher: { '@id': 'https://gateway.example/portal/#organization' },
      mainEntityOfPage: { '@type': 'WebPage', '@id': 'https://gateway.example/portal/blog/first-api-call' },
    })
  })

  it('limits indexable URLs to clean pages and known language parameters', () => {
    expect(indexablePublicQuery({})).toBe(true)
    expect(indexablePublicQuery({ lang: 'ko' })).toBe(true)
    expect(indexablePublicQuery({ lang: 'unknown' })).toBe(false)
    expect(indexablePublicQuery({ lang: ['zh', 'en'] })).toBe(false)
    expect(indexablePublicQuery({ embedded: '1' })).toBe(false)
    expect(indexablePublicQuery({ lang: 'ja', search: 'gpt' })).toBe(false)
  })

  it('emits Product and Offer JSON-LD with 9-locale hreflang on /models/:modelId', () => {
    writePageHead({
      title: 'claude-sonnet-4-6 API Pricing — Save 35% vs Official · Gateway',
      description: 'Access claude-sonnet-4-6 from $1.95/1M input tokens.',
      siteName: 'Gateway',
      path: '/models/claude-sonnet-4-6',
      type: 'WebPage',
      locale: 'en',
      urlLocale: 'en',
      translated: true,
      modelProduct: {
        name: 'claude-sonnet-4-6',
        providerName: 'Anthropic',
        primaryPrice: '1.95',
        priceSpecs: [
          { name: 'Input tokens', price: '1.95', unitText: '1M tokens' },
          { name: 'Output tokens', price: '9.75', unitText: '1M tokens' },
        ],
      },
    })

    expect(canonical()).toBe('https://gateway.example/portal/models/claude-sonnet-4-6')
    expect(property('og:type')).toBe('website')
    expect(metadata('robots')).toBeUndefined()
    const alternates = [...document.querySelectorAll<HTMLLinkElement>('link[hreflang]')]
    expect(alternates.map(link => link.hreflang)).toEqual([
      'en', 'zh-Hans', 'zh-Hant', 'ja', 'ko', 'es', 'fr', 'de', 'pt-BR', 'x-default',
    ])
    expect(alternates.find(link => link.hreflang === 'ja')?.href).toBe(
      'https://gateway.example/portal/models/claude-sonnet-4-6?lang=ja',
    )

    const graph = JSON.parse(document.getElementById('public-seo-jsonld')!.textContent!)['@graph'] as Record<string, unknown>[]
    expect(graph[1]).toMatchObject({
      '@type': 'WebPage',
      '@id': 'https://gateway.example/portal/models/claude-sonnet-4-6#webpage',
      mainEntity: { '@id': 'https://gateway.example/portal/models/claude-sonnet-4-6#product' },
    })
    expect(graph[3]).toMatchObject({
      '@type': 'Product',
      '@id': 'https://gateway.example/portal/models/claude-sonnet-4-6#product',
      name: 'claude-sonnet-4-6 API',
      sku: 'claude-sonnet-4-6',
      category: 'AI Model API',
      image: 'https://gateway.example/og-default.png',
      brand: { '@type': 'Brand', name: 'Anthropic' },
      offers: {
        '@type': 'Offer',
        priceCurrency: 'USD',
        price: '1.95',
        availability: 'https://schema.org/InStock',
        seller: { '@type': 'Organization', name: 'Gateway', url: 'https://gateway.example/portal/home' },
        hasMerchantReturnPolicy: {
          '@type': 'MerchantReturnPolicy',
          applicableCountry: 'US',
          returnPolicyCategory: 'https://schema.org/MerchantReturnNotPermitted',
          merchantReturnLink: 'https://gateway.example/portal/refund-policy',
        },
        shippingDetails: {
          '@type': 'OfferShippingDetails',
          shippingRate: { '@type': 'MonetaryAmount', value: '0.00', currency: 'USD' },
          shippingDestination: { '@type': 'DefinedRegion', addressCountry: 'US' },
          deliveryTime: {
            '@type': 'ShippingDeliveryTime',
            handlingTime: { '@type': 'QuantitativeValue', minValue: 0, maxValue: 0, unitCode: 'DAY' },
            transitTime: { '@type': 'QuantitativeValue', minValue: 0, maxValue: 0, unitCode: 'DAY' },
          },
        },
        priceSpecification: [
          { '@type': 'UnitPriceSpecification', name: 'Input tokens', price: '1.95', priceCurrency: 'USD', unitText: '1M tokens' },
          { '@type': 'UnitPriceSpecification', name: 'Output tokens', price: '9.75', priceCurrency: 'USD', unitText: '1M tokens' },
        ],
      },
    })
  })

  it('emits og:locale and TechArticle inLanguage without fake hreflang alternates for /docs/:slug', () => {
    writePageHead({
      title: '快速开始 · Gateway',
      description: '五分钟接入统一网关',
      siteName: 'Gateway',
      path: '/docs/quickstart',
      type: 'TechArticle',
      locale: 'zh',
    })

    expect(canonical()).toBe('https://gateway.example/portal/docs/quickstart')
    expect(property('og:locale')).toBe('zh_CN')
    expect(document.querySelectorAll('link[hreflang]')).toHaveLength(0)
    const graph = JSON.parse(document.getElementById('public-seo-jsonld')!.textContent!)['@graph'] as Record<string, unknown>[]
    expect(graph[1]).toMatchObject({
      '@type': 'TechArticle',
      url: 'https://gateway.example/portal/docs/quickstart',
      inLanguage: 'zh-Hans',
    })
  })

  it('maintains 100% SSR/CSR parity for /model-plaza meta, social card, and JSON-LD descriptions across all 9 locales', () => {
    const expectedDescriptions: Record<string, string> = {
      en: 'Compare live unified AI API input, output, and cache token prices across public models — transparent 1:1 USD pay-as-you-go rates, real-time discounts, and Zero Data Retention.',
      zh: '实时对比公开模型的统一 AI API 输入、输出与缓存 Token 单价，公开透明 1:1 美元按量计费与折扣倍率。',
      'zh-TW': '對比公開 AI 模型的輸入、輸出與快取 Token 價格。登入後可查看帳戶所屬群組的可用模型與費率。',
      ja: '公開 AI モデルの入力・出力・キャッシュトークン単価を比較できます。ログインするとアカウントのグループで利用可能なモデルとレートを確認できます。',
      ko: '공개 AI 모델의 입력·출력·캐시 토큰 요금을 비교하세요. 로그인하면 계정에 배정된 그룹의 사용 가능한 모델과 요율을 확인할 수 있습니다.',
      es: 'Compara los precios de tokens de entrada, salida y caché de los modelos de IA públicos. Inicia sesión para ver los modelos y tarifas disponibles para tu cuenta.',
      fr: 'Comparez les tarifs des jetons d’entrée, de sortie et de cache des modèles d’IA publics. Connectez-vous pour voir les modèles et tarifs disponibles pour votre compte.',
      de: 'Vergleichen Sie Eingabe-, Ausgabe- und Cache-Token-Preise öffentlicher KI-Modelle. Melden Sie sich an, um die für Ihr Konto verfügbaren Modelle und Tarife zu sehen.',
      'pt-BR': 'Compare os preços de tokens de entrada, saída e cache dos modelos de IA públicos. Faça login para ver os modelos e tarifas disponíveis para sua conta.',
    }

    const localeBundles = {
      en: enPublic,
      zh: zhPublic,
      'zh-TW': zhTW,
      ja,
      ko,
      es,
      fr,
      de,
      'pt-BR': ptBR,
    } as const

    for (const [code, bundle] of Object.entries(localeBundles)) {
      const expected = expectedDescriptions[code]
      expect(bundle.seo.market.description, `locale ${code}`).toBe(expected)

      writePageHead({
        title: `${bundle.seo.market.title} · Gateway`,
        description: bundle.seo.market.description,
        siteName: 'Gateway',
        path: '/model-plaza',
        type: 'CollectionPage',
        locale: code as keyof typeof localeBundles,
        urlLocale: code as keyof typeof localeBundles,
        translated: true,
      })

      expect(metadata('description')).toBe(expected)
      expect(property('og:description')).toBe(expected)
      expect(metadata('twitter:description')).toBe(expected)
      const graph = JSON.parse(document.getElementById('public-seo-jsonld')!.textContent!)['@graph'] as Record<string, unknown>[]
      expect(graph[1]).toMatchObject({
        '@type': 'CollectionPage',
        description: expected,
      })
    }
  })
})
