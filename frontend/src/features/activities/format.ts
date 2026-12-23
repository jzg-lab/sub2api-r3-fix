import type { Activity, ActivityConfig, Phase, Step } from '@/api/activities'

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

export function currentPhase(item: Activity, now: number): Phase {
  if (item.state === 'draft') return 'draft'
  if (now >= Date.parse(item.ends_at)) return 'ended'
  if (item.state === 'paused') return 'paused'
  if (now < Date.parse(item.starts_at)) return 'upcoming'
  if (item.budget - item.issued < item.rules.newcomer.tokens) return 'exhausted'
  return 'active'
}

export function copySettings(item: ActivityConfig): ActivityConfig {
  const { title, description, theme, group_id, starts_at, ends_at, budget, concurrency, tpm, burst, rules } = item
  return {
    title, description, theme, group_id, starts_at, ends_at, budget, concurrency, tpm, burst,
    rules: { newcomer: { ...rules.newcomer }, inviter: rules.inviter.map(step => ({ ...step })) }
  }
}
