import { apiFetch, apiFetchWithMeta } from './http'

export type ActivityLog = {
  id: number
  user_id?: number | null
  entity_type: string
  entity_id?: number | null
  activity: string
  type: string
  comment: string
  created_at: string
  user?: { id?: number; username?: string; email?: string } | null
}

function qs(params: Record<string, string | number | undefined>) {
  const u = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v === undefined || v === '') continue
    u.set(k, String(v))
  }
  const s = u.toString()
  return s ? `?${s}` : ''
}

export const activityApi = {
  list(opts?: { limit?: number; offset?: number; type?: string }) {
    return apiFetch<ActivityLog[]>(`/api/activity${qs(opts ?? {})}`)
  },
  listWithMeta(opts?: { limit?: number; offset?: number; type?: string }) {
    return apiFetchWithMeta<ActivityLog[]>(`/api/activity${qs(opts ?? {})}`)
  },
}
