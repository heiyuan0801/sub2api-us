import DOMPurify from 'dompurify'
import { sanitizeUrl } from './url'

export function sanitizeSvg(svg: string): string {
  if (!svg) return ''
  return DOMPurify.sanitize(svg, { USE_PROFILES: { svg: true, svgFilters: true } })
}

const MARKDOWN_FORBID_TAGS = [
  'script',
  'form',
  'input',
  'textarea',
  'select',
  'option',
  'button',
  'fieldset',
  'legend',
  'label',
  'iframe',
  'object',
  'embed',
  'style',
  'link',
  'meta',
  'base',
  'svg',
  'math',
  'picture',
  'source',
  'audio',
  'video',
]

const MARKDOWN_FORBID_ATTR = [
  'style',
  'onerror',
  'onload',
  'onclick',
  'onmouseover',
  'onfocus',
  'onbegin',
  'formaction',
  'action',
  'srcdoc',
  'srcset',
  'ping',
  'background',
  'poster',
  'xlink:href',
]

function hasUnsafeControlOrBackslash(value: string): boolean {
  for (let i = 0; i < value.length; i++) {
    const code = value.charCodeAt(i)
    if (code <= 0x1f || code === 0x7f || code === 0x5c) return true
  }
  return false
}

function isSvgImageUrl(value: string): boolean {
  const lower = value.trim().toLowerCase()
  return lower.startsWith('data:image/svg') || /\.svg(?:[?#].*)?$/.test(lower)
}

function sanitizeAllowedMarkdownHref(rawHref: string): { href: string; external: boolean } | null {
  if (!rawHref || hasUnsafeControlOrBackslash(rawHref)) return null
  const trimmed = rawHref.trim()
  if (!trimmed) return null
  try {
    const parsed = new URL(trimmed)
    const protocol = parsed.protocol.toLowerCase()
    if (protocol === 'https:' || protocol === 'http:') {
      if (parsed.username || parsed.password) return null
      return { href: parsed.toString(), external: true }
    }
    if (protocol === 'mailto:') {
      return { href: trimmed, external: true }
    }
    return null
  } catch {
    return null
  }
}

/**
 * Hardened DOMPurify sanitizer for Markdown-rendered HTML (model plaza descriptions,
 * announcements, etc.): strips interactive/embeddable tags, enforces safe link schemes
 * with `target="_blank" rel="noopener noreferrer"`, and blocks unsafe image sources.
 */
export function sanitizeMarkdownHtml(html: string): string {
  if (!html) return ''

  const hook = (node: Element) => {
    const tag = (node.tagName || '').toUpperCase()
    if (tag === 'A') {
      const rawHref = node.getAttribute('href')
      if (rawHref !== null) {
        const safe = sanitizeAllowedMarkdownHref(rawHref)
        if (!safe) {
          node.removeAttribute('href')
          node.removeAttribute('target')
          node.removeAttribute('rel')
        } else {
          node.setAttribute('href', safe.href)
          if (safe.external) {
            node.setAttribute('target', '_blank')
            node.setAttribute('rel', 'noopener noreferrer')
          } else {
            node.removeAttribute('target')
            node.removeAttribute('rel')
          }
        }
      } else {
        node.removeAttribute('target')
        node.removeAttribute('rel')
      }
      return
    }

    if (tag === 'IMG') {
      node.removeAttribute('srcset')
      node.removeAttribute('lowsrc')
      node.removeAttribute('dynsrc')
      const rawSrc = (node.getAttribute('src') || '').trim()
      if (!rawSrc || hasUnsafeControlOrBackslash(rawSrc) || isSvgImageUrl(rawSrc)) {
        node.remove()
        return
      }
      const safeSrc = sanitizeUrl(rawSrc, { allowRelative: true, allowDataUrl: false })
      if (!safeSrc) {
        node.remove()
        return
      }
      node.setAttribute('src', safeSrc)
      node.setAttribute('loading', 'lazy')
      node.setAttribute('referrerpolicy', 'no-referrer')
    }
  }

  DOMPurify.addHook('afterSanitizeAttributes', hook)
  try {
    return DOMPurify.sanitize(html, {
      FORBID_TAGS: MARKDOWN_FORBID_TAGS,
      FORBID_ATTR: MARKDOWN_FORBID_ATTR,
      ALLOW_DATA_ATTR: false,
    })
  } finally {
    DOMPurify.removeHook('afterSanitizeAttributes')
  }
}
