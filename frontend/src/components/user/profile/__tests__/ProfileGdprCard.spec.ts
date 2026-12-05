import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import ProfileGdprCard from '../ProfileGdprCard.vue'

const userApiMock = vi.hoisted(() => ({
  exportGdprData: vi.fn(),
  deleteGdprAccount: vi.fn(),
}))

const appStoreMock = vi.hoisted(() => ({
  showSuccess: vi.fn(),
  showError: vi.fn(),
}))

const authStoreMock = vi.hoisted(() => ({
  logout: vi.fn(),
}))

const routerPushMock = vi.hoisted(() => vi.fn())

vi.mock('@/api/user', () => ({ userAPI: userApiMock }))
vi.mock('@/stores/app', () => ({ useAppStore: () => appStoreMock }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => authStoreMock }))
vi.mock('vue-router', () => ({ useRouter: () => ({ push: routerPushMock }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

enableAutoUnmount(afterEach)

function mountCard(userEmail = 'alice@example.com') {
  return mount(ProfileGdprCard, {
    props: { userEmail },
    global: {
      stubs: {
        BaseDialog: {
          props: ['show', 'title'],
          template: '<div v-if="show"><slot /><slot name="footer" /></div>',
        },
      },
    },
  })
}

describe('ProfileGdprCard', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    userApiMock.exportGdprData.mockResolvedValue(
      new Blob([JSON.stringify({ exported_at: '2026-12-05T00:00:00Z' })], { type: 'application/json' })
    )
    userApiMock.deleteGdprAccount.mockResolvedValue({ deleted: true })
    authStoreMock.logout.mockResolvedValue(undefined)
    routerPushMock.mockResolvedValue(undefined)
    vi.stubGlobal('URL', {
      ...URL,
      createObjectURL: vi.fn().mockReturnValue('blob:gdpr-export'),
      revokeObjectURL: vi.fn(),
    })
  })

  it('exports portable JSON account data on click', async () => {
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    const wrapper = mountCard()

    await wrapper.get('[data-testid="gdpr-export-btn"]').trigger('click')
    await flushPromises()

    expect(userApiMock.exportGdprData).toHaveBeenCalledTimes(1)
    expect(clickSpy).toHaveBeenCalledTimes(1)
    expect(appStoreMock.showSuccess).toHaveBeenCalledWith('profile.gdpr.exportSuccess')
    clickSpy.mockRestore()
  })

  it('requires exact email confirmation and logs out after deleting account', async () => {
    const wrapper = mountCard('alice@example.com')
    await wrapper.get('[data-testid="gdpr-open-delete-btn"]').trigger('click')

    const confirmBtn = wrapper.get('[data-testid="gdpr-confirm-delete-btn"]')
    expect((confirmBtn.element as HTMLButtonElement).disabled).toBe(true)

    await wrapper.get('[data-testid="gdpr-confirm-email-input"]').setValue('wrong@example.com')
    expect((confirmBtn.element as HTMLButtonElement).disabled).toBe(true)

    await wrapper.get('[data-testid="gdpr-confirm-email-input"]').setValue('ALICE@example.com')
    await wrapper.get('[data-testid="gdpr-confirm-password-input"]').setValue('secret123')
    expect((confirmBtn.element as HTMLButtonElement).disabled).toBe(false)

    await confirmBtn.trigger('click')
    await flushPromises()

    expect(userApiMock.deleteGdprAccount).toHaveBeenCalledWith({
      confirm_email: 'ALICE@example.com',
      password: 'secret123',
    })
    expect(authStoreMock.logout).toHaveBeenCalledTimes(1)
    expect(routerPushMock).toHaveBeenCalledWith('/login')
  })

  it('surfaces clear error messages for admin delete forbidden and active team ownership', async () => {
    const wrapper = mountCard('admin@example.com')
    await wrapper.get('[data-testid="gdpr-open-delete-btn"]').trigger('click')
    await wrapper.get('[data-testid="gdpr-confirm-email-input"]').setValue('admin@example.com')

    userApiMock.deleteGdprAccount.mockRejectedValueOnce({ reason: 'ADMIN_ACCOUNT_DELETE_FORBIDDEN' })
    await wrapper.get('[data-testid="gdpr-confirm-delete-btn"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="gdpr-delete-error"]').text()).toBe('profile.gdpr.adminForbidden')

    userApiMock.deleteGdprAccount.mockRejectedValueOnce({ reason: 'TEAM_OWNERSHIP_ACTIVE' })
    await wrapper.get('[data-testid="gdpr-confirm-delete-btn"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="gdpr-delete-error"]').text()).toBe('profile.gdpr.teamOwnershipActive')
    expect(authStoreMock.logout).not.toHaveBeenCalled()
  })
})
