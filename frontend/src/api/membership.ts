import { apiClient } from './client'

export const menuGroups = ['work','tools','billing','benefits'] as const
export type MenuGroup = typeof menuGroups[number]
export interface MenuRule { path: string; group: MenuGroup; hidden: boolean }
export interface Level {
  id: string
  name: string
  icon: string
  color: string
  threshold: number
  rate: number
  reward: number
  note: string
}
export interface Config { levels: Level[]; menu: MenuRule[]; description: string }
export interface Rules { config: Config; revision: number }
export interface MembershipSummary extends Rules { level: string; manual: boolean; total: number }
export interface Membership extends MembershipSummary {
  pending: number
  upgrades: number
  claimed: string[]
  history: { id: number; kind: string; amount: number; bonus: number; created_at: string; level_id: string | null }[]
}
export interface MemberList extends Rules {
  counts: Record<string, number>
  total: number
  items: { id: number; email: string; total: number; manual_level: string | null; level: string }[]
}
export const membershipAPI = {
  summary: async () => (await apiClient.get<MembershipSummary>('/user/membership?summary=1')).data,
  get: async () => (await apiClient.get<Membership>('/user/membership')).data,
  claim: async (revision: number) => (await apiClient.post<{ credited: number }>('/user/membership/claim', {revision})).data,
  list: async (page: number, q: string) => (await apiClient.get<MemberList>('/admin/membership', { params: { page, q } })).data,
  preview: async (rules: Rules) => (await apiClient.put<{ affected: number }>('/admin/membership?preview=1', rules)).data,
  save: async (rules: Rules) => (await apiClient.put<{ revision: number }>('/admin/membership', rules)).data,
  assign: async (uid: number, level: string, revision: number) => apiClient.put('/admin/membership/' + uid, { level, revision })
}
