import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import UiDialog from '@/components/common/UiDialog.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

describe('stacked dialogs', () => {
  const dialogs: VueWrapper[] = []

  afterEach(async () => {
    for (const dialog of dialogs.splice(0).reverse()) {
      await dialog.setProps({ show: false })
      dialog.unmount()
    }
  })

  async function pressEscape() {
    document.documentElement.dispatchEvent(new KeyboardEvent('keydown', {
      key: 'Escape',
      bubbles: true,
      cancelable: true
    }))
    await flushPromises()
  }

  it('keeps the parent form open when Escape dismisses the confirmation', async () => {
    const outer = mount(BaseDialog, { attachTo: document.body, props: { show: true, title: 'Edit order' } })
    dialogs.push(outer)
    const confirm = mount(UiDialog, {
      attachTo: document.body,
      props: { show: true, title: 'Confirm changes', closeOnEscape: false }
    })
    dialogs.push(confirm)
    await flushPromises()

    await pressEscape()
    expect(outer.emitted('close')).toBeUndefined()
    expect(confirm.emitted('close')).toBeUndefined()

    await confirm.setProps({ closeOnEscape: true })
    await pressEscape()
    expect(outer.emitted('close')).toBeUndefined()
    expect(confirm.emitted('close')).toHaveLength(1)
  })
})
