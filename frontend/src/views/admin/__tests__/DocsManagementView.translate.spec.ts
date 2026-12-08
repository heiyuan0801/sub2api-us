import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import DocsManagementView from '../DocsManagementView.vue'
import { availableLocales } from '@/i18n/localeConfig'

const { adminNavigation, translateCategories, showSuccess, showError } = vi.hoisted(() => ({
  adminNavigation: vi.fn(),
  translateCategories: vi.fn(),
  showSuccess: vi.fn(),
  showError: vi.fn(),
}))

vi.mock('@/api/docs', () => ({
  docsAPI: {
    adminNavigation,
    translateCategories,
    adminArticle: vi.fn(),
    saveCategory: vi.fn(),
    deleteCategory: vi.fn(),
    deleteArticle: vi.fn(),
    publish: vi.fn(),
    sortCategories: vi.fn(),
    sortArticles: vi.fn(),
  },
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showSuccess, showError }),
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, unknown>) =>
        params ? `${key}:${JSON.stringify(params)}` : key,
    }),
  }
})

function makeFullCategoryI18n(name: string) {
  return Object.fromEntries(availableLocales.map((l) => [l.code, `${l.code}:${name}`]))
}

function mountView() {
  return mount(DocsManagementView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        PageHeader: { template: '<div><slot name="actions" /></div>' },
        RouterLink: { template: '<a><slot /></a>' },
        VueDraggable: {
          props: ['modelValue'],
          template: '<div><slot /></div>',
        },
        BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' },
        DocsEditor: true,
        GroupTranslationSettingsDialog: true,
        Skeleton: true,
      },
    },
  })
}

describe('DocsManagementView category batch translation', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('chunks categories 1 per request, skips complete categories locally, displays live progress, and tolerates partial failures', async () => {
    adminNavigation.mockResolvedValueOnce({
      categories: [
        { id: 1, name: 'Complete Cat', name_i18n: makeFullCategoryI18n('Complete Cat') },
        { id: 2, name: 'Quickstart', name_i18n: { en: 'Quickstart' } },
        { id: 3, name: 'API Guide' },
      ],
      articles: [],
    })

    let resolveSecond!: (val: unknown) => void
    const secondPromise = new Promise((resolve) => {
      resolveSecond = resolve
    })
    translateCategories
      .mockReturnValueOnce(secondPromise)
      .mockRejectedValueOnce(new Error('504 gateway timeout'))

    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="docs-categories-auto-translate-btn"]').trigger('click')
    await flushPromises()

    // Category 1 was skipped locally; Category 2 is in-flight (2/3)
    expect(translateCategories).toHaveBeenCalledTimes(1)
    expect(translateCategories).toHaveBeenNthCalledWith(
      1,
      { category_id: 2, overwrite: false },
      expect.any(AbortSignal),
    )
    expect(wrapper.get('[data-testid="docs-categories-translate-progress"]').text()).toBe('2/3')

    // Complete Category 2 -> Category 3 runs next and rejects without aborting summary
    resolveSecond({
      total: 1,
      translated: 1,
      skipped: 0,
      failed: 0,
      categories: [{ id: 2, name: 'Quickstart', name_i18n: makeFullCategoryI18n('Quickstart') }],
    })
    await flushPromises()

    expect(translateCategories).toHaveBeenCalledTimes(2)
    expect(translateCategories).toHaveBeenNthCalledWith(
      2,
      { category_id: 3, overwrite: false },
      expect.any(AbortSignal),
    )
    expect(wrapper.find('[data-testid="docs-categories-translate-progress"]').exists()).toBe(false)
    expect(showError).toHaveBeenCalledWith(
      'docs.categoryTranslateAllWithErrors:{"translated":1,"skipped":1,"failed":1}',
    )
    wrapper.unmount()
  })

  it('skips all already-complete categories with zero network requests and shows success', async () => {
    adminNavigation.mockResolvedValueOnce({
      categories: [
        { id: 1, name: 'Cat A', name_i18n: makeFullCategoryI18n('Cat A') },
        { id: 2, name: 'Cat B', name_i18n: makeFullCategoryI18n('Cat B') },
      ],
      articles: [],
    })

    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="docs-categories-auto-translate-btn"]').trigger('click')
    await flushPromises()

    expect(translateCategories).not.toHaveBeenCalled()
    expect(showSuccess).toHaveBeenCalledWith(
      'docs.categoryTranslateAllSuccess:{"translated":0,"skipped":2}',
    )
    wrapper.unmount()
  })
})
