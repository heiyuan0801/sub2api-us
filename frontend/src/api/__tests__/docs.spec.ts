import { beforeEach, describe, expect, it, vi } from 'vitest'

const { get, post, put } = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
  put: vi.fn(),
}))

vi.mock('../client', () => ({
  apiClient: { get, post, put, delete: vi.fn() },
}))

import { docsAPI } from '../docs'

describe('docsAPI', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('passes lang parameter to public navigation, article, and search endpoints', async () => {
    get.mockResolvedValue({ data: { categories: [], articles: [] } })
    await docsAPI.getNavigation('ja')
    expect(get).toHaveBeenLastCalledWith('/docs/navigation', { params: { lang: 'ja' }, signal: undefined })

    get.mockResolvedValue({ data: { id: 1, slug: 'quickstart' } })
    await docsAPI.getArticle('quickstart', 'ja')
    expect(get).toHaveBeenLastCalledWith('/docs/articles/quickstart', { params: { lang: 'ja' }, signal: undefined })

    get.mockResolvedValue({ data: [] })
    await docsAPI.search('sdk', undefined, 'ja')
    expect(get).toHaveBeenLastCalledWith('/docs/search', { params: { q: 'sdk', lang: 'ja' }, signal: undefined })
  })

  it('calls admin navigation, category translation, and article translation endpoints matching contract', async () => {
    get.mockResolvedValueOnce({ data: { categories: [], articles: [] } })
    await docsAPI.adminNavigation()
    expect(get).toHaveBeenLastCalledWith('/admin/docs/navigation')

    put.mockResolvedValueOnce({ data: { id: 3, name: 'Guides', name_i18n: { ja: 'ガイド' } } })
    await docsAPI.saveCategory('Guides', 3, { ja: 'ガイド' })
    expect(put).toHaveBeenLastCalledWith('/admin/docs/categories/3', {
      name: 'Guides',
      name_i18n: { ja: 'ガイド' },
    })

    post.mockResolvedValueOnce({ data: { name_i18n: { ja: 'ガイド' } } })
    const single = await docsAPI.translateCategories({ name: 'Guides' })
    expect(single).toEqual({ name_i18n: { ja: 'ガイド' } })
    expect(post).toHaveBeenLastCalledWith(
      '/admin/docs/categories/translate',
      { name: 'Guides' },
      expect.objectContaining({ timeout: 55000 }),
    )

    const controller = new AbortController()
    post.mockResolvedValueOnce({
      data: { total: 1, translated: 1, skipped: 0, failed: 0, categories: [{ id: 3, name: 'Guides', name_i18n: { ja: 'ガイド' } }] },
    })
    const perCategory = await docsAPI.translateCategories({ category_id: 3, overwrite: false }, controller.signal)
    expect(perCategory.translated).toBe(1)
    expect(post).toHaveBeenLastCalledWith(
      '/admin/docs/categories/translate',
      { category_id: 3, overwrite: false },
      { signal: controller.signal, timeout: 55000 },
    )

    get.mockResolvedValueOnce({
      data: {
        translations: [
          { locale: 'ja', state: 'ready', title: 'クイックスタート', published: true, current_is_live: true, last_error: '' },
        ],
      },
    })
    const list = await docsAPI.getTranslations(7)
    expect(get).toHaveBeenLastCalledWith('/admin/docs/articles/7/translations', { signal: undefined })
    expect(list).toHaveLength(1)

    post.mockResolvedValueOnce({
      data: {
        translations: [
          { locale: 'ja', state: 'queued', title: '', published: false, current_is_live: false, last_error: '' },
        ],
      },
    })
    const queued = await docsAPI.queueTranslations(7, 2, ['ja'])
    expect(post).toHaveBeenLastCalledWith('/admin/docs/articles/7/translations', { revision: 2, locales: ['ja'] })
    expect(queued[0].state).toBe('queued')
  })
})
