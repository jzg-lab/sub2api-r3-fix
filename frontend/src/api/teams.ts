import { apiClient } from './client'

export type Role = 'owner' | 'admin' | 'member' | 'platform'
export interface TeamShortcuts {
  pending: number
  items: Array<{
    id: number
    name: string
    role: Role
    status: string
    quota_used: number
    quota_limit: number
  }>
}
export interface TeamProfile {
  name: string
  description: string
  max_members: number
  max_api_keys: number
  allow_member_key_creation: boolean
  daily_limit_usd: number | null
  monthly_limit_usd: number | null
}
export interface Team extends TeamProfile {
  id: number
  owner_user_id: number
  owner?: string
  status: 'active' | 'disabled'
  deleted_at?: string
  created_at: string
  my_role: Role
  my_quota_used: number
  my_quota_limit: number
  balance?: number
  frozen_balance?: number
  daily_usage_usd?: number
  monthly_usage_usd?: number
  member_count: number
  api_key_count: number
}
export interface TeamMember {
  user_id: number
  username: string
  email?: string
  role: Role
  status: 'active' | 'suspended'
  joined_at: string
  quota_used: number | null
  quota_limit: number | null
}
export interface Invitation {
  id: number
  email?: string
  team_id: number
  team_name: string
  expires_at: string
  role: Role
  used_count: number
  max_uses: number
}
export interface TeamKey {
  id: number
  user_id: number
  name: string
  suffix: string
  group_ids: number[]
  group_name: string
  quota: number
  quota_used: number
  concurrency: number
  rate_limit_5h: number
  rate_limit_1d: number
  rate_limit_7d: number
  ip_whitelist: string[] | null
  expires_at: string | null
  status: string
}
export interface Workspace extends Team {
  members: TeamMember[]
  invitations: Invitation[]
  keys: TeamKey[]
}
export interface Ledger {
  id: number
  created_at: string
  actor_user_id: number
  action: string
  amount: number
  team_balance_after: number
  note: string
}
export interface Page<T> {
  items: T[]
  total: number
}
interface Cost {
  tokens: number
  total_cost: number
  actual_cost: number
}
interface TeamLog extends Cost {
  id: number
  created_at: string
  user_id: number
  key_name: string
  model: string
}
export interface TeamUsage extends Cost, Page<TeamLog> {
  members: Array<{ user_id: number; requests: number; tokens: number; actual_cost: number }>
}

export function teamsAPI(admin = false) {
  const root = admin ? '/admin/teams' : '/teams'
  const path = (id: number) => root + '/' + id
  return {
    root,
    path,
    shortcuts: async (userId?: number) =>
      (await apiClient.get<TeamShortcuts>(root + '/shortcuts', { params: { user_id: userId } })).data,
    list: async (params: object) => (await apiClient.get<Page<Team>>(root, { params })).data,
    create: async (profile: TeamProfile) => (await apiClient.post<{ id: number }>(root, profile)).data,
    inbox: async (token: string) =>
      (token
        ? await apiClient.post<Invitation[]>(root + '/invitations/preview', { token })
        : await apiClient.get<Invitation[]>(root + '/invitations')
      ).data,
    respond: async (id: number, accept: boolean, token: string) =>
      (await apiClient.post<{ id: number }>(root + '/invitations/respond', { id, accept, token })).data,
    get: async (id: number) => (await apiClient.get<Workspace>(path(id))).data,
    save: (id: number, data: TeamProfile) => apiClient.put(path(id), data),
    status: (id: number, status: string) => apiClient.put(path(id) + '/status', { status }),
    member: (id: number, uid: number, data: object) => apiClient.patch(path(id) + '/members/' + uid, data),
    invite: async (id: number, data: object) =>
      (await apiClient.post<{ token: string }>(path(id) + '/invitations', data)).data,
    revoke: (id: number, invite: number) => apiClient.delete(path(id) + '/invitations/' + invite),
    keys: async (id: number, data: object) =>
      (await apiClient.post<{ key: string }>(path(id) + '/keys', data)).data,
    wallet: (id: number, data: object) => apiClient.post(path(id) + '/wallet', data),
    lifecycle: (id: number, data: object) => apiClient.post(path(id) + '/lifecycle', data),
    usage: async (id: number, params: object) =>
      (await apiClient.get<TeamUsage>(path(id) + '/usage', { params })).data,
    ledger: async (id: number, page: number) =>
      (await apiClient.get<Page<Ledger>>(path(id) + '/ledger', { params: { page } })).data
  }
}
