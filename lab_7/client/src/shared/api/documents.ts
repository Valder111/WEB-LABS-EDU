import { apiFetch } from './http'

export type PlatformDocument = {
  id: number
  ticket_id?: number | null
  model_id?: number | null
  object_key: string
  filename: string
  content_type: string
  size: number
  is_public: boolean
  uploaded_by_id?: number | null
  comment: string
  created_at: string
  url?: string
  uploaded_by?: { id?: number; username?: string; email?: string } | null
}

export type DocumentAttachBody = {
  object_key: string
  filename: string
  content_type: string
  size?: number
  is_public?: boolean
  comment?: string
}

export type DocumentAccessBody = {
  is_public?: boolean
}

export const documentsApi = {
  list() {
    return apiFetch<PlatformDocument[]>('/api/docs')
  },
  attach(body: DocumentAttachBody) {
    return apiFetch<PlatformDocument>('/api/docs', { method: 'POST', body })
  },
  updateAccess(docId: number, body: DocumentAccessBody) {
    return apiFetch<PlatformDocument>(`/api/docs/${docId}`, { method: 'PATCH', body })
  },
  delete(docId: number) {
    return apiFetch<unknown>(`/api/docs/${docId}`, { method: 'DELETE' })
  },
}
