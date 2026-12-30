import type { LocationQuery, RouteMeta } from 'vue-router'

/** The global app shell already owns the console frame. */
export const CONSOLE_SHELL_KEY = Symbol('app.console-shell')

export interface ConsoleShellRouteLike {
  path?: string
  query?: LocationQuery | Record<string, unknown>
}

function queryFlagTruthy(value: unknown): boolean {
  if (Array.isArray(value)) return value.some(queryFlagTruthy)
  return value === '1' || value === 'true' || value === true
}

/**
 * Console chrome belongs to authenticated app pages, plus the authenticated
 * embedded Model Plaza view so switching between Console ↔ Model Plaza keeps
 * the sidebar & header mounted without teardown flicker.
 *
 * Standalone/fullscreen authenticated routes in sub2api-us are excluded from
 * the persistent AppLayout host:
 * - `/oauth/mcp/authorize` (OAuth consent screen rendered in AuthLayout)
 * - `/admin/festival/preview` (fullscreen campaign preview)
 * - `/admin/ops` when `?fullscreen=1` (OpsDashboard fullscreen kiosk mode)
 */
export function isConsoleLayoutRoute(
  meta: RouteMeta | null | undefined,
  route?: ConsoleShellRouteLike | null,
  isAuthenticated = false,
): boolean {
  const path = route?.path || ''
  if (path === '/desktop/authorize' || path === '/oauth/authorize' || path === '/oauth/mcp/authorize' || path === '/admin/festival/preview') {
    return false
  }
  if (path === '/admin/ops' && queryFlagTruthy(route?.query?.fullscreen)) {
    return false
  }
  if (meta?.requiresAuth === true) return true
  return isAuthenticated && path === '/model-plaza' && route?.query?.embedded === '1'
}

/**
 * Keying on the matched route pattern rather than fullPath ensures only a
 * different page (not a query/filter change) remounts the active view.
 */
export function consolePageKey(route: { matched?: Array<{ path?: string }>; path?: string }): string {
  return route.matched?.[0]?.path || route.path || '/'
}
