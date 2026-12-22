import type { CustomMenuItem, PublicSettings } from '@/types'

export function isCodeShop(item: CustomMenuItem) {
  return item.visibility === 'user' && item.label.trim() === '兑换码购买' && !item.page_slug && isShopUrl(item.url)
}

export function isShopUrl(value: string) {
  if (!/^https?:\/\//i.test(value) || /[\\\r\n\t]/.test(value)) return false
  try {
    const url = new URL(value)
    return ['https:', 'http:'].includes(url.protocol) && !url.username && !url.password
  } catch {
    return false
  }
}

export function codeShop(settings?: Partial<PublicSettings> | null) {
  const shop = settings?.redeem_shop
  if (shop) {
    if (!shop.enabled || !isShopUrl(shop.url)) return
    return {
      id: shop.legacy_menu_id ?? '', label: '兑换码购买', url: shop.url, visibility: 'user',
      hide_open_button: shop.hide_open_button, icon_svg: '', sort_order: 0
    } satisfies CustomMenuItem
  }
  // Older hosts only expose the shop as an external menu.
  return settings?.custom_menu_items?.filter(isCodeShop).sort((a, b) => a.sort_order - b.sort_order)[0]
}

export type RechargeMethod = 'online' | 'redeem' | 'usdt'

// Match the provider's local method code, never a translated display name.
// Fiat pricing, payment links and settlement stay with the configured gateway.
export function isUsdtMethod(type: string): boolean {
  return /^usdt(?:_|$)/.test(type)
}
