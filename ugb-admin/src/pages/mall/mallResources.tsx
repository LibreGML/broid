import { Button } from 'antd'
import { api } from '../../api/admin'
import type { Row } from '../../api/http'
import {
  colDate,
  colMono,
  colNum,
  colStatus,
  colText,
  colThumb,
  fen,
  num,
  str,
} from '../../components/cells'
import type { DataColumn } from '../../components/DataTable'
import type { ResourceDef } from '../../components/ResourcePage'
import { Chip } from '../../components/ui'
import {
  ApproveApplyButton,
  CreateProductButton,
  EditProductButton,
  EditShopButton,
  RefundOrderButton,
  RejectApplyButton,
  SettleShopButton,
} from './MallDialogs'

const orderStatusOptions = [
  { label: '待发货 PAID', value: 'PAID' },
  { label: '已发货 SHIPPED', value: 'SHIPPED' },
  { label: '已退款 REFUNDED', value: 'REFUNDED' },
]

const idCol = colMono('id', 'ID', 80)
const userCol = colMono('userId', '用户 ID', 104)

function colFen(key: string, title: string, width = 116): DataColumn<Row> {
  return {
    key,
    title,
    width,
    align: 'right',
    sorter: (a: Row, b: Row) => num(a, key) - num(b, key),
    render: (_: unknown, r: Row) => <span className="dt__money">{fen(num(r, key))}</span>,
  }
}

const kindLabel: Record<string, string> = {
  OFFICIAL: 'UGB 商城',
  MERCHANT: '周边商家',
  DEMO: '演示',
  COMING_SOON: '招商位',
}

const colShopKind: DataColumn<Row> = {
  key: 'kind',
  title: '类型',
  width: 104,
  render: (_: unknown, r: Row) => {
    const k = str(r, 'kind', 'shopKind')
    return <Chip tone={k === 'OFFICIAL' ? 'accent' : k === 'MERCHANT' ? 'info' : 'neutral'}>{kindLabel[k] ?? k}</Chip>
  },
}

