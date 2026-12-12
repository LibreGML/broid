import { SearchOutlined } from '@ant-design/icons'
import { Spin } from 'antd'
import { Suspense, useEffect, useMemo, useState } from 'react'
import { Outlet, useLocation } from 'react-router-dom'
import { RouteErrorBoundary } from '../components/RouteErrorBoundary'
import { useIsMobile } from '../hooks/useIsMobile'
import { CommandPalette } from './CommandPalette'
import { NavPod } from './NavPod'
import { domainOfPath, visibleNav, type NavDomain } from './nav'
import { usePermissions } from '../stores/auth'

/**
 * 只有「表格吃满高度」的列表页才禁止内容区自身滚动。
 * 其余页面（会员定价、福利池、角色、健康…）必须是可滚动的普通页。
 */
const FULL_HEIGHT_ROUTES = ['/users', '/cs/inbox']

/**
 * 管理端外壳：没有顶栏，也没有侧栏。
 *
 * 页面内容从视口四边铺满，唯一的常驻 UI 是左下角那枚 64px 玻璃浮岛（NavPod）。
 * 页面身份由每页自己的 PageHeader 承担，不再有一条全局标题栏压在上面。
 */
export function AppShell() {
  const location = useLocation()
  const narrow = useIsMobile()
  const can = usePermissions()
  const domains = useMemo(() => visibleNav(can), [can])
  const [paletteOpen, setPaletteOpen] = useState(false)
  const [podOpen, setPodOpen] = useState(false)

  const pathDomain = useMemo(() => domainOfPath(location.pathname, domains), [location.pathname, domains])

  /** 展开态由 pickedKey 唯一决定：null = 全部收起，绝不回落到路径所在域 */
  const [pickedKey, setPickedKey] = useState<string | null>(null)
  const pickedDomain = useMemo(() => domains.find((d) => d.key === pickedKey), [domains, pickedKey])

  /**
   * 关键修复：不能再写 pickedDomain ?? pathDomain。
   *
   * 旧写法有致命缺陷 —— 收起时把 pickedKey 置 null，状态立刻回落到「当前页所属域」，
   * 于是刚收起的那一项又被撑开，表现就是「关不上、必须点别的项才能换掉」。
   * 现在 pickedKey 为 null 就是真的全部收起；首次进入由 primedOnce 一次性填入。
   */
  const activeDomain = pickedDomain

  /**
   * 点域只「展开 / 收起」，绝不跳页。
   *
   * 跳转只能点域下的某个子页面：用户在大项目上点一下是想看有哪些页，
   * 直接跳到第一个子页会让他失去选择权，还会被莫名其妙带离当前页。
   * 再点一次同一个大项目 = 收起。
   */
  const handleSelectDomain = (domain: NavDomain) => {
    // 同域再点一次 = 收起；点别的域 = 展开该域（其余域自动收起，互不干扰）
    setPickedKey((cur) => (cur === domain.key ? null : domain.key))
  }

  /**
   * 首次进入：把当前页所在域设为展开，方便看到自己在哪里。
   * 只做一次（primedOnce），之后用户收起就不再自动撑开。
   */
  const [primedOnce, setPrimedOnce] = useState(false)
  useEffect(() => {
    if (primedOnce) return
    if (pathDomain) {
      setPickedKey(pathDomain.key)
      setPrimedOnce(true)
    }
  }, [pathDomain, primedOnce])

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        if (paletteOpen) {
          e.preventDefault()
          setPaletteOpen(false)
          return
        }
        if (podOpen) {
          e.preventDefault()
          setPodOpen(false)
        }
        return
      }
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault()
        setPodOpen(false)
        setPaletteOpen((v) => !v)
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [paletteOpen, podOpen])

  const fullHeight = FULL_HEIGHT_ROUTES.includes(location.pathname)

  return (
    <div className={`canvas${narrow ? ' canvas--mobile' : ''}`}>
      {/*
        搜索栏 + 浮岛 = 一个整体（本轮重构）。

        为什么这样排：原来两者各自 fixed、各占一个角落（搜索栏顶部居中、浮岛左下角），
        看起来是两个互不相干的悬浮物。现在放进同一个容器：
          - 桌面端：整组居中，搜索栏在左、浮岛在右，同高（--omni-h）；
          - 移动端：分布在屏幕两端（搜索栏贴左、浮岛贴右）。
        点击只落在两个控件上，容器本身 pointer-events: none，不挡下方内容。
      */}
      <div className="omni-dock">
        <button
          type="button"
          className="omni-launcher"
          onClick={() => setPaletteOpen(true)}
          aria-label="搜索页面、功能域"
        >
          <SearchOutlined />
          <span className="omni-launcher__text">搜索页面、功能域…</span>
          <kbd>Ctrl K</kbd>
        </button>

        <NavPod
          activeDomain={activeDomain}
          open={podOpen}
          onOpenChange={setPodOpen}
          onSelectDomain={handleSelectDomain}
          onOpenPalette={() => setPaletteOpen(true)}
        />
      </div>

      <main className={`stage${fullHeight ? ' stage--fixed' : ''}`}>
        <div className="stage__view" key={location.pathname}>
          <RouteErrorBoundary resetKey={location.pathname}>
            <Suspense
              fallback={
                <div className="stage__fallback">
                  <Spin size="large" />
                </div>
              }
            >
              <Outlet />
            </Suspense>
          </RouteErrorBoundary>
        </div>
      </main>

      <CommandPalette open={paletteOpen} onClose={() => setPaletteOpen(false)} />
    </div>
  )
}
