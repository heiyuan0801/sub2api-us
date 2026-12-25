<template>
  <BaseDialog
    :show="show"
    :title="t('tickets.ai.settingsTitle')"
    width="wide"
    :z-index="zIndex"
    @close="handleClose"
  >
    <div v-if="loading" class="flex items-center justify-center py-12">
      <ASpin :size="24" />
    </div>

    <form
      v-else
      id="ticket-ai-settings-form"
      class="space-y-4"
      data-testid="ticket-ai-settings-form"
      @submit.prevent="handleSave"
    >
      <p class="text-sm leading-relaxed text-muted-foreground">
        {{ t('tickets.ai.settingsDescription') }}
      </p>

      <AAlert v-if="loadError" type="error" :show-icon="true">
        {{ loadError }}
      </AAlert>

      <!-- Auto-reply switches -->
      <div class="space-y-3 rounded-xl border border-border bg-muted/25 p-4">
        <label class="flex cursor-pointer items-start justify-between gap-3">
          <span class="min-w-0">
            <span class="block text-sm font-medium text-foreground">
              {{ t('tickets.ai.enabledLabel') }}
            </span>
            <span class="mt-0.5 block text-xs text-muted-foreground">
              {{ t('tickets.ai.enabledHint') }}
            </span>
          </span>
          <input
            v-model="form.enabled"
            type="checkbox"
            class="mt-1 h-4 w-4 shrink-0 accent-primary"
            data-testid="ticket-ai-enabled"
          />
        </label>

        <div class="grid grid-cols-1 gap-2.5 border-t border-border/70 pt-3 sm:grid-cols-2">
          <label class="flex cursor-pointer items-center gap-2 text-xs text-foreground">
            <input
              v-model="form.auto_reply_on_create"
              type="checkbox"
              class="h-3.5 w-3.5 accent-primary"
              data-testid="ticket-ai-auto-create"
            />
            <span>{{ t('tickets.ai.autoReplyOnCreateLabel') }}</span>
          </label>

          <label class="flex cursor-pointer items-center gap-2 text-xs text-foreground">
            <input
              v-model="form.auto_reply_on_user_reply"
              type="checkbox"
              class="h-3.5 w-3.5 accent-primary"
              data-testid="ticket-ai-auto-reply"
            />
            <span>{{ t('tickets.ai.autoReplyOnUserReplyLabel') }}</span>
          </label>
        </div>

        <div class="grid grid-cols-1 gap-3 border-t border-border/70 pt-3 sm:grid-cols-2">
          <label class="flex cursor-pointer items-start gap-2 text-xs text-foreground">
            <input
              v-model="form.keep_open_on_ai_reply"
              type="checkbox"
              class="mt-0.5 h-3.5 w-3.5 shrink-0 accent-primary"
              data-testid="ticket-ai-keep-open"
            />
            <span>
              <span class="block font-medium">{{ t('tickets.ai.keepOpenOnAIReplyLabel') }}</span>
              <span class="block text-muted-foreground">{{ t('tickets.ai.keepOpenOnAIReplyHint') }}</span>
            </span>
          </label>

          <div>
            <label class="mb-1 block text-xs font-medium text-foreground" for="ticket-ai-max-replies">
              {{ t('tickets.ai.maxAutoRepliesLabel') }}
            </label>
            <input
              id="ticket-ai-max-replies"
              v-model.number="form.max_auto_replies_per_ticket"
              type="number"
              min="1"
              max="10"
              class="input !py-1.5 text-sm"
              data-testid="ticket-ai-max-replies"
            />
            <p class="mt-1 text-[11px] text-muted-foreground">
              {{ t('tickets.ai.maxAutoRepliesHint') }}
            </p>
          </div>
        </div>
      </div>

      <!-- Provider Mode Selection -->
      <fieldset class="space-y-2">
        <legend class="input-label mb-1">
          {{ t('tickets.ai.providerModeLabel') }}
        </legend>
        <div class="grid grid-cols-1 gap-2 sm:grid-cols-3">
          <label
            v-for="modeOpt in providerModeOptions"
            :key="modeOpt.value"
            class="flex cursor-pointer items-start gap-2 rounded-xl border p-3 transition-colors"
            :class="
              form.provider_mode === modeOpt.value
                ? 'border-primary bg-primary/5'
                : 'border-border bg-card hover:bg-accent/50'
            "
          >
            <input
              v-model="form.provider_mode"
              type="radio"
              :value="modeOpt.value"
              :data-testid="`ticket-ai-mode-${modeOpt.value}`"
              class="mt-0.5 accent-primary"
            />
            <span class="min-w-0">
              <span class="block text-sm font-medium text-foreground">
                {{ modeOpt.label }}
              </span>
              <span class="mt-0.5 block text-[11px] leading-snug text-muted-foreground">
                {{ modeOpt.hint }}
              </span>
            </span>
          </label>
        </div>
      </fieldset>

      <!-- SystemOne Configuration -->
      <div
        v-if="showSystemOne"
        class="space-y-3 rounded-xl border border-border bg-muted/25 p-4"
        data-testid="ticket-ai-systemone-section"
      >
        <h4 class="text-xs font-semibold uppercase tracking-wide text-muted-foreground">
          {{ t('tickets.ai.systemoneSection') }}
        </h4>

        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <div>
            <label class="input-label" for="ticket-ai-systemone-url">
              {{ t('tickets.ai.systemoneUrlLabel') }}
            </label>
            <input
              id="ticket-ai-systemone-url"
              v-model="form.systemone_url"
              type="url"
              class="input"
              :placeholder="t('tickets.ai.systemoneUrlPlaceholder')"
              data-testid="ticket-ai-systemone-url"
            />
          </div>

          <div>
            <label class="input-label" for="ticket-ai-systemone-model">
              {{ t('tickets.ai.systemoneModelLabel') }}
            </label>
            <input
              id="ticket-ai-systemone-model"
              v-model="form.systemone_model"
              type="text"
              class="input"
              :placeholder="t('tickets.ai.systemoneModelPlaceholder')"
              data-testid="ticket-ai-systemone-model"
            />
          </div>
        </div>

        <div class="space-y-1.5">
          <div class="flex items-center justify-between gap-2">
            <label class="input-label mb-0" for="ticket-ai-systemone-key">
              {{ t('tickets.ai.apiKeyLabel') }}
            </label>
            <ATag v-if="hasSystemOneKey && !clearSystemOneKey" size="small" color="green" bordered>
              {{ t('tickets.ai.apiKeyConfigured') }}
            </ATag>
            <ATag v-else-if="clearSystemOneKey" size="small" color="orange" bordered>
              {{ t('tickets.ai.apiKeyWillClear') }}
            </ATag>
          </div>

          <input
            id="ticket-ai-systemone-key"
            v-model="systemOneKeyInput"
            type="password"
            autocomplete="new-password"
            class="input"
            :placeholder="
              hasSystemOneKey && !clearSystemOneKey
                ? t('tickets.ai.apiKeyKeepPlaceholder')
                : t('tickets.ai.apiKeyPlaceholder')
            "
            data-testid="ticket-ai-systemone-key"
            @input="onSystemOneKeyInput"
          />

          <div class="flex items-center justify-between gap-2">
            <p class="input-hint mt-0">{{ t('tickets.ai.apiKeySecurityHint') }}</p>
            <button
              v-if="hasSystemOneKey"
              type="button"
              class="shrink-0 text-xs font-medium text-destructive hover:underline"
              @click="toggleClearSystemOneKey"
            >
              {{ clearSystemOneKey ? t('tickets.ai.undoClearApiKey') : t('tickets.ai.clearApiKey') }}
            </button>
          </div>
        </div>
      </div>

      <!-- OpenAI-Compatible Configuration -->
      <div
        v-if="showOpenAI"
        class="space-y-3 rounded-xl border border-border bg-muted/25 p-4"
        data-testid="ticket-ai-openai-section"
      >
        <h4 class="text-xs font-semibold uppercase tracking-wide text-muted-foreground">
          {{ t('tickets.ai.openaiSection') }}
        </h4>

        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <div>
            <label class="input-label" for="ticket-ai-openai-url">
              {{ t('tickets.ai.openaiBaseUrlLabel') }}
            </label>
            <input
              id="ticket-ai-openai-url"
              v-model="form.openai_base_url"
              type="url"
              class="input"
              :placeholder="t('tickets.ai.openaiBaseUrlPlaceholder')"
              data-testid="ticket-ai-openai-url"
            />
            <p class="input-hint">{{ t('tickets.ai.openaiBaseUrlHint') }}</p>
          </div>

          <div>
            <label class="input-label" for="ticket-ai-openai-model">
              {{ t('tickets.ai.openaiModelLabel') }}
            </label>
            <input
              id="ticket-ai-openai-model"
              v-model="form.openai_model"
              type="text"
              class="input"
              :placeholder="t('tickets.ai.openaiModelPlaceholder')"
              data-testid="ticket-ai-openai-model"
            />
          </div>
        </div>

        <div class="space-y-1.5">
          <div class="flex items-center justify-between gap-2">
            <label class="input-label mb-0" for="ticket-ai-openai-key">
              {{ t('tickets.ai.apiKeyLabel') }}
            </label>
            <ATag v-if="hasOpenAIKey && !clearOpenAIKey" size="small" color="green" bordered>
              {{ t('tickets.ai.apiKeyConfigured') }}
            </ATag>
            <ATag v-else-if="clearOpenAIKey" size="small" color="orange" bordered>
              {{ t('tickets.ai.apiKeyWillClear') }}
            </ATag>
          </div>

          <input
            id="ticket-ai-openai-key"
            v-model="openAIKeyInput"
            type="password"
            autocomplete="new-password"
            class="input"
            :placeholder="
              hasOpenAIKey && !clearOpenAIKey
                ? t('tickets.ai.apiKeyKeepPlaceholder')
                : t('tickets.ai.apiKeyPlaceholder')
            "
            data-testid="ticket-ai-openai-key"
            @input="onOpenAIKeyInput"
          />

          <div class="flex items-center justify-between gap-2">
            <p class="input-hint mt-0">{{ t('tickets.ai.apiKeySecurityHint') }}</p>
            <button
              v-if="hasOpenAIKey"
              type="button"
              class="shrink-0 text-xs font-medium text-destructive hover:underline"
              @click="toggleClearOpenAIKey"
            >
              {{ clearOpenAIKey ? t('tickets.ai.undoClearApiKey') : t('tickets.ai.clearApiKey') }}
            </button>
          </div>
        </div>

        <div>
          <label class="input-label" for="ticket-ai-system-prompt">
            {{ t('tickets.ai.systemPromptLabel') }}
          </label>
          <textarea
            id="ticket-ai-system-prompt"
            v-model="form.system_prompt"
            rows="3"
            maxlength="2000"
            class="input min-h-[76px] resize-y"
            :placeholder="t('tickets.ai.systemPromptPlaceholder')"
            data-testid="ticket-ai-system-prompt"
          />
        </div>
      </div>

      <!-- Connectivity test result -->
      <div
        v-if="testResult"
        class="space-y-1.5 rounded-xl border p-3 text-xs"
        :class="
          testResult.ok
            ? 'border-emerald-500/35 bg-emerald-500/8 text-emerald-700 dark:text-emerald-300'
            : 'border-destructive/35 bg-destructive/8 text-destructive'
        "
        data-testid="ticket-ai-test-result"
      >
        <div class="font-medium">
          {{ testResult.ok ? t('tickets.ai.testPassed') : t('tickets.ai.testFailed') }}
        </div>
        <div v-if="testResult.systemone" class="flex flex-wrap items-center gap-2 font-mono">
          <span>SystemOne:</span>
          <span>{{ testResult.systemone.ok ? 'OK' : 'FAIL' }}</span>
          <span v-if="testResult.systemone.model">({{ testResult.systemone.model }})</span>
          <span>{{ testResult.systemone.latency_ms }}ms</span>
          <span v-if="testResult.systemone.summary" class="truncate">{{ testResult.systemone.summary }}</span>
          <span v-if="testResult.systemone.error" class="break-all">{{ testResult.systemone.error }}</span>
        </div>
        <div v-if="testResult.openai" class="flex flex-wrap items-center gap-2 font-mono">
          <span>OpenAI:</span>
          <span>{{ testResult.openai.ok ? 'OK' : 'FAIL' }}</span>
          <span v-if="testResult.openai.model">({{ testResult.openai.model }})</span>
          <span>{{ testResult.openai.latency_ms }}ms</span>
          <span v-if="testResult.openai.summary" class="truncate">{{ testResult.openai.summary }}</span>
          <span v-if="testResult.openai.error" class="break-all">{{ testResult.openai.error }}</span>
        </div>
      </div>
    </form>

    <template #footer>
      <div class="flex flex-wrap items-center justify-between gap-2">
        <button
          type="button"
          class="btn btn-secondary"
          :disabled="loading || saving || testing"
          data-testid="ticket-ai-test-btn"
          @click="handleTest"
        >
          {{ testing ? t('tickets.ai.testing') : t('tickets.ai.testButton') }}
        </button>

        <div class="flex items-center gap-2">
          <button type="button" class="btn btn-secondary" :disabled="saving" @click="handleClose">
            {{ t('common.cancel') }}
          </button>
          <button
            type="submit"
            form="ticket-ai-settings-form"
            class="btn btn-primary"
            :disabled="loading || saving"
            data-testid="ticket-ai-save-btn"
          >
            {{ saving ? t('tickets.ai.saving') : t('common.save') }}
          </button>
        </div>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AAlert from '@arco-design/web-vue/es/alert'
