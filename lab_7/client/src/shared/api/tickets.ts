import { apiFetch } from './http'
import type { EquipmentInstance, EquipmentModel } from './equipment'

export type TicketType = 'repair' | 'network' | 'hardware' | 'software'
export type TicketStatus = 'draft' | 'in_progress' | 'done' | 'cancelled'

export type TicketAuthor = {
  id: number
  username: string
  email: string
}

export type TicketLaborant = {
  id: number
  username: string
}

export type TicketItem = {
  id: number
  ticket_id: number
  model_id: number
  instance_id?: number | null
  quantity: number
  comment: string
  created_at: string
  updated_at: string
  model?: EquipmentModel
  instance?: EquipmentInstance | null
}

export type Ticket = {
  id: number
  author_id: number
  laborant_id?: number | null
  type: TicketType | string
  status: TicketStatus | string
  name: string
  description: string
  comment: string
  is_active: boolean
  created_at: string
  updated_at: string
  author?: TicketAuthor
  laborant?: TicketLaborant | null
  items?: TicketItem[]
}

export type TicketCreateBody = {
  type: TicketType
  name: string
  description: string
  comment: string
}

export type TicketUpdateBody = {
  type?: TicketType | string
  name?: string
  description?: string
  comment?: string
}

export type TicketItemAddBody = {
  instance_id?: number
  model_id?: number
  quantity?: number
  comment?: string
}

export type TicketItemUpdateBody = {
  quantity?: number
  comment?: string
}

function qs(params: Record<string, string | number | boolean | undefined>) {
  const u = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v === undefined || v === '' || v === false) continue
    if (v === true) {
      u.set(k, '1')
      continue
    }
    u.set(k, String(v))
  }
  const s = u.toString()
  return s ? `?${s}` : ''
}

export const ticketsApi = {
  list(opts?: { status?: string; author_id?: number; laborant_id?: number; type?: string; panel?: boolean }) {
    return apiFetch<Ticket[]>(`/api/tickets${qs(opts ?? {})}`)
  },
  get(id: number) {
    return apiFetch<Ticket>(`/api/tickets/${id}`)
  },
  createDraft(body: TicketCreateBody) {
    return apiFetch<Ticket>('/api/tickets', { method: 'POST', body })
  },
  update(id: number, body: TicketUpdateBody) {
    return apiFetch<Ticket>(`/api/tickets/${id}`, { method: 'PUT', body })
  },
  delete(id: number) {
    return apiFetch<{ message?: string; ticket_id?: number }>(`/api/tickets/${id}`, { method: 'DELETE' })
  },
  adminHardDelete(id: number) {
    return apiFetch<{ message?: string; id?: number }>(`/api/tickets/${id}/hard`, { method: 'DELETE' })
  },
  form(id: number) {
    return apiFetch<Ticket>(`/api/tickets/${id}/form`, { method: 'PUT' })
  },
  accept(id: number) {
    return apiFetch<Ticket>(`/api/tickets/${id}/accept`, { method: 'PUT' })
  },
  complete(id: number) {
    return apiFetch<{ message?: string; ticket_id?: number }>(`/api/tickets/${id}/complete`, { method: 'PUT' })
  },
  reject(id: number) {
    return apiFetch<{ message?: string }>(`/api/tickets/${id}/reject`, { method: 'PUT' })
  },
  cancel(id: number) {
    return apiFetch<{ message?: string; ticket_id?: number }>(`/api/tickets/${id}/cancel`, { method: 'PUT' })
  },
  addItem(ticketId: number, body: TicketItemAddBody) {
    return apiFetch<TicketItem>(`/api/tickets/${ticketId}/items`, { method: 'POST', body })
  },
  updateItem(ticketId: number, equipmentId: number, body: TicketItemUpdateBody) {
    return apiFetch<TicketItem>(`/api/tickets/${ticketId}/items/${equipmentId}`, { method: 'PUT', body })
  },
  deleteItem(ticketId: number, equipmentId: number) {
    return apiFetch<unknown>(`/api/tickets/${ticketId}/items/${equipmentId}`, { method: 'DELETE' })
  },
  updateItemById(ticketId: number, itemId: number, body: TicketItemUpdateBody) {
    return apiFetch<TicketItem>(`/api/tickets/${ticketId}/items/by-id/${itemId}`, { method: 'PUT', body })
  },
  deleteItemById(ticketId: number, itemId: number) {
    return apiFetch<unknown>(`/api/tickets/${ticketId}/items/by-id/${itemId}`, { method: 'DELETE' })
  },
}
