import { i18n } from '@/i18n'
import { availableLocales, DEFAULT_LOCALE, isLocaleCode, localizedPublicPath, type LocaleCode } from '@/i18n/localeConfig'
import { gatewayDetailsCopy } from '@/components/public/home/gatewayDetailsCopy'

export const DEFAULT_OG_IMAGE_PATH = '/og-default.png'
export const DEFAULT_OG_IMAGE_WIDTH = '1200'
export const DEFAULT_OG_IMAGE_HEIGHT = '630'

const pages = {
  Home: { key: 'home', path: '/home', type: 'WebPage', translated: true },
  ModelPlaza: { key: 'market', path: '/model-plaza', type: 'CollectionPage', translated: true },
  SubscriptionPricing: { key: 'plans', path: '/plans', type: 'CollectionPage', translated: true },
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
} as const

export type PublicPage = typeof pages[keyof typeof pages]

// These descriptions mirror the initial HTML rendered by backend/internal/web.
export function publicRouteSeo(name: unknown): PublicPage | undefined {
  return typeof name === 'string' && Object.prototype.hasOwnProperty.call(pages, name)
    ? pages[name as keyof typeof pages]
    : undefined
}

export function indexablePublicQuery(query: Readonly<Record<string, unknown>>): boolean {
  return Object.keys(query).every(key => key === 'lang' && isLocaleCode(query.lang))
}

export interface ModelPriceSpecificationSeo {
  name: string
  price: string
  unitText: string
}

export interface ModelProductSeo {
  name: string
  providerName: string
  description?: string
  primaryPrice?: string
  priceSpecs?: ModelPriceSpecificationSeo[]
}

export interface ProviderPricingSeo {
  providerName: string
  models: { name: string; url: string }[]
}

export interface PageFaqSeo {
  q: string
  a: string
}

export interface PageBreadcrumbSeo {
  name: string
  item: string
}

interface PageHead {
  title: string
  headline?: string
  publishedAt?: string
  siteName: string
  description?: string
  siteLogo?: string
  supportEmail?: string
  supportDiscordUrl?: string
  path?: string
  locale?: LocaleCode
  urlLocale?: LocaleCode
  type?: PublicPage['type'] | 'TechArticle' | 'BlogPosting'
  translated?: boolean
  alternates?: { lang: string; path: string }[]
  modelProduct?: ModelProductSeo
  providerPricing?: ProviderPricingSeo
  faqItems?: PageFaqSeo[]
  breadcrumbItems?: PageBreadcrumbSeo[]
  noIndex?: boolean
}

function siteOrigin(): string | undefined {
  const configured = document.querySelector<HTMLMetaElement>('meta[name="public-site-origin"]')?.content
  try {
    const url = new URL(configured || (import.meta.env.DEV ? window.location.origin : ''))
    if ((url.protocol === 'https:' || url.protocol === 'http:') && !url.username && !url.password && !url.search && !url.hash) {
      return url.href.replace(/\/+$/, '')
    }
  } catch {
    // The embedded server sets the public origin only when a valid frontend URL is configured.
  }
  return undefined
}

function resolveSocialImage(
  base: string | undefined,
  logo: string | undefined
): { url?: string; isDefault: boolean } {
  const trimmed = logo?.trim()
  if (trimmed && !/^data:/i.test(trimmed)) {
    try {
      const url = new URL(trimmed, base)
      const isHttp = url.protocol === 'http:' || url.protocol === 'https:'
      const isSvg = /\.svg$/i.test(url.pathname)
      if (isHttp && !isSvg && !url.username && !url.password && !url.search && !url.hash) {
        return { url: url.href, isDefault: false }
      }
    } catch {
      // Ignore missing or invalid configured images and fall back to default OG image.
    }
  }
  if (base) {
    try {
      const fallback = new URL(DEFAULT_OG_IMAGE_PATH, base)
      if ((fallback.protocol === 'http:' || fallback.protocol === 'https:') && !fallback.username && !fallback.password) {
        return { url: fallback.href, isDefault: true }
      }
    } catch {
      // Ignore invalid base URL.
    }
  }
  return { url: undefined, isDefault: false }
}

