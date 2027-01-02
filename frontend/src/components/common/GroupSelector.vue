<template>
  <div>
    <label class="mb-1.5 block text-sm font-medium text-default">
      {{ t('admin.users.groups') }}
      <span class="font-normal text-dimmed tabular-nums">{{ t('common.selectedCount', { count: modelValue.length }) }}</span>
    </label>
    <div
      v-if="isSearchable"
      class="flex items-center gap-2 rounded-t-lg border border-b-0 border-default bg-muted px-3 py-2"
    >
      <Icon name="search" size="sm" class="shrink-0 text-dimmed" />
      <input
        v-model="searchText"
        type="text"
        :placeholder="t('common.searchPlaceholder')"
        class="flex-1 bg-transparent text-sm text-highlighted placeholder:text-dimmed focus:outline-none"
      />
    </div>
    <div
      :class="[
        'grid max-h-32 grid-cols-2 gap-1 overflow-y-auto border border-default bg-muted p-2',
        isSearchable ? 'rounded-b-lg border-t-0' : 'rounded-lg'
      ]"
    >
      <label
        v-for="group in filteredGroups"
        :key="group.id"
        class="flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 transition-colors hover:bg-default"
        :title="group.rate_multiplier == null ? group.name : t('admin.groups.rateAndAccounts', { rate: group.rate_multiplier, count: group.account_count || 0 })"
      >
        <input
          type="checkbox"
          :value="group.id"
          :checked="modelValue.includes(group.id)"
          @change="handleChange(group.id, ($event.target as HTMLInputElement).checked)"
          class="size-3.5 shrink-0 rounded border-accented accent-primary focus-visible:outline-2 focus-visible:outline-primary"
        />
        <GroupBadge
          :name="group.name"
          :display-tags="group.display_tags"
          :custom-display-tags="group.custom_display_tags"
          :platform="group.platform"
          :subscription-type="group.subscription_type || undefined"
          :rate-multiplier="group.rate_multiplier == null ? undefined : group.rate_multiplier"
          class="min-w-0 flex-1"
        />
        <span class="shrink-0 text-xs text-dimmed tabular-nums">{{ group.account_count || 0 }}</span>
      </label>
      <div
        v-if="filteredGroups.length === 0"
        class="col-span-2 py-2 text-center text-sm text-muted"
      >
        {{ t('common.noGroupsAvailable') }}
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import GroupBadge from './GroupBadge.vue'
import Icon from '@/components/icons/Icon.vue'
import type { Group, GroupPlatform } from '@/types'
import { useAuthStore } from '@/stores'

const { t } = useI18n()
const authStore = useAuthStore()

interface Props {
  modelValue: number[]
  groups: (Group & { account_count?: number })[]
  platform?: GroupPlatform // Optional platform filter
  platforms?: GroupPlatform[] // Optional multi-platform filter (keeps groups compatible with all)
  mixedScheduling?: boolean // For antigravity accounts: allow anthropic/gemini groups
  searchable?: boolean | 'auto'
}

const props = withDefaults(defineProps<Props>(), {
  searchable: 'auto'
})
const emit = defineEmits<{
  'update:modelValue': [value: number[]]
}>()

const searchText = ref('')

const isSearchable = computed(() => {
  if (props.searchable === 'auto') return props.groups.length > 5
  return props.searchable
})

const effectivePlatforms = computed<GroupPlatform[]>(() => {
  if (props.platforms && props.platforms.length > 0) {
    const normalized = Array.from(new Set(props.platforms.filter(Boolean)))
    if (normalized.length > 0) return normalized
  }
  return props.platform ? [props.platform] : []
})

// Filter groups by mode and platform compatibility
const compatibleGroups = computed(() => {
  let result = authStore.isSimpleMode
    ? props.groups.filter((g) => g.platform !== 'composite')
    : props.groups
  if (effectivePlatforms.value.length === 1) {
    const targetPlatform = effectivePlatforms.value[0]
    // antigravity 账户启用混合调度后，可选择 anthropic/gemini 分组
    if (targetPlatform === 'antigravity' && props.mixedScheduling) {
      result = result.filter(
        (g) => g.platform === 'antigravity' || g.platform === 'anthropic' || g.platform === 'gemini' || g.platform === 'composite'
      )
    } else {
      // 默认：只能选择同 platform 的分组；composite 分组可接收任意具体平台账号
      result = result.filter((g) => g.platform === targetPlatform || g.platform === 'composite')
    }
  } else if (effectivePlatforms.value.length > 1) {
    result = result.filter((g) => g.platform === 'composite')
  }
  return result
})

const filteredGroups = computed(() => {
  let result = compatibleGroups.value
  if (isSearchable.value && searchText.value) {
    const q = searchText.value.toLowerCase()
    result = result.filter(
      (g) => g.name.toLowerCase().includes(q) || g.description?.toLowerCase().includes(q)
    )
  }
  return result
})

watch(
  () => [authStore.isSimpleMode, compatibleGroups.value, props.modelValue] as const,
  () => {
    const shouldPrune = authStore.isSimpleMode || effectivePlatforms.value.length > 0
    if (!shouldPrune || props.groups.length === 0) return
    const knownIDs = new Set(props.groups.map((group) => group.id))
    const visibleIDs = new Set(compatibleGroups.value.map((group) => group.id))
    const cleaned = props.modelValue.filter((id) => (
      authStore.isSimpleMode ? visibleIDs.has(id) : !knownIDs.has(id) || visibleIDs.has(id)
    ))
    if (cleaned.length !== props.modelValue.length) emit('update:modelValue', cleaned)
  },
  { immediate: true, deep: true }
)

const handleChange = (groupId: number, checked: boolean) => {
  const newValue = checked
    ? [...props.modelValue, groupId]
    : props.modelValue.filter((id) => id !== groupId)
  emit('update:modelValue', newValue)
}
</script>
