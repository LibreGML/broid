import { lazy, type ComponentType, type LazyExoticComponent } from 'react'

/**
 * 部署换 hash 后，旧会话里的 dynamic import 会 404。
 * 自动整页刷新一次拉新 index；仍失败则抛给 ErrorBoundary。
 */
export function lazyPage<T extends ComponentType<unknown>>(
  factory: () => Promise<{ default: T }>,
): LazyExoticComponent<T> {
  return lazy(async () => {
    try {
      return await factory()
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err)
      const isChunk =
        /Failed to fetch dynamically imported module|Loading chunk|Importing a module script failed/i.test(
          msg,
        )
      if (isChunk && typeof sessionStorage !== 'undefined') {
        const key = 'ugb-admin:chunk-reload'
        if (!sessionStorage.getItem(key)) {
          sessionStorage.setItem(key, '1')
          window.location.reload()
          return new Promise(() => {
            /* reload 中 */
          })
        }
        sessionStorage.removeItem(key)
      }
      throw err
    }
  })
}
