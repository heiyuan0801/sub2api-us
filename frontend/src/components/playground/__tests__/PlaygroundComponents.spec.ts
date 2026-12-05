import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import PlaygroundMessageBubble from '../PlaygroundMessageBubble.vue'
import PlaygroundImageStudio from '../PlaygroundImageStudio.vue'
import PlaygroundCodeModal from '../PlaygroundCodeModal.vue'
import { getWave2Copy } from '@/features/overseas/playgroundCopy'
import type { ChatMessage, GeneratedImageItem } from '../playgroundTypes'

const { copyToClipboardMock } = vi.hoisted(() => ({
  copyToClipboardMock: vi.fn().mockResolvedValue(true),
}))

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({
    copyToClipboard: copyToClipboardMock,
  }),
}))

const studioCopy = getWave2Copy('en').playground.studio
const TINY_PNG = 'data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII='

describe('Playground modular components', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('PlaygroundMessageBubble renders sanitized markdown, collapsible reasoning, and blocks unsafe inline images', async () => {
    const msg: ChatMessage = {
      id: 'm1',
      role: 'assistant',
      content: 'Hello **safe** <script>alert(1)</script> ![xss](javascript:alert(1))',
      reasoning: 'Step 1: analyze input.',
      attachments: [],
      inlineImages: [
        TINY_PNG,
        'data:image/svg+xml;base64,PHN2Zz4=',
        'javascript:alert(1)',
      ],
      model: 'gpt-4o',
      status: 'completed',
      createdAt: Date.now(),
    }

    const wrapper = mount(PlaygroundMessageBubble, {
      props: {
        message: msg,
        copy: studioCopy,
        streamingLabel: 'Streaming',
        canRegenerate: true,
      },
    })

    const markdownHtml = wrapper.get('[data-testid="playground-assistant-markdown"]').html()
    expect(markdownHtml).toContain('<strong>safe</strong>')
    expect(markdownHtml).not.toContain('<script')
    expect(markdownHtml).not.toContain('javascript:')

    // Only the safe PNG should render in inline images
    const inlineImgs = wrapper.findAll('[data-testid="playground-inline-images"] img')
    expect(inlineImgs.length).toBe(1)
    expect(inlineImgs[0].attributes('src')).toBe(TINY_PNG)

    // Reasoning block starts collapsed and expands on click
    expect(wrapper.find('[data-testid="playground-thinking-content"]').exists()).toBe(false)
    await wrapper.get('[data-testid="playground-thinking-toggle"]').trigger('click')
    expect(wrapper.get('[data-testid="playground-thinking-content"]').text()).toContain('Step 1: analyze input.')

    // Actions emit regenerate & delete, copy works
    await wrapper.get('[data-testid="message-copy-btn"]').trigger('click')
    expect(copyToClipboardMock).toHaveBeenCalledWith(msg.content)

    await wrapper.get('[data-testid="message-regenerate-btn"]').trigger('click')
    expect(wrapper.emitted('regenerate')).toEqual([['m1']])

    await wrapper.get('[data-testid="message-delete-btn"]').trigger('click')
    expect(wrapper.emitted('delete')).toEqual([['m1']])
    wrapper.unmount()
  })

  it('PlaygroundMessageBubble opens user vision attachments in lightbox via preview-image instead of data URL links', async () => {
    const userMsg: ChatMessage = {
      id: 'u1',
      role: 'user',
      content: 'Describe this image',
      reasoning: '',
      attachments: [
        {
          id: 'att-1',
          name: 'sample.png',
          mimeType: 'image/png',
          size: 120,
          dataUrl: TINY_PNG,
          base64: TINY_PNG.split(',')[1],
        },
      ],
      inlineImages: [],
      createdAt: Date.now(),
    }

    const wrapper = mount(PlaygroundMessageBubble, {
      props: {
        message: userMsg,
        copy: studioCopy,
        streamingLabel: 'Streaming',
      },
    })

    expect(wrapper.find('a[href^="data:"]').exists()).toBe(false)
    await wrapper.get('[data-testid="message-attachment-preview"]').trigger('click')
    expect(wrapper.emitted('preview-image')).toEqual([[TINY_PNG]])
    wrapper.unmount()
  })

  it('PlaygroundImageStudio filters unsafe image src and supports lightbox preview', async () => {
    const items: GeneratedImageItem[] = [
      {
        id: 'img-ok',
        src: TINY_PNG,
        prompt: 'Isometric studio',
        revisedPrompt: 'A bright isometric studio',
        model: 'gpt-image-1',
        size: '1024x1024',
        quality: 'hd',
        elapsedMs: 1500,
        createdAt: Date.now(),
      },
      {
        id: 'img-bad-svg',
        src: 'data:image/svg+xml;base64,PHN2Zz4=',
        prompt: 'Bad SVG',
        model: 'gpt-image-1',
        size: '1024x1024',
        quality: 'auto',
        elapsedMs: 200,
        createdAt: Date.now(),
      },
      {
        id: 'img-bad-js',
        src: 'javascript:alert(1)',
        prompt: 'Bad JS',
        model: 'gpt-image-1',
        size: '1024x1024',
        quality: 'auto',
        elapsedMs: 200,
        createdAt: Date.now(),
      },
    ]

    const wrapper = mount(PlaygroundImageStudio, {
      props: {
        prompt: 'Isometric studio',
        images: items,
        generating: false,
        disabled: false,
        viaChat: false,
        errorMessage: '',
        stopLabel: 'Stop',
        copy: studioCopy,
      },
    })

    const cards = wrapper.findAll('[data-testid="playground-image-card"]')
    expect(cards.length).toBe(1)
    expect(cards[0].text()).toContain('Isometric studio')
    expect(cards[0].text()).toContain('1.5s')

    // Open lightbox
    await wrapper.get('[data-testid="playground-image-preview-btn"]').trigger('click')
    expect(wrapper.find('[data-testid="playground-image-lightbox"]').exists()).toBe(true)

    // Close lightbox
    await wrapper.get('[data-testid="playground-lightbox-close"]').trigger('click')
    expect(wrapper.find('[data-testid="playground-image-lightbox"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('PlaygroundCodeModal switches tabs and copies active snippet', async () => {
    const wrapper = mount(PlaygroundCodeModal, {
      props: {
        open: true,
        snippets: {
          curl: "curl 'https://gw/v1/chat/completions'",
          python: 'from openai import OpenAI',
          node: "import OpenAI from 'openai'",
          claudeEnv: "export ANTHROPIC_BASE_URL='https://gw'",
        },
        copy: studioCopy,
      },
    })

    expect(wrapper.get('[data-testid="code-modal-snippet"]').text()).toContain('curl')

    await wrapper.get('[data-testid="code-tab-python"]').trigger('click')
    expect(wrapper.get('[data-testid="code-modal-snippet"]').text()).toContain('OpenAI')

    await wrapper.get('[data-testid="code-tab-claude"]').trigger('click')
    await wrapper.get('[data-testid="code-modal-copy"]').trigger('click')
    expect(copyToClipboardMock).toHaveBeenCalledWith("export ANTHROPIC_BASE_URL='https://gw'")

    await wrapper.get('[data-testid="playground-code-modal-close"]').trigger('click')
    expect(wrapper.emitted('close')).toBeTruthy()
    wrapper.unmount()
  })
})
