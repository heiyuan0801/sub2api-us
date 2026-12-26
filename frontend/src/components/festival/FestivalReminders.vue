<template>
  <div class="reminders">
    <h3><UIcon name="i-lucide-bell-ring" class="size-[17px] shrink-0" aria-hidden="true" /> {{ t('admin.festival.reminders.heading') }}</h3>
    <div class="settings">
      <label><input v-model="r.home" type="checkbox" /> {{ t('admin.festival.reminders.homePopup') }}</label>
      <label><input v-model="r.floating" type="checkbox" /> {{ t('admin.festival.reminders.floatingGift') }}</label>
      <label>{{ t('admin.festival.reminders.warmupHours') }}<input v-model.number="r.warmup_hours" type="number" min="1" max="8760" required /></label>
      <label>{{ t('admin.festival.reminders.endHours') }}<input v-model.number="r.end_hours" type="number" min="1" max="8760" required /></label>
      <label v-if="r.floating">
        {{ t('admin.festival.reminders.floatingLabel') }}
        <input v-model="r.floating_text" maxlength="32" :placeholder="t('admin.festival.reminders.floatingPlaceholder')" />
      </label>
    </div>
    <p>{{ t('admin.festival.reminders.overviewHint') }}</p>
    <div v-for="phase in phases" :key="phase.key" class="phase">
      <div class="controls">
        <strong>{{ t(phase.titleKey) }}</strong>
        <label><input v-model="r[phase.key].popup" type="checkbox" /> {{ t('admin.festival.reminders.popup') }}</label>
        <label><input v-model="r[phase.key].notify" type="checkbox" /> {{ t('admin.festival.reminders.notify') }}</label>
        <select
          v-model="r[phase.key].frequency"
          :aria-label="t('admin.festival.reminders.freqLabel', { phase: t(phase.titleKey) })"
          :disabled="!r[phase.key].popup"
        >
          <option value="once">{{ t('admin.festival.reminders.freqOnce') }}</option>
          <option value="daily">{{ t('admin.festival.reminders.freqDaily') }}</option>
          <option value="session">{{ t('admin.festival.reminders.freqSession') }}</option>
          <option value="visit">{{ t('admin.festival.reminders.freqVisit') }}</option>
        </select>
      </div>
      <textarea
        v-model.trim="r[phase.key].text"
        :aria-label="t('admin.festival.reminders.copyLabel', { phase: t(phase.titleKey) })"
        maxlength="240"
        rows="2"
        :placeholder="cfg.ops?.popup_text || cfg.subtitle || t('admin.festival.reminders.copyPlaceholder')"
      />
    </div>
    <p>{{ t('admin.festival.reminders.notifyHint') }}</p>

    <h3><UIcon name="i-lucide-send" class="size-[17px] shrink-0" aria-hidden="true" /> {{ t('admin.festival.reminders.warmupHeading') }}</h3>
    <label><input v-model="r.warmup_invite" type="checkbox" /> {{ t('admin.festival.reminders.warmupEnable') }}</label>
    <p v-if="!cfg.invite" class="warn">{{ t('admin.festival.reminders.warmupNeedInvite') }}</p>
    <p v-else>
      {{
        t('admin.festival.reminders.warmupInfo', {
          invitee: cfg.rewards.signup.invitee,
          inviter: cfg.rewards.signup.inviter,
        })
      }}
    </p>
    <label>
      {{ t('admin.festival.reminders.templateLabel') }}
      <textarea
        ref="editor"
        v-model="r.invite_text"
        rows="3"
        maxlength="500"
        :placeholder="t('admin.festival.reminders.templatePlaceholder')"
      />
    </label>
    <div class="tokens">
      <button v-for="token in tokenList" :key="token.key" type="button" @click="add(token.key)">
        + {{ t(token.labelKey) }}
      </button>
    </div>
    <div class="sample">
      <b>{{ t('admin.festival.reminders.previewTitle') }}</b>
      <div>{{ previewMessage }}</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { FestivalConfig, FestivalReminders } from '@/api/festival'
import { inviteMessage, phases } from './promotion'

const { t, locale } = useI18n()
const props = defineProps<{ cfg: FestivalConfig }>()
const r = defineModel<FestivalReminders>({ required: true })
const tokenList = [
  { key: 'event_name', labelKey: 'admin.festival.reminders.tokens.eventName' },
  { key: 'friend_reward', labelKey: 'admin.festival.reminders.tokens.friendReward' },
  { key: 'inviter_reward', labelKey: 'admin.festival.reminders.tokens.inviterReward' },
  { key: 'start_time', labelKey: 'admin.festival.reminders.tokens.startTime' },
  { key: 'end_time', labelKey: 'admin.festival.reminders.tokens.endTime' },
  { key: 'invite_link', labelKey: 'admin.festival.reminders.tokens.inviteLink' },
] as const
const editor = ref<HTMLTextAreaElement>()
const previewMessage = computed(() => {
  const key =
    props.cfg.rewards.signup.invitee > 0
      ? 'festival.invite.defaultMessageWithReward'
      : 'festival.invite.defaultMessage'
  return inviteMessage(props.cfg, t('admin.festival.reminders.sampleLink'), {
    locale: locale.value,
    formatDefault: (values) => t(key, values),
  })
})
function add(token: string) {
  const el = editor.value
  if (!el || el.value.length - (el.selectionEnd - el.selectionStart) + token.length + 2 > 500) return
  el.setRangeText('{' + token + '}', el.selectionStart, el.selectionEnd, 'end')
  r.value.invite_text = el.value
  el.focus()
}
</script>

<style scoped>
.reminders {margin:22px 0; border-block:1px solid var(--ui-border);padding-bottom:20px}
h3,.controls,.tokens {display:flex;flex-wrap:wrap;align-items:center;gap:10px}
h3 {font-size:16px;font-weight:650;margin:24px 0 16px;color:var(--ui-text-highlighted)}
.settings {display:grid;grid-template-columns:repeat(auto-fit,minmax(min(235px,100%),1fr));gap:15px}
p,.sample {font-size:13px;line-height:1.7;color:var(--ui-text-muted);margin:12px 0}
.phase,.sample {border:1px solid var(--ui-border);padding:14px;border-radius:10px;margin-top:12px}
.controls {gap:12px 18px;font-size:14px}
input[type=checkbox] {accent-color:var(--ui-primary);vertical-align:-2px;width:15px;height:15px}
textarea,select {background:var(--ui-bg);border:1px solid var(--ui-border-accented);border-radius:8px;padding:8px 10px;color:var(--ui-text-highlighted);font-size:14px}
textarea {width:100%;resize:vertical;display:block;margin-top:10px;line-height:1.6}
select {margin-left:auto}
.tokens {margin-top:10px;gap:7px}
.tokens button {border:1px solid var(--ui-border-accented);background:var(--ui-bg);color:var(--ui-text);padding:5px 9px;font-size:12px;border-radius:8px}
.tokens button:hover,.sample {background:var(--ui-bg-elevated)}
.sample {white-space:pre-wrap;overflow-wrap:anywhere;margin-bottom:0}
.sample b {display:block;color:var(--ui-text-highlighted);margin-bottom:5px}
.warn {color:var(--ui-warning)}
@media(max-width:580px){select{width:100%}.controls strong{width:100%}}
</style>
