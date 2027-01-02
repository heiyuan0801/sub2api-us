<template>
  <section
    class="plaza-group rounded-xl"
    :class="market ? 'market-group' : ''"
    data-testid="plaza-group-section"
    :data-group-id="group.id"
  >
    <!-- 分组头部:名称/平台/倍率徽章/标签/专属/订阅徽章 + 描述 -->
    <header class="plaza-group-header px-4 py-3.5 sm:px-5">
      <div class="flex flex-wrap items-center gap-2">
        <h3 v-if="pricesOnly" class="min-w-0 break-words text-sm font-semibold text-highlighted">
          {{ group.name.trim() }}
        </h3>
        <GroupBadge
          v-else
          :name="group.name.trim()"
          :platform="group.platform as GroupPlatform"
          :subscription-type="(group.subscription_type || 'standard') as SubscriptionType"
          :rate-multiplier="group.rate_multiplier"
          :user-rate-multiplier="group.user_rate_multiplier ?? null"
          :peak-rate-enabled="group.peak_rate_enabled"
          :peak-start="group.peak_start"
          :peak-end="group.peak_end"
          :peak-rate-multiplier="group.peak_rate_multiplier"
          always-show-rate
        />
        <GroupDisplayTags :tags="group.display_tags" :custom-tags="group.custom_display_tags" />
        <span v-if="group.is_exclusive" class="plaza-chip rounded-md">
          <Icon name="shield" size="xs" class="h-3 w-3" />
          {{ t('modelPlaza.badges.exclusive') }}
        </span>
        <span v-if="group.subscription_type === 'subscription'" class="plaza-chip rounded-md">
          {{ t('modelPlaza.badges.subscription') }}
        </span>
      </div>
      <p v-if="group.description?.trim()" class="plaza-group-copy">
        {{ group.description.trim() }}
      </p>
      <p
        v-if="peakNote"
        class="mt-1.5 inline-flex items-center gap-1 text-xs text-amber-700 dark:text-amber-400"
      >
        <Icon name="clock" size="xs" class="h-3 w-3 shrink-0" />
        <span>{{ peakNote }}</span>
      </p>
      <p
        v-if="independentMediaRateNote"
        class="mt-1.5 flex items-center gap-1 text-xs text-amber-700 dark:text-amber-400"
      >
        <Icon name="infoCircle" size="xs" class="h-3 w-3 shrink-0" />
        <span>{{ independentMediaRateNote }}</span>
      </p>
      <p
        v-if="longContextNote"
        class="mt-1.5 flex items-center gap-1 text-xs text-muted"
      >
        <Icon name="infoCircle" size="xs" class="h-3 w-3 shrink-0" />
        <span>{{ longContextNote }}</span>
      </p>
      <div
        v-if="videoVendorTabs.length > 1"
        class="mt-2.5 flex flex-wrap items-center gap-1.5"
        data-testid="plaza-video-vendor-filter"
      >
        <button
          type="button"
          class="inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 text-xs font-medium transition-colors"
          :class="
            selectedVideoVendor === 'all'
              ? 'border-primary bg-primary/10 text-primary'
              : 'border-default bg-default text-muted hover:text-highlighted'
          "
          @click="selectedVideoVendor = 'all'"
        >
          <span>{{ t('common.all', 'All') }}</span>
          <span class="text-[10px] opacity-75">{{ group.models.length }}</span>
        </button>
        <button
          v-for="tab in videoVendorTabs"
          :key="tab.id"
          type="button"
          class="inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 text-xs font-medium transition-colors"
          :class="
            selectedVideoVendor === tab.id
              ? 'border-primary bg-primary/10 text-primary'
              : 'border-default bg-default text-muted hover:text-highlighted'
          "
          @click="selectedVideoVendor = tab.id"
        >
          <span>{{ tab.label }}</span>
          <span class="text-[10px] opacity-75">{{ tab.count }}</span>
        </button>
      </div>
    </header>

    <!-- 模型价格表:整行(含 hover 底色/分区底色)顶到卡片边缘,左右留白由表格首列/末列的 padding 提供 -->
    <div>
      <PlazaModelPricingTable
        v-if="visibleModels.length > 0"
        :models="visibleModels"
        :prices-only="pricesOnly"
        :model-details="modelDetails"
        :platform="group.platform"
        :rate-multiplier="group.rate_multiplier"
        :user-rate-multiplier="group.user_rate_multiplier ?? null"
        :image-rate-independent="group.image_rate_independent"
        :image-rate-multiplier="group.image_rate_multiplier"
        :video-rate-independent="group.video_rate_independent"
        :video-rate-multiplier="group.video_rate_multiplier"
        :tool-rate-independent="group.tool_rate_independent"
        :tool-rate-multiplier="group.tool_rate_multiplier"
        :peak-window="peakWindow"
        :peak-rate-multiplier="group.peak_rate_multiplier"
        @select-model="emit('selectModel', $event)"
      />
      <p v-else class="px-5 py-4 text-center text-sm text-dimmed">
        {{ t('modelPlaza.detail.noModels') }}
      </p>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, unref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import GroupDisplayTags from '@/components/common/GroupDisplayTags.vue'
