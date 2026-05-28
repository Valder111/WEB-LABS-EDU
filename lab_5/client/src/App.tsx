import { Navigate, Route, Routes } from 'react-router-dom'
import { AppLayout } from './app/layout/AppLayout'
import { AuthPage } from './pages/auth/AuthPage'
import { AdminPage } from './pages/tmp/AdminPage'
import { TmpSelectPage } from './pages/tmp/TmpSelectPage'
import { UserPage } from './pages/tmp/UserPage'
import { AuthProvider } from './shared/auth/AuthProvider'
import { RequireAuth } from './shared/auth/RequireAuth'
import { RequireRole } from './shared/auth/RequireRole'

function App() {
  return (
    <AuthProvider>
      <Routes>
        <Route element={<AppLayout />}>
          <Route path="/auth" element={<AuthPage />} />

          <Route path="/tmp" element={<Navigate to="/tmp-mainpage" replace />} />
          <Route
            path="/tmp-mainpage"
            element={
              <RequireAuth>
                <TmpSelectPage />
              </RequireAuth>
            }
          />
          <Route
            path="/userpage"
            element={
              <RequireAuth>
                <UserPage />
              </RequireAuth>
            }
          />
          <Route
            path="/adminpage"
            element={
              <RequireRole allowed={['admin', 'inventory_manager']}>
                <AdminPage />
              </RequireRole>
            }
          />

          <Route index element={<Navigate to="/tmp-mainpage" replace />} />
        </Route>
      </Routes>
    </AuthProvider>
  )
}

export default App
