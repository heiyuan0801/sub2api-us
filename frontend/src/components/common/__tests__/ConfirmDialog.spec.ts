import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import ConfirmDialog from '../ConfirmDialog.vue'
import ConfirmHost from '../ConfirmHost.vue'
import { useConfirmation } from '@/composables/useConfirmation'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

afterEach(() => {
  document.body.innerHTML = ''
  document.body.classList.remove('modal-open')
})
enableAutoUnmount(afterEach)

describe('ConfirmDialog & useConfirmation', () => {
  it('emits confirm and cancel and locks controls while loading', async () => {
    const wrapper = mount(ConfirmDialog, {
      attachTo: document.body,
      props: {
        show: true,
        title: 'Delete key',
        message: 'This action cannot be undone.',
        danger: true,
        loading: true
      }
    })
    await flushPromises()

    const confirmBtn = document.body.querySelector<HTMLButtonElement>('[data-test="confirm-dialog-confirm"]')!
    const cancelBtn = document.body.querySelector<HTMLButtonElement>('[data-test="confirm-dialog-cancel"]')!
    expect(confirmBtn.disabled).toBe(true)
    expect(cancelBtn.disabled).toBe(true)

    await wrapper.setProps({ loading: false })
    await flushPromises()
    confirmBtn.click()
    cancelBtn.click()
    expect(wrapper.emitted('confirm')).toHaveLength(1)
    expect(wrapper.emitted('cancel')).toHaveLength(1)
  })

  it('resolves queued confirmation requests through ConfirmHost', async () => {
    const host = mount(ConfirmHost, { attachTo: document.body })
    await flushPromises()

    const { confirm } = useConfirmation()
    const decision = confirm({ title: 'Revoke', message: 'Revoke token?' })
    await flushPromises()

    const confirmBtn = document.body.querySelector<HTMLButtonElement>('[data-test="confirm-dialog-confirm"]')!
    expect(confirmBtn).not.toBeNull()
    confirmBtn.click()
    expect(await decision).toBe(true)
    host.unmount()
  })
})
