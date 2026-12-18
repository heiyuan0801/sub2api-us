import { formatFestivalTime, shanghai, type FestivalConfig, type FestivalPhase } from '@/api/festival'
import { extractApiErrorMessage } from '@/utils/apiError'

export function festivalErrorMessage(
  err: unknown,
  t: (key: string) => string,
  te: (key: string) => boolean,
  fallback: string
) {
  const reason = (err as { reason?: string } | null)?.reason
  if (typeof reason === 'string' && reason.startsWith('FESTIVAL_')) {
    const key = 'festival.errors.' + reason
    if (te(key)) return t(key)
  }
  return extractApiErrorMessage(err, fallback)
}

export const phases = [
  { key: 'warmup', titleKey: 'festival.phases.warmup.title', labelKey: 'festival.phases.warmup.label' },
  { key: 'started', titleKey: 'festival.phases.started.title', labelKey: 'festival.phases.started.label' },
  { key: 'ending', titleKey: 'festival.phases.ending.title', labelKey: 'festival.phases.ending.label' },
] as const

export function phaseAt(c: FestivalConfig | undefined, now: number): FestivalPhase | undefined {
  if (!c?.enabled || c.paused || c.archived) return
  const start = Date.parse(c.starts_at)
  const end = Date.parse(c.ends_at)
  if (!Number.isFinite(start + end) || now >= end) return
  const r = c.ops?.reminders
  if (now < start) {
    if (!r || now >= start - r.warmup_hours * 3600000) return 'warmup'
    return
  }
  const lead = Math.min((r?.end_hours ?? 24) * 3600000, (end - start) / 2)
  return now < end - lead ? 'started' : 'ending'
}

export function registrationLink(c: FestivalConfig, aff: string) {
  const url = new URL('/register', location.origin)
  url.search = new URLSearchParams({ aff, utm_source: 'festival', utm_campaign: c.key }).toString()
  return url.href
}

export interface InviteMessageOptions {
  locale?: string
  formatDefault?: (values: Record<string, string>) => string
}

export function inviteMessage(c: FestivalConfig, link: string, opts: InviteMessageOptions = {}) {
  const reward = c.rewards.signup.invitee
  const startFormatted = opts.locale ? formatFestivalTime(c.starts_at, opts.locale) : shanghai(c.starts_at).replace('T', ' ')
  const endFormatted = opts.locale ? formatFestivalTime(c.ends_at, opts.locale) : shanghai(c.ends_at).replace('T', ' ')
  const values: Record<string, string> = {
    event_name: c.title,
    friend_reward: '$' + reward.toFixed(2),
    inviter_reward: '$' + c.rewards.signup.inviter.toFixed(2),
    start_time: startFormatted,
    end_time: endFormatted,
    invite_link: link,
    活动名称: c.title,
    好友奖励: '$' + reward.toFixed(2),
    邀请人奖励: '$' + c.rewards.signup.inviter.toFixed(2),
    开始时间: startFormatted,
    结束时间: endFormatted,
    邀请链接: link,
  }
  const custom = c.ops?.reminders?.invite_text?.trim()
  if (!custom && opts.formatDefault) {
    const rendered = opts.formatDefault(values)
    return rendered.includes(link) ? rendered : rendered + '\n' + link
  }
  const template =
    custom ||
    "You're invited to {event_name}! " +
      (reward > 0 ? 'Sign up with my link and bind your account to receive a {friend_reward} bonus.' : '') +
      '\nEvent window: {start_time} – {end_time}. Subject to campaign budget and referral terms.\n{invite_link}'
  const text = template.replace(/\{([^{}\n]+)\}/g, (match, key) =>
    Object.prototype.hasOwnProperty.call(values, key) ? values[key] : match
  )
  return template.includes('{invite_link}') || template.includes('{邀请链接}') ? text : text + '\n' + link
}
