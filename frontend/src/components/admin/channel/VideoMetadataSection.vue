<template>
  <div
    class="mt-3 rounded-lg border border-gray-200 bg-white/70 p-3 dark:border-dark-600 dark:bg-dark-900/40"
    data-testid="video-display-metadata"
  >
    <div class="flex flex-wrap items-center justify-between gap-2">
      <button
        type="button"
        class="flex items-center gap-1.5 text-left text-xs font-medium text-gray-700 hover:text-gray-900 dark:text-gray-200 dark:hover:text-white"
        @click="expanded = !expanded"
      >
        <Icon
          :name="expanded ? 'chevronDown' : 'chevronRight'"
          size="xs"
          class="text-gray-400"
        />
        <span>{{ t('admin.channels.form.videoMetadataTitle') }}</span>
        <span
          v-if="hasCustomValues"
          class="rounded-full bg-primary-100 px-2 py-0.5 text-[11px] font-medium text-primary-700 dark:bg-primary-900/30 dark:text-primary-300"
        >
          {{ t('admin.channels.form.videoMetadataCustomized') }}
        </span>
        <span
          v-else
          class="rounded-full bg-gray-100 px-2 py-0.5 text-[11px] font-normal text-gray-500 dark:bg-dark-700 dark:text-gray-400"
        >
          {{ t('admin.channels.form.videoMetadataInheriting') }}
        </span>
      </button>

      <div class="flex items-center gap-2">
        <button
          v-if="primaryBuiltInModel"
          type="button"
          class="text-xs text-primary-600 hover:text-primary-700 dark:text-primary-400"
          data-testid="video-metadata-load-defaults"
          @click="loadBuiltInDefaults"
        >
          {{ t('admin.channels.form.videoMetadataLoadDefaults') }}
        </button>
        <button
          v-if="hasCustomValues"
          type="button"
          class="text-xs text-gray-500 hover:text-red-500"
          data-testid="video-metadata-reset"
          @click="resetToDefaults"
        >
          {{ t('admin.channels.form.videoMetadataReset') }}
        </button>
      </div>
    </div>

    <p class="mt-1 text-xs text-gray-400">
      {{ t('admin.channels.form.videoMetadataHint') }}
    </p>

    <div v-if="expanded" class="mt-3 space-y-3">
      <!-- Row 1: Duration range + Resolutions -->
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <div>
          <label class="text-xs font-medium text-gray-500 dark:text-gray-400">
            {{ t('admin.channels.form.videoDurationRange') }}
          </label>
          <input
            :value="current.duration_range"
            type="text"
            class="input mt-1 text-xs"
            :placeholder="builtInPreview?.durationRange || '4-30s'"
            data-testid="video-meta-duration"
            @input="updateField('duration_range', ($event.target as HTMLInputElement).value)"
          />
        </div>

        <div>
          <label class="text-xs font-medium text-gray-500 dark:text-gray-400">
            {{ t('admin.channels.form.videoResolutions') }}
          </label>
          <input
            :value="resolutionsText"
            type="text"
            class="input mt-1 text-xs"
            :placeholder="builtInPreview?.resolutions?.join(', ') || '480p, 720p, 1080p, 4k'"
            data-testid="video-meta-resolutions"
            @input="updateResolutions(($event.target as HTMLInputElement).value)"
          />
          <div class="mt-1.5 flex flex-wrap gap-1">
            <button
              v-for="res in RESOLUTION_PRESETS"
              :key="res"
              type="button"
              class="rounded border px-1.5 py-0.5 text-[11px] transition-colors"
              :class="hasResolution(res)
                ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-400 dark:bg-primary-900/30 dark:text-primary-300'
                : 'border-gray-200 bg-gray-50 text-gray-500 hover:border-gray-300 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-400'"
              @click="toggleResolution(res)"
            >
              {{ res }}
            </button>
          </div>
        </div>
      </div>

      <!-- Row 2: Multimodal Reference Limits (Image / Video / Audio) -->
      <div class="grid grid-cols-1 gap-3 md:grid-cols-3">
        <div class="space-y-1.5 rounded border border-gray-100 p-2 dark:border-dark-700">
          <label class="block text-xs font-medium text-gray-500 dark:text-gray-400">
            {{ t('admin.channels.form.videoMaxRefImages') }}
          </label>
          <input
            :value="current.max_ref_images ?? ''"
            type="number"
            min="0"
            step="1"
            class="input text-xs"
            :placeholder="builtInPreview?.maxRefImages != null ? String(builtInPreview.maxRefImages) : '0'"
            data-testid="video-meta-max-ref-images"
            @input="updateNumberField('max_ref_images', ($event.target as HTMLInputElement).value)"
          />
          <input
            :value="current.ref_images_note"
            type="text"
            class="input text-xs"
            :placeholder="builtInPreview?.refImagesNote || t('admin.channels.form.videoOptionalNotePlaceholder')"
            @input="updateField('ref_images_note', ($event.target as HTMLInputElement).value)"
          />
        </div>

        <div class="space-y-1.5 rounded border border-gray-100 p-2 dark:border-dark-700">
          <label class="block text-xs font-medium text-gray-500 dark:text-gray-400">
            {{ t('admin.channels.form.videoMaxRefVideos') }}
          </label>
          <input
            :value="current.max_ref_videos ?? ''"
            type="number"
            min="0"
            step="1"
            class="input text-xs"
            :placeholder="builtInPreview?.maxRefVideos != null ? String(builtInPreview.maxRefVideos) : '0'"
            data-testid="video-meta-max-ref-videos"
            @input="updateNumberField('max_ref_videos', ($event.target as HTMLInputElement).value)"
          />
          <input
            :value="current.ref_videos_note"
            type="text"
            class="input text-xs"
            :placeholder="builtInPreview?.refVideosNote || t('admin.channels.form.videoOptionalNotePlaceholder')"
            @input="updateField('ref_videos_note', ($event.target as HTMLInputElement).value)"
          />
        </div>

        <div class="space-y-1.5 rounded border border-gray-100 p-2 dark:border-dark-700">
          <label class="block text-xs font-medium text-gray-500 dark:text-gray-400">
            {{ t('admin.channels.form.videoMaxRefAudios') }}
          </label>
          <input
            :value="current.max_ref_audios ?? ''"
            type="number"
            min="0"
            step="1"
            class="input text-xs"
            :placeholder="builtInPreview?.maxRefAudios != null ? String(builtInPreview.maxRefAudios) : '0'"
            data-testid="video-meta-max-ref-audios"
            @input="updateNumberField('max_ref_audios', ($event.target as HTMLInputElement).value)"
          />
          <input
            :value="current.ref_audios_note"
            type="text"
            class="input text-xs"
            :placeholder="builtInPreview?.refAudiosNote || t('admin.channels.form.videoOptionalNotePlaceholder')"
            @input="updateField('ref_audios_note', ($event.target as HTMLInputElement).value)"
          />
        </div>
      </div>

      <!-- Row 3: First/Last Frame + Edit/Extend -->
      <div class="grid grid-cols-1 gap-3 md:grid-cols-2">
        <div class="space-y-1.5 rounded border border-gray-100 p-2 dark:border-dark-700">
          <div class="flex items-center justify-between gap-2">
            <label class="text-xs font-medium text-gray-500 dark:text-gray-400">
              {{ t('admin.channels.form.videoFirstLastFrame') }}
            </label>
            <select
              :value="current.first_last_frame"
              class="input w-32 py-1 text-xs"
              data-testid="video-meta-first-last-frame"
              @change="updateTriState('first_last_frame', ($event.target as HTMLSelectElement).value)"
            >
              <option value="inherit">{{ t('admin.channels.form.videoCapabilityInherit') }}</option>
              <option value="supported">{{ t('admin.channels.form.videoCapabilitySupported') }}</option>
              <option value="unsupported">{{ t('admin.channels.form.videoCapabilityUnsupported') }}</option>
            </select>
          </div>
          <input
            :value="current.first_last_frame_note"
            type="text"
            class="input text-xs"
            :placeholder="builtInPreview?.firstLastFrameNote || t('admin.channels.form.videoFirstLastFrameNotePlaceholder')"
            @input="updateField('first_last_frame_note', ($event.target as HTMLInputElement).value)"
          />
        </div>

        <div class="space-y-1.5 rounded border border-gray-100 p-2 dark:border-dark-700">
          <div class="flex items-center justify-between gap-2">
            <label class="text-xs font-medium text-gray-500 dark:text-gray-400">
              {{ t('admin.channels.form.videoEditExtend') }}
            </label>
            <select
              :value="current.video_edit_extend"
              class="input w-32 py-1 text-xs"
              data-testid="video-meta-edit-extend"
              @change="updateTriState('video_edit_extend', ($event.target as HTMLSelectElement).value)"
            >
              <option value="inherit">{{ t('admin.channels.form.videoCapabilityInherit') }}</option>
              <option value="supported">{{ t('admin.channels.form.videoCapabilitySupported') }}</option>
              <option value="unsupported">{{ t('admin.channels.form.videoCapabilityUnsupported') }}</option>
            </select>
          </div>
          <input
            :value="current.video_edit_extend_note"
            type="text"
            class="input text-xs"
            :placeholder="builtInPreview?.videoEditExtendNote || t('admin.channels.form.videoEditExtendNotePlaceholder')"
            @input="updateField('video_edit_extend_note', ($event.target as HTMLInputElement).value)"
          />
        </div>
      </div>

      <!-- Row 4: Ref video billing note -->
      <div>
        <label class="text-xs font-medium text-gray-500 dark:text-gray-400">
          {{ t('admin.channels.form.videoRefBillingNote') }}
        </label>
        <input
          :value="current.ref_video_billing_note"
          type="text"
          class="input mt-1 text-xs"
          :placeholder="builtInPreview?.refVideoBillingNote || t('admin.channels.form.videoRefBillingNotePlaceholder')"
          data-testid="video-meta-ref-billing-note"
          @input="updateField('ref_video_billing_note', ($event.target as HTMLInputElement).value)"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import {
  buildDefaultChannelVideoMetadata,
  getVideoModelSpec,
  resolveVideoDisplayMetadata,
} from '@/utils/videoModels'
import {
  apiVideoMetadataToForm,
  createDefaultVideoMetadataForm,
  hasVideoMetadataFormValues,
  type VideoMetadataFormEntry,
} from './types'

