import { Navigate, Route, Routes } from 'react-router-dom'
import { AppLayout } from './app/layout/AppLayout'
import { CategoryDetailPage } from './pages/equipment/CategoryDetailPage'
import { EquipmentListPage } from './pages/equipment/list/EquipmentListPage'
import { GlobalSearchPage } from './pages/equipment/globalSearch/GlobalSearchPage'
import { InstanceDetailPage } from './pages/equipment/InstanceDetailPage'
import { ModelDetailPage } from './pages/equipment/ModelDetailPage'
import { MainPage } from './pages/main/home/MainPage'
import { AuthPage } from './pages/auth/AuthPage'
import { TicketCreatePage } from './pages/tickets/TicketCreatePage'
import { TicketDetailPage } from './pages/tickets/detail/TicketDetailPage'
import { TicketsListPage } from './pages/tickets/TicketsListPage'
import { RequireAuth } from './shared/auth/RequireAuth'
import { RequirePanel } from './shared/auth/RequirePanel'
import { RequireRole } from './shared/auth/RequireRole'
import { useAuthState } from './shared/auth/useAuthState'
import { PanelLayout } from './pages/panel/PanelLayout'
import { PanelEquipmentSection } from './pages/panel/equipment/PanelEquipmentSection'
import { PanelTicketsSection } from './pages/panel/tickets/PanelTicketsSection'
import { PanelUsersPage } from './pages/panel/PanelUsersPage'
import { PanelUserDetailPage } from './pages/panel/userDetail/PanelUserDetailPage'
import { PanelLaborantQueueSection } from './pages/panel/PanelLaborantQueueSection'
import { PanelStorageSection } from './pages/panel/PanelStorageSection'
import { ProfilePage } from './pages/profile/ProfilePage'
import { DocumentsPage } from './pages/documents/DocumentsPage'
import { LogsFullPage } from './pages/logs_page/LogsFullPage'
import { WriteOffsPage } from './pages/writeoffs/page/WriteOffsPage'
// ВРЕМЕННО СКРЫТО ИЗ ОТОБРАЖЕНИЯ — страница «Отчёты»
// import { ReportsPage } from './pages/reports/ReportsPage'

function App() {
  const { me, loading, refreshMe, logout } = useAuthState()

  return (
    <Routes>
      <Route element={<AppLayout me={me} onLogout={logout} />}>
        <Route path="/auth" element={<AuthPage refreshMe={refreshMe} />} />

        <Route
          path="/"
          element={
            <RequireAuth me={me} loading={loading}>
              <MainPage me={me} />
            </RequireAuth>
          }
        />
        <Route
          path="/equipment"
          element={
            <RequireAuth me={me} loading={loading}>
              <EquipmentListPage />
            </RequireAuth>
          }
        />
        <Route
          path="/equipment/search"
          element={
            <RequireAuth me={me} loading={loading}>
              <GlobalSearchPage />
            </RequireAuth>
          }
        />
        <Route
          path="/equipment/category/:id"
          element={
            <RequireAuth me={me} loading={loading}>
              <CategoryDetailPage />
            </RequireAuth>
          }
        />
        <Route
          path="/equipment/model/:id"
          element={
            <RequireAuth me={me} loading={loading}>
              <ModelDetailPage />
            </RequireAuth>
          }
        />
        <Route
          path="/equipment/instance/:id"
          element={
            <RequireAuth me={me} loading={loading}>
              <InstanceDetailPage />
            </RequireAuth>
          }
        />
        <Route
          path="/tickets"
          element={
            <RequireAuth me={me} loading={loading}>
              <TicketsListPage me={me} />
            </RequireAuth>
          }
        />
        <Route
          path="/tickets/new"
          element={
            <RequireAuth me={me} loading={loading}>
              <TicketCreatePage />
            </RequireAuth>
          }
        />
        <Route
          path="/tickets/:id"
          element={
            <RequireAuth me={me} loading={loading}>
              <TicketDetailPage me={me} />
            </RequireAuth>
          }
        />

        <Route
          path="/profile"
          element={
            <RequireAuth me={me} loading={loading}>
              <ProfilePage me={me} refreshMe={refreshMe} />
            </RequireAuth>
          }
        />
        <Route
          path="/documents"
          element={
            <RequireAuth me={me} loading={loading}>
              <DocumentsPage me={me} />
            </RequireAuth>
          }
        />
        <Route
          path="/logs"
          element={
            <RequireAuth me={me} loading={loading}>
              <RequireRole me={me} loading={loading} allowed={['laborant', 'inventory_manager', 'admin']}>
                <LogsFullPage />
              </RequireRole>
            </RequireAuth>
          }
        />

        <Route
          path="/writeoffs"
          element={
            <RequireAuth me={me} loading={loading}>
              <RequireRole me={me} loading={loading} allowed={['admin', 'inventory_manager']}>
                <WriteOffsPage />
              </RequireRole>
            </RequireAuth>
          }
        />
        {/* ВРЕМЕННО СКРЫТО ИЗ ОТОБРАЖЕНИЯ — маршрут «Отчёты» (/reports)
        <Route
          path="/reports"
          element={
            <RequireAuth me={me} loading={loading}>
              <RequireRole me={me} loading={loading} allowed={['admin', 'inventory_manager', 'laborant']}>
                <ReportsPage />
              </RequireRole>
            </RequireAuth>
          }
        />
        */}

        <Route
          path="/panel/admin"
          element={
            <RequireAuth me={me} loading={loading}>
              <RequirePanel panel="admin" me={me} loading={loading}>
                <PanelLayout basePath="/panel/admin" panel="admin" />
              </RequirePanel>
            </RequireAuth>
          }
        >
          <Route index element={<Navigate to="equipment" replace />} />
          <Route path="equipment" element={<PanelEquipmentSection panel="admin" />} />
          <Route path="tickets" element={<PanelTicketsSection panel="admin" me={me} />} />
          <Route path="storage" element={<PanelStorageSection />} />
          <Route path="users" element={<PanelUsersPage />} />
          <Route path="users/:id" element={<PanelUserDetailPage />} />
        </Route>

        <Route
          path="/panel/inventory"
          element={
            <RequireAuth me={me} loading={loading}>
              <RequirePanel panel="inventory" me={me} loading={loading}>
                <PanelLayout basePath="/panel/inventory" panel="inventory" />
              </RequirePanel>
            </RequireAuth>
          }
        >
          <Route index element={<Navigate to="equipment" replace />} />
          <Route path="equipment" element={<PanelEquipmentSection panel="inventory" />} />
          <Route path="tickets" element={<PanelTicketsSection panel="inventory" me={me} />} />
        </Route>

        <Route
          path="/panel/laborant"
          element={
            <RequireAuth me={me} loading={loading}>
              <RequirePanel panel="laborant" me={me} loading={loading}>
                <PanelLayout basePath="/panel/laborant" panel="laborant" />
              </RequirePanel>
            </RequireAuth>
          }
        >
          <Route index element={<Navigate to="equipment" replace />} />
          <Route path="queue" element={<PanelLaborantQueueSection me={me} />} />
          <Route path="equipment" element={<PanelEquipmentSection panel="laborant" />} />
          <Route path="tickets" element={<PanelTicketsSection panel="laborant" me={me} />} />
          <Route path="storage" element={<PanelStorageSection />} />
        </Route>

        <Route path="*" element={<Navigate to="/" replace />} />
      </Route>
    </Routes>
  )
}

export default App
