import type { Level } from '@/api/membership'

// Built-in finishes follow the level ID even when a neighbouring level is removed.
const finishes = ['base', 'bronze', 'silver', 'gold', 'platinum', 'diamond']
export function memberFinish(level: Level, index: number) {
  const builtin = finishes.indexOf(level.id)
  return builtin < 0 ? Math.min(index, finishes.length - 1) : builtin
}
