import type { ChannelVideoMetadata } from '@/api/admin/channels'

export type VideoVendorId =
  | 'google'
  | 'seedance'
  | 'kling'
  | 'wan'
  | 'pixverse'
  | 'xai'
  | 'minimax'
  | 'magi'
  | 'muse'
  | 'tools'

export interface VideoVendorSpec {
  id: VideoVendorId
  labelEn: string
  labelZh: string
  badgeClass: string
  keywords: readonly string[]
}

export interface VideoModelCapabilityDefaults {
  durationRangeZh: string
  durationRangeEn: string
  maxRefImages: number
  refImagesNoteZh?: string
  refImagesNoteEn?: string
  maxRefVideos: number
  refVideosNoteZh?: string
  refVideosNoteEn?: string
  maxRefAudios: number
  refAudiosNoteZh?: string
  refAudiosNoteEn?: string
  firstLastFrame: boolean
  firstLastFrameNoteZh?: string
  firstLastFrameNoteEn?: string
  videoEditExtend: boolean
  videoEditExtendNoteZh?: string
  videoEditExtendNoteEn?: string
  refVideoBillingNoteZh?: string
  refVideoBillingNoteEn?: string
}

export interface VideoModelCatalogItem {
  id: string
  vendor: VideoVendorId
  billingType: 'per_second' | 'per_request'
  resolutions: readonly string[]
  capabilities: VideoModelCapabilityDefaults
}

export interface ResolvedVideoDisplayMetadata {
  durationRange: string
  resolutions: string[]
  maxRefImages: number | null
  refImagesNote: string
  maxRefVideos: number | null
  refVideosNote: string
  maxRefAudios: number | null
  refAudiosNote: string
  firstLastFrame: boolean | null
  firstLastFrameNote: string
  videoEditExtend: boolean | null
  videoEditExtendNote: string
  refVideoBillingNote: string
  hasCustomOverride: boolean
}

export const VIDEO_VENDORS: readonly VideoVendorSpec[] = [
  {
    id: 'google',
    labelEn: 'Google Gemini',
    labelZh: 'Google Gemini',
    badgeClass: 'bg-blue-500/12 text-blue-700 dark:bg-blue-500/20 dark:text-blue-300',
    keywords: ['google', 'gemini', 'veo', 'omni', '谷歌'],
  },
  {
    id: 'seedance',
    labelEn: 'Seedance',
    labelZh: '即梦 Seedance',
    badgeClass: 'bg-violet-500/12 text-violet-700 dark:bg-violet-500/20 dark:text-violet-300',
    keywords: ['seedance', 'jimeng', 'bytedance', 'doubao', '即梦', '字节', '豆包'],
  },
  {
    id: 'kling',
    labelEn: 'Kling',
    labelZh: '快手可灵',
    badgeClass: 'bg-emerald-500/12 text-emerald-700 dark:bg-emerald-500/20 dark:text-emerald-300',
    keywords: ['kling', 'kuaishou', '可灵', '快手'],
  },
  {
    id: 'wan',
    labelEn: 'Wan',
    labelZh: '通义万相',
    badgeClass: 'bg-fuchsia-500/12 text-fuchsia-700 dark:bg-fuchsia-500/20 dark:text-fuchsia-300',
    keywords: ['wan', 'happywan', 'alibaba', 'qwen', 'dashscope', '万相', '通义', '阿里'],
  },
  {
    id: 'pixverse',
    labelEn: 'PixVerse',
    labelZh: 'PixVerse',
    badgeClass: 'bg-amber-500/12 text-amber-700 dark:bg-amber-500/20 dark:text-amber-300',
    keywords: ['pixverse', '爱诗'],
  },
  {
    id: 'xai',
    labelEn: 'xAI Grok',
    labelZh: 'xAI Grok',
    badgeClass: 'bg-zinc-500/12 text-zinc-700 dark:bg-zinc-500/25 dark:text-zinc-200',
    keywords: ['xai', 'grok', 'x.ai'],
  },
  {
    id: 'minimax',
    labelEn: 'MiniMax',
    labelZh: 'MiniMax 海螺',
    badgeClass: 'bg-rose-500/12 text-rose-700 dark:bg-rose-500/20 dark:text-rose-300',
    keywords: ['minimax', 'hailuo', '海螺'],
  },
  {
    id: 'magi',
    labelEn: 'MAGI',
    labelZh: 'MAGI',
    badgeClass: 'bg-indigo-500/12 text-indigo-700 dark:bg-indigo-500/20 dark:text-indigo-300',
    keywords: ['magi', 'sand.ai', 'sandai'],
  },
  {
    id: 'muse',
    labelEn: 'Muse',
    labelZh: 'Muse',
    badgeClass: 'bg-cyan-500/12 text-cyan-700 dark:bg-cyan-500/20 dark:text-cyan-300',
    keywords: ['muse'],
  },
  {
    id: 'tools',
    labelEn: 'Video Tools',
    labelZh: '视频工具',
    badgeClass: 'bg-teal-500/12 text-teal-700 dark:bg-teal-500/20 dark:text-teal-300',
    keywords: ['upscale', 'super-resolution', '超分', '画质增强', '工具'],
  },
] as const

export const VIDEO_VENDOR_MAP: Record<VideoVendorId, VideoVendorSpec> = Object.fromEntries(
  VIDEO_VENDORS.map(v => [v.id, v])
) as Record<VideoVendorId, VideoVendorSpec>

