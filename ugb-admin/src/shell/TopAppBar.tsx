import {
  BulbOutlined,
  LogoutOutlined,
  MenuFoldOutlined,
  MenuUnfoldOutlined,
  MoonOutlined,
  SearchOutlined,
  SkinOutlined,
  SunOutlined,
  UserOutlined,
} from '@ant-design/icons'
import { Avatar, Segmented } from 'antd'
import { useCallback, useState } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'
import { Flyout } from '../components/Flyout'
import { THEMES } from '../theme/schemes'
import { systemMode, useThemeStore } from '../theme/themeStore'
import { useAuthStore, usePerm } from '../stores/auth'
import { findNavItem, permForPath } from './nav'

function ThemePicker() {
  const themeId = useThemeStore((s) => s.themeId)
  const setTheme = useThemeStore((s) => s.setTheme)
  const mode = useThemeStore((s) => s.mode)
  const setMode = useThemeStore((s) => s.setMode)

  return (
    <div className="theme-pop">
      <div className="theme-pop__label">主题</div>
      <div className="theme-pop__row">
        {THEMES.map((t) => (
          <button
            key={t.id}
            type="button"
            className={`theme-card${themeId === t.id ? ' theme-card--active' : ''}`}
            onClick={() => setTheme(t.id)}
          >
            <span className="theme-card__dot" style={{ background: t.swatch }} />
            {t.label}
          </button>
        ))}
      </div>
      <div className="theme-pop__label">外观</div>
      <div style={{ padding: '4px 8px 8px' }}>
        <Segmented
          block
          value={mode}
          onChange={(v) => setMode(v as 'light' | 'dark' | 'system')}
          options={[
            { label: '浅色', value: 'light', icon: <SunOutlined /> },
            { label: '深色', value: 'dark', icon: <MoonOutlined /> },
            { label: '跟随系统', value: 'system', icon: <BulbOutlined /> },
          ]}
        />
      </div>
    </div>
  )
}

export function TopAppBar({
  onToggleNav,
  onOpenPalette,
}: {
  onToggleNav: () => void
  onOpenPalette: () => void
}) {
  const location = useLocation()
  const navigate = useNavigate()
  const collapsed = useThemeStore((s) => s.navCollapsed)
  const mode = useThemeStore((s) => s.mode)
  const toggleMode = useThemeStore((s) => s.toggleMode)
  const displayName = useAuthStore((s) => s.displayName)
  const roles = useAuthStore((s) => s.roles)
  const logout = useAuthStore((s) => s.logout)
  const canStaff = usePerm(permForPath('/system/staff'))
  const [menu, setMenu] = useState<'theme' | 'account' | null>(null)

  const current = findNavItem(location.pathname)
  const effectiveMode = mode === 'system' ? systemMode() : mode

  const setThemeOpen = useCallback((next: boolean) => {
    setMenu(next ? 'theme' : null)
  }, [])
  const setAccountOpen = useCallback((next: boolean) => {
    setMenu(next ? 'account' : null)
  }, [])

  return (
    <header className="topbar">
      <button
        type="button"
        className="icon-btn"
        onClick={onToggleNav}
        aria-label={collapsed ? '展开导航' : '收起导航'}
        title={collapsed ? '展开导航' : '收起导航'}
      >
        {collapsed ? <MenuUnfoldOutlined /> : <MenuFoldOutlined />}
      </button>

      <div className="topbar__crumbs">
        <span key={location.pathname} className="topbar__title">
          {current?.label ?? '游个伴管理端'}
        </span>
        {current ? (
          <span key={`${location.pathname}-g`} className="topbar__sub">
            {current.group}
          </span>
        ) : null}
      </div>

      <div className="topbar__actions">
        <button type="button" className="search-trigger" onClick={onOpenPalette}>
          <SearchOutlined />
          <span>搜索页面…</span>
          <kbd>Ctrl K</kbd>
        </button>

        <button
          type="button"
          className="icon-btn"
          onClick={toggleMode}
          aria-label={effectiveMode === 'dark' ? '切到浅色' : '切到深色'}
          title={effectiveMode === 'dark' ? '切到浅色' : '切到深色'}
        >
          {effectiveMode === 'dark' ? <SunOutlined /> : <MoonOutlined />}
        </button>

        <Flyout
          open={menu === 'theme'}
          onOpenChange={setThemeOpen}
          width={288}
          labelledBy="theme-trigger"
          trigger={
            <button
              id="theme-trigger"
              type="button"
              className={`icon-btn${menu === 'theme' ? ' icon-btn--open' : ''}`}
              aria-label="主题设置"
              aria-expanded={menu === 'theme'}
              aria-haspopup="menu"
              onClick={() => setMenu((m) => (m === 'theme' ? null : 'theme'))}
            >
              <SkinOutlined />
            </button>
          }
        >
          <ThemePicker />
        </Flyout>

        <Flyout
          open={menu === 'account'}
          onOpenChange={setAccountOpen}
          width={244}
          labelledBy="account-trigger"
          trigger={
            <button
              id="account-trigger"
              type="button"
              className={`avatar-btn${menu === 'account' ? ' avatar-btn--open' : ''}`}
              aria-label="账户菜单"
              aria-expanded={menu === 'account'}
              aria-haspopup="menu"
              onClick={() => setMenu((m) => (m === 'account' ? null : 'account'))}
            >
              <Avatar
                size={34}
                style={{
                  background: 'var(--md-sys-color-primary-container)',
                  color: 'var(--md-sys-color-on-primary-container)',
                  fontWeight: 600,
                }}
              >
                {(displayName ?? 'A').slice(0, 1).toUpperCase()}
              </Avatar>
            </button>
          }
        >
          <div className="account-menu">
            <div className="account-menu__who">
              <div className="account-menu__name">{displayName ?? '未命名管理员'}</div>
              <div className="md-body-small text-variant">{roles.join(' · ') || '无角色'}</div>
            </div>
            {canStaff ? (
              <button
                type="button"
                className="account-menu__item"
                role="menuitem"
                onClick={() => {
                  setMenu(null)
                  navigate('/system/staff')
                }}
              >
                <UserOutlined />
                员工账号
              </button>
            ) : null}
            <button
              type="button"
              className="account-menu__item account-menu__item--danger"
              role="menuitem"
              onClick={() => {
                setMenu(null)
                logout()
                navigate('/login', { replace: true })
              }}
            >
              <LogoutOutlined />
              退出登录
            </button>
          </div>
        </Flyout>
      </div>
    </header>
  )
}
