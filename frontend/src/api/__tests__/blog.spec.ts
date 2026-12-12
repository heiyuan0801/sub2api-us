import { beforeEach, describe, expect, it, vi } from 'vitest'

const { getMock, postMock, putMock, deleteMock } = vi.hoisted(() => ({
  getMock: vi.fn(),
  postMock: vi.fn(),
  putMock: vi.fn(),
  deleteMock: vi.fn(),
}))

vi.mock('../client', () => ({
  apiClient: {
    get: getMock,
    post: postMock,
    put: putMock,
    delete: deleteMock,
  },
}))

import {
  blogAPI,
  isBlogConflictError,
  isBlogInvalidError,
  isBlogNotFoundError,
  isValidBlogSlug,
} from '../blog'

describe('blogAPI', () => {
  it('uploads raw bytes and loads draft images with the authenticated article-scoped client', async () => {
    const image = new File(['sample'], 'cover.png', { type: 'image/png' })
    const id = 'a297f58c-c6cb-4484-be02-58df78500df3'
    const path = '/api/v1/blog/images/' + id
    postMock.mockResolvedValueOnce({ data: { path } })
    expect(await blogAPI.uploadImage(3, image)).toBe(path)
    expect(postMock).toHaveBeenCalledWith('/admin/blog/posts/3/images', image, {
      headers: { 'Content-Type': 'application/octet-stream' },
    })
    getMock.mockResolvedValueOnce({ data: image })
    expect(await blogAPI.adminImage(3, id)).toBe(image)
    expect(getMock).toHaveBeenCalledWith('/admin/blog/posts/3/images/' + id, {
      responseType: 'blob', signal: undefined,
    })
  })
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('requests paginated public posts with page and page_size and normalizes null items', async () => {
    getMock.mockResolvedValueOnce({
      data: { items: null, total: 0, page: 2, page_size: 12 },
    })
    const controller = new AbortController()
    const result = await blogAPI.publicPosts(2, 12, controller.signal)

    expect(getMock).toHaveBeenCalledWith('/blog/posts', {
      params: { page: 2, page_size: 12 },
      signal: controller.signal,
    })
    expect(result).toEqual({ items: [], total: 0, page: 2, page_size: 12 })
  })

  it('requests a public article by encoded slug', async () => {
    const post = {
      id: 7,
      slug: 'release-notes',
      title: 'Release Notes',
      description: 'Summary',
      published_at: '2026-12-01T00:00:00Z',
      markdown: '# Hello',
    }
    getMock.mockResolvedValueOnce({ data: post })

    const result = await blogAPI.publication('release-notes')

    expect(getMock).toHaveBeenCalledWith('/blog/posts/release-notes', { signal: undefined })
    expect(result).toEqual(post)
  })

  it('requests paginated admin posts and single admin post detail', async () => {
    getMock.mockResolvedValueOnce({
      data: {
        items: [
          {
            id: 1,
            slug: 'hello-world',
            title: 'Hello',
            description: '',
            revision: 3,
            status: 'published',
            published_revision: 2,
            updated_at: '2026-12-01T10:00:00Z',
          },
        ],
        total: 1,
        page: 1,
        page_size: 20,
      },
    })

    const list = await blogAPI.adminPosts(1, 20)
    expect(getMock).toHaveBeenCalledWith('/admin/blog/posts', {
      params: { page: 1, page_size: 20 },
      signal: undefined,
    })
    expect(list.items).toHaveLength(1)

    const detail = {
      id: 1,
      slug: 'hello-world',
      title: 'Hello',
      description: 'Desc',
      markdown: '# Body',
      revision: 3,
      status: 'published',
      published_revision: 2,
      updated_at: '2026-12-01T10:00:00Z',
    }
    getMock.mockResolvedValueOnce({ data: detail })
    expect(await blogAPI.adminPost(1)).toEqual(detail)
    expect(getMock).toHaveBeenLastCalledWith('/admin/blog/posts/1', { signal: undefined })
  })

  it('creates via POST and updates via PUT with savePost', async () => {
    const createPayload = {
      slug: 'first-post',
      title: 'First Post',
      description: 'Intro',
      markdown: 'Body',
      revision: 0,
    }
    postMock.mockResolvedValueOnce({ data: { id: 10, ...createPayload, revision: 1, status: 'draft', published_revision: 0, updated_at: '' } })
    await blogAPI.savePost(createPayload)
    expect(postMock).toHaveBeenCalledWith('/admin/blog/posts', createPayload)

    const updatePayload = { ...createPayload, revision: 1, title: 'Updated' }
    putMock.mockResolvedValueOnce({ data: { id: 10, ...updatePayload, revision: 2, status: 'draft', published_revision: 0, updated_at: '' } })
    await blogAPI.savePost(updatePayload, 10)
    expect(putMock).toHaveBeenCalledWith('/admin/blog/posts/10', updatePayload)
  })

  it('publishes, withdraws, and deletes posts with revision', async () => {
    putMock.mockResolvedValueOnce({
      data: { id: 10, revision: 3, status: 'published', published_revision: 3 },
    })
    await blogAPI.setPublished(10, 2, true)
    expect(putMock).toHaveBeenCalledWith('/admin/blog/posts/10/publication', {
      published: true,
      revision: 2,
    })

    putMock.mockResolvedValueOnce({
      data: { id: 10, revision: 4, status: 'offline', published_revision: 0 },
    })
    await blogAPI.setPublished(10, 3, false)
    expect(putMock).toHaveBeenLastCalledWith('/admin/blog/posts/10/publication', {
      published: false,
      revision: 3,
    })

    deleteMock.mockResolvedValueOnce({ data: null })
    await blogAPI.deletePost(10, 4)
    expect(deleteMock).toHaveBeenCalledWith('/admin/blog/posts/10', {
      params: { revision: 4 },
    })
  })

  it('imports blog posts via POST /admin/blog/posts/import', async () => {
    const payload = {
      mode: 'upsert' as const,
      publish: true,
      auto_translate: true,
      posts: [{ slug: 'openrouter-alternatives', title: 'OpenRouter Alternatives', markdown: '# Body' }],
    }
    const summary = {
      mode: 'upsert',
      total: 1,
      created: 1,
      updated: 0,
      skipped: 0,
      failed: 0,
      published: 1,
      translations_queued: 1,
      results: [{ index: 0, slug: 'openrouter-alternatives', id: 12, action: 'created', published: true, translations_queued: true }],
    }
    postMock.mockResolvedValueOnce({ data: summary })
    expect(await blogAPI.importPosts(payload)).toEqual(summary)
    expect(postMock).toHaveBeenCalledWith('/admin/blog/posts/import', payload)
  })

  it('validates slugs and classifies blog error helpers', () => {
    expect(isValidBlogSlug('hello-world-2026')).toBe(true)
    expect(isValidBlogSlug('Invalid_Slug')).toBe(false)
    expect(isValidBlogSlug('')).toBe(false)
    expect(isValidBlogSlug('-leading')).toBe(false)

    expect(isBlogConflictError({ reason: 'BLOG_CONFLICT' })).toBe(true)
    expect(isBlogConflictError({ status: 409 })).toBe(true)
    expect(isBlogConflictError({ status: 400 })).toBe(false)
    expect(isBlogInvalidError({ reason: 'BLOG_INVALID' })).toBe(true)
    expect(isBlogNotFoundError({ status: 404 })).toBe(true)
  })
})
