import { Button, Result } from 'antd'
import { type ReactNode } from 'react'
import { Navigate, Route, Routes, useLocation, useNavigate } from 'react-router-dom'
import { ResourcePage } from '../components/ResourcePage'
import { AppShell } from '../shell/AppShell'
import { permForPath } from '../shell/nav'
import { useAuthStore, usePerm } from '../stores/auth'
import { RESOURCES } from '../pages/resources'
import { lazyPage } from './lazyPage'

const LoginPage = lazyPage(() => import('../pages/LoginPage'))
const DashboardPage = lazyPage(() => import('../pages/DashboardPage'))
const UsersPage = lazyPage(() => import('../pages/users/UsersPage'))
const FinanceDashboardPage = lazyPage(() => import('../pages/finance/FinanceDashboardPage'))
const WelfarePoolPage = lazyPage(() => import('../pages/finance/WelfarePoolPage'))
// 财务订单页已从声明式注册表升级为独立页面（#72）：ResourcePage 无法把
// 「待退款」当成服务端参数 refundState=REFUND_REQUIRED 随筛选重新请求，
// 也放不下带二次校验的行操作弹窗。
const FinanceOrdersPage = lazyPage(() => import('../pages/finance/FinanceOrdersPage'))
const VipPlansPage = lazyPage(() => import('../pages/vip/VipPlansPage'))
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

/**
 * 页面级权限守卫：所需权限点取自 `shell/nav.ts`（与菜单同源）。
 * 仅为展示层收敛，越权请求仍由后端 requirePerm 返回 403。
 */
function RequirePerm({ path, children }: { path: string; children: ReactNode }) {
  const allowed = usePerm(permForPath(path))
  const navigate = useNavigate()
  if (allowed) return <>{children}</>
  return (
    <Result
      status="403"
      title="无权访问"
      subTitle="当前账号的角色没有该页面的权限，如需开通请联系超级管理员。"
      extra={
        <Button type="primary" onClick={() => navigate('/dashboard', { replace: true })}>
          返回工作台
        </Button>
      }
    />
  )
}

/** 包一层权限守卫；path 为绝对路径（如 `/users`） */
function guarded(path: string, element: ReactNode) {
  return <RequirePerm path={path}>{element}</RequirePerm>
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
        <Route path="dashboard" element={guarded('/dashboard', <DashboardPage />)} />
        <Route path="users" element={guarded('/users', <UsersPage />)} />
        <Route path="finance/dashboard" element={guarded('/finance/dashboard', <FinanceDashboardPage />)} />
        <Route path="finance/welfare-pool" element={guarded('/finance/welfare-pool', <WelfarePoolPage />)} />
        <Route path="finance/orders" element={guarded('/finance/orders', <FinanceOrdersPage />)} />
        <Route path="vip/plans" element={guarded('/vip/plans', <VipPlansPage />)} />
        <Route path="cs/inbox" element={guarded('/cs/inbox', <CsInboxPage />)} />
        <Route path="cs/config" element={guarded('/cs/config', <CsConfigPage />)} />
        <Route path="system/health" element={guarded('/system/health', <SystemHealthPage />)} />
        <Route path="system/roles" element={guarded('/system/roles', <SystemRolesPage />)} />

        {/* 注册表里保留 finance/orders 的旧定义（其它入口仍引用其说明），
            但路由由上面的独立页面接管，这里过滤掉避免同 path 注册两次 */}
        {RESOURCES.filter((def) => def.path !== 'finance/orders').map((def) => (
          <Route
            key={def.path}
            path={def.path}
            element={guarded(`/${def.path}`, <ResourcePage def={def} />)}
          />
        ))}

        <Route path="*" element={<Navigate to="/dashboard" replace />} />
      </Route>
    </Routes>
  )
}
