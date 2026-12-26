<template>
  <div
    v-if="items.length > 0"
    class="flex flex-wrap items-center gap-2"
    :data-testid="`${testIdPrefix}-pending-images`"
  >
    <div
      v-for="(item, index) in items"
      :key="item.uid"
      class="group relative h-16 w-16 shrink-0 overflow-hidden rounded-lg border border-default bg-elevated"
      :data-testid="`${testIdPrefix}-pending-image-${index}`"
    >
      <button
        type="button"
        class="block h-full w-full cursor-zoom-in focus-visible:outline-2 focus-visible:outline-primary"
        :aria-label="t('tickets.viewFullImage', { name: item.name })"
        :title="`${item.name} (${formatTicketFileSize(item.size)})`"
        @click="$emit('preview', item)"
      >
        <img
          :src="item.previewUrl"
          :alt="item.name"
          class="h-full w-full object-cover"
        />
      </button>

      <button
        type="button"
        class="absolute right-0.5 top-0.5 inline-flex h-5 w-5 items-center justify-center rounded-full bg-black/75 text-white transition-colors hover:bg-black focus-visible:outline-2 focus-visible:outline-white disabled:cursor-not-allowed disabled:opacity-50"
        :disabled="disabled"
        :aria-label="t('tickets.removeImage', { name: item.name })"
        :data-testid="`${testIdPrefix}-remove-image-${index}`"
        @click.stop="$emit('remove', item.uid)"
      >
        <UIcon name="i-kubai-x" class="size-3" aria-hidden="true" />
      </button>

      <span
        class="pointer-events-none absolute inset-x-0 bottom-0 truncate bg-black/60 px-1 py-0.5 text-[10px] leading-tight text-white"
      >
        {{ formatTicketFileSize(item.size) }}
      </span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { formatTicketFileSize, type PendingTicketImage } from '@/utils/ticketImages'

withDefaults(
  defineProps<{
    items: PendingTicketImage[]
    disabled?: boolean
    testIdPrefix?: string
  }>(),
  {
    disabled: false,
    testIdPrefix: 'ticket',
  }
)

defineEmits<{
  (e: 'remove', uid: string): void
  (e: 'preview', item: PendingTicketImage): void
}>()

const { t } = useI18n()
</script>
