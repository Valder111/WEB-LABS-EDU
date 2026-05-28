import type { ApiResponse } from './types'

export class ApiError extends Error {
  code?: string
  field?: string
  status?: number

  constructor(message: string, opts?: { code?: string; field?: string; status?: number }) {
    super(message)
    this.name = 'ApiError'
    this.code = opts?.code
    this.field = opts?.field
    this.status = opts?.status
  }
}

type ApiFetchOptions = Omit<RequestInit, 'body' | 'method'> & {
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE'
  body?: unknown
}

export async function apiFetch<T>(path: string, options: ApiFetchOptions = {}): Promise<T> {
  const res = await fetch(path, {
    method: options.method ?? 'GET',
    headers: {
      'Content-Type': 'application/json',
      ...(options.headers ?? {}),
    },
    credentials: 'include',
    body: options.body === undefined ? undefined : JSON.stringify(options.body),
  })

  const contentType = res.headers.get('content-type') ?? ''
  const isJson = contentType.includes('application/json')
  const payload = (isJson ? await res.json() : null) as ApiResponse<T> | null

  if (!res.ok) {
    const msg = payload?.error?.message ?? `HTTP ${res.status}`
    throw new ApiError(msg, {
      code: payload?.error?.code,
      field: payload?.error?.field,
      status: res.status,
    })
  }

  if (!payload) {
    throw new ApiError('Пустой ответ сервера', { status: res.status })
  }

  if (!payload.success) {
    throw new ApiError(payload.error?.message ?? 'Ошибка запроса', {
      code: payload.error?.code,
      field: payload.error?.field,
      status: res.status,
    })
  }

  return payload.data as T
}

