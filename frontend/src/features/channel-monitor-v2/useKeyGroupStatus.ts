import { shallowRef, watch, type Ref } from 'vue'
import { getLiveGroups, type GroupLiveStatus } from '@/api/channelMonitorV2'
import type { PlatformChannelStatus } from './channelLiveStatus'

export function useKeyGroupStatus(visible: Ref<boolean>) {
  const statuses = shallowRef(new Map<number, PlatformChannelStatus[]>())
  let cached: GroupLiveStatus[] = []
  let refreshAt = 0
  watch(visible, (open, _, onCleanup) => {
    statuses.value = new Map()
    if (!open) return
    const controller = new AbortController()
    let refresh: ReturnType<typeof setTimeout>
    let expiry: ReturnType<typeof setTimeout>
    onCleanup(() => {
      controller.abort()
      clearTimeout(refresh)
      clearTimeout(expiry)
    })
    function display(rows: GroupLiveStatus[]) {
      clearTimeout(expiry)
      const byGroup = new Map<number, PlatformChannelStatus[]>()
      const now = Date.now()
      let nextExpiry = Infinity
      for (const row of rows) {
        const expiryTime = row.expires_at ? Date.parse(row.expires_at) : 0
        const group = byGroup.get(row.group_id) ?? []
        group.push({ platform: row.platform, state: expiryTime > now ? row.state : 'pending' })
        byGroup.set(row.group_id, group)
        if (expiryTime > now) nextExpiry = Math.min(nextExpiry, expiryTime)
      }
      statuses.value = byGroup
      if (Number.isFinite(nextExpiry)) expiry = setTimeout(() => display(rows), nextExpiry - now)
    }
    async function load() {
      try {
        const result = await getLiveGroups(controller.signal)
        if (!controller.signal.aborted) {
          cached = result
          refreshAt = Date.now() + 60_000
          display(cached)
        }
      } catch {
        if (!controller.signal.aborted) {
          cached = []
          refreshAt = 0
          display(cached)
        }
      } finally {
        if (!controller.signal.aborted) refresh = setTimeout(load, 60_000)
      }
    }
    const remaining = refreshAt - Date.now()
    if (remaining > 0) {
      display(cached)
      refresh = setTimeout(load, remaining)
    } else {
      void load()
    }
  })
  return statuses
}
