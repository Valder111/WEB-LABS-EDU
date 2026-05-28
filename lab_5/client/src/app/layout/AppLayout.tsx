import { Outlet } from 'react-router-dom'
import { Breadcrumbs } from './Breadcrumbs'
import { Navbar } from './Navbar'

export function AppLayout() {
  return (
    <div className="app">
      <Navbar />
      <main className="main">
        <Breadcrumbs />
        <div className="content">
          <Outlet />
        </div>
      </main>
    </div>
  )
}

