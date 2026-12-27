import { DOMWrapper, enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import Select from '@/components/common/Select.vue'
import MonitorSettingsPanel from '../MonitorSettingsPanel.vue'
import { CONCRETE_PLATFORM_OPTIONS } from '@/constants/platforms'
import type { MonitorConfig } from '@/api/channelMonitorV2'

afterEach(() => {
  document.body.innerHTML = ''
})
enableAutoUnmount(afterEach)

const mocks = vi.hoisted(() => ({
  getConfig: vi.fn(),
  updateConfig: vi.fn(),
  groups: vi.fn(),
  showError: vi.fn(),
  showSuccess: vi.fn(),
}))
vi.mock('@/api/channelMonitorV2', () => ({
  getConfig: mocks.getConfig,
  updateConfig: mocks.updateConfig,
  MONITOR_ERROR_CATEGORIES: ['authentication', 'network'],
}))
vi.mock('@/api/admin', () => ({ adminAPI: { groups: { getAllIncludingInactive: mocks.groups } } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({
  cachedPublicSettings: { channel_monitor_enabled: true },
  showError: mocks.showError,
  showSuccess: mocks.showSuccess,
}) }))
vi.mock('@/utils/featureFlags', () => ({
  getChannelMonitorMode: () => 'v2',
  isChannelMonitorV2Mode: () => true,
}))
vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key, te: () => false }),
}))

function config(): MonitorConfig {
  return {
    version: 2,
    enabled: true,
    refresh_interval_seconds: 60,
    platforms: [
      { platform: 'openai', enabled: false, models: ['gpt-4'] },
      { platform: 'custom-provider', enabled: true, models: ['custom-model'] },
    ],
    group_ids: [42],
    ignored_error_categories: [],
    health_thresholds: {
      minimum_sample: 70, warning_error_rate: 0.1, critical_error_rate: 0.3,
      target_ttft_ms: 1500, warning_ttft_ms: 2000, critical_ttft_ms: 5000,
      warning_generation_ms: 60000, critical_generation_ms: 180000,
      warning_cache_rate: 0.7, critical_cache_rate: 0.4,
      error_weight: 0.5, ttft_weight: 0.3, cache_weight: 0.2,
    },
  }
}

async function panel(value = config()) {
  mocks.getConfig.mockResolvedValue(value)
  const wrapper = mount(MonitorSettingsPanel, { attachTo: document.body, global: { stubs: { RouterLink: true } } })
  await flushPromises()
  return wrapper
}

function button(wrapper: Awaited<ReturnType<typeof panel>>, key: string) {
  return wrapper.findAll('button').find((item) => item.text() === 'channelMonitorV2.settings.' + key)!
}

async function add(wrapper: Awaited<ReturnType<typeof panel>>, platform: string) {
  wrapper.findComponent(Select).vm.$emit('update:modelValue', platform)
  await flushPromises()
  await button(wrapper, 'addPlatform').trigger('click')
}

function overrideRows(wrapper: Awaited<ReturnType<typeof panel>>) {
  return wrapper.findAll('div.grid.rounded-xl').filter(item => item.find('input[maxlength="256"]').exists())
}

beforeEach(() => {
  vi.clearAllMocks()
  mocks.groups.mockResolvedValue([])
  mocks.updateConfig.mockImplementation(async (value) => JSON.parse(JSON.stringify(value)))
})

