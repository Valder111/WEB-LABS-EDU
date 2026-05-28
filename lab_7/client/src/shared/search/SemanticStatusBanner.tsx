import type { EmbeddingStatus } from './embeddingClient'
import type { IndexState } from './useSemanticSearch'

export function SemanticStatusBanner({
  modelStatus,
  indexState,
  alwaysOn,
}: {
  modelStatus: EmbeddingStatus
  indexState: IndexState
  alwaysOn?: boolean
}) {
  if (modelStatus.kind === 'idle' && !alwaysOn) return null

  let body: React.ReactNode = null
  let tone: 'info' | 'ok' | 'err' = 'info'

  if (modelStatus.kind === 'error') {
    tone = 'err'
    body = <>Ошибка загрузки модели: {modelStatus.message}</>
  } else if (modelStatus.kind === 'loading') {
    const pct = Math.round((modelStatus.progress ?? 0) * 100)
    body = (
      <>
        Загружается AI-модель ({pct}%)… Первый запуск — около 120 МБ, дальше будет из кэша браузера.
      </>
    )
  } else if (modelStatus.kind === 'ready' && indexState.kind === 'building') {
    body = (
      <>
        Индексация записей… {indexState.encoded}/{indexState.total}{' '}
        <span className="muted">(из кэша: {indexState.fromCache})</span>
      </>
    )
  } else if (modelStatus.kind === 'ready' && indexState.kind === 'error') {
    tone = 'err'
    body = <>Ошибка индексации: {indexState.message}</>
  } else if (modelStatus.kind === 'ready' && indexState.kind === 'ready') {
    tone = 'ok'
    body = (
      <>
        Умный поиск активен · в индексе {indexState.size} записей{' '}
        <span className="muted">
          (новых: {indexState.newlyEncoded}, из кэша: {indexState.fromCache})
        </span>
      </>
    )
  } else if (alwaysOn) {
    body = <>Готовится семантический поиск…</>
  }

  if (!body) return null

  return (
    <div className={`ai-banner ai-banner--${tone}`} role="status">
      <span className="ai-banner__chip">AI</span>
      <span className="ai-banner__text">{body}</span>
    </div>
  )
}