import ASpin from '@arco-design/web-vue/es/spin'
import ATag from '@arco-design/web-vue/es/tag'
import '@arco-design/web-vue/es/alert/style/css.js'
import '@arco-design/web-vue/es/spin/style/css.js'
import '@arco-design/web-vue/es/tag/style/css.js'
import BaseDialog from '@/components/common/BaseDialog.vue'
import {
  adminTicketsAPI,
  extractTicketErrorMessage,
  type SupportTicketAIProviderMode,
  type SupportTicketAISettings,
  type SupportTicketAISettingsInput,
  type SupportTicketAITestResult,
} from '@/api/supportTickets'
import { useAppStore } from '@/stores/app'

const props = withDefaults(
  defineProps<{
    show: boolean
    zIndex?: number
  }>(),
  { zIndex: 60 }
)

const emit = defineEmits<{
  close: []
  saved: [settings: SupportTicketAISettings]
}>()

const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(false)
const saving = ref(false)
const testing = ref(false)
const loadError = ref('')
const testResult = ref<SupportTicketAITestResult | null>(null)

const hasSystemOneKey = ref(false)
const systemOneKeyInput = ref('')
const clearSystemOneKey = ref(false)

const hasOpenAIKey = ref(false)
const openAIKeyInput = ref('')
const clearOpenAIKey = ref(false)

