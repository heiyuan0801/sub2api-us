import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import AccountActionMenu from '../AccountActionMenu.vue'
import type { Account } from '@/types'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key }),
}))

const oauthAccount = {
  id: 1,
  name: 'test-oauth',
  platform: 'openai',
  type: 'oauth',
  status: 'active',
  rate_limit_reset_at: '2099-01-01T00:00:00Z',
} as Account

const quotaApiKeyAccount = {
  id: 2,
  name: 'test-apikey-quota',
  platform: 'anthropic',
  type: 'apikey',
  status: 'active',
  quota_limit: 100,
} as Account

const getDropdown = () => document.body.querySelector<HTMLElement>('.account-action-menu-dropdown')
const isDropdownVisible = () => Boolean(getDropdown())
const getOptions = () =>
  Array.from(document.body.querySelectorAll<HTMLElement>('.account-action-menu-dropdown [role="menuitem"]'))

enableAutoUnmount(afterEach)

describe('AccountActionMenu Nuxt UI UPopover behavior', () => {
  it('opens the menu when clicking the trigger and stops propagation to parent rows', async () => {
    const rowClick = vi.fn()
    const wrapper = mount(
      {
        components: { AccountActionMenu },
        props: ['account'],
        template: '<div @click="onRowClick"><AccountActionMenu :account="account" /></div>',
        setup() {
          return { onRowClick: rowClick }
        },
      },
      {
        props: { account: oauthAccount },
        attachTo: document.body,
        global: { stubs: { Icon: true, transition: false } },
      }
    )

    expect(isDropdownVisible()).toBe(false)
    await wrapper.get('[data-test="account-action-menu-trigger"]').trigger('click')
    await flushPromises()

    expect(rowClick).not.toHaveBeenCalled()
    expect(isDropdownVisible()).toBe(true)
    expect(getDropdown()!.querySelector('[role="menu"]')).not.toBeNull()
    expect(getOptions().some(el => el.textContent?.includes('admin.accounts.recoverState'))).toBe(true)
  })

  it('shows reset-quota option for quota-capable apikey accounts and emits reset-quota on select', async () => {
    const wrapper = mount(AccountActionMenu, {
      props: { account: quotaApiKeyAccount },
      attachTo: document.body,
      global: { stubs: { Icon: true, transition: false } },
    })

    await wrapper.get('[data-test="account-action-menu-trigger"]').trigger('click')
    await flushPromises()

    const resetQuotaOption = getOptions().find(el => el.textContent?.includes('admin.accounts.resetQuota'))
    expect(resetQuotaOption).toBeDefined()
    resetQuotaOption!.click()
    await flushPromises()

    expect(wrapper.emitted('reset-quota')).toEqual([[quotaApiKeyAccount]])
    expect(wrapper.emitted('close')).toHaveLength(1)
    expect(isDropdownVisible()).toBe(false)
  })

  it('selects an Arco option, emits the action event, and closes the dropdown', async () => {
    const wrapper = mount(AccountActionMenu, {
      props: { account: oauthAccount },
      attachTo: document.body,
      global: { stubs: { Icon: true, transition: false } },
    })

    const trigger = wrapper.get('[data-test="account-action-menu-trigger"]')
    await trigger.trigger('click')
    await flushPromises()
    expect(trigger.attributes('aria-expanded')).toBe('true')

    const recoverOption = getOptions().find(el => el.textContent?.includes('admin.accounts.recoverState'))
    expect(recoverOption).toBeDefined()
    recoverOption!.click()
    await flushPromises()

    expect(wrapper.emitted('recover-state')).toEqual([[oauthAccount]])
    expect(wrapper.emitted('close')).toHaveLength(1)
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(isDropdownVisible()).toBe(false)
  })

  it('closes on Escape and restores focus to the trigger button', async () => {
    const wrapper = mount(AccountActionMenu, {
      props: { account: oauthAccount },
      attachTo: document.body,
      global: { stubs: { Icon: true, transition: false } },
    })

    const trigger = wrapper.get<HTMLButtonElement>('[data-test="account-action-menu-trigger"]')
    await trigger.trigger('click')
    await flushPromises()
    expect(isDropdownVisible()).toBe(true)

    trigger.element.blur()
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()

    expect(wrapper.emitted('close')).toHaveLength(1)
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(isDropdownVisible()).toBe(false)
    expect(document.activeElement).toBe(trigger.element)
  })

  it('closes when clicking outside the dropdown', async () => {
    const wrapper = mount(AccountActionMenu, {
      props: { account: oauthAccount },
      attachTo: document.body,
      global: { stubs: { Icon: true, transition: false } },
    })

    const trigger = wrapper.get('[data-test="account-action-menu-trigger"]')
    await trigger.trigger('click')
    await flushPromises()
    expect(isDropdownVisible()).toBe(true)

    document.body.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }))
    await flushPromises()

    expect(wrapper.emitted('close')).toHaveLength(1)
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(isDropdownVisible()).toBe(false)
  })

  it('supports controlled popupVisible and applies responsive viewport max bounds', async () => {
    const wrapper = mount(AccountActionMenu, {
      props: { account: oauthAccount, popupVisible: true },
      attachTo: document.body,
      global: { stubs: { Icon: true, transition: false } },
    })
    await flushPromises()

    const dropdown = getDropdown()
    expect(isDropdownVisible()).toBe(true)
    const menuList = dropdown!.querySelector<HTMLElement>('[role="menu"]')
    expect(menuList).not.toBeNull()
    expect(menuList!.style.maxWidth).toBe('calc(100vw - 16px)')
    expect(menuList!.style.maxHeight).toBe('min(360px, calc(100vh - 16px))')

    await wrapper.setProps({ popupVisible: false })
    await flushPromises()
    expect(isDropdownVisible()).toBe(false)

    await wrapper.setProps({ popupVisible: true })
    await flushPromises()
    expect(isDropdownVisible()).toBe(true)
  })

  it('exposes menu/menuitem semantics and supports full keyboard navigation and activation', async () => {
    const wrapper = mount(AccountActionMenu, {
      props: { account: oauthAccount },
      attachTo: document.body,
      global: { stubs: { Icon: true, transition: false } },
    })

    const trigger = wrapper.get<HTMLButtonElement>('[data-test="account-action-menu-trigger"]')
    trigger.element.focus()

    // Open with ArrowDown -> focuses first menuitem
    await trigger.trigger('keydown', { key: 'ArrowDown' })
    await flushPromises()

    const menuEl = document.body.querySelector<HTMLElement>('.account-action-menu-dropdown [role="menu"]')
    expect(menuEl).not.toBeNull()
    expect(trigger.attributes('aria-controls')).toBe(menuEl!.id)

    const items = Array.from(menuEl!.querySelectorAll<HTMLElement>('[role="menuitem"]'))
    expect(items.length).toBeGreaterThanOrEqual(4)
    expect(document.activeElement).toBe(items[0])
    expect(items[0].getAttribute('tabindex')).toBe('0')

    // ArrowDown moves to second item (stats), ArrowUp wraps/moves back
    items[0].dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true }))
    await flushPromises()
    expect(document.activeElement).toBe(items[1])
    expect(items[1].getAttribute('tabindex')).toBe('0')

    // Enter activates focused menuitem (stats) and closes
    items[1].dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await flushPromises()
    expect(wrapper.emitted('stats')).toEqual([[oauthAccount]])
    expect(isDropdownVisible()).toBe(false)

    // Reopen with Space -> focuses first item, ArrowUp wraps to last item (recover-state), Space activates it
    trigger.element.focus()
    await trigger.trigger('keydown', { key: ' ' })
    await flushPromises()
    const reopenedItems = Array.from(
      document.body.querySelectorAll<HTMLElement>('.account-action-menu-dropdown [role="menuitem"]')
    )
    expect(document.activeElement).toBe(reopenedItems[0])

    reopenedItems[0].dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowUp', bubbles: true }))
    await flushPromises()
    const lastItem = reopenedItems[reopenedItems.length - 1]
    expect(document.activeElement).toBe(lastItem)
    expect(lastItem.textContent).toContain('admin.accounts.recoverState')

    lastItem.dispatchEvent(new KeyboardEvent('keydown', { key: ' ', bubbles: true }))
    await flushPromises()
    expect(wrapper.emitted('recover-state')).toEqual([[oauthAccount]])
    expect(isDropdownVisible()).toBe(false)

    // Reopen with Enter -> Escape from focused menuitem closes and restores focus to trigger
    trigger.element.focus()
    await trigger.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    const focusedItem = document.activeElement as HTMLElement
    expect(focusedItem.getAttribute('role')).toBe('menuitem')

    focusedItem.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()
    expect(isDropdownVisible()).toBe(false)
    expect(document.activeElement).toBe(trigger.element)
  })
})
