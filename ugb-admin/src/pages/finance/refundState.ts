import type { Row } from '../../api/http'
import type { RefundState } from '../../api/types'
import { str } from '../../components/cells'

/**
 * 财务订单的退款状态（#72，依赖后端新增字段 `refundState`）。
 * 单独放 .ts：这些是纯常量/纯函数，不跟组件混在一个文件里，
 * 既避免 fast-refresh 失效，也方便订单页与列定义共用。
 *
 * 类型直接复用 api/types 的 RefundState，避免两处定义日后漂移。
 */
export type RefundStateValue = '' | RefundState

/** 筛选下拉项：正常单不占位，只给需要处理的两态 */
export const REFUND_STATE_OPTIONS: Array<{ label: string; value: 'REFUND_REQUIRED' | 'REFUNDED' }> = [
  { label: '待退款', value: 'REFUND_REQUIRED' },
  { label: '已退款', value: 'REFUNDED' },
]

/** 取行上的退款状态：兼容 refundState / RefundState / refund_state 三种来源 */
export function refundStateOf(row: Row): RefundStateValue {
  const raw = str(row, 'refundState').toUpperCase()
  if (raw === 'REFUND_REQUIRED' || raw === 'REFUNDED') return raw
  return ''
}