const VENDOR_ORDER_INDEX: Record<VideoVendorId, number> = Object.fromEntries(
  VIDEO_VENDORS.map((v, idx) => [v.id, idx])
) as Record<VideoVendorId, number>

// Keep in sync with backend/internal/service/video_relay.go DefaultVideoModelSpecs().
export const VIDEO_MODELS: readonly VideoModelCatalogItem[] = [
  {
    id: 'gemini-omni-1.2-flash',
    vendor: 'google',
    billingType: 'per_second',
    resolutions: ['360p', '720p', '1080p', '4k'],
    capabilities: {
      durationRangeZh: '3-15s',
      durationRangeEn: '3-15s',
      maxRefImages: 10,
      maxRefVideos: 3,
      refVideosNoteZh: '≤ 50 MB，免费不加收',
      refVideosNoteEn: '≤ 50 MB, no extra fee',
      maxRefAudios: 0,
      refAudiosNoteZh: '不支持独立音频（保留参考视频原声）',
      refAudiosNoteEn: 'No standalone audio (keeps ref video audio)',
      firstLastFrame: true,
      firstLastFrameNoteZh: '首尾帧过渡；16:9 / 9:16，自带原生音画同步',
      firstLastFrameNoteEn: 'First/last frame; 16:9 / 9:16, native synced audio',
      videoEditExtend: true,
      videoEditExtendNoteZh: '全档位 edit / extend',
      videoEditExtendNoteEn: 'All tiers edit / extend',
      refVideoBillingNoteZh: '参考视频免费不加收',
      refVideoBillingNoteEn: 'Reference video included free',
    },
  },
  {
    id: 'seedance2.6',
    vendor: 'seedance',
    billingType: 'per_second',
    resolutions: ['720p', '1080p', '4k'],
    capabilities: {
      durationRangeZh: '4-30s',
      durationRangeEn: '4-30s',
      maxRefImages: 30,
      maxRefVideos: 10,
      refVideosNoteZh: '全档位含 1080p / 4k',
      refVideosNoteEn: 'All tiers incl. 1080p / 4k',
      maxRefAudios: 10,
      refAudiosNoteZh: '多模态素材总计 ≤ 50',
      refAudiosNoteEn: 'Total ref assets ≤ 50',
      firstLastFrame: true,
      firstLastFrameNoteZh: '首帧或首尾帧过渡；6 种固定画幅（不支持 adaptive）',
      firstLastFrameNoteEn: 'First or first/last frame; 6 fixed ratios (no adaptive)',
      videoEditExtend: true,
      videoEditExtendNoteZh: '全档位 edit / extend，可搭参考图/音',
      videoEditExtendNoteEn: 'All tiers edit / extend with ref media',
      refVideoBillingNoteZh: '带参考视频按 -ref 档单价 × 输出秒数计费（不叠加参考时长）',
      refVideoBillingNoteEn: 'Billed at -ref tier rate × output seconds (ref length not added)',
    },
  },
  {
    id: 'seedance2.6-flash',
    vendor: 'seedance',
    billingType: 'per_second',
    resolutions: ['480p', '720p', '1080p'],
    capabilities: {
      durationRangeZh: '4-30s',
      durationRangeEn: '4-30s',
      maxRefImages: 10,
      maxRefVideos: 5,
      refVideosNoteZh: '全档位含 1080p',
      refVideosNoteEn: 'All tiers incl. 1080p',
      maxRefAudios: 5,
      refAudiosNoteZh: '多模态素材总计 ≤ 20',
      refAudiosNoteEn: 'Total ref assets ≤ 20',
      firstLastFrame: true,
      firstLastFrameNoteZh: '首帧或首尾帧过渡；6 种固定画幅（不支持 adaptive）',
      firstLastFrameNoteEn: 'First or first/last frame; 6 fixed ratios (no adaptive)',
      videoEditExtend: true,
      videoEditExtendNoteZh: '全档位 edit / extend，可搭参考图/音',
      videoEditExtendNoteEn: 'All tiers edit / extend with ref media',
      refVideoBillingNoteZh: '带参考视频按 -ref 档单价 × 输出秒数计费（不叠加参考时长）',
      refVideoBillingNoteEn: 'Billed at -ref tier rate × output seconds (ref length not added)',
    },
  },
  {
    id: 'seedance2.6-eco',
    vendor: 'seedance',
    billingType: 'per_second',
    resolutions: ['720p', '1080p', '4k'],
    capabilities: {
      durationRangeZh: '10-30s',
      durationRangeEn: '10-30s',
      maxRefImages: 30,
      maxRefVideos: 10,
      refVideosNoteZh: '1.8-30.2s',
      refVideosNoteEn: '1.8-30.2s',
      maxRefAudios: 10,
      refAudiosNoteZh: '总计 ≤ 50，支持仅参考音频',
      refAudiosNoteEn: 'Total ≤ 50; audio-only ref supported',
      firstLastFrame: false,
      firstLastFrameNoteZh: '单图 input_reference 自动转参考图；7 比例含 adaptive',
      firstLastFrameNoteEn: 'Single image maps to ref; 7 ratios incl. adaptive',
      videoEditExtend: false,
      refVideoBillingNoteZh: '按参考视频实测秒数另计（与同档生成单价相同，未传不收）',
      refVideoBillingNoteEn: 'Extra charge per measured ref video second (same tier rate)',
    },
  },
  {
    id: 'seedance2.6-flash-fixed',
    vendor: 'seedance',
    billingType: 'per_request',
    resolutions: ['720p'],
    capabilities: {
      durationRangeZh: '4-30s（按条同价）',
      durationRangeEn: '4-30s (flat per job)',
      maxRefImages: 10,
      maxRefVideos: 5,
      refVideosNoteZh: '1.8-30.2s',
      refVideosNoteEn: '1.8-30.2s',
      maxRefAudios: 5,
      refAudiosNoteZh: '总计 ≤ 20，支持仅参考音频',
      refAudiosNoteEn: 'Total ≤ 20; audio-only ref supported',
      firstLastFrame: false,
      firstLastFrameNoteZh: '单图 input_reference 自动转参考图；7 比例含 adaptive',
      firstLastFrameNoteEn: 'Single image maps to ref; 7 ratios incl. adaptive',
      videoEditExtend: false,
      refVideoBillingNoteZh: '带参考视频按 -ref-sec 档单价 × 参考视频实测秒数加收',
      refVideoBillingNoteEn: 'Extra per measured ref video second via -ref-sec tier',
    },
  },
  {
    id: 'seedance2.5',
    vendor: 'seedance',
    billingType: 'per_second',
    resolutions: ['480p', '720p', '1080p', '4k'],
    capabilities: {
      durationRangeZh: '4-30s',
      durationRangeEn: '4-30s',
      maxRefImages: 30,
      maxRefVideos: 10,
      refVideosNoteZh: '全档位含 1080p / 4k',
      refVideosNoteEn: 'All tiers incl. 1080p / 4k',
      maxRefAudios: 10,
      refAudiosNoteZh: '多模态素材总计 ≤ 50',
      refAudiosNoteEn: 'Total ref assets ≤ 50',
      firstLastFrame: true,
      firstLastFrameNoteZh: '最高 4k；支持 480p 样片升级 1080p / 4k（draft_task_id）',
      firstLastFrameNoteEn: 'Up to 4k; 480p draft → 1080p/4k upgrade (draft_task_id)',
      videoEditExtend: true,
      videoEditExtendNoteZh: '全档位含 1080p / 4k，1 段源视频',
      videoEditExtendNoteEn: 'All tiers incl. 1080p/4k, 1 source video',
      refVideoBillingNoteZh: '带参考视频按 -ref 档单价 × 输出秒数计费',
      refVideoBillingNoteEn: 'Billed at -ref tier rate × output seconds when ref video attached',
    },
  },
  {
    id: 'seedance2.5-flash',
    vendor: 'seedance',
    billingType: 'per_second',
    resolutions: ['480p', '720p'],
    capabilities: {
      durationRangeZh: '4-30s',
      durationRangeEn: '4-30s',
      maxRefImages: 30,
      maxRefVideos: 10,
      maxRefAudios: 10,
      refAudiosNoteZh: '多模态素材总计 ≤ 50',
      refAudiosNoteEn: 'Total ref assets ≤ 50',
      firstLastFrame: false,
      firstLastFrameNoteZh: '不支持首尾帧（支持多图/多视频编排）',
      firstLastFrameNoteEn: 'No first/last frame (supports multi-ref orchestration)',
      videoEditExtend: true,
      videoEditExtendNoteZh: '480p / 720p，1 段源视频',
      videoEditExtendNoteEn: '480p / 720p, 1 source video',
    },
  },
  {
    id: 'seedance2.5-eco',
    vendor: 'seedance',
    billingType: 'per_second',
    resolutions: ['480p', '720p', '1080p'],
    capabilities: {
      durationRangeZh: '10-30s',
      durationRangeEn: '10-30s',
      maxRefImages: 30,
      maxRefVideos: 10,
      refVideosNoteZh: '1.8-30.2s',
      refVideosNoteEn: '1.8-30.2s',
      maxRefAudios: 10,
      refAudiosNoteZh: '总计 ≤ 50，支持仅参考音频',
      refAudiosNoteEn: 'Total ≤ 50; audio-only ref supported',
      firstLastFrame: false,
      firstLastFrameNoteZh: '单图 input_reference 自动转参考图；7 比例含 adaptive',
      firstLastFrameNoteEn: 'Single image maps to ref; 7 ratios incl. adaptive',
      videoEditExtend: false,
      refVideoBillingNoteZh: '按参考视频实测秒数另计（与同档生成单价相同，未传不收）',
      refVideoBillingNoteEn: 'Extra charge per measured ref video second (same tier rate)',
    },
  },
  {
    id: 'seedance2.5-fixed',
    vendor: 'seedance',
    billingType: 'per_request',
    resolutions: ['720p'],
    capabilities: {
      durationRangeZh: '4-30s（按条同价）',
      durationRangeEn: '4-30s (flat per job)',
      maxRefImages: 30,
      maxRefVideos: 10,
      maxRefAudios: 10,
      refAudiosNoteZh: '多模态素材总计 ≤ 50',
      refAudiosNoteEn: 'Total ref assets ≤ 50',
      firstLastFrame: false,
      firstLastFrameNoteZh: '不支持独立尾帧（支持纯文生与全 6 比例含 21:9）',
      firstLastFrameNoteEn: 'No last frame (text-to-video & 6 ratios incl. 21:9)',
      videoEditExtend: false,
      refVideoBillingNoteZh: '参考视频无附加费',
      refVideoBillingNoteEn: 'No extra ref video fee',
    },
  },
  {
    id: 'seedance2.5-flash-fixed',
    vendor: 'seedance',
    billingType: 'per_request',
    resolutions: ['480p', '720p'],
    capabilities: {
      durationRangeZh: '4-30s（按条同价）',
      durationRangeEn: '4-30s (flat per job)',
      maxRefImages: 10,
      maxRefVideos: 5,
      refVideosNoteZh: '1.8-30.2s',
      refVideosNoteEn: '1.8-30.2s',
      maxRefAudios: 5,
      refAudiosNoteZh: '总计 ≤ 20，支持仅参考音频',
      refAudiosNoteEn: 'Total ≤ 20; audio-only ref supported',
      firstLastFrame: false,
      firstLastFrameNoteZh: '单图 input_reference 自动转参考图；7 比例含 adaptive',
      firstLastFrameNoteEn: 'Single image maps to ref; 7 ratios incl. adaptive',
      videoEditExtend: false,
      refVideoBillingNoteZh: '带参考视频按 -ref-sec 档单价 × 参考视频实测秒数加收',
      refVideoBillingNoteEn: 'Extra per measured ref video second via -ref-sec tier',
    },
  },
  {
    id: 'seedance2.0',
    vendor: 'seedance',
    billingType: 'per_second',
    resolutions: ['480p', '720p', '1080p', '4k'],
    capabilities: {
      durationRangeZh: '4-15s',
      durationRangeEn: '4-15s',
      maxRefImages: 9,
      maxRefVideos: 3,
      refVideosNoteZh: '480p / 720p',
      refVideosNoteEn: '480p / 720p',
      maxRefAudios: 3,
      refAudiosNoteZh: '多模态素材总计 ≤ 12',
      refAudiosNoteEn: 'Total ref assets ≤ 12',
      firstLastFrame: true,
      firstLastFrameNoteZh: '需传 Auto 或 adaptive 画幅',
      firstLastFrameNoteEn: 'Requires Auto or adaptive aspect ratio',
      videoEditExtend: true,
      videoEditExtendNoteZh: '480p / 720p，1 段源视频',
      videoEditExtendNoteEn: '480p / 720p, 1 source video',
    },
  },
  {
    id: 'seedance2.0-fast',
    vendor: 'seedance',
    billingType: 'per_second',
    resolutions: ['480p', '720p'],
    capabilities: {
      durationRangeZh: '4-15s',
      durationRangeEn: '4-15s',
      maxRefImages: 9,
      maxRefVideos: 3,
      maxRefAudios: 3,
      refAudiosNoteZh: '多模态素材总计 ≤ 12',
      refAudiosNoteEn: 'Total ref assets ≤ 12',
      firstLastFrame: false,
      firstLastFrameNoteZh: '暂未开放尾帧（支持单/多图引导）',
      firstLastFrameNoteEn: 'No last frame (supports single/multi-image guidance)',
      videoEditExtend: true,
      videoEditExtendNoteZh: '480p / 720p，1 段源视频',
      videoEditExtendNoteEn: '480p / 720p, 1 source video',
    },
  },
  {
    id: 'seedance2.0-mini',
    vendor: 'seedance',
    billingType: 'per_second',
    resolutions: ['480p', '720p'],
    capabilities: {
      durationRangeZh: '4-15s',
      durationRangeEn: '4-15s',
      maxRefImages: 9,
      maxRefVideos: 3,
      maxRefAudios: 3,
      refAudiosNoteZh: '多模态素材总计 ≤ 12',
      refAudiosNoteEn: 'Total ref assets ≤ 12',
      firstLastFrame: false,
      firstLastFrameNoteZh: '暂未开放尾帧（支持单/多图引导）',
      firstLastFrameNoteEn: 'No last frame (supports single/multi-image guidance)',
      videoEditExtend: true,
      videoEditExtendNoteZh: '480p / 720p，1 段源视频',
      videoEditExtendNoteEn: '480p / 720p, 1 source video',
    },
  },
  {
    id: 'seedance2.0-fixed',
    vendor: 'seedance',
    billingType: 'per_request',
    resolutions: ['480p', '720p', '1080p', '4k'],
    capabilities: {
      durationRangeZh: '4-15s（按条同价）',
      durationRangeEn: '4-15s (flat per job)',
      maxRefImages: 9,
      maxRefVideos: 3,
      refVideosNoteZh: '2-15s',
      refVideosNoteEn: '2-15s',
      maxRefAudios: 3,
      refAudiosNoteZh: '总计 ≤ 12，不可仅传音频',
      refAudiosNoteEn: 'Total ≤ 12; audio-only unsupported',
      firstLastFrame: false,
      firstLastFrameNoteZh: '单图 input_reference 自动转参考图；7 比例含 adaptive',
      firstLastFrameNoteEn: 'Single image maps to ref; 7 ratios incl. adaptive',
      videoEditExtend: false,
      refVideoBillingNoteZh: '带参考视频按 -ref-sec 档单价 × 参考视频实测秒数加收',
      refVideoBillingNoteEn: 'Extra per measured ref video second via -ref-sec tier',
    },
  },
  {
    id: 'seedance2.0-fast-fixed',
    vendor: 'seedance',
    billingType: 'per_request',
    resolutions: ['480p', '720p'],
    capabilities: {
      durationRangeZh: '4-15s（按条同价）',
      durationRangeEn: '4-15s (flat per job)',
      maxRefImages: 9,
      maxRefVideos: 3,
      refVideosNoteZh: '2-15s',
      refVideosNoteEn: '2-15s',
      maxRefAudios: 3,
      refAudiosNoteZh: '总计 ≤ 12，不可仅传音频',
      refAudiosNoteEn: 'Total ≤ 12; audio-only unsupported',
      firstLastFrame: false,
      firstLastFrameNoteZh: '单图 input_reference 自动转参考图；7 比例含 adaptive',
      firstLastFrameNoteEn: 'Single image maps to ref; 7 ratios incl. adaptive',
      videoEditExtend: false,
      refVideoBillingNoteZh: '带参考视频按 -ref-sec 档单价 × 参考视频实测秒数加收',
      refVideoBillingNoteEn: 'Extra per measured ref video second via -ref-sec tier',
    },
  },
  {
    id: 'kling-4.5',
    vendor: 'kling',
    billingType: 'per_second',
    resolutions: ['480p', '1080p'],
    capabilities: {
      durationRangeZh: '4-45s',
      durationRangeEn: '4-45s',
      maxRefImages: 9,
      refImagesNoteZh: '与首尾帧互斥，正片/样片均可用、不加价',
      refImagesNoteEn: 'Mutually exclusive with first/last frame',
      maxRefVideos: 0,
      maxRefAudios: 0,
      firstLastFrame: true,
      firstLastFrameNoteZh: '首尾帧过渡；支持 480p 样片一键转 1080p 正片（draft_task_id）',
      firstLastFrameNoteEn: 'First/last frame; 480p draft → 1080p upgrade (draft_task_id)',
      videoEditExtend: false,
    },
  },
  {
    id: 'wan-3.0',
    vendor: 'wan',
    billingType: 'per_second',
    resolutions: ['480p', '720p', '1080p'],
    capabilities: {
      durationRangeZh: '2-30s',
      durationRangeEn: '2-30s',
      maxRefImages: 10,
      maxRefVideos: 5,
      refVideosNoteZh: '总长 ≤ 15s',
      refVideosNoteEn: 'Total duration ≤ 15s',
      maxRefAudios: 5,
      refAudiosNoteZh: '总长 ≤ 15s',
      refAudiosNoteEn: 'Total duration ≤ 15s',
      firstLastFrame: false,
      firstLastFrameNoteZh: '支持单/多图参考，不支持独立尾帧',
      firstLastFrameNoteEn: 'Supports image refs; no standalone last frame',
      videoEditExtend: false,
    },
  },
  {
    id: 'happywan',
    vendor: 'wan',
    billingType: 'per_second',
    resolutions: ['480p', '720p', '1080p'],
    capabilities: {
      durationRangeZh: '4-45s',
      durationRangeEn: '4-45s',
      maxRefImages: 50,
      maxRefVideos: 10,
      refVideosNoteZh: '1.8-45.2s',
      refVideosNoteEn: '1.8-45.2s',
      maxRefAudios: 10,
      refAudiosNoteZh: '多模态素材总计 ≤ 70',
      refAudiosNoteEn: 'Total ref assets ≤ 70',
      firstLastFrame: true,
      firstLastFrameNoteZh: '首帧或首尾帧过渡',
      firstLastFrameNoteEn: 'First or first/last frame transition',
      videoEditExtend: false,
      refVideoBillingNoteZh: '按参考视频实测秒数另计（与同档生成单价相同，未传不收）',
      refVideoBillingNoteEn: 'Extra charge per measured ref video second (same tier rate)',
    },
  },
  {
    id: 'happywan-官方满血',
    vendor: 'wan',
    billingType: 'per_second',
    resolutions: ['480p', '720p', '1080p'],
    capabilities: {
      durationRangeZh: '4-45s（支持 -1 自动）',
      durationRangeEn: '4-45s (auto -1)',
      maxRefImages: 50,
      maxRefVideos: 10,
      refVideosNoteZh: '2-45s',
      refVideosNoteEn: '2-45s',
      maxRefAudios: 10,
      refAudiosNoteZh: '多模态素材总计 ≤ 70',
      refAudiosNoteEn: 'Total ref assets ≤ 70',
      firstLastFrame: true,
      firstLastFrameNoteZh: '首帧或首尾帧过渡 + content[]',
      firstLastFrameNoteEn: 'First/last frame transition + content[]',
      videoEditExtend: true,
      videoEditExtendNoteZh: '全档位 edit / extend + -1 自动时长',
      videoEditExtendNoteEn: 'All tiers edit / extend + auto duration',
      refVideoBillingNoteZh: '按参考视频实测秒数另计（与同档生成单价相同，未传不收）',
      refVideoBillingNoteEn: 'Extra charge per measured ref video second (same tier rate)',
    },
  },
  {
    id: 'happywan-fixed',
    vendor: 'wan',
    billingType: 'per_request',
    resolutions: ['480p', '720p'],
    capabilities: {
      durationRangeZh: '5-45s（按条同价）',
      durationRangeEn: '5-45s (flat per job)',
      maxRefImages: 50,
      maxRefVideos: 10,
      refVideosNoteZh: '≤ 45s，免费不加收',
      refVideosNoteEn: '≤ 45s, no extra fee',
      maxRefAudios: 10,
      refAudiosNoteZh: '多模态素材总计 ≤ 70',
      refAudiosNoteEn: 'Total ref assets ≤ 70',
      firstLastFrame: true,
      firstLastFrameNoteZh: '首帧或首尾帧过渡；6 种固定画幅',
      firstLastFrameNoteEn: 'First/last frame; 6 fixed ratios',
      videoEditExtend: false,
      refVideoBillingNoteZh: '参考视频免费不加收',
      refVideoBillingNoteEn: 'Reference video included free',
    },
  },
  {
    id: 'pixverse-v7',
    vendor: 'pixverse',
    billingType: 'per_second',
    resolutions: ['480p', '720p', '1080p', '2k'],
    capabilities: {
      durationRangeZh: '4-60s',
      durationRangeEn: '4-60s',
      maxRefImages: 30,
      maxRefVideos: 5,
      refVideosNoteZh: '3-30s',
      refVideosNoteEn: '3-30s',
      maxRefAudios: 5,
      refAudiosNoteZh: '多模态素材总计 ≤ 40',
      refAudiosNoteEn: 'Total ref assets ≤ 40',
      firstLastFrame: true,
      firstLastFrameNoteZh: '仅支持首帧（不支持尾帧；6 种固定画幅）',
      firstLastFrameNoteEn: 'First frame only (no last frame; 6 fixed ratios)',
      videoEditExtend: false,
      refVideoBillingNoteZh: '按参考视频实测秒数另计（与同档生成单价相同，未传不收）',
      refVideoBillingNoteEn: 'Extra charge per measured ref video second (same tier rate)',
    },
  },
  {
    id: 'grok-imagine-video-1.5',
    vendor: 'xai',
    billingType: 'per_second',
    resolutions: ['480p', '720p', '1080p'],
    capabilities: {
      durationRangeZh: '1-15s',
      durationRangeEn: '1-15s',
      maxRefImages: 14,
      maxRefVideos: 0,
      maxRefAudios: 0,
      firstLastFrame: true,
      firstLastFrameNoteZh: '尾帧需用 480p 或 720p',
      firstLastFrameNoteEn: 'Last frame requires 480p or 720p',
      videoEditExtend: false,
    },
  },
  {
    id: 'minimax-h3',
    vendor: 'minimax',
    billingType: 'per_second',
    resolutions: ['480p', '768p', '1088p'],
    capabilities: {
      durationRangeZh: '2-30s',
      durationRangeEn: '2-30s',
      maxRefImages: 9,
      maxRefVideos: 3,
      refVideosNoteZh: '免费不加收',
      refVideosNoteEn: 'No extra fee',
      maxRefAudios: 3,
      refAudiosNoteZh: '+ 1 段 driving_audio',
      refAudiosNoteEn: '+ 1 driving_audio track',
      firstLastFrame: true,
      firstLastFrameNoteZh: '首帧 / 尾帧 / 仅尾帧，可与参考素材混用；5 种画幅',
      firstLastFrameNoteEn: 'First / last / last-only frame; mixable with refs',
      videoEditExtend: false,
    },
  },
  {
    id: 'magi2',
    vendor: 'magi',
    billingType: 'per_second',
    resolutions: ['480p', '768p', '1088p'],
    capabilities: {
      durationRangeZh: '2-30s',
      durationRangeEn: '2-30s',
      maxRefImages: 9,
      maxRefVideos: 3,
      refVideosNoteZh: '免费不加收',
      refVideosNoteEn: 'No extra fee',
      maxRefAudios: 3,
      refAudiosNoteZh: '+ 1 段 driving_audio（≤ 15s）',
      refAudiosNoteEn: '+ 1 driving_audio (≤ 15s)',
      firstLastFrame: true,
      firstLastFrameNoteZh: '首帧 / 尾帧 / 仅尾帧，可与参考素材混用；5 种画幅',
      firstLastFrameNoteEn: 'First / last / last-only frame; mixable with refs',
      videoEditExtend: false,
    },
  },
  {
    id: 'magi2-fixed',
    vendor: 'magi',
    billingType: 'per_request',
    resolutions: ['1080p'],
    capabilities: {
      durationRangeZh: '5-30s（按条同价）',
      durationRangeEn: '5-30s (flat per job)',
      maxRefImages: 10,
      maxRefVideos: 5,
      refVideosNoteZh: '2-30s，累计 ≤ 30s，免费不加收',
      refVideosNoteEn: '2-30s, total ≤ 30s, free',
      maxRefAudios: 5,
      refAudiosNoteZh: '2-30s，累计 ≤ 30s，总计 ≤ 20',
      refAudiosNoteEn: '2-30s, total ≤ 30s, total assets ≤ 20',
      firstLastFrame: false,
      firstLastFrameNoteZh: '不支持首尾帧（6 种画幅含 21:9）',
      firstLastFrameNoteEn: 'No first/last frame (6 ratios incl. 21:9)',
      videoEditExtend: false,
      refVideoBillingNoteZh: '参考视频免费不加收',
      refVideoBillingNoteEn: 'Reference video included free',
    },
  },
  {
    id: 'magi2.5-fixed',
    vendor: 'magi',
    billingType: 'per_request',
    resolutions: ['1080p'],
    capabilities: {
      durationRangeZh: '4-30s（按条同价）',
      durationRangeEn: '4-30s (flat per job)',
      maxRefImages: 50,
      refImagesNoteZh: '与首尾帧互斥',
      refImagesNoteEn: 'Mutually exclusive with first/last frame',
      maxRefVideos: 10,
      refVideosNoteZh: '免费不加收，须搭配参考图',
      refVideosNoteEn: 'Free; requires reference image',
      maxRefAudios: 10,
      refAudiosNoteZh: '总计 ≤ 70，须搭配参考图',
      refAudiosNoteEn: 'Total ≤ 70; requires reference image',
      firstLastFrame: true,
      firstLastFrameNoteZh: '首帧或首尾帧过渡；6 种画幅含 21:9',
      firstLastFrameNoteEn: 'First/last frame; 6 ratios incl. 21:9',
      videoEditExtend: false,
      refVideoBillingNoteZh: '参考视频免费不加收',
      refVideoBillingNoteEn: 'Reference video included free',
    },
  },
  {
    id: 'muse-video',
    vendor: 'muse',
    billingType: 'per_second',
    resolutions: ['720p', '1080p'],
    capabilities: {
      durationRangeZh: '4-30s',
      durationRangeEn: '4-30s',
      maxRefImages: 16,
      refImagesNoteZh: '与首尾帧不可混传',
      refImagesNoteEn: 'Cannot mix with first/last frame',
      maxRefVideos: 3,
      maxRefAudios: 0,
      refAudiosNoteZh: '不支持独立音频（支持参考视频原声）',
      refAudiosNoteEn: 'No standalone audio (keeps ref video audio)',
      firstLastFrame: true,
      firstLastFrameNoteZh: '首尾帧 + 全 6 画幅含 21:9',
      firstLastFrameNoteEn: 'First/last frame; 6 ratios incl. 21:9',
      videoEditExtend: false,
    },
  },
  {
    id: '视频超分',
    vendor: 'tools',
    billingType: 'per_second',
    resolutions: ['2×'],
    capabilities: {
      durationRangeZh: '按原视频实测时长',
      durationRangeEn: 'Source video duration',
      maxRefImages: 0,
      refImagesNoteZh: '不适用',
      refImagesNoteEn: 'N/A',
      maxRefVideos: 1,
      refVideosNoteZh: '1 段待超分视频（≤ 200 MB）',
      refVideosNoteEn: '1 source video (≤ 200 MB)',
      maxRefAudios: 0,
      refAudiosNoteZh: '保留原视频音轨',
      refAudiosNoteEn: 'Preserves source audio track',
      firstLastFrame: false,
      firstLastFrameNoteZh: 'multipart 直传待超分 video 文件',
      firstLastFrameNoteEn: 'Direct multipart video upload',
      videoEditExtend: true,
      videoEditExtendNoteZh: '2 倍画质超分',
      videoEditExtendNoteEn: '2× resolution upscaling',
    },
  },
] as const

