import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import Select from '../Select.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
afterEach(() => { document.body.innerHTML = '' })
enableAutoUnmount(afterEach)

describe('Select IME keyboard input', () => {
  it.each(['Enter', 'Escape', 'ArrowDown', 'ArrowUp'])('leaves composing %s to the input method', async (key) => {
    const wrapper = mount(Select, {
      attachTo: document.body,
      props: {
        modelValue: null,
        searchable: true,
        options: [
          { value: 'first', label: 'First' },
          { value: 'second', label: 'Second' }
        ]
      }
    })
    await wrapper.get('.select-trigger').trigger('click')
    await flushPromises()
    const input = document.body.querySelector<HTMLInputElement>('.select-search-input')!
    expect(input).not.toBeNull()
    input.focus()

    const composing = new KeyboardEvent('keydown', { key, isComposing: true, bubbles: true, cancelable: true })
    input.dispatchEvent(composing)
    await flushPromises()
    expect(composing.defaultPrevented).toBe(false)
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
    expect(document.body.querySelector('.select-dropdown-portal')).not.toBeNull()

    // Non-composing selection still works cleanly afterwards.
    document.body.querySelector<HTMLElement>('.select-dropdown-portal [role="option"]')!.click()
    await flushPromises()
    expect(wrapper.emitted('update:modelValue')).toEqual([['first']])
  })
})
