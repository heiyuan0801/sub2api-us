<template>
  <section
    class="min-w-0 rounded-xl border border-default bg-default shadow-none"
    data-testid="local-usdt-settings"
  >
    <!-- Header -->
    <div class="border-b border-default px-5 py-4">
      <div class="flex items-start justify-between gap-3">
        <div class="min-w-0">
          <h2 class="flex items-center gap-2 text-base font-semibold tracking-tight text-highlighted">
            <img :src="coin" alt="" class="size-5 shrink-0" />
            <span>{{ t('usdt.local.title') }}</span>
          </h2>
          <p class="mt-1 text-xs leading-5 text-muted">
            {{ t('usdt.local.intro') }}
          </p>
        </div>
        <UButton
          type="button"
          color="neutral"
          variant="outline"
          size="xs"
          class="shrink-0"
          :disabled="busy"
          :aria-label="t('common.refresh')"
          :title="t('common.refresh')"
          @click="load"
        >
          <UIcon name="i-kubai-rotate-cw" class="size-3.5" :class="{ 'animate-spin': busy }" aria-hidden="true" />
          <span>{{ t('common.refresh') }}</span>
        </UButton>
      </div>
    </div>

    <!-- Body -->
    <div class="min-w-0 space-y-4 p-5 text-sm">
      <UAlert
        v-if="error"
        color="error"
        variant="subtle"
        icon="i-kubai-circle-alert"
        role="alert"
        :description="error"
      />

      <UAlert
        v-if="ready === false"
        color="warning"
        variant="subtle"
        icon="i-kubai-triangle-alert"
        :description="t('usdt.local.key')"
      />

      <!-- 7-chain network selector grid -->
      <div v-if="rows.length" class="grid gap-2.5 sm:grid-cols-2 xl:grid-cols-3">
        <button
          v-for="row in rows"
          :key="row.chain"
          type="button"
          :disabled="busy"
          :aria-pressed="draft?.chain === row.chain"
          :data-testid="`local-usdt-chain-${row.chain}`"
          class="min-w-0 rounded-xl border p-3 text-left transition-colors"
          :class="draft?.chain === row.chain
            ? 'border-success/60 bg-success/[0.06] ring-1 ring-success/25'
            : 'border-default bg-default hover:bg-muted/45'"
          @click="edit(row)"
        >
          <span class="flex flex-wrap items-center justify-between gap-1.5">
            <span class="font-medium text-highlighted">{{ networkLabel(row.chain) }}</span>
            <UBadge
              :color="!row.enabled ? 'neutral' : row.healthy ? 'success' : 'error'"
              variant="subtle"
              size="xs"
            >
              <span class="inline-flex items-center gap-1.5">
                <span class="size-1.5 rounded-full bg-current" />
                {{ t(!row.enabled ? 'usdt.status.disabled' : row.healthy ? 'usdt.status.healthy' : 'usdt.status.error') }}
              </span>
            </UBadge>
          </span>
          <span
            v-if="row.revision && row.address"
            class="mt-1.5 block truncate font-mono text-xs text-muted"
          >
            {{ row.address }}
          </span>
          <span
            v-if="row.watching"
            class="mt-1 block text-xs tabular-nums text-warning"
          >
            {{ t('usdt.local.watching', { count: row.watching }) }}
          </span>
        </button>
      </div>

      <!-- Selected network configuration panel -->
      <fieldset
        v-if="draft && current"
        :disabled="busy || !ready"
        class="min-w-0 space-y-4 rounded-xl border border-default bg-muted/25 p-4"
      >
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex items-center gap-2">
            <strong class="text-sm font-semibold text-highlighted">{{ networkLabel(current.chain) }}</strong>
            <UBadge
              v-if="current.revision > 0"
              :color="current.healthy ? 'success' : 'error'"
              variant="subtle"
              size="xs"
            >
              {{ t(current.healthy ? 'usdt.status.healthy' : 'usdt.status.error') }}
            </UBadge>
          </div>
          <USwitch
            v-model="draft.enabled"
            :label="t('usdt.local.enable')"
            :disabled="busy || !ready"
            data-testid="local-usdt-enable"
          />
        </div>

        <!-- Chain metadata & health -->
        <div class="space-y-1.5 rounded-lg border border-default bg-default px-3.5 py-2.5 text-xs leading-5 text-muted">
          <p class="break-all">
            {{ t('usdt.local.contract') }}:
            <code class="font-mono text-highlighted">{{ current.contract }}</code>
          </p>
          <p>
            {{ current.chain === 'tron' ? t('usdt.local.solid') : t('usdt.admin.confirm', { count: current.confirmations }) }}
          </p>
          <p v-if="current.checked_at" class="inline-flex items-center gap-1.5 tabular-nums">
            <span
              class="size-1.5 shrink-0 rounded-full"
              :class="current.healthy ? 'bg-success' : 'bg-error'"
              aria-hidden="true"
            />
            <span>{{ t('usdt.admin.block') }} {{ current.last_height }} · {{ new Date(current.checked_at).toLocaleString() }}</span>
          </p>
        </div>

        <!-- Dedicated receiving public address -->
        <div class="space-y-1.5">
          <label class="block text-xs font-medium text-default" :for="`local-usdt-address-${current.chain}`">
            {{ t('usdt.local.receive') }}
          </label>
          <UInput
            :id="`local-usdt-address-${current.chain}`"
            v-model="draft.address"
            class="w-full"
            :ui="{ base: 'font-mono text-sm' }"
            autocomplete="off"
            spellcheck="false"
            :readonly="current.watching > 0"
            :placeholder="current.chain === 'tron' ? 'T…' : '0x…'"
            data-testid="local-usdt-address"
          />
        </div>

        <!-- Encrypted HTTPS node URL -->
        <div class="space-y-1.5">
          <label class="block text-xs font-medium text-default" :for="`local-usdt-endpoint-${current.chain}`">
            {{ current.chain === 'tron' ? 'TronGrid HTTPS' : 'HTTPS JSON-RPC' }}
          </label>
          <UInput
            :id="`local-usdt-endpoint-${current.chain}`"
            v-model="draft.endpoint"
            class="w-full"
            type="password"
            autocomplete="new-password"
            spellcheck="false"
            :placeholder="current.revision ? t('usdt.local.keep') : current.chain === 'tron' ? 'https://api.trongrid.io' : 'https://…'"
            data-testid="local-usdt-endpoint"
          />
        </div>

        <!-- Optional TRON-PRO-API-KEY -->
        <div v-if="current.chain === 'tron'" class="space-y-1.5">
          <label class="block text-xs font-medium text-default" for="local-usdt-tron-key">
            TRON-PRO-API-KEY
          </label>
          <UInput
            id="local-usdt-tron-key"
            v-model="draft.api_key"
            class="w-full"
            type="password"
            autocomplete="new-password"
            :placeholder="t('usdt.local.tronKey')"
            data-testid="local-usdt-api-key"
          />
        </div>

        <!-- Watch-only security reminder (never paste private keys / mnemonics / reuse addresses) -->
        <UAlert
          color="warning"
          variant="subtle"
          icon="i-kubai-shield"
          :description="t('usdt.local.securityWarning')"
        />

        <p class="text-xs leading-5 text-muted">
          {{ t('usdt.local.hint') }}
        </p>

        <!-- Explicit address & node confirmation -->
        <label
          v-if="needsApproval"
          class="flex cursor-pointer items-start gap-2.5 rounded-lg border border-warning/30 bg-warning/[0.06] px-3.5 py-2.5 text-xs leading-5 text-warning"
        >
          <input
            v-model="approved"
            type="checkbox"
            class="mt-0.5 size-4 shrink-0 rounded border-accented accent-primary"
            data-testid="local-usdt-approve"
          />
          <span>{{ t('usdt.local.approve') }}</span>
        </label>

        <div class="flex justify-end pt-1">
          <UButton
            type="button"
            color="primary"
            :loading="busy"
            :disabled="!canSave || busy || !ready"
            data-testid="local-usdt-save"
            @click="save"
          >
            {{ busy ? t('common.processing') : t('usdt.local.save') }}
          </UButton>
        </div>
      </fieldset>
    </div>

    <TotpStepUpDialog :controller="proof" />
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import { networkLabel, usdtAPI, type LocalUSDTConfig, type LocalUSDTNetwork } from '@/api/usdt'
import { useStepUp, StepUpCancelledError, isStepUpBlocked, stepUpBlockReason } from '@/composables/useStepUp'
import { extractI18nErrorMessage } from '@/utils/apiError'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import coin from '@/assets/icons/bepusdt.svg'

