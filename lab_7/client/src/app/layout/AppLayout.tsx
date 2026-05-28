import { Outlet, useLocation } from 'react-router-dom'
import { Footer } from './Footer'
import { Header } from './Header'
import type { MeResponse } from '../../shared/api/auth'

export function AppLayout({ me, onLogout }: { me: MeResponse | null; onLogout: () => Promise<void> }) {
  const location = useLocation()
  const isAuth = location.pathname === '/auth' || location.pathname.startsWith('/auth/')

  return (
    <div className={isAuth ? 'app-shell app-shell--auth' : 'app-shell'}>
      <Header me={me} onLogout={onLogout} />
      <main className="app-main">
        <Outlet />
      </main>
      <Footer />
    </div>
  )
}
