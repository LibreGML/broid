/**
 * 系统栏适配：让状态栏 / 导航栏跟着应用明暗与主题走。
 *
 * 这套 API 在「已安装（standalone）的 PWA」与普通浏览器标签页里都能用，
 * 但各平台支持程度不同，这里如实处理：
 *
 *  支持：Chrome / Edge（桌面与 Android）、Safari 15+（iOS 15+ 用已安装模式）
 *        → meta[name=theme-color] 控状态栏底色
 *        → Android Chrome 还可通过 media 区分明暗
 *        → color-scheme 决定状态栏图标是浅色还是深色
 *  不支持：Firefox（不接受 theme-color 用于状态栏，只用它给浏览器 UI 上色）
 *
 * 另外，iOS 独立模式下状态栏是「背景色透出」，所以要保证无缝隙：
 * 状态栏与页头同色（或让页面在状态栏下不画背景），否则会出现一条割裂的色带。
 */
import type { ColorScheme } from './theme/schemes'

type ManifestColor = { theme: string; background: string }

/** 找到或创建 meta[name=theme-color] */
function themeColorMeta(media?: string): HTMLMetaElement {
  const selector = media
    ? `meta[name="theme-color"][media="${media}"]`
    : 'meta[name="theme-color"]:not([media])'
  const existing = document.querySelector<HTMLMetaElement>(selector)
  if (existing) return existing
  const meta = document.createElement('meta')
  meta.name = 'theme-color'
  if (media) meta.media = media
  document.head.appendChild(meta)
  return meta
}

/**
 * 计算状态栏用的底色。
 *
 * 必须与「页面顶部实际看到的颜色」一致，否则会出现一条割裂的色带：
 *  - 浅色模式：页面底用的是 background，就用它；
 *  - 深色模式：页面底同样用 background（比 surface 更深），必须取同一个值。
 * 之前取 surface，浅色下偏亮、深色下偏亮，状态栏会浮在页面之上，像贴了一条带子。
 */
export function statusBarColor(scheme: ColorScheme, mode: 'light' | 'dark'): string {
  return mode === 'dark' ? scheme.background : scheme.background
}

/**
 * 状态栏图标的明暗（浅底配深字、深底配浅字）。
 * iOS 的 black-translucent 表示「透明底 + 浅色字」，用于深色模式。
 */
export function statusBarIconMode(mode: 'light' | 'dark'): 'default' | 'black-translucent' {
  return mode === 'dark' ? 'black-translucent' : 'default'
}

/**
 * 把主题写进系统栏。
 *
 * @param scheme 当前色彩角色
 * @param mode   light / dark（状态栏图标方向由它决定）
 */
export function applySystemBars(scheme: ColorScheme, mode: 'light' | 'dark'): void {
  if (typeof document === 'undefined') return

  const color = statusBarColor(scheme, mode)

  // 1) 单一 theme-color：跟随当前明暗
  themeColorMeta().setAttribute('content', color)

  // 2) 再给「跟随系统」留一份：用户系统是深色时浏览器也会用深色，避免闪白
  const prefersDark =
    typeof window !== 'undefined' &&
    window.matchMedia('(prefers-color-scheme: dark)').matches
  themeColorMeta('(prefers-color-scheme: light)').setAttribute(
    'content',
    mode === 'light' ? color : scheme.surfaceContainerLow,
  )
  themeColorMeta('(prefers-color-scheme: dark)').setAttribute(
    'content',
    mode === 'dark' ? color : scheme.surfaceContainerLow,
  )

  // 3) color-scheme 决定状态栏图标明暗（深底配浅字，浅底配深字）
  const root = document.documentElement
  root.style.colorScheme = mode

  // 4) iOS 独立模式：深色用 black-translucent（透明底 + 浅色字），浅色用 default
  //    black-translucent 是 iOS 唯一能「透出页面底色」的取值，default 会画一条固定白底
  const bar = document.querySelector<HTMLMetaElement>('meta[name="apple-mobile-web-app-status-bar-style"]')
  if (bar) bar.setAttribute('content', statusBarIconMode(mode))

  // 5) 记录一份，方便 CSS 里针对已安装状态微调
  void prefersDark

  // 6) manifest 的 theme_color 静态值无法在运行时改，这里留给构建期常量提醒
  //    （改在 vite 里生成 manifest 时读取同一份浅色值）
}

/** 供构建期生成 manifest 使用：与运行时同一套取值，避免安装图标与状态栏不同色 */
export const MANIFEST_COLORS: ManifestColor = {
  theme: '#F2F2F2',
  background: '#F2F2F2',
}
