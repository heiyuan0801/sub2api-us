import { apiClient } from './client'
import type { LocaleCode } from '@/i18n/localeConfig'
export { DEFAULT_BLOG_COVER, blogCoverUrl, blogImageId } from '@/utils/blogMedia'

export type BlogStatus = 'draft' | 'published' | 'offline'

export interface BlogSummary {
  cover_image?: string
  id: number
  locale?: LocaleCode
  slug: string
  title: string
  description: string
  published_at: string
}

export interface BlogPublication extends BlogSummary {
  markdown: string
  original_slug?: string
  original_locale?: LocaleCode
  translations?: BlogLanguageLink[]
}

export interface BlogLanguageLink {
  locale: LocaleCode
  slug: string
}

export type BlogTranslationState = 'queued' | 'running' | 'ready' | 'failed' | 'stale'

export interface BlogTranslation {
  locale: LocaleCode
  state: BlogTranslationState
  slug: string
  title: string
  published_slug: string
  current_is_live: boolean
  last_error: string
}

export interface BlogAdminSummary {
  cover_image?: string
  id: number
  locale?: LocaleCode
  slug: string
  title: string
  description: string
  revision: number
  status: BlogStatus
  published_revision: number
  published_slug?: string
  updated_at: string
}

export interface BlogPost extends BlogAdminSummary {
  markdown: string
}

export interface BlogInput {
  locale?: LocaleCode
  cover_image?: string
  slug: string
  title: string
  description: string
  markdown: string
  revision: number
}

export type BlogImportMode = 'upsert' | 'skip' | 'create_only'

export interface BlogImportItem {
  slug?: string
  title?: string
  description?: string
  locale?: LocaleCode | string
  cover_image?: string
  markdown: string
  publish?: boolean
  auto_translate?: boolean
}

export interface BlogImportMarkdownFile {
  filename?: string
  content: string
}

export interface BlogImportRequest {
  mode?: BlogImportMode
  publish?: boolean
  auto_translate?: boolean
  posts?: BlogImportItem[]
  markdown_files?: BlogImportMarkdownFile[]
}

export interface BlogImportItemResult {
  index: number
  slug: string
  title?: string
  id?: number
  revision?: number
  action: 'created' | 'updated' | 'skipped' | 'failed'
  published?: boolean
  translations_queued?: boolean
  error?: string
  translation_error?: string
}

export interface BlogImportSummary {
  mode: BlogImportMode
  total: number
  created: number
  updated: number
  skipped: number
  failed: number
  published: number
  translations_queued: number
  results: BlogImportItemResult[]
}

export interface BlogPage<T> {
  items: T[]
  total: number
  page: number
  page_size: number
}

export const BLOG_PUBLIC_PAGE_SIZE = 12
export const BLOG_ADMIN_PAGE_SIZE = 20
export const BLOG_SLUG_PATTERN = /^[a-z0-9]+(-[a-z0-9]+)*$/
export const MAX_BLOG_SLUG_LENGTH = 96
export const MAX_BLOG_TITLE_LENGTH = 160
export const MAX_BLOG_DESCRIPTION_LENGTH = 320
export const MAX_BLOG_MARKDOWN_BYTES = 256 * 1024

export function isValidBlogSlug(slug: string): boolean {
  const normalized = slug.trim().toLowerCase()
  return normalized.length > 0 && normalized.length <= MAX_BLOG_SLUG_LENGTH && BLOG_SLUG_PATTERN.test(normalized)
}

export function isBlogConflictError(error: unknown): boolean {
  if (!error || typeof error !== 'object') return false
  const err = error as { status?: number; reason?: string; code?: string | number }
  return err.reason === 'BLOG_CONFLICT' || err.code === 'BLOG_CONFLICT' || err.status === 409
}

export function isBlogInvalidError(error: unknown): boolean {
  if (!error || typeof error !== 'object') return false
  const err = error as { status?: number; reason?: string; code?: string | number }
  return err.reason === 'BLOG_INVALID' || err.code === 'BLOG_INVALID' || err.status === 400
}

