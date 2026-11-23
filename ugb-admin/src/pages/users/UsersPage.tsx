import { StopOutlined, UnlockOutlined } from '@ant-design/icons'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { App, Button, Input, Select, Tooltip } from 'antd'
import { useMemo, useState } from 'react'
import { api } from '../../api/admin'
import { ApiError, type Row } from '../../api/http'
import { DataTable, type DataColumn } from '../../components/DataTable'
import { Money, str } from '../../components/cells'
import { Chip, PageHeader } from '../../components/ui'
import { usePerm } from '../../stores/auth'
import { BalanceEditCell } from './BalanceEditCell'
import { UserDrawer } from './UserDrawer'

type StatusFilter = 'all' | 'active' | 'banned' | 'muted'

export default function UsersPage() {
  const { message, modal } = App.useApp()
  const qc = useQueryClient()
  const [q, setQ] = useState('')
  const [statusFilter, setStatusFilter] = useState<StatusFilter>('all')
  const [openId, setOpenId] = useState<string | null>(null)
  // 封禁/解封走 write；余额单元格调账要求 finance（与后端 requirePerm 一致）
  const canWrite = usePerm('write')
  const canFinance = usePerm('finance')

  const { data, isFetching } = useQuery({
    queryKey: ['resource', '/users', { q }],
    queryFn: () => api.users({ q: q || undefined, limit: 100 }),
    staleTime: 15_000,
  })

  const refresh = () => void qc.invalidateQueries({ queryKey: ['resource', '/users'] })

  const unban = useMutation({
    mutationFn: (id: string) => api.unbanUser(id),
    onSuccess: () => {
      message.success('已解除封禁')
      refresh()
    },
    onError: (e) => message.error(e instanceof ApiError ? e.message : '操作失败'),
  })

  const ban = useMutation({
    mutationFn: ({ id, reason }: { id: string; reason: string }) => api.banUser(id, reason),
    onSuccess: () => {
      message.success('已封禁')
      refresh()
    },
    onError: (e) => message.error(e instanceof ApiError ? e.message : '操作失败'),
  })

  const rows = useMemo(() => {
    const all = (data ?? []) as unknown as Row[]
    const now = Date.now()
    switch (statusFilter) {
      case 'active':
        return all.filter((u) => str(u, 'status') === 'ACTIVE')
      case 'banned':
        return all.filter((u) => str(u, 'status') !== 'ACTIVE')
      case 'muted':
        return all.filter((u) => {
          const m = str(u, 'mutedUntil')
          return !!m && new Date(m).getTime() > now
        })
      default:
        return all
    }
  }, [data, statusFilter])

  const confirmBan = (row: Row) => {
    const id = str(row, 'id')
    let reason = ''
    modal.confirm({
      title: `封禁用户 ${id}`,
      content: (
        <div>
          <p className="text-variant" style={{ marginBottom: 12 }}>
            封禁后 {str(row, 'nickname') || id} 将无法登录。操作写入不可删除的审计日志。
          </p>
          <Input.TextArea
            rows={3}
            placeholder="封禁原因（必填）"
            onChange={(e) => {
              reason = e.target.value
            }}
          />
        </div>
      ),
      okText: '确认封禁',
      okButtonProps: { danger: true },
      cancelText: '取消',
      onOk: () => {
        if (!reason.trim()) return Promise.reject(new Error('请填写封禁原因'))
        return ban.mutateAsync({ id, reason: reason.trim() })
      },
    })
  }

  const columns: Array<DataColumn<Row>> = useMemo(
    () => [
      {
        key: 'id',
        title: 'ID',
        width: 92,
        align: 'center',
        fixed: 'left',
        locked: true,
        render: (_, r) => <span className="dt__id">{str(r, 'id')}</span>,
      },
      {
        key: 'nickname',
        title: '昵称',
        width: 180,
        render: (_, r) => (
          <Button
            type="link"
            style={{ padding: 0, height: 'auto', fontWeight: 500 }}
            onClick={() => setOpenId(str(r, 'id'))}
          >
            {str(r, 'nickname') || '（未设置）'}
          </Button>
        ),
      },
      {
        key: 'phone',
        title: '手机号',
        width: 140,
        render: (_, r) => <span className="num">{str(r, 'phone') || '—'}</span>,
      },
      {
        key: 'status',
        title: '状态',
        width: 150,
        exportValue: (r) => {
          const banned = str(r, 'status') !== 'ACTIVE'
          const mutedUntil = str(r, 'mutedUntil')
          const muted = !!mutedUntil && new Date(mutedUntil).getTime() > Date.now()
          if (banned) return muted ? '已封禁;禁言中' : '已封禁'
          return muted ? '正常;禁言中' : '正常'
        },
        render: (_, r) => {
          const banned = str(r, 'status') !== 'ACTIVE'
          const mutedUntil = str(r, 'mutedUntil')
          const muted = !!mutedUntil && new Date(mutedUntil).getTime() > Date.now()
          return (
            <span style={{ display: 'inline-flex', gap: 6 }}>
              {banned ? <Chip tone="error">已封禁</Chip> : <Chip tone="success">正常</Chip>}
              {muted ? <Chip tone="warning">禁言中</Chip> : null}
            </span>
          )
        },
      },
      { key: 'city', title: '城市', width: 110, render: (_, r) => str(r, 'city') || '—' },
      {
        key: 'balanceWelfare',
        title: '福利 U 币',
        width: 140,
        align: 'right',
        sorter: (a, b) => Number(a.balanceWelfare ?? 0) - Number(b.balanceWelfare ?? 0),
        render: (_, r) =>
          canFinance ? (
            <BalanceEditCell
              row={r}
              pool="welfare"
              value={Number(r.balanceWelfare ?? 0)}
              onSaved={refresh}
            />
          ) : (
            <Money value={Number(r.balanceWelfare ?? 0)} />
          ),
      },
      {
        key: 'balancePaid',
        title: '充值 U 币',
        width: 140,
        align: 'right',
        sorter: (a, b) => Number(a.balancePaid ?? 0) - Number(b.balancePaid ?? 0),
        render: (_, r) =>
          canFinance ? (
            <BalanceEditCell
              row={r}
              pool="paid"
              value={Number(r.balancePaid ?? 0)}
              onSaved={refresh}
            />
          ) : (
            <Money value={Number(r.balancePaid ?? 0)} />
          ),
      },
      {
        key: 'banReason',
        title: '封禁原因',
        width: 160,
        render: (_, r) => <span className="dt__ellipsis">{str(r, 'banReason') || '—'}</span>,
      },
      {
        key: '__actions',
        title: '操作',
        width: 168,
        locked: true,
        render: (_, r) => {
          const banned = str(r, 'status') !== 'ACTIVE'
          return (
            <div className="dt__row-actions">
              <Button size="small" type="text" onClick={() => setOpenId(str(r, 'id'))}>
                详情
              </Button>
              {!canWrite ? null : banned ? (
                <Tooltip title="解除封禁">
                  <Button
                    size="small"
                    type="text"
                    icon={<UnlockOutlined />}
                    onClick={() => unban.mutate(str(r, 'id'))}
                  />
                </Tooltip>
              ) : (
                <Tooltip title="封禁">
                  <Button
                    size="small"
                    type="text"
                    danger
                    icon={<StopOutlined />}
                    onClick={() => confirmBan(r)}
                  />
                </Tooltip>
              )}
            </div>
          )
        },
      },
    ],
    // confirmBan / refresh 闭包随 render；列结构稳定即可
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [unban, canWrite, canFinance],
  )

  return (
    <div className="page page--fill">
      <PageHeader
        title="用户档案"
        description="点按或双击福利/充值 U 币可调账（需操作密码）；封禁、禁言与会话吊销均记审计"
      />
      <DataTable
        columns={columns}
        data={rows}
        rowKey="id"
        loading={isFetching}
        storageKey="users"
        scrollX={1180}
        onRefresh={refresh}
        filters={
          <>
            <Input.Search
              allowClear
              placeholder="手机号 / 昵称 / 用户 ID"
              className="dt__control-search"
              style={{ width: 260 }}
              onSearch={setQ}
              onChange={(e) => {
                if (!e.target.value) setQ('')
              }}
            />
            <Select
              value={statusFilter}
              onChange={setStatusFilter}
              className="dt__control-status"
              options={[
                { label: '全部状态', value: 'all' },
                { label: '正常', value: 'active' },
                { label: '已封禁', value: 'banned' },
                { label: '禁言中', value: 'muted' },
              ]}
            />
          </>
        }
      />
      <UserDrawer userId={openId} onClose={() => setOpenId(null)} />
    </div>
  )
}
