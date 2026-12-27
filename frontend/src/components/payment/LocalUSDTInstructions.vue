<template>
  <div class="w-full min-w-0 space-y-3" data-testid="local-usdt-instructions">
    <!-- Exact 6-decimal USDT transfer amount -->
    <div class="rounded-xl border border-success/25 bg-success/[0.06] px-4 py-3.5 text-center">
      <p class="text-xs text-muted">{{ t('usdt.local.exact') }}</p>
      <button
        type="button"
        class="mt-1.5 inline-flex max-w-full cursor-pointer items-center gap-2 rounded-lg px-2 py-1 font-mono text-xl font-semibold tabular-nums text-success transition-colors hover:bg-success/10 sm:text-2xl"
        :title="t('usdt.local.copyAmount')"
        data-testid="local-usdt-copy-amount"
        @click="copyField('amount', invoice.amount)"
      >
        <span class="break-all">{{ invoice.amount }} USDT</span>
        <UIcon
          :name="copiedField === 'amount' ? 'i-kubai-clipboard-check' : 'i-kubai-copy'"
          class="size-4 shrink-0"
          aria-hidden="true"
        />
      </button>
    </div>

    <!-- Dedicated receiving wallet address -->
    <div class="flex items-center gap-2.5 rounded-xl border border-default bg-muted/35 px-3.5 py-2.5">
      <code class="min-w-0 flex-1 select-all break-all font-mono text-sm leading-5 text-highlighted">
        {{ invoice.address }}
      </code>
      <UButton
        type="button"
        color="neutral"
        variant="ghost"
        size="xs"
        square
        :aria-label="t('usdt.copy')"
        :title="t('usdt.copy')"
        data-testid="local-usdt-copy-address"
        @click="copyField('address', invoice.address)"
      >
        <UIcon
          :name="copiedField === 'address' ? 'i-kubai-clipboard-check' : 'i-kubai-copy'"
          class="size-4"
          aria-hidden="true"
        />
      </UButton>
    </div>

    <!-- Network / contract / fee reminder -->
    <UAlert
      color="warning"
      variant="subtle"
      icon="i-kubai-triangle-alert"
      :description="t('usdt.local.instruction', { network: networkLabel(invoice.chain) })"
    />
  </div>
</template>

<script setup lang="ts">
import { onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { networkLabel } from '@/api/usdt'
import { useClipboard } from '@/composables/useClipboard'
import type { LocalUSDTInvoice } from '@/types/payment'

defineProps<{ invoice: LocalUSDTInvoice }>()

const { t } = useI18n()
const { copyToClipboard } = useClipboard()
const copiedField = ref<'amount' | 'address' | null>(null)
let resetTimer: ReturnType<typeof setTimeout> | null = null

async function copyField(field: 'amount' | 'address', value: string) {
  await copyToClipboard(value)
  copiedField.value = field
  if (resetTimer) clearTimeout(resetTimer)
  resetTimer = setTimeout(() => {
    if (copiedField.value === field) copiedField.value = null
  }, 2000)
}

onUnmounted(() => {
  if (resetTimer) clearTimeout(resetTimer)
})
</script>
