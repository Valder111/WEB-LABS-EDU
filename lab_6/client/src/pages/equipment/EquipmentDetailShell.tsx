import type { ReactNode } from 'react'
import { SafeImage } from '../../shared/ui/SafeImage'

export type DetailRow = { label: string; value: ReactNode }

type Props = {
  title: string
  rows: DetailRow[]
  imageUrl?: string | null
  children?: ReactNode
}

export function EquipmentDetailShell({ title, rows, imageUrl, children }: Props) {
  return (
    <div>
      <h1 className="page-title">{title}</h1>
      <div className="detail-grid detail-grid--spaced">
        <div>
          <table className="attr-table">
            <tbody>
              {rows.map((r, i) => (
                <tr key={i}>
                  <th>{r.label}</th>
                  <td>{r.value}</td>
                </tr>
              ))}
            </tbody>
          </table>
          {children}
        </div>
        <div className="detail-photo">
          <SafeImage src={imageUrl} alt="" />
        </div>
      </div>
    </div>
  )
}
