<template>
  <AuthLayout>
    <main aria-labelledby="desktop-auth-title" :aria-busy="status === 'loading' || submitting">
      <div class="flex items-center gap-3">
        <div class="flex size-10 shrink-0 items-center justify-center rounded-xl bg-primary/10 text-primary">
          <UIcon name="i-kubai-monitor" class="size-5" aria-hidden="true" />
        </div>
        <h2 id="desktop-auth-title" class="text-lg font-semibold text-highlighted">{{ t('desktopAuth.title') }}</h2>
      </div>
      <p v-if="status === 'loading'" role="status" class="my-6 text-center text-sm text-muted">
        {{ t('desktopAuth.loading') }}
      </p>
      <div v-else-if="status === 'pending'" class="mt-5 space-y-5">
        <dl class="space-y-4">
          <div>
            <dt class="text-xs font-medium text-muted">{{ t('desktopAuth.account') }}</dt>
            <dd data-testid="account" class="mt-1 break-all text-sm font-medium text-highlighted" dir="auto">
              {{ auth.user?.email || auth.user?.username || auth.user?.id }}
            </dd>
          </div>
          <div class="rounded-xl border border-default bg-muted px-4 py-3">
            <dt class="flex flex-wrap items-center justify-between gap-1 text-xs font-medium text-muted">
              <span>{{ t('desktopAuth.code') }}</span>
              <span class="inline-flex items-center gap-1 tabular-nums" role="timer">
                <UIcon name="i-kubai-clock" class="size-3.5" aria-hidden="true" />
                {{ t('desktopAuth.remaining', { time: timeLeft }) }}
              </span>
            </dt>
            <dd data-testid="confirmation-code" class="mt-2 text-center font-mono text-2xl font-semibold tracking-widest text-highlighted" dir="ltr">
              {{ code }}
            </dd>
          </div>
        </dl>
        <div class="space-y-3 text-sm leading-relaxed">
          <p class="flex gap-2 text-default">
            <UIcon name="i-kubai-shield-check" class="mt-1 size-4 shrink-0 text-primary" aria-hidden="true" />
            <span>{{ t('desktopAuth.access') }}</span>
          </p>
          <p id="desktop-warning" class="flex gap-2 text-warning">
            <UIcon name="i-kubai-triangle-alert" class="mt-1 size-4 shrink-0" aria-hidden="true" />
            <span>{{ t('desktopAuth.confirm') }}</span>
          </p>
        </div>
        <div class="grid grid-cols-2 gap-3">
          <Button data-testid="deny" variant="outline" class="h-11 rounded-full" type="button" :disabled="submitting" @click="decide(false)">
            {{ t('desktopAuth.deny') }}
          </Button>
          <Button data-testid="approve" class="h-11 rounded-full" type="button"
            aria-describedby="desktop-warning" :disabled="submitting" @click="decide(true)">
            {{ t('desktopAuth.allow') }}
          </Button>
        </div>
        <p v-if="submitting" role="status" class="text-center text-sm text-muted">{{ t('desktopAuth.submitting') }}</p>
      </div>
      <div v-else class="mt-6 space-y-3 text-center" :role="status === 'failed' ? 'alert' : 'status'">
        <div class="flex justify-center">
          <UIcon v-if="status === 'approved'" name="i-kubai-circle-check" class="size-10 text-success" aria-hidden="true" />
          <UIcon v-else-if="status === 'expired'" name="i-kubai-clock" class="size-10 text-muted" aria-hidden="true" />
          <UIcon v-else name="i-kubai-triangle-alert" class="size-10 text-warning" aria-hidden="true" />
        </div>
        <h3 class="font-semibold text-highlighted">{{ t('desktopAuth.' + status) }}</h3>
        <p class="text-sm leading-relaxed text-muted">{{ t('desktopAuth.' + hints[status]) }}</p>
        <Button v-if="status === 'failed'" type="button" variant="outline" class="rounded-full" @click="load">
          {{ t('desktopAuth.retry') }}
        </Button>
        <Button v-if="status === 'changed'" type="button" variant="outline" class="rounded-full" @click="reload">
          {{ t('desktopAuth.refresh') }}
        </Button>
      </div>
    </main>
  </AuthLayout>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { desktopAuthAPI, type DesktopDecision } from '@/api/desktopAuth'
