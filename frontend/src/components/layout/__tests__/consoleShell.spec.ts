import { describe, expect, it } from 'vitest'
import { consolePageKey, isConsoleLayoutRoute } from '@/utils/consoleShell'

describe('consoleShell route host matching', () => {
  it('enables the persistent console shell for authenticated routes', () => {
    expect(isConsoleLayoutRoute({ requiresAuth: true }, { path: '/dashboard' }, true)).toBe(true)
    expect(isConsoleLayoutRoute({ requiresAuth: true }, { path: '/admin/accounts' }, true)).toBe(true)
    expect(isConsoleLayoutRoute({ requiresAuth: true }, { path: '/admin/ops', query: {} }, true)).toBe(true)
  })

  it('enables the console shell for authenticated embedded Model Plaza', () => {
    expect(
      isConsoleLayoutRoute({ requiresAuth: false }, { path: '/model-plaza', query: { embedded: '1' } }, true)
    ).toBe(true)
    expect(
      isConsoleLayoutRoute({ requiresAuth: false }, { path: '/model-plaza', query: { embedded: '1' } }, false)
    ).toBe(false)
    expect(
      isConsoleLayoutRoute({ requiresAuth: false }, { path: '/model-plaza', query: {} }, true)
    ).toBe(false)
  })

  it('excludes standalone/fullscreen sub2api-us authenticated routes from AppLayout host', () => {
    expect(isConsoleLayoutRoute({ requiresAuth: true }, { path: '/desktop/authorize' }, true)).toBe(false)
    expect(isConsoleLayoutRoute({ requiresAuth: true }, { path: '/oauth/authorize' }, true)).toBe(false)
    expect(isConsoleLayoutRoute({ requiresAuth: true }, { path: '/oauth/mcp/authorize' }, true)).toBe(false)
    expect(isConsoleLayoutRoute({ requiresAuth: true }, { path: '/admin/festival/preview' }, true)).toBe(false)
    expect(
      isConsoleLayoutRoute({ requiresAuth: true }, { path: '/admin/ops', query: { fullscreen: '1' } }, true)
    ).toBe(false)
    expect(
      isConsoleLayoutRoute({ requiresAuth: true }, { path: '/admin/ops', query: { fullscreen: 'true' } }, true)
    ).toBe(false)
  })

  it('keys transitions by matched route pattern instead of fullPath', () => {
    expect(consolePageKey({ matched: [{ path: '/admin/users' }], path: '/admin/users' })).toBe('/admin/users')
    expect(consolePageKey({ path: '/dashboard' })).toBe('/dashboard')
  })
})
