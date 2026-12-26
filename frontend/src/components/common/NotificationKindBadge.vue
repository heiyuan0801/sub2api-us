<template>
  <UBadge :color="appearance.color" variant="subtle" size="sm" class="gap-1 whitespace-nowrap">
    <Icon :name="appearance.icon" size="xs" aria-hidden="true" />
    <span>{{ t(`operations.kind.${kind || 'system'}`) }}</span>
  </UBadge>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { NotificationKind } from '@/types/operations'

const props = defineProps<{ kind?: NotificationKind }>()
const { t } = useI18n()
const appearances = {
  price_increase: { icon: 'arrowUp', color: 'error' },
  price_decrease: { icon: 'arrowDown', color: 'success' },
  new_plan: { icon: 'sparkles', color: 'primary' },
  new_group: { icon: 'sparkles', color: 'primary' },
  plan_unlisted: { icon: 'inbox', color: 'warning' },
  group_unlisted: { icon: 'inbox', color: 'warning' },
  activity: { icon: 'gift', color: 'warning' },
  system: { icon: 'bell', color: 'neutral' },
} as const satisfies Record<NotificationKind, { icon: string; color: 'error' | 'success' | 'primary' | 'warning' | 'neutral' }>
const appearance = computed(() => appearances[props.kind ?? 'system'] ?? appearances.system)
</script>
