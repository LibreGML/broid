/* 管理端 Service Worker：只负责可安装性与离线壳，绝不缓存 /ugb-api/。 */
const SHELL_CACHE = 'ugb-admin-shell-v1'
const SHELL_FILES = ['/ugb-admin/', '/ugb-admin/index.html', '/ugb-admin/manifest.webmanifest']

self.addEventListener('install', (event) => {
  event.waitUntil(
    caches.open(SHELL_CACHE).then((cache) => cache.addAll(SHELL_FILES)).catch(() => undefined),
  )
  self.skipWaiting()
})

self.addEventListener('activate', (event) => {
  event.waitUntil(
    caches.keys().then((keys) =>
      Promise.all(keys.filter((k) => k !== SHELL_CACHE).map((k) => caches.delete(k))),
    ),
  )
  self.clients.claim()
})

self.addEventListener('fetch', (event) => {
  const url = new URL(event.request.url)
  // 接口、鉴权、登录一律走网络，绝不命中缓存（后台数据必须实时）
  if (url.origin !== self.location.origin) return
  if (url.pathname.indexOf('/ugb-api/') !== -1) return
  if (event.request.method !== 'GET') return
  // 带 hash 的静态资源：缓存优先，命中即秒开
  if (url.pathname.indexOf('/ugb-admin/assets/') !== -1) {
    event.respondWith(
      caches.match(event.request).then((hit) =>
        hit ||
        fetch(event.request).then((res) => {
          const copy = res.clone()
          caches.open(SHELL_CACHE).then((c) => c.put(event.request, copy))
          return res
        }),
      ),
    )
    return
  }
  // 导航请求：网络优先，断网时回落到外壳，像原生 App 一样不白屏
  if (event.request.mode === 'navigate') {
    event.respondWith(
      fetch(event.request).catch(() =>
        caches.match('/ugb-admin/index.html').then((hit) => hit || caches.match('/ugb-admin/')),
      ),
    )
  }
})
