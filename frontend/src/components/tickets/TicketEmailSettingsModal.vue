<template>
  <BaseDialog
    :show="show"
    :title="t('tickets.email.settingsTitle')"
    width="wide"
    :z-index="zIndex"
    @close="handleClose"
  >
    <div v-if="loading" class="flex items-center justify-center py-12">
      <LoadingSpinner size="md" />
    </div>

    <form
      v-else
      id="ticket-email-settings-form"
      class="space-y-4"
      data-testid="ticket-email-settings-form"
      @submit.prevent="handleSave"
    >
      <p class="text-sm leading-relaxed text-muted">
        {{ t('tickets.email.settingsDescription') }}
      </p>

      <UAlert
        v-if="loadError"
        color="error"
        variant="subtle"
        icon="i-kubai-circle-alert"
        :description="loadError"
      />

      <!-- Notification Mode Selection -->
      <fieldset class="space-y-2">
        <legend class="input-label mb-1">
          {{ t('tickets.email.modeLabel') }}
        </legend>
        <div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
          <label
            v-for="opt in modeOptions"
            :key="opt.value"
            class="flex cursor-pointer items-start gap-2.5 rounded-xl border p-3 transition-colors"
            :class="
              form.mode === opt.value
                ? 'border-primary bg-primary/5'
                : 'border-border bg-card hover:bg-accent/50'
            "
          >
            <input
              v-model="form.mode"
              type="radio"
              :value="opt.value"
              :data-testid="`ticket-email-mode-${opt.value}`"
              class="mt-0.5 accent-primary"
            />
            <span class="min-w-0">
              <span class="block text-sm font-medium text-foreground">
                {{ opt.label }}
              </span>
              <span class="mt-0.5 block text-[11px] leading-snug text-muted-foreground">
                {{ opt.hint }}
              </span>
            </span>
          </label>
        </div>
      </fieldset>

      <!-- Smart Throttling Controls -->
      <div
        v-if="form.mode === 'smart'"
        class="space-y-3 rounded-xl border border-default bg-elevated/35 p-4"
        data-testid="ticket-email-smart-section"
      >
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <div>
            <label class="mb-1 block text-xs font-medium text-foreground" for="ticket-email-debounce">
              {{ t('tickets.email.debounceLabel') }}
            </label>
            <input
              id="ticket-email-debounce"
              v-model.number="form.debounce_seconds"
              type="number"
              min="0"
              max="600"
              class="input !py-1.5 text-sm"
              data-testid="ticket-email-debounce"
            />
            <p class="mt-1 text-[11px] text-muted-foreground">
              {{ t('tickets.email.debounceHint') }}
            </p>
          </div>

          <div>
            <label class="mb-1 block text-xs font-medium text-foreground" for="ticket-email-cooldown">
              {{ t('tickets.email.cooldownLabel') }}
            </label>
            <input
              id="ticket-email-cooldown"
              v-model.number="form.cooldown_minutes"
              type="number"
              min="0"
              max="1440"
              class="input !py-1.5 text-sm"
              data-testid="ticket-email-cooldown"
            />
            <p class="mt-1 text-[11px] text-muted-foreground">
              {{ t('tickets.email.cooldownHint') }}
            </p>
          </div>
        </div>

        <div class="space-y-2.5 border-t border-border/70 pt-3">
          <label class="flex cursor-pointer items-start justify-between gap-3">
            <span class="min-w-0">
              <span class="block text-sm font-medium text-foreground">
                {{ t('tickets.email.skipIfReadLabel') }}
              </span>
              <span class="mt-0.5 block text-xs text-muted-foreground">
                {{ t('tickets.email.skipIfReadHint') }}
              </span>
            </span>
            <input
              v-model="form.skip_if_read"
              type="checkbox"
              class="mt-1 h-4 w-4 shrink-0 accent-primary"
              data-testid="ticket-email-skip-if-read"
            />
          </label>

          <label class="flex cursor-pointer items-start justify-between gap-3 border-t border-border/70 pt-2.5">
            <span class="min-w-0">
              <span class="block text-sm font-medium text-foreground">
                {{ t('tickets.email.adminOnlyHumanLabel') }}
              </span>
              <span class="mt-0.5 block text-xs text-muted-foreground">
                {{ t('tickets.email.adminOnlyHumanHint') }}
              </span>
            </span>
            <input
              v-model="form.admin_notify_only_human"
              type="checkbox"
              class="mt-1 h-4 w-4 shrink-0 accent-primary"
              data-testid="ticket-email-admin-only-human"
            />
          </label>
        </div>
      </div>

      <!-- AI Auto-Reply Email Switch -->
      <div
        v-if="form.mode === 'smart' || form.mode === 'every_reply'"
        class="rounded-xl border border-border bg-muted/25 p-4"
      >
        <label class="flex cursor-pointer items-start justify-between gap-3">
          <span class="min-w-0">
            <span class="block text-sm font-medium text-foreground">
              {{ t('tickets.email.notifyOnAIReplyLabel') }}
            </span>
            <span class="mt-0.5 block text-xs text-muted-foreground">
              {{ t('tickets.email.notifyOnAIReplyHint') }}
            </span>
          </span>
          <input
            v-model="form.notify_on_ai_reply"
            type="checkbox"
            class="mt-1 h-4 w-4 shrink-0 accent-primary"
            data-testid="ticket-email-notify-ai"
          />
        </label>
      </div>
    </form>

    <template #footer>
      <div class="flex items-center justify-end gap-2">
        <UButton type="button" color="neutral" variant="outline" :disabled="saving" @click="handleClose">
          {{ t('common.cancel') }}
        </UButton>
        <UButton
          type="submit"
          form="ticket-email-settings-form"
          color="primary"
          :loading="saving"
          :disabled="loading || saving"
          data-testid="ticket-email-save-btn"
        >
          {{ saving ? t('tickets.email.saving') : t('common.save') }}
        </UButton>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import {
  adminTicketsAPI,
  extractTicketErrorMessage,
  type SupportTicketEmailMode,
  type SupportTicketEmailSettings,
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
  saved: [settings: SupportTicketEmailSettings]
}>()

