import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import LocaleSwitcher from '../LocaleSwitcher.vue'

const { setLocale } = vi.hoisted(() => ({ setLocale: vi.fn() }))

vi.mock('@/i18n', () => ({
  setLocale,
  availableLocales: [
    { code: 'en', tag: 'en', name: 'English', flag: '🇺🇸' },
    { code: 'zh', tag: 'zh-Hans', name: '中文', flag: '🇨🇳' },
    { code: 'ja', tag: 'ja', name: '日本語', flag: '🇯🇵' },
  ]
}))

vi.mock('vue-i18n', () => ({ useI18n: () => ({ locale: { value: 'zh' }, t: (key: string) => key }) }))

const reload = vi.fn()
const assign = vi.fn()

const mountSwitcher = () =>
  mount(LocaleSwitcher, { global: { stubs: { Icon: true, transition: false } } })

const choose = async (wrapper: ReturnType<typeof mountSwitcher>, name: string) => {
  await wrapper.get('button').trigger('click')
  const option = wrapper.findAll('a[role="menuitem"]').find((link) => link.text().includes(name))
  await option!.trigger('click', { button: 0 })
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

  it('renders real clickable <a href> links with hreflang and lang for every language on public routes', async () => {
    vi.stubGlobal('location', { pathname: '/model-plaza', search: '?search=gpt&lang=zh', hash: '#results', reload, assign })
    const wrapper = mountSwitcher()

    const links = wrapper.findAll('a[role="menuitem"]')
    expect(links).toHaveLength(3)
    expect(links[0].attributes('href')).toBe('/model-plaza?search=gpt#results')
    expect(links[0].attributes('hreflang')).toBe('en')
    expect(links[0].attributes('lang')).toBe('en')

    expect(links[1].attributes('href')).toBe('/model-plaza?search=gpt&lang=zh#results')
    expect(links[1].attributes('hreflang')).toBe('zh-Hans')
    expect(links[1].attributes('aria-current')).toBe('true')

    expect(links[2].attributes('href')).toBe('/model-plaza?search=gpt&lang=ja#results')
    expect(links[2].attributes('hreflang')).toBe('ja')
    expect(links[2].attributes('lang')).toBe('ja')
  })

  it('links directly to translated blog slugs via <a href> when localePaths is provided', () => {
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

    const enLink = wrapper.findAll('a[role="menuitem"]').find((link) => link.text().includes('English'))
    expect(enLink?.attributes('href')).toBe('/blog/reduce-claude-code-api-cost-guide')
  })

  it('lets modified clicks (Cmd/Ctrl/Shift/Alt/middle-click) follow <a href> natively without preventDefault', async () => {
    vi.stubGlobal('location', { pathname: '/home', search: '?lang=zh', hash: '', reload, assign })
    const wrapper = mountSwitcher()
    await wrapper.get('button').trigger('click')
    const enLink = wrapper.findAll('a[role="menuitem"]').find((link) => link.text().includes('English'))!

    // Observe event after component handler without triggering jsdom's unimplemented navigation warning.
    const observedDefaultPrevented: boolean[] = []
    wrapper.element.addEventListener('click', (e) => {
      observedDefaultPrevented.push(e.defaultPrevented)
      e.preventDefault()
    })

    for (const init of [
      { button: 0, metaKey: true },
      { button: 0, ctrlKey: true },
      { button: 0, shiftKey: true },
      { button: 0, altKey: true },
      { button: 1 },
    ]) {
      const event = new MouseEvent('click', { bubbles: true, cancelable: true, ...init })
      enLink.element.dispatchEvent(event)
      await flushPromises()
    }

    expect(observedDefaultPrevented).toEqual([false, false, false, false, false])
    expect(setLocale).not.toHaveBeenCalled()
    expect(assign).not.toHaveBeenCalled()
    expect(reload).not.toHaveBeenCalled()
  })
})
