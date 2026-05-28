import { invalidateEquipment } from './cache/store'
import { apiFetch, apiFetchWithMeta } from './http'

export type WriteOffCreateBody = {
  item_id?: number
  model_id?: number
  quantity?: number
  name: string
  reason: string
  act_number: string
  comment?: string
}

export type WriteOff = {
  id: number
  item_id?: number | null
  model_id: number
  authorized_by_id: number
  name: string
  reason: string
  act_number: string
  quantity: number
  comment?: string
  created_at: string
  item?: { id: number; name?: string }
  model?: { id: number; name?: string }
  authorized_by?: { id: number; username?: string }
}

export const writeoffsApi = {
  list(params?: { limit?: number; offset?: number }) {
    const u = new URLSearchParams()
    if (params?.limit != null) u.set('limit', String(params.limit))
    if (params?.offset != null) u.set('offset', String(params.offset))
    const q = u.toString()
    return apiFetchWithMeta<WriteOff[]>(`/api/writeoffs${q ? `?${q}` : ''}`)
  },

  async create(body: WriteOffCreateBody) {
    const item = await apiFetch<WriteOff>('/api/writeoffs', { method: 'POST', body })
    invalidateEquipment()
    return item
  },

  get(id: number) {
    return apiFetch<WriteOff>(`/api/writeoffs/${id}`)
  },
}