import Icon from '@/components/icons/Icon.vue'
import GroupBadge from '@/components/common/GroupBadge.vue'
import PlazaModelPricingTable from './PlazaModelPricingTable.vue'
import type { ModelPlazaGroup, PlazaModel } from '@/api/modelPlaza'
import type { GroupPlatform, SubscriptionType } from '@/types'
import { hasPeakRate, formatPeakRateWindow, serverTimezoneLabel } from '@/utils/peak-rate'
import { VIDEO_VENDORS, getVideoVendor, getVideoVendorLabel, type VideoVendorId } from '@/utils/videoModels'
import { useAppStore } from '@/stores/app'

const props = defineProps<{
  group: ModelPlazaGroup
  market?: boolean
  pricesOnly?: boolean
  modelDetails?: boolean
}>()

const emit = defineEmits<{ selectModel: [model: PlazaModel] }>()

const i18n = useI18n()
const { t } = i18n
const activeLocale = computed(() => String(unref(i18n.locale) || 'en'))
const appStore = useAppStore()

const selectedVideoVendor = ref<'all' | VideoVendorId>('all')

const videoVendorTabs = computed(() => {
  if (props.group.platform !== 'video') return []
  const counts = new Map<VideoVendorId, number>()
  for (const model of props.group.models) {
    const vendor = getVideoVendor(model.name)
    if (vendor) {
      counts.set(vendor.id, (counts.get(vendor.id) ?? 0) + 1)
    }
  }
  return VIDEO_VENDORS.filter(v => counts.has(v.id)).map(v => ({
    id: v.id,
    label: getVideoVendorLabel(v, activeLocale.value),
    count: counts.get(v.id) ?? 0
  }))
})

watch(videoVendorTabs, (tabs) => {
  if (selectedVideoVendor.value !== 'all' && !tabs.some(tab => tab.id === selectedVideoVendor.value)) {
    selectedVideoVendor.value = 'all'
  }
})

const visibleModels = computed(() => {
  if (props.group.platform !== 'video' || selectedVideoVendor.value === 'all') {
    return props.group.models
  }
  const target = selectedVideoVendor.value
  return props.group.models.filter(m => getVideoVendor(m.name)?.id === target)
})

/** 高峰窗口描述(含倍率与服务器时区标注);分组未启用高峰为空串。 */
const peakWindow = computed(() => {
  if (!hasPeakRate(props.group)) return ''
  return formatPeakRateWindow(
    props.group,
    serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset)
  )
})

const peakNote = computed(() => {
  if (!peakWindow.value) return ''
  return t('modelPlaza.detail.peakNote', {
    window: peakWindow.value,
    multiplier: props.group.peak_rate_multiplier
  })
})

/**
 * 分组启用了生图/视频独立倍率时，在组头明确说明这些计费按独立固定倍率计算，
 * 不随分组或个人专属倍率变动，避免与顶部倍率徽章产生误解。
 */