const RESOLUTION_PRESETS = ['360p', '480p', '720p', '768p', '1080p', '1088p', '2k', '4k', '2×'] as const

const props = defineProps<{
  modelValue?: VideoMetadataFormEntry | null
  models: string[]
}>()

const emit = defineEmits<{
  'update:modelValue': [value: VideoMetadataFormEntry | null]
}>()

const { t, locale } = useI18n()

const current = computed<VideoMetadataFormEntry>(() =>
  props.modelValue ?? createDefaultVideoMetadataForm()
)

const hasCustomValues = computed(() => hasVideoMetadataFormValues(props.modelValue))
const expanded = ref(hasCustomValues.value)

const primaryBuiltInModel = computed(() =>
  props.models.find(m => Boolean(getVideoModelSpec(m))) || ''
)

const builtInPreview = computed(() =>
  primaryBuiltInModel.value
    ? resolveVideoDisplayMetadata(primaryBuiltInModel.value, null, String(locale.value || 'zh'))
    : undefined
)

const resolutionsText = computed(() => (current.value.resolutions || []).join(', '))

function hasResolution(res: string): boolean {
  const target = res.toLowerCase()
  return (current.value.resolutions || []).some(r => r.toLowerCase() === target)
}

function emitNext(next: VideoMetadataFormEntry) {
  emit('update:modelValue', hasVideoMetadataFormValues(next) ? next : null)
}

