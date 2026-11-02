import axios, { type AxiosError, type AxiosRequestConfig } from 'axios'
import { useAuthStore } from '../stores/auth'

export const API_BASE = '/ugb-api/api/ugb/admin'

/** 成功 `{ data, meta }`，失败 `{ error: { code, message } }` */
type Envelope<T> = { data?: T; meta?: unknown; error?: { code: string; message: string } }

export type Row = Record<string, unknown>

export class ApiError extends Error {
  readonly code: string
  readonly status?: number
  constructor(message: string, code = 'UNKNOWN', status?: number) {
    super(message)
    this.name = 'ApiError'
    this.code = code
    this.status = status
  }
}

const http = axios.create({ baseURL: API_BASE, timeout: 60_000 })

http.interceptors.request.use((config) => {
  const token = useAuthStore.getState().token
  if (token) config.headers.Authorization = `Bearer ${token}`
  return config
})

http.interceptors.response.use(
  (res) => res,
  (err: AxiosError<Envelope<unknown>>) => {
    const status = err.response?.status
    if (status === 401) {
      useAuthStore.getState().logout()
      const loginPath = `${import.meta.env.BASE_URL}login`
      if (window.location.pathname !== loginPath) {
        // 带上来路，登录后可以回到原页面
        const from = encodeURIComponent(window.location.pathname + window.location.search)
        window.location.assign(`${loginPath}?from=${from}`)
      }
    }
    const payload = err.response?.data?.error
    return Promise.reject(
      new ApiError(
        payload?.message || err.message || '请求失败',
        payload?.code || (status === 403 ? 'FORBIDDEN' : 'NETWORK'),
        status,
      ),
    )
  },
)

function unwrap<T>(body: Envelope<T> | undefined): T {
  if (body?.error) throw new ApiError(body.error.message, body.error.code)
  return body?.data as T
}

export function qs(params: Record<string, string | number | boolean | undefined | null>): string {
  const sp = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== null && v !== '') sp.set(k, String(v))
  }
  const s = sp.toString()
  return s ? `?${s}` : ''
}

export async function apiGet<T>(path: string, config?: AxiosRequestConfig): Promise<T> {
  const { data } = await http.get<Envelope<T>>(path, config)
  return unwrap(data)
}

export async function apiPost<T>(path: string, body?: unknown): Promise<T> {
  const { data } = await http.post<Envelope<T>>(path, body ?? {})
  return unwrap(data)
}

export async function apiPatch<T>(path: string, body?: unknown): Promise<T> {
  const { data } = await http.patch<Envelope<T>>(path, body ?? {})
  return unwrap(data)
}

export async function apiPut<T>(path: string, body?: unknown): Promise<T> {
  const { data } = await http.put<Envelope<T>>(path, body ?? {})
  return unwrap(data)
}

export async function apiDelete<T>(path: string, body?: unknown): Promise<T> {
  const { data } = await http.delete<Envelope<T>>(path, body != null ? { data: body } : undefined)
  return unwrap(data)
}

/** 列表端点统一返回 `{ items: [] }`，个别返回裸数组，这里抹平 */
export async function apiList<T = Row>(path: string): Promise<T[]> {
  const payload = await apiGet<{ items?: T[] } | T[]>(path)
  if (Array.isArray(payload)) return payload
  return payload?.items ?? []
}

/** 带鉴权头的原始下载（CSV 导出用，拿不到 blob 的话走不了 axios 的 envelope） */
export async function download(path: string, filename: string): Promise<void> {
  const token = useAuthStore.getState().token
  const res = await fetch(`${API_BASE}${path}`, {
    headers: token ? { Authorization: `Bearer ${token}` } : undefined,
  })
  if (!res.ok) throw new ApiError(`导出失败（HTTP ${res.status}）`, 'EXPORT_FAILED', res.status)
  const blob = await res.blob()
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}
