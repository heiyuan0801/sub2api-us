import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import GroupBatchTranslateDialog from '../GroupBatchTranslateDialog.vue'
import { availableLocales } from '@/i18n/localeConfig'

const { translateGroupsBatch, showSuccess, showError } = vi.hoisted(() => ({
  translateGroupsBatch: vi.fn(),
  showSuccess: vi.fn(),
  showError: vi.fn()
}))

vi.mock('@/api/admin/groups', () => ({
  groupsAPI: { translateGroupsBatch }
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showSuccess, showError })
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, unknown>) =>
        params ? `${key}:${JSON.stringify(params)}` : key
    })
  }
})

function mountDialog(show = true) {
  return mount(GroupBatchTranslateDialog, {
    props: { show },
    global: {
      stubs: {
        BaseDialog: {
          props: ['show', 'title'],
          template: '<div v-if="show" role="dialog"><slot /><slot name="footer" /></div>'
        },
        Icon: true,
        AAlert: { template: '<div data-stub="alert"><slot /></div>' },
        ATag: { template: '<span><slot /></span>' }
      }
    }
  })
}

describe('GroupBatchTranslateDialog', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('selects all 9 locales by default, runs batch translate with overwrite=false, and shows summary', async () => {
    const allCodes = availableLocales.map((l) => l.code)
    translateGroupsBatch.mockResolvedValueOnce({
      total: 5,
      translated: 3,
      skipped: 2,
      failed: 0
    })

    const wrapper = mountDialog(true)
    const checkboxes = wrapper.findAll<HTMLInputElement>('input[type="checkbox"][data-testid^="batch-translate-locale-"]')
    expect(checkboxes).toHaveLength(9)
    expect(checkboxes.every((c) => c.element.checked)).toBe(true)

    await wrapper.get('[data-testid="batch-translate-submit"]').trigger('click')
    await flushPromises()

    expect(translateGroupsBatch).toHaveBeenCalledWith(
      { locales: allCodes, overwrite: false },
      expect.objectContaining({ signal: expect.any(AbortSignal) })
    )
    expect(wrapper.get('[data-testid="batch-translate-summary"]').text()).toContain('3')
    expect(wrapper.get('[data-testid="batch-translate-summary"]').text()).toContain('2')
    expect(wrapper.emitted('completed')).toHaveLength(1)
    expect(showSuccess).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('supports overwrite toggle, renders per-group errors, and emits open-settings', async () => {
    translateGroupsBatch.mockResolvedValueOnce({
      total: 2,
      translated: 1,
      skipped: 0,
      failed: 1,
      errors: [{ group_id: 9, group_name: 'VIP Pool', error: 'rate limited' }]
    })

    const wrapper = mountDialog(true)
    await wrapper.get('[data-testid="batch-translate-overwrite"]').setValue(true)
    await wrapper.get('[data-testid="batch-translate-submit"]').trigger('click')
    await flushPromises()

    expect(translateGroupsBatch).toHaveBeenCalledWith(
      expect.objectContaining({ overwrite: true }),
      expect.any(Object)
    )
    expect(wrapper.get('[data-testid="batch-translate-errors"]').text()).toContain('VIP Pool')
    expect(wrapper.get('[data-testid="batch-translate-errors"]').text()).toContain('rate limited')
    expect(showError).toHaveBeenCalledTimes(1)

    await wrapper.get('[data-testid="batch-translate-open-settings"]').trigger('click')
    expect(wrapper.emitted('open-settings')).toHaveLength(1)
    wrapper.unmount()
  })
})
