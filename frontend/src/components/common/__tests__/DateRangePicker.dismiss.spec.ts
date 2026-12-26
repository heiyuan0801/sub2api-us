import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import DateRangePicker from '../DateRangePicker.vue'
import { bodyFindAll, bodyGet } from './overlay-helpers'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key, locale: ref('en') }) }))
let wrapper: ReturnType<typeof mount<typeof DateRangePicker>>
beforeEach(() => { vi.useFakeTimers(); vi.setSystemTime(new Date(2026, 8, 13, 12)) })
afterEach(() => {
  wrapper?.unmount()
  document.body.innerHTML = ''
  vi.useRealTimers()
})

async function openDraftRange() {
  wrapper = mount(DateRangePicker, {
    attachTo: document.body,
    props: {
      startDate: '2026-09-13',
      endDate: '2026-09-13',
      'onUpdate:startDate': (startDate: string) => { void wrapper.setProps({ startDate }) },
      'onUpdate:endDate': (endDate: string) => { void wrapper.setProps({ endDate }) },
    },
  })
  await wrapper.get('[data-test="date-range-trigger"]').trigger('click')
  await flushPromises()
  const inputs = bodyFindAll<HTMLInputElement>('[data-test="date-range-panel"] input[type="date"]')
  await inputs[0].setValue('2026-09-07')
  await inputs[1].setValue('2026-09-13')
  await flushPromises()
}

describe('DateRangePicker unapplied changes', () => {
  it.each(['escape', 'toggle'])('discards draft dates when dismissed with %s', async (method) => {
    await openDraftRange()
    expect(wrapper.emitted('change')).toBeUndefined()
    expect(wrapper.get('[data-test="date-range-trigger"]').text()).toContain('dates.today')

    if (method === 'escape') {
      document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    } else {
      await wrapper.get('[data-test="date-range-trigger"]').trigger('click')
    }
    await flushPromises()
    expect(wrapper.emitted('change')).toBeUndefined()
    expect(wrapper.get('[data-test="date-range-trigger"]').text()).toContain('dates.today')

    await wrapper.get('[data-test="date-range-trigger"]').trigger('click')
    await flushPromises()
    const reopenedInputs = bodyFindAll<HTMLInputElement>('[data-test="date-range-panel"] input[type="date"]')
    expect(reopenedInputs[0].element.value).toBe('2026-09-13')
    expect(reopenedInputs[1].element.value).toBe('2026-09-13')
  })

  it('retains a newly applied range after confirming with Apply', async () => {
    await openDraftRange()
    await bodyGet('[data-test="date-range-apply"]').trigger('click')
    await flushPromises()
    expect(wrapper.emitted('change')).toEqual([[{ startDate: '2026-09-07', endDate: '2026-09-13', preset: '7days' }]])
    expect(wrapper.get('[data-test="date-range-trigger"]').text()).toContain('dates.last7Days')

    await wrapper.get('[data-test="date-range-trigger"]').trigger('click')
    await flushPromises()
    const reopenedInputs = bodyFindAll<HTMLInputElement>('[data-test="date-range-panel"] input[type="date"]')
    expect(reopenedInputs[0].element.value).toBe('2026-09-07')
    expect(reopenedInputs[1].element.value).toBe('2026-09-13')
  })
})
