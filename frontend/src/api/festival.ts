import { apiClient } from './client'
import type { RewardActivityConfig } from './rewardActivities'

interface Pair { inviter: number; invitee: number }
export interface FestivalConfig {
  key: string
  revision: string
  enabled: boolean
  theme: string
  paused?: boolean
  archived?: boolean
  ops?: FestivalOptions
  title: string
  subtitle: string
  starts_at: string
  ends_at: string
  daily_cents: number
  total_cents: number
  activities: RewardActivityConfig
  invite: boolean
  rewards: { signup: Pair; signup_inviter_limit?: number; recharge: Pair; min_recharge: number; every_recharge: boolean }
  recharge: boolean
  tiers: { min_amount: number; bonus_percent: number }[]
  card: boolean
}

interface Entry {
  kind: 'signup' | 'invite' | 'topup' | 'check_in' | 'wheel' | 'packet' | 'exchange' | 'voucher' | 'ranking' | 'bargain'
  cents: number
  time: string
}

export interface Festival {
  warmup_invite?: boolean
  config: FestivalConfig
  now: string
  affiliate_enabled: boolean
  payment_enabled: boolean
  exhausted: boolean
  stats: {
    today: number
    used: number
    reserved: number
    earned: number
    invited: number
    entries: Entry[] | null
    winners: Entry[] | null
  }
}

export async function getFestival(personal = false, key = '', visit = false) {
  const { data } = await apiClient.get<Festival | { disabled: true }>(personal ? '/festival/me' : '/festival', { params: { key: key || undefined, visit: visit ? 1 : undefined } })
  return 'disabled' in data ? null : data
}

export async function manageFestival(config?: FestivalConfig, key = '') {
  const endpoint = '/admin/festival'
  return config
    ? (await apiClient.put<Festival>(endpoint, config)).data
    : (await apiClient.get<Festival>(endpoint, {params: { key: key || undefined }})).data
}

export function money(cents: number) {
  return '$' + (cents / 100).toFixed(2)
}

export function shanghai(iso: string) {
  return new Date(Date.parse(iso) + 8 * 3600000).toISOString().slice(0, 16)
}

