import { describe, expect, it } from 'vitest'

import {
  getExpirationDateRelation,
  getRemainingExpiryDuration,
  getRollingWindowResetAt,
  hasAnySubscriptionLimit,
  hasRollingWindowLimit
} from '../subscriptionQuota'

describe('subscription expiry timing', () => {
  it('uses local calendar dates for today and tomorrow', () => {
    const now = new Date(2026, 2, 7, 23, 30)

    expect(getExpirationDateRelation(new Date(2026, 2, 7, 23, 45), now)).toBe('today')
    expect(getExpirationDateRelation(new Date(2026, 2, 8, 3, 30), now)).toBe('tomorrow')
  })

  it('treats the exact expiry instant and elapsed expiries as expired', () => {
    const now = new Date(2026, 6, 30, 9, 0)

    expect(getExpirationDateRelation(now, now)).toBe('expired')
    expect(getRemainingExpiryDuration(now, now)).toBeNull()
    expect(getExpirationDateRelation(new Date(2026, 6, 30, 8, 59), now)).toBe('expired')
    expect(getRemainingExpiryDuration(new Date(2026, 6, 30, 8, 59), now)).toBeNull()
  })

  it('rejects invalid target and current dates', () => {
    const invalid = new Date('invalid')
    const valid = new Date(2026, 6, 30, 9, 0)

    expect(getExpirationDateRelation(invalid, valid)).toBeNull()
    expect(getExpirationDateRelation(valid, invalid)).toBeNull()
    expect(getRemainingExpiryDuration(invalid, valid)).toBeNull()
    expect(getRemainingExpiryDuration(valid, invalid)).toBeNull()
  })

  it('returns rounded-up hours and minutes for an expiry under 24 hours away', () => {
    const now = new Date(2026, 6, 30, 9, 0)

    expect(getRemainingExpiryDuration(new Date(2026, 6, 31, 8, 30), now)).toEqual({
      unit: 'hoursMinutes',
      hours: 23,
      minutes: 30
    })
    expect(getRemainingExpiryDuration(new Date(now.getTime() + 1), now)).toEqual({
      unit: 'hoursMinutes',
      hours: 0,
      minutes: 1
    })
    expect(getRemainingExpiryDuration(new Date(now.getTime() + 23 * 60 * 60 * 1000 + 1), now)).toEqual({
      unit: 'hoursMinutes',
      hours: 23,
      minutes: 1
    })
  })

  it('preserves rounded-up day display from 24 hours onward', () => {
    const now = new Date(2026, 6, 30, 9, 0)

    expect(getRemainingExpiryDuration(new Date(now.getTime() + 24 * 60 * 60 * 1000), now)).toEqual({
      unit: 'days',
      days: 1
    })
    expect(getRemainingExpiryDuration(new Date(now.getTime() + 24 * 60 * 60 * 1000 + 1), now)).toEqual({
      unit: 'days',
      days: 2
    })
  })
})

describe('rolling window quota helpers', () => {
  it('detects rolling window limits only when both window_hours and window_limit_usd are positive', () => {
    expect(hasRollingWindowLimit({ window_hours: 5, window_limit_usd: 2 })).toBe(true)
    expect(hasRollingWindowLimit({ window_hours: 0, window_limit_usd: 2 })).toBe(false)
    expect(hasRollingWindowLimit({ window_hours: 5, window_limit_usd: null })).toBe(false)
    expect(hasRollingWindowLimit({ window_hours: 5, window_limit_usd: 0 })).toBe(false)
    expect(hasRollingWindowLimit(null)).toBe(false)
  })

  it('includes rolling window limit when checking whether any subscription limit is configured', () => {
    expect(hasAnySubscriptionLimit({ window_hours: 5, window_limit_usd: 2, daily_limit_usd: null })).toBe(true)
    expect(hasAnySubscriptionLimit({ window_hours: 0, window_limit_usd: null, daily_limit_usd: null })).toBe(false)
    expect(hasAnySubscriptionLimit({ window_hours: 0, daily_limit_usd: 10 })).toBe(true)
  })

  it('computes rolling window reset time and caps it at subscription expiration', () => {
    const start = '2026-07-01T10:00:00.000Z'
    expect(getRollingWindowResetAt(start, 5)?.toISOString()).toBe('2026-07-01T15:00:00.000Z')
    expect(getRollingWindowResetAt(start, 5, '2026-07-01T13:00:00.000Z')?.toISOString()).toBe('2026-07-01T13:00:00.000Z')
    expect(getRollingWindowResetAt(start, 5, '2026-07-02T00:00:00.000Z')?.toISOString()).toBe('2026-07-01T15:00:00.000Z')
    expect(getRollingWindowResetAt(null, 5)).toBeNull()
    expect(getRollingWindowResetAt(start, 0)).toBeNull()
  })
})
