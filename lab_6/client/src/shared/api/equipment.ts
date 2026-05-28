import { cachedListFetch, cachedListFetchViaMeta } from './cache/fetch'
import { cacheKeys, queryKey } from './cache/keys'
import { publishCacheStatus } from './cache/status'
import {
  invalidateAllEquipmentDomain,
  invalidateCatalog,
  invalidateEquipment,
  invalidateLocations,
  invalidateModels,
  invalidateTypes,
} from './cache/store'
import { apiFetch, apiFetchWithMeta } from './http'
import type { CachedFetchResult } from './cache/types'

export type EquipmentCategory = {
  id: number
  name: string
  description: string
  img: string
  img_url?: string
  comment: string
  is_active: boolean
  created_at: string
  updated_at: string
}

export type EquipmentModel = {
  id: number
  type_id: number
  name: string
  description: string
  is_consumable: boolean
  count: number
  img: string
  img_url?: string
  comment: string
  is_active: boolean
  created_at: string
  updated_at: string
  type?: EquipmentCategory
}

export type Location = {
  id: number
  name: string
  description?: string
  comment?: string
  is_active?: boolean
  created_at?: string
  updated_at?: string
}

export type EquipmentInstance = {
  id: number
  model_id: number
  location_id?: number | null
  name: string
  description: string
  invent_number: number
  /** Заводской номер (пустая строка, если не пропарсился / не указан) */
  factory_number?: string
  status: string
  qr_token: string
  qr_img?: string
  qr_img_url?: string
  img: string
  img_url?: string
  comment: string
  is_active: boolean
  created_at: string
  updated_at: string
  model?: EquipmentModel
  location?: Location | null
}

export type TypeCreateBody = {
  name: string
  description?: string
  img?: string
  comment?: string
  is_active?: boolean
}

export type TypeUpdateBody = {
  name?: string
  description?: string | null
  img?: string | null
  comment?: string | null
  is_active?: boolean | null
}

export type ModelCreateBody = {
  type_id: number
  name: string
  description?: string
  is_consumable?: boolean
  count?: number
  img?: string
  comment?: string
  is_active?: boolean
}

export type ModelUpdateBody = {
  type_id?: number
  name?: string
  description?: string | null
  is_consumable?: boolean | null
  count?: number | null
  img?: string | null
  comment?: string | null
  is_active?: boolean | null
}

export type LocationCreateBody = {
  name: string
  description?: string
  comment?: string
  is_active?: boolean
}

export type LocationUpdateBody = {
  name?: string
  description?: string | null
  comment?: string | null
  is_active?: boolean | null
}

export type EquipmentCreateBody = {
  model_id: number
  location_id?: number | null
  invent_number: number
  status?: string
  name?: string
  description?: string
  img?: string
  comment?: string
  is_active?: boolean
}

export type EquipmentUpdateBody = {
  location_id?: number | null
  status?: string
  name?: string
  description?: string | null
  img?: string
  comment?: string
  is_active?: boolean | null
}

function qs(params: Record<string, string | number | boolean | undefined>) {
  const u = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v === undefined || v === '') continue
    u.set(k, String(v))
  }
  const s = u.toString()
  return s ? `?${s}` : ''
}

function trackList<T>(resource: string, r: CachedFetchResult<T>): T {
  publishCacheStatus({
    resource,
    clientSource: r.source,
    serverCache: r.serverCache ?? r.meta?.cache,
    at: Date.now(),
  })
  return r.data
}

export const typesApi = {
  async list() {
    const r = await cachedListFetch<EquipmentCategory[]>(cacheKeys.typesList(), '/api/types')
    return trackList('types', r)
  },
  listCached(): Promise<CachedFetchResult<EquipmentCategory[]>> {
    return cachedListFetch(cacheKeys.typesList(), '/api/types')
  },
  get(id: number) {
    return apiFetch<EquipmentCategory>(`/api/types/${id}`)
  },
  async create(body: TypeCreateBody) {
    const item = await apiFetch<EquipmentCategory>('/api/types', { method: 'POST', body })
    invalidateCatalog()
    return item
  },
  async update(id: number, body: TypeUpdateBody) {
    const item = await apiFetch<EquipmentCategory>(`/api/types/${id}`, { method: 'PUT', body })
    invalidateCatalog()
    return item
  },
  async delete(id: number) {
    const res = await apiFetch<{ message?: string; id?: number }>(`/api/types/${id}`, { method: 'DELETE' })
    invalidateCatalog()
    return res
  },
}

