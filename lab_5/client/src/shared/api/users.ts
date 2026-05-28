import { apiFetch } from './http'
import type { UserRole } from './auth'

export type UserListItem = {
  id: number
  username: string
  email: string
  role: UserRole
  is_active: boolean
  created_at: string
  updated_at: string
}

export const usersApi = {
  list() {
    return apiFetch<UserListItem[]>('/api/users')
  },
}

