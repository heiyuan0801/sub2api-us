<template>
  <AuthLayout>
    <main class="space-y-4" :aria-busy="busy">
      <h2 class="text-lg font-semibold text-highlighted">{{ t('mobileAuth.deleteTitle') }}</h2>
      <p class="break-words text-sm font-medium">{{ auth.user?.email || auth.user?.username }}</p>
      <p v-if="callback" class="text-sm text-muted">{{ t('mobileAuth.returnToApp') }}</p>
      <p v-else class="text-sm text-muted">{{ t('mobileAuth.deleteHint') }}</p>
      <p v-if="message" role="alert" class="text-sm text-error">{{ t(message) }}</p>
      <Button v-if="callback" class="w-full" @click="returnToPhone">{{ t('mobileAuth.openApp') }}</Button>
      <form v-else-if="ready" class="space-y-4" @submit.prevent="decide(true)">
        <label v-if="requiresPassword" class="block text-sm">
          {{ t('mobileAuth.password') }}
          <input v-model="password" class="input mt-1 w-full" type="password" autocomplete="current-password" maxlength="256" required />
        </label>
        <label v-if="requiresOtp" class="block text-sm">
          {{ t('mobileAuth.otp') }}
          <input v-model.trim="otp" class="input mt-1 w-full" inputmode="numeric" autocomplete="one-time-code" pattern="[0-9]{6}" required />
        </label>
        <Button v-if="fresh" type="button" class="w-full" :disabled="busy" @click="loginAgain">
          {{ t('mobileAuth.retryLogin') }}
        </Button>
        <Button v-else type="submit" class="w-full" :disabled="busy">{{ t('mobileAuth.verify') }}</Button>
        <Button type="button" variant="outline" class="w-full" :disabled="busy" @click="decide(false)">
          {{ t('mobileAuth.cancelDelete') }}
        </Button>
      </form>
    </main>
  </AuthLayout>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AuthLayout from '@/components/layout/AuthLayout.vue'
import { Button } from '@/components/ui/button'
import { useAuthStore } from '@/stores/auth'
import { mobileAuthAPI } from '@/api/mobileAuth'

const { t } = useI18n()
const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const { client_id, state, redirect_uri } = route.query
const request = (client_id === 'openmo-ios' || client_id === 'openmo-android') &&
  typeof state === 'string' && /^[a-zA-Z0-9_-]{43}$/.test(state) && redirect_uri === 'openmo://auth'
  ? { client_id, state, redirect_uri } as const : null
const password = ref('')
const otp = ref('')
const ready = ref(false)
const busy = ref(false)
const fresh = ref(false)
const requiresPassword = ref(false)
const requiresOtp = ref(false)
const callback = ref('')
const message = ref('')
let live = true

onBeforeUnmount(() => { live = false; password.value = ''; otp.value = '' })
onMounted(async () => {
  if (!request) { message.value = 'mobileAuth.wrongAccount'; return }
  busy.value = true
  try {
    const result = await mobileAuthAPI.deletionReauth(request)
    if (typeof result.password_required !== 'boolean' || typeof result.totp_required !== 'boolean') throw new Error()
    requiresPassword.value = result.password_required
    requiresOtp.value = result.totp_required
    ready.value = true
  } catch {
    message.value = 'mobileAuth.wrongAccount'
  } finally {
    busy.value = false
  }
})

async function loginAgain() {
  if (busy.value) return
  busy.value = true
  const redirect = route.fullPath
  try {
    await auth.logout()
    if (live) await router.replace({ path: '/login', query: { redirect } })
  } finally {
    busy.value = false
  }
}

function returnToPhone() {
  if (live && callback.value) window.location.assign(callback.value)
}

async function decide(approve: boolean) {
  if (!request || !ready.value || busy.value) return
  busy.value = true
  message.value = ''
  try {
    const result = await mobileAuthAPI.deletionReauth(request, approve
      ? { approve, password: password.value, totp_code: otp.value } : { approve })
    const link = result.redirect_url
    if (!link?.startsWith('openmo://auth?') || link.includes('#')) throw new Error()
    const params = new URL(link).searchParams
    if (params.get('state') !== request.state || params.get('action') !== 'delete_reauth') throw new Error()
    const safe = new URLSearchParams({ action: 'delete_reauth', state: request.state })
    if (approve) {
      const ticket = params.get('reauth_ticket')
      if (!ticket || !/^[A-Za-z0-9_-]{43}$/.test(ticket)) throw new Error()
      safe.set('reauth_ticket', ticket)
    } else {
      safe.set('error', 'access_denied')
    }
    callback.value = 'openmo://auth?' + safe.toString()
    returnToPhone()
  } catch (error) {
    fresh.value = (error as { reason?: string })?.reason === 'FRESH_LOGIN_REQUIRED'
    message.value = fresh.value ? 'mobileAuth.freshLogin' : 'mobileAuth.verifyFailed'
  } finally {
    password.value = ''
    otp.value = ''
    busy.value = false
  }
}
</script>
