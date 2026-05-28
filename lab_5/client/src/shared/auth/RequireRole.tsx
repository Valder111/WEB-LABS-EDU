import { Navigate, useLocation } from 'react-router-dom'
import { useAuth } from './AuthProvider'
import type { UserRole } from '../api/auth'

function hasRole(userRole: UserRole, allowed: UserRole[]) {
  if (userRole === 'admin') return true
  return allowed.includes(userRole)
}

export function RequireRole({ allowed, children }: { allowed: UserRole[]; children: React.ReactNode }) {
  const { me, loading } = useAuth()
  const location = useLocation()

  if (loading) return null
  if (!me) return <Navigate to="/auth" replace state={{ from: location.pathname }} />
  if (!hasRole(me.role, allowed)) return <Navigate to="/tmp-mainpage" replace state={{ from: location.pathname }} />

  return <>{children}</>
}

