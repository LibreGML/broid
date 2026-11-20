import { useEffect, useMemo, useRef, useState } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'
import { visibleNav } from './nav'
import { usePermissions } from '../stores/auth'
import { useThemeStore } from '../theme/themeStore'

function useNarrow(bp = 820) {
  const [narrow, setNarrow] = useState(() => typeof window !== 'undefined' && window.innerWidth <= bp)
  useEffect(() => {
    const onResize = () => setNarrow(window.innerWidth <= bp)
    window.addEventListener('resize', onResize)
    return () => window.removeEventListener('resize', onResize)
  }, [bp])
  return narrow
}

export function NavDrawer({ mobileOpen, onClose }: { mobileOpen: boolean; onClose: () => void }) {
  const collapsed = useThemeStore((s) => s.navCollapsed)
  const location = useLocation()
  const navigate = useNavigate()
  const scrollRef = useRef<HTMLDivElement>(null)
  const narrow = useNarrow()
  const rail = narrow ? !mobileOpen : collapsed
  const can = usePermissions()
  const groups = useMemo(() => visibleNav(can), [can])

  useEffect(() => {
    const el = scrollRef.current?.querySelector<HTMLElement>('.nav__item--active')
    el?.scrollIntoView({ block: 'nearest' })
  }, [location.pathname])

  return (
    <>
      {narrow && mobileOpen ? <div className="nav__scrim" onClick={onClose} /> : null}
      <nav className={`nav${rail ? ' nav--collapsed' : ''}`} aria-label="主导航">
        <div className="nav__brand">
          <span className="nav__logo" aria-hidden>
            U
          </span>
          <span className="nav__wordmark">
            <b>游个伴 · 管理端</b>
            <span>UGB ADMIN CONSOLE</span>
          </span>
        </div>

        <div className="nav__scroll" ref={scrollRef}>
          {groups.map((group) => (
            <div key={group.key}>
              <div className="nav__section">{group.label}</div>
              {group.items.map((item) => {
                const Icon = item.icon
                const active = location.pathname === item.path
                return (
                  <button
                    key={item.path}
                    type="button"
                    className={`nav__item${active ? ' nav__item--active' : ''}`}
                    aria-current={active ? 'page' : undefined}
                    title={rail ? item.label : undefined}
                    onClick={() => {
                      navigate(item.path)
                      if (narrow) onClose()
                    }}
                  >
                    <span className="nav__icon">
                      <Icon />
                    </span>
                    <span className="nav__label">{item.label}</span>
                  </button>
                )
              })}
            </div>
          ))}
        </div>
      </nav>
    </>
  )
}
