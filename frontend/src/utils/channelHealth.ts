import type { MonitorStatus, UserMonitorView } from '@/api/channelMonitor'

export type OverallStatus = 'operational' | 'degraded' | 'unavailable' | 'unknown'

export function probeHealth(status: unknown): OverallStatus {
  if (status === 'error' || status === 'failed') return 'unavailable'
  return status === 'operational' || status === 'degraded' ? status : 'unknown'
}

// Never infer a complete outage from missing results, or hide a known failure behind missing data.
export function aggregateHealth(states: OverallStatus[]): OverallStatus {
  if (!states.length) return 'unknown'
  if (states.every(state => state === 'unavailable')) return 'unavailable'
  if (states.includes('unavailable') || states.includes('degraded')) return 'degraded'
  return states.includes('unknown') ? 'unknown' : 'operational'
}

export function channelHealth(item: UserMonitorView): OverallStatus {
  if (item.check_mode === 'quota') return probeHealth(item.primary_status)
  return aggregateHealth([
    probeHealth(item.primary_status),
    ...(item.extra_models ?? []).map(model => probeHealth(model.status)),
  ])
}

export function hasItemIssue(item: UserMonitorView): boolean {
  if (item.check_mode === 'quota') return false
  const state = channelHealth(item)
  return state === 'degraded' || state === 'unavailable'
}

export function summarizeChannels(items: UserMonitorView[]) {
  const states = items.filter(item => item.check_mode !== 'quota').map(channelHealth)
  const healthy = states.filter(state => state === 'operational').length
  const unknown = states.filter(state => state === 'unknown').length
  return {
    overall: aggregateHealth(states),
    total: states.length, healthy, unknown,
    issues: states.length - healthy - unknown,
  }
}

// Older servers omit the freshness budget. Never borrow a primary timestamp for an extra model.
export function currentStatus(status: MonitorStatus | '', checkedAt: string | null | undefined,
  validFor: number | undefined, nowMs: number): MonitorStatus | '' {
  if (probeHealth(status) === 'unknown') return ''
  if (validFor === undefined) return status
  const age = nowMs - Date.parse(checkedAt ?? '')
  return age >= 0 && age < validFor * 1000 ? status : ''
}

export function currentChannel(item: UserMonitorView, nowMs: number): UserMonitorView {
  const primary = currentStatus(item.primary_status, item.primary_checked_at, item.valid_for_seconds, nowMs)
  return {
    ...item,
    primary_status: primary,
    primary_latency_ms: primary ? item.primary_latency_ms : null,
    primary_ping_latency_ms: primary ? item.primary_ping_latency_ms : null,
    extra_models: (item.extra_models ?? []).map(model => {
      const status = currentStatus(model.status, model.checked_at, item.valid_for_seconds, nowMs)
      return { ...model, status, latency_ms: status ? model.latency_ms : null }
    }),
  }
}
