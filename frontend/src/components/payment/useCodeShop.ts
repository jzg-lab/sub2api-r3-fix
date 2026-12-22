import { computed } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import { useMembershipStore } from '@/stores/membership'
import { codeShop } from '@/utils/recharge'

export function useCodeShop() {
  const app = useAppStore()
  const auth = useAuthStore()
  const membership = useMembershipStore()
  return computed(() => {
    const item = codeShop(app.cachedPublicSettings)
    if (!item || auth.isSimpleMode || (item.id && !auth.isAdmin && !membership.visible('/custom/' + item.id))) return
    return item
  })
}
