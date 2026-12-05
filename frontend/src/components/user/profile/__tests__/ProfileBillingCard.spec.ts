import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import ProfileBillingCard from '../ProfileBillingCard.vue'

const userApiMock = vi.hoisted(() => ({
  getBillingProfile: vi.fn(),
  updateBillingProfile: vi.fn(),
}))

const appStoreMock = vi.hoisted(() => ({
  showSuccess: vi.fn(),
  showError: vi.fn(),
}))

vi.mock('@/api/user', () => ({ userAPI: userApiMock }))
vi.mock('@/stores/app', () => ({ useAppStore: () => appStoreMock }))
vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key }),
}))

describe('ProfileBillingCard', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    userApiMock.getBillingProfile.mockResolvedValue({
      billing_name: 'Acme Inc.',
      billing_address: '548 Market St',
      billing_country: 'United States',
      billing_tax_id: 'EIN-123',
    })
    userApiMock.updateBillingProfile.mockImplementation(async (payload) => payload)
  })

  it('loads and saves user billing profile', async () => {
    const wrapper = mount(ProfileBillingCard)
    await flushPromises()

    expect(userApiMock.getBillingProfile).toHaveBeenCalledTimes(1)
    expect((wrapper.get('#billing-name').element as HTMLInputElement).value).toBe('Acme Inc.')
    expect((wrapper.get('#billing-country').element as HTMLInputElement).value).toBe('United States')
    expect((wrapper.get('#billing-tax-id').element as HTMLInputElement).value).toBe('EIN-123')
    expect((wrapper.get('#billing-address').element as HTMLTextAreaElement).value).toBe('548 Market St')

    await wrapper.get('#billing-name').setValue('  Beta Labs LLC  ')
    await wrapper.get('#billing-tax-id').setValue('EU999888')
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()

    expect(userApiMock.updateBillingProfile).toHaveBeenCalledWith({
      billing_name: 'Beta Labs LLC',
      billing_address: '548 Market St',
      billing_country: 'United States',
      billing_tax_id: 'EU999888',
    })
    expect(appStoreMock.showSuccess).toHaveBeenCalledWith('profile.billing.saveSuccess')
    wrapper.unmount()
  })
})