function updateField<K extends keyof VideoMetadataFormEntry>(field: K, value: VideoMetadataFormEntry[K]) {
  emitNext({ ...current.value, [field]: value })
}

function updateNumberField(field: 'max_ref_images' | 'max_ref_videos' | 'max_ref_audios', raw: string) {
  emitNext({ ...current.value, [field]: raw === '' ? null : raw })
}

function updateTriState(field: 'first_last_frame' | 'video_edit_extend', raw: string) {
  const value: VideoMetadataFormEntry['first_last_frame'] =
    raw === 'supported' || raw === 'unsupported' ? raw : 'inherit'
  emitNext({ ...current.value, [field]: value })
}

function updateResolutions(raw: string) {
  const parts = raw
    .split(/[,，/\s]+/)
    .map(s => s.trim())
    .filter(Boolean)
  emitNext({ ...current.value, resolutions: Array.from(new Set(parts)) })
}

function toggleResolution(res: string) {
  const list = [...(current.value.resolutions || [])]
  const idx = list.findIndex(r => r.toLowerCase() === res.toLowerCase())
  if (idx >= 0) list.splice(idx, 1)
  else list.push(res)
  emitNext({ ...current.value, resolutions: list })
}

function loadBuiltInDefaults() {
  if (!primaryBuiltInModel.value) return
  const preset = buildDefaultChannelVideoMetadata(primaryBuiltInModel.value, String(locale.value || 'zh'))
  if (!preset) return
  expanded.value = true
  emit('update:modelValue', apiVideoMetadataToForm(preset))
}

function resetToDefaults() {
  emit('update:modelValue', null)
}
</script>
