<template>
  <BaseDialog
    :show="show"
    :title="title"
    :show-close-button="showCloseButton"
    :close-on-escape="closeOnEscape"
    :close-on-click-outside="closeOnClickOutside"
    :close-label="t('common.close')"
    :width="width"
    :panel-class="width === 'wide' ? 'sm:max-w-[768px]' : 'sm:max-w-[520px]'"
    @close="emit('close')"
  >
    <slot />
    <template v-if="$slots.footer" #footer><slot name="footer" /></template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import BaseDialog from './BaseDialog.vue'

withDefaults(defineProps<{
  show: boolean
  title: string
  showCloseButton?: boolean
  closeOnEscape?: boolean
  closeOnClickOutside?: boolean
  width?: 'normal' | 'wide'
}>(), {
  showCloseButton: true,
  closeOnEscape: true,
  closeOnClickOutside: false,
  width: 'normal'
})

const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()
</script>
