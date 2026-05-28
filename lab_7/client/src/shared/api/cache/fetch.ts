import type { ApiMeta } from '../types'
import { getCached, logCacheError, setCached } from './store'
import type { CachedFetchResult } from './types'

function mergeServerCache(meta: ApiMeta | undefined, res: Response): ApiMeta | undefined {
  const header = res.headers.get('X-Cache')?.toLowerCase()
  const fromHeader = header === 'hit' || header === 'miss' ? header : undefined
  const fromMeta = meta?.cache === 'hit' || meta?.cache === 'miss' ? meta.cache : undefined
  const cache = fromMeta ?? fromHeader
  if (!cache && !meta) return meta
  return { ...meta, ...(cache ? { cache } : {}) }
}

/** GET с клиентским кэшем (memory) и пробросом серверного X-Cache. */
export async function cachedListFetch<T>(
  cacheKey: string,
  path: string,
): Promise<CachedFetchResult<T>> {
  const hit = getCached<T>(cacheKey)
  if (hit !== null) {
    return { data: hit, source: 'memory' }
  }

  const res = await fetch(path, {
    method: 'GET',
    headers: { 'Content-Type': 'application/json' },
    credentials: 'include',
  })

  const contentType = res.headers.get('content-type') ?? ''
  const payload = contentType.includes('application/json')
    ? ((await res.json()) as { success: boolean; data?: T; error?: { message?: string }; meta?: ApiMeta })
    : null

  if (!res.ok || !payload?.success) {
    const msg = payload?.error?.message ?? `HTTP ${res.status}`
    throw new Error(msg)
  }

  const meta = mergeServerCache(payload.meta, res)
  const data = payload.data as T
  setCached(cacheKey, data)
  return {
    data,
    meta,
    source: 'network',
    serverCache: meta?.cache,
  }
}

/** Обёртка для эндпоинтов, уже использующих apiFetchWithMeta внутри. */
export async function cachedListFetchViaMeta<T>(
  cacheKey: string,
  fetcher: () => Promise<{ data: T; meta?: ApiMeta }>,
): Promise<CachedFetchResult<T>> {
  const hit = getCached<T>(cacheKey)
  if (hit !== null) {
    return { data: hit, source: 'memory' }
  }
  try {
    const { data, meta } = await fetcher()
    setCached(cacheKey, data)
    return {
      data,
      meta,
      source: 'network',
      serverCache: meta?.cache,
    }
  } catch (e) {
    logCacheError(cacheKey, e instanceof Error ? e.message : 'fetch failed')
    throw e
  }
}
