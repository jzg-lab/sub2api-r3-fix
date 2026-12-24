import type { Group } from '@/types'

export type KeyGroupProvider = 'anthropic' | 'openai' | 'cn' | 'other'

export function sortKeyOptions<T>(
  items: T[],
  platformOf: (item: T) => Group['platform'] | undefined,
  rateOf: (item: T) => number
): T[] {
  // Keep the first appearance of each platform and the original order of equal rates.
  const byPlatform = new Map<Group['platform'] | undefined, T[]>()
  for (const item of items) {
    const platform = platformOf(item)
    const bucket = byPlatform.get(platform)
    if (bucket) bucket.push(item)
    else byPlatform.set(platform, [item])
  }
  return [...byPlatform.values()].flatMap(bucket => bucket.sort((a, b) => rateOf(a) - rateOf(b)))
}

export function keyGroupProvider(group: Pick<Group, 'name' | 'platform'>): KeyGroupProvider {
  if (['kimi', 'zhipu', 'deepseek', 'minimax'].includes(group.platform)) return 'cn'
  // ponytail: legacy compatible groups named 国产 lack a display category; add one if naming stops being sufficient.
  if (group.platform === 'openai' && group.name.includes('国产')) return 'cn'
  if (group.platform === 'anthropic') return 'anthropic'
  if (group.platform === 'openai') return 'openai'
  return 'other'
}
