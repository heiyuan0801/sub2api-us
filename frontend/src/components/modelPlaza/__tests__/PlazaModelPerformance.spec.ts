import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import PlazaModelPerformance from '../PlazaModelPerformance.vue'
import type { PlazaPerformanceResponse } from '@/api/modelPlaza'

const mockGetModelPlazaPerformance = vi.fn()

vi.mock('@/api/modelPlaza', () => ({
  getModelPlazaPerformance: (...args: unknown[]) => mockGetModelPlazaPerformance(...args),
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key,
      locale: ref('zh'),
    }),
  }
})

function mountPerformance(model: string, platform: string) {
  return mount(PlazaModelPerformance, {
    props: { model, platform },
    global: {
      stubs: {
        UTabs: true,
        USwitch: true,
        UButton: true,
        UAlert: true,
        UIcon: true,
        Icon: true,
        Select: true,
        PlazaPerformanceChart: {
          name: 'PlazaPerformanceChart',
          props: ['trend', 'metric', 'range', 'loading'],
          template: '<div data-testid="chart" :data-metric="metric">{{ trend.length }}</div>',
        },
      },
    },
  })
}

describe('PlazaModelPerformance', () => {
  beforeEach(() => {
    mockGetModelPlazaPerformance.mockReset()
  })

  it('switches latency trend chart to E2E latency and hides empty TPS KPI for video models', async () => {
    const response: PlazaPerformanceResponse = {
      range: '24h',
      bucket_seconds: 3600,
      summary: {
        tps: null,
        avg_ttft_ms: null,
        avg_latency_ms: 38500,
        success_rate: 0.98,
        failures: null,
        incident_count: 0,
      },
      groups: [
        {
          id: 901,
          name: 'AI 视频',
          metrics: {
            tps: null,
            avg_ttft_ms: null,
            avg_latency_ms: 38500,
            success_rate: 0.98,
            failures: null,
            incident_count: 0,
          },
          buckets: [
            { bucket_start: '2027-01-02T10:00:00Z', success_rate: 0.98, failures: null, abnormal: false },
          ],
        },
      ],
      trend: [
        {
          bucket_start: '2027-01-02T10:00:00Z',
          avg_ttft_ms: null,
          avg_latency_ms: 38500,
          ttft_status: 'unknown',
          success_rate: 0.98,
          failures: null,
          abnormal: false,
        },
      ],
    }
    mockGetModelPlazaPerformance.mockResolvedValue(response)

    const wrapper = mountPerformance('seedance2.6', 'video')
    await flushPromises()

    expect(wrapper.find('[data-testid="performance-kpi-tps"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('38.50 s')
    expect(wrapper.text()).toContain('98.00%')
    expect(wrapper.text()).toContain('publicSite.performance.e2eLatencyDescription')

    const charts = wrapper.findAll('[data-testid="chart"]')
    expect(charts).toHaveLength(2)
    expect(charts[0].attributes('data-metric')).toBe('latency')
    expect(charts[1].attributes('data-metric')).toBe('availability')
  })

  it('keeps TTFT chart and TPS KPI for streaming LLM models', async () => {
    const response: PlazaPerformanceResponse = {
      range: '24h',
      bucket_seconds: 3600,
      summary: {
        tps: 84.5,
        avg_ttft_ms: 620,
        avg_latency_ms: 4200,
        success_rate: 0.995,
        failures: null,
        incident_count: 0,
      },
      groups: [],
      trend: [
        {
          bucket_start: '2027-01-02T10:00:00Z',
          avg_ttft_ms: 620,
          avg_latency_ms: 4200,
          ttft_status: 'healthy',
          success_rate: 0.995,
          failures: null,
          abnormal: false,
        },
      ],
    }
    mockGetModelPlazaPerformance.mockResolvedValue(response)

    const wrapper = mountPerformance('gpt-5', 'openai')
    await flushPromises()

    expect(wrapper.find('[data-testid="performance-kpi-tps"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('publicSite.performance.latencyDescription')
    const charts = wrapper.findAll('[data-testid="chart"]')
    expect(charts[0].attributes('data-metric')).toBe('ttft')
  })
})