const form = reactive<{
  enabled: boolean
  auto_reply_on_create: boolean
  auto_reply_on_user_reply: boolean
  keep_open_on_ai_reply: boolean
  max_auto_replies_per_ticket: number
  provider_mode: SupportTicketAIProviderMode
  systemone_url: string
  systemone_model: string
  openai_base_url: string
  openai_model: string
  system_prompt: string
}>({
  enabled: false,
  auto_reply_on_create: true,
  auto_reply_on_user_reply: true,
  keep_open_on_ai_reply: true,
  max_auto_replies_per_ticket: 2,
  provider_mode: 'systemone',
  systemone_url: 'https://app.vllm-sr.ai/v1/systemone',
  systemone_model: 'vllm-sr/mobius-1',
  openai_base_url: '',
  openai_model: '',
  system_prompt: '',
})

const providerModeOptions = computed<Array<{ value: SupportTicketAIProviderMode; label: string; hint: string }>>(() => [
  {
    value: 'systemone',
    label: t('tickets.ai.modes.systemone'),
    hint: t('tickets.ai.modes.systemoneHint'),
  },
  {
    value: 'openai',
    label: t('tickets.ai.modes.openai'),
    hint: t('tickets.ai.modes.openaiHint'),
  },
  {
    value: 'hybrid',
    label: t('tickets.ai.modes.hybrid'),
    hint: t('tickets.ai.modes.hybridHint'),
  },
])

