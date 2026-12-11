import {
  ColumnHeightOutlined,
  CompressOutlined,
  DownloadOutlined,
  ExpandOutlined,
  ReloadOutlined,
  SettingOutlined,
} from '@ant-design/icons'
import { Button, Dropdown, Empty, Pagination, Table, type TableProps } from 'antd'
import type { ColumnType } from 'antd/es/table'
import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
  type UIEvent,
} from 'react'
import { createPortal } from 'react-dom'
import { useIsMobile } from '../hooks/useIsMobile'
import { useThemeStore } from '../theme/themeStore'
import { saveBlob } from '../utils/download'

export type DataColumn<T> = ColumnType<T> & {
  /** 列设置里展示的名称；默认取 title */
  settingLabel?: string
  /** true 时不可在列设置中隐藏 */
  locked?: boolean
  /** CSV 导出取值；不传则按 dataIndex / key 从行数据取原始字段 */
  exportValue?: (row: T) => string
}

export type DataTableProps<T> = {
  columns: Array<DataColumn<T>>
  data: T[]
  rowKey: string | ((row: T, index?: number) => string)
  loading?: boolean
  /** 工具条左侧标题 */
  title?: ReactNode
  /** 工具条中部自定义内容（搜索、筛选） */
  filters?: ReactNode
  /** 工具条右侧自定义动作，排在内置按钮之前 */
  actions?: ReactNode
  onRefresh?: () => void
  emptyText?: string
  pageSize?: number
  /** 批量选择；给出即启用复选框列 */
  selection?: {
    selectedKeys: React.Key[]
    onChange: (keys: React.Key[]) => void
    render: (count: number, keys: React.Key[]) => ReactNode
  }
  onRow?: TableProps<T>['onRow']
  /** 表格最小内容宽度；实际 scrollX = max(此值, 容器宽)，保证铺满不偏左 */
  scrollX?: number
  /** 存列显隐 / 页大小偏好的 key；不传则不持久化 */
  storageKey?: string
  /**
   * page：列表页（全屏/密度/列设置齐全）
   * embedded：抽屉/卡片内嵌（同视觉，精简工具）
   */
  variant?: 'page' | 'embedded'
  /** 关闭工具条「导出 CSV」；默认开启（有数据时） */
  exportable?: boolean
}

const PAGE_SIZES = [20, 50, 100, 200]
const DEFAULT_SCROLL_X = 960

function colKey<T>(c: DataColumn<T>): string {
  return String(c.key ?? c.dataIndex ?? '')
}

function loadHidden(storageKey?: string): string[] {
  if (!storageKey) return []
  try {
    const raw = localStorage.getItem(`ugb-admin-cols:${storageKey}`)
    return raw ? (JSON.parse(raw) as string[]) : []
  } catch {
    return []
  }
}

function loadPageSize(storageKey: string | undefined, fallback: number): number {
  if (!storageKey) return fallback
  try {
    const n = Number(localStorage.getItem(`ugb-admin-ps:${storageKey}`))
    return PAGE_SIZES.includes(n) ? n : fallback
  } catch {
    return fallback
  }
}

