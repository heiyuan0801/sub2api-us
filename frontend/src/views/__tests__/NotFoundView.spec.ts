import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import en from '@/i18n/locales/en'
import zh from '@/i18n/locales/zh'
import zhTW from '@/i18n/locales/zh-TW'
import ja from '@/i18n/locales/ja'
import ko from '@/i18n/locales/ko'
import es from '@/i18n/locales/es'
import fr from '@/i18n/locales/fr'
import de from '@/i18n/locales/de'
import ptBR from '@/i18n/locales/pt-BR'

const mocks = vi.hoisted(() => ({
  isAuthenticated: false,
  locale: 'en',
  routerBack: vi.fn(),
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({
    isAuthenticated: mocks.isAuthenticated,
  }),
}))

vi.mock('vue-router', () => ({
  RouterLink: {
    props: ['to'],
    template: '<a :href="typeof to === \'string\' ? to : to.path"><slot /></a>',
  },
  useRouter: () => ({
    back: mocks.routerBack,
  }),
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    locale: { get value() { return mocks.locale } },
    t: (key: string) => key,
  }),
}))

import NotFoundView from '../NotFoundView.vue'

describe('NotFoundView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mocks.isAuthenticated = false
    mocks.locale = 'en'
  })

  it('links unauthenticated visitors to /home and /support without dead # links', () => {
    const wrapper = mount(NotFoundView, {
      global: { stubs: { Icon: true } },
    })

    expect(wrapper.find('a[href="#"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="not-found-primary-link"]').attributes('href')).toBe('/home')
    expect(wrapper.get('[data-testid="not-found-primary-link"]').text()).toContain('errors.goToHome')
    expect(wrapper.get('[data-testid="not-found-support-link"]').attributes('href')).toBe('/support')
    expect(wrapper.get('[data-testid="not-found-support-link"]').text()).toContain('errors.contactSupport')
    expect(wrapper.text()).toContain('errors.pageNotFound')
    expect(wrapper.text()).toContain('errors.pageNotFoundDescription')
    expect(wrapper.text()).toContain('errors.needHelp')
    wrapper.unmount()
  })

  it('preserves locale query parameter on /home and /support links for non-default locales', () => {
    mocks.locale = 'ja'
    const wrapper = mount(NotFoundView, {
      global: { stubs: { Icon: true } },
    })

    expect(wrapper.get('[data-testid="not-found-primary-link"]').attributes('href')).toBe('/home?lang=ja')
    expect(wrapper.get('[data-testid="not-found-support-link"]').attributes('href')).toBe('/support?lang=ja')
    wrapper.unmount()
  })

  it('links authenticated users to /dashboard and supports router.back()', async () => {
    mocks.isAuthenticated = true
    const wrapper = mount(NotFoundView, {
      global: { stubs: { Icon: true } },
    })

    expect(wrapper.get('[data-testid="not-found-primary-link"]').attributes('href')).toBe('/dashboard')
    expect(wrapper.get('[data-testid="not-found-primary-link"]').text()).toContain('errors.goToDashboard')
    await wrapper.get('[data-testid="not-found-back-btn"]').trigger('click')
    expect(mocks.routerBack).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('ships complete 404 error copy and all 11 SEO page metadata keys across all 9 locales', () => {
    const locales: Record<string, any> = { en, zh, 'zh-TW': zhTW, ja, ko, es, fr, de, 'pt-BR': ptBR }
    const requiredErrorKeys = [
      'pageNotFound',
      'pageNotFoundDescription',
      'goBack',
      'goToDashboard',
      'goToHome',
      'needHelp',
      'contactSupport',
    ]
    const requiredSeoPages = [
      'home',
      'market',
      'docs',
      'quickstart',
      'status',
      'support',
      'terms',
      'privacy',
      'refundPolicy',
      'tokushoho',
    ]

    for (const [code, messages] of Object.entries(locales)) {
      for (const key of requiredErrorKeys) {
        expect(typeof messages.errors?.[key], `${code}.errors.${key}`).toBe('string')
        expect(messages.errors[key].trim().length, `${code}.errors.${key} non-empty`).toBeGreaterThan(0)
      }
      for (const page of requiredSeoPages) {
        expect(typeof messages.seo?.[page]?.title, `${code}.seo.${page}.title`).toBe('string')
        expect(messages.seo[page].title.trim().length, `${code}.seo.${page}.title non-empty`).toBeGreaterThan(0)
        expect(typeof messages.seo?.[page]?.description, `${code}.seo.${page}.description`).toBe('string')
        expect(messages.seo[page].description.trim().length, `${code}.seo.${page}.description non-empty`).toBeGreaterThan(0)
      }
      expect(typeof messages.blog?.title, `${code}.blog.title`).toBe('string')
      expect(messages.blog.title.trim().length, `${code}.blog.title non-empty`).toBeGreaterThan(0)
      expect(typeof messages.blog?.description, `${code}.blog.description`).toBe('string')
      expect(messages.blog.description.trim().length, `${code}.blog.description non-empty`).toBeGreaterThan(0)
    }
  })
})
