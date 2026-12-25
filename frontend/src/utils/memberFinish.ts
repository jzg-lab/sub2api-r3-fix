import type { Level } from '@/api/membership'

// Match the built-in IDs, not prices or the current order. Only translate untouched
// legacy presentation defaults. Never rewrite a saved rule, an ID or a claim.
const defaults = [
  { id: 'base', name: '普通会员', icon: 'star', color: '#5271bd', tone: '#28999e', sky: 'comet' },
  { id: 'bronze', name: '青铜会员', icon: 'star', color: '#af734e', tone: '#b67c56', sky: 'moon' },
  { id: 'silver', name: '白银会员', icon: 'shield', color: '#69839a', tone: '#387ccc', sky: 'planet' },
  { id: 'gold', name: '黄金会员', icon: 'crown', color: '#c49029', tone: '#f3a927', sky: 'star' },
  { id: 'platinum', name: '铂金会员', icon: 'crown', color: '#138584', tone: '#7995e6', sky: 'galaxy' },
  { id: 'diamond', name: '黑金会员', icon: 'shield', color: '#b89555', tone: '#c49b58', sky: 'singularity' }
] as const

export function memberFinish(level: Level, index: number) {
  const builtin = defaults.findIndex(item => item.id === level.id)
  return builtin < 0 ? Math.max(0, Math.min(index, defaults.length - 1)) : builtin
}

export function skyName(finish: number) {
  return defaults[finish].sky
}

// Both camera views use the same level, icon and benefits.
export function memberArt(finish: number, closeUp: boolean) {
  return finish === 5 && closeUp ? 'horizon' : skyName(finish)
}

export function memberName(level: Level, translate: (key: string) => string) {
  const original = defaults.find(item => item.id === level.id)
  return original && level.name === original.name ? translate('membership.sky.' + original.sky) : level.name
}

export function memberTone(level: Level) {
  const original = defaults.find(item => item.id === level.id)
  return original && level.color.toLowerCase() === original.color ? original.tone : level.color
}

export function customMark(level: Level) {
  return defaults.find(item => item.id === level.id)?.icon !== level.icon
}
