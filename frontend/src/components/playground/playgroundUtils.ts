import { Marked } from 'marked'
import DOMPurify from 'dompurify'
import { BILLING_MODE_IMAGE } from '@/constants/channel'
import type {
  AllowedVisionMimeType,
  ChatAttachment,
  ChatMessage,
  ImageQualityOption,
  ImageSizeOption,
  PlaygroundCodeSnippets,
  PlaygroundMode,
  PlaygroundProtocolChoice,
  ResolvedProtocol,
} from './playgroundTypes'

export const MAX_VISION_IMAGE_BYTES = 5 * 1024 * 1024 // 5MB
export const ALLOWED_VISION_MIME_TYPES: readonly AllowedVisionMimeType[] = [
  'image/png',
  'image/jpeg',
  'image/webp',
]

const SAFE_DATA_IMAGE_RE = /^data:image\/(png|jpeg|jpg|webp|gif);base64,[A-Za-z0-9+/=\s]+$/i
const SAFE_HTTP_URL_RE = /^https?:\/\/[^\s<>"'`]+$/i
const SAFE_LINK_HREF_RE = /^(https?:\/\/|mailto:)/i

const IMAGE_MODEL_EXACT_RE = /(^|[-_/:])(gpt-image|dall-e|imagen|flux|seedream|midjourney|ideogram|recraft|stable-diffusion|sdxl|grok-2-image|grok-imagine-image|nano-banana|kolors|kling-image|qwen-image|wanx)/i
const IMAGE_MODEL_GENERIC_RE = /(^|[-_/:])(image|img-gen|image-gen|txt2img|text-to-image)($|[-_/:0-9])/i
const GEMINI_IMAGE_RE = /gemini[-_a-z0-9.]*image/i

const markdownParser = new Marked({
  gfm: true,
  breaks: true,
  async: false,
  renderer: {
    html: () => '',
  },
})

export function isSafeImageSrc(src: unknown): boolean {
  if (typeof src !== 'string') return false
  const trimmed = src.trim()
  if (!trimmed) return false
  const lower = trimmed.toLowerCase()
  if (
    lower.startsWith('javascript:')
    || lower.startsWith('vbscript:')
    || lower.startsWith('data:text/')
    || lower.startsWith('data:image/svg')
    || lower.includes('svg+xml')
  ) {
    return false
  }
  if (SAFE_DATA_IMAGE_RE.test(trimmed)) return true
  if (SAFE_HTTP_URL_RE.test(trimmed)) {
    try {
      const parsed = new URL(trimmed)
      return parsed.protocol === 'https:' || parsed.protocol === 'http:'
    } catch {
      return false
    }
  }
  return false
}

export function normalizeBase64ImageToDataUrl(b64: string): string | null {
  const cleaned = b64.trim().replace(/\s+/g, '')
  if (!cleaned) return null
  if (cleaned.startsWith('data:')) {
    return isSafeImageSrc(cleaned) ? cleaned : null
  }
  let mime = 'image/png'
  if (cleaned.startsWith('/9j/')) mime = 'image/jpeg'
  else if (cleaned.startsWith('UklGR')) mime = 'image/webp'
  else if (cleaned.startsWith('R0lGOD')) mime = 'image/gif'
  else if (cleaned.startsWith('PHN2Zy') || cleaned.startsWith('PD94bW')) {
    // Reject base64-encoded SVG payloads (<svg or <?xml)
    return null
  }
  const candidate = `data:${mime};base64,${cleaned}`
  return isSafeImageSrc(candidate) ? candidate : null
}

export function renderSafeMarkdown(markdown: string): string {
  if (!markdown) return ''
  const parsed = markdownParser.parse(markdown, { async: false }) as string
  const sanitized = DOMPurify.sanitize(parsed, {
    USE_PROFILES: { html: true },
    FORBID_TAGS: [
      'form',
      'input',
      'textarea',
      'select',
      'option',
      'style',
      'iframe',
      'frame',
      'frameset',
      'script',
      'object',
      'embed',
      'svg',
      'math',
      'button',
      'base',
      'link',
      'meta',
    ],
    FORBID_ATTR: [
      'style',
      'srcset',
      'onerror',
      'onload',
      'onclick',
      'onmouseover',
      'target',
      'formaction',
    ],
    ALLOW_DATA_ATTR: false,
  })

  if (typeof document === 'undefined') {
    return sanitized
  }

  const template = document.createElement('template')
  template.innerHTML = sanitized

  for (const img of Array.from(template.content.querySelectorAll('img'))) {
    const src = img.getAttribute('src') || ''
    if (!isSafeImageSrc(src)) {
      img.remove()
      continue
    }
    img.setAttribute('src', src.trim())
    img.setAttribute('loading', 'lazy')
    img.setAttribute('decoding', 'async')
    img.setAttribute('referrerpolicy', 'no-referrer')
    img.className = 'my-2 max-h-96 max-w-full rounded-lg border border-border object-contain'
  }

  for (const link of Array.from(template.content.querySelectorAll<HTMLAnchorElement>('a'))) {
    const href = (link.getAttribute('href') || '').trim()
    if (!SAFE_LINK_HREF_RE.test(href)) {
      link.removeAttribute('href')
      continue
    }
    link.setAttribute('target', '_blank')
    link.setAttribute('rel', 'noopener noreferrer')
  }

  return template.innerHTML
}

export function extractSafeImagesFromText(text: string): string[] {
  if (!text) return []
  const found = new Set<string>()

  // 1. Markdown image syntax ![alt](url)
  const mdImageRe = /!\[[^\]]*\]\(([^)\s]+)\)/g
  let match: RegExpExecArray | null
  while ((match = mdImageRe.exec(text)) !== null) {
    const candidate = match[1]?.trim()
    if (candidate && isSafeImageSrc(candidate)) {
      found.add(candidate)
    }
  }

  // 2. Standalone base64 data URIs
  const dataUriRe = /data:image\/(?:png|jpeg|jpg|webp|gif);base64,[A-Za-z0-9+/=]+/gi
  while ((match = dataUriRe.exec(text)) !== null) {
    const candidate = match[0]?.trim()
    if (candidate && isSafeImageSrc(candidate)) {
      found.add(candidate)
    }
  }

  return [...found]
}