import { getStoredUserID } from '@/api/tokenRefresh'
import AuthLayout from '@/components/layout/AuthLayout.vue'
import { useAuthStore } from '@/stores/auth'
import { Button } from '@/components/ui/button'

const { t } = useI18n()
const route = useRoute()
const auth = useAuthStore()
const hints = {
  approved: 'approvedHint', denied: 'deniedHint', expired: 'restart', invalid: 'restart',
  failed: 'failedHint', changed: 'changedHint'
} as const
type State = 'loading' | 'pending' | keyof typeof hints
const status = ref<State>('loading')
const submitting = ref(false)
const code = ref('')
const remaining = ref(0)
const timeLeft = computed(() => {
  const minutes = Math.floor(remaining.value / 60)
  const seconds = String(remaining.value % 60).padStart(2, '0')
  return `${minutes}:${seconds}`
})
let generation = 0
let requestID = ''
let accountID: number | undefined
let expiresAt = 0
let timer: number | undefined

function stopTimer() {
  window.clearInterval(timer)
  timer = undefined
}

function validAccount() {
  return accountID && auth.user?.id === accountID && getStoredUserID() === accountID
}

function checkAccount() {
  if ((status.value === 'loading' || status.value === 'pending') && !validAccount()) {
    generation++
    stopTimer()
    status.value = 'changed'
    submitting.value = false
  }
}

function tick() {
  remaining.value = Math.max(0, Math.ceil((expiresAt - Date.now()) / 1000))
  if (!remaining.value && !submitting.value) {
    stopTimer()
    status.value = 'expired'
  }
}

function finalState(value: DesktopDecision): State {
  return value === 'approved' || value === 'denied' || value === 'expired' ? value : 'failed'
}

function errorState(error: unknown): State {
  const httpStatus = (error as { status?: number } | null)?.status
  if (httpStatus === 410) return 'expired'
  if (httpStatus === 400 || httpStatus === 404) return 'invalid'
  return 'failed'
}

async function load() {
  const current = ++generation
  stopTimer()
  submitting.value = false
  status.value = 'loading'
  code.value = ''
  const id = route.query.request_id
  if (window.self !== window.top || typeof id !== 'string' || !/^[A-Za-z0-9_-]{43}$/.test(id)
    || Object.keys(route.query).length !== 1 || route.hash) {
    status.value = 'invalid'
    return
  }
  requestID = id
  accountID = auth.user?.id
  checkAccount()
  if (generation !== current) return
  try {
    const info = await desktopAuthAPI.info(id)
    if (generation !== current) return
    checkAccount()
    if (generation !== current) return
    if (info.status !== 'pending') {
      status.value = finalState(info.status)
      return
    }
    if (!Number.isInteger(info.expires_in) || info.expires_in > 300 || typeof info.user_code !== 'string' || !/^[A-Z0-9]{4}-[A-Z0-9]{4}$/.test(info.user_code)) {
      status.value = 'invalid'
      return
    }
    if (info.expires_in <= 0) {
      status.value = 'expired'
      return
    }
    code.value = info.user_code
    expiresAt = Date.now() + info.expires_in * 1000
    status.value = 'pending'
    tick()
    timer = window.setInterval(tick, 1000)
  } catch (error) {
    if (current === generation) status.value = errorState(error)
  }
}

async function decide(approve: boolean) {
  if (submitting.value || status.value !== 'pending') return
  checkAccount()
  tick()
  if (status.value !== 'pending') return
  const current = generation
  submitting.value = true
  stopTimer()
  try {
    const result = await desktopAuthAPI.decide(requestID, approve)
    if (generation === current) status.value = finalState(result.status)
  } catch (error) {
    if (generation === current) status.value = errorState(error)
  } finally {
    if (generation === current) submitting.value = false
  }
}

function reload() {
  window.location.reload()
}

watch(() => route.fullPath, load, { immediate: true })
watch(() => auth.user?.id, checkAccount)
onMounted(() => window.addEventListener('storage', checkAccount))
onBeforeUnmount(() => {
  generation++
  stopTimer()
  window.removeEventListener('storage', checkAccount)
})
</script>
