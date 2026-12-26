<template>
  <BaseDialog
    :show="visible"
    :title="activeItem?.name || t('tickets.imagePreviewTitle')"
    width="wide"
    panel-class="ticket-image-preview-modal"
    @close="handleClose"
  >
    <template #title-extra>
      <span
        v-if="metaLabel"
        class="shrink-0 text-xs font-normal text-muted"
      >
        {{ metaLabel }}
      </span>
      <span
        v-if="items.length > 1"
        class="shrink-0 text-xs font-normal tabular-nums text-muted"
      >
        ({{ currentIndex + 1 }}/{{ items.length }})
      </span>
    </template>

    <div
      class="flex flex-col items-center gap-3"
      data-testid="ticket-image-preview-modal"
    >
      <div
        class="relative flex max-h-[75vh] w-full items-center justify-center overflow-auto rounded-xl border border-default bg-elevated/60 p-2 sm:p-4"
      >
        <img
          v-if="activeItem?.url"
          :src="activeItem.url"
          :alt="activeItem.name"
          class="max-h-[70vh] max-w-full rounded-lg object-contain"
          data-testid="ticket-image-preview-img"
        />
      </div>

      <div
        v-if="items.length > 1"
        class="flex items-center justify-center gap-2"
      >
        <UButton
          type="button"
          color="neutral"
          variant="outline"
          size="sm"
          icon="i-kubai-chevron-left"
          :disabled="currentIndex <= 0"
          data-testid="ticket-image-preview-prev"
          @click="goTo(currentIndex - 1)"
        >
          {{ t('tickets.prevImage') }}
        </UButton>
        <UButton
          type="button"
          color="neutral"
          variant="outline"
          size="sm"
          trailing-icon="i-kubai-chevron-right"
          :disabled="currentIndex >= items.length - 1"
          data-testid="ticket-image-preview-next"
          @click="goTo(currentIndex + 1)"
        >
          {{ t('tickets.nextImage') }}
        </UButton>
      </div>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { formatTicketFileSize } from '@/utils/ticketImages'

export interface TicketPreviewImageItem {
  url: string
  name: string
  size?: number
  width?: number
  height?: number
}

const props = withDefaults(
  defineProps<{
    visible: boolean
    items: TicketPreviewImageItem[]
    initialIndex?: number
  }>(),
  {
    initialIndex: 0,
  }
)

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'close'): void
}>()

const { t } = useI18n()

const currentIndex = ref(0)

watch(
  () => [props.visible, props.initialIndex, props.items.length],
  () => {
    if (!props.visible) return
    const clamped = Math.min(
      Math.max(0, props.initialIndex ?? 0),
      Math.max(0, props.items.length - 1)
    )
    currentIndex.value = clamped
  },
  { immediate: true }
)

const activeItem = computed(() => props.items[currentIndex.value] ?? null)

const metaLabel = computed(() => {
  const item = activeItem.value
  if (!item) return ''
  const parts: string[] = []
  if (item.width && item.height) {
    parts.push(`${item.width}×${item.height}`)
  }
  if (item.size && item.size > 0) {
    parts.push(formatTicketFileSize(item.size))
  }
  return parts.join(' · ')
})

const goTo = (index: number) => {
  if (index >= 0 && index < props.items.length) {
    currentIndex.value = index
  }
}

const handleClose = () => {
  emit('update:visible', false)
  emit('close')
}
</script>