export function extractSafeImagesFromUnknown(payload: unknown): string[] {
  const results = new Set<string>()
  const addCandidate = (value: unknown) => {
    if (typeof value !== 'string') return
    const trimmed = value.trim()
    if (!trimmed) return
    if (isSafeImageSrc(trimmed)) {
      results.add(trimmed)
      return
    }
    if (!trimmed.startsWith('http') && !trimmed.startsWith('data:') && trimmed.length > 64) {
      const normalized = normalizeBase64ImageToDataUrl(trimmed)
      if (normalized) results.add(normalized)
    }
  }

  const visit = (node: unknown, depth: number) => {
    if (depth > 6 || node == null) return
    if (typeof node === 'string') {
      for (const img of extractSafeImagesFromText(node)) {
        results.add(img)
      }
      return
    }
    if (Array.isArray(node)) {
      for (const item of node) visit(item, depth + 1)
      return
    }
    if (typeof node === 'object') {
      const rec = node as Record<string, unknown>
      if (typeof rec.b64_json === 'string') {
        const normalized = normalizeBase64ImageToDataUrl(rec.b64_json)
        if (normalized) results.add(normalized)
      }
      if (typeof rec.url === 'string') {
        addCandidate(rec.url)
      }
      if (rec.image_url && typeof rec.image_url === 'object') {
        addCandidate((rec.image_url as Record<string, unknown>).url)
      } else if (typeof rec.image_url === 'string') {
        addCandidate(rec.image_url)
      }
      if (rec.source && typeof rec.source === 'object') {
        const src = rec.source as Record<string, unknown>
        if (src.type === 'base64' && typeof src.data === 'string' && typeof src.media_type === 'string') {
          const candidate = `data:${src.media_type};base64,${src.data}`
          if (isSafeImageSrc(candidate)) results.add(candidate)
        }
      }
      if (rec.inline_data && typeof rec.inline_data === 'object') {
        const inline = rec.inline_data as Record<string, unknown>
        if (typeof inline.data === 'string' && typeof inline.mime_type === 'string') {
          const candidate = `data:${inline.mime_type};base64,${inline.data}`
          if (isSafeImageSrc(candidate)) results.add(candidate)
        }
      }
      if (Array.isArray(rec.images)) {
        visit(rec.images, depth + 1)
      }
      if (Array.isArray(rec.content)) {
        visit(rec.content, depth + 1)
      }
      if (typeof rec.content === 'string') {
        visit(rec.content, depth + 1)
      }
      if (Array.isArray(rec.choices)) {
        visit(rec.choices, depth + 1)
      }
      if (rec.message && typeof rec.message === 'object') {
        visit(rec.message, depth + 1)
      }
      if (rec.delta && typeof rec.delta === 'object') {
        visit(rec.delta, depth + 1)
      }
      if (Array.isArray(rec.data)) {
        visit(rec.data, depth + 1)
      }
    }
  }

  visit(payload, 0)
  return [...results]
}

