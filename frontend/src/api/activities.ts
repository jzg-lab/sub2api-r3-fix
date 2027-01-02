import { apiClient } from './client'
import type { ActionCaptchaRequestProof, ActivityBenefitState, ActivityTokenRates } from '@/types'

export type Phase = 'draft' | 'upcoming' | 'active' | 'paused' | 'ended' | 'exhausted'
export interface Step { tokens: number; hours: number }
export const invitationLimits = { title: 22, models: 44, headline: 20, split: 32, cap: 36, pool: 44, scan: 20 }
export interface ActivityConfig {
  invitation?: Partial<Record<keyof typeof invitationLimits, string>>
  preview_user_id?: number
  claim_aliyun?: boolean
  metering?: ActivityTokenRates
  title: string
  description: string
  theme: 'midnight' | 'ruby' | 'jade'
  group_id: number
  starts_at: string
  ends_at: string
  budget: number
  daily_budget?: number
  rules: { newcomer: Step; inviter: Step[] }
}
export interface Activity extends ActivityConfig {
  early_access?: boolean
  metering_changed_at?: string
  id: number
  revision: number
  phase: Phase
  state: 'draft' | 'published' | 'paused'
  hidden: boolean
  issued: number
  daily_committed?: number
  reserved: number
  group_name: string
}
export type Action = 'save' | 'publish' | 'publish_hidden' | 'hide' | 'show' | 'pause' | 'resume' | 'shorten' | 'end_now'
export type ActivityRewardEntry = Pick<Activity, 'id' | 'title' | 'group_name' | 'ends_at' | 'phase' | 'metering' | 'metering_changed_at'> & {
  summary?: ActivityRewardSummary
}
export interface ActivityList { items: Activity[]; rewards?: ActivityRewardEntry[]; now: string; template?: ActivityConfig }
export interface ActivityBenefit {
  metering?: ActivityTokenRates
  campaign_id: number
  user_id: number
  title: string
  group_id: number
  group_name: string
  granted: number
  used: number
  held: number
  frozen: number
  usable: number
  expiring: number
  next_expiry: string | null
  state: ActivityBenefitState
  keys?: { id: number; name: string }[]
}
export interface ActivityKeyOptions {
  name: string
  ip_whitelist: string[]
  ip_blacklist: string[]
  expires_at?: string
}
export interface ActivityGroupBenefit extends Pick<ActivityBenefit, 'campaign_id' | 'group_id' | 'title' | 'used' | 'metering'> {
  issued: number
  site_credits?: number | null
  cache_hit?: number | null
  holders: number
  logged_tokens: number
  estimated_cost_usd: number | null
}
export interface BenefitFilters {
  page: number
  user_id?: number
  group_id?: number
  campaign_id?: number
  state?: ActivityBenefit['state']
}
export interface ActivityInvite { activity_id: number; activity_code: string }
export interface ActivityLot extends Step {
  id: number
  kind: 'newcomer' | 'inviter'
  used: number
  held: number
  state: 'waiting' | 'active' | 'frozen' | 'expired' | 'spent' | 'revoked' | 'lapsed'
  granted_at: string | null
  expires_at: string | null
}
type MemberState = 'pending' | 'review' | 'approved' | 'rejected'
interface ActivityParticipation {
  state: MemberState | 'none'
  newcomer: boolean
  newcomer_applied?: boolean
  invited: number
  pending: number
  deadline: string
  can_unlock: boolean
}
export interface ActivityRewardSummary extends ActivityParticipation {
  usable: number
  frozen?: number
  waiting: number
  used: number
  granted: number
  next_expiry: string | null
}
export interface ActivityProgress extends ActivityParticipation {
  claim_aliyun?: boolean
  code?: string
  key_count?: number
  grants: ActivityLot[]
}
export type Decision = 'approve' | 'reject' | 'freeze' | 'unfreeze' | 'revoke'
export type WarningKind = 'invite_cluster' | 'shared_source' | 'many_sources'
export interface ActivityFreezeWarning {
  id: number
  campaign_id: number
  title: string
  kind: WarningKind
  tokens: number
  created_at: string
}
export interface FreezeBalance {
  decision: 'freeze_balance'
  user_id: number
  grant_ids: number[]
  warning_kind: WarningKind
  reason: string
}
export interface Review {
  user_id: number
  decision: Decision
  grant_id?: number
  reason: string
}
export interface ActivityReport {
  large_invites?: { inviter_id: number; registrations: number; approved: number; recent: number; in_review: number; related: number }[]
  total: number
  metrics: {
    members: number; registrations: number; converted: number; in_review: number
    available: number; budget: number; reserved: number; issued: number
    daily_budget?: number; daily_committed?: number
    used: number; held: number; frozen: number; rejected: number
    requests: number; logged_tokens: number; zero_token_requests: number; log_excess?: number
    settled_tokens?: number; saved_tokens?: number; due_tokens?: number; debited_tokens?: number
    shortfall_tokens?: number; inconsistent_usage?: number
    estimated_cost_usd: number | null; price_fallbacks: number
    oldest_review: string | null
    risks: { risk: string; total: number; pending: number; approved: number }[]
  }
  members: {
    user_id: number; inviter_id: number | null; state: MemberState; risk: string; method: string
    joined_at: string; applied_at: string | null; verified_at: string | null; ordinal: number | null
    same_network: number; same_device: number; grants: ActivityLot[]
  }[]
  reviews: (Review & { id: number; reviewer_id: number; created_at: string; warning_kind?: WarningKind })[]
}

