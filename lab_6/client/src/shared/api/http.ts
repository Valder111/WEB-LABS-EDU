import type { ApiMeta, ApiResponse } from './types'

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
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'
  body?: unknown
}

async function readJsonPayload<T>(res: Response): Promise<ApiResponse<T> | null> {
  const contentType = res.headers.get('content-type') ?? ''
  const isJson = contentType.includes('application/json')
  return (isJson ? await res.json() : null) as ApiResponse<T> | null
}

function assertSuccess<T>(payload: ApiResponse<T> | null, status: number): asserts payload is ApiResponse<T> {
  if (!payload) {
    throw new ApiError('Пустой ответ сервера', { status })
  }
  if (!payload.success) {
    throw new ApiError(payload.error?.message ?? 'Ошибка запроса', {
      code: payload.error?.code,
      field: payload.error?.field,
      status,
    })
  }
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

  const payload = await readJsonPayload<T>(res)

  if (!res.ok) {
    const msg = payload?.error?.message ?? `HTTP ${res.status}`
    throw new ApiError(msg, {
      code: payload?.error?.code,
      field: payload?.error?.field,
      status: res.status,
    })
  }

  assertSuccess(payload, res.status)
  return payload.data as T
}

export async function apiFetchWithMeta<T>(path: string, options: ApiFetchOptions = {}): Promise<{ data: T; meta?: ApiMeta }> {
  const res = await fetch(path, {
    method: options.method ?? 'GET',
    headers: {
      'Content-Type': 'application/json',
      ...(options.headers ?? {}),
    },
    credentials: 'include',
    body: options.body === undefined ? undefined : JSON.stringify(options.body),
  })

  const payload = await readJsonPayload<T>(res)

  if (!res.ok) {
    const msg = payload?.error?.message ?? `HTTP ${res.status}`
    throw new ApiError(msg, {
      code: payload?.error?.code,
      field: payload?.error?.field,
      status: res.status,
    })
  }

  assertSuccess(payload, res.status)
  const meta = payload.meta
  const xCache = res.headers.get('X-Cache')?.toLowerCase()
  if (xCache === 'hit' || xCache === 'miss') {
    return { data: payload.data as T, meta: { ...meta, cache: xCache } }
  }
  return { data: payload.data as T, meta }
}

