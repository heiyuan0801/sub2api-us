import { describe, expect, it } from 'vitest'

import { durationSeverity, firstTokenSeverity, formatUsageGenerationSpeed, formatUsageOutputRate } from '../latencyHealth'

describe('latencyHealth', () => {
  it('classifies first-token latency at 10s/30s/60s boundaries', () => {
    expect(firstTokenSeverity(0)).toBe('good')
    expect(firstTokenSeverity(9_999)).toBe('good')
    expect(firstTokenSeverity(10_000)).toBe('warn')
    expect(firstTokenSeverity(29_999)).toBe('warn')
    expect(firstTokenSeverity(30_000)).toBe('slow')
    expect(firstTokenSeverity(59_999)).toBe('slow')
    expect(firstTokenSeverity(60_000)).toBe('critical')
  })

  it('classifies total duration at 1min/3min/5min boundaries', () => {
    expect(durationSeverity(0)).toBe('good')
    expect(durationSeverity(59_999)).toBe('good')
    expect(durationSeverity(60_000)).toBe('warn')
    expect(durationSeverity(179_999)).toBe('warn')
    expect(durationSeverity(180_000)).toBe('slow')
    expect(durationSeverity(299_999)).toBe('slow')
    expect(durationSeverity(300_000)).toBe('critical')
  })
})

describe('formatUsageOutputRate', () => {
  const row = {
    output_tokens: 1000,
    duration_ms: 20_000,
    image_count: 0,
    image_output_tokens: 0,
    billing_mode: 'token',
  }

  it.each(['sync', 'stream', 'ws_v2', 'cyber', undefined] as const)(
    'uses total duration for %s requests', (request_type) => {
      expect(formatUsageOutputRate({ ...row, request_type })).toBe('50.0 tok/s')
    }
  )

  it('rounds to one decimal place', () => {
    expect(formatUsageOutputRate({ ...row, output_tokens: 101, duration_ms: 3000 })).toBe('33.7 tok/s')
  })

  it.each([null, 0, -1, NaN, Infinity])('does not invent a rate for duration %s', (duration_ms) => {
    expect(formatUsageOutputRate({ ...row, duration_ms })).toBe('—')
  })

  it.each([0, -1, NaN, Infinity])('does not invent a rate for output %s', (output_tokens) => {
    expect(formatUsageOutputRate({ ...row, output_tokens })).toBe('—')
  })

  it.each([
    { image_count: 1 },
    { image_output_tokens: 100 },
    { billing_mode: 'image' },
    { request_type: 'live' as const },
    { request_type: 'unknown' as const },
  ])('omits non-text or unknown request rates: %j', (fields) => {
    expect(formatUsageOutputRate({ ...row, ...fields })).toBe('—')
  })
})

describe('formatUsageGenerationSpeed', () => {
  const row = {
    output_tokens: 1000,
    first_token_ms: 8_000,
    duration_ms: 11_590,
    image_count: 0,
    image_output_tokens: 0,
    billing_mode: 'token',
    request_type: 'stream' as const,
  }

  it('computes post-TTFT generation speed in tok/s', () => {
    expect(formatUsageGenerationSpeed(row)).toBe('278.6 tok/s')
  })

  it('supports sub-second fast streaming between 200ms and 1000ms', () => {
    expect(formatUsageGenerationSpeed({ ...row, output_tokens: 120, first_token_ms: 300, duration_ms: 550 })).toBe('480.0 tok/s')
  })

  it.each([
    { first_token_ms: null },
    { first_token_ms: -1 },
    { duration_ms: null },
    { duration_ms: 8_199 }, // <200ms generation window
    { output_tokens: 19 }, // <20 tokens
    { request_type: 'sync' as const },
    { request_type: 'live' as const },
    { request_type: 'unknown' as const },
    { stream: false },
    { image_count: 1 },
    { image_output_tokens: 100 },
    { billing_mode: 'image' },
  ])('returns em-dash for guarded edge case: %j', (fields) => {
    expect(formatUsageGenerationSpeed({ ...row, ...fields })).toBe('—')
  })
})
