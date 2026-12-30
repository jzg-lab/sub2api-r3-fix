import { codeShop } from './recharge'
import { nativeTools } from './nativeTools'
import { menuGroups, type MenuGroup, type MenuRule } from '@/api/membership'
import type { PublicSettings } from '@/types'
import { FeatureFlags, resolveFeatureFlag, type RegisteredFeatureFlag } from '@/utils/featureFlags'
import { hasOnlineRecharge, resolveSiteBillingMode } from '@/utils/siteBillingMode'

export interface UserMenuEntry {
  path: string
  label: string
  group: MenuGroup
  iconSvg?: string
}

// Both the sidebar and its editor use the site's enabled links, before applying display preferences.
export function userMenu(settings: Partial<PublicSettings> | null, simple: boolean, t: (key: string) => string) {
  const mode = resolveSiteBillingMode(settings)
  const purchase = mode === 'recharge_only' ? 'nav.recharge' : mode === 'subscription_only' ? 'nav.subscribe' : 'nav.buySubscription'
  const items: UserMenuEntry[] = []
  function add(group: MenuGroup, path: string, key: string, advanced = false, flag?: RegisteredFeatureFlag) {
    if ((advanced && simple) || (flag && !resolveFeatureFlag(settings, FeatureFlags[flag]))) return
    items.push({ group, path, label: t(key) })
  }
  add('work', '/dashboard', 'nav.dashboard')
  add('work', '/keys', 'nav.apiKeys')
  add('work', '/usage', 'nav.usage', true)
  add('work', '/available-channels', 'nav.availableChannels', true, 'availableChannels')
  add('work', '/monitor', 'nav.channelStatus', false, 'channelMonitor')
  add('tools', '/quality-test', 'qualityTest.title')
  add('tools', '/settings/mcp', 'mcp.title', false, 'mcp')
  const [online, ranking] = nativeTools
  add('tools', online.path, online.titleKey)
  add('tools', '/teams', 'teams.title', true)
  add('tools', '/connect', 'guide.title')
  add('tools', ranking.path, ranking.titleKey)
  add('billing', '/purchase', purchase, true, 'payment')
  add('billing', '/subscriptions', 'nav.mySubscriptions', true, 'subscription')
  add('billing', '/orders', 'nav.myOrders', true, 'payment')
  if (!hasOnlineRecharge(settings)) add('billing', '/redeem', 'nav.redeem', true)
  add('benefits', '/vip', 'membership.title')
  add('benefits', '/activities', 'activities.title', true)
  add('benefits', '/activities/checkin', 'dashboard.checkin.title')
  add('benefits', '/affiliate', 'nav.affiliate', true, 'affiliate')
  const custom = (settings?.custom_menu_items ?? []).filter(i => i.visibility === 'user').sort((a,b) => a.sort_order - b.sort_order)
  const shop = !simple && codeShop(settings)
  for (const item of custom) {
    if (item === shop) continue
    if (nativeTools.some(tool => tool.previous === '/custom/' + item.id)) continue
    items.push({ path: '/custom/' + item.id, label: item.label, iconSvg: item.icon_svg,
      group: item.label.trim() === '兑换码购买' ? 'billing' : 'tools' })
  }
  return items
}

export function menuRules(entries: UserMenuEntry[], saved: MenuRule[] = []) {
  const paths = new Set(entries.map(item => item.path))
  const rules: MenuRule[] = []
  for (const rule of saved) {
    const tool = nativeTools.find(tool => tool.previous === rule.path)
    if (tool && saved.some(item => item.path === tool.path)) continue
    const path = tool?.path ?? rule.path
    if (paths.has(path)) rules.push({ ...rule, path })
  }
  for (const { path, group } of entries) {
    if (rules.some(r => r.path === path)) continue
    // Older saved menus predate these entries. Keep explicit positions and visibility.
    const after = path === '/activities' ? '/vip' : path === '/token-ranking' ? '/connect' : undefined
    const anchor = after ? rules.findIndex(r => r.path === after && r.group === group) : -1
    rules.splice(anchor < 0 ? rules.length : anchor + 1, 0, { path, group, hidden: false })
  }
  return rules
}

export function groupMenu<T extends UserMenuEntry>(items: T[], saved?: MenuRule[]) {
  const byPath = new Map(items.map(item => [item.path, item]))
  const rules = menuRules(items, saved)
  return menuGroups.map(group => ({
    group, items: rules.filter(r => r.group === group && !r.hidden).map(r => byPath.get(r.path)!)
  })).filter(section => section.items.length)
}
