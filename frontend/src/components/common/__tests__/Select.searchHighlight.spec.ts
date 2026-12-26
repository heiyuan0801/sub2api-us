import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import Select from '../Select.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
let wrapper: ReturnType<typeof mount>
afterEach(() => { wrapper?.unmount(); document.body.innerHTML = '' })

async function open(props: Record<string, unknown> = {}) {
  wrapper = mount(Select, {
    attachTo: document.body,
    props: {
      modelValue: 'gamma',
      searchable: true,
      options: [
        { value: 'alpha', label: 'Alpha' },
        { value: 'beta', label: 'Beta' },
        { value: 'gamma', label: 'Gamma' },
      ],
      ...props,
    },
  })
  await wrapper.get('.select-trigger').trigger('click')
  await flushPromises()
}

async function search(query: string) {
  const input = document.body.querySelector<HTMLInputElement>('.select-search-input')!
  input.value = query
  input.dispatchEvent(new Event('input'))
  await flushPromises()
}

function visibleOptions() {
  return Array.from(document.body.querySelectorAll<HTMLElement>('.select-dropdown-portal [role="option"]'))
}

describe('Select highlight and selection after result changes', () => {
  it('selects a filtered result after narrowing the list', async () => {
    await open()
    await search('alpha')
    expect(visibleOptions().map((o) => o.textContent?.trim())).toEqual(['Alpha'])
    visibleOptions()[0].click()
    await flushPromises()
    expect(wrapper.emitted('update:modelValue')).toEqual([['alpha']])
  })

  it('recovers selection after a search with no matches', async () => {
    await open()
    await search('no matches')
    expect(visibleOptions()).toHaveLength(0)
    await search('beta')
    expect(visibleOptions().map((o) => o.textContent?.trim())).toEqual(['Beta'])
    visibleOptions()[0].click()
    await flushPromises()
    expect(wrapper.emitted('update:modelValue')).toEqual([['beta']])
  })

  it('renders enabled remote results skipping group headers when remote options arrive', async () => {
    await open({ modelValue: null, remote: true, options: [] })
    await wrapper.setProps({
      options: [
        { value: 'group', label: 'Group', kind: 'group', disabled: true },
        { value: 'result', label: 'Result' },
      ]
    })
    await flushPromises()
    expect(visibleOptions().map((o) => o.textContent?.trim())).toEqual(['Result'])
    visibleOptions()[0].click()
    await flushPromises()
    expect(wrapper.emitted('update:modelValue')).toEqual([['result']])
  })

  it('keeps disabled options unselectable when remote results update', async () => {
    await open({ remote: true })
    await wrapper.setProps({
      options: [
        { value: 'result', label: 'Result' },
        { value: 'other', label: 'Other' },
        { value: 'disabled', label: 'Disabled', disabled: true },
      ]
    })
    await flushPromises()
    const options = visibleOptions()
    options[2].click()
    await flushPromises()
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
    options[0].click()
    await flushPromises()
    expect(wrapper.emitted('update:modelValue')).toEqual([['result']])
  })
})