function sanitizeHttpUrl(raw: string | undefined): string | undefined {
  const trimmed = raw?.trim()
  if (!trimmed) return undefined
  try {
    const url = new URL(trimmed)
    if ((url.protocol === 'http:' || url.protocol === 'https:') && !url.username && !url.password) {
      return url.href
    }
  } catch {
    // Ignore invalid URL.
  }
  return undefined
}

function sanitizeEmail(raw: string | undefined): string | undefined {
  const trimmed = raw?.trim()
  if (!trimmed) return undefined
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(trimmed) ? trimmed : undefined
}

function setMetadata(attribute: 'name' | 'property', name: string, content?: string) {
  const nodes = [...document.head.querySelectorAll<HTMLMetaElement>(`meta[${attribute}="${name}"]`)]
  const found = nodes.shift()
  nodes.forEach(node => node.remove())
  if (!content) {
    found?.remove()
    return
  }
  const tag = found ?? document.createElement('meta')
  tag.setAttribute(attribute, name)
  tag.setAttribute('data-public-seo', '')
  tag.content = content
  if (!found) document.head.append(tag)
}

function addLink(rel: string, href: string, hreflang?: string) {
  const link = document.createElement('link')
  link.rel = rel
  link.href = href
  if (hreflang) link.hreflang = hreflang
  link.setAttribute('data-public-seo', '')
  document.head.append(link)
}

function addRssLink(href: string) {
  const link = document.createElement('link')
  link.rel = 'alternate'
  link.type = 'application/rss+xml'
  link.title = 'Blog RSS'
  link.href = href
  link.setAttribute('data-public-seo', '')
  document.head.append(link)
}

