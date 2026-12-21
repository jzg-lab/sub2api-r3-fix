import type { TeamProfile } from '@/api/teams'

export const money = (n?: number | null) =>
  n == null ? '—' : '$' + n.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 8 })
export const errorText = (e: unknown, fallback: string) => (e as { message?: string })?.message || fallback

export function profile(team?: TeamProfile): TeamProfile {
  return {
    name: team?.name ?? '',
    description: team?.description ?? '',
    max_members: team?.max_members ?? 20,
    max_api_keys: team?.max_api_keys ?? 50,
    allow_member_key_creation: team?.allow_member_key_creation ?? true,
    daily_limit_usd: team?.daily_limit_usd || null,
    monthly_limit_usd: team?.monthly_limit_usd || null
  }
}