const showSystemOne = computed(
  () => form.provider_mode === 'systemone' || form.provider_mode === 'hybrid'
)
const showOpenAI = computed(
  () => form.provider_mode === 'openai' || form.provider_mode === 'hybrid'
)

let abortController: AbortController | null = null
let loadSeq = 0

function resetSensitiveState() {
  systemOneKeyInput.value = ''
  clearSystemOneKey.value = false
  openAIKeyInput.value = ''
  clearOpenAIKey.value = false
  testResult.value = null
}

function applySettings(settings: SupportTicketAISettings) {
  form.enabled = Boolean(settings.enabled)
  form.auto_reply_on_create = Boolean(settings.auto_reply_on_create)
  form.auto_reply_on_user_reply = Boolean(settings.auto_reply_on_user_reply)
  form.keep_open_on_ai_reply = Boolean(settings.keep_open_on_ai_reply)
  form.max_auto_replies_per_ticket = settings.max_auto_replies_per_ticket || 2
  form.provider_mode =
    settings.provider_mode === 'openai' || settings.provider_mode === 'hybrid'
      ? settings.provider_mode
      : 'systemone'
  form.systemone_url = settings.systemone_url || 'https://app.vllm-sr.ai/v1/systemone'
  form.systemone_model = settings.systemone_model || 'vllm-sr/mobius-1'
  form.openai_base_url = settings.openai_base_url || ''
  form.openai_model = settings.openai_model || ''
  form.system_prompt = settings.system_prompt || ''
  hasSystemOneKey.value = Boolean(settings.has_systemone_api_key)
  hasOpenAIKey.value = Boolean(settings.has_openai_api_key)
  resetSensitiveState()
}

