import { Form, Input } from 'antd'
import { ExclamationCircleFilled } from '@ant-design/icons'
import { useState } from 'react'
import { api } from '../../api/admin'
import type { Row } from '../../api/http'
import { fen, num, str } from '../../components/cells'
import type { DataColumn } from '../../components/DataTable'
import { Chip } from '../../components/ui'
import { MoneyActionDialog, MoneyActionTrigger } from './MoneyActionDialog'
import { refundStateOf } from './refundState'

/**
 * 「退款状态」列。
 * - REFUND_REQUIRED → 醒目「待退款」（警示色实底描边，扫列表第一眼就能挑出来）
 * - REFUNDED → 安静的「已退款」
 * - 空 → 「—」，不臆造状态（后端未落地该字段时整列都是 —）
 */
export const colRefundState: DataColumn<Row> = {
  key: 'refundState',
  title: '退款状态',
  width: 124,
  align: 'center',
  render: (_: unknown, r: Row) => {
    const state = refundStateOf(r)
    if (state === 'REFUND_REQUIRED') {
      return (
        <span className="refund-state refund-state--alert">
          <ExclamationCircleFilled aria-hidden /> 待退款
        </span>
      )
    }
    // 已退款是「处理完」的安静态：直接复用通用 Chip，不再抢视线
    if (state === 'REFUNDED') return <Chip tone="info">已退款</Chip>
    return <span className="text-variant">—</span>
  },
}

/**
 * 「标记已退款」弹窗（#72）。
 *
 * 依赖后端：POST /finance/orders/:orderNo/refund-mark（必填 refundNo）。
 * 资金操作必须二次校验，所以复用 MoneyActionDialog：
 * - 退款流水号必填（与微信/银行回单对账，不能拿订单号糊过去）
 * - 失败按 403 的三种 code 分开提示，并清空动态码
 */
export function MarkRefundedButton({
  row,
  onDone,
}: {
  row: Row
  onDone?: () => void
}) {
  const [open, setOpen] = useState(false)
  const [refundNo, setRefundNo] = useState('')
  const orderNo = str(row, 'orderNo') || str(row, 'id')
  const amount = fen(num(row, 'amountFen'))
  const trimmed = refundNo.trim()

  return (
    <>
      <MoneyActionTrigger
        label="标记已退款"
        danger
        onClick={() => {
          setRefundNo('')
          setOpen(true)
        }}
      />
      <MoneyActionDialog
        open={open}
        title={`标记已退款 · ${orderNo}`}
        okText="确认已退款"
        danger
        successText="已标记退款"
        intro={
          <>
            订单 <b>{orderNo}</b> 金额 <b>{amount}</b>。
            确认款项已<b>原路退回</b>后再标记；标记后列表显示「已退款」并写入审计，
            <b>不可撤销</b>。
          </>
        }
        fields={
          <Form.Item
            label="退款流水号"
            required
            extra="微信/银行退款单号，用于与渠道回单对账；不可重复使用"
          >
            <Input
              value={refundNo}
              onChange={(e) => setRefundNo(e.target.value)}
              placeholder="如 4200001234567890123456"
              maxLength={64}
              autoComplete="off"
              allowClear
            />
          </Form.Item>
        }
        fieldsReady={trimmed.length > 0}
        fieldsHint="请填写退款流水号（渠道退款单号），否则无法与回单对账"
        reauthHint="退款属于资金操作，每次都要输入动态码/密码由服务端复核"
        onCancel={() => setOpen(false)}
        onSubmit={(reauth) => api.markOrderRefunded(orderNo, trimmed, reauth)}
        onDone={onDone}
      />
    </>
  )
}