export const modelsApi = {
  async list(opts?: { type_id?: number; consumable?: boolean }) {
    const q = queryKey({ type_id: opts?.type_id, consumable: opts?.consumable })
    const path = `/api/models${qs({ type_id: opts?.type_id, consumable: opts?.consumable })}`
    const r = await cachedListFetch<EquipmentModel[]>(cacheKeys.modelsList(q), path)
    return trackList('models', r)
  },
  async listWithMeta(opts?: { type_id?: number; consumable?: boolean }) {
    const q = queryKey({ type_id: opts?.type_id, consumable: opts?.consumable })
    const path = `/api/models${qs({ type_id: opts?.type_id, consumable: opts?.consumable })}`
    const r = await cachedListFetchViaMeta<EquipmentModel[]>(cacheKeys.modelsList(q), () =>
      apiFetchWithMeta<EquipmentModel[]>(path),
    )
    publishCacheStatus({
      resource: 'models',
      clientSource: r.source,
      serverCache: r.serverCache ?? r.meta?.cache,
      at: Date.now(),
    })
    return { data: r.data, meta: r.meta }
  },
  get(id: number) {
    return apiFetch<EquipmentModel>(`/api/models/${id}`)
  },
  async create(body: ModelCreateBody) {
    const item = await apiFetch<EquipmentModel>('/api/models', { method: 'POST', body })
    invalidateModels()
    invalidateEquipment()
    return item
  },
  async update(id: number, body: ModelUpdateBody) {
    const item = await apiFetch<EquipmentModel>(`/api/models/${id}`, { method: 'PUT', body })
    invalidateModels()
    invalidateEquipment()
    return item
  },
  async delete(id: number) {
    const res = await apiFetch<{ message?: string; id?: number }>(`/api/models/${id}`, { method: 'DELETE' })
    invalidateModels()
    invalidateEquipment()
    return res
  },
}

export const locationsApi = {
  async list() {
    const r = await cachedListFetch<Location[]>(cacheKeys.locationsList(), '/api/locations')
    return trackList('locations', r)
  },
  get(id: number) {
    return apiFetch<Location>(`/api/locations/${id}`)
  },
  async create(body: LocationCreateBody) {
    const item = await apiFetch<Location>('/api/locations', { method: 'POST', body })
    invalidateLocations()
    invalidateEquipment()
    return item
  },
  async update(id: number, body: LocationUpdateBody) {
    const item = await apiFetch<Location>(`/api/locations/${id}`, { method: 'PUT', body })
    invalidateLocations()
    invalidateEquipment()
    return item
  },
  async delete(id: number) {
    const res = await apiFetch<{ message?: string; id?: number }>(`/api/locations/${id}`, { method: 'DELETE' })
    invalidateLocations()
    invalidateEquipment()
    return res
  },
}

export const instancesApi = {
  async list(opts?: { status?: string; category?: string; location_id?: number; search?: string; include_inactive?: boolean }) {
    const q = queryKey(opts ?? {})
    const path = `/api/equipment${qs(opts ?? {})}`
    const r = await cachedListFetch<EquipmentInstance[]>(cacheKeys.equipmentList(q), path)
    return trackList('equipment', r)
  },
  async listWithMeta(opts?: { status?: string; category?: string; location_id?: number; search?: string; include_inactive?: boolean }) {
    const q = queryKey(opts ?? {})
    const path = `/api/equipment${qs(opts ?? {})}`
    const r = await cachedListFetchViaMeta<EquipmentInstance[]>(cacheKeys.equipmentList(q), () =>
      apiFetchWithMeta<EquipmentInstance[]>(path),
    )
    publishCacheStatus({
      resource: 'equipment',
      clientSource: r.source,
      serverCache: r.serverCache ?? r.meta?.cache,
      at: Date.now(),
    })
    return { data: r.data, meta: r.meta }
  },
  get(id: number) {
    return apiFetch<EquipmentInstance>(`/api/equipment/${id}`)
  },
  async create(body: EquipmentCreateBody) {
    const item = await apiFetch<EquipmentInstance>('/api/equipment', { method: 'POST', body })
    invalidateEquipment()
    return item
  },
  async update(id: number, body: EquipmentUpdateBody) {
    const item = await apiFetch<EquipmentInstance>(`/api/equipment/${id}`, { method: 'PUT', body })
    invalidateEquipment()
    return item
  },
  async delete(id: number) {
    const res = await apiFetch<{ message?: string; id?: number }>(`/api/equipment/${id}`, { method: 'DELETE' })
    invalidateEquipment()
    return res
  },
}

export { invalidateAllEquipmentDomain, invalidateCatalog, invalidateEquipment, invalidateTypes }
