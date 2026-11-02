import { Spin } from 'antd'
import { Suspense, useCallback, useEffect, useState } from 'react'
import { Outlet, useLocation } from 'react-router-dom'
import { RouteErrorBoundary } from '../components/RouteErrorBoundary'
import { useThemeStore } from '../theme/themeStore'
import { CommandPalette } from './CommandPalette'
import { NavDrawer } from './NavDrawer'
import { TopAppBar } from './TopAppBar'

/** 列表页由表格自己吃满高度，普通页走内容区滚动 */
const FIXED_HEIGHT_EXCEPTIONS = ['/dashboard', '/finance/dashboard', '/system/health', '/cs/inbox']

export function AppShell() {
  const location = useLocation()
  const toggleNav = useThemeStore((s) => s.toggleNav)
  const [mobileOpen, setMobileOpen] = useState(false)
  const [paletteOpen, setPaletteOpen] = useState(false)

  const handleToggleNav = useCallback(() => {
    if (window.innerWidth <= 820) setMobileOpen((v) => !v)
    else toggleNav()
  }, [toggleNav])

  // 路由切换自动收起移动侧栏，避免「盖着新页」
  useEffect(() => {
    setMobileOpen(false)
  }, [location.pathname])

  // 侧栏打开时锁住背景滚动（原生抽屉手感）
  useEffect(() => {
    if (!mobileOpen) return
    const prev = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      document.body.style.overflow = prev
    }
  }, [mobileOpen])

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault()
        setPaletteOpen((v) => !v)
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [])

  const scrolls = FIXED_HEIGHT_EXCEPTIONS.includes(location.pathname)

  return (
    <div className="shell">
      <NavDrawer mobileOpen={mobileOpen} onClose={() => setMobileOpen(false)} />
      <div className="shell__main">
        <TopAppBar onToggleNav={handleToggleNav} onOpenPalette={() => setPaletteOpen(true)} />
        <main className={`content${scrolls ? '' : ' content--fixed'}`}>
          <div className="route-view" key={location.pathname}>
            <RouteErrorBoundary resetKey={location.pathname}>
              <Suspense
                fallback={
                  <div className="route-fallback">
                    <Spin size="large" />
                  </div>
                }
              >
                <Outlet />
              </Suspense>
            </RouteErrorBoundary>
          </div>
        </main>
      </div>
      <CommandPalette open={paletteOpen} onClose={() => setPaletteOpen(false)} />
    </div>
  )
}
