import type { MeResponse } from '../../../shared/api/auth'
import type { Ticket } from '../../../shared/api/tickets'

export function TicketLaborantActions({
  ticket,
  me,
  itemErr,
  pending,
  canAcceptLaborant,
  canCompleteOrReject,
  onAccept,
  onComplete,
  onReject,
}: {
  ticket: Ticket
  me: MeResponse | null
  itemErr: string | null
  pending: boolean
  canAcceptLaborant: boolean
  canCompleteOrReject: boolean
  onAccept: () => void
  onComplete: () => void
  onReject: () => void
}) {
  if (!canAcceptLaborant && !canCompleteOrReject) return null

  return (
    <div className="actions-row ticket-detail__laborant-actions">
      {itemErr && <div className="alert alert--error">{itemErr}</div>}
      {canAcceptLaborant && (
        <button type="button" className="btn" disabled={pending} onClick={onAccept}>
          Принять в работу
        </button>
      )}
      {canCompleteOrReject && (me?.role === 'admin' || ticket.laborant_id != null) && (
        <>
          <button type="button" className="btn btn--secondary" disabled={pending} onClick={onComplete}>
            Завершить
          </button>
          <button type="button" className="btn btn--ghost" disabled={pending} onClick={onReject}>
            Отклонить
          </button>
        </>
      )}
    </div>
  )
}
