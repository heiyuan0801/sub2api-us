import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { defineComponent, reactive, ref } from 'vue'
import PartnersView from '../PartnersView.vue'

const mockRoute = reactive<{ query: Record<string, string>; fullPath: string }>({
  query: {},
  fullPath: '/partners',
})

const authState = reactive({ isAuthenticated: false })

const appSettings = reactive({
  site_name: 'OpenMo',
  support_email: 'support@openmo.dev',
  contact_info: 'support@openmo.dev',
  support_discord_url: '',
  doc_url: '',
  model_plaza_require_auth: false,
})

const copyToClipboard = vi.fn().mockResolvedValue(true)

vi.mock('vue-router', () => ({
  useRoute: () => mockRoute,
  RouterLink: defineComponent({
    name: 'RouterLink',
    props: { to: { type: [String, Object], required: true } },
    template: '<a :data-to="typeof to === \'string\' ? to : JSON.stringify(to)"><slot /></a>',
  }),
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) =>
        key === 'publicPortal.partners.ticketSubject' ? '代理商合作申请' : key,
      locale: ref('zh'),
    }),
  }
})

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({
    copied: ref(false),
    copyToClipboard,
  }),
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => authState,
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    cachedPublicSettings: appSettings,
    publicSettingsLoaded: true,
    siteName: 'OpenMo',
    siteLogo: '',
    docUrl: '',
    backendModeEnabled: false,
    fetchPublicSettings: vi.fn(),
  }),
}))

enableAutoUnmount(afterEach)

describe('PartnersView', () => {
  beforeEach(() => {
    mockRoute.query = {}
    authState.isAuthenticated = false
    appSettings.support_email = 'support@openmo.dev'
    copyToClipboard.mockClear()
  })

  it('links unauthenticated visitors through login redirect with prefilled partner ticket subject', async () => {
    const wrapper = mount(PartnersView, {
      global: {
        stubs: { PublicSiteHeader: true, PublicSiteFooter: true, UBadge: true, UIcon: true },
      },
    })
    await flushPromises()

    const cta = wrapper.get('[data-testid="partners-apply-ticket-cta"]')
    expect(cta.attributes('data-to')).toBe(
      JSON.stringify({
        path: '/login',
        query: { redirect: `/tickets?subject=${encodeURIComponent('代理商合作申请')}` },
      })
    )

    const emailCta = wrapper.get('[data-testid="partners-apply-email-cta"]')
    expect(emailCta.attributes('href')).toContain('mailto:support@openmo.dev?subject=')
  })

  it('links authenticated users directly to /tickets with subject prefill and supports copy actions', async () => {
    authState.isAuthenticated = true
    const wrapper = mount(PartnersView, {
      global: {
        stubs: { PublicSiteHeader: true, PublicSiteFooter: true, UBadge: true, UIcon: true },
      },
    })
    await flushPromises()

    const cta = wrapper.get('[data-testid="partners-bottom-ticket-cta"]')
    expect(cta.attributes('data-to')).toBe(
      JSON.stringify({
        path: '/tickets',
        query: { subject: '代理商合作申请' },
      })
    )

    await wrapper.get('[data-testid="partners-copy-email"]').trigger('click')
    expect(copyToClipboard).toHaveBeenCalledWith('support@openmo.dev')

    await wrapper.get('[data-testid="partners-copy-template"]').trigger('click')
    expect(copyToClipboard).toHaveBeenCalledWith(expect.stringContaining('代理商合作申请 (OpenMo)'))
  })
})