/** 周边商家 / UGB 商城运营页（ADR 0009：U币购买，商家应付按分结算） */
export const MALL_RESOURCES: ResourceDef[] = [
  {
    path: 'mall/applies',
    title: '入驻申请',
    description: '通过后自动创建商家与「周边商家」店铺（原生货架，U币购买）；驳回原因申请人可见',
    endpoint: '/mall/applies',
    userFilter: true,
    localSearchKeys: ['brandName', 'contactPhone'],
    scrollX: 1180,
    statusOptions: [
      { label: '待审 PENDING', value: 'PENDING' },
      { label: '已通过 APPROVED', value: 'APPROVED' },
      { label: '已驳回 REJECTED', value: 'REJECTED' },
    ],
    columns: [
      idCol,
      userCol,
      colText('brandName', '品牌', { width: 150 }),
      colText('contactName', '联系人', { width: 96 }),
      colMono('contactPhone', '手机号', 130),
      colText('category', '品类', { width: 96 }),
      colText('city', '城市', { width: 90 }),
      colText('remark', '备注', { width: 180 }),
      colStatus(),
      colText('rejectReason', '驳回原因', { width: 160 }),
      colMono('shopId', '店铺 ID', 90),
      colDate(),
    ],
    actions: (r, ctx) =>
      ['PENDING', 'CONTACTED'].includes(str(r, 'status')) ? (
        <>
          <ApproveApplyButton row={r} ctx={ctx} />
          <RejectApplyButton row={r} ctx={ctx} />
        </>
      ) : null,
  },
  {
    path: 'mall/shops',
    title: '店铺管理',
    description: 'UGB 商城不在周边商家列表展示；商家佣金只影响之后的新订单',
    endpoint: '/mall/shops',
    searchable: true,
    scrollX: 1120,
    statusOptions: [
      { label: '营业 ON', value: 'ON' },
      { label: '下架 OFF', value: 'OFF' },
    ],
    columns: [
      idCol,
      colShopKind,
      colText('name', '店名', { width: 150 }),
      colMono('shopCode', '编码', 150),
      colStatus(),
      colNum('sortOrder', '排序', { width: 80 }),
      {
        key: 'commissionBps',
        title: '佣金',
        width: 90,
        align: 'right',
        render: (_: unknown, r: Row) =>
          str(r, 'kind') === 'MERCHANT' ? `${(num(r, 'commissionBps') / 100).toFixed(2)}%` : '—',
      },
      {
        key: 'allowWelfare',
        title: '福利 U币',
        width: 96,
        render: (_: unknown, r: Row) =>
          str(r, 'kind') === 'MERCHANT' ? (
            <Chip tone="warning">仅充值</Chip>
          ) : String(r.allowWelfare) === 'true' ? (
            <Chip tone="success">可用</Chip>
          ) : (
            <Chip>不可用</Chip>
          ),
      },
      colNum('productCount', '商品数', { width: 90 }),
      colDate(),
    ],
    actions: (r, ctx) =>
      ['OFFICIAL', 'MERCHANT'].includes(str(r, 'kind')) ? <EditShopButton row={r} ctx={ctx} /> : null,
  },
  {
    path: 'mall/products',
    title: '商品管理',
    description: 'UGB 商城与入驻商家商品；价格为 U币，服务端计价',
    endpoint: '/mall/products',
    searchable: true,
    shopFilter: true,
    scrollX: 1180,
    statusOptions: [
      { label: '上架 ACTIVE', value: 'ACTIVE' },
      { label: '下架 OFF', value: 'OFF' },
    ],
    columns: [
      idCol,
      colThumb('iconUrl', '主图'),
      colText('title', '商品', { width: 200 }),
      colMono('shopId', '店铺 ID', 90),
      colText('shopName', '店铺', { width: 130 }),
      colNum('priceU', 'U币', { width: 96 }),
      colNum('stock', '库存', { width: 90 }),
      colNum('sold', '已售', { width: 90 }),
      colStatus(),
      colDate('updatedAt', '更新时间'),
    ],
    toolbar: (ctx) => <CreateProductButton ctx={ctx} />,
    actions: (r, ctx) => (
      <>
        <EditProductButton row={r} ctx={ctx} />
        <Button
          size="small"
          type="text"
          onClick={() =>
            void ctx.run(
              () =>
                api.patchMallProduct(str(r, 'id'), {
                  status: str(r, 'status') === 'ACTIVE' ? 'OFF' : 'ACTIVE',
                }),
              str(r, 'status') === 'ACTIVE' ? '已下架' : '已上架',
            )
          }
        >
          {str(r, 'status') === 'ACTIVE' ? '下架' : '上架'}
        </Button>
      </>
    ),
  },
  {
    path: 'mall/orders',
    title: '商城订单',
    description: '按店铺 / 用户 / 状态查询；退款原路退回福利/充值池并回补库存',
    endpoint: '/mall/orders',
    userFilter: true,
    shopFilter: true,
    searchable: true,
    scrollX: 1500,
    statusOptions: orderStatusOptions,
    columns: [
      idCol,
      colMono('orderNo', '订单号', 200),
      userCol,
      colShopKind,
      colText('shopName', '店铺', { width: 120 }),
      colText('productTitle', '商品', { width: 180 }),
      colNum('qty', '数量', { width: 72 }),
      colNum('amountU', 'U币', { width: 90 }),
      colNum('welfareDebit', '福利池', { width: 90 }),
      colNum('paidDebit', '充值池', { width: 90 }),
      colFen('payableFen', '商家应付'),
      colStatus(),
      colText('receiverName', '收货人', { width: 90 }),
      colMono('receiverPhone', '电话', 120),
      colText('receiverDetail', '地址', { width: 200, keys: ['receiverDetail'] }),
      colText('refundReason', '退款原因', { width: 140 }),
      colDate(),
    ],
    actions: (r, ctx) => {
      const st = str(r, 'status')
      return (
        <>
          {st === 'PAID' ? (
            <Button
              size="small"
              type="text"
              onClick={() =>
                ctx.confirmRun({
                  title: `标记发货 ${str(r, 'orderNo')}`,
                  okText: '已发货',
                  fn: () => api.shipMallOrder(str(r, 'id')),
                })
              }
            >
              发货
            </Button>
          ) : null}
          {/* 退款 POST /mall/orders/:id/refund 要求 finance，发货只要 write */}
          {(st === 'PAID' || st === 'SHIPPED') && ctx.can('finance') ? <RefundOrderButton row={r} ctx={ctx} /> : null}
        </>
      )
    },
  },
  {
    path: 'mall/settlement',
    // 结算 POST /mall/payables/settle 要求 finance
    actionPerm: 'finance',
    title: '商家结算',
    description: '按店铺汇总应付（分）；线下打款后填写凭证号标记已结算。退款冲正（负数行）自动抵扣',
    endpoint: '/mall/payables/summary',
    rowKey: (r) => str(r, 'shopId'),
    columns: [
      colMono('shopId', '店铺 ID', 90),
      colText('shopName', '店铺', { width: 150 }),
      {
        key: 'commissionBps',
        title: '当前佣金',
        width: 96,
        align: 'right',
        render: (_: unknown, r: Row) => `${(num(r, 'commissionBps') / 100).toFixed(2)}%`,
      },
      colFen('pendingFen', '待结算净额'),
      colNum('pendingCount', '待结算笔数', { width: 110 }),
      colFen('settledFen', '已结算'),
      colFen('reversedFen', '已撤销'),
      colFen('commissionFen', '平台佣金'),
    ],
    actions: (r, ctx) => <SettleShopButton row={r} ctx={ctx} />,
  },
  {
    path: 'mall/payables',
    title: '应付明细',
    description: 'ORDER = 下单应付；REVERSAL = 已结算后退款的冲正行（负数，下次结算抵扣）',
    endpoint: '/mall/payables',
    shopFilter: true,
    scrollX: 1200,
    statusOptions: [
      { label: '待结算 PENDING', value: 'PENDING' },
      { label: '已结算 SETTLED', value: 'SETTLED' },
      { label: '已撤销 REVERSED', value: 'REVERSED' },
    ],
    columns: [
      idCol,
      colMono('orderNo', '订单号', 200),
      colMono('shopId', '店铺 ID', 90),
      colText('shopName', '店铺', { width: 120 }),
      {
        key: 'kind',
        title: '类型',
        width: 96,
        render: (_: unknown, r: Row) =>
          str(r, 'kind') === 'REVERSAL' ? <Chip tone="error">冲正</Chip> : <Chip>应付</Chip>,
      },
      colFen('amountFen', '应付'),
      colFen('commissionFen', '佣金'),
      colStatus(),
      colText('settleRef', '打款凭证', { width: 150 }),
      colDate('settledAt', '结算时间'),
      colText('remark', '备注', { width: 160 }),
      colDate(),
    ],
  },
]
