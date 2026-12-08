import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import LocaleSwitcher from '../LocaleSwitcher.vue'

const { setLocale } = vi.hoisted(() => ({ setLocale: vi.fn() }))

vi.mock('@/i18n', () => ({
  setLocale,
  availableLocales: [
    { code: 'en', name: 'English', flag: '🇺🇸' },
    { code: 'zh', name: '中文', flag: '🇨🇳' }
  ]
}))

vi.mock('vue-i18n', () => ({ useI18n: () => ({ locale: { value: 'zh' }, t: (key: string) => key }) }))

const reload = vi.fn()
const assign = vi.fn()

const mountSwitcher = () =>
  mount(LocaleSwitcher, { global: { stubs: { Icon: true, transition: false } } })

const choose = async (wrapper: ReturnType<typeof mountSwitcher>, name: string) => {
  await wrapper.get('button').trigger('click')
  const option = wrapper.findAll('button').find((button) => button.text().includes(name))
  await option!.trigger('click')
  await flushPromises()
}

describe('LocaleSwitcher', () => {
  beforeEach(() => {
    setLocale.mockReset().mockResolvedValue(undefined)
    reload.mockReset()
    assign.mockReset()
    vi.stubGlobal('location', { pathname: '/dashboard', search: '', hash: '', reload, assign })
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  // 分组名称等内容由后端按请求语言返回，已加载的数据要靠整页刷新换成新语言
  it('reloads the page after switching to another language', async () => {
    const wrapper = mountSwitcher()

    await choose(wrapper, 'English')

    expect(setLocale).toHaveBeenCalledWith('en')
    expect(reload).toHaveBeenCalledTimes(1)
    expect(setLocale.mock.invocationCallOrder[0]).toBeLessThan(reload.mock.invocationCallOrder[0])
  })

  it('opens a stable locale URL without dropping public page filters or anchors', async () => {
    vi.stubGlobal('location', { pathname: '/model-plaza', search: '?search=gpt&lang=zh', hash: '#results', reload, assign })
    const wrapper = mountSwitcher()
    await choose(wrapper, 'English')
    expect(assign).toHaveBeenCalledWith('/model-plaza?search=gpt#results')
    expect(reload).not.toHaveBeenCalled()
  })

  it('navigates to translated blog slug when localePaths is provided', async () => {
    vi.stubGlobal('location', {
      pathname: '/blog/reduce-claude-code-api-cost-guide-zh',
      search: '?lang=zh',
      hash: '',
      reload,
      assign,
    })
    const wrapper = mount(LocaleSwitcher, {
      props: {
        localePaths: {
          en: '/blog/reduce-claude-code-api-cost-guide',
          zh: '/blog/reduce-claude-code-api-cost-guide-zh?lang=zh',
        },
      },
      global: { stubs: { Icon: true, transition: false } },
    })
    await choose(wrapper, 'English')
    expect(assign).toHaveBeenCalledWith('/blog/reduce-claude-code-api-cost-guide')
    expect(reload).not.toHaveBeenCalled()
  })

  it('does nothing when the current language is chosen again', async () => {
    const wrapper = mountSwitcher()

    await choose(wrapper, '中文')

    expect(setLocale).not.toHaveBeenCalled()
    expect(reload).not.toHaveBeenCalled()
  })
})
