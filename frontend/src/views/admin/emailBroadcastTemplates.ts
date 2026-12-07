/**
 * Starter HTML templates and merge-tag constants for Resend Email Broadcasts.
 * Merge-tag tokens intentionally live in plain TypeScript (never inside vue-i18n locale files).
 */

export const MERGE_TAG_FIRST_NAME = '{{{FIRST_NAME|there}}}'
export const MERGE_TAG_UNSUBSCRIBE_URL = '{{{RESEND_UNSUBSCRIBE_URL}}}'
export const RESEND_DASHBOARD_BROADCASTS_URL = 'https://resend.com/broadcasts'
export const RESEND_API_KEYS_URL = 'https://resend.com/api-keys'

export type BroadcastStarterTemplateId = 'model_launch' | 'product_update' | 'promo_offer'

export interface BroadcastStarterTemplate {
  id: BroadcastStarterTemplateId
  name: string
  subject: string
  previewText: string
  html: string
}

export interface BroadcastTemplateBrandOptions {
  siteName?: string
  siteUrl?: string
  siteLogo?: string
}

const DEFAULT_SITE_NAME = 'Sub2API'
const FALLBACK_SITE_URL = 'https://yourdomain.com'

export function escapeEmailHtml(value: string): string {
  return value
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

/**
 * Accepts only absolute http:// or https:// site URLs (rejecting javascript:, data:, etc.),
 * trimming trailing slashes and optional /v1 API suffix so CTA routes resolve cleanly.
 */
export function sanitizeEmailSiteUrl(value?: string): string {
  const trimmed = (value ?? '').trim()
  if (!trimmed || /[\s"'<>]/.test(trimmed)) {
    return ''
  }
  try {
    const parsed = new URL(trimmed)
    const protocol = parsed.protocol.toLowerCase()
    if (protocol !== 'http:' && protocol !== 'https:') {
      return ''
    }
    return parsed.toString().replace(/\/+$/, '').replace(/\/v1$/i, '')
  } catch {
    return ''
  }
}

/**
 * Accepts only https:// URLs for email <img> logos (never http://, javascript:, or data: URIs).
 */
export function sanitizeEmailLogoUrl(value?: string): string {
  const trimmed = (value ?? '').trim()
  if (!trimmed || /[\s"'<>]/.test(trimmed)) {
    return ''
  }
  try {
    const parsed = new URL(trimmed)
    if (parsed.protocol.toLowerCase() !== 'https:') {
      return ''
    }
    return parsed.toString()
  } catch {
    return ''
  }
}

interface LayoutOptions {
  accentColor: string
  pillLabel: string
  pillBg: string
  pillBorder: string
  pillText: string
  heading: string
  bodyHtml: string
  safeSiteName: string
  safeMonogram: string
  safeSiteUrl: string
  safeLogoUrl: string
}

function buildBrandMarkHtml(safeSiteName: string, safeMonogram: string, safeLogoUrl: string): string {
  if (safeLogoUrl) {
    return `<img src="${escapeEmailHtml(safeLogoUrl)}" alt="${safeSiteName}" width="26" height="26" style="display:inline-block;width:26px;height:26px;border-radius:6px;vertical-align:middle;object-fit:contain;" />`
  }
  return `<span style="display:inline-block;width:26px;height:26px;line-height:26px;text-align:center;border-radius:6px;background-color:#09090b;color:#ffffff;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif;font-size:13px;font-weight:700;vertical-align:middle;">${safeMonogram}</span>`
}

function formatDisplayHost(safeSiteUrl: string): string {
  try {
    return new URL(safeSiteUrl).host
  } catch {
    return safeSiteUrl
  }
}

function wrapBrandedEmailLayout(opts: LayoutOptions): string {
  const safeHeading = escapeEmailHtml(opts.heading)
  const safePill = escapeEmailHtml(opts.pillLabel)
  const brandMark = buildBrandMarkHtml(opts.safeSiteName, opts.safeMonogram, opts.safeLogoUrl)
  const escapedSiteHref = opts.safeSiteUrl ? escapeEmailHtml(opts.safeSiteUrl) : ''
  const escapedSiteHost = opts.safeSiteUrl ? escapeEmailHtml(formatDisplayHost(opts.safeSiteUrl)) : ''

  const footerBrandLine = escapedSiteHref
    ? `${opts.safeSiteName} &middot; <a href="${escapedSiteHref}" style="color:#52525b;text-decoration:none;">${escapedSiteHost}</a>`
    : opts.safeSiteName

  return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>${safeHeading} &mdash; ${opts.safeSiteName}</title>
</head>
<body style="margin:0;padding:32px 12px;background-color:#f4f4f5;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,'Helvetica Neue',Arial,sans-serif;color:#18181b;-webkit-font-smoothing:antialiased;">
  <table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="max-width:600px;margin:0 auto;background-color:#ffffff;border:1px solid #e4e4e7;border-radius:14px;overflow:hidden;">
    <tr>
      <td style="height:3px;background-color:${opts.accentColor};font-size:0;line-height:0;">&nbsp;</td>
    </tr>
    <tr>
      <td style="padding:20px 28px;border-bottom:1px solid #f4f4f5;">
        <table role="presentation" width="100%" cellspacing="0" cellpadding="0">
          <tr>
            <td align="left" valign="middle" style="white-space:nowrap;">
              ${brandMark}
              <span style="display:inline-block;margin-left:9px;font-size:14px;font-weight:600;letter-spacing:-0.01em;color:#09090b;vertical-align:middle;">${opts.safeSiteName}</span>
            </td>
            <td align="right" valign="middle">
              <span style="display:inline-block;padding:4px 10px;border-radius:9999px;background-color:${opts.pillBg};border:1px solid ${opts.pillBorder};color:${opts.pillText};font-size:11px;font-weight:600;letter-spacing:0.04em;text-transform:uppercase;">${safePill}</span>
            </td>
          </tr>
        </table>
      </td>
    </tr>
    <tr>
      <td style="padding:28px;">
        <h1 style="margin:0 0 14px;font-size:22px;line-height:1.3;font-weight:600;letter-spacing:-0.02em;color:#09090b;">${safeHeading}</h1>
        ${opts.bodyHtml}
      </td>
    </tr>
    <tr>
      <td style="padding:18px 28px;border-top:1px solid #f4f4f5;background-color:#fafafa;text-align:center;font-size:12px;line-height:1.6;color:#71717a;">
        <p style="margin:0;font-weight:500;color:#52525b;">${footerBrandLine}</p>
        <p style="margin:6px 0 0;">You are receiving this announcement because you have an active account with ${opts.safeSiteName}.</p>
        <p style="margin:6px 0 0;"><a href="${MERGE_TAG_UNSUBSCRIBE_URL}" style="color:#52525b;text-decoration:underline;">Unsubscribe from future broadcasts</a></p>
      </td>
    </tr>
  </table>
</body>
</html>`
}

export function buildBroadcastStarterTemplates(
  options: BroadcastTemplateBrandOptions = {}
): BroadcastStarterTemplate[] {
  const rawSiteName = options.siteName?.trim() || DEFAULT_SITE_NAME
  const safeSiteName = escapeEmailHtml(rawSiteName)
  const safeMonogram = escapeEmailHtml(rawSiteName.match(/[A-Za-z0-9]/)?.[0]?.toUpperCase() || 'S')
  const safeSiteUrl = sanitizeEmailSiteUrl(options.siteUrl)
  const safeLogoUrl = sanitizeEmailLogoUrl(options.siteLogo)
  const ctaBaseUrl = safeSiteUrl || FALLBACK_SITE_URL

  const ctaButton = (path: string, label: string): string => {
    const safeHref = escapeEmailHtml(`${ctaBaseUrl}${path}`)
    return `<p style="margin:24px 0 0;">
          <a href="${safeHref}" style="display:inline-block;padding:11px 20px;background-color:#09090b;color:#ffffff;text-decoration:none;border-radius:8px;font-size:14px;font-weight:600;letter-spacing:-0.01em;">${escapeEmailHtml(label)}</a>
        </p>`
  }

  return [
    {
      id: 'model_launch',
      name: 'New Model Launch',
      subject: 'New frontier models are now live on our API',
      previewText: 'Start calling the latest flagship models with your existing API key.',
      html: wrapBrandedEmailLayout({
        accentColor: '#10b981',
        pillLabel: 'New Model Launch',
        pillBg: '#ecfdf5',
        pillBorder: '#a7f3d0',
        pillText: '#047857',
        heading: 'New flagship models are now live',
        safeSiteName,
        safeMonogram,
        safeSiteUrl,
        safeLogoUrl,
        bodyHtml: `<p style="margin:0 0 14px;font-size:15px;line-height:1.65;color:#3f3f46;">Hi ${MERGE_TAG_FIRST_NAME},</p>
        <p style="margin:0 0 18px;font-size:15px;line-height:1.65;color:#3f3f46;">We just enabled new frontier models on ${safeSiteName} with full streaming, prompt caching, and drop-in OpenAI &amp; Anthropic SDK compatibility &mdash; no code migration required.</p>
        <table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="margin:18px 0;background-color:#fafafa;border:1px solid #e4e4e7;border-radius:10px;">
          <tr>
            <td style="padding:16px 18px;font-size:14px;line-height:1.65;color:#27272a;">
              <p style="margin:0 0 8px;font-size:12px;font-weight:600;letter-spacing:0.05em;text-transform:uppercase;color:#047857;">Highlights</p>
              <ul style="margin:0;padding-left:18px;color:#3f3f46;">
                <li style="margin-bottom:4px;">Instant access using your existing API keys</li>
                <li style="margin-bottom:4px;">Transparent per-token pricing with prompt cache discounts</li>
                <li>Production throughput with automatic upstream failover</li>
              </ul>
            </td>
          </tr>
        </table>
        ${ctaButton('/model-plaza', 'Explore Model Plaza')}`,
      }),
    },
    {
      id: 'product_update',
      name: 'Product Update',
      subject: 'Platform improvements: faster latency and new console tools',
      previewText: 'See what shipped this month to improve reliability and developer workflow.',
      html: wrapBrandedEmailLayout({
        accentColor: '#09090b',
        pillLabel: 'Product Update',
        pillBg: '#f4f4f5',
        pillBorder: '#e4e4e7',
        pillText: '#3f3f46',
        heading: 'What is new in your API console',
        safeSiteName,
        safeMonogram,
        safeSiteUrl,
        safeLogoUrl,
        bodyHtml: `<p style="margin:0 0 14px;font-size:15px;line-height:1.65;color:#3f3f46;">Hi ${MERGE_TAG_FIRST_NAME},</p>
        <p style="margin:0 0 18px;font-size:15px;line-height:1.65;color:#3f3f46;">Here is a concise summary of the latest ${safeSiteName} improvements we shipped based on developer feedback:</p>
        <table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="margin:18px 0;background-color:#fafafa;border:1px solid #e4e4e7;border-radius:10px;">
          <tr>
            <td style="padding:16px 18px;font-size:14px;line-height:1.65;color:#3f3f46;">
              <ul style="margin:0;padding-left:18px;">
                <li style="margin-bottom:6px;"><strong style="color:#09090b;">Lower TTFT:</strong> Upgraded upstream routing for faster first-token latency.</li>
                <li style="margin-bottom:6px;"><strong style="color:#09090b;">Clearer Usage Analytics:</strong> Granular token, cache-read, and cost breakdowns per key.</li>
                <li><strong style="color:#09090b;">Higher Reliability:</strong> Smarter multi-region health checks and zero-downtime failover.</li>
              </ul>
            </td>
          </tr>
        </table>
        ${ctaButton('/dashboard', 'Open Console')}`,
      }),
    },
    {
      id: 'promo_offer',
      name: 'Special Offer / Top-Up Promo',
      subject: 'Limited-time top-up bonus credits for your API balance',
      previewText: 'Top up your workspace credits this week and receive extra bonus balance.',
      html: wrapBrandedEmailLayout({
        accentColor: '#059669',
        pillLabel: 'Top-Up Promo',
        pillBg: '#ecfdf5',
        pillBorder: '#a7f3d0',
        pillText: '#047857',
        heading: 'Unlock bonus credits on your next top-up',
        safeSiteName,
        safeMonogram,
        safeSiteUrl,
        safeLogoUrl,
        bodyHtml: `<p style="margin:0 0 14px;font-size:15px;line-height:1.65;color:#3f3f46;">Hi ${MERGE_TAG_FIRST_NAME},</p>
        <p style="margin:0 0 18px;font-size:15px;line-height:1.65;color:#3f3f46;">To thank our developer community on ${safeSiteName}, we are offering bonus API credits on qualifying balance top-ups for a limited time.</p>
        <table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="margin:18px 0;background-color:#ecfdf5;border:1px solid #a7f3d0;border-radius:10px;">
          <tr>
            <td style="padding:18px 20px;text-align:center;">
              <p style="margin:0;font-size:11px;font-weight:600;letter-spacing:0.06em;text-transform:uppercase;color:#047857;">Bonus Credit Tiers</p>
              <p style="margin:8px 0 0;font-size:18px;font-weight:600;letter-spacing:-0.01em;color:#09090b;">Top up now and receive instant extra API balance</p>
              <p style="margin:6px 0 0;font-size:13px;line-height:1.5;color:#3f3f46;">Applied automatically to eligible accounts &mdash; credits never expire.</p>
            </td>
          </tr>
        </table>
        ${ctaButton('/purchase', 'View Top-Up Offers')}`,
      }),
    },
  ]
}

export const BROADCAST_STARTER_TEMPLATES: BroadcastStarterTemplate[] = buildBroadcastStarterTemplates()

/**
 * Renders an email HTML preview string suitable for a sandboxed iframe `srcdoc`.
 * Replaces Resend merge tags with readable preview values and shows the automatic
 * unsubscribe compliance footer if the author has not included the unsubscribe tag.
 */
export function renderBroadcastPreviewHtml(rawHtml: string): string {
  const trimmed = rawHtml.trim()
  if (!trimmed) {
    return `<!DOCTYPE html><html><body style="font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;color:#71717a;padding:24px;text-align:center;">No HTML content yet.</body></html>`
  }

  let html = trimmed
  if (!html.includes(MERGE_TAG_UNSUBSCRIBE_URL)) {
    const autoFooter = `<div style="margin-top:24px;padding-top:12px;border-top:1px solid #e4e4e7;text-align:center;font-size:12px;color:#71717a;"><a href="#unsubscribe-preview" style="color:#52525b;text-decoration:underline;">Unsubscribe</a></div>`
    if (/<\/body>/i.test(html)) {
      html = html.replace(/<\/body>/i, `${autoFooter}</body>`)
    } else {
      html = `${html}\n${autoFooter}`
    }
  }

  // Render {{{FIRST_NAME|fallback}}} -> fallback (or "there") and {{{RESEND_UNSUBSCRIBE_URL}}} -> #unsubscribe-preview
  html = html.replace(/\{\{\{FIRST_NAME(?:\|([^}]*))?\}\}\}/g, (_match, fallback) => {
    const value = typeof fallback === 'string' && fallback.trim() ? fallback.trim() : 'there'
    return value
  })
  html = html.split(MERGE_TAG_UNSUBSCRIBE_URL).join('#unsubscribe-preview')

  return html
}