export function isBlogNotFoundError(error: unknown): boolean {
  if (!error || typeof error !== 'object') return false
  const err = error as { status?: number; reason?: string; code?: string | number }
  return err.reason === 'BLOG_NOT_FOUND' || err.code === 'BLOG_NOT_FOUND' || err.status === 404
}

function normalizePage<T>(data: Partial<BlogPage<T>> | null | undefined, fallbackPage: number, fallbackPageSize: number): BlogPage<T> {
  return {
    items: Array.isArray(data?.items) ? data.items : [],
    total: typeof data?.total === 'number' && Number.isFinite(data.total) ? data.total : 0,
    page: typeof data?.page === 'number' && data.page > 0 ? data.page : fallbackPage,
    page_size: typeof data?.page_size === 'number' && data.page_size > 0 ? data.page_size : fallbackPageSize,
  }
}

const publicBase = '/blog/posts'
const adminBase = '/admin/blog/posts'
const adminPostUrl = (id: number) => `${adminBase}/${id}`

export const blogAPI = {
  uploadImage: (postID: number, file: File) =>
    apiClient.post<{ path: string }>(`${adminBase}/${postID}/images`, file, {
      headers: { 'Content-Type': 'application/octet-stream' },
    }).then(r => r.data.path),

  adminImage: (postID: number, imageID: string, signal?: AbortSignal) =>
    apiClient.get<Blob>(`${adminBase}/${postID}/images/${encodeURIComponent(imageID)}`, {
      responseType: 'blob', signal,
    }).then(r => r.data),
  publicPosts: (page = 1, pageSize = BLOG_PUBLIC_PAGE_SIZE, signal?: AbortSignal, locale?: string) =>
    apiClient
      .get<BlogPage<BlogSummary>>(publicBase, {
        params: { page, page_size: pageSize, ...(locale ? { lang: locale } : {}) },
        signal,
      })
      .then((r) => normalizePage(r.data, page, pageSize)),

  publication: (slug: string, signal?: AbortSignal) =>
    apiClient
      .get<BlogPublication>(`${publicBase}/${encodeURIComponent(slug)}`, { signal })
      .then((r) => r.data),

  adminPosts: (page = 1, pageSize = BLOG_ADMIN_PAGE_SIZE, signal?: AbortSignal) =>
    apiClient
      .get<BlogPage<BlogAdminSummary>>(adminBase, {
        params: { page, page_size: pageSize },
        signal,
      })
      .then((r) => normalizePage(r.data, page, pageSize)),

  adminPost: (id: number, signal?: AbortSignal) =>
    apiClient.get<BlogPost>(adminPostUrl(id), { signal }).then((r) => r.data),

  translations: (id: number, signal?: AbortSignal) =>
    apiClient.get<{ items: BlogTranslation[] }>(`${adminPostUrl(id)}/translations`, { signal }).then(r => r.data.items),

  queueTranslations: (id: number, revision: number, locales: LocaleCode[]) =>
    apiClient.post<{ items: BlogTranslation[] }>(`${adminPostUrl(id)}/translations`, { revision, locales }).then(r => r.data.items),

  savePost: (input: BlogInput, id?: number) =>
    (id ? apiClient.put<BlogPost>(adminPostUrl(id), input) : apiClient.post<BlogPost>(adminBase, input)).then(
      (r) => r.data
    ),

  importPosts: (payload: BlogImportRequest) =>
    apiClient.post<BlogImportSummary>(`${adminBase}/import`, payload).then((r) => r.data),

  setPublished: (id: number, revision: number, published: boolean) =>
    apiClient
      .put<BlogPost>(`${adminPostUrl(id)}/publication`, { published, revision })
      .then((r) => r.data),

  deletePost: (id: number, revision: number) =>
    apiClient.delete<void>(adminPostUrl(id), { params: { revision } }).then(() => undefined),
}
