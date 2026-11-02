import { ConfigProvider, App as AntApp } from 'antd'
import zhCN from 'antd/locale/zh_CN'
import { useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import { useIsMobile } from '../hooks/useIsMobile'
import { buildAntdTheme } from './antdTheme'
import { applyScheme, schemeOf, type ThemeMode } from './schemes'
import { systemMode, useThemeStore } from './themeStore'

type ViewTransition = { finished: Promise<void> }

function startThemeTransition(apply: () => void): void {
  const doc = document as Document & {
    startViewTransition?: (cb: () => void) => ViewTransition
  }
  if (typeof doc.startViewTransition === 'function') {
    doc.startViewTransition(apply)
    return
  }
  apply()
}

function useResolvedMode(): ThemeMode {
  const pref = useThemeStore((s) => s.mode)
  const [sys, setSys] = useState<ThemeMode>(systemMode)

  useEffect(() => {
    if (pref !== 'system') return
    const mq = window.matchMedia('(prefers-color-scheme: dark)')
    const onChange = (e: MediaQueryListEvent) => setSys(e.matches ? 'dark' : 'light')
    mq.addEventListener('change', onChange)
    setSys(mq.matches ? 'dark' : 'light')
    return () => mq.removeEventListener('change', onChange)
  }, [pref])

  return pref === 'system' ? sys : pref
}

export function ThemeProvider({ children }: { children: ReactNode }) {
  const themeId = useThemeStore((s) => s.themeId)
  const mode = useResolvedMode()
  const scheme = useMemo(() => schemeOf(themeId, mode), [themeId, mode])
  const first = useRef(true)

  useEffect(() => {
    const root = document.documentElement
    const apply = () => {
      root.dataset.theme = themeId
      root.dataset.mode = mode
      root.style.colorScheme = mode
      applyScheme(root, scheme)
      const meta = document.querySelector('meta[name="theme-color"]')
      if (meta) meta.setAttribute('content', scheme.surface)
    }

    if (first.current) {
      first.current = false
      apply()
      return
    }

    root.classList.add('theme-morphing')
    startThemeTransition(apply)
    const timer = window.setTimeout(() => root.classList.remove('theme-morphing'), 560)
    return () => window.clearTimeout(timer)
  }, [themeId, mode, scheme])

  const mobile = useIsMobile()
  const antd = useMemo(() => buildAntdTheme(scheme, mode), [scheme, mode])

  return (
    <ConfigProvider
      theme={antd}
      locale={zhCN}
      componentSize={mobile ? 'large' : 'middle'}
      wave={{ disabled: false }}
    >
      <AntApp>{children}</AntApp>
    </ConfigProvider>
  )
}
