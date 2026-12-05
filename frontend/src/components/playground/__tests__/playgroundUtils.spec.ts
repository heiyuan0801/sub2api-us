import { describe, expect, it } from 'vitest'
import {
  buildPlaygroundSnippets,
  extractSafeImagesFromText,
  extractSafeImagesFromUnknown,
  isLikelyImageModel,
  isSafeImageSrc,
  normalizeBase64ImageToDataUrl,
  renderSafeMarkdown,
  resolveEffectiveProtocol,
  shellSingleQuote,
} from '../playgroundUtils'
import { getWave2Copy } from '@/features/overseas/playgroundCopy'

const TINY_PNG_B64 = 'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII='

describe('playgroundUtils security & helpers', () => {
  it('strictly validates safe image src values and blocks XSS/SVG payloads', () => {
    expect(isSafeImageSrc(`data:image/png;base64,${TINY_PNG_B64}`)).toBe(true)
    expect(isSafeImageSrc('data:image/jpeg;base64,/9j/4AAQSkZJRg==')).toBe(true)
    expect(isSafeImageSrc('data:image/webp;base64,UklGRh4AAABXRUJQ')).toBe(true)
    expect(isSafeImageSrc('https://cdn.example.com/out.png')).toBe(true)
    expect(isSafeImageSrc('http://127.0.0.1:8080/img.png')).toBe(true)

    expect(isSafeImageSrc('data:image/svg+xml;base64,PHN2ZyBvbmxvYWQ9YWxlcnQoMSk+PC9zdmc+')).toBe(false)
    expect(isSafeImageSrc('data:image/svg+xml,<svg onload=alert(1)>')).toBe(false)
    expect(isSafeImageSrc('javascript:alert(1)')).toBe(false)
    expect(isSafeImageSrc('data:text/html,<script>alert(1)</script>')).toBe(false)
    expect(isSafeImageSrc('vbscript:msgbox(1)')).toBe(false)
    expect(isSafeImageSrc('')).toBe(false)
  })

  it('normalizes raw base64 images and rejects base64-encoded SVG payloads', () => {
    expect(normalizeBase64ImageToDataUrl(TINY_PNG_B64)).toBe(`data:image/png;base64,${TINY_PNG_B64}`)
    expect(normalizeBase64ImageToDataUrl('/9j/4AAQSkZJRg==')).toBe('data:image/jpeg;base64,/9j/4AAQSkZJRg==')
    expect(normalizeBase64ImageToDataUrl('UklGRh4AAABXRUJQ')).toBe('data:image/webp;base64,UklGRh4AAABXRUJQ')
    expect(normalizeBase64ImageToDataUrl('PHN2ZyBvbmxvYWQ9YWxlcnQoMSk+PC9zdmc+')).toBeNull()
    expect(normalizeBase64ImageToDataUrl('PD94bWwgdmVyc2lvbj0iMS4wIj8+PHN2Zz48L3N2Zz4=')).toBeNull()
  })

  it('sanitizes markdown HTML via DOMPurify and strips unsafe images and javascript links', () => {
    const html = renderSafeMarkdown([
      '# Hello **World**',
      '<script>alert("xss")</script>',
      '<img src="x" onerror="alert(1)" />',
      '![badsvg](data:image/svg+xml;base64,PHN2Zz4=)',
      '![badjs](javascript:alert(1))',
      '![good](https://cdn.example.com/pic.png)',
      '[click](javascript:alert(1)) [safe](https://example.com)',
    ].join('\n\n'))

    expect(html).toContain('<h1>Hello <strong>World</strong></h1>')
    expect(html).not.toContain('<script')
    expect(html).not.toContain('onerror')
    expect(html).not.toContain('svg+xml')
    expect(html).not.toContain('javascript:')
    expect(html).toContain('https://cdn.example.com/pic.png')
    expect(html).toContain('referrerpolicy="no-referrer"')
    expect(html).toContain('rel="noopener noreferrer"')
  })

  it('extracts safe images from markdown text and multimodal payloads while ignoring unsafe URIs', () => {
    const textImages = extractSafeImagesFromText(
      `Here: ![ok](https://cdn.example.com/a.png) ![bad](data:image/svg+xml;base64,PHN2Zz4=) data:image/png;base64,${TINY_PNG_B64}`,
    )
    expect(textImages).toEqual([
      'https://cdn.example.com/a.png',
      `data:image/png;base64,${TINY_PNG_B64}`,
    ])

    const payloadImages = extractSafeImagesFromUnknown({
      choices: [{
        message: {
          images: [
            { image_url: { url: 'https://cdn.example.com/b.png' } },
            { image_url: { url: 'javascript:alert(1)' } },
          ],
        },
      }],
    })
    expect(payloadImages).toEqual(['https://cdn.example.com/b.png'])
  })

  it('classifies image models and resolves protocol accurately', () => {
    expect(isLikelyImageModel('gpt-image-1')).toBe(true)
    expect(isLikelyImageModel('dall-e-3')).toBe(true)
    expect(isLikelyImageModel('imagen-3.0-generate-002')).toBe(true)
    expect(isLikelyImageModel('flux-1.1-pro')).toBe(true)
    expect(isLikelyImageModel('seedream-3.0')).toBe(true)
    expect(isLikelyImageModel('gemini-2.5-flash-image')).toBe(true)
    expect(isLikelyImageModel('custom-model', 'image')).toBe(true)

    expect(isLikelyImageModel('gpt-4o', 'token')).toBe(false)
    expect(isLikelyImageModel('claude-sonnet-4-6', 'token')).toBe(false)

    expect(resolveEffectiveProtocol('auto', 'claude-sonnet-4-6', 'openai')).toBe('anthropic')
    expect(resolveEffectiveProtocol('auto', 'gpt-4o', 'openai')).toBe('openai')
    expect(resolveEffectiveProtocol('openai', 'claude-sonnet-4-6', 'anthropic')).toBe('openai')
    expect(resolveEffectiveProtocol('anthropic', 'gpt-4o', 'openai')).toBe('anthropic')
  })

  it('builds POSIX shell-safe code snippets for chat and image generation modes', () => {
    expect(shellSingleQuote("a'b$(id)")).toBe("'a'\\''b$(id)'")

    const chatSnippets = buildPlaygroundSnippets({
      mode: 'chat',
      gatewayRoot: 'https://gateway.example.invalid',
      apiKey: "sk-key'test",
      model: 'claude-"$(whoami)"\'`id`',
      protocol: 'openai',
      systemPrompt: 'Be concise.',
      messages: [],
      draftPrompt: "What's $(id) & don't break",
      stream: true,
      temperature: 0.7,
      maxTokens: 1024,
      topP: 1,
      imagePrompt: '',
      imageSize: '1024x1024',
      imageQuality: 'auto',
      imageCount: 1,
      imageViaChat: false,
    })

    expect(chatSnippets.curl).toContain("What'\\''s $(id) & don'\\''t break")
    expect(chatSnippets.curl).toContain("'Authorization: Bearer sk-key'\\''test'")
    expect(chatSnippets.claudeEnv).toContain("export ANTHROPIC_MODEL='claude-\"$(whoami)\"'\\''`id`'")
    expect(chatSnippets.python).toContain('from openai import OpenAI')
    expect(chatSnippets.node).toContain("import OpenAI from 'openai'")

    const imageSnippets = buildPlaygroundSnippets({
      mode: 'image',
      gatewayRoot: 'https://gateway.example.invalid',
      apiKey: 'sk-img-key',
      model: 'gpt-image-1',
      protocol: 'openai',
      systemPrompt: '',
      messages: [],
      draftPrompt: '',
      stream: true,
      temperature: 0.7,
      maxTokens: 1024,
      topP: 1,
      imagePrompt: "A cat's hat",
      imageSize: '1024x1536',
      imageQuality: 'hd',
      imageCount: 2,
      imageViaChat: false,
    })

    expect(imageSnippets.curl).toContain('/v1/images/generations')
    expect(imageSnippets.curl).toContain("A cat'\\''s hat")
    expect(imageSnippets.python).toContain('client.images.generate')
    expect(imageSnippets.node).toContain('client.images.generate')

    const anthropicStreamSnippets = buildPlaygroundSnippets({
      mode: 'chat',
      gatewayRoot: 'https://gateway.example.invalid',
      apiKey: 'sk-ant-key',
      model: 'claude-sonnet-4-6',
      protocol: 'anthropic',
      systemPrompt: 'Be helpful.',
      messages: [],
      draftPrompt: 'Hello',
      stream: true,
      temperature: 0.7,
      maxTokens: 1024,
      topP: 1,
      imagePrompt: '',
      imageSize: '1024x1024',
      imageQuality: 'auto',
      imageCount: 1,
      imageViaChat: false,
    })
    expect(anthropicStreamSnippets.python).toContain('"stream": True')
    expect(anthropicStreamSnippets.python).not.toContain('"stream": true')

    const anthropicNoStreamSnippets = buildPlaygroundSnippets({
      mode: 'chat',
      gatewayRoot: 'https://gateway.example.invalid',
      apiKey: 'sk-ant-key',
      model: 'claude-sonnet-4-6',
      protocol: 'anthropic',
      systemPrompt: '',
      messages: [],
      draftPrompt: 'Hello',
      stream: false,
      temperature: 0.7,
      maxTokens: 1024,
      topP: 1,
      imagePrompt: '',
      imageSize: '1024x1024',
      imageQuality: 'auto',
      imageCount: 1,
      imageViaChat: false,
    })
    expect(anthropicNoStreamSnippets.python).toContain('"stream": False')
    expect(anthropicNoStreamSnippets.python).not.toContain('"stream": false')
  })

  it('provides complete studio copy across all 9 supported locales', () => {
    const locales = ['en', 'zh', 'zh-TW', 'ja', 'ko', 'es', 'fr', 'de', 'pt-BR']
    for (const locale of locales) {
      const studio = getWave2Copy(locale).playground.studio
      expect(studio.modeChat.length).toBeGreaterThan(0)
      expect(studio.modeImage.length).toBeGreaterThan(0)
      expect(studio.viewCode.length).toBeGreaterThan(0)
      expect(studio.starterPrompts.length).toBe(3)
    }
  })
})
