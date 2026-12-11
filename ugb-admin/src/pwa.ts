/**
 * PWA：把管理端变成可装到桌面的 App。
 *
 * 三件事：
 *  1) 注册 Service Worker（离线壳 + 静态资源秒开），只在生产构建下注册；
 *  2) 接管安装提示，暴露 install() 给界面的「安装到桌面」按钮；
 *  3) 原生手感：仅在独立窗口禁用下拉刷新；保留系统缩放与文本长按选择，便于无障碍浏览和复制管理数据。
 *
 * 说明：接口一律不进缓存，后台数据必须实时；SW 只负责外壳与静态资源。
 */
type InstallPrompt = Event & {
  prompt: () => Promise<void>
  userChoice: Promise<{ outcome: 'accepted' | 'dismissed' }>
}

let deferredPrompt: InstallPrompt | null = null
const listeners = new Set<(available: boolean) => void>()

function notify() {
  const available = deferredPrompt != null
  listeners.forEach((fn) => fn(available))
}

/** 订阅「能否安装」的变化；返回取消订阅 */
export function onInstallAvailable(fn: (available: boolean) => void): () => void {
  listeners.add(fn)
  fn(deferredPrompt != null)
  return () => listeners.delete(fn)
}

export function canInstall(): boolean {
  return deferredPrompt != null
}

/** 唤起安装；用户拒绝或浏览器不支持时返回 false */
export async function promptInstall(): Promise<boolean> {
  if (!deferredPrompt) return false
  const prompt = deferredPrompt
  deferredPrompt = null
  notify()
  try {
    await prompt.prompt()
    const choice = await prompt.userChoice
    return choice?.outcome === 'accepted'
  } catch {
    return false
  }
}

/** 是否已在独立窗口（已安装）运行 */
export function isStandalone(): boolean {
  if (typeof window === 'undefined') return false
  return (
    window.matchMedia('(display-mode: standalone)').matches ||
    window.matchMedia('(display-mode: minimal-ui)').matches ||
    // iOS Safari 的旧属性
    (navigator as unknown as { standalone?: boolean }).standalone === true
  )
}

/** 注册 Service Worker；只在生产构建与环境支持时注册 */
function registerServiceWorker() {
  if (!('serviceWorker' in navigator)) return
  if (import.meta.env.DEV) return
  const base = import.meta.env.BASE_URL
  window.addEventListener('load', () => {
    navigator.serviceWorker.register(`${base}sw.js`, { scope: base }).catch(() => undefined)
  })
}

/**
 * 原生手感：仅在独立窗口下阻止下拉刷新，系统缩放与文本选择保留。
 * 表单字号由移动端 CSS 保持 16px，避免聚焦输入框时浏览器自动放大。
 */
function applyNativeFeel() {
  // 浏览器 index.html 已声明 viewport-fit=cover 与 interactive-widget；不覆盖
  // user-scalable，尊重系统放大手势与无障碍设置。
  if (isStandalone()) {
    document.body.style.overscrollBehaviorY = 'none'
  }
}

/** 在应用启动时调用一次 */
export function initPwa() {
  registerServiceWorker()
  applyNativeFeel()

  window.addEventListener('beforeinstallprompt', (event) => {
    // 不自动弹窗：交给界面的「安装到桌面」入口
    event.preventDefault()
    deferredPrompt = event as InstallPrompt
    notify()
  })

  window.addEventListener('appinstalled', () => {
    deferredPrompt = null
    notify()
  })
}
