import { Navigate, useLocation } from 'react-router-dom'
import type { MeResponse, UserRole } from '../api/auth'

export type PanelKind = 'admin' | 'inventory' | 'laborant'

const panelRoles: Record<PanelKind, UserRole[]> = {
  admin: ['admin'],
  inventory: ['admin', 'inventory_manager'],
  laborant: ['admin', 'laborant'],
}

export function panelAllowsRole(panel: PanelKind, role: UserRole): boolean {
  return panelRoles[panel].includes(role)
}

export function RequirePanel({
  panel,
  me,
  loading,
  children,
}: {
  panel: PanelKind
  me: MeResponse | null
  loading: boolean
  children: React.ReactNode
}) {
  const location = useLocation()

  if (loading) return null
  if (!me) return <Navigate to="/auth" replace state={{ from: location.pathname }} />
  if (!panelAllowsRole(panel, me.role)) return <Navigate to="/" replace />

  return <>{children}</>
}
