import {
  DownloadOutlined,
  LockOutlined,
  LogoutOutlined,
  MoonOutlined,
  SafetyCertificateOutlined,
  SearchOutlined,
  SunOutlined,
  UserOutlined,
} from '@ant-design/icons'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect, useRef, useState } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'
import { visibleNav, type NavDomain } from './nav'
import { api } from '../api/admin'
import { SecuritySheet } from './SecuritySheet'
import { useAuthStore, usePermissions } from '../stores/auth'
import { canInstall, onInstallAvailable, promptInstall } from '../pwa'
import { THEMES } from '../theme/schemes'
import { useThemeStore, systemMode } from '../theme/themeStore'
import { primeThemeTransition } from '../theme/themeTransition'

/**
 * NavPod —— 导航浮岛（右上角）。
 *
 * 一枚悬浮在视口右上角的玻璃岛，不切割页面、不占据任何一行高度。
 * 点开后向下浮出域列表；域是「可展开分组」，点域只展开/收起，
 * 绝不跳页——跳转只能通过点域下的某个子页面完成。
 */
export function NavPod({
  activeDomain,
  open,
  onOpenChange,
  onSelectDomain,
  onOpenPalette,
}: {
  activeDomain?: NavDomain
  open: boolean
  onOpenChange: (open: boolean) => void
  /** 只负责「展开/收起」某个域，不导航 */
  onSelectDomain: (domain: NavDomain) => void
  onOpenPalette: () => void
}) {
  const can = usePermissions()
  const domains = visibleNav(can)
  const location = useLocation()
  const navigate = useNavigate()
  const displayName = useAuthStore((s) => s.displayName)
  const roles = useAuthStore((s) => s.roles)
  const logout = useAuthStore((s) => s.logout)
  const themeId = useThemeStore((s) => s.themeId)
  const setTheme = useThemeStore((s) => s.setTheme)
  const mode = useThemeStore((s) => s.mode)
  const effectiveMode = mode === 'system' ? systemMode() : mode
  const setMode = useThemeStore((s) => s.setMode)
  const toggleMode = useThemeStore((s) => s.toggleMode)
  const [menuOpen, setMenuOpen] = useState(false)
  const podRef = useRef<HTMLDivElement>(null)
  // The visual scrim is constrained by the transformed top dock; document-level outside handling
  // makes dismissal reliable even when the pointer lands outside that stacking context.
  useEffect(() => {
    if (!open) return
    const closeOnOutsidePointer = (event: PointerEvent) => {
      const target = event.target
      if (target instanceof Node && !podRef.current?.contains(target)) onOpenChange(false)
    }
    document.addEventListener('pointerdown', closeOnOutsidePointer, true)
    return () => document.removeEventListener('pointerdown', closeOnOutsidePointer, true)
  }, [open, onOpenChange])
  // 「安装到桌面」：只有浏览器真的发起安装提示时才出现，不做假入口
  const [installable, setInstallable] = useState(canInstall)
  const [securityOpen, setSecurityOpen] = useState(false)
  const queryClient = useQueryClient()

  // 动态验证器绑定状态：资金类角色未绑定时资金操作会 403（#74），
  // 所以这里既要用状态判断「显示绑定入口」还是「已绑定」提示，
  // 也要用它给资金角色一个人眼可见的未绑定警示。
  const me = useQuery({
    queryKey: ['admin-me'],
    queryFn: () => api.me(),
    staleTime: 30_000,
    enabled: open,
  })
  const mfaEnabled = me.data?.mfaEnabled === true
  const moneyRole = me.data?.moneyRole === true
  // 未绑定的资金角色：入口按钮必须显眼，否则运营只会一直撞 403
  const needsMfa = moneyRole && !mfaEnabled

  useEffect(() => onInstallAvailable(setInstallable), [])

  /** 当前展开的域：默认展开当前页所在域，点域即可切换 */
  const currentKey = activeDomain?.key ?? null

  return (
    <>
      {open ? (
        <button
          type="button"
          className="pod__scrim"
          aria-label="关闭导航"
          onClick={() => onOpenChange(false)}
        />
      ) : null}

      <div ref={podRef} className={`pod${open ? ' pod--open' : ''}`}>
        {open ? (
          <div className="pod__panel" role="navigation" aria-label="业务域">
            <div className="pod__head">
              <span className="pod__brand">
                <b>游个伴</b>
                <span>UGB CONSOLE</span>
              </span>
              <button
                type="button"
                className="pod__search"
                onClick={() => {
                  onOpenChange(false)
                  onOpenPalette()
                }}
                aria-label="搜索全部页面"
              >
                <SearchOutlined />
                搜索 ⌘K
              </button>
            </div>

            <div className="pod__domains">
              {domains.map((d) => {
                const Icon = d.icon
                const expanded = currentKey === d.key
                const inThis = d.items.some((i) => i.path === location.pathname)
                return (
                  <div
                    key={d.key}
                    className={`pod__group${expanded ? ' pod__group--active' : ''}`}
                    style={{ ['--rail-hue' as string]: String(d.hue) }}
                  >
                    <button
                      type="button"
                      className={`pod__domain${inThis ? ' pod__domain--current' : ''}`}
                      aria-expanded={expanded}
                      onClick={() => onSelectDomain(d)}
                    >
                      <span className="pod__badge">
                        <Icon />
                      </span>
                      <span className="pod__label">{d.label}</span>
                      <span className="pod__hint">{d.hint}</span>
                      <span className={`pod__chevron${expanded ? ' pod__chevron--open' : ''}`} aria-hidden>
                        <svg viewBox="0 0 24 24" width="14" height="14">
                          <path d="M6 9l6 6 6-6" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" />
                        </svg>
                      </span>
                    </button>
                    {expanded ? (
                      <div className="pod__pages">
                        {d.items.map((item) => {
                          const active = location.pathname === item.path
                          return (
                            <button
                              key={item.path}
                              type="button"
                              className={`pod__page${active ? ' pod__page--active' : ''}`}
                              aria-current={active ? 'page' : undefined}
                              onClick={() => {
                                navigate(item.path)
                                onOpenChange(false)
                              }}
                            >
                              {item.label}
                            </button>
                          )
                        })}
                      </div>
                    ) : null}
                  </div>
                )
              })}
            </div>

            {/* 底部账户区：账号、主题、退出登录 */}
            <div className="pod__foot">
              <div className="pod__who">
                <span className="pod__avatar">{(displayName ?? 'A').slice(0, 1).toUpperCase()}</span>
                <span className="pod__who-text">
                  <b>{displayName ?? '未命名管理员'}</b>
                  <span>{roles.join(' · ') || '无角色'}</span>
                </span>
              </div>
              <div className="pod__foot-row">
                {installable ? (
                  <button
                    type="button"
                    className="pod__foot-btn pod__foot-btn--install"
                    onClick={() => {
                      void promptInstall()
                    }}
                    title="把这个管理端装到桌面"
                  >
                    <DownloadOutlined />
                    安装
                  </button>
                ) : null}
                <button
                  type="button"
                  className="pod__foot-btn pod__foot-btn--mode"
                  onClick={(event) => {
                    primeThemeTransition(event.currentTarget)
                    toggleMode()
                  }}
                  title={effectiveMode === 'dark' ? '切到浅色模式' : '切到深色模式'}
                  aria-label={effectiveMode === 'dark' ? '切到浅色模式' : '切到深色模式'}
                >
                  {effectiveMode === 'dark' ? <SunOutlined /> : <MoonOutlined />}
                  {effectiveMode === 'dark' ? '浅色' : '深色'}
                </button>
                <button
                  type="button"
                  className={
                    needsMfa
                      ? 'pod__foot-btn pod__foot-btn--warn'
                      : 'pod__foot-btn'
                  }
                  onClick={() => setSecurityOpen(true)}
                  title={
                    needsMfa
                      ? '资金操作需要先绑定动态验证器'
                      : mfaEnabled
                        ? '动态验证器已绑定'
                        : '绑定动态验证器'
                  }
                >
                  {needsMfa ? <SafetyCertificateOutlined /> : mfaEnabled ? <UserOutlined /> : <LockOutlined />}
                  安全
                  {needsMfa ? <i className="pod__dot" aria-label="未绑定" /> : null}
                </button>
                <button
                  type="button"
                  className="pod__foot-btn"
                  onClick={() => setMenuOpen((v) => !v)}
                  aria-expanded={menuOpen}
                >
                  <UserOutlined />
                  主题
                </button>
                <button
                  type="button"
                  className="pod__foot-btn pod__foot-btn--danger"
                  onClick={() => {
                    logout()
                    navigate('/login', { replace: true })
                  }}
                >
                  <LogoutOutlined />
                  退出
                </button>
              </div>
              {menuOpen ? (
                <div className="pod__themes">
                  {THEMES.map((t) => (
                    <button
                      key={t.id}
                      type="button"
                      className={`pod__theme${themeId === t.id ? ' pod__theme--on' : ''}`}
                      onClick={(event) => {
                        primeThemeTransition(event.currentTarget)
                        setTheme(t.id)
                      }}
                      title={t.label}
                    >
                      <span className="pod__theme-dot" style={{ background: t.swatch }} />
                      {t.label}
                    </button>
                  ))}
                  <button
                    type="button"
                    className="pod__theme pod__theme--wide pod__theme--mode"
                    onClick={(event) => {
                      primeThemeTransition(event.currentTarget)
                      setMode(
                        mode === 'system'
                          ? effectiveMode === 'dark' ? 'light' : 'dark'
                          : mode === 'dark' ? 'light' : 'system',
                      )
                    }}
                    title="明暗模式：深色 → 浅色 → 跟随系统"
                    aria-label={`当前${mode === 'system' ? '跟随系统，' : ''}${effectiveMode === 'dark' ? '深色' : '浅色'}模式，点击切换`}
                  >
                    <span className="pod__theme-mode-icon" aria-hidden>
                      {effectiveMode === 'dark' ? <MoonOutlined /> : <SunOutlined />}
                    </span>
                    <span className="pod__theme-mode-label">
                      {mode === 'system'
                        ? `跟随系统 · 当前${effectiveMode === 'dark' ? '深色' : '浅色'}`
                        : `${effectiveMode === 'dark' ? '深色' : '浅色'}模式`}
                    </span>
                    <span className="pod__theme-mode-action">切换</span>
                  </button>
                </div>
              ) : null}
            </div>
          </div>
        ) : null}

        <button
          type="button"
          className="pod__trigger"
          onClick={() => onOpenChange(!open)}
          aria-expanded={open}
          aria-label={open ? '关闭导航' : '打开导航'}
          title="导航"
        >
          {open ? (
            <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden>
              <path d="M6 6l12 12M18 6L6 18" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
            </svg>
          ) : (
            <span className="pod__trigger-dot" aria-hidden />
          )}
        </button>
      </div>
      {/* 安全设置面板：绑定动态验证器（资金类角色必须绑定才能调账/改价） */}
      <SecuritySheet
        open={securityOpen}
        onClose={() => setSecurityOpen(false)}
        mfaEnabled={mfaEnabled}
        moneyRole={moneyRole}
        onBound={() => {
          // 绑定成功后立刻刷新：入口要从「待绑定」变回「已绑定」
          void queryClient.invalidateQueries({ queryKey: ['admin-me'] })
        }}
      />
    </>
  )
}
