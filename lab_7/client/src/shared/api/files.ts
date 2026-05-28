import { assertUploadSize } from '../lib/uploadLimits'
import { ApiError, apiFetch } from './http'
import type { ApiResponse } from './types'

export type FileUploadResponse = {
  key: string
  url?: string
}

function qs(prefix?: string) {
  if (!prefix) return ''
  const u = new URLSearchParams()
  u.set('prefix', prefix.replace(/^\//, ''))
  return `?${u.toString()}`
}

/** Multipart upload to MinIO; returns object key for img / document fields */
export async function uploadFile(file: File, prefix?: string): Promise<FileUploadResponse> {
  try {
    assertUploadSize(file, prefix)
  } catch (e) {
    const msg = e instanceof Error ? e.message : 'Файл слишком большой'
    throw new ApiError(msg, { code: 'FILE_TOO_LARGE', field: 'file' })
  }

  const fd = new FormData()
  fd.append('file', file)

  const res = await fetch(`/api/files${qs(prefix)}`, {
    method: 'POST',
    body: fd,
    credentials: 'include',
  })

  const ct = res.headers.get('content-type') ?? ''
  const isJson = ct.includes('application/json')
  const payload = (isJson ? await res.json() : null) as ApiResponse<FileUploadResponse> | null

  if (!res.ok) {
    const msg = payload?.error?.message ?? `HTTP ${res.status}`
    throw new ApiError(msg, {
      code: payload?.error?.code,
      field: payload?.error?.field,
      status: res.status,
    })
  }

  if (!payload?.success || !payload.data) {
    throw new ApiError(payload?.error?.message ?? 'Ошибка загрузки файла', { status: res.status })
  }

  return payload.data
}

export type PresignResponse = {
  key: string
  url: string
  expires?: number
}

export type ListedStorageObject = {
  key: string
  size: number
  last_modified: string
  content_type?: string
}

export type FileBrowseResponse = {
  items: ListedStorageObject[]
  next_cursor?: string
}

function browseQs(opts: { prefix?: string; recursive?: boolean; limit?: number; cursor?: string }) {
  const u = new URLSearchParams()
  if (opts.prefix) u.set('prefix', opts.prefix.replace(/^\//, ''))
  if (opts.recursive === false) u.set('recursive', 'false')
  if (opts.limit != null && opts.limit > 0) u.set('limit', String(opts.limit))
  if (opts.cursor) u.set('cursor', opts.cursor)
  const s = u.toString()
  return s ? `?${s}` : ''
}

/** Листинг объектов MinIO (лаборант / зав. инвентарём / админ). */
export function browseStorage(opts?: { prefix?: string; recursive?: boolean; limit?: number; cursor?: string }) {
  return apiFetch<FileBrowseResponse>(`/api/files/browse${browseQs(opts ?? {})}`)
}

/** Удаление объекта из MinIO (роли admin и laborant на сервере). */
export async function deleteStorageObject(key: string): Promise<void> {
  const u = new URLSearchParams()
  u.set('key', key)
  const res = await fetch(`/api/files?${u.toString()}`, { method: 'DELETE', credentials: 'include' })
  const ct = res.headers.get('content-type') ?? ''
  const isJson = ct.includes('application/json')
  const payload = (isJson ? await res.json() : null) as ApiResponse<unknown> | null
  if (!res.ok) {
    throw new ApiError(payload?.error?.message ?? `HTTP ${res.status}`, { status: res.status })
  }
}

export async function presignGet(key: string, expiresSec?: number): Promise<PresignResponse> {
  const u = new URLSearchParams()
  u.set('key', key)
  if (expiresSec != null) u.set('expires', String(expiresSec))
  const res = await fetch(`/api/files/presign?${u.toString()}`, { credentials: 'include' })
  const ct = res.headers.get('content-type') ?? ''
  const isJson = ct.includes('application/json')
  const payload = (isJson ? await res.json() : null) as ApiResponse<PresignResponse> | null
  if (!res.ok) {
    throw new ApiError(payload?.error?.message ?? `HTTP ${res.status}`, { status: res.status })
  }
  if (!payload?.success || !payload.data) {
    throw new ApiError(payload?.error?.message ?? 'Ошибка presign', { status: res.status })
  }
  return payload.data
}