export function formatFestivalTime(iso: string, locale = 'en', short = false) {
  const ts = Date.parse(iso)
  if (!Number.isFinite(ts)) return iso
  try {
    return new Intl.DateTimeFormat(locale, short
      ? { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' }
      : { year: 'numeric', month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit', timeZoneName: 'short' }
    ).format(new Date(ts))
  } catch {
    return shanghai(iso).replace('T', ' ')
  }
}

export interface FestivalItem {
  id: string
  name: string
  kind: 'draw' | 'balance' | 'image' | 'video' | 'group'
  stars: number
  cents: number
  stock: number
  limit: number
  group_id: number
  percent: number
  hours: number
}
export type SocialGame = 'boost' | 'cut'
export interface FestivalSocial {
  boost_enabled:boolean
  boost_stars:number
  boost_limit:number
  cut_enabled:boolean
  cut_cents:number
  cut_min:number
  cut_max:number
  help_limit:number
}

interface ShareInfo {
  own:boolean
  code:string
  count:number
  saved:number
  claimed:boolean
  helped:boolean
  recent:{time:string;me:boolean;cut:number;stars:number}[]
}
export type FestivalShare = ShareInfo & (
  {kind:'boost';stars:number;limit:number} |
  {kind:'cut';target:number;low:number;high:number}
)

export type FestivalPhase = 'warmup' | 'started' | 'ending'
export interface ReminderPhase {
  popup: boolean
  notify: boolean
  frequency: 'once' | 'daily' | 'session' | 'visit'
  text: string
}
export interface FestivalReminders extends Record<FestivalPhase, ReminderPhase> {
  home: boolean
  floating: boolean
  floating_text: string
  warmup_hours: number
  end_hours: number
  warmup_invite: boolean
  invite_text: string
}
export interface FestivalOptions {
  reminders?: FestivalReminders
  social: FestivalSocial
  banner: boolean
  popup: boolean
  snow: boolean
  banner_text: string
  popup_text: string
  background: string
  warning: number
  ip_limit: number
  device_limit: number
  login: number
  api_call: number
  streak: number
  assist: number
  calendar: number
  badge: string
  days: {date:string;budget:number;stars:number;prize:number;boost:number}[]
  shop: FestivalItem[]
  ranking: number[]
  packet_start: string
  packet_minutes: number
  packet_stock: number
  packet_min: number
  packet_max: number
}
export interface FestivalProgress {
  shares:FestivalShare[]
  helped:Record<SocialGame,number>
  stars:number
  draws:number
  packets:number
  tasks:{api_call:boolean;streak:boolean;friends:number;assisted:number}
  done:string[]
  days:string[]
  badges:string[]
  coupons:{type:FestivalItem['kind'];group:number|null;percent:number;expires:string;used:boolean;cents:number}[]
  board:{name:string;pos:number;me:boolean;score:number}[]
  items:{id:string;mine:number;sold:number}[]
  history:{name:string;kind:string;stars:number;time:string}[]
}
export interface FestivalReport {
  social:{invites:number;boosts:number;stars:number;rounds:number;cuts:number;claims:number;paid:number}
  campaigns:{key:string;title:string;start:string;end:string;enabled:boolean;paused:boolean;archived:boolean}[]
  visits:number
  participants:number
  new_users:number
  paying:number
  conversions:number
  revenue:Record<string,number>
  today_limit:number
  trend:{day:string;paid:Record<string,number>;rewards:number}[]
  prizes:{name:string;count:number;cents:number}[]
  risks:{user:number;owner:number;reason:string;time:string}[]
  count:number
  ledger:{id:number;kind:string;user_id:number;email:string;friend_id:number;order_id:number;cost:number;amount_cents:number;friend_cents:number;state:string;created_at:string;pending:number;recovered:number;friend_recovered:number}[]
}
export async function getProgress(key:string,share='') {
  return (await apiClient.get<FestivalProgress>('/festival/progress',{params:{key,share:share || undefined}})).data
}
export async function getBadges() {
  return (await apiClient.get<{badges:string[]}>('/festival/progress')).data.badges
}
export async function festivalAction(c:FestivalConfig,kind:string,item='',request='',share='') {
  return (await apiClient.post<{stars:number;cents:number;message:string;share?:string;boost?:number;cut?:number}>('/festival/actions',{key:c.key,revision:c.revision,kind,item,request,share})).data
}
export async function getFestivalReport(key:string,filter='',page=1) {
  return (await apiClient.get<FestivalReport>('/admin/festival/report',{params:{key,filter,page}})).data
}
export const themes: Record<string, [string, string]> = {
  christmas: ['Christmas Snow Night', ''],
  celebration: ['Holiday Gala', '#932532'],
  newyear: ['New Year', '#164686'],
  spring: ['Spring Festival', '#a9231f'],
  valentine: ["Valentine's Day", '#9c365d'],
  anniversary: ['Anniversary', '#50347c'],
  double11: ['Double 11', '#903c14'],
  custom: ['Custom Theme', '#145648'],
}
export const grantNames: Record<string, string> = {
  signup: 'Signup Bonus',
  invite: 'Referral Top-Up',
  topup: 'Top-Up Bonus',
  check_in: 'Daily Gift Box',
  wheel: 'Lucky Wheel',
  exchange: 'Star Exchange',
  packet: 'Flash Red Packet',
  ranking: 'Leaderboard Reward',
  bargain: 'Bargain Red Packet',
  voucher: 'Voucher Rebate',
}
export const itemNames = {
  balance: 'Balance Gift Pack',
  draw: 'Extra Spin',
  image: 'Image Voucher',
  video: 'Video Voucher',
  group: 'Group Rebate Voucher',
}
