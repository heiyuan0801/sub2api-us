import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import AccountActionMenu from '../AccountActionMenu.vue'
import type { Account } from '@/types'

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key,
    }),
  }
})

function makeAccount(overrides: Partial<Account>): Account {
  return {
    id: 1,
    name: 'test-account',
    platform: 'openai',
    type: 'oauth',
    proxy_id: null,
    concurrency: 3,
    priority: 50,
    status: 'active',
    error_message: null,
    last_used_at: null,
    expires_at: null,
    auto_pause_on_expired: false,
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    schedulable: true,
    rate_limited_at: null,
    rate_limit_reset_at: null,
    overload_until: null,
    temp_unschedulable_until: null,
    temp_unschedulable_reason: null,
    session_window_start: null,
    session_window_end: null,
    session_window_status: null,
    ...overrides,
  }
}

const getMenuText = () => document.body.querySelector('.account-action-menu-dropdown')?.textContent ?? ''
const getMenuOptions = () => Array.from(document.body.querySelectorAll<HTMLElement>('.account-action-menu-dropdown [role="menuitem"]'))

enableAutoUnmount(afterEach)

async function mountOpenMenu(account: Account) {
  const wrapper = mount(AccountActionMenu, {
    props: { popupVisible: true, account },
    attachTo: document.body,
    global: { stubs: { Icon: true } },
  })
  await flushPromises()
  return wrapper
}

describe('AccountActionMenu — spark shadow 与权限菜单项可见性', () => {
  it('普通账号显示「复制账号」按钮', async () => {
    const account = makeAccount({ platform: 'anthropic', type: 'apikey', parent_account_id: null })
    await mountOpenMenu(account)
    expect(getMenuText()).toContain('admin.accounts.duplicateAccount')
  })

  it('影子账号隐藏「复制账号」按钮', async () => {
    const account = makeAccount({ platform: 'openai', type: 'oauth', parent_account_id: 42 })
    await mountOpenMenu(account)
    expect(getMenuText()).not.toContain('admin.accounts.duplicateAccount')
  })

  it.each(['oauth', 'setup-token'] as const)('%s 账号隐藏「复制账号」按钮，避免共享可轮换令牌', async (type) => {
    const account = makeAccount({ platform: 'openai', type, parent_account_id: null })
    await mountOpenMenu(account)
    expect(getMenuText()).not.toContain('admin.accounts.duplicateAccount')
  })

  it('点击「复制账号」触发 duplicate 事件并携带 account', async () => {
    const account = makeAccount({ platform: 'anthropic', type: 'apikey', parent_account_id: null })
    const wrapper = await mountOpenMenu(account)

    const duplicateOpt = getMenuOptions().find(el => el.textContent?.includes('admin.accounts.duplicateAccount'))
    expect(duplicateOpt).toBeDefined()

    duplicateOpt!.click()
    await flushPromises()

    const emitted = wrapper.emitted('duplicate')
    expect(emitted).toBeTruthy()
    expect(emitted![0][0]).toMatchObject({ id: account.id, name: account.name })
  })

  it('OpenAI OAuth 母账号（无 parent_account_id）显示「创建 spark 影子」按钮', async () => {
    const account = makeAccount({ platform: 'openai', type: 'oauth', parent_account_id: null })
    await mountOpenMenu(account)
    expect(getMenuText()).toContain('admin.accounts.createSparkShadow')
  })

  it('影子账号（parent_account_id 非 null）隐藏「创建 spark 影子」按钮', async () => {
    const account = makeAccount({ platform: 'openai', type: 'oauth', parent_account_id: 42 })
    await mountOpenMenu(account)
    expect(getMenuText()).not.toContain('admin.accounts.createSparkShadow')
  })

  it('非 OpenAI 账号隐藏「创建 spark 影子」按钮', async () => {
    const account = makeAccount({ platform: 'antigravity', type: 'oauth', parent_account_id: null })
    await mountOpenMenu(account)
    expect(getMenuText()).not.toContain('admin.accounts.createSparkShadow')
  })

  it('影子账号隐藏凭据/隐私类操作(重授权/刷新token/隐私)— 外审 G4', async () => {
    const account = makeAccount({ platform: 'openai', type: 'oauth', parent_account_id: 42 })
    await mountOpenMenu(account)
    const body = getMenuText()
    expect(body).not.toContain('admin.accounts.reAuthorize')
    expect(body).not.toContain('admin.accounts.refreshToken')
    expect(body).not.toContain('admin.accounts.setPrivacy')
  })

  it('普通 OpenAI OAuth 母账号仍显示凭据/隐私类操作', async () => {
    const account = makeAccount({ platform: 'openai', type: 'oauth', parent_account_id: null })
    await mountOpenMenu(account)
    const body = getMenuText()
    expect(body).toContain('admin.accounts.reAuthorize')
    expect(body).toContain('admin.accounts.refreshToken')
    expect(body).toContain('admin.accounts.setPrivacy')
  })

  it('点击按钮触发 create-spark-shadow 事件并携带 account', async () => {
    const account = makeAccount({ platform: 'openai', type: 'oauth', parent_account_id: null })
    const wrapper = await mountOpenMenu(account)

    const sparkOpt = getMenuOptions().find(el => el.textContent?.includes('admin.accounts.createSparkShadow'))
    expect(sparkOpt).toBeDefined()

    sparkOpt!.click()
    await flushPromises()

    const emitted = wrapper.emitted('create-spark-shadow')
    expect(emitted).toBeTruthy()
    expect(emitted![0][0]).toMatchObject({ id: account.id, platform: 'openai' })
  })
})
