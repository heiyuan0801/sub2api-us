import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { defineComponent, h, inject, nextTick, type Ref } from 'vue'
import { portalTargetInjectionKey } from '@nuxt/ui/composables/usePortal'
import BaseDialog from '../BaseDialog.vue'

enableAutoUnmount(afterEach)

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key })
}))

describe('BaseDialog', () => {
  afterEach(() => {
    document.body.innerHTML = ''
    document.body.classList.remove('modal-open')
  })

  it('resets body scroll position when reopened', async () => {
    const wrapper = mount(BaseDialog, {
      attachTo: document.body,
      props: { show: false, title: 'Details' },
      slots: { default: '<div style="height: 2000px">content</div>' },
      global: { stubs: { Icon: true } }
    })

    await wrapper.setProps({ show: true })
    await nextTick()
    const body = document.body.querySelector<HTMLElement>('.base-dialog-body')
    expect(body).not.toBeNull()
    body!.scrollTop = 480

    await wrapper.setProps({ show: false })
    await wrapper.setProps({ show: true })
    await nextTick()

    expect(document.body.querySelector<HTMLElement>('.base-dialog-body')?.scrollTop).toBe(0)
    wrapper.unmount()
  })

  it('orders dialogs by opening time even when teleports mounted in the opposite order', async () => {
    const verification = mount(BaseDialog, { attachTo: document.body, props: { show: false, title: 'Verify' }, slots: { default: '<input aria-label="Code" />' } })
    const original = mount(BaseDialog, { attachTo: document.body, props: { show: true, title: 'Original' }, slots: { default: '<input aria-label="Original input" />' } })
    await flushPromises()
    await verification.setProps({ show: true })
    await flushPromises()
    const overlays = Array.from(document.body.querySelectorAll<HTMLElement>('.modal-overlay'))
    const top = overlays.find(overlay => overlay.textContent?.includes('Verify'))!
    const lower = overlays.find(overlay => overlay.textContent?.includes('Original'))!
    expect(Number(top.style.zIndex)).toBeGreaterThan(Number(lower.style.zIndex))
    expect(top.hasAttribute('inert')).toBe(false)
    expect(lower.hasAttribute('inert')).toBe(true)
    expect(lower.getAttribute('aria-hidden')).toBe('true')
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    expect(verification.emitted('close')).toHaveLength(1)
    expect(original.emitted('close')).toBeUndefined()
    await verification.setProps({ show: false })
    expect(document.body.classList.contains('modal-open')).toBe(true)
    expect(lower.hasAttribute('inert')).toBe(false)
    await original.setProps({ show: false })
    expect(document.body.classList.contains('modal-open')).toBe(false)
  })

  it('preserves panelClass, closeLabel, closeOnEsc alias, and #header slot', async () => {
    const wrapper = mount(BaseDialog, {
      attachTo: document.body,
      props: {
        show: true,
        title: 'Custom',
        panelClass: 'key-editor-dialog',
        closeLabel: 'Dismiss dialog',
        closeOnEsc: false
      },
      slots: {
        header: '<div data-test="custom-header">Custom Header</div>',
        default: '<p>Body</p>'
      }
    })
    await flushPromises()
    const panel = document.body.querySelector<HTMLElement>('.base-dialog-panel')!
    expect(panel.classList).toContain('key-editor-dialog')
    expect(panel.querySelector('[data-test="custom-header"]')?.textContent).toBe('Custom Header')

    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    expect(wrapper.emitted('close')).toBeUndefined()

    await wrapper.setProps({ closeOnEsc: true })
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    expect(wrapper.emitted('close')).toHaveLength(1)

    wrapper.unmount()

    const labeled = mount(BaseDialog, {
      attachTo: document.body,
      props: { show: true, title: 'With label', closeLabel: 'Dismiss dialog' }
    })
    await flushPromises()
    const closeBtn = document.querySelector<HTMLButtonElement>('.base-dialog-header [data-slot="close"]')!
    expect(closeBtn.getAttribute('aria-label')).toBe('Dismiss dialog')
    closeBtn.click()
    expect(labeled.emitted('close')).toHaveLength(1)
  })

  it('lets an open menu or popover inside the dialog take Escape first', async () => {
    const wrapper = mount(BaseDialog, { attachTo: document.body, props: { show: true, title: 'Menu host' }, slots: { default: '<div data-dismissable-layer>menu</div>' } })
    await flushPromises()
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    expect(wrapper.emitted('close')).toBeUndefined()
    document.querySelector('[data-dismissable-layer]')!.remove()
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    expect(wrapper.emitted('close')).toHaveLength(1)
  })

  it('keeps the header close button visible but inert when closeButtonDisabled is set', async () => {
    const wrapper = mount(BaseDialog, {
      attachTo: document.body,
      props: { show: true, title: 'One-time receipt', closeButtonDisabled: true }
    })
    await flushPromises()
    const close = document.querySelector<HTMLButtonElement>('.base-dialog-header [data-slot="close"]')!
    expect(close.disabled).toBe(true)
    close.click()
    expect(wrapper.emitted('close')).toBeUndefined()
  })

  it('makes the overlay the portal target of Nuxt UI popovers opened inside it', async () => {
    let target: Ref<string | HTMLElement | boolean> | undefined
    const Probe = defineComponent({ setup() { target = inject(portalTargetInjectionKey); return () => h('span') } })
    mount(BaseDialog, { attachTo: document.body, props: { show: true, title: 'Host' }, slots: { default: Probe } })
    await flushPromises()
    expect(target?.value).toBe(document.querySelector('.modal-overlay [data-base-dialog-portal]'))
  })

  it('closes from the veil only when closeOnClickOutside is set', async () => {
    const wrapper = mount(BaseDialog, { attachTo: document.body, props: { show: true, title: 'Veil' } })
    await flushPromises()
    const overlay = document.querySelector<HTMLElement>('.modal-overlay')!
    overlay.click()
    document.querySelector<HTMLElement>('.base-dialog-panel')!.click()
    expect(wrapper.emitted('close')).toBeUndefined()

    await wrapper.setProps({ closeOnClickOutside: true })
    document.querySelector<HTMLElement>('.base-dialog-panel')!.click()
    expect(wrapper.emitted('close')).toBeUndefined()
    overlay.click()
    expect(wrapper.emitted('close')).toHaveLength(1)
  })

  it('defaults to sheet mobileVariant and exposes center override plus scrolled header state', async () => {
    const wrapper = mount(BaseDialog, {
      attachTo: document.body,
      props: { show: true, title: 'Mobile Sheet' },
      slots: { default: '<div style="height: 2000px">long</div>' }
    })
    await flushPromises()

    const overlay = document.body.querySelector<HTMLElement>('.modal-overlay')!
    expect(overlay.getAttribute('data-mobile-variant')).toBe('sheet')
    expect(overlay.getAttribute('data-scrolled')).toBeNull()

    const body = document.body.querySelector<HTMLElement>('.base-dialog-body')!
    body.scrollTop = 48
    body.dispatchEvent(new Event('scroll'))
    await flushPromises()
    expect(overlay.getAttribute('data-scrolled')).toBe('true')

    await wrapper.setProps({ mobileVariant: 'center' })
    await flushPromises()
    expect(overlay.getAttribute('data-mobile-variant')).toBe('center')
    wrapper.unmount()
  })

  it('prioritizes [data-autofocus] and first body form input over the header close button', async () => {
    const formDialog = mount(BaseDialog, {
      attachTo: document.body,
      props: { show: true, title: 'Edit' },
      slots: { default: '<input id="first-field" /><button type="button">Action</button>' }
    })
    await flushPromises()
    expect(document.activeElement?.id).toBe('first-field')
    formDialog.unmount()

    const autoFocusDialog = mount(BaseDialog, {
      attachTo: document.body,
      props: { show: true, title: 'Confirm' },
      slots: {
        default: '<input id="hidden-field" style="display: none" /><input id="secondary-field" />',
        footer: '<button id="cancel-btn" data-autofocus>Cancel</button><button id="ok-btn">OK</button>'
      }
    })
    await flushPromises()
    expect(document.activeElement?.id).toBe('cancel-btn')
    autoFocusDialog.unmount()
  })
})
