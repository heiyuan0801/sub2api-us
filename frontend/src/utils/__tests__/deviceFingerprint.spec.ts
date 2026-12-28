import { beforeEach, describe, expect, it } from 'vitest'
import {
  __resetDeviceSignalsCacheForTest,
  collectHardwareFingerprint,
  getCachedDeviceFingerprint,
  getOrCreateDeviceId,
  warmDeviceSignals
} from '../deviceFingerprint'

describe('deviceFingerprint', () => {
  beforeEach(() => {
    __resetDeviceSignalsCacheForTest()
    localStorage.clear()
    document.cookie = 'sub2api_device_id=; Path=/; Max-Age=0'
    document.cookie = 'sub2api_device_fp=; Path=/; Max-Age=0'
  })

  it('persists a stable device ID across localStorage and cookies', () => {
    const first = getOrCreateDeviceId()
    expect(first.length).toBeGreaterThanOrEqual(8)
    expect(localStorage.getItem('festival-device')).toBe(first)
    expect(document.cookie).toContain(`sub2api_device_id=${encodeURIComponent(first)}`)

    __resetDeviceSignalsCacheForTest()
    expect(getOrCreateDeviceId()).toBe(first)
  })

  it('produces a deterministic 64-char hex hardware fingerprint and writes cookie', async () => {
    const fp1 = await collectHardwareFingerprint()
    expect(fp1).toMatch(/^[0-9a-f]{64}$/)
    expect(getCachedDeviceFingerprint()).toBe(fp1)
    expect(document.cookie).toContain(`sub2api_device_fp=${fp1}`)

    __resetDeviceSignalsCacheForTest()
    const fp2 = await collectHardwareFingerprint()
    expect(fp2).toBe(fp1)
  })

  it('warmDeviceSignals populates both device ID and fingerprint safely', async () => {
    await warmDeviceSignals()
    expect(getOrCreateDeviceId().length).toBeGreaterThanOrEqual(8)
    expect(getCachedDeviceFingerprint()).toMatch(/^[0-9a-f]{64}$/)
  })
})