export function writePageHead({
  title,
  headline,
  publishedAt,
  siteName,
  description,
  siteLogo,
  supportEmail,
  supportDiscordUrl,
  path,
  locale,
  urlLocale = DEFAULT_LOCALE,
  type,
  translated = false,
  alternates,
  modelProduct,
  providerPricing,
  faqItems,
  breadcrumbItems,
  noIndex = false,
}: PageHead) {
  document.title = title
  const origin = path && !noIndex ? siteOrigin() : undefined
  const url = origin && path ? origin + (translated ? localizedPublicPath(path, urlLocale) : path) : undefined
  const language = availableLocales.find(item => item.code === locale)
  const isPublic = !noIndex && Boolean(path)
  const isArticle = type === 'TechArticle' || type === 'BlogPosting'
  const resolvedImage = isPublic ? resolveSocialImage(origin, siteLogo) : { url: undefined, isDefault: false }
  const image = resolvedImage.url

  setMetadata('name', 'robots', noIndex ? 'noindex' : undefined)
  setMetadata('name', 'description', isPublic ? description : undefined)
  setMetadata('property', 'og:title', isPublic ? title : undefined)
  setMetadata('property', 'og:description', isPublic ? description : undefined)
  setMetadata('property', 'og:type', isPublic ? (isArticle ? 'article' : 'website') : undefined)
  setMetadata('property', 'og:site_name', isPublic ? siteName : undefined)
  setMetadata('property', 'og:url', url)
  setMetadata('property', 'og:image', image)
  setMetadata('property', 'og:image:width', image && resolvedImage.isDefault ? DEFAULT_OG_IMAGE_WIDTH : undefined)
  setMetadata('property', 'og:image:height', image && resolvedImage.isDefault ? DEFAULT_OG_IMAGE_HEIGHT : undefined)
  setMetadata('property', 'og:locale', isPublic ? language?.socialTag : undefined)
  setMetadata('name', 'twitter:card', isPublic ? (image ? 'summary_large_image' : 'summary') : undefined)
  setMetadata('name', 'twitter:title', isPublic ? title : undefined)
  setMetadata('name', 'twitter:description', isPublic ? description : undefined)
  setMetadata('name', 'twitter:image', image)

  document.head
    .querySelectorAll('link[rel="canonical"], link[rel="alternate"][hreflang], link[rel="alternate"][type="application/rss+xml"]')
    .forEach(node => node.remove())
  if (url) addLink('canonical', url)
  if (origin && alternates) {
    for (const link of alternates) addLink('alternate', origin + link.path, link.lang)
  } else if (translated && origin && path) {
    for (const option of availableLocales) addLink('alternate', origin + localizedPublicPath(path, option.code), option.tag)
    addLink('alternate', origin + path, 'x-default')
  }
  if (isPublic && origin) {
    addRssLink(`${origin}/blog/rss.xml`)
  }

  document.getElementById('public-seo-jsonld')?.remove()
  if (url && origin && type) {
    const validEmail = sanitizeEmail(supportEmail)
    const validDiscord = sanitizeHttpUrl(supportDiscordUrl)
    const organization: Record<string, unknown> = {
      '@type': 'Organization',
      '@id': `${origin}/#organization`,
      name: siteName,
      url: `${origin}/home`,
      ...(image ? { logo: image } : {}),
      ...(validEmail
        ? {
            email: validEmail,
            contactPoint: {
              '@type': 'ContactPoint',
              contactType: 'customer support',
              email: validEmail,
            },
          }
        : {}),
      ...(validDiscord ? { sameAs: [validDiscord] } : {}),
    }

    const pageNode: Record<string, unknown> = {
      '@type': type,
      '@id': `${url}#webpage`,
      url,
      name: title,
      description,
      ...(modelProduct ? { mainEntity: { '@id': `${url}#product` } } : {}),
      ...(providerPricing
        ? {
            mainEntity: { '@id': `${url}#pricing-list` },
            breadcrumb: { '@id': `${url}#breadcrumb` },
          }
        : breadcrumbItems?.length
          ? {
              breadcrumb: { '@id': `${url}#breadcrumb` },
            }
          : {}),
      ...(type === 'BlogPosting'
        ? {
            headline: headline || title,
            mainEntityOfPage: { '@type': 'WebPage', '@id': url },
            ...(publishedAt ? { datePublished: publishedAt } : {}),
            author: { '@id': `${origin}/#organization` },
            publisher: { '@id': `${origin}/#organization` },
            ...(image ? { image } : {}),
          }
        : {}),
      ...(language ? { inLanguage: language.tag } : {}),
      isPartOf: { '@id': `${origin}/#website` },
    }

    const graph: Record<string, unknown>[] = [
      {
        '@type': 'WebSite',
        '@id': `${origin}/#website`,
        url: `${origin}/home`,
        name: siteName,
        publisher: { '@id': `${origin}/#organization` },
      },
      pageNode,
      organization,
    ]

    if (modelProduct) {
      const productDescription = modelProduct.description || description
      graph.push({
        '@type': 'Product',
        '@id': `${url}#product`,
        name: `${modelProduct.name} API`,
        sku: modelProduct.name,
        category: 'AI Model API',
        ...(productDescription ? { description: productDescription } : {}),
        ...(image ? { image } : {}),
        url,
        brand: {
          '@type': 'Brand',
          name: modelProduct.providerName,
        },
        ...(modelProduct.primaryPrice
          ? {
              offers: {
                '@type': 'Offer',
                url,
                priceCurrency: 'USD',
                price: modelProduct.primaryPrice,
                availability: 'https://schema.org/InStock',
                seller: {
                  '@type': 'Organization',
                  name: siteName,
                  url: `${origin}/home`,
                },
                hasMerchantReturnPolicy: {
                  '@type': 'MerchantReturnPolicy',
                  applicableCountry: 'US',
                  returnPolicyCategory: 'https://schema.org/MerchantReturnNotPermitted',
                  merchantReturnLink: `${origin}/refund-policy`,
                },
                shippingDetails: {
                  '@type': 'OfferShippingDetails',
                  shippingRate: {
                    '@type': 'MonetaryAmount',
                    value: '0.00',
                    currency: 'USD',
                  },
                  shippingDestination: {
                    '@type': 'DefinedRegion',
                    addressCountry: 'US',
                  },
                  deliveryTime: {
                    '@type': 'ShippingDeliveryTime',
                    handlingTime: {
                      '@type': 'QuantitativeValue',
                      minValue: 0,
                      maxValue: 0,
                      unitCode: 'DAY',
                    },
                    transitTime: {
                      '@type': 'QuantitativeValue',
                      minValue: 0,
                      maxValue: 0,
                      unitCode: 'DAY',
                    },
                  },
                },
                ...(modelProduct.priceSpecs?.length
                  ? {
                      priceSpecification: modelProduct.priceSpecs.map(spec => ({
                        '@type': 'UnitPriceSpecification',
                        name: spec.name,
                        price: spec.price,
                        priceCurrency: 'USD',
                        unitText: spec.unitText,
                      })),
                    }
                  : {}),
              },
            }
          : {}),
      })
    }

    if (providerPricing) {
      const langSuffix = urlLocale && urlLocale !== DEFAULT_LOCALE ? `?lang=${encodeURIComponent(urlLocale)}` : ''
      graph.push(
        {
          '@type': 'ItemList',
          '@id': `${url}#pricing-list`,
          name: `${providerPricing.providerName} API Models`,
          numberOfItems: providerPricing.models.length,
          itemListElement: providerPricing.models.map((item, idx) => ({
            '@type': 'ListItem',
            position: idx + 1,
            name: `${item.name} API`,
            url: item.url,
          })),
        },
        {
          '@type': 'BreadcrumbList',
          '@id': `${url}#breadcrumb`,
          itemListElement: [
            { '@type': 'ListItem', position: 1, name: siteName, item: `${origin}/home${langSuffix}` },
            { '@type': 'ListItem', position: 2, name: 'AI Model Pricing', item: `${origin}/model-plaza${langSuffix}` },
            { '@type': 'ListItem', position: 3, name: `${providerPricing.providerName} API Pricing`, item: url },
          ],
        },
      )
    } else if (breadcrumbItems?.length) {
      graph.push({
        '@type': 'BreadcrumbList',
        '@id': `${url}#breadcrumb`,
        itemListElement: breadcrumbItems.map((crumb, idx) => ({
          '@type': 'ListItem',
          position: idx + 1,
          name: crumb.name,
          item: crumb.item,
        })),
      })
    }

    if (faqItems?.length) {
      graph.push({
        '@type': 'FAQPage',
        '@id': `${url}#faq`,
        url,
        ...(language ? { inLanguage: language.tag } : {}),
        mainEntity: faqItems.map((item) => ({
          '@type': 'Question',
          name: item.q,
          acceptedAnswer: { '@type': 'Answer', text: item.a },
        })),
      })
    }

    if (path === '/home') {
      graph.push({
        '@type': 'SoftwareApplication',
        '@id': `${origin}/#software`,
        name: siteName,
        applicationCategory: 'DeveloperApplication',
        operatingSystem: 'Web, macOS, Linux, Windows',
        url: `${origin}/home`,
        ...(description ? { description } : {}),
        provider: { '@id': `${origin}/#organization` },
      })
      if (translated && locale) {
        const faqCopy = gatewayDetailsCopy[locale]
        graph.push({
          '@type': 'FAQPage',
          '@id': `${url}#faq`,
          url,
          ...(language ? { inLanguage: language.tag } : {}),
          mainEntity: [
            {
              '@type': 'Question',
              name: faqCopy.faqStart,
              acceptedAnswer: { '@type': 'Answer', text: faqCopy.answerStart },
            },
            {
              '@type': 'Question',
              name: faqCopy.faqModels,
              acceptedAnswer: { '@type': 'Answer', text: faqCopy.answerModels },
            },
            {
              '@type': 'Question',
              name: faqCopy.faqCosts,
              acceptedAnswer: { '@type': 'Answer', text: faqCopy.answerCosts },
            },
            {
              '@type': 'Question',
              name: faqCopy.faqStatus,
              acceptedAnswer: { '@type': 'Answer', text: faqCopy.answerStatus },
            },
          ],
        })
      }
    }

    const structuredData = document.createElement('script')
    structuredData.type = 'application/ld+json'
    structuredData.id = 'public-seo-jsonld'
    structuredData.setAttribute('data-public-seo', '')
    structuredData.textContent = JSON.stringify({
      '@context': 'https://schema.org',
      '@graph': graph,
    })
    document.head.append(structuredData)
  }
}

export function localizedSeoCopy(page: PublicPage) {
  const prefix = page.key === 'blog' ? 'blog' : `seo.${page.key}`
  return {
    title: i18n.global.t(`${prefix}.title`),
    description: i18n.global.t(`${prefix}.description`),
  }
}
