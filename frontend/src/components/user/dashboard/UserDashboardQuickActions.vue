<template>
  <div class="overflow-hidden rounded-xl border border-default bg-default">
    <div class="border-b border-default px-5 py-3.5">
      <h2 class="text-sm font-semibold text-highlighted">{{ t('dashboard.quickActions') }}</h2>
    </div>
    <div class="space-y-2 p-4">
      <button
        type="button"
        class="group flex w-full items-center gap-3 rounded-lg border border-default bg-default p-3 text-left transition-colors hover:bg-elevated/60"
        @click="router.push('/keys')"
      >
        <div class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-elevated/80 text-toned ring-1 ring-inset ring-default transition-colors group-hover:text-highlighted">
          <Icon name="key" size="sm" />
        </div>
        <div class="min-w-0 flex-1">
          <p class="truncate text-sm font-medium text-highlighted">{{ t('dashboard.createApiKey') }}</p>
          <p class="truncate text-xs text-muted">{{ t('dashboard.generateNewKey') }}</p>
        </div>
        <Icon
          name="chevronRight"
          size="sm"
          class="shrink-0 text-muted transition-transform group-hover:translate-x-0.5 group-hover:text-highlighted"
        />
      </button>

      <button
        type="button"
        class="group flex w-full items-center gap-3 rounded-lg border border-default bg-default p-3 text-left transition-colors hover:bg-elevated/60"
        @click="router.push('/usage')"
      >
        <div class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-elevated/80 text-toned ring-1 ring-inset ring-default transition-colors group-hover:text-highlighted">
          <Icon name="chart" size="sm" />
        </div>
        <div class="min-w-0 flex-1">
          <p class="truncate text-sm font-medium text-highlighted">{{ t('dashboard.viewUsage') }}</p>
          <p class="truncate text-xs text-muted">{{ t('dashboard.checkDetailedLogs') }}</p>
        </div>
        <Icon
          name="chevronRight"
          size="sm"
          class="shrink-0 text-muted transition-transform group-hover:translate-x-0.5 group-hover:text-highlighted"
        />
      </button>

      <button
        v-if="canUseBatchImage"
        type="button"
        class="group flex w-full items-center gap-3 rounded-lg border border-default bg-default p-3 text-left transition-colors hover:bg-elevated/60"
        @click="router.push('/batch-image')"
      >
        <div class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-elevated/80 text-toned ring-1 ring-inset ring-default transition-colors group-hover:text-highlighted">
          <Icon name="sparkles" size="sm" />
        </div>
        <div class="min-w-0 flex-1">
          <p class="truncate text-sm font-medium text-highlighted">{{ t('dashboard.batchImageAgent') }}</p>
          <p class="truncate text-xs text-muted">{{ t('dashboard.batchImageAgentDesc') }}</p>
        </div>
        <Icon
          name="chevronRight"
          size="sm"
          class="shrink-0 text-muted transition-transform group-hover:translate-x-0.5 group-hover:text-highlighted"
        />
      </button>

      <button
        type="button"
        class="group flex w-full items-center gap-3 rounded-lg border border-default bg-default p-3 text-left transition-colors hover:bg-elevated/60"
        @click="router.push('/redeem')"
      >
        <div class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-elevated/80 text-toned ring-1 ring-inset ring-default transition-colors group-hover:text-highlighted">
          <Icon name="gift" size="sm" />
        </div>
        <div class="min-w-0 flex-1">
          <p class="truncate text-sm font-medium text-highlighted">{{ t('dashboard.redeemCode') }}</p>
          <p class="truncate text-xs text-muted">{{ t('dashboard.addBalanceWithCode') }}</p>
        </div>
        <Icon
          name="chevronRight"
          size="sm"
          class="shrink-0 text-muted transition-transform group-hover:translate-x-0.5 group-hover:text-highlighted"
        />
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useBatchImageAccess } from '@/composables/useBatchImageAccess'
const router = useRouter()
const { t } = useI18n()
const { canUseBatchImage, refreshBatchImageAccess } = useBatchImageAccess()

onMounted(() => {
  void refreshBatchImageAccess()
})
</script>
