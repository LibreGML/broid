/**
 * PWA：把管理端变成可装到桌面的 App。
 *
 * 三件事：
 *  1) 注册 Service Worker（离线壳 + 静态资源秒开），只在生产构建下注册；
 *  2) 接管安装提示，暴露 install() 给界面的「安装到桌面」按钮；
 *  3) 原生手感：禁用双指缩放与长按菜单、iOS 键盘不顶起页面、禁用浏览器下拉刷新。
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
 * 原生手感：把浏览器「像网页」的三件事关掉。
 * 只在已安装或手机断点下启用，桌面浏览器仍保留正常的页面行为。
 */
function applyNativeFeel() {
  const doc = document.documentElement
  // 1) 双击/双指缩放会让固定的悬浮岛错位，禁用
  const meta = document.querySelector('meta[name="viewport"]')
  if (meta) {
    meta.setAttribute(
      'content',
      'width=device-width, initial-scale=1.0, maximum-scale=1.0, user-scalable=no, viewport-fit=cover, interactive-widget=resizes-content',
    )
  }
  // 2) 长按弹出「保存图片 / 打开链接」是浏览器味，禁掉
  doc.style.setProperty('-webkit-touch-callout', 'none')
  // 3) 下拉刷新会把整页拉走（悬浮岛跟着跳），在独立窗口里禁用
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
