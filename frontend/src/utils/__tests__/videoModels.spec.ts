import { describe, expect, it } from 'vitest'
import {
  VIDEO_MODELS,
  VIDEO_MODEL_IDS,
  VIDEO_VENDORS,
  buildDefaultChannelVideoMetadata,
  getVideoModelSpec,
  getVideoModelsByVendor,
  getVideoVendor,
  getVideoVendorLabel,
  isVideoRefSecondTierLabel,
  matchesVideoVendorQuery,
  resolveVideoDisplayMetadata,
  videoVendorSortOrder
} from '@/utils/videoModels'
import { getModelsByPlatform } from '@/composables/useModelWhitelist'
import { supportsUpstreamModelSync } from '@/constants/platformCatalog'

describe('AI Video multi-vendor catalog', () => {
  it('exposes all 28 models grouped across 10 vendors and matches whitelist catalog', () => {
    expect(VIDEO_MODELS).toHaveLength(28)
    expect(new Set(VIDEO_MODEL_IDS).size).toBe(28)
    expect(VIDEO_VENDORS).toHaveLength(10)
    expect(getModelsByPlatform('video')).toEqual([...VIDEO_MODEL_IDS])
    expect(supportsUpstreamModelSync('video')).toBe(true)

    const covered = VIDEO_VENDORS.flatMap(v => getVideoModelsByVendor(v.id))
    expect(covered).toHaveLength(28)
  })

  it('resolves aliases, prefixes, and bilingual vendor labels', () => {
    expect(getVideoModelSpec('muse-video-2.0')?.id).toBe('muse-video')
    expect(getVideoModelSpec('video/gemini-omni-1.2-flash')?.vendor).toBe('google')

    const klingVendor = getVideoVendor('kling-4.5')
    expect(klingVendor?.id).toBe('kling')
    expect(getVideoVendorLabel(klingVendor!, 'zh-CN')).toBe('快手可灵')
    expect(getVideoVendorLabel(klingVendor!, 'en')).toBe('Kling')

    const seedanceVendor = getVideoVendor('seedance2.6')
    expect(seedanceVendor?.id).toBe('seedance')
    expect(getVideoVendorLabel(seedanceVendor!, 'zh')).toBe('即梦 Seedance')
  })

  it('matches bilingual vendor keywords for Model Plaza search and orders vendors deterministically', () => {
    expect(matchesVideoVendorQuery('kling-4.5', '可灵')).toBe(true)
    expect(matchesVideoVendorQuery('seedance2.6', '即梦')).toBe(true)
    expect(matchesVideoVendorQuery('happywan', '通义')).toBe(true)
    expect(matchesVideoVendorQuery('minimax-h3', '海螺')).toBe(true)
    expect(matchesVideoVendorQuery('视频超分', 'upscale')).toBe(true)
    expect(matchesVideoVendorQuery('kling-4.5', 'seedance')).toBe(false)

    expect(videoVendorSortOrder('gemini-omni-1.2-flash')).toBeLessThan(videoVendorSortOrder('seedance2.6'))
    expect(videoVendorSortOrder('seedance2.6')).toBeLessThan(videoVendorSortOrder('kling-4.5'))
    expect(videoVendorSortOrder('kling-4.5')).toBeLessThan(videoVendorSortOrder('视频超分'))
  })

  it('provides built-in capability specs for all 28 models and merges channel overrides', () => {
    for (const model of VIDEO_MODELS) {
      const zh = resolveVideoDisplayMetadata(model.id, null, 'zh')
      const en = resolveVideoDisplayMetadata(model.id, null, 'en')
      expect(zh).toBeDefined()
      expect(en).toBeDefined()
      expect(zh!.durationRange.length).toBeGreaterThan(0)
      expect(en!.durationRange.length).toBeGreaterThan(0)
      expect(zh!.resolutions.length).toBeGreaterThan(0)
      expect(zh!.hasCustomOverride).toBe(false)
    }

    // Channel override selectively overrides individual fields including 0 and false
    const merged = resolveVideoDisplayMetadata(
      'seedance2.6',
      {
        duration_range: '4-60s',
        max_ref_videos: 0,
        video_edit_extend: false,
        ref_video_billing_note: '限时免参考视频加收',
      },
      'zh'
    )
    expect(merged?.hasCustomOverride).toBe(true)
    expect(merged?.durationRange).toBe('4-60s')
    expect(merged?.maxRefImages).toBe(30) // inherited from built-in
    expect(merged?.maxRefVideos).toBe(0) // overridden explicitly to 0
    expect(merged?.firstLastFrame).toBe(true) // inherited
    expect(merged?.videoEditExtend).toBe(false) // overridden explicitly to false
    expect(merged?.refVideoBillingNote).toBe('限时免参考视频加收')

    // Future custom video models with only channel metadata still resolve cleanly
    const custom = resolveVideoDisplayMetadata(
      'custom-video-v9',
      {
        duration_range: '5-20s',
        resolutions: ['720p', '4k'],
        max_ref_images: 12,
        first_last_frame: true,
      },
      'zh'
    )
    expect(custom).toBeDefined()
    expect(custom?.durationRange).toBe('5-20s')
    expect(custom?.resolutions).toEqual(['720p', '4k'])
    expect(custom?.maxRefImages).toBe(12)
    expect(custom?.firstLastFrame).toBe(true)

    const preset = buildDefaultChannelVideoMetadata('gemini-omni-1.2-flash', 'zh')
    expect(preset?.duration_range).toBe('3-15s')
    expect(preset?.max_ref_images).toBe(10)
    expect(preset?.first_last_frame).toBe(true)
    expect(preset?.video_edit_extend).toBe(true)

    expect(isVideoRefSecondTierLabel('720p-ref-sec')).toBe(true)
    expect(isVideoRefSecondTierLabel('4K-REF-SEC')).toBe(true)
    expect(isVideoRefSecondTierLabel('720p-ref')).toBe(false)
    expect(isVideoRefSecondTierLabel('720p')).toBe(false)
  })
})
