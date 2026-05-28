import { apiFetch, apiFetchWithMeta } from './http'
import type { UserRole } from './auth'

export type UserListItem = {
  id: number
  username: string
  email: string
  role: UserRole
  is_active: boolean
  comment?: string
  created_at: string
  updated_at: string
}

export type UserDetail = UserListItem & {
  img?: string
  img_url?: string
  comment?: string
}

export type UserCreateBody = {
  username: string
  email: string
  password: string
  role: UserRole
}

export type UserAdminPatchBody = {
  username?: string
  email?: string
  role?: UserRole
  password?: string
  img?: string
  is_active?: boolean
  comment?: string
}

export const usersApi = {
  list() {
    return apiFetch<UserListItem[]>('/api/users')
  },
  listWithMeta() {
    return apiFetchWithMeta<UserListItem[]>('/api/users')
  },
  get(id: number) {
    return apiFetch<UserDetail>(`/api/users/${id}`)
  },
  create(body: UserCreateBody) {
    return apiFetch<UserDetail>('/api/users', { method: 'POST', body })
  },
  patch(id: number, body: UserAdminPatchBody) {
    return apiFetch<UserDetail>(`/api/users/${id}`, { method: 'PATCH', body })
  },
}