function csvEscape(v: unknown): string {
  const s = v == null ? '' : String(v)
  if (/[",\n\r]/.test(s)) return `"${s.replace(/"/g, '""')}"`
  return s
}

function normKey(k: string): string {
  return k.replace(/[^a-zA-Z0-9]/g, '').toLowerCase()
}

/** 兼容 camelCase / PascalCase / snake_case，按候选键取行字段 */
function fieldOf(row: object, ...keys: Array<string | number | undefined | null>): unknown {
  const map = new Map<string, unknown>()
  for (const [k, v] of Object.entries(row as Record<string, unknown>)) {
    const nk = normKey(k)
    if (!map.has(nk) || map.get(nk) == null || map.get(nk) === '') map.set(nk, v)
  }
  for (const k of keys) {
    if (k == null || k === '') continue
    if (typeof k === 'number') {
      const v = (row as Record<number, unknown>)[k]
      if (v != null && v !== '') return v
      continue
    }
    const v = map.get(normKey(String(k)))
    if (v !== undefined && v !== null && v !== '') return v
  }
  return undefined
}

function cellPlain<T extends object>(row: T, c: DataColumn<T>): string {
  if (c.exportValue) return c.exportValue(row)
  const di = c.dataIndex
  if (Array.isArray(di)) {
    let cur: unknown = row
    for (const k of di) {
      if (cur == null || typeof cur !== 'object') {
        cur = undefined
        break
      }
      cur = (cur as Record<string, unknown>)[String(k)]
    }
    if (cur != null && typeof cur !== 'object') return String(cur)
  }
  const v = fieldOf(
    row,
    typeof di === 'string' || typeof di === 'number' ? di : undefined,
    typeof c.key === 'string' || typeof c.key === 'number' ? c.key : undefined,
  )
  if (v == null) return ''
  if (typeof v === 'boolean') return v ? 'true' : 'false'
  if (typeof v === 'object') {
    try {
      return JSON.stringify(v)
    } catch {
      return ''
    }
  }
  return String(v)
}

export function DataTable<T extends object>({
  columns,
  data,
  rowKey,
  loading,
  title,
  filters,
  actions,
  onRefresh,
  emptyText = '暂无数据',
  pageSize: initialPageSize = 50,
  selection,
  onRow,
  scrollX = DEFAULT_SCROLL_X,
  storageKey,
  variant = 'page',
  exportable = true,
}: DataTableProps<T>) {
  const densePref = useThemeStore((s) => s.denseTable)
  const setDense = useThemeStore((s) => s.setDenseTable)
  const mobile = useIsMobile()
  /** 移动端强制紧凑，一屏多看几行 */
  const dense = densePref || mobile
  const embedded = variant === 'embedded'

  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(() => loadPageSize(storageKey, initialPageSize))
  const [fullscreen, setFullscreen] = useState(false)
  const [hidden, setHidden] = useState<string[]>(() => loadHidden(storageKey))
  /** 全屏切换时强制重挂载 Table，清掉 Ant sticky/scroll 残留，避免表头被裁 */
  const [tableEpoch, setTableEpoch] = useState(0)

  const rootRef = useRef<HTMLDivElement>(null)
  const bodyRef = useRef<HTMLDivElement>(null)
  const [scrollY, setScrollY] = useState(embedded ? 220 : 360)
  const [bodyWidth, setBodyWidth] = useState(0)
  const [scrollEdges, setScrollEdges] = useState({ leading: false, trailing: false })

  const syncScrollEdges = useCallback(
    (element: HTMLElement | null) => {
      const maxScrollLeft = element
        ? Math.max(0, element.scrollWidth - element.clientWidth)
        : 0
      const leading = Boolean(mobile && element && element.scrollLeft > 1)
      const trailing = Boolean(
        mobile && element && maxScrollLeft > 1 && element.scrollLeft < maxScrollLeft - 1,
      )
      setScrollEdges((current) =>
        current.leading === leading && current.trailing === trailing
          ? current
          : { leading, trailing },
      )
    },
    [mobile],
  )

  const handleTableScroll = useCallback(
    (event: UIEvent<HTMLDivElement>) => {
      const target = event.target as HTMLElement
      if (target.classList.contains('ant-table-body')) syncScrollEdges(target)
    },
    [syncScrollEdges],
  )

  useEffect(() => {
    setPage(1)
  }, [data])

  useEffect(() => {
    if (!storageKey) return
    localStorage.setItem(`ugb-admin-cols:${storageKey}`, JSON.stringify(hidden))
  }, [hidden, storageKey])

  useEffect(() => {
    if (!storageKey) return
    localStorage.setItem(`ugb-admin-ps:${storageKey}`, String(pageSize))
  }, [pageSize, storageKey])

  const floorY = embedded ? (mobile ? 96 : 120) : mobile ? 120 : 160

  const measure = useCallback(() => {
    const el = bodyRef.current
    if (!el) return
    const header = el.querySelector<HTMLElement>('.ant-table-header')
    const headerH = Math.max(header?.offsetHeight ?? 0, mobile ? 28 : dense ? 36 : 44)
    const inner = el.querySelector<HTMLElement>('.ant-table-body')
    syncScrollEdges(inner)
    // 用表体 clientWidth（已扣竖向滚动条），避免列宽=外壳宽时再挤出横向滚动条
    const w = Math.floor(inner?.clientWidth || el.clientWidth)
    if (w > 0) setBodyWidth((prev) => (Math.abs(prev - w) > 1 ? w : prev))
    const hBar = inner ? Math.max(0, inner.offsetHeight - inner.clientHeight) : 0
    // 严格夹紧：scroll.y 不得超过可视剩余高度，否则 overflow 会裁掉表头
    const available = el.clientHeight - headerH - hBar
    const next = available >= floorY ? available : Math.max(48, available)
    if (next > 0) setScrollY((prev) => (Math.abs(prev - next) > 1 ? next : prev))
  }, [dense, floorY, mobile, syncScrollEdges])

  useLayoutEffect(() => {
    measure()
    const el = bodyRef.current
    if (!el) return
    const ro = new ResizeObserver(() => measure())
    ro.observe(el)
    return () => ro.disconnect()
  }, [measure, tableEpoch, fullscreen])

  useLayoutEffect(() => {
    let cancelled = false
    const run = () => {
      if (!cancelled) measure()
    }
    run()
    const a = requestAnimationFrame(() => {
      run()
      requestAnimationFrame(run)
    })
    const t = window.setTimeout(run, 80)
    const t2 = window.setTimeout(run, 200)
    return () => {
      cancelled = true
      cancelAnimationFrame(a)
      window.clearTimeout(t)
      window.clearTimeout(t2)
    }
  }, [measure, data.length, dense, fullscreen, pageSize, tableEpoch, hidden])

  useEffect(() => {
    if (!fullscreen) return
    const prev = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') exitFullscreen()
    }
    window.addEventListener('keydown', onKey)
    return () => {
      document.body.style.overflow = prev
      window.removeEventListener('keydown', onKey)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [fullscreen])

  const exitFullscreen = useCallback(() => {
    setScrollY(floorY)
    setTableEpoch((n) => n + 1)
    setFullscreen(false)
  }, [floorY])

  const enterFullscreen = useCallback(() => {
    setScrollY(floorY)
    setTableEpoch((n) => n + 1)
    setFullscreen(true)
  }, [floorY])

  const toggleFullscreen = useCallback(() => {
    if (fullscreen) exitFullscreen()
    else enterFullscreen()
  }, [fullscreen, exitFullscreen, enterFullscreen])

  const visibleColumns = useMemo(() => {
    const cols = columns.filter((c) => !hidden.includes(colKey(c)))
    if (bodyWidth <= 0) return cols
    const selectionW = selection ? (mobile ? 44 : 48) : 0
    // 移动端减少列宽但保留可读性；剩余列通过原生横向滚动查看
    const minScroll = mobile ? Math.min(scrollX, Math.round(scrollX * 0.78)) : scrollX
    const target = Math.max(minScroll, bodyWidth) - selectionW
    const scale = mobile ? 0.82 : 1
    // 无 width 的列给缺省宽，再按比例把余量摊到所有非固定列 → 端正铺满，不偏左
    const base = cols.map((c) => {
      const raw =
        typeof c.width === 'number'
          ? Number(c.width)
          : c.key === '__actions' || c.fixed === 'right'
            ? 160
            : c.fixed === 'left'
              ? 100
              : 140
      const floored =
        c.key === '__actions' || c.fixed === 'right'
          ? Math.max(mobile ? 112 : 88, Math.round(raw * (mobile ? 0.76 : 1)))
          : c.fixed === 'left'
            ? Math.max(mobile ? 72 : 56, Math.round(raw * scale))
            : Math.max(mobile ? 80 : 64, Math.round(raw * scale))
      return { ...c, width: floored }
    })
    const sum = base.reduce((s, c) => s + Number(c.width), 0)
    if (sum >= target) return base
    const stretchIdx = base
      .map((c, i) => ({ c, i }))
      .filter(({ c }) => !c.fixed)
    const stretchSum = stretchIdx.reduce((s, { c }) => s + Number(c.width), 0)
    if (stretchSum <= 0 || stretchIdx.length === 0) return base
    const extra = target - sum
    let allocated = 0
    return base.map((c, i) => {
      if (c.fixed) return c
      const last = stretchIdx[stretchIdx.length - 1]?.i === i
      const share = last
        ? extra - allocated
        : Math.floor((Number(c.width) / stretchSum) * extra)
      if (!last) allocated += share
      return { ...c, width: Number(c.width) + share }
    })
  }, [columns, hidden, bodyWidth, scrollX, selection, mobile])

  const pageData = useMemo(
    () => data.slice((page - 1) * pageSize, page * pageSize),
    [data, page, pageSize],
  )

  const columnsScrollX = useMemo(
    () => visibleColumns.reduce((s, c) => s + (typeof c.width === 'number' ? c.width : 120), 0),
    [visibleColumns],
  )
  const effectiveScrollX = Math.max(
    mobile ? columnsScrollX + (selection ? 44 : 0) : scrollX,
    bodyWidth || 0,
    1,
  )

  const columnMenu = useMemo(
    () => ({
      items: [
        ...columns.map((c) => {
          const key = colKey(c)
          return {
            key,
            disabled: c.locked,
            label: (
              <span style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                <input
                  type="checkbox"
                  readOnly
                  checked={!hidden.includes(key)}
                  style={{ accentColor: 'var(--md-sys-color-primary)' }}
                />
                {c.settingLabel ?? (typeof c.title === 'string' ? c.title : key)}
              </span>
            ),
          }
        }),
        { type: 'divider' as const },
        { key: '__show_all', label: '显示全部列' },
        { key: '__reset', label: '重置列设置' },
      ],
      onClick: ({ key }: { key: string }) => {
        if (key === '__show_all') {
          setHidden([])
          return
        }
        if (key === '__reset') {
          setHidden([])
          return
        }
        setHidden((prev) => (prev.includes(key) ? prev.filter((k) => k !== key) : [...prev, key]))
      },
    }),
    [columns, hidden],
  )

  const exportCsv = useCallback(() => {
    const cols = visibleColumns.filter((c) => colKey(c) !== '__actions')
    const header = cols
      .map((c) => csvEscape(c.settingLabel ?? (typeof c.title === 'string' ? c.title : colKey(c))))
      .join(',')
    const lines = data.map((row) => cols.map((c) => csvEscape(cellPlain(row, c))).join(','))
    const bom = '\uFEFF'
    const blob = new Blob([bom + [header, ...lines].join('\n')], {
      type: 'text/csv;charset=utf-8',
    })
    saveBlob(blob, `${storageKey || 'export'}-${new Date().toISOString().slice(0, 10)}.csv`)
  }, [visibleColumns, data, storageKey])

  const start = data.length === 0 ? 0 : (page - 1) * pageSize + 1
  const end = Math.min(page * pageSize, data.length)

  const shell = (
    <div
      ref={rootRef}
      className={`dt${dense ? ' dt--compact' : ''}${mobile ? ' dt--mobile' : ''}${
        fullscreen ? ' dt--fullscreen' : ''
      }${embedded && !fullscreen ? ' dt--embedded' : ''}`}
    >
      <div className="dt__toolbar">
        {title ? (
          <div className="dt__toolbar-title">
            {title}
            <span className="dt__count">{data.length}</span>
          </div>
        ) : null}
        {filters ? <div className="dt__filters">{filters}</div> : null}
        <div className="dt__tools" role="toolbar" aria-label="表格工具">
          {actions}
          {exportable && data.length > 0 ? (
            <Button
              type="text"
              shape="circle"
              className="dt__tool-btn"
              icon={<DownloadOutlined />}
              onClick={exportCsv}
              title="导出 CSV（当前筛选结果）"
              aria-label="导出 CSV"
            />
          ) : null}
          {onRefresh ? (
            <Button
              type="text"
              shape="circle"
              className="dt__tool-btn"
              icon={<ReloadOutlined />}
              onClick={onRefresh}
              title="刷新"
              aria-label="刷新"
            />
          ) : null}
          <Button
            type="text"
            shape="circle"
            className="dt__tool-btn dt__action--desktop-only"
            icon={<ColumnHeightOutlined />}
            onClick={() => setDense(!dense)}
            title={dense ? '舒适行高' : '紧凑行高'}
            aria-label={dense ? '舒适行高' : '紧凑行高'}
          />
          <Dropdown menu={columnMenu} trigger={['click']} placement="bottomRight">
            <Button
              type="text"
              shape="circle"
              className="dt__tool-btn"
              icon={<SettingOutlined />}
              title="列设置"
              aria-label="列设置"
            />
          </Dropdown>
          {!embedded || fullscreen ? (
            <Button
              type="text"
              shape="circle"
              className="dt__tool-btn"
              icon={fullscreen ? <CompressOutlined /> : <ExpandOutlined />}
              onClick={toggleFullscreen}
              title={fullscreen ? '退出全屏（Esc）' : '全屏'}
              aria-label={fullscreen ? '退出全屏' : '全屏'}
            />
          ) : null}
        </div>
      </div>

      {selection && selection.selectedKeys.length > 0 ? (
        <div className="dt__bulk">
          <span>
            已选 <b>{selection.selectedKeys.length}</b> 项
          </span>
          {selection.render(selection.selectedKeys.length, selection.selectedKeys)}
          <Button type="text" size="small" onClick={() => selection.onChange([])}>
            取消选择
          </Button>
        </div>
      ) : null}

      <div
        className={`dt__body${scrollEdges.leading ? ' dt__body--more-left' : ''}${
          scrollEdges.trailing ? ' dt__body--more-right' : ''
        }`}
        ref={bodyRef}
        onScrollCapture={handleTableScroll}
      >
        <Table<T>
          key={`dt-${tableEpoch}-${dense ? 'c' : 'n'}`}
          columns={visibleColumns}
          dataSource={pageData}
          rowKey={rowKey}
          loading={loading}
          size={dense ? 'small' : 'middle'}
          pagination={false}
          showSorterTooltip={false}
          tableLayout="fixed"
          scroll={{ y: scrollY, x: effectiveScrollX }}
          onRow={onRow}
          rowSelection={
            selection
              ? {
                  selectedRowKeys: selection.selectedKeys,
                  onChange: selection.onChange,
                  columnWidth: mobile ? 44 : 48,
                  preserveSelectedRowKeys: true,
                }
              : undefined
          }
          locale={{
            emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={emptyText} />,
          }}
        />
      </div>

      <div className="dt__foot">
        <span className="dt__foot-info">
          {data.length > 0 ? `第 ${start}–${end} 条 / 共 ${data.length} 条` : '共 0 条'}
        </span>
        <div className="dt__foot-pager">
          <Pagination
            size="small"
            simple={mobile}
            current={page}
            pageSize={pageSize}
            total={data.length}
            showSizeChanger={!mobile}
            showQuickJumper={!mobile && data.length > pageSize}
            pageSizeOptions={PAGE_SIZES}
            onChange={(p, ps) => {
              setPage(p)
              setPageSize(ps)
            }}
          />
        </div>
      </div>
    </div>
  )

  if (!fullscreen) return shell

  return createPortal(
    <>
      <div className="dt__scrim" onClick={exitFullscreen} />
      {shell}
    </>,
    document.body,
  )
}
