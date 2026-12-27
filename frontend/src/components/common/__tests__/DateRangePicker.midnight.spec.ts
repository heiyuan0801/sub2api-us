import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import DateRangePicker from '../DateRangePicker.vue'
import { bodyFindAll } from './overlay-helpers'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key, locale: ref('en') }) }))
afterEach(() => {
  document.body.innerHTML = ''
  vi.useRealTimers()
})
enableAutoUnmount(afterEach)
beforeEach(() => { vi.useFakeTimers(); vi.setSystemTime(new Date(2026, 8, 30, 23, 59)) })

async function reopenNextDay() {
  const w = mount(DateRangePicker, {
    attachTo: document.body,
    props: { startDate: '2026-09-30', endDate: '2026-09-30' },
    global: { stubs: { Icon: true } }
  })
  await w.get('[data-test="date-range-trigger"]').trigger('click')
  await flushPromises()
  const beforeInputs = bodyFindAll<HTMLInputElement>('[data-test="date-range-panel"] input[type="date"]')
  expect(beforeInputs[1].attributes('max')).toBe('2026-10-01')

  await w.get('[data-test="date-range-trigger"]').trigger('click')
  await flushPromises()
  vi.setSystemTime(new Date(2026, 9, 1, 0, 1))
  await w.get('[data-test="date-range-trigger"]').trigger('click')
  await flushPromises()
  return w
}

describe('date presets after midnight', () => {
  it.each([
    ['dates.today', '2026-10-01'],
    ['dates.last7Days', '2026-09-25'],
    ['dates.thisMonth', '2026-10-01'],
  ])('refreshes %s when the page stays mounted overnight', async (label, startDate) => {
    const w = await reopenNextDay()
    const presets = bodyFindAll<HTMLButtonElement>('[data-test="date-range-preset"]')
    const btn = presets.find((b) => b.text().trim() === label)
    expect(btn).toBeDefined()
    await btn!.trigger('click')
    await flushPromises()
    expect(w.emitted('change')?.[0]?.[0]).toMatchObject({ startDate, endDate: '2026-10-01' })
  })

  it('updates the maximum selectable date when reopened', async () => {
    await reopenNextDay()
    const afterInputs = bodyFindAll<HTMLInputElement>('[data-test="date-range-panel"] input[type="date"]')
    expect(afterInputs[1].attributes('max')).toBe('2026-10-02')
  })
})