export function isLikelyImageModel(modelId: string, billingMode?: string): boolean {
  if (billingMode === BILLING_MODE_IMAGE) return true
  const normalized = modelId.trim().toLowerCase()
  if (!normalized) return false
  return (
    IMAGE_MODEL_EXACT_RE.test(normalized)
    || IMAGE_MODEL_GENERIC_RE.test(normalized)
    || GEMINI_IMAGE_RE.test(normalized)
  )
}

export function resolveEffectiveProtocol(
  choice: PlaygroundProtocolChoice,
  modelId: string,
  keyPlatform?: string,
): ResolvedProtocol {
  if (choice === 'openai' || choice === 'anthropic') {
    return choice
  }
  const normalized = modelId.trim().toLowerCase()
  if (normalized.includes('claude')) {
    return 'anthropic'
  }
  if (
    keyPlatform === 'anthropic'
    && !/^(gpt-|o[1-4]|dall-e|gemini-|grok-|deepseek-|qwen|llama|mistral|imagen|flux)/i.test(normalized)
  ) {
    return 'anthropic'
  }
  return 'openai'
}

export function shellSingleQuote(value: string): string {
  return `'${value.replace(/'/g, "'\\''")}'`
}

export function estimateTokens(text: string): number {
  const trimmed = text.trim()
  if (!trimmed) return 0
  return Math.max(1, Math.ceil(trimmed.length / 4))
}

export function isAllowedVisionMimeType(mime: string): mime is AllowedVisionMimeType {
  return (ALLOWED_VISION_MIME_TYPES as readonly string[]).includes(mime.toLowerCase())
}

