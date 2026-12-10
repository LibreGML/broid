import { useState } from 'react'
import { api } from '../../api/admin'
import type { Row } from '../../api/http'
import { fen, num, str } from '../../components/cells'
import { MoneyActionDialog, MoneyActionTrigger } from './MoneyActionDialog'

/**
 * 财务「关单」按钮（#73）：POST /finance/orders/:orderNo/close 已加 moneyGate，
 * 必须带二次校验。原先是 ctx.confirmRun 的普通确认弹窗（不带校验，必然 403），
 * 这里换成统一资金弹窗：关单会作废待支付订单，属于资金侧不可逆操作。
 */
export function CloseOrderButton({ row, onDone }: { row: Row; onDone?: () => void }) {
  const [open, setOpen] = useState(false)
  const orderNo = str(row, 'orderNo') || str(row, 'id')
  const amount = fen(num(row, 'amountFen'))

  return (
    <>
      <MoneyActionTrigger label="关单" danger onClick={() => setOpen(true)} />
      <MoneyActionDialog
        open={open}
        title={`人工关闭订单 · ${orderNo}`}
        okText="关闭订单"
        danger
        successText="订单已关闭"
        intro={
          <>
            订单 <b>{orderNo}</b>（{amount}）将被关闭，用户需<b>重新下单</b>；
            关单后不可恢复，并写入审计。
          </>
        }
        reauthHint="关单属于资金侧操作，需服务端二次校验"
        onCancel={() => setOpen(false)}
        onSubmit={(reauth) => api.closeOrder(orderNo, reauth)}
        onDone={onDone}
      />
    </>
  )
}