function buildPayload(): SupportTicketAISettingsInput {
  const payload: SupportTicketAISettingsInput = {
    enabled: form.enabled,
    auto_reply_on_create: form.auto_reply_on_create,
    auto_reply_on_user_reply: form.auto_reply_on_user_reply,
    keep_open_on_ai_reply: form.keep_open_on_ai_reply,
    max_auto_replies_per_ticket: Math.min(10, Math.max(1, Number(form.max_auto_replies_per_ticket) || 2)),
    provider_mode: form.provider_mode,
    systemone_url: form.systemone_url.trim(),
    systemone_model: form.systemone_model.trim(),
    openai_base_url: form.openai_base_url.trim(),
    openai_model: form.openai_model.trim(),
    system_prompt: form.system_prompt.trim(),
  }

  const trimmedSysKey = systemOneKeyInput.value.trim()
  if (trimmedSysKey !== '') {
    payload.systemone_api_key = trimmedSysKey
  } else if (clearSystemOneKey.value) {
    payload.systemone_api_key = ''
  }

  const trimmedOaiKey = openAIKeyInput.value.trim()
  if (trimmedOaiKey !== '') {
    payload.openai_api_key = trimmedOaiKey
  } else if (clearOpenAIKey.value) {
    payload.openai_api_key = ''
  }

  return payload
}

async function fetchSettings() {
  abortController?.abort()
  const controller = new AbortController()
  abortController = controller
  const seq = ++loadSeq

  loading.value = true
  loadError.value = ''
  try {
    const data = await adminTicketsAPI.getAISettings({ signal: controller.signal })
    if (seq !== loadSeq || controller.signal.aborted) return
    applySettings(data)
  } catch (error: unknown) {
    const errObj = error as { code?: string } | null
    if (seq !== loadSeq || controller.signal.aborted || errObj?.code === 'ERR_CANCELED') return
    loadError.value = extractTicketErrorMessage(error, t('tickets.ai.loadSettingsFailed'))
  } finally {
    if (seq === loadSeq) {
      loading.value = false
    }
  }
}

function onSystemOneKeyInput() {
  if (systemOneKeyInput.value.trim() !== '') {
    clearSystemOneKey.value = false
  }
}

function toggleClearSystemOneKey() {
  clearSystemOneKey.value = !clearSystemOneKey.value
  if (clearSystemOneKey.value) {
    systemOneKeyInput.value = ''
  }
}

function onOpenAIKeyInput() {
  if (openAIKeyInput.value.trim() !== '') {
    clearOpenAIKey.value = false
  }
}

function toggleClearOpenAIKey() {
  clearOpenAIKey.value = !clearOpenAIKey.value
  if (clearOpenAIKey.value) {
    openAIKeyInput.value = ''
  }
}

function handleClose() {
  if (saving.value) return
  abortController?.abort()
  emit('close')
}

async function handleTest() {
  if (testing.value || saving.value) return
  testing.value = true
  testResult.value = null
  try {
    const res = await adminTicketsAPI.testAISettings(buildPayload())
    testResult.value = res
    if (res.ok) {
      appStore.showSuccess(t('tickets.ai.testPassed'))
    } else {
      appStore.showError(t('tickets.ai.testFailed'))
    }
  } catch (error: unknown) {
    appStore.showError(extractTicketErrorMessage(error, t('tickets.ai.testFailed')))
  } finally {
    testing.value = false
  }
}

async function handleSave() {
  if (saving.value) return
  saving.value = true
  try {
    const updated = await adminTicketsAPI.updateAISettings(buildPayload())
    applySettings(updated)
    appStore.showSuccess(t('tickets.ai.saveSettingsSuccess'))
    emit('saved', updated)
    emit('close')
  } catch (error: unknown) {
    appStore.showError(extractTicketErrorMessage(error, t('tickets.ai.saveSettingsFailed')))
  } finally {
    saving.value = false
  }
}

watch(
  () => props.show,
  (visible) => {
    if (visible) {
      resetSensitiveState()
      void fetchSettings()
    } else {
      abortController?.abort()
    }
  },
  { immediate: true }
)

onBeforeUnmount(() => {
  abortController?.abort()
})
</script>
