import { useEffect, useState } from 'react'
import { useParams } from 'react-router-dom'
import { EntityLink } from '../../shared/ui/EntityLink'
import { ApiError } from '../../shared/api/http'
import { instancesApi, type EquipmentInstance } from '../../shared/api/equipment'
import { equipmentStatusRu, ynRu } from '../../shared/lib/ruLabels'
import { EquipmentDetailShell } from './EquipmentDetailShell'

function fmt(iso: string) {
  try {
    return new Date(iso).toLocaleString('ru-RU')
  } catch {
    return iso
  }
}

export function InstanceDetailPage() {
  const { id } = useParams()
  const numId = Number(id)
  const [item, setItem] = useState<EquipmentInstance | null>(null)
  const [err, setErr] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    let cancelled = false
    async function run() {
      if (!Number.isFinite(numId)) {
        setErr('Некорректный ID')
        setLoading(false)
        return
      }
      setLoading(true)
      setErr(null)
      try {
        const inst = await instancesApi.get(numId)
        if (!cancelled) setItem(inst)
      } catch (e) {
        if (!cancelled) setErr(e instanceof ApiError ? e.message : 'Ошибка загрузки')
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    void run()
    return () => {
      cancelled = true
    }
  }, [numId])

  if (loading) return <p className="muted">Загрузка…</p>
  if (err || !item) return <div className="alert alert--error">{err ?? 'Не найдено'}</div>

  const model = item.model
  const modelId = model?.id ?? item.model_id
  const catId = model?.type?.id ?? model?.type_id

  return (
    <EquipmentDetailShell
      title={item.name || model?.name || `Экземпляр #${item.id}`}
      imageUrl={item.img_url}
      rows={[
        { label: 'ID', value: item.id },
        { label: 'Название', value: item.name || '—' },
        {
          label: 'Модель',
          value: (
            <EntityLink className="attr-table__link" to={`/equipment/model/${modelId}`}>
              {model?.name ?? `Модель #${modelId}`}
            </EntityLink>
          ),
        },
        {
          label: 'Категория',
          value: catId ? (
            <EntityLink className="attr-table__link" to={`/equipment/category/${catId}`}>
              {model?.type?.name ?? `Категория #${catId}`}
            </EntityLink>
          ) : (
            '—'
          ),
        },
        { label: 'Инв. номер', value: item.invent_number },
        { label: 'Статус', value: equipmentStatusRu(item.status) },
        { label: 'Описание', value: item.description || '—' },
        {
          label: 'Локация',
          value: item.location ? `${item.location.name} (#${item.location.id})` : '—',
        },
        { label: 'Комментарий', value: item.comment || '—' },
        { label: 'Активен', value: ynRu(item.is_active) },
        { label: 'QR token', value: String(item.qr_token) },
        { label: 'Создан', value: fmt(item.created_at) },
        { label: 'Обновлён', value: fmt(item.updated_at) },
      ]}
    >
      <div className="equipment-qr-block" style={{ marginTop: 20 }}>
        <h3 style={{ fontSize: '1.05rem', marginBottom: 8 }}>QR-код экземпляра</h3>
        <p className="muted" style={{ marginBottom: 8, fontSize: 14 }}>
          После создания экземпляра генерируется изображение со ссылкой на эту страницу. Установите{' '}
          <code>FRONTEND_PUBLIC_URL</code> на сервере для верного URL при сканировании.
        </p>
        {item.qr_img_url ? (
          <>
            <img src={item.qr_img_url} alt="QR" style={{ maxWidth: 280, border: '1px solid #ddd', padding: 8, background: '#fff' }} />
            <p style={{ marginTop: 8 }}>
              <a className="btn btn--secondary btn--sm" href={item.qr_img_url} target="_blank" rel="noopener noreferrer">
                Открыть PNG
              </a>
            </p>
          </>
        ) : (
          <p className="muted">QR ещё не сгенерирован (старые записи до миграции или MinIO недоступен при создании).</p>
        )}
      </div>
    </EquipmentDetailShell>
  )
}
