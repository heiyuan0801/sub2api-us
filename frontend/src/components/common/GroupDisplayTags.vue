<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { groupDisplayTags, type CustomGroupDisplayTag, type GroupDisplayTag } from '@/constants/groupDisplayTags'

const props = defineProps<{
  tags?: readonly GroupDisplayTag[] | null
  customTags?: readonly CustomGroupDisplayTag[] | null
}>()
const { t } = useI18n()

const colors = {
  blue: 'bg-blue-500/12 text-blue-700 ring-1 ring-inset ring-blue-500/20 dark:bg-blue-400/15 dark:text-blue-300 dark:ring-blue-400/25',
  violet: 'bg-violet-500/12 text-violet-700 ring-1 ring-inset ring-violet-500/20 dark:bg-violet-400/15 dark:text-violet-300 dark:ring-violet-400/25',
  emerald: 'bg-emerald-500/12 text-emerald-700 ring-1 ring-inset ring-emerald-500/20 dark:bg-emerald-400/15 dark:text-emerald-300 dark:ring-emerald-400/25',
  orange: 'bg-orange-500/12 text-orange-700 ring-1 ring-inset ring-orange-500/20 dark:bg-orange-400/15 dark:text-orange-300 dark:ring-orange-400/25',
  rose: 'bg-rose-500/12 text-rose-700 ring-1 ring-inset ring-rose-500/20 dark:bg-rose-400/15 dark:text-rose-300 dark:ring-rose-400/25',
  slate: 'bg-elevated text-default ring-1 ring-inset ring-default',
}

const icons = {
  tag: 'i-kubai-badge',
  star: 'i-kubai-star',
  flame: 'i-kubai-flame',
  sparkles: 'i-kubai-sparkles',
  bolt: 'i-kubai-zap',
  shield: 'i-kubai-shield',
  gem: 'i-kubai-trophy',
} as const

const presets = {
  recommended: { icon: icons.star, color: colors.violet },
  popular: { icon: icons.flame, color: colors.orange },
  new: { icon: icons.sparkles, color: colors.emerald },
}

const visibleTags = computed(() => [
  ...groupDisplayTags.filter(tag => props.tags?.includes(tag)).map(tag => ({
    key: tag,
    label: t('planOps.tags.' + tag),
    ...presets[tag],
  })),
  ...(props.customTags ?? []).filter(tag => tag.label.trim()).map(tag => ({
    key: `custom-${tag.label}`,
    label: tag.label,
    icon: icons[tag.icon] ?? icons.tag,
    color: colors[tag.color] ?? colors.slate,
  })),
])
</script>

<template>
  <span v-if="visibleTags.length" class="inline-flex max-w-full flex-wrap items-center gap-1 align-middle">
    <span
      v-for="tag in visibleTags"
      :key="tag.key"
      class="inline-flex min-w-0 max-w-full items-center gap-1 rounded-sm px-1.5 py-0.5 text-[11px] font-semibold leading-4"
      :class="tag.color"
    >
      <UIcon :name="tag.icon" class="size-3 shrink-0" aria-hidden="true" />
      <span class="[overflow-wrap:anywhere]">{{ tag.label }}</span>
    </span>
  </span>
</template>
