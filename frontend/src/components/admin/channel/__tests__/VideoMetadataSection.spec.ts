import { enableAutoUnmount, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import VideoMetadataSection from '../VideoMetadataSection.vue'
import IntervalRow from '../IntervalRow.vue'
import {
  apiVideoMetadataToForm,
  formVideoMetadataToAPI,
  type IntervalFormEntry,
} from '../types'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key, locale: { value: 'zh' } }),
}))

enableAutoUnmount(afterEach)

describe('VideoMetadataSection & video pricing interval UX', () => {
  it('loads built-in defaults for known video models, edits fields, and resets cleanly', async () => {
    const wrapper = mount(VideoMetadataSection, {
      props: {
        modelValue: null,
        models: ['seedance2.6'],
      },
      global: { stubs: { Icon: true } },
    })

    expect(wrapper.text()).toContain('admin.channels.form.videoMetadataInheriting')
    await wrapper.get('[data-testid="video-metadata-load-defaults"]').trigger('click')

    const loaded = wrapper.emitted('update:modelValue')?.[0]?.[0] as ReturnType<typeof apiVideoMetadataToForm>
    expect(loaded).toBeTruthy()
    expect(loaded.duration_range).toBe('4-30s')
    expect(loaded.resolutions).toEqual(['720p', '1080p', '4k'])
    expect(loaded.max_ref_images).toBe(30)
    expect(loaded.max_ref_videos).toBe(10)
    expect(loaded.first_last_frame).toBe('supported')
    expect(loaded.video_edit_extend).toBe('supported')

    await wrapper.setProps({ modelValue: loaded })
    expect(wrapper.text()).toContain('admin.channels.form.videoMetadataCustomized')

    await wrapper.get('[data-testid="video-meta-duration"]').setValue('4-60s')
    const edited = wrapper.emitted('update:modelValue')?.[1]?.[0] as ReturnType<typeof apiVideoMetadataToForm>
    expect(formVideoMetadataToAPI(edited)).toMatchObject({
      duration_range: '4-60s',
      resolutions: ['720p', '1080p', '4k'],
      max_ref_images: 30,
      first_last_frame: true,
      video_edit_extend: true,
    })

    await wrapper.get('[data-testid="video-metadata-reset"]').trigger('click')
    expect(wrapper.emitted('update:modelValue')?.[2]?.[0]).toBeNull()
  })

  it('round-trips video metadata through form/API helpers and preserves explicit 0/false values', () => {
    const api = {
      duration_range: '1-15s',
      resolutions: ['480p', '720p', '1080p'],
      max_ref_images: 14,
      max_ref_videos: 0,
      max_ref_audios: 0,
      first_last_frame: true,
      video_edit_extend: false,
    }
    const form = apiVideoMetadataToForm(api)
    expect(form.first_last_frame).toBe('supported')
    expect(form.video_edit_extend).toBe('unsupported')
    expect(formVideoMetadataToAPI(form)).toEqual(api)
  })

  it('hides token range inputs for video per_request tiers and shows $/s for -ref-sec labels', () => {
    const interval: IntervalFormEntry = {
      min_tokens: 0,
      max_tokens: null,
      tier_label: '720p-ref-sec',
      sort_order: 0,
      input_price: null,
      output_price: null,
      cache_write_price: null,
      cache_read_price: null,
      input_multiplier: null,
      output_multiplier: null,
      cache_write_multiplier: null,
      cache_read_multiplier: null,
      per_request_price: 0.12,
    }
    const wrapper = mount(IntervalRow, {
      props: { interval, mode: 'per_request', platform: 'video' },
      global: { stubs: { Icon: true } },
    })
    expect(wrapper.text()).not.toContain('admin.channels.form.minTokens')
    expect(wrapper.text()).not.toContain('admin.channels.form.maxTokens')
    expect(wrapper.text()).toContain('$/s')
  })
})