const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(false)
const saving = ref(false)
const loadError = ref('')

const form = reactive<SupportTicketEmailSettings>({
  mode: 'smart',
  debounce_seconds: 120,
  cooldown_minutes: 30,
  notify_on_ai_reply: false,
  admin_notify_only_human: false,
  skip_if_read: true,
})

const modeOptions = computed<Array<{ value: SupportTicketEmailMode; label: string; hint: string }>>(() => [
  {
    value: 'smart',
    label: t('tickets.email.modes.smart'),
    hint: t('tickets.email.modes.smartHint'),
  },
  {
    value: 'create_only',
    label: t('tickets.email.modes.createOnly'),
    hint: t('tickets.email.modes.createOnlyHint'),
  },
  {
    value: 'every_reply',
    label: t('tickets.email.modes.everyReply'),
    hint: t('tickets.email.modes.everyReplyHint'),
  },
  {
    value: 'off',
    label: t('tickets.email.modes.off'),
    hint: t('tickets.email.modes.offHint'),
  },
])

let abortController: AbortController | null = null
let loadSeq = 0

function applySettings(settings: SupportTicketEmailSettings) {
  form.mode =
    settings.mode === 'every_reply' || settings.mode === 'create_only' || settings.mode === 'off'
      ? settings.mode
      : 'smart'
  form.debounce_seconds = Number.isFinite(settings.debounce_seconds) ? settings.debounce_seconds : 120
  form.cooldown_minutes = Number.isFinite(settings.cooldown_minutes) ? settings.cooldown_minutes : 30
  form.notify_on_ai_reply = Boolean(settings.notify_on_ai_reply)
  form.admin_notify_only_human = Boolean(settings.admin_notify_only_human)
  form.skip_if_read = settings.skip_if_read !== false
}

function buildPayload(): SupportTicketEmailSettings {
  const debounce = Number.isFinite(form.debounce_seconds) ? Math.round(form.debounce_seconds) : 120
  const cooldown = Number.isFinite(form.cooldown_minutes) ? Math.round(form.cooldown_minutes) : 30
  return {
    mode: form.mode,
    debounce_seconds: Math.min(600, Math.max(0, debounce)),
    cooldown_minutes: Math.min(1440, Math.max(0, cooldown)),
    notify_on_ai_reply: form.notify_on_ai_reply,
    admin_notify_only_human: form.admin_notify_only_human,
    skip_if_read: form.skip_if_read,
  }
}

async function fetchSettings() {
  abortController?.abort()
  const controller = new AbortController()
  abortController = controller
  const seq = ++loadSeq

  loading.value = true
  loadError.value = ''
  try {
    const data = await adminTicketsAPI.getEmailSettings({ signal: controller.signal })
    if (seq !== loadSeq || controller.signal.aborted) return
    applySettings(data)
  } catch (error: unknown) {
    const errObj = error as { code?: string } | null
    if (seq !== loadSeq || controller.signal.aborted || errObj?.code === 'ERR_CANCELED') return
    loadError.value = extractTicketErrorMessage(error, t('tickets.email.loadSettingsFailed'))
  } finally {
    if (seq === loadSeq) {
      loading.value = false
    }
  }
}

function handleClose() {
  if (saving.value) return
  abortController?.abort()
  emit('close')
}

async function handleSave() {
  if (saving.value) return
  saving.value = true
  try {
    const updated = await adminTicketsAPI.updateEmailSettings(buildPayload())
    applySettings(updated)
    appStore.showSuccess(t('tickets.email.saveSettingsSuccess'))
    emit('saved', updated)
    emit('close')
  } catch (error: unknown) {
    appStore.showError(extractTicketErrorMessage(error, t('tickets.email.saveSettingsFailed')))
  } finally {
    saving.value = false
  }
}

watch(
  () => props.show,
  (visible) => {
    if (visible) {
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
