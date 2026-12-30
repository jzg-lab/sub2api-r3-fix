import { apiClient } from '../client'

export type RiskQueue = 'focus' | 'low' | 'handled'
export type ReviewAction = 'normal' | 'snooze' | 'restore'
export interface CallRiskFilter {
  scope: 'daily' | 'activity'
  queue: RiskQueue
  group_id?: number
  campaign_id?: number
}

export interface CallEvidence {
  user_id: number
  source: string
  keys: number
  key_ids?: number[]
  registration?: string
  recent_cost?: number
  requests: number
  recent: number
  recent_tokens: number
  turn?: number
  near_limit?: boolean
  minutes: number
  reward?: { available: number; held: number; frozen: number; grant_ids: number[] }
  tokens: number
  total_tokens: number
  first_at: string
  last_at: string
}

export interface CallSignal {
  id: string
  key_id?: number
  key_name?: string
  overlap?: number
  owner_decision?: 'normal' | 'snooze'
  recent_cost?: number
  level: 'high' | 'medium' | 'low'
  review?: { decision: Exclude<ReviewAction, 'restore'>; expires_at: string }
  rotation?: number
  same_model?: boolean
  near_limit?: number
  heavy?: number
  recent_tokens: number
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
  high: number
  medium: number
  low: number
  queue: { high: number; medium: number; low: number; handled: number; confirmed?: number }
  signals: CallSignal[]
}

export async function getCallRisk(params: CallRiskFilter, signal?: AbortSignal) {
  return (await apiClient.get<CallRiskReport>('/admin/risk-control/calls', { params, signal })).data
}

export async function reviewCallRisk(params: CallRiskFilter, id: string, action: ReviewAction) {
  await apiClient.post('/admin/risk-control/calls/review', { id, action }, { params })
}

export interface CallRiskObservation {
  date: string
  sampled_at: string | null
  high: number
  medium: number
  low: number
  coverage: number
}

export async function getCallRiskObservations({ scope, campaign_id, group_id }: CallRiskFilter, signal: AbortSignal) {
  return (await apiClient.get<CallRiskObservation[]>('/admin/risk-control/calls/observations', {
    params: { scope, campaign_id, group_id }, signal
  })).data
}