export const activityAPI = {
  freezeWarnings: async () => (await apiClient.get<ActivityFreezeWarning[]>('/activities/freeze-warnings')).data,
  readFreezeWarning: (id: number, warning: number) => apiClient.post(`/activities/${id}/freeze-warnings/${warning}/read`),
  benefits: async (state?: 'active') =>
    (await apiClient.get<{ items: ActivityBenefit[] }>('/activities/benefits', { params: { state } })).data.items,
  adminBenefits: async (params: BenefitFilters) =>
    (await apiClient.get<{ items: ActivityBenefit[]; total: number }>('/admin/activities/benefits', { params })).data,
  benefitGroupIDs: async () => (await apiClient.get<number[]>('/admin/activities/benefit-groups')).data,
  benefitGroups: async (id: number) =>
    (await apiClient.get<ActivityGroupBenefit[]>('/admin/activities/benefit-groups/' + id)).data,
  createKey: async (id: number, operation: string, options?: ActivityKeyOptions | { visible_only: true }) =>
    (await apiClient.post<{ id: number }>(`/activities/${id}/keys`, options ?? {}, { headers: { 'Idempotency-Key': operation } })).data,
  landing: async (id: number, code: string) => (await apiClient.get<{ item: Activity; valid: boolean }>('/auth/activities/' + id, { params: { code } })).data,
  progress: async (id: number) => (await apiClient.get<ActivityProgress>(`/activities/${id}/progress`)).data,
  share: async (id: number) => (await apiClient.post<ActivityProgress>(`/activities/${id}/share`)).data,
  unlock: async (id: number, proof: ActionCaptchaRequestProof) => (await apiClient.post<ActivityProgress>(`/activities/${id}/unlock`, proof)).data,
  report: async (id: number, page: number, state: string, user_id?: number) =>
    (await apiClient.get<ActivityReport>(`/admin/activities/${id}/report`, { params: { page, state, user_id } })).data,
  decide: async (id: number, review: Review | FreezeBalance) => apiClient.post(`/admin/activities/${id}/reviews`, review),
  list: async () => (await apiClient.get<ActivityList>('/activities')).data,
  admin: async () => (await apiClient.get<ActivityList>('/admin/activities')).data,
  change: async (id: number, revision: number, action: Action, config?: ActivityConfig) => {
    const data = { revision, action, config }
    const result = id
      ? await apiClient.put<Activity>('/admin/activities/' + id, data)
      : await apiClient.post<Activity>('/admin/activities', data)
    return result.data
  }
}
