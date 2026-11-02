import dayjs from 'dayjs'
import relativeTime from 'dayjs/plugin/relativeTime'
import 'dayjs/locale/zh-cn'
import { useState, type ReactNode } from 'react'
import { Tooltip } from 'antd'
import { Chip, type ChipTone } from './ui'
import type { Row } from '../api/http'
import type { DataColumn } from './DataTable'

/** 管理端在 /ugb-admin；上传文件经 /ugb-api 公开读 */
export const MEDIA_FILE_PREFIX = '/ugb-api/api/ugb/media/file'

/** 相对 path / 旧 /api 前缀 → 浏览器可加载的绝对路径 */
export function resolveMediaUrl(raw?: string | null): string {
  const s = String(raw ?? '').trim()
  if (!s) return ''
  if (/^https?:\/\//i.test(s) || s.startsWith('blob:') || s.startsWith('data:')) return s
  if (s.startsWith('/ugb-api/')) return s
  if (s.startsWith('/api/ugb/media/file/')) return `/ugb-api${s}`
  return `${MEDIA_FILE_PREFIX}/${s.replace(/^\/+/, '')}`
}

function nonImageLabel(src: string, mime?: string): string | null {
  const m = (mime || '').toLowerCase()
  if (m.startsWith('audio/') || /\.(m4a|mp3|wav|aac|ogg|opus)(\?|$)/i.test(src)) return '音频'
  if (m.startsWith('video/') || /\.(mp4|webm|mov|mkv)(\?|$)/i.test(src)) return '视频'
  return null
}

dayjs.extend(relativeTime)
dayjs.locale('zh-cn')

/**
 * 后端字段命名有三种来源：handler 手写的 camelCase、GORM 裸结构体的
 * PascalCase（`UserID` / `URL`）、Raw SQL 扫描的 snake_case。
 * 把键名归一成「只留小写字母数字」后再查，三种写法都能命中同一个字段。
 */
const normalizedCache = new WeakMap<Row, Map<string, unknown>>()

function normalizeKey(k: string): string {
  return k.replace(/[^a-zA-Z0-9]/g, '').toLowerCase()
}

function normalizedMap(row: Row): Map<string, unknown> {
  let m = normalizedCache.get(row)
  if (m) return m
  m = new Map()
  for (const [k, v] of Object.entries(row)) {
    const nk = normalizeKey(k)
    if (!m.has(nk) || m.get(nk) == null || m.get(nk) === '') m.set(nk, v)
  }
  normalizedCache.set(row, m)
  return m
}

export function pick(row: Row, ...keys: string[]): unknown {
  if (!row) return undefined
  const m = normalizedMap(row)
  for (const k of keys) {
    const v = m.get(normalizeKey(k))
    if (v !== undefined && v !== null && v !== '') return v
  }
  return undefined
}

/** 行主键：优先 id，再退到常见复合键，最后用序号保证唯一 */
export function rowKeyOf(row: Row, index: number): string {
  const id = pick(row, 'id', 'ID', 'orderNo', 'key', 'dictKey', 'word', 'userId', 'roomId')
  return id != null ? String(id) : `row-${index}`
}

export function str(row: Row, ...keys: string[]): string {
  const v = pick(row, ...keys)
  return v == null ? '' : String(v)
}

export function num(row: Row, ...keys: string[]): number {
  return Number(pick(row, ...keys) ?? 0)
}

export function fen(amountFen: number): string {
  return `¥${(amountFen / 100).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`
}

export function Mono({ children }: { children: ReactNode }) {
  return <span className="dt__id">{children || '—'}</span>
}

export function DateCell({ value }: { value: unknown }) {
  if (!value) return <span className="text-variant">—</span>
  const d = dayjs(String(value))
  if (!d.isValid()) return <span className="dt__ellipsis">{String(value)}</span>
  return (
    <Tooltip title={d.format('YYYY-MM-DD HH:mm:ss')}>
      <span className="num" style={{ whiteSpace: 'nowrap' }}>
        {d.format('MM-DD HH:mm')}
      </span>
    </Tooltip>
  )
}

export function Money({ value, signed }: { value: number; signed?: boolean }) {
  const cls = signed ? (value > 0 ? ' dt__money--pos' : value < 0 ? ' dt__money--neg' : '') : ''
  return (
    <span className={`dt__money${cls}`}>
      {signed && value > 0 ? '+' : ''}
      {value.toLocaleString('zh-CN')}
    </span>
  )
}

export function Thumb({
  src,
  mime,
  large,
}: {
  src?: string
  mime?: string
  large?: boolean
}) {
  const url = resolveMediaUrl(src)
  const [broken, setBroken] = useState(false)
  if (!url) return <span className="text-variant">—</span>
  const badge = nonImageLabel(url, mime)
  if (badge) {
    return (
      <span className={`dt__thumb dt__thumb--badge${large ? ' dt__thumb--lg' : ''}`} title={url}>
        {badge}
      </span>
    )
  }
  if (broken) return <span className="text-variant">失效</span>
  return (
    <img
      className={`dt__thumb${large ? ' dt__thumb--lg' : ''}`}
      src={url}
      alt=""
      loading="lazy"
      referrerPolicy="no-referrer"
      onError={() => setBroken(true)}
    />
  )
}

/** 状态字面 → 语义色；未知状态落到 neutral，不臆造含义 */
const STATUS_TONES: Record<string, ChipTone> = {
  ACTIVE: 'success',
  NORMAL: 'success',
  OPEN: 'success',
  PAID: 'success',
  PASS: 'success',
  APPROVED: 'success',
  ON: 'success',
  ENABLED: 'success',
  SUCCESS: 'success',
  DONE: 'success',

  PENDING: 'warning',
  CREATED: 'warning',
  REVIEW: 'warning',
  IN_REVIEW: 'warning',
  CONTACTED: 'warning',
  STARTED: 'warning',
  PLAYING: 'warning',

  DISABLED: 'error',
  BANNED: 'error',
  BLOCK: 'error',
  BLOCKED: 'error',
  REJECTED: 'error',
  DELETED: 'error',
  QUARANTINE: 'error',
  FAILED: 'error',

  CLOSED: 'neutral',
  OFF: 'neutral',
  ENDED: 'neutral',
  REFUNDED: 'info',
}

export function StatusChip({ value }: { value: unknown }) {
  if (value == null || value === '') return <span className="text-variant">—</span>
  const raw = String(value)
  const key = raw.toUpperCase()
  // TINYINT 风格的 0/1 状态
  if (raw === '1') return <Chip tone="success">启用</Chip>
  if (raw === '0') return <Chip tone="neutral">停用</Chip>
  return <Chip tone={STATUS_TONES[key] ?? 'neutral'}>{raw}</Chip>
}

// ---------- 列工厂 ----------

export function colId(title = 'ID', key = 'id', width = 96): DataColumn<Row> {
  return {
    key,
    title,
    dataIndex: key,
    width,
    align: 'center',
    fixed: 'left',
    locked: true,
    render: (_: unknown, r: Row) => <Mono>{str(r, key)}</Mono>,
  }
}

export function colText(
  key: string,
  title: string,
  opts: { width?: number; keys?: string[]; ellipsis?: boolean } = {},
): DataColumn<Row> {
  const keys = opts.keys ?? [key]
  return {
    key,
    title,
    width: opts.width,
    render: (_: unknown, r: Row) => {
      const v = str(r, ...keys)
      if (!v) return <span className="text-variant">—</span>
      return opts.ellipsis === false ? (
        <span>{v}</span>
      ) : (
        <Tooltip title={v.length > 24 ? v : undefined}>
          <span className="dt__ellipsis">{v}</span>
        </Tooltip>
      )
    },
  }
}

export function colMono(key: string, title: string, width = 140, keys?: string[]): DataColumn<Row> {
  const ks = keys ?? [key]
  // 短 ID / 用户 ID 列居中，避免贴左显得歪
  const center =
    key === 'id' ||
    key === 'userId' ||
    title === 'ID' ||
    (width <= 130 && /ID$/.test(title))
  return {
    key,
    title,
    width,
    align: center ? 'center' : undefined,
    render: (_: unknown, r: Row) => <Mono>{str(r, ...ks)}</Mono>,
  }
}

export function colNum(
  key: string,
  title: string,
  opts: { width?: number; signed?: boolean; keys?: string[] } = {},
): DataColumn<Row> {
  const keys = opts.keys ?? [key]
  return {
    key,
    title,
    width: opts.width ?? 120,
    align: 'right',
    sorter: (a: Row, b: Row) => num(a, ...keys) - num(b, ...keys),
    render: (_: unknown, r: Row) => <Money value={num(r, ...keys)} signed={opts.signed} />,
  }
}

export function colStatus(key = 'status', title = '状态', width = 112): DataColumn<Row> {
  return {
    key,
    title,
    width,
    render: (_: unknown, r: Row) => <StatusChip value={pick(r, key)} />,
  }
}

export function colDate(
  key = 'createdAt',
  title = '创建时间',
  width = 128,
  keys?: string[],
): DataColumn<Row> {
  const ks = keys ?? [key, 'created_at']
  return {
    key,
    title,
    width,
    sorter: (a: Row, b: Row) => String(pick(a, ...ks) ?? '').localeCompare(String(pick(b, ...ks) ?? '')),
    render: (_: unknown, r: Row) => <DateCell value={pick(r, ...ks)} />,
  }
}

export function colThumb(key: string, title = '预览', width = 84): DataColumn<Row> {
  return {
    key,
    title,
    width,
    align: 'center',
    render: (_: unknown, r: Row) => (
      <Thumb
        src={str(r, key, 'url', 'path', 'imageUrl', 'coverUrl', 'iconUrl')}
        mime={str(r, 'mime')}
      />
    ),
  }
}

export function colActions(
  render: (row: Row) => ReactNode,
  width = 160,
): DataColumn<Row> {
  return {
    key: '__actions',
    title: '操作',
    width,
    locked: true,
    render: (_: unknown, r: Row) => <div className="dt__row-actions">{render(r)}</div>,
  }
}