export const VIDEO_MODEL_IDS: readonly string[] = VIDEO_MODELS.map(m => m.id)

const VIDEO_MODEL_INDEX = new Map<string, VideoModelCatalogItem>(
  VIDEO_MODELS.map(item => [item.id.toLowerCase(), item])
)
const museEntry = VIDEO_MODEL_INDEX.get('muse-video')
if (museEntry) {
  VIDEO_MODEL_INDEX.set('muse-video-2.0', museEntry)
  VIDEO_MODEL_INDEX.set('muse-video-2', museEntry)
}

function normalizeVideoModelName(name: string): string {
  return name.trim().toLowerCase().replace(/^video\//, '')
}

export function getVideoModelSpec(modelName: string): VideoModelCatalogItem | undefined {
  return VIDEO_MODEL_INDEX.get(normalizeVideoModelName(modelName))
}

export function getVideoVendor(modelName: string): VideoVendorSpec | undefined {
  const exact = getVideoModelSpec(modelName)
  if (exact) return VIDEO_VENDOR_MAP[exact.vendor]
  const m = normalizeVideoModelName(modelName)
  if (!m) return undefined
  if (m.startsWith('seedance') || m.includes('seedance')) return VIDEO_VENDOR_MAP.seedance
  if (m.startsWith('kling')) return VIDEO_VENDOR_MAP.kling
  if (m.startsWith('wan') || m.startsWith('happywan')) return VIDEO_VENDOR_MAP.wan
  if (m.startsWith('pixverse')) return VIDEO_VENDOR_MAP.pixverse
  if (m.startsWith('grok-imagine-video') || m.startsWith('grok-video')) return VIDEO_VENDOR_MAP.xai
  if (m.startsWith('gemini-omni') || m.startsWith('veo')) return VIDEO_VENDOR_MAP.google
  if (m.startsWith('minimax-h') || m.startsWith('minimax-video') || m.startsWith('hailuo')) return VIDEO_VENDOR_MAP.minimax
  if (m.startsWith('magi')) return VIDEO_VENDOR_MAP.magi
  if (m.startsWith('muse-video')) return VIDEO_VENDOR_MAP.muse
  if (m.includes('超分') || m.includes('upscale')) return VIDEO_VENDOR_MAP.tools
  return undefined
}

export function getVideoVendorLabel(vendor: VideoVendorSpec, locale: string): string {
  return locale.toLowerCase().startsWith('zh') ? vendor.labelZh : vendor.labelEn
}

export function videoVendorSortOrder(modelName: string): number {
  const vendor = getVideoVendor(modelName)
  if (!vendor) return Number.MAX_SAFE_INTEGER
  return VENDOR_ORDER_INDEX[vendor.id] ?? Number.MAX_SAFE_INTEGER
}

export function getVideoModelsByVendor(vendorId: VideoVendorId): string[] {
  return VIDEO_MODELS.filter(m => m.vendor === vendorId).map(m => m.id)
}

export function matchesVideoVendorQuery(modelName: string, term: string): boolean {
  const vendor = getVideoVendor(modelName)
  if (!vendor) return false
  const q = term.trim().toLowerCase()
  if (!q) return false
  return (
    vendor.labelEn.toLowerCase().includes(q) ||
    vendor.labelZh.toLowerCase().includes(q) ||
    vendor.keywords.some(kw => kw.toLowerCase().includes(q))
  )
}

function hasCustomVideoMetadata(override?: ChannelVideoMetadata | null): boolean {
  if (!override) return false
  return Boolean(
    override.duration_range?.trim() ||
    (override.resolutions && override.resolutions.length > 0) ||
    override.max_ref_images != null ||
    override.ref_images_note?.trim() ||
    override.max_ref_videos != null ||
    override.ref_videos_note?.trim() ||
    override.max_ref_audios != null ||
    override.ref_audios_note?.trim() ||
    override.first_last_frame != null ||
    override.first_last_frame_note?.trim() ||
    override.video_edit_extend != null ||
    override.video_edit_extend_note?.trim() ||
    override.ref_video_billing_note?.trim()
  )
}

/**
 * Resolve display metadata for a video model by merging optional channel-level
 * overrides over the built-in 28-model matrix. Returns undefined when neither a
 * built-in spec nor any custom override exists.
 */
export function resolveVideoDisplayMetadata(
  modelName: string,
  override?: ChannelVideoMetadata | null,
  locale: string = 'zh',
): ResolvedVideoDisplayMetadata | undefined {
  const spec = getVideoModelSpec(modelName)
  const hasOverride = hasCustomVideoMetadata(override)
  if (!spec && !hasOverride) return undefined

  const isZh = locale.toLowerCase().startsWith('zh')
  const caps = spec?.capabilities
  const pickNote = (custom?: string, zh?: string, en?: string) =>
    custom?.trim() || (isZh ? zh : en) || ''

  const resolutions = override?.resolutions && override.resolutions.length > 0
    ? [...override.resolutions]
    : spec ? [...spec.resolutions] : []

  return {
    durationRange: override?.duration_range?.trim() || (caps ? (isZh ? caps.durationRangeZh : caps.durationRangeEn) : ''),
    resolutions,
    maxRefImages: override?.max_ref_images != null ? override.max_ref_images : (caps ? caps.maxRefImages : null),
    refImagesNote: pickNote(override?.ref_images_note, caps?.refImagesNoteZh, caps?.refImagesNoteEn),
    maxRefVideos: override?.max_ref_videos != null ? override.max_ref_videos : (caps ? caps.maxRefVideos : null),
    refVideosNote: pickNote(override?.ref_videos_note, caps?.refVideosNoteZh, caps?.refVideosNoteEn),
    maxRefAudios: override?.max_ref_audios != null ? override.max_ref_audios : (caps ? caps.maxRefAudios : null),
    refAudiosNote: pickNote(override?.ref_audios_note, caps?.refAudiosNoteZh, caps?.refAudiosNoteEn),
    firstLastFrame: override?.first_last_frame != null ? override.first_last_frame : (caps ? caps.firstLastFrame : null),
    firstLastFrameNote: pickNote(override?.first_last_frame_note, caps?.firstLastFrameNoteZh, caps?.firstLastFrameNoteEn),
    videoEditExtend: override?.video_edit_extend != null ? override.video_edit_extend : (caps ? caps.videoEditExtend : null),
    videoEditExtendNote: pickNote(override?.video_edit_extend_note, caps?.videoEditExtendNoteZh, caps?.videoEditExtendNoteEn),
    refVideoBillingNote: pickNote(override?.ref_video_billing_note, caps?.refVideoBillingNoteZh, caps?.refVideoBillingNoteEn),
    hasCustomOverride: hasOverride,
  }
}

/**
 * Build a pre-filled ChannelVideoMetadata snapshot from the built-in catalog so
 * admins can click "Load built-in defaults" and tweak individual fields.
 */
export function buildDefaultChannelVideoMetadata(
  modelName: string,
  locale: string = 'zh',
): ChannelVideoMetadata | null {
  const resolved = resolveVideoDisplayMetadata(modelName, null, locale)
  if (!resolved) return null
  return {
    duration_range: resolved.durationRange || undefined,
    resolutions: resolved.resolutions.length ? [...resolved.resolutions] : undefined,
    max_ref_images: resolved.maxRefImages,
    ref_images_note: resolved.refImagesNote || undefined,
    max_ref_videos: resolved.maxRefVideos,
    ref_videos_note: resolved.refVideosNote || undefined,
    max_ref_audios: resolved.maxRefAudios,
    ref_audios_note: resolved.refAudiosNote || undefined,
    first_last_frame: resolved.firstLastFrame,
    first_last_frame_note: resolved.firstLastFrameNote || undefined,
    video_edit_extend: resolved.videoEditExtend,
    video_edit_extend_note: resolved.videoEditExtendNote || undefined,
    ref_video_billing_note: resolved.refVideoBillingNote || undefined,
  }
}

export function isVideoRefSecondTierLabel(tierLabel?: string | null): boolean {
  return Boolean(tierLabel && tierLabel.trim().toLowerCase().endsWith('-ref-sec'))
}
