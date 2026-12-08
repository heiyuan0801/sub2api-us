import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import GroupBatchTranslateDialog from '../GroupBatchTranslateDialog.vue'
import { availableLocales } from '@/i18n/localeConfig'
import type { AdminGroup } from '@/types'

const { getAll, translateGroupsBatch, showSuccess, showError } = vi.hoisted(() => ({
  getAll: vi.fn(),
  translateGroupsBatch: vi.fn(),
  showSuccess: vi.fn(),
  showError: vi.fn()
}))

vi.mock('@/api/admin/groups', () => ({
  groupsAPI: { getAll, translateGroupsBatch }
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

function makeFullI18n(name: string, description = '') {
  return Object.fromEntries(
    availableLocales.map((l) => [l.code, { name: `${l.code}:${name}`, description: description ? `${l.code}:${description}` : '' }])
  )
}

function makeGroup(overrides: Partial<AdminGroup> & Pick<AdminGroup, 'id' | 'name'>): AdminGroup {
  return {
    description: '',
    platform: 'openai',
    rate_multiplier: 1,
    is_exclusive: false,
    status: 'active',
    subscription_type: 'standard',
    daily_limit_usd: null,
    weekly_limit_usd: null,
    monthly_limit_usd: null,
    user_concurrency: 0,
    image_price_1k: null,
    image_price_2k: null,
    image_price_4k: null,
    claude_code_only: false,
    fallback_group_id: null,
    fallback_group_id_on_invalid_request: null,
    model_routing: null,
    model_routing_enabled: false,
    mcp_xml_inject: false,
    force_openai_fast: false,
    force_openai_ultrafast: false,
    free_openai_fast: false,
    model_pricing: [],
    profit_control_enabled: false,
    profit_min_margin: 0,
    profit_safety_buffer: 0,
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    ...overrides
  } as AdminGroup
}

function mountDialog(show = true, groups?: AdminGroup[]) {
  return mount(GroupBatchTranslateDialog, {
    props: groups !== undefined ? { show, groups } : { show },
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

  it('fetches groups, skips complete groups locally, sends 1 group per request, and renders live progress', async () => {
    const allCodes = availableLocales.map((l) => l.code)
    getAll.mockResolvedValueOnce([
      makeGroup({ id: 1, name: 'Complete Pool', description: 'Ready', i18n: makeFullI18n('Complete Pool', 'Ready') }),
      makeGroup({ id: 2, name: 'Standard', description: 'Pro pool', i18n: { en: { name: 'Standard', description: 'Pro pool' } } }),
      makeGroup({ id: 3, name: 'Turbo', description: '' })
    ])

    let resolveFirst!: (val: unknown) => void
    const firstPromise = new Promise((resolve) => {
      resolveFirst = resolve
    })
    translateGroupsBatch
      .mockReturnValueOnce(firstPromise)
      .mockResolvedValueOnce({ total: 1, translated: 1, skipped: 0, failed: 0 })

    const wrapper = mountDialog(true)
    const checkboxes = wrapper.findAll<HTMLInputElement>('input[type="checkbox"][data-testid^="batch-translate-locale-"]')
    expect(checkboxes).toHaveLength(9)
    expect(checkboxes.every((c) => c.element.checked)).toBe(true)

    await wrapper.get('[data-testid="batch-translate-submit"]').trigger('click')
    await flushPromises()

    // Group 1 skipped locally without calling translateGroupsBatch; Group 2 is currently in flight
    expect(getAll).toHaveBeenCalledTimes(1)
    expect(translateGroupsBatch).toHaveBeenCalledTimes(1)
    expect(translateGroupsBatch).toHaveBeenNthCalledWith(
      1,
      { group_ids: [2], locales: allCodes, overwrite: false },
      expect.objectContaining({ signal: expect.any(AbortSignal) })
    )
    expect(wrapper.get('[data-testid="batch-translate-progress"]').text()).toContain('2 / 3')
    expect(wrapper.get('[data-testid="batch-translate-progress"]').text()).toContain('Standard')

    // Complete Group 2 -> Group 3 runs next
    resolveFirst({ total: 1, translated: 1, skipped: 0, failed: 0 })
    await flushPromises()

    expect(translateGroupsBatch).toHaveBeenCalledTimes(2)
    expect(translateGroupsBatch).toHaveBeenNthCalledWith(
      2,
      { group_ids: [3], locales: allCodes, overwrite: false },
      expect.objectContaining({ signal: expect.any(AbortSignal) })
    )
    expect(wrapper.find('[data-testid="batch-translate-progress"]').exists()).toBe(false)
    const summaryText = wrapper.get('[data-testid="batch-translate-summary"]').text()
    expect(summaryText).toContain('2')
    expect(summaryText).toContain('1')
    expect(wrapper.emitted('completed')).toHaveLength(1)
    expect(wrapper.emitted('completed')?.[0]?.[0]).toEqual({
      total: 3,
      translated: 2,
      skipped: 1,
      failed: 0
    })
    expect(showSuccess).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('supports overwrite toggle, continues after per-group HTTP/API errors, and emits open-settings', async () => {
    const groups = [
      makeGroup({ id: 1, name: 'Complete Pool', i18n: makeFullI18n('Complete Pool') }),
      makeGroup({ id: 9, name: 'VIP Pool', description: 'Priority' }),
      makeGroup({ id: 10, name: 'Backup Pool', description: 'Fallback' })
    ]

    translateGroupsBatch
      .mockResolvedValueOnce({ total: 1, translated: 1, skipped: 0, failed: 0 })
      .mockResolvedValueOnce({
        total: 1,
        translated: 0,
        skipped: 0,
        failed: 1,
        errors: [{ group_id: 9, group_name: 'VIP Pool', error: 'rate limited' }]
      })
      .mockRejectedValueOnce(new Error('translation provider timed out'))

    const wrapper = mountDialog(true, groups)
    await wrapper.get('[data-testid="batch-translate-overwrite"]').setValue(true)
    await wrapper.get('[data-testid="batch-translate-submit"]').trigger('click')
    await flushPromises()

    expect(getAll).not.toHaveBeenCalled()
    expect(translateGroupsBatch).toHaveBeenCalledTimes(3)
    expect(translateGroupsBatch).toHaveBeenNthCalledWith(
      1,
      expect.objectContaining({ group_ids: [1], overwrite: true }),
      expect.any(Object)
    )
    expect(translateGroupsBatch).toHaveBeenNthCalledWith(
      2,
      expect.objectContaining({ group_ids: [9], overwrite: true }),
      expect.any(Object)
    )
    expect(translateGroupsBatch).toHaveBeenNthCalledWith(
      3,
      expect.objectContaining({ group_ids: [10], overwrite: true }),
      expect.any(Object)
    )

    const errorsText = wrapper.get('[data-testid="batch-translate-errors"]').text()
    expect(errorsText).toContain('VIP Pool')
    expect(errorsText).toContain('rate limited')
    expect(errorsText).toContain('Backup Pool')
    expect(errorsText).toContain('translation provider timed out')
    expect(showError).toHaveBeenCalledTimes(1)

    await wrapper.get('[data-testid="batch-translate-open-settings"]').trigger('click')
    expect(wrapper.emitted('open-settings')).toHaveLength(1)
    wrapper.unmount()
  })

  it('aborts in-flight requests and stops remaining groups when canceled mid-run', async () => {
    const groups = [
      makeGroup({ id: 1, name: 'Alpha' }),
      makeGroup({ id: 2, name: 'Beta' }),
      makeGroup({ id: 3, name: 'Gamma' })
    ]

    let secondSignal: AbortSignal | undefined
    translateGroupsBatch
      .mockResolvedValueOnce({ total: 1, translated: 1, skipped: 0, failed: 0 })
      .mockImplementationOnce((_payload, opts) => {
        secondSignal = opts?.signal
        return new Promise((_resolve, reject) => {
          opts?.signal?.addEventListener('abort', () => {
            reject(Object.assign(new Error('canceled'), { code: 'ERR_CANCELED' }))
          })
        })
      })

    const wrapper = mountDialog(true, groups)
    await wrapper.get('[data-testid="batch-translate-submit"]').trigger('click')
    await flushPromises()

    expect(translateGroupsBatch).toHaveBeenCalledTimes(2)
    expect(secondSignal?.aborted).toBe(false)

    await wrapper.get('[data-testid="batch-translate-cancel"]').trigger('click')
    await flushPromises()

    expect(secondSignal?.aborted).toBe(true)
    expect(translateGroupsBatch).toHaveBeenCalledTimes(2)
    expect(wrapper.emitted('completed')).toHaveLength(1)
    expect(wrapper.emitted('close')).toHaveLength(1)
    wrapper.unmount()
  })
})
