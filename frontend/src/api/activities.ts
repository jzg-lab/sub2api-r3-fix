import { apiClient } from './client'

export type Phase = 'draft' | 'upcoming' | 'active' | 'paused' | 'ended' | 'exhausted'
export interface Step { tokens: number; hours: number }
export interface ActivityConfig {
  title: string
  description: string
  theme: 'midnight' | 'ruby' | 'jade'
  group_id: number
  starts_at: string
  ends_at: string
  budget: number
  concurrency: number
  tpm: number
  burst: number
  rules: { newcomer: Step; inviter: Step[] }
}
export interface Activity extends ActivityConfig {
  id: number
  revision: number
  phase: Phase
  state: 'draft' | 'published' | 'paused'
  issued: number
  group_name: string
}
export type Action = 'save' | 'publish' | 'pause' | 'resume'
export interface ActivityList { items: Activity[]; now: string; template?: ActivityConfig }

export const activityAPI = {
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
