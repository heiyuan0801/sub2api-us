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

const COMPLIANCE_FOOTER_HTML = `<div style="margin-top:32px;padding-top:16px;border-top:1px solid #e5e7eb;text-align:center;font-size:12px;color:#6b7280;line-height:1.6;">
  <p style="margin:0;">You are receiving this announcement because you have an active account with us.</p>
  <p style="margin:6px 0 0;"><a href="${MERGE_TAG_UNSUBSCRIBE_URL}" style="color:#4f46e5;text-decoration:underline;">Unsubscribe from future broadcasts</a></p>
</div>`

function wrapEmailLayout(accentColor: string, eyebrow: string, heading: string, bodyHtml: string): string {
  return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>${heading}</title>
</head>
<body style="margin:0;padding:24px 12px;background-color:#f8fafc;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif;color:#0f172a;">
  <table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="max-width:600px;margin:0 auto;background-color:#ffffff;border:1px solid #e2e8f0;border-radius:12px;overflow:hidden;">
    <tr>
      <td style="height:4px;background-color:${accentColor};"></td>
    </tr>
    <tr>
      <td style="padding:32px 28px;">
        <p style="margin:0 0 8px;font-size:12px;font-weight:600;letter-spacing:0.06em;text-transform:uppercase;color:${accentColor};">${eyebrow}</p>
        <h1 style="margin:0 0 16px;font-size:24px;line-height:1.3;font-weight:700;color:#0f172a;">${heading}</h1>
        ${bodyHtml}
        ${COMPLIANCE_FOOTER_HTML}
      </td>
    </tr>
  </table>
</body>
</html>`
}

export const BROADCAST_STARTER_TEMPLATES: BroadcastStarterTemplate[] = [
  {
    id: 'model_launch',
    name: 'New Model Launch',
    subject: 'New frontier models are now live on our API',
    previewText: 'Start calling the latest flagship models with your existing API key.',
    html: wrapEmailLayout(
      '#2563eb',
      'New Model Launch',
      'New flagship models are now live',
      `<p style="margin:0 0 14px;font-size:15px;line-height:1.6;color:#334155;">Hi ${MERGE_TAG_FIRST_NAME},</p>
        <p style="margin:0 0 16px;font-size:15px;line-height:1.6;color:#334155;">We have added new frontier models to your API workspace with full streaming, prompt caching, and OpenAI / Anthropic SDK compatibility — no code migration required.</p>
        <div style="margin:20px 0;padding:16px 18px;background-color:#f1f5f9;border-radius:8px;font-size:14px;line-height:1.6;color:#1e293b;">
          <strong>Highlights:</strong>
          <ul style="margin:8px 0 0;padding-left:18px;">
            <li>Instant access using your existing API keys</li>
            <li>Transparent per-token pricing with cache read discounts</li>
            <li>Production-ready throughput and automatic failover</li>
          </ul>
        </div>
        <p style="margin:24px 0 0;">
          <a href="https://yourdomain.com/model-plaza" style="display:inline-block;padding:11px 20px;background-color:#2563eb;color:#ffffff;text-decoration:none;border-radius:8px;font-size:14px;font-weight:600;">Explore Model Plaza</a>
        </p>`
    ),
  },
  {
    id: 'product_update',
    name: 'Product Update',
    subject: 'Platform improvements: faster latency and new console tools',
    previewText: 'See what shipped this month to improve reliability and developer workflow.',
    html: wrapEmailLayout(
      '#0f766e',
      'Product Update',
      'What is new in your API console',
      `<p style="margin:0 0 14px;font-size:15px;line-height:1.6;color:#334155;">Hi ${MERGE_TAG_FIRST_NAME},</p>
        <p style="margin:0 0 16px;font-size:15px;line-height:1.6;color:#334155;">Here is a quick summary of the latest platform improvements we shipped based on developer feedback:</p>
        <ul style="margin:0 0 18px;padding-left:20px;font-size:15px;line-height:1.7;color:#334155;">
          <li><strong>Lower TTFT:</strong> Upgraded upstream routing for faster first-token latency.</li>
          <li><strong>Enhanced Analytics:</strong> Clearer token, cache, and cost breakdowns per API key.</li>
          <li><strong>Stronger Reliability:</strong> Improved multi-region health checks and failover.</li>
        </ul>
        <p style="margin:24px 0 0;">
          <a href="https://yourdomain.com/dashboard" style="display:inline-block;padding:11px 20px;background-color:#0f766e;color:#ffffff;text-decoration:none;border-radius:8px;font-size:14px;font-weight:600;">Open Dashboard</a>
        </p>`
    ),
  },
  {
    id: 'promo_offer',
    name: 'Special Offer / Top-Up Promo',
    subject: 'Limited-time top-up bonus credits for your API balance',
    previewText: 'Top up your workspace credits this week and receive extra bonus balance.',
    html: wrapEmailLayout(
      '#7c3aed',
      'Limited-Time Offer',
      'Unlock bonus credits on your next top-up',
      `<p style="margin:0 0 14px;font-size:15px;line-height:1.6;color:#334155;">Hi ${MERGE_TAG_FIRST_NAME},</p>
        <p style="margin:0 0 16px;font-size:15px;line-height:1.6;color:#334155;">To celebrate our growing developer community, we are offering bonus balance credits on qualifying top-ups for a limited time.</p>
        <div style="margin:20px 0;padding:18px;background-color:#f5f3ff;border:1px solid #ddd6fe;border-radius:8px;text-align:center;">
          <p style="margin:0;font-size:13px;font-weight:600;color:#6d28d9;text-transform:uppercase;letter-spacing:0.04em;">Bonus Credit Tiers</p>
          <p style="margin:8px 0 0;font-size:18px;font-weight:700;color:#1e1b4b;">Top up and get instant extra API credit</p>
          <p style="margin:6px 0 0;font-size:13px;color:#4c1d95;">Applied automatically to eligible accounts — credits never expire.</p>
        </div>
        <p style="margin:24px 0 0;">
          <a href="https://yourdomain.com/purchase" style="display:inline-block;padding:11px 20px;background-color:#7c3aed;color:#ffffff;text-decoration:none;border-radius:8px;font-size:14px;font-weight:600;">View Top-Up Offers</a>
        </p>`
    ),
  },
]

/**
 * Renders an email HTML preview string suitable for a sandboxed iframe `srcdoc`.
 * Replaces Resend merge tags with readable preview values and shows the automatic
 * unsubscribe compliance footer if the author has not included the unsubscribe tag.
 */
export function renderBroadcastPreviewHtml(rawHtml: string): string {
  const trimmed = rawHtml.trim()
  if (!trimmed) {
    return `<!DOCTYPE html><html><body style="font-family:sans-serif;color:#64748b;padding:24px;text-align:center;">No HTML content yet.</body></html>`
  }

  let html = trimmed
  if (!html.includes(MERGE_TAG_UNSUBSCRIBE_URL)) {
    const autoFooter = `<div style="margin-top:24px;padding-top:12px;border-top:1px solid #e5e7eb;text-align:center;font-size:12px;color:#6b7280;"><a href="#unsubscribe-preview" style="color:#4f46e5;">Unsubscribe</a></div>`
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