describe('MonitorSettingsPanel platform configuration', () => {
  it('labels model lists as strict whitelists and persists an explicitly cleared list', async () => {
    const original = config()
    const wrapper = await panel(original)
    const models = wrapper.get('input[aria-label="OpenAI channelMonitorV2.filters.model"]')
    expect(wrapper.findAll('.badge').map(item => item.text())).toEqual([
      'channelMonitorV2.settings.badgeWhitelist', 'channelMonitorV2.settings.badgeWhitelist',
    ])
    await models.setValue('')
    expect(wrapper.findAll('.badge')[0].text()).toBe('channelMonitorV2.settings.badgeAllModels')
    await button(wrapper, 'save').trigger('click')
    await flushPromises()
    expect(mocks.updateConfig).toHaveBeenCalledWith(expect.objectContaining({
      platforms: [{ ...original.platforms[0], models: [] }, original.platforms[1]],
    }))
    expect(original.platforms[0].models).toEqual(['gpt-4'])
  })

  it('adds a missing provider and saves its models without changing existing settings', async () => {
    const original = config()
    const wrapper = await panel(original)
    expect(button(wrapper, 'save').attributes('disabled')).toBeDefined()
    expect(wrapper.findComponent(Select).props('options')).not.toContainEqual(expect.objectContaining({ value: 'openai' }))

    await wrapper.getComponent(Select).get('.select-trigger').trigger('click')
    await flushPromises()
    const option = new DOMWrapper(document.body).findAll('.select-dropdown-portal [role="option"]').find(item => item.text() === 'DeepSeek')!
    await option.trigger('click')
    await flushPromises()
    await button(wrapper, 'addPlatform').trigger('click')
    expect(button(wrapper, 'addPlatform').attributes('disabled')).toBeDefined()
    expect(wrapper.findComponent(Select).props('options')).not.toContainEqual(
      expect.objectContaining({ value: 'deepseek' })
    )
    const models = wrapper.findAll('input[type="text"]').at(-1)!
    await models.setValue(' deepseek-chat, deepseek-reasoner, deepseek-chat ')
    await button(wrapper, 'save').trigger('click')
    await flushPromises()

    expect(mocks.updateConfig).toHaveBeenCalledWith({
      ...original,
      platforms: [...original.platforms, {
        platform: 'deepseek', enabled: true, models: ['deepseek-chat', 'deepseek-reasoner'],
      }],
    })
    expect(button(wrapper, 'save').attributes('disabled')).toBeDefined()
    expect(original.platforms).toHaveLength(2)

    const persisted = mocks.updateConfig.mock.results[0].value
    wrapper.unmount()
    const reloaded = await panel(await persisted)
    expect((reloaded.findAll('input[type="text"]').at(-1)!.element as HTMLInputElement).value).toBe('deepseek-chat, deepseek-reasoner')
    expect(reloaded.findComponent(Select).props('options')).not.toContainEqual(
      expect.objectContaining({ value: 'deepseek' })
    )
    reloaded.unmount()
  })

  it('can start with no configured platforms and rejects duplicate additions', async () => {
    const wrapper = await panel({ ...config(), platforms: [] })
    expect(button(wrapper, 'addPlatform').attributes('disabled')).toBeDefined()
    await add(wrapper, 'kimi')
    await add(wrapper, 'kimi')
    await button(wrapper, 'save').trigger('click')
    await flushPromises()
    expect(mocks.updateConfig.mock.calls[0][0].platforms).toEqual([
      { platform: 'kimi', enabled: true, models: [] },
    ])
    wrapper.unmount()
  })

  it('restores the server config and available options when saving fails', async () => {
    const wrapper = await panel()
    mocks.updateConfig.mockRejectedValueOnce(new Error('save failed'))
    await add(wrapper, 'minimax')
    await button(wrapper, 'save').trigger('click')
    await flushPromises()
    expect(mocks.showError).toHaveBeenCalledOnce()
    expect(wrapper.findComponent(Select).props('options')).toContainEqual(
      expect.objectContaining({ value: 'minimax' })
    )
    expect(wrapper.findAll('input[type="text"]')).toHaveLength(2)
    expect(button(wrapper, 'save').attributes('disabled')).toBeDefined()
    wrapper.unmount()
  })

  it('hides the add control after every supported platform is configured', async () => {
    const wrapper = await panel({
      ...config(),
      platforms: CONCRETE_PLATFORM_OPTIONS.map(({ value }) => ({ platform: value, enabled: true, models: [] })),
    })
    expect(wrapper.findComponent(Select).exists()).toBe(false)
    expect(button(wrapper, 'addPlatform')).toBeUndefined()
    wrapper.unmount()
  })

  it('saves an exact generation budget override without mutating the loaded config', async () => {
    mocks.groups.mockResolvedValue([{ id: 42, name: 'Image group', platform: 'openai' }])
    const original = config()
    const wrapper = await panel(original)
    await button(wrapper, 'addOverride').trigger('click')
    const override = overrideRows(wrapper)[0]
    await override.findAll('select')[0].setValue('openai')
    await override.get('input[maxlength="256"]').setValue('gpt-image-2.5')
    await override.findAll('select')[1].setValue('42')
    await override.findAll('input[type="number"]')[0].setValue('120000')
    await override.findAll('input[type="number"]')[1].setValue('300000')
    await button(wrapper, 'save').trigger('click')
    await flushPromises()

    expect(mocks.updateConfig).toHaveBeenCalledWith(expect.objectContaining({
      health_thresholds: expect.objectContaining({
        warning_generation_ms: 60000,
        critical_generation_ms: 180000,
        generation_overrides: [{ platform: 'openai', model: 'gpt-image-2.5', group_id: 42, warning_generation_ms: 120000, critical_generation_ms: 300000 }],
      }),
    }))
    expect(original.health_thresholds.generation_overrides).toBeUndefined()
    expect(mocks.showError).not.toHaveBeenCalled()
    expect(button(wrapper, 'save').attributes('disabled')).toBeDefined()
  })

  it.each(['empty scope', 'zero warning', 'reversed thresholds'])('rejects an invalid generation override: %s', async reason => {
    const wrapper = await panel()
    await button(wrapper, 'addOverride').trigger('click')
    const override = overrideRows(wrapper)[0]
    if (reason !== 'empty scope') await override.get('input[maxlength="256"]').setValue('gpt-image-2.5')
    if (reason === 'zero warning') await override.findAll('input[type="number"]')[0].setValue('0')
    if (reason === 'reversed thresholds') await override.findAll('input[type="number"]')[1].setValue('1000')
    await button(wrapper, 'save').trigger('click')
    expect(mocks.updateConfig).not.toHaveBeenCalled()
    expect(mocks.showError).toHaveBeenCalledWith('channelMonitorV2.settings.invalidGeneration')
  })

  it('rejects duplicate generation selectors even if their budgets differ', async () => {
    const wrapper = await panel()
    for (let index = 0; index < 2; index++) {
      await button(wrapper, 'addOverride').trigger('click')
      const override = overrideRows(wrapper)[index]
      await override.get('input[maxlength="256"]').setValue(index ? ' gpt-image-2.5 ' : 'gpt-image-2.5')
      await override.findAll('input[type="number"]')[0].setValue(index ? '90000' : '60000')
    }
    await button(wrapper, 'save').trigger('click')
    expect(mocks.updateConfig).not.toHaveBeenCalled()
    expect(mocks.showError).toHaveBeenCalledWith('channelMonitorV2.settings.invalidGeneration')
  })

  it('validates the global generation budget before saving other settings', async () => {
    const wrapper = await panel()
    const label = wrapper.findAll('label').find(item => item.text() === 'channelMonitorV2.settings.fields.criticalGeneration')!
    await label.get('input').setValue('30000')
    await button(wrapper, 'save').trigger('click')
    expect(mocks.updateConfig).not.toHaveBeenCalled()
    expect(mocks.showError).toHaveBeenCalledWith('channelMonitorV2.settings.invalidGeneration')
  })
})