export function readImageAttachment(file: File): Promise<ChatAttachment> {
  return new Promise((resolve, reject) => {
    const mime = file.type.toLowerCase()
    if (!isAllowedVisionMimeType(mime)) {
      reject(new Error('UNSUPPORTED_MIME'))
      return
    }
    if (file.size > MAX_VISION_IMAGE_BYTES) {
      reject(new Error('FILE_TOO_LARGE'))
      return
    }
    const reader = new FileReader()
    reader.onerror = () => reject(new Error('READ_FAILED'))
    reader.onload = () => {
      const dataUrl = typeof reader.result === 'string' ? reader.result : ''
      if (!isSafeImageSrc(dataUrl)) {
        reject(new Error('INVALID_IMAGE'))
        return
      }
      const commaIdx = dataUrl.indexOf(',')
      const base64 = commaIdx >= 0 ? dataUrl.slice(commaIdx + 1) : ''
      if (!base64) {
        reject(new Error('INVALID_IMAGE'))
        return
      }
      resolve({
        id: `att-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
        name: file.name || 'image',
        mimeType: mime,
        size: file.size,
        dataUrl,
        base64,
      })
    }
    reader.readAsDataURL(file)
  })
}

export async function downloadImageAsset(src: string, filenameBase = 'playground-image'): Promise<boolean> {
  if (!isSafeImageSrc(src)) return false
  const filename = `${filenameBase}.png`

  if (src.startsWith('data:image/')) {
    const link = document.createElement('a')
    link.href = src
    link.download = filename
    document.body.appendChild(link)
    link.click()
    link.remove()
    return true
  }

  try {
    const response = await fetch(src)
    if (!response.ok) throw new Error('fetch failed')
    const blob = await response.blob()
    const objectUrl = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = objectUrl
    link.download = filename
    document.body.appendChild(link)
    link.click()
    link.remove()
    setTimeout(() => URL.revokeObjectURL(objectUrl), 1000)
    return true
  } catch {
    window.open(src, '_blank', 'noopener,noreferrer')
    return false
  }
}

export interface SnippetOptions {
  mode: PlaygroundMode
  gatewayRoot: string
  apiKey: string
  model: string
  protocol: ResolvedProtocol
  systemPrompt: string
  messages: ChatMessage[]
  draftPrompt: string
  stream: boolean
  temperature: number
  maxTokens: number
  topP: number
  imagePrompt: string
  imageSize: ImageSizeOption
  imageQuality: ImageQualityOption
  imageCount: number
  imageViaChat: boolean
}

function buildCompactChatMessagesForSnippet(messages: ChatMessage[], draftPrompt: string): Array<{ role: 'user' | 'assistant'; content: string }> {
  const history: Array<{ role: 'user' | 'assistant'; content: string }> = []
  for (const msg of messages) {
    const text = msg.content.trim()
    if (!text && msg.attachments.length === 0) continue
    const suffix = msg.attachments.length > 0 ? ` [${msg.attachments.length} image(s) attached]` : ''
    history.push({ role: msg.role, content: `${text}${suffix}`.trim() })
  }
  const draft = draftPrompt.trim()
  if (draft) {
    history.push({ role: 'user', content: draft })
  }
  if (history.length === 0) {
    history.push({ role: 'user', content: 'Say hello in one sentence.' })
  }
  return history
}

function toPythonLiteral(value: unknown, indent = 0): string {
  const pad = ' '.repeat(indent)
  const childPad = ' '.repeat(indent + 4)
  if (value === null || value === undefined) return 'None'
  if (typeof value === 'boolean') return value ? 'True' : 'False'
  if (typeof value === 'number') return Number.isFinite(value) ? String(value) : 'None'
  if (typeof value === 'string') return JSON.stringify(value)
  if (Array.isArray(value)) {
    if (value.length === 0) return '[]'
    const items = value.map(item => `${childPad}${toPythonLiteral(item, indent + 4)}`)
    return `[\n${items.join(',\n')},\n${pad}]`
  }
  if (typeof value === 'object') {
    const entries = Object.entries(value as Record<string, unknown>)
    if (entries.length === 0) return '{}'
    const lines = entries.map(([k, v]) => `${childPad}${JSON.stringify(k)}: ${toPythonLiteral(v, indent + 4)}`)
    return `{\n${lines.join(',\n')},\n${pad}}`
  }
  return 'None'
}

export function buildPlaygroundSnippets(opts: SnippetOptions): PlaygroundCodeSnippets {
  const apiKey = opts.apiKey || 'YOUR_API_KEY'
  const model = opts.model || 'MODEL_ID'
  const root = opts.gatewayRoot
  const maxTokens = Math.max(16, Math.round(opts.maxTokens || 1024))

  const claudeLines = [
    `export ANTHROPIC_BASE_URL=${shellSingleQuote(root)}`,
    `export ANTHROPIC_AUTH_TOKEN=${shellSingleQuote(apiKey)}`,
  ]
  if (opts.model) {
    claudeLines.push(`export ANTHROPIC_MODEL=${shellSingleQuote(opts.model)}`)
  }
  claudeLines.push('export CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1')
  const claudeEnv = claudeLines.join('\n')

  if (opts.mode === 'image') {
    const prompt = opts.imagePrompt.trim() || 'A sleek isometric workspace illustration in warm studio lighting'
    if (opts.imageViaChat) {
      const payload = {
        model,
        stream: false,
        messages: [{ role: 'user', content: prompt }],
      }
      const curl = `curl ${shellSingleQuote(`${root}/v1/chat/completions`)} \\\n  -H ${shellSingleQuote(`Authorization: Bearer ${apiKey}`)} \\\n  -H 'Content-Type: application/json' \\\n  -d ${shellSingleQuote(JSON.stringify(payload))}`

      const python = `from openai import OpenAI

client = OpenAI(
    base_url=${JSON.stringify(`${root}/v1`)},
    api_key=${JSON.stringify(apiKey)},
)

response = client.chat.completions.create(
    model=${JSON.stringify(model)},
    messages=[{"role": "user", "content": ${JSON.stringify(prompt)}}],
)
print(response.choices[0].message.content)`

      const node = `import OpenAI from 'openai';

const client = new OpenAI({
  baseURL: ${JSON.stringify(`${root}/v1`)},
  apiKey: ${JSON.stringify(apiKey)},
});

const response = await client.chat.completions.create({
  model: ${JSON.stringify(model)},
  messages: [{ role: 'user', content: ${JSON.stringify(prompt)} }],
});

console.log(response.choices[0]?.message?.content);`

      return { curl, python, node, claudeEnv }
    }

    const imgPayload: Record<string, unknown> = {
      model,
      prompt,
      n: Math.min(4, Math.max(1, Math.round(opts.imageCount || 1))),
    }
    if (opts.imageSize !== 'auto') imgPayload.size = opts.imageSize
    if (opts.imageQuality !== 'auto') imgPayload.quality = opts.imageQuality

    const curl = `curl ${shellSingleQuote(`${root}/v1/images/generations`)} \\\n  -H ${shellSingleQuote(`Authorization: Bearer ${apiKey}`)} \\\n  -H 'Content-Type: application/json' \\\n  -d ${shellSingleQuote(JSON.stringify(imgPayload))}`

    const pyExtra: string[] = []
    if (opts.imageSize !== 'auto') pyExtra.push(`    size=${JSON.stringify(opts.imageSize)},`)
    if (opts.imageQuality !== 'auto') pyExtra.push(`    quality=${JSON.stringify(opts.imageQuality)},`)

    const python = `from openai import OpenAI

client = OpenAI(
    base_url=${JSON.stringify(`${root}/v1`)},
    api_key=${JSON.stringify(apiKey)},
)

result = client.images.generate(
    model=${JSON.stringify(model)},
    prompt=${JSON.stringify(prompt)},
    n=${imgPayload.n},
${pyExtra.length ? `${pyExtra.join('\n')}\n` : ''})
print(result.data[0])`

    const nodeExtra: string[] = []
    if (opts.imageSize !== 'auto') nodeExtra.push(`  size: ${JSON.stringify(opts.imageSize)},`)
    if (opts.imageQuality !== 'auto') nodeExtra.push(`  quality: ${JSON.stringify(opts.imageQuality)},`)

    const node = `import OpenAI from 'openai';

const client = new OpenAI({
  baseURL: ${JSON.stringify(`${root}/v1`)},
  apiKey: ${JSON.stringify(apiKey)},
});

const result = await client.images.generate({
  model: ${JSON.stringify(model)},
  prompt: ${JSON.stringify(prompt)},
  n: ${imgPayload.n},
${nodeExtra.length ? `${nodeExtra.join('\n')}\n` : ''}});

console.log(result.data?.[0]);`

    return { curl, python, node, claudeEnv }
  }

  // Chat mode
  const chatMessages = buildCompactChatMessagesForSnippet(opts.messages, opts.draftPrompt)
  if (opts.protocol === 'anthropic') {
    const payload: Record<string, unknown> = {
      model,
      max_tokens: maxTokens,
      stream: opts.stream,
      temperature: opts.temperature,
      top_p: opts.topP,
      messages: chatMessages,
    }
    if (opts.systemPrompt.trim()) payload.system = opts.systemPrompt.trim()

    const curlFlag = opts.stream ? 'curl -N' : 'curl'
    const curl = `${curlFlag} ${shellSingleQuote(`${root}/v1/messages`)} \\\n  -H ${shellSingleQuote(`x-api-key: ${apiKey}`)} \\\n  -H 'anthropic-version: 2023-06-01' \\\n  -H 'Content-Type: application/json' \\\n  -d ${shellSingleQuote(JSON.stringify(payload))}`

    const python = `import requests

response = requests.post(
    ${JSON.stringify(`${root}/v1/messages`)},
    headers={
        "x-api-key": ${JSON.stringify(apiKey)},
        "anthropic-version": "2023-06-01",
        "Content-Type": "application/json",
    },
    json=${toPythonLiteral(payload, 4)},
    stream=${opts.stream ? 'True' : 'False'},
)
response.raise_for_status()
print(response.text)`

    const node = `const response = await fetch(${JSON.stringify(`${root}/v1/messages`)}, {
  method: 'POST',
  headers: {
    'x-api-key': ${JSON.stringify(apiKey)},
    'anthropic-version': '2023-06-01',
    'Content-Type': 'application/json',
  },
  body: JSON.stringify(${JSON.stringify(payload, null, 2)}),
});

console.log(await response.text());`

    return { curl, python, node, claudeEnv }
  }

  // OpenAI chat completions
  const openAIMessages: Array<{ role: string; content: string }> = []
  if (opts.systemPrompt.trim()) {
    openAIMessages.push({ role: 'system', content: opts.systemPrompt.trim() })
  }
  openAIMessages.push(...chatMessages)

  const payload: Record<string, unknown> = {
    model,
    messages: openAIMessages,
    stream: opts.stream,
    temperature: opts.temperature,
    max_tokens: maxTokens,
    top_p: opts.topP,
  }
  if (opts.stream) {
    payload.stream_options = { include_usage: true }
  }

  const curlFlag = opts.stream ? 'curl -N' : 'curl'
  const curl = `${curlFlag} ${shellSingleQuote(`${root}/v1/chat/completions`)} \\\n  -H ${shellSingleQuote(`Authorization: Bearer ${apiKey}`)} \\\n  -H 'Content-Type: application/json' \\\n  -d ${shellSingleQuote(JSON.stringify(payload))}`

  const python = `from openai import OpenAI

client = OpenAI(
    base_url=${JSON.stringify(`${root}/v1`)},
    api_key=${JSON.stringify(apiKey)},
)

response = client.chat.completions.create(
    model=${JSON.stringify(model)},
    messages=${JSON.stringify(openAIMessages, null, 4)},
    temperature=${opts.temperature},
    max_tokens=${maxTokens},
    top_p=${opts.topP},
    stream=${opts.stream ? 'True' : 'False'},
)
${opts.stream ? 'for chunk in response:\n    print(chunk.choices[0].delta.content or "", end="", flush=True)' : 'print(response.choices[0].message.content)'}`

  const node = `import OpenAI from 'openai';

const client = new OpenAI({
  baseURL: ${JSON.stringify(`${root}/v1`)},
  apiKey: ${JSON.stringify(apiKey)},
});

const response = await client.chat.completions.create({
  model: ${JSON.stringify(model)},
  messages: ${JSON.stringify(openAIMessages, null, 2)},
  temperature: ${opts.temperature},
  max_tokens: ${maxTokens},
  top_p: ${opts.topP},
  stream: ${opts.stream},
});
${opts.stream ? '\nfor await (const chunk of response) {\n  process.stdout.write(chunk.choices[0]?.delta?.content ?? \'\');\n}' : '\nconsole.log(response.choices[0]?.message?.content);'}`

  return { curl, python, node, claudeEnv }
}
