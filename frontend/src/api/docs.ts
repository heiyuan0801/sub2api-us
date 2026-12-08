import { apiClient } from './client'

export interface DocCategory {
  id: number
  name: string
  name_i18n?: Record<string, string>
}

export interface DocSummary {
  id: number
  category_id: number
  slug: string
  title: string
  description: string
  visibility: 'public' | 'authenticated'
  locale?: string
  available_locales?: string[]
}

export interface DocInput extends Omit<DocSummary, 'id' | 'available_locales'> {
  markdown: string
  seo_title: string
  seo_description: string
  revision: number
  locale?: string
}

interface DocState {
  status: 'draft' | 'published' | 'offline'
  revision: number
  published_revision: number
  published_slug: string
}

export interface DocArticle extends DocInput, DocState {
  id: number
  updated_at: string
}

export interface DocPublication extends DocSummary {
  markdown: string
  seo_title: string
  seo_description: string
  published_at: string
  locale?: string
  original_locale?: string
  available_locales?: string[]
}

export interface DocAdminSummary extends DocSummary, DocState {}
export interface DocNavigation<T = DocSummary> {
  categories: DocCategory[]
  articles: T[]
}
export interface DocSearchResult extends DocSummary {
  snippet: string
}

export type DocTranslationState = 'queued' | 'running' | 'ready' | 'failed' | 'stale'

export interface DocTranslation {
  locale: string
  state: DocTranslationState
  title: string
  published: boolean
  current_is_live: boolean
  last_error: string
}

export interface TranslateDocCategoriesRequest {
  category_id?: number
  name?: string
  locales?: string[]
  overwrite?: boolean
}

export interface TranslateDocCategorySingleResponse {
  name_i18n: Record<string, string>
}

export interface TranslateDocCategoriesBatchResponse {
  total: number
  translated: number
  skipped: number
  failed: number
  categories: DocCategory[]
}

const publicBase = '/docs'
const adminBase = '/admin/docs'
const adminArticle = (id: number) => `${adminBase}/articles/${id}`

function navigation(signal?: AbortSignal, lang?: string): Promise<DocNavigation> {
  return apiClient
    .get<DocNavigation>(`${publicBase}/navigation`, {
      params: lang ? { lang } : undefined,
      signal,
    })
    .then(r => r.data)
}

function getNavigation(lang?: string, signal?: AbortSignal): Promise<DocNavigation> {
  return navigation(signal, lang)
}

function article(slug: string, signal?: AbortSignal, lang?: string): Promise<DocPublication> {
  return apiClient
    .get<DocPublication>(`${publicBase}/articles/${encodeURIComponent(slug)}`, {
      params: lang ? { lang } : undefined,
      signal,
    })
    .then(r => r.data)
}

function getArticle(slug: string, lang?: string, signal?: AbortSignal): Promise<DocPublication> {
  return article(slug, signal, lang)
}

function search(q: string, signal?: AbortSignal, lang?: string): Promise<DocSearchResult[]> {
  return apiClient
    .get<DocSearchResult[]>(`${publicBase}/search`, {
      params: lang ? { q, lang } : { q },
      signal,
    })
    .then(r => r.data)
}

async function translateCategories(
  payload: TranslateDocCategoriesRequest & { name: string },
  signal?: AbortSignal,
): Promise<TranslateDocCategorySingleResponse>
async function translateCategories(
  payload: TranslateDocCategoriesRequest & { name?: undefined },
  signal?: AbortSignal,
): Promise<TranslateDocCategoriesBatchResponse>
async function translateCategories(
  payload: TranslateDocCategoriesRequest,
  signal?: AbortSignal,
): Promise<TranslateDocCategorySingleResponse | TranslateDocCategoriesBatchResponse>
async function translateCategories(
  payload: TranslateDocCategoriesRequest,
  signal?: AbortSignal,
): Promise<TranslateDocCategorySingleResponse | TranslateDocCategoriesBatchResponse> {
  const { data } = await apiClient.post<TranslateDocCategorySingleResponse | TranslateDocCategoriesBatchResponse>(
    `${adminBase}/categories/translate`,
    payload,
    { signal, timeout: 120000 },
  )
  return data
}

export const docsAPI = {
  navigation,
  getNavigation,
  article,
  getArticle,
  search,
  image: (id: string, signal: AbortSignal, articleID?: number) =>
    apiClient
      .get<Blob>(`${articleID ? adminArticle(articleID) : publicBase}/images/${id}`, {
        responseType: 'blob',
        signal,
      })
      .then(r => r.data),
  adminNavigation: () =>
    apiClient.get<DocNavigation<DocAdminSummary>>(`${adminBase}/navigation`).then(r => r.data),
  adminArticle: (id: number) => apiClient.get<DocArticle>(adminArticle(id)).then(r => r.data),
  saveArticle: (input: DocInput, id?: number) =>
    (id
      ? apiClient.put<DocArticle>(adminArticle(id), input)
      : apiClient.post<DocArticle>(`${adminBase}/articles`, input)
    ).then(r => r.data),
  publish: (id: number, revision: number, published: boolean) =>
    apiClient.put<DocArticle>(`${adminArticle(id)}/publication`, { published, revision }).then(r => r.data),
  deleteArticle: (id: number, revision: number) => apiClient.delete(adminArticle(id), { params: { revision } }),
  saveCategory: (name: string, id?: number, nameI18n?: Record<string, string>) => {
    const payload: { name: string; name_i18n?: Record<string, string> } =
      nameI18n !== undefined ? { name, name_i18n: nameI18n } : { name }
    return (id
      ? apiClient.put<DocCategory>(`${adminBase}/categories/${id}`, payload)
      : apiClient.post<DocCategory>(`${adminBase}/categories`, payload)
    ).then(r => r.data)
  },
  translateCategories,
  deleteCategory: (id: number) => apiClient.delete(`${adminBase}/categories/${id}`),
  sortCategories: (ids: number[]) => apiClient.put(`${adminBase}/categories/order`, { ids }),
  sortArticles: (category: number, ids: number[]) =>
    apiClient.put(`${adminBase}/categories/${category}/articles/order`, { ids }),
  uploadImage: (articleId: number, file: File) =>
    apiClient
      .post<{ path: string }>(`${adminArticle(articleId)}/images`, file, {
        headers: { 'Content-Type': 'application/octet-stream' },
      })
      .then(r => r.data.path),
  getTranslations: (articleId: number, signal?: AbortSignal) =>
    apiClient
      .get<{ translations: DocTranslation[] }>(`${adminArticle(articleId)}/translations`, { signal })
      .then(r => r.data.translations ?? []),
  queueTranslations: (articleId: number, revision: number, locales?: string[]) =>
    apiClient
      .post<{ translations: DocTranslation[] }>(`${adminArticle(articleId)}/translations`, {
        revision,
        ...(locales ? { locales } : {}),
      })
      .then(r => r.data.translations ?? []),
}
