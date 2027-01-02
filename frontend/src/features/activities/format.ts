import type { Activity, ActivityConfig, ActivityInvite, ActivityProgress, Phase, Step } from '@/api/activities'
import type { ActivityTokenRates } from '@/types'

export function activityInvite(id: unknown, code: unknown): ActivityInvite | undefined {
  if ((typeof id !== 'number' && typeof id !== 'string') || !/^[1-9]\d*$/.test(String(id)) || !Number.isSafeInteger(Number(id))) return
  if (typeof code !== 'string' || !/^[a-f0-9]{12}$/i.test(code)) return
  return { activity_id: Number(id), activity_code: code.toUpperCase() }
}

export function inviteURL(id: number, code: string) {
  return new URL(`/invite/${id}/${encodeURIComponent(code)}`, window.location.origin).href
}

export function available(item: Activity) {
  return Math.max(0, item.budget - item.issued - (item.reserved || 0))
}

export function tokens(value: number, locale: string) {
  if (locale.startsWith('zh')) {
    if (value >= 100_000_000 && value % 1_000_000 === 0) return value / 100_000_000 + ' 亿'
    if (value >= 10_000 && value % 100 === 0) return value / 10_000 + ' 万'
  } else {
    if (value >= 1_000_000_000 && value % 10_000_000 === 0) return value / 1_000_000_000 + 'B'
    if (value >= 1_000_000 && value % 10_000 === 0) return value / 1_000_000 + 'M'
  }
  return value.toLocaleString(locale)
}

export function total(steps: Step[]) {
  return steps.reduce((sum, step) => sum + Number(step.tokens), 0)
}

export const baseRates = { input: 10000, output: 10000, cache_write: 10000, cache_read: 10000 }
type Translate = (key: string, values: Record<string, number | string>) => string
export function invitationCopy(item: ActivityConfig, locale: string, t: Translate) {
  const { newcomer, inviter } = item.rules
  const first = inviter[0]
  const ready = first?.tokens && newcomer.tokens
  const amount = (n: number) => tokens(n, locale)
  // Published templates already include a first-invite amount after the model list.
  const models = item.description.match(/^支持 ([^。\n]+)。首邀成功，双方各领 [\d.]+ [万亿] Token！$/)?.[1].replace(/、/g, ' · ') ?? ''
  return {
    title: item.title, models, scan: t('activities.scan', {}),
    headline: ready ? t('activities.jointReward', { amount: amount(total([first, newcomer])) }) : '',
    split: ready ? t('activities.firstInvite', { inviter: amount(first.tokens), newcomer: amount(newcomer.tokens) }) : '',
    cap: t('activities.inviteCap', { count: inviter.length, amount: amount(total(inviter)) }),
    pool: t('activities.invitePool', { budget: amount(item.budget) }),
    terms: t('activities.posterTerms', { hours: newcomer.hours }),
    ends: t('activities.ends', { time: displayTime(item.ends_at) })
  }
}

function readDiscount(r: typeof baseRates) {
  return r.input === 10000 && r.output === 10000 && r.cache_write === 10000 && r.cache_read > 0 && r.cache_read < 10000
}

export function meteringText(rates: ActivityTokenRates | null | undefined, t: Translate) {
  const r = rates ?? baseRates
  if ('cache_tiers' in r) {
    const parts = r.cache_tiers.map(({ threshold, rate }, i) =>
      (i === 0 ? '≥' : '') + threshold / 100 + (i === 0 ? '%' : '–<' + r.cache_tiers[i - 1].threshold / 100 + '%') + ' ×' + rate / 10000)
    parts.push('<' + r.cache_tiers[r.cache_tiers.length - 1].threshold / 100 + '% ×' + r.below_rate / 10000)
    return t('activities.meter.tierRule', { bands: parts.join(' · ') })
  }
  if ('cache_threshold' in r) {
    return t('activities.meter.thresholdRule', {
      percent: r.cache_threshold / 100, below: r.below_rate / 10000, hit: r.hit_rate / 10000
    })
  }
  if (readDiscount(r)) {
    return t(r.cache_read === 5000 ? 'activities.meter.half' : 'activities.meter.cache', { percent: r.cache_read / 100 })
  }
  if (Object.values(r).every(n => n === 10000)) return t('activities.meter.raw', {})
  return t('activities.meter.rule', {
    input: r.input / 10000, output: r.output / 10000, write: r.cache_write / 10000, read: r.cache_read / 10000
  })
}

