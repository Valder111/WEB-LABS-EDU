import { useSyncExternalStore } from 'react'
import { formatCacheStatus, getLastCacheStatus, subscribeCacheStatus } from './status'
import '../../../css/cache-banner.css'

function subscribe(cb: () => void) {
  return subscribeCacheStatus(cb)
}

function getSnapshot() {
  return getLastCacheStatus()
}

/** Показывает источник последней загрузки каталога (клиент + сервер). */
export function CacheSourceBanner() {
  const status = useSyncExternalStore(subscribe, getSnapshot, getSnapshot)
  const text = formatCacheStatus(status)
  if (!text) return null

  const isClientHit = status?.clientSource === 'memory'
  return (
    <div
      className={`cache-source-banner ${isClientHit ? 'cache-source-banner--hit' : 'cache-source-banner--miss'}`}
      role="status"
      title="Источник данных последнего запроса к каталогу"
    >
      {text}
    </div>
  )
}
