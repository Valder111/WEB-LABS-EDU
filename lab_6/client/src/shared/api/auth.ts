import { apiFetch } from './http'

export type UserRole = 'user' | 'laborant' | 'inventory_manager' | 'admin'

export type LoginRequest = {
  login: string
  password: string
}

export type MeResponse = {
  id: number
  username: string
  email: string
  role: UserRole
  img?: string
  img_url?: string
  is_active?: boolean
  comment?: string
  created_at?: string
  updated_at?: string
}

export const authApi = {
  login(body: LoginRequest) {
    return apiFetch<unknown>('/api/users/auth', { method: 'POST', body })
  },
  logout() {
    return apiFetch<unknown>('/api/users/logout', { method: 'POST' })
  },
  me() {
    return apiFetch<MeResponse>('/api/users/me')
  },
  patchMe(body: {
    username?: string
    email?: string
    img?: string
    current_password?: string
    new_password?: string
  }) {
    return apiFetch<MeResponse>('/api/users/me', { method: 'PATCH', body })
  },
}