// Only the per-counter cache discount has an all-cache theoretical limit.
export function benefitOffer(item: ActivityConfig, locale: string, t: Translate) {
  const rates = item.metering
  if (rates && 'below_rate' in rates) return meteringText(rates, t)
  if (!rates || !readDiscount(rates) || !Number.isSafeInteger(rates.cache_read)) return ''
  const amount = total(item.rules.inviter)
  if (!Number.isSafeInteger(amount) || amount <= 0) return ''
  const limit = Number(BigInt(amount) * 10000n / BigInt(rates.cache_read))
  if (!Number.isSafeInteger(limit) || limit <= amount) return ''
  return t('activities.meter.offer', { discount: meteringText(rates, t), limit: tokens(limit, locale) })
}

// Keep individual milestones and collapse only long runs of identical rewards.
export function rewardBands(steps: Step[]) {
  const bands: (Step & { from: number; to: number; first: number; sum: number })[] = []
  let sum = 0
  for (let i = 0; i < steps.length; i++) {
    const step = steps[i]
    const start = i
    if (steps.length > 16) {
      while (steps[i + 1]?.tokens === step.tokens && steps[i + 1]?.hours === step.hours) i++
      if (i - start < 2) i = start
    }
    const first = sum + Number(step.tokens)
    sum += Number(step.tokens) * (i - start + 1)
    bands.push({ ...step, from: start + 1, to: i + 1, first, sum })
  }
  return bands
}

export function milestones(steps: Step[]) {
  if (steps.length < 5) return []
  const bands = rewardBands(steps)
  const last = bands[bands.length - 1]
  const peaks = bands.filter((band, i) => i + 1 < bands.length && band.tokens > bands[i + 1].tokens)
  if (steps.length <= 16) {
    if (!peaks.length) return []
    const first = bands.find(b => b.sum >= 100_000_000)
    return [...(first && first.to < peaks[0].to ? [first] : []), ...peaks.slice(0, 2), last]
  }
  if (peaks.length) return [...peaks.slice(0, 3), last]
  const base = last.from > 1 && last.to > last.from ? bands[bands.length - 2] : undefined
  return base ? [base, last] : [last]
}

// All campaigns use the same Beijing clock regardless of the browser timezone.
export function beijing(date: string | number) {
  const ms = new Date(date).getTime()
  return Number.isFinite(ms) ? new Date(ms + 8 * 3_600_000).toISOString().slice(0, 16) : ''
}

export function fromBeijing(value: string) {
  const ms = Date.parse(value + '+08:00')
  return value && Number.isFinite(ms) ? new Date(ms).toISOString() : ''
}

export function displayTime(date: string) {
  return beijing(date).replace('T', ' ')
}

export function verificationLabel(progress: Pick<ActivityProgress, 'state' | 'can_unlock'>, phase: Phase) {
  if (progress.state === 'pending' && !progress.can_unlock && phase === 'ended') return 'activities.claimClosed'
  return 'activities.member.' + progress.state
}

export function currentPhase(item: Activity, now: number): Phase {
  if (item.state === 'draft') return 'draft'
  if (now >= Date.parse(item.ends_at)) return 'ended'
  if (item.state === 'paused') return 'paused'
  if (!item.early_access && now < Date.parse(item.starts_at)) return 'upcoming'
  if (available(item) < item.rules.newcomer.tokens) return 'exhausted'
  return 'active'
}

export function copySettings(item: ActivityConfig): ActivityConfig {
  const { title, description, theme, group_id, starts_at, ends_at, budget, rules } = item
  return {
    title, description, theme, group_id, starts_at, ends_at, budget,
    ...(item.invitation && { invitation: { ...item.invitation } }),
    ...(item.claim_aliyun && item.preview_user_id ? { preview_user_id: item.preview_user_id } : {}),
    ...(item.claim_aliyun ? { claim_aliyun: true } : {}),
    ...(item.metering ? { metering: 'cache_tiers' in item.metering ? { ...item.metering, cache_tiers: item.metering.cache_tiers.map(tier => ({ ...tier })) } : { ...item.metering } } : {}),
    ...(item.daily_budget ? { daily_budget: item.daily_budget } : {}),
    rules: { newcomer: { ...rules.newcomer }, inviter: rules.inviter.map(step => ({ ...step })) }
  }
}
