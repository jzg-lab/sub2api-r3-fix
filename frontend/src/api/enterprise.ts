import { apiClient } from './client'

export interface Company {
  user_id: number
  name: string
  balance: string
  bonus_rate: number
  api_enabled: boolean
  has_token: boolean
}
export interface Partner extends Company {
  email: string
  revision: number
  group_ids: number[]
  status: string
}
export interface EnterpriseAccount extends Company {
  created_at: string
  groups: { id: number; name: string; rate_multiplier: number }[]
}
export interface EnterpriseReceipt {
  id: string
  settled_at: string
  request_id: string
  external_user_id?: string
  external_project_id?: string
  external_order_id?: string
  model: string
  group_id: number
  api_key_id: number
  input_tokens: number
  output_tokens: number
  cache_read_tokens: number
  cache_creation_tokens: number
  actual_cost: string
  rate_multiplier: number
}
export interface EnterpriseCredit {
  id: string
  created_at: string
  kind: 'online' | 'card' | 'refund' | 'admin'
  amount: string
  bonus: string
}
export interface Period { start: string; end: string }
interface Page<T> { items: T[]; next_cursor: string }

export const enterpriseAPI = {
  list: async (q: string, cursor: number) =>
    (await apiClient.get<Partner[]>('/admin/enterprises', { params: { q, cursor } })).data,
  save: async (company: Partner) => {
    const { user_id, name, bonus_rate, api_enabled, group_ids, revision } = company
    await apiClient.put('/admin/enterprises/' + user_id, { name, bonus_rate, api_enabled, group_ids, revision })
  },
  account: async () => (await apiClient.get<EnterpriseAccount>('/enterprise/account')).data,
  issue: async () => (await apiClient.post<{ token: string }>('/enterprise/token')).data.token,
  revoke: async () => { await apiClient.delete('/enterprise/token') },
  summary: async (params: Period) =>
    (await apiClient.get<{ requests: number; actual_cost: string }>('/enterprise/usage/summary', { params })).data,
  usage: async (period: Period, cursor: string) =>
    (await apiClient.get<Page<EnterpriseReceipt>>('/enterprise/usage', { params: { ...period, cursor, limit: 51 } })).data,
  credits: async (period: Period, cursor: string) =>
    (await apiClient.get<Page<EnterpriseCredit>>('/enterprise/credits', { params: { ...period, cursor, limit: 51 } })).data
}
