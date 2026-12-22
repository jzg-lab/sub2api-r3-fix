import type { CustomMenuItem, PublicSettings } from '@/types'

export function isCodeShop(item: CustomMenuItem) {
  if (item.visibility !== 'user' || item.label.trim() !== '兑换码购买' || item.page_slug) return false
  try {
    const url = new URL(item.url)
    return ['https:', 'http:'].includes(url.protocol) && !url.username && !url.password
  } catch {
    return false
  }
}

export function codeShop(settings?: Partial<PublicSettings> | null) {
  return settings?.custom_menu_items?.filter(isCodeShop).sort((a, b) => a.sort_order - b.sort_order)[0]
}

export type RechargeMethod = 'online' | 'redeem' | 'usdt'

// Match the provider's local method code, never a translated display name.
// Fiat pricing, payment links and settlement stay with the configured gateway.
export function isUsdtMethod(type: string): boolean {
  return /^usdt(?:_|$)/.test(type)
}
