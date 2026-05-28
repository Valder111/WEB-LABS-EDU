import { Navigate, useLocation } from 'react-router-dom'
import type { MeResponse } from '../api/auth'

export function RequireAuth({
  me,
  loading,
  children,
}: {
  me: MeResponse | null
  loading: boolean
  children: React.ReactNode
}) {
  const location = useLocation()

  if (loading) return null
  if (!me) return <Navigate to="/auth" replace state={{ from: location.pathname }} />
  return <>{children}</>
}

