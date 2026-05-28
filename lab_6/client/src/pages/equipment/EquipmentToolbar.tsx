import { Link } from 'react-router-dom'
import type { EquipmentCardSize } from './equipmentCardSize'

type SortKey = 'name_asc' | 'name_desc' | 'date_asc' | 'date_desc'

export function EquipmentToolbar({
  search,
  sort,
  canGoBack,
  smart,
  cardSize,
  onSearchChange,
  onSortChange,
  onSmartChange,
  onCardSizeChange,
  onBack,
}: {
  search: string
  sort: SortKey
  canGoBack: boolean
  smart: boolean
  cardSize: EquipmentCardSize
  onSearchChange: (value: string) => void
  onSortChange: (value: SortKey) => void
  onSmartChange: (value: boolean) => void
  onCardSizeChange: (value: EquipmentCardSize) => void
  onBack: () => void
}) {
  return (
    <div className="toolbar">
      <input
        className="toolbar__search"
        type="search"
        placeholder={smart ? 'Умный поиск: опишите своими словами…' : 'Поиск по названию…'}
        value={search}
        onChange={(e) => onSearchChange(e.target.value)}
        aria-label="Поиск"
      />
      <label className="smart-toggle" title="Семантический поиск (AI) — ищет по смыслу запроса">
        <input
          type="checkbox"
          checked={smart}
          onChange={(e) => onSmartChange(e.target.checked)}
          aria-label="Переключатель умного поиска"
        />
        <span className="smart-toggle__label">Умный поиск</span>
      </label>
      <Link to="/equipment/search" className="btn btn--ghost btn--sm" title="Глобальный поиск по всем категориям, моделям и экземплярам">
        Глобальный поиск
      </Link>
      <select
        className="toolbar__sort"
        value={sort}
        onChange={(e) => onSortChange(e.target.value as SortKey)}
        aria-label="Сортировка"
        disabled={smart && search.trim().length >= 2}
        title={smart && search.trim().length >= 2 ? 'При умном поиске сортировка — по релевантности' : undefined}
      >
        <option value="name_asc">По алфавиту (А→Я)</option>
        <option value="name_desc">По алфавиту (Я→А)</option>
        <option value="date_desc">По дате добавления (новые)</option>
        <option value="date_asc">По дате добавления (старые)</option>
      </select>
      <button
        type="button"
        className="btn btn--secondary btn--sm"
        onClick={() => onCardSizeChange(cardSize === 'large' ? 'compact' : 'large')}
        title={cardSize === 'large' ? 'Показать компактные карточки' : 'Показать крупные карточки'}
        aria-pressed={cardSize === 'compact'}
        aria-label="Размер карточек списка"
      >
        {cardSize === 'large' ? 'Компактные карточки' : 'Крупные карточки'}
      </button>
      {canGoBack && (
        <button type="button" className="btn btn--secondary btn--sm" onClick={onBack}>
          Назад
        </button>
      )}
    </div>
  )
}
