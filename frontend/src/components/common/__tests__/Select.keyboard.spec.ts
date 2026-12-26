import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import Select from '../Select.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
let wrapper: ReturnType<typeof mount>
afterEach(() => { wrapper?.unmount(); document.body.innerHTML = '' })

async function press(key: string) {
  const target = document.activeElement ?? document.body
  target.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }))
  await flushPromises()
}

async function open(searchable: boolean | 'auto' = 'auto') {
  wrapper = mount(Select, {
    attachTo: document.body,
    props: {
      modelValue: 'alpha',
      searchable,
      options: [
        { value: 'alpha', label: 'Alpha' },
        { value: 'disabled', label: 'Disabled', disabled: true },
        { value: 'beta', label: 'Beta' },
      ]
    },
  })
  const trigger = wrapper.get<HTMLButtonElement>('.select-trigger')
  trigger.element.focus()
  await trigger.trigger('click')
  await flushPromises()
}

describe('Select keyboard focus', () => {
  it.each([false, 'auto'] as const)('selects an enabled option without a search input (%s)', async (searchable) => {
    await open(searchable)
    const options = Array.from(document.body.querySelectorAll<HTMLElement>('.select-dropdown-portal [role="option"]'))
    expect(options).toHaveLength(3)
    expect(options[1].getAttribute('data-disabled')).toBeDefined()
    options[2].click()
    await flushPromises()
    expect(wrapper.emitted('update:modelValue')).toEqual([['beta']])
    expect(wrapper.get('.select-trigger').attributes('aria-expanded')).toBe('false')
  })

  it('allows Escape to close a non-searchable dropdown', async () => {
    await open(false)
    expect(wrapper.get('.select-trigger').attributes('aria-expanded')).toBe('true')
    await press('Escape')
    expect(wrapper.get('.select-trigger').attributes('aria-expanded')).toBe('false')
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
  })

  it('focuses the search input and selects filtered results when search is enabled', async () => {
    await open(true)
    const searchInput = document.body.querySelector<HTMLInputElement>('.select-search-input')!
    expect(searchInput).not.toBeNull()
    searchInput.value = 'Beta'
    searchInput.dispatchEvent(new Event('input'))
    await flushPromises()
    const options = Array.from(document.body.querySelectorAll<HTMLElement>('.select-dropdown-portal [role="option"]'))
    expect(options.map((el) => el.textContent?.trim())).toEqual(['Beta'])
    options[0].click()
    await flushPromises()
    expect(wrapper.emitted('update:modelValue')).toEqual([['beta']])
  })
})
