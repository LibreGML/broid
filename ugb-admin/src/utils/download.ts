/** blob URL 在触发下载后保留的时长；Firefox / Safari 在 click 之后才异步读取 blob */
const REVOKE_DELAY_MS = 30_000

/**
 * 把 Blob 存为本地文件（CSV 导出等共用）。
 *
 * 不能在 `a.click()` 之后同步 `URL.revokeObjectURL`：部分浏览器（Firefox 等）
 * 的下载是异步开始的，URL 先被撤销会导致下载失败或文件不完整。
 * 这里把 `<a>` 挂到 DOM 上再点击（Firefox 要求），并在之后的宏任务里移除节点、延迟撤销 URL。
 */
export function saveBlob(blob: Blob, filename: string): void {
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  a.rel = 'noopener'
  a.style.display = 'none'
  document.body.appendChild(a)
  try {
    a.click()
  } finally {
    window.setTimeout(() => {
      a.remove()
      URL.revokeObjectURL(url)
    }, REVOKE_DELAY_MS)
  }
}
