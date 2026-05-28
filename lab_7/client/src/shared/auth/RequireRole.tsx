import { Navigate, useLocation } from 'react-router-dom'
import type { MeResponse, UserRole } from '../api/auth'

function hasRole(userRole: UserRole, allowed: UserRole[]) {
  return allowed.includes(userRole)
}

export function RequireRole({
  me,
  loading,
  allowed,
  children,
}: {
  me: MeResponse | null
  loading: boolean
  allowed: UserRole[]
  children: React.ReactNode
}) {
  const location = useLocation()

  if (loading) return null
  if (!me) return <Navigate to="/auth" replace state={{ from: location.pathname }} />
  if (!hasRole(me.role, allowed)) return <Navigate to="/" replace state={{ from: location.pathname }} />

  return <>{children}</>
}

