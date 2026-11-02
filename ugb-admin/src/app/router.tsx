import { type ReactNode } from 'react'
import { Navigate, Route, Routes, useLocation } from 'react-router-dom'
import { ResourcePage } from '../components/ResourcePage'
import { AppShell } from '../shell/AppShell'
import { useAuthStore } from '../stores/auth'
import { RESOURCES } from '../pages/resources'
import { lazyPage } from './lazyPage'

const LoginPage = lazyPage(() => import('../pages/LoginPage'))
const DashboardPage = lazyPage(() => import('../pages/DashboardPage'))
const UsersPage = lazyPage(() => import('../pages/users/UsersPage'))
const FinanceDashboardPage = lazyPage(() => import('../pages/finance/FinanceDashboardPage'))
const WelfarePoolPage = lazyPage(() => import('../pages/finance/WelfarePoolPage'))
const CsInboxPage = lazyPage(() => import('../pages/cs/CsInboxPage'))
const CsConfigPage = lazyPage(() => import('../pages/cs/CsConfigPage'))
const SystemHealthPage = lazyPage(() => import('../pages/system/SystemHealthPage'))
const SystemRolesPage = lazyPage(() => import('../pages/system/SystemRolesPage'))

function RequireAuth({ children }: { children: ReactNode }) {
  const hydrated = useAuthStore((s) => s.hydrated)
  const isAuthenticated = useAuthStore((s) => s.isAuthenticated)
  const location = useLocation()

  // 等 localStorage 回灌完成再判定，否则刷新页面会被误判为未登录
  if (!hydrated) return null
  if (!isAuthenticated()) {
    const from = encodeURIComponent(location.pathname + location.search)
    return <Navigate to={`/login?from=${from}`} replace />
  }
  return <>{children}</>
}

export function AppRoutes() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route
        path="/"
        element={
          <RequireAuth>
            <AppShell />
          </RequireAuth>
        }
      >
        <Route index element={<Navigate to="/dashboard" replace />} />
        <Route path="dashboard" element={<DashboardPage />} />
        <Route path="users" element={<UsersPage />} />
        <Route path="finance/dashboard" element={<FinanceDashboardPage />} />
        <Route path="finance/welfare-pool" element={<WelfarePoolPage />} />
        <Route path="cs/inbox" element={<CsInboxPage />} />
        <Route path="cs/config" element={<CsConfigPage />} />
        <Route path="system/health" element={<SystemHealthPage />} />
        <Route path="system/roles" element={<SystemRolesPage />} />

        {RESOURCES.map((def) => (
          <Route key={def.path} path={def.path} element={<ResourcePage def={def} />} />
        ))}

        <Route path="*" element={<Navigate to="/dashboard" replace />} />
      </Route>
    </Routes>
  )
}
