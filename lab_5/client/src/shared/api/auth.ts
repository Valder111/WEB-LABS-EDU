import { apiFetch } from './http'

export type UserRole = 'user' | 'laborant' | 'inventory_manager' | 'admin'

export type RegisterRequest = {
  username: string
  email: string
  password: string
  role: UserRole
}

export type LoginRequest = {
  login: string
  password: string
}

export type MeResponse = {
  id: number
  username: string
  email: string
  role: UserRole
}

export const authApi = {
  register(body: RegisterRequest) {
    return apiFetch<unknown>('/api/users/register', { method: 'POST', body })
  },
  login(body: LoginRequest) {
    return apiFetch<unknown>('/api/users/auth', { method: 'POST', body })
  },
  logout() {
    return apiFetch<unknown>('/api/users/logout', { method: 'POST' })
  },
  me() {
    return apiFetch<MeResponse>('/api/users/me')
  },
}

