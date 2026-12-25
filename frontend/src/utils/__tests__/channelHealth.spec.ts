import { describe, expect, it } from 'vitest'
import type { UserMonitorView } from '@/api/channelMonitor'
import { aggregateHealth, channelHealth, currentChannel, probeHealth, summarizeChannels, type OverallStatus } from '../channelHealth'

describe('channel monitor availability', () => {
  const cases: [string[], OverallStatus][] = [
    [[], 'unknown'],
    [['', 'unexpected'], 'unknown'],
    [['operational', ''], 'unknown'],
    [['failed', ''], 'degraded'],
    [['degraded'], 'degraded'],
    [['degraded', 'degraded'], 'degraded'],
    [['failed', 'error'], 'unavailable'],
    [['operational', 'error'], 'degraded'],
    [['operational', 'operational'], 'operational'],
  ]
  it.each(cases)('aggregates %j as %s regardless of probe order', (statuses, expected) => {
    const states = statuses.map(probeHealth)
    expect(aggregateHealth(states)).toBe(expected)
    expect(aggregateHealth(states.reverse())).toBe(expected)
  })

  it('ages additional models independently and excludes pure quota checks', () => {
    const item: UserMonitorView = {
      id: 1, name: 'DS', group_name: 'one', provider: 'deepseek', check_mode: 'quota_probe',
      primary_model: 'deepseek-v4.1-flash', primary_status: 'operational', primary_latency_ms: 130,
      primary_ping_latency_ms: 20, primary_checked_at: '2026-12-20T08:02:30Z', valid_for_seconds: 180,
      availability_7d: 100, timeline: [],
      extra_models: [{ model: 'deepseek-v4-pro', status: 'error', latency_ms: 60, checked_at: '2026-12-20T08:00:00Z' }],
    }
    const expiry = Date.parse('2026-12-20T08:03:00Z')
    expect(summarizeChannels([currentChannel(item, expiry - 1), { ...item, id: 2, check_mode: 'quota' }]))
      .toEqual({ total: 1, healthy: 0, issues: 1, unknown: 0, overall: 'degraded' })
    const stale = currentChannel(item, expiry)
    expect(channelHealth(stale)).toBe('unknown')
    expect(stale.primary_status).toBe('operational')
    expect(stale.extra_models[0].latency_ms).toBeNull()
    expect(summarizeChannels([{ ...item, check_mode: 'quota' }]).overall).toBe('unknown')
  })
})