const independentMediaRateNote = computed(() => {
  const items: string[] = []
  if (props.group.image_rate_independent === true) {
    items.push(
      t('modelPlaza.detail.independentRateItemImage', {
        multiplier: props.group.image_rate_multiplier ?? 1
      })
    )
  }
  if (props.group.video_rate_independent === true) {
    items.push(
      t('modelPlaza.detail.independentRateItemVideo', {
        multiplier: Math.max(0, props.group.video_rate_multiplier ?? 1)
      })
    )
  }
  if (props.group.platform === 'deepseek' && props.group.tool_rate_independent === true) {
    items.push(
      t('modelPlaza.detail.independentRateItemTool', {
        multiplier: Math.max(0, props.group.tool_rate_multiplier ?? 1)
      })
    )
  }
  if (items.length === 0) return ''
  return t('modelPlaza.detail.independentRateNote', { items: items.join(' · ') })
})

/**
 * 分组关闭了长上下文阶梯、但组内有模型官方带阶梯时提示:实付列只展示基础档,
 * 官方阶梯仅供参考。字段缺失(旧后端)不提示。
 */
const longContextNote = computed(() => {
  if (props.group.long_context_pricing_enabled !== false) return ''
  const hasOfficialLadder = props.group.models.some(
    (m) => (m.official_pricing?.intervals?.length ?? 0) > 1
  )
  return hasOfficialLadder
    ? t(props.pricesOnly ? 'publicSite.models.baseContextPrice' : 'modelPlaza.detail.longContextDisabledNote')
    : ''
})
</script>

<style scoped>
.plaza-group {
  min-width: 0;
  overflow: hidden;
  border: 1px solid var(--signal-line, var(--ui-border));
  background: var(--signal-surface, var(--ui-bg));
  color: var(--signal-text, var(--ui-text-highlighted));
  box-shadow: var(--signal-shadow, none);
}

.plaza-group-header {
  border-bottom: 1px solid var(--signal-line, var(--ui-border));
  background: var(--signal-surface, var(--ui-bg));
}

/* One hairline card: no heavy top rule on the header; subtle shadow in light mode only. */
.console-signal .plaza-group .plaza-group-header {
  border-top: 0;
}

.plaza-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-height: 22px;
  padding: 0 8px;
  background: var(--signal-raised, var(--ui-bg-muted));
  color: var(--signal-muted, var(--ui-text-muted));
  font-size: 12px;
  font-weight: 500;
}

.plaza-group-copy {
  margin-top: 8px;
  color: var(--signal-muted, var(--ui-text-muted));
  font-size: 13px;
  line-height: 1.55;
}

.plaza-group :deep(thead) {
  background: var(--signal-raised, var(--ui-bg-muted));
}

.plaza-group :deep(th) {
  letter-spacing: 0;
}

.market-group {
  min-width: 0;
  border-color: var(--market-line, var(--ui-border));
  border-radius: calc(var(--ui-radius) * 3);
  background: var(--market-surface, var(--ui-bg));
  color: var(--market-ink, var(--ui-text-highlighted));
  box-shadow: none;
}

.market-group .plaza-group-header {
  border-bottom: 1px solid var(--market-line, var(--ui-border));
  background: var(--market-soft, var(--ui-bg-muted));
}

.market-group :deep(.plaza-pricing-table) {
  --pz-title: currentColor;
  --pz-bg: transparent;
  --pz-bg-hover: var(--market-soft, var(--ui-bg-muted));
}

.market-group :deep(.pz-title) {
  border-color: var(--market-line, var(--ui-border));
}

.market-group :deep(.pz-unit) {
  color: var(--market-muted, var(--ui-text-muted));
}

.market-group :deep(tbody button) {
  color: inherit;
}
</style>

<style>
html:not(.dark) .console-signal .plaza-group {
  box-shadow: 0 1px 2px rgba(10, 10, 10, 0.05);
}
</style>
