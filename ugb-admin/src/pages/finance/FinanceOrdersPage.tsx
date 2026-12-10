import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Button, Input, Select } from 'antd'
import { useMemo, useState } from 'react'
import { api } from '../../api/admin'
import type { Row } from '../../api/http'
import type { RefundStateFilter } from '../../api/types'
import { colDate, colMono, colStatus, colText, fen, num, str } from '../../components/cells'
import { DataTable, type DataColumn } from '../../components/DataTable'
import { Chip, PageHeader } from '../../components/ui'
import { usePerm } from '../../stores/auth'
import { CloseOrderButton } from './CloseOrderButton'
import { MarkRefundedButton, colRefundState } from './ordersRefund'
import { REFUND_STATE_OPTIONS, refundStateOf } from './refundState'
import './money-action.css'

const STATUS_OPTIONS = [
  { label: '待支付 CREATED', value: 'CREATED' },
  { label: '已支付 PAID', value: 'PAID' },
  { label: '已关闭 CLOSED', value: 'CLOSED' },
]

const moneyColumn: DataColumn<Row> = {
  key: 'amountFen',
  title: '金额',
  width: 120,
  align: 'right',
  sorter: (a: Row, b: Row) => num(a, 'amountFen') - num(b, 'amountFen'),
  render: (_: unknown, r: Row) => <span className="dt__money">{fen(num(r, 'amountFen'))}</span>,
}

/**
 * 财务订单页（#72）—— 从声明式注册表升级为独立页面。
 *
 * 为什么不能继续用 ResourcePage：它只透传 q/userId/shopId/status 四个筛选，
 * 「待退款」必须作为服务端参数 refundState=REFUND_REQUIRED 随筛选重新请求，
 * 且行操作要带二次校验弹窗，这两件事都超出声明式定义的能力。
 *
 * 依赖后端：GET /finance/orders 返回 refundState（REFUND_REQUIRED / REFUNDED），
 * 并支持 refundState=REFUND_REQUIRED 过滤；POST .../refund-mark 标记已退款。
 */
export default function FinanceOrdersPage() {
  const qc = useQueryClient()
  const [userId, setUserId] = useState('')
  const [status, setStatus] = useState<string | undefined>()
  const [refundState, setRefundState] = useState<RefundStateFilter>('')
  // 关单/标记退款都要求 finance：没有该权限时连按钮都不该出现
  const canAct = usePerm('finance')

  const params = useMemo(
    () => ({
      refundState,
      userId: userId || undefined,
      status,
      limit: 200,
    }),
    [refundState, userId, status],
  )

  const { data, isFetching } = useQuery({
    queryKey: ['finance-orders', params],
    queryFn: () => api.financeOrders(params),
    staleTime: 15_000,
  })

  const rows = useMemo(() => data ?? [], [data])
  const refresh = () => void qc.invalidateQueries({ queryKey: ['finance-orders'] })
  // 当前窗口里的待退款数：筛选到「待退款」时即为全部命中。
  // 这只是窗口计数（服务端只支持 limit，不返回总数），不冒充全站总量。
  const pendingInWindow = rows.filter((r) => refundStateOf(r) === 'REFUND_REQUIRED').length

  const columns = useMemo<Array<DataColumn<Row>>>(() => {
    const base: Array<DataColumn<Row>> = [
      colMono('orderNo', '订单号', 210),
      colMono('userId', '用户 ID', 104),
      colText('productKind', '类型', { width: 110 }),
      moneyColumn,
      colStatus(),
      colRefundState,
      colText('refundNo', '退款流水号', { width: 190 }),
      colText('channel', '渠道', { width: 110 }),
      colDate('refundedAt', '退款时间'),
      colDate(),
    ]
    if (!canAct) return base
    return [
      ...base,
      {
        key: '__actions',
        title: '操作',
        width: 190,
        locked: true,
        render: (_: unknown, r: Row) => {
          // 待退款优先走「标记已退款」：此时再给「关单」会让人误以为可以二选一
          if (refundStateOf(r) === 'REFUND_REQUIRED') {
            return (
              <div className="dt__row-actions">
                <MarkRefundedButton row={r} onDone={refresh} />
              </div>
            )
          }
          if (str(r, 'status') !== 'CREATED') return null
          return (
            <div className="dt__row-actions">
              <CloseOrderButton row={r} onDone={refresh} />
            </div>
          )
        },
      },
    ]
    // refresh 只做 invalidate，identity 变化不影响列定义
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [canAct])

  const pickingPending = refundState === 'REFUND_REQUIRED'

  return (
    <div className="page page--fill">
      <PageHeader
        title="充值 / VIP 现金单"
        description="已支付金额不可修改；冲正请走调账。待退款必须处理完并登记退款流水号，否则对账不了渠道回单。"
        actions={
          <div style={{ display: 'flex', gap: 'var(--gap-inline)', alignItems: 'center' }}>
            <Chip tone={pendingInWindow > 0 ? 'warning' : 'neutral'}>
              本页待退款 {pendingInWindow}
            </Chip>
            <Chip tone={canAct ? 'success' : 'neutral'}>{canAct ? '可处理' : '只读'}</Chip>
          </div>
        }
      />

      <DataTable<Row>
        columns={columns}
        data={rows}
        rowKey={(r) => str(r, 'orderNo') || str(r, 'id')}
        loading={isFetching}
        storageKey="finance/orders"
        scrollX={1500}
        onRefresh={refresh}
        emptyText={pickingPending ? '当前没有待退款订单' : '暂无订单'}
        filters={
          <>
            <Input
              allowClear
              placeholder="用户 ID"
              className="dt__control-userid"
              value={userId}
              onChange={(e) => setUserId(e.target.value.replace(/\D/g, ''))}
            />
            <Select
              allowClear
              placeholder="订单状态"
              className="dt__control-status"
              value={status}
              onChange={(v: string | undefined) => setStatus(v)}
              options={STATUS_OPTIONS}
            />
            <Select
              allowClear
              placeholder="退款状态"
              className="dt__control-status"
              value={refundState || undefined}
              onChange={(v: string | undefined) =>
                setRefundState((v ?? '') as RefundStateFilter)
              }
              options={REFUND_STATE_OPTIONS}
            />
            {/* 快捷筛选：与上面的 Select 同一套壳，但一键切到「只看待退款」 */}
            <Button
              className={`refund-quick${pickingPending ? ' refund-quick--on' : ''}`}
              onClick={() => setRefundState(pickingPending ? '' : 'REFUND_REQUIRED')}
            >
              {pickingPending ? '只看待退款 · 已开' : '只看待退款'}
            </Button>
          </>
        }
      />
    </div>
  )
}
