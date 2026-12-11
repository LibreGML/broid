import { ConfigProvider, App as AntApp } from 'antd'
import zhCN from 'antd/locale/zh_CN'
import { useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import { useIsMobile } from '../hooks/useIsMobile'
import { buildAntdTheme } from './antdTheme'
import { applyScheme, schemeOf, type ThemeMode } from './schemes'
import { applySystemBars } from '../systemBars'
import { clearThemeTransitionOrigin } from './themeTransition'
import { systemMode, useThemeStore } from './themeStore'

const THEME_TRANSITION_MS = 760
const THEME_TRANSITION_CLEANUP_MS = THEME_TRANSITION_MS + 180

type ViewTransition = { finished: Promise<void> }

type TransitionDocument = Document & {
  startViewTransition?: (cb: () => void) => ViewTransition
}

function startThemeTransition(apply: () => void): ViewTransition | undefined {
  const doc = document as TransitionDocument
  if (typeof doc.startViewTransition !== 'function') return undefined
  try {
    return doc.startViewTransition(apply)
  } catch {
    // 快速连续切换时浏览器可能仍在结束上一帧动画；交给颜色插值回退继续切换。
    return undefined
  }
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
  const transitionEpoch = useRef(0)

  useEffect(() => {
    const root = document.documentElement
    const apply = () => {
      root.dataset.theme = themeId
      root.dataset.mode = mode
      root.style.colorScheme = mode
      applyScheme(root, scheme)
      // 状态栏 / 导航栏跟随主体色：底色取表面色，图标方向由明暗决定
      applySystemBars(scheme, mode)
    }

    if (first.current) {
      first.current = false
      apply()
      return
    }

    const epoch = ++transitionEpoch.current
    const prefersReducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    const cleanup = () => {
      if (transitionEpoch.current !== epoch) return
      root.classList.remove('theme-morphing')
      clearThemeTransitionOrigin()
    }

    if (!prefersReducedMotion) {
      const transition = startThemeTransition(apply)
      if (transition) {
        const fallbackTimer = window.setTimeout(cleanup, THEME_TRANSITION_CLEANUP_MS)
        transition.finished.then(cleanup, cleanup)
        return () => window.clearTimeout(fallbackTimer)
      }
    }

    // 不支持 View Transitions 或系统要求减少动态效果时，以短促色彩插值回退。
    root.classList.add('theme-morphing')
    apply()
    const timer = window.setTimeout(cleanup, prefersReducedMotion ? 80 : 480)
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
