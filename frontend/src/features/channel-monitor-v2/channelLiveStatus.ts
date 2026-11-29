import type { MonitorMatrixRow } from '@/api/channelMonitorV2'

export type ChannelLiveState = NonNullable<MonitorMatrixRow['live']>['state']
export interface PlatformChannelStatus {
  platform: string
  state: ChannelLiveState
}

export const liveBadgeClass = { pending: 'badge-gray', normal: 'badge-success', rechecking: 'badge-warning', abnormal: 'badge-danger' }

export function currentChannelLive(live: MonitorMatrixRow['live'], now: number) {
  return live && Date.parse(live.expires_at) > now ? live : undefined
}
