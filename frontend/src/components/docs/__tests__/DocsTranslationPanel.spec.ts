import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import DocsTranslationPanel from '../DocsTranslationPanel.vue'
import type { DocTranslation } from '@/api/docs'

const { getTranslations } = vi.hoisted(() => ({
  getTranslations: vi.fn<(id: number, signal?: AbortSignal) => Promise<DocTranslation[]>>(),
}))

vi.mock('@/api/docs', () => ({
  docsAPI: { getTranslations },
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key }),
}))

function mountPanel(overrides: Record<string, unknown> = {}) {
  return mount(DocsTranslationPanel, {
    props: {
      articleId: 42,
      publishedSlug: 'quickstart',
      revision: 3,
      sourceLocale: 'en',
      refreshKey: 0,
      queueing: false,
      disabled: false,
      ...overrides,
    },
    global: {
      stubs: {
        RouterLink: {
          props: ['to'],
          template: '<a :href="typeof to === \'string\' ? to : to.path"><slot /></a>',
        },
      },
    },
  })
}

describe('DocsTranslationPanel', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('loads translation statuses, renders published locale links, and emits queue with selected targets', async () => {
    getTranslations.mockResolvedValueOnce([
      { locale: 'ja', state: 'ready', title: 'クイックスタート', published: true, current_is_live: true, last_error: '' },
      { locale: 'fr', state: 'failed', title: '', published: false, current_is_live: false, last_error: 'timeout' },
    ])

    const wrapper = mountPanel()
    await flushPromises()

    expect(getTranslations).toHaveBeenCalledWith(42, expect.any(AbortSignal))
    expect(wrapper.get('[data-testid="docs-translation-status-ja"]').text()).toBe('docs.translation.live')
    expect(wrapper.get('[data-testid="docs-translation-open-ja"]').attributes('href')).toBe('/docs/quickstart?lang=ja')
    expect(wrapper.get('[data-testid="docs-translation-status-fr"]').text()).toBe('docs.translation.failed')
    expect(wrapper.get('[data-testid="docs-translation-fr"]').text()).toContain('timeout')

    await wrapper.get('[data-testid="docs-queue-translations"]').trigger('click')
    expect(wrapper.emitted('queue')?.[0]?.[0]).toEqual(['zh', 'zh-TW', 'ja', 'ko', 'es', 'fr', 'de', 'pt-BR'])

    await wrapper.get('[data-testid="docs-translation-open-settings"]').trigger('click')
    expect(wrapper.emitted('open-settings')).toHaveLength(1)
    wrapper.unmount()
  })

  it('polls every 4 seconds while any translation job is queued or running', async () => {
    getTranslations
      .mockResolvedValueOnce([
        { locale: 'ja', state: 'running', title: '', published: false, current_is_live: false, last_error: '' },
      ])
      .mockResolvedValueOnce([
        { locale: 'ja', state: 'ready', title: 'クイックスタート', published: true, current_is_live: true, last_error: '' },
      ])

    const wrapper = mountPanel()
    await flushPromises()
    expect(getTranslations).toHaveBeenCalledTimes(1)
    expect(wrapper.get('[data-testid="docs-translation-status-ja"]').text()).toBe('docs.translation.running')

    await vi.advanceTimersByTimeAsync(4000)
    await flushPromises()
    expect(getTranslations).toHaveBeenCalledTimes(2)
    expect(wrapper.get('[data-testid="docs-translation-status-ja"]').text()).toBe('docs.translation.live')

    // Stops polling once no job is queued/running
    await vi.advanceTimersByTimeAsync(8000)
    await flushPromises()
    expect(getTranslations).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })
})
