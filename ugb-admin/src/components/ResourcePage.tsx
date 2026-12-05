import { useQuery, useQueryClient } from '@tanstack/react-query'
import { App, Input, Select } from 'antd'
import { useMemo, useState, type ReactNode } from 'react'
import { list, type ListParams } from '../api/admin'
import { ApiError, type Row } from '../api/http'
import { pick, rowKeyOf } from './cells'
import { DataTable, type DataColumn } from './DataTable'
import { PageHeader, TodoNote } from './ui'
import { usePermissions, type AdminPerm } from '../stores/auth'

export type ResourceDef = {
  /** 路由路径（相对 basename），如 `finance/ledgers` */
  path: string
  title: string
  description?: string
  /** 管理 API 路径，如 `/finance/ledgers` */
  endpoint: string
  columns: Array<DataColumn<Row>>
  rowKey?: string | ((row: Row, index?: number) => string)
  /** 拉取窗口大小（服务端只支持 limit） */
  limit?: number
  /** 展示关键词搜索框（走服务端 q） */
  searchable?: boolean
  /** 展示 userId 过滤（走服务端 userId） */
  userFilter?: boolean
  /** 展示店铺 ID 过滤（走服务端 shopId） */
  shopFilter?: boolean
  /** 展示状态下拉（走服务端 status） */
  statusOptions?: Array<{ label: string; value: string }>
  /** 表格最小宽度 */
  scrollX?: number
  /** 仅本地过滤用的列（无服务端 q 时的兜底） */
  localSearchKeys?: string[]
  /**
   * 行内操作列 / 工具条动作所需权限点（缺省 `write`，与后端写接口 requirePerm 一致）。
   * 无该权限时整列/工具条隐藏；同一行内混合权限的按钮用 `ctx.can()` 自行细分。
   */
  actionPerm?: AdminPerm
  /** 行内操作列 */
  actions?: (row: Row, ctx: ResourceCtx) => ReactNode
  /** 工具条右侧额外动作 */
  toolbar?: (ctx: ResourceCtx) => ReactNode
  /** 页面顶部提示（能力缺口说明） */
  note?: ReactNode
}

export type ResourceCtx = {
  refresh: () => void
  /** 当前账号是否具备某权限点（展示层；最终以后端 403 为准） */
  can: (perm?: AdminPerm) => boolean
  rows: Row[]
  /** 执行一次写操作：成功提示 + 失败提示 + 自动刷新列表 */
  /**
   * 执行一次写操作；成功返回 true，失败返回 false（已弹错误提示）。
   * 弹窗据此决定是否关闭：失败时保持打开并保留输入（#57）。
   */
  run: (fn: () => Promise<unknown>, successText?: string) => Promise<boolean>
  /** 危险操作二次确认；文案须含对象标识 */
  confirmRun: (opts: {
    title: string
    content?: ReactNode
    okText?: string
    danger?: boolean
    fn: () => Promise<unknown>
  }) => void
}

export function useResourceRows(endpoint: string, params: ListParams) {
  return useQuery({
    queryKey: ['resource', endpoint, params],
    queryFn: () => list(endpoint, params),
    staleTime: 15_000,
  })
}

export function ResourcePage({ def }: { def: ResourceDef }) {
  const qc = useQueryClient()
  const { message, modal } = App.useApp()
  const [q, setQ] = useState('')
  const [userId, setUserId] = useState('')
  const [shopId, setShopId] = useState('')
  const [status, setStatus] = useState<string | undefined>()
  const can = usePermissions()
  const canAct = can(def.actionPerm ?? 'write')

  const params: ListParams = useMemo(
    () => ({
      limit: def.limit ?? 200,
      q: def.searchable ? q || undefined : undefined,
      userId: def.userFilter ? userId || undefined : undefined,
      shopId: def.shopFilter ? shopId || undefined : undefined,
      status: def.statusOptions ? status : undefined,
    }),
    [def.limit, def.searchable, def.userFilter, def.shopFilter, def.statusOptions, q, userId, shopId, status],
  )

  const { data, isFetching } = useResourceRows(def.endpoint, params)
  const rows = useMemo(() => data ?? [], [data])

  // 服务端不支持 q 的资源，用本地列过滤兜底，保证每页都能检索
  const filtered = useMemo(() => {
    if (def.searchable || !def.localSearchKeys?.length) return rows
    const needle = q.trim().toLowerCase()
    if (!needle) return rows
    return rows.filter((r) =>
      def.localSearchKeys!.some((k) => String(pick(r, k) ?? '').toLowerCase().includes(needle)),
    )
  }, [rows, q, def.searchable, def.localSearchKeys])

  const refresh = () => {
    void qc.invalidateQueries({ queryKey: ['resource', def.endpoint] })
  }

  const run: ResourceCtx['run'] = async (fn, successText = '操作成功') => {
    try {
      await fn()
      message.success(successText)
      refresh()
      return true
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '操作失败')
      return false
    }
  }

  const confirmRun: ResourceCtx['confirmRun'] = ({ title, content, okText, danger, fn }) => {
    modal.confirm({
      title,
      content,
      okText: okText ?? '确认',
      cancelText: '取消',
      okButtonProps: danger ? { danger: true } : undefined,
      // Modal 的 onOk 只接受 void/Promise<void>：这里不把 bool 直接返回。
      onOk: async () => {
        await run(fn)
      },
    })
  }

  const ctx: ResourceCtx = { refresh, can, rows: filtered, run, confirmRun }

  const columns = useMemo(() => {
    if (!def.actions || !canAct) return def.columns
    return [
      ...def.columns,
      {
        key: '__actions',
        title: '操作',
        width: 170,
        locked: true,
        render: (_: unknown, r: Row) => <div className="dt__row-actions">{def.actions!(r, ctx)}</div>,
      },
    ]
    // ctx 每次渲染都是新对象，但其成员稳定，这里按 rows 身份重算即可
  }, [def, filtered, canAct])

  const showSearch = def.searchable || !!def.localSearchKeys?.length

  return (
    <div className="page page--fill">
      <PageHeader title={def.title} description={def.description} />
      {def.note ? <TodoNote>{def.note}</TodoNote> : null}
      <DataTable
        columns={columns}
        data={filtered}
        rowKey={def.rowKey ?? ((row: Row) => rowKeyOf(row, filtered.indexOf(row)))}
        loading={isFetching}
        storageKey={def.path}
        scrollX={def.scrollX}
        onRefresh={refresh}
        filters={
          <>
            {showSearch ? (
              <Input.Search
                allowClear
                placeholder="搜索"
                className="dt__control-search"
                onSearch={setQ}
                onChange={(e) => {
                  if (!e.target.value) setQ('')
                }}
              />
            ) : null}
            {def.userFilter ? (
              <Input
                allowClear
                placeholder="用户 ID"
                className="dt__control-userid"
                value={userId}
                onChange={(e) => setUserId(e.target.value.replace(/\D/g, ''))}
              />
            ) : null}
            {def.shopFilter ? (
              <Input
                allowClear
                placeholder="店铺 ID"
                className="dt__control-userid"
                value={shopId}
                onChange={(e) => setShopId(e.target.value.replace(/\D/g, ''))}
              />
            ) : null}
            {def.statusOptions ? (
              <Select
                allowClear
                placeholder="状态"
                className="dt__control-status"
                value={status}
                onChange={setStatus}
                options={def.statusOptions}
              />
            ) : null}
          </>
        }
        actions={canAct ? def.toolbar?.(ctx) : undefined}
      />
    </div>
  )
}