const { t } = useI18n()
const proof = useStepUp()
const app = useAppStore()

const rows = ref<LocalUSDTNetwork[]>([])
const draft = ref<LocalUSDTConfig>()
const ready = ref<boolean>()
const busy = ref(false)
const approved = ref(false)
const error = ref('')

const current = computed(() => rows.value.find(row => row.chain === draft.value?.chain))

const needsApproval = computed(() => {
  const row = draft.value
  if (!row) return false
  return Boolean(row.enabled || row.endpoint.trim() || row.address.trim() !== (current.value?.address ?? ''))
})

const canSave = computed(() => {
  const row = draft.value
  if (!row) return false
  const address = row.address.trim()
  const endpoint = row.endpoint.trim()
  const apiKey = row.api_key.trim()
  return !!address && (!!endpoint || (!!row.revision && !apiKey)) && (!needsApproval.value || approved.value)
})

watch(draft, () => {
  approved.value = false
}, { deep: true })

function edit(row: LocalUSDTNetwork) {
  const { chain, address, revision, enabled } = row
  draft.value = { chain, address, revision, enabled, endpoint: '', api_key: '' }
  error.value = ''
}

async function load() {
  busy.value = true
  error.value = ''
  try {
    const { data } = await usdtAPI.localReport()
    rows.value = data.networks || []
    ready.value = data.ready
    const target = current.value || rows.value.find(row => row.enabled) || rows.value[0]
    if (target) edit(target)
  } catch {
    error.value = t('usdt.admin.error')
  } finally {
    busy.value = false
  }
}

async function save() {
  if (!draft.value || busy.value || !ready.value || !canSave.value) return
  const payload: LocalUSDTConfig = {
    ...draft.value,
    address: draft.value.address.trim(),
    endpoint: draft.value.endpoint.trim(),
    api_key: draft.value.api_key.trim(),
  }
  busy.value = true
  error.value = ''
  try {
    await proof.run(() => usdtAPI.saveLocal(payload))
    draft.value.endpoint = ''
    draft.value.api_key = ''
    app.showSuccess(t('usdt.admin.saved'))
    await load()
  } catch (err) {
    if (err instanceof StepUpCancelledError) return
    if (isStepUpBlocked(err)) {
      error.value = stepUpBlockReason(err) === 'STEP_UP_ADMIN_API_KEY_FORBIDDEN'
        ? t('stepUp.adminApiKeyForbidden')
        : t('stepUp.notEnabled')
      return
    }
    error.value = extractI18nErrorMessage(err, t, 'usdt.local.errors', t('usdt.admin.error'))
  } finally {
    busy.value = false
  }
}

onMounted(load)
</script>
