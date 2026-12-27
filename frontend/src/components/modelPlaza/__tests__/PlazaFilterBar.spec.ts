import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import PlazaFilterBar, { type PlazaFilterGroupOption } from '../PlazaFilterBar.vue'

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

const groups: PlazaFilterGroupOption[] = [
  { id: 1, name: '特惠Deepseek', platform: 'deepseek', platforms: ['deepseek'], rate: 0.2, modelCount: 2 },
  { id: 2, name: 'DeepSeek Official API', platform: 'deepseek', platforms: ['deepseek'], rate: 0.35, modelCount: 4 },
  { id: 3, name: 'Claude', platform: 'anthropic', platforms: ['anthropic'], rate: 1, modelCount: 3 },
]

function mountBar(props: Record<string, unknown> = {}) {
  return mount(PlazaFilterBar, {
    props: {
      platforms: ['anthropic', 'deepseek'],
      groups,
      rates: [0.2, 0.35, 1],
      platform: 'all',
      groupId: 'all',
      rate: 'all',
      search: '',
      canExportCsv: true,
      ...props,
    },
    global: {
      stubs: {
        Icon: true,
        PlatformIcon: true,
        Select: {
          props: ['modelValue', 'options', 'ariaLabel'],
          emits: ['update:modelValue'],
          template: `
            <div :aria-label="ariaLabel">
              <button
                v-for="option in options"
                :key="String(option.value)"
                type="button"
                :disabled="option.disabled"
                :data-option="String(option.value)"
                @click="$emit('update:modelValue', option.value)"
              >{{ option.label }}</button>
            </div>
          `,
        },
      },
    },
  })
}

describe('PlazaFilterBar faceted filters & quick-filter strip', () => {
  it('renders underline radiogroup platform tabs and auto-relaxes conflicting filters', async () => {
    const byGroup = mountBar({ groupId: 2 })
    const platforms = byGroup.findAll('.plaza-seg-item')
    expect(byGroup.get('.plaza-seg').attributes('role')).toBe('radiogroup')
    expect(platforms.map((button) => button.text().replace(/\s+/g, ' ').trim())).toEqual([
      'modelPlaza.filters.all',
      'Anthropic',
      'DeepSeek',
    ])

    // Clicking a conflicting platform relaxes groupId back to 'all'
    await platforms[1].trigger('click')
    expect(byGroup.emitted('update:platform')?.at(-1)).toEqual(['anthropic'])
    expect(byGroup.emitted('update:groupId')?.at(-1)).toEqual(['all'])

    const byPlatform = mountBar({ platform: 'deepseek' })
    const groupButtons = byPlatform.get('[aria-label="modelPlaza.filters.groupLabel"]').findAll('button')
    expect(groupButtons.map((button) => button.text())).toEqual([
      'modelPlaza.filters.allGroups',
      '特惠Deepseek',
      'DeepSeek Official API',
      'Claude',
    ])

    await groupButtons[3].trigger('click')
    expect(byPlatform.emitted('update:groupId')?.at(-1)).toEqual([3])
    expect(byPlatform.emitted('update:platform')?.at(-1)).toEqual(['all'])
  })

  it('shows the Group Quick-Filter Strip when 2+ groups match active platform, hides when < 2, and toggles group selection', async () => {
    const deepseekBar = mountBar({ platform: 'deepseek' })
    const strip = deepseekBar.get('[data-testid="group-navigation"]')
    const pills = strip.findAll('button')
    expect(pills).toHaveLength(3)
    expect(pills[0].text()).toContain('modelPlaza.filters.allGroups')
    expect(pills[1].text()).toContain('特惠Deepseek')
    expect(pills[1].text()).toContain('0.2x')
    expect(pills[1].text()).toContain('2')
    expect(pills[2].text()).toContain('DeepSeek Official API')
    expect(pills[2].text()).toContain('0.35x')
    expect(pills[2].text()).toContain('4')

    await pills[1].trigger('click')
    expect(deepseekBar.emitted('update:groupId')?.at(-1)).toEqual([1])

    // Clicking an already-selected group pill resets back to 'all'
    const selectedBar = mountBar({ platform: 'deepseek', groupId: 1 })
    await selectedBar.get('[data-testid="group-navigation"]').findAll('button')[1].trigger('click')
    expect(selectedBar.emitted('update:groupId')?.at(-1)).toEqual(['all'])

    // Only 1 Anthropic group -> quick-filter strip stays hidden
    const singleGroupBar = mountBar({ platform: 'anthropic' })
    expect(singleGroupBar.find('[data-testid="group-navigation"]').exists()).toBe(false)
  })

  it('emits toolbar search, rate, exportCsv, and reset events', async () => {
    const wrapper = mountBar()
    expect(wrapper.find('[data-testid="plaza-reset-filters"]').exists()).toBe(false)

    await wrapper.get('.plaza-search input').setValue('deepseek')
    expect(wrapper.emitted('update:search')?.at(-1)).toEqual(['deepseek'])

    await wrapper.get('[aria-label="modelPlaza.filters.rateLabel"]').get('[data-option="0.2"]').trigger('click')
    expect(wrapper.emitted('update:rate')?.at(-1)).toEqual([0.2])

    const exportBtn = wrapper.get('[data-testid="plaza-export-csv"]')
    expect(exportBtn.text()).toContain('publicSite.models.exportCsv')
    expect(exportBtn.find('.hidden').exists()).toBe(false)
    await exportBtn.trigger('click')
    expect(wrapper.emitted('exportCsv')).toHaveLength(1)

    const activeBar = mountBar({ platform: 'deepseek', search: 'r1' })
    await activeBar.get('[data-testid="plaza-reset-filters"]').trigger('click')
    expect(activeBar.emitted('reset')).toHaveLength(1)
  })
})
