import { apiClient } from '../client'

export interface CallRiskFilter {
  scope: 'daily' | 'activity'
  group_id?: number
  campaign_id?: number
}

export interface CallEvidence {
  user_id: number
  source: string
  keys: number
  requests: number
  recent: number
  minutes: number
  reward?: { available: number; held: number; frozen: number; grant_ids: number[] }
  tokens: number
  total_tokens: number
  first_at: string
  last_at: string
}

export interface CallSignal {
  also_shared?: boolean
  kind: 'invite_cluster' | 'shared_source' | 'many_sources'
  campaign_id?: number
  inviter_id?: number
  count: number
  requests: number
  tokens: number
  last_at: string
  evidence: CallEvidence[]
}

export interface CallRiskReport {
  as_of: string
  requests: number
  verified: number
  proxy_requests: number
  tokens: number
  users: number
  sources: number
  flagged_users: number
  clusters: number
  shared: number
  spread: number
  signals: CallSignal[]
}

export async function getCallRisk(params: CallRiskFilter, signal?: AbortSignal) {
  return (await apiClient.get<CallRiskReport>('/admin/risk-control/calls', { params, signal })).data
}
