import { Button, Form, Input, InputNumber, Modal, Switch } from 'antd'
import { useState, type ReactNode } from 'react'
import { api } from '../../api/admin'
import type { Row } from '../../api/http'
import { num, str } from '../../components/cells'
import type { ResourceCtx } from '../../components/ResourcePage'
// 退款/结算是资金写操作：二次校验弹窗统一放在资金域（pages/finance），
// 避免在商城域再长一份必然走样的 403/429 处理。
import { MoneyActionDialog, MoneyActionTrigger } from '../finance/MoneyActionDialog'

/** 行内「编辑 / 审批」弹窗：打开时以 initial 填表，确认后调用 submit 并刷新列表 */
function FormDialogButton<V extends object>({
  ctx,
  label,
  title,
  okText = '保存',
  danger,
  primary,
  initial,
  submit,
  successText,
  children,
}: {
  ctx: ResourceCtx
  label: string
  title: string
  okText?: string
  danger?: boolean
  primary?: boolean
  initial?: Partial<V>
  submit: (values: V) => Promise<unknown>
  successText?: string
  children: ReactNode
}) {
  const [open, setOpen] = useState(false)
  const [saving, setSaving] = useState(false)
  const [form] = Form.useForm<V>()

  const onOk = async () => {
    // 校验没过直接返回：弹窗保持打开、已填内容保留。
    const values = await form.validateFields().catch(() => null)
    if (!values) return
    setSaving(true)
    try {
      // ctx.run 失败时只弹提示、不抛错；必须看返回值决定关不关，
      // 否则接口失败弹窗也关闭，用户刚填的一整屏内容就丢了（#57）。
      const ok = await ctx.run(() => submit(values), successText ?? '已保存')
      if (ok) setOpen(false)
    } finally {
      setSaving(false)
    }
  }

  return (
    <>
      <Button
        size="small"
        type={primary ? 'primary' : 'text'}
        danger={danger}
        onClick={() => {
          form.resetFields()
          if (initial) form.setFieldsValue(initial as never)
          setOpen(true)
        }}
      >
        {label}
      </Button>
      <Modal
        open={open}
        title={title}
        okText={okText}
        cancelText="取消"
        okButtonProps={danger ? { danger: true } : undefined}
        confirmLoading={saving}
        onOk={onOk}
        onCancel={() => !saving && setOpen(false)}
        destroyOnClose
        maskClosable={!saving}
      >
        <Form form={form} layout="vertical" requiredMark="optional" style={{ marginTop: 16 }}>
          {children}
        </Form>
      </Modal>
    </>
  )
}

const bpsHelp = '基点：1000 = 10%。应付 = U币 × 每 U币分值 × (1 − 佣金)；只影响之后的新订单'

export function ApproveApplyButton({ row, ctx }: { row: Row; ctx: ResourceCtx }) {
  return (
    <FormDialogButton<{ shopName: string; commissionBps: number; categoryTags?: string }>
      ctx={ctx}
      primary
      label="通过"
      title={`通过入驻：${str(row, 'brandName')}`}
      okText="通过并开店"
      successText="已通过，店铺已开通"
      initial={{ shopName: str(row, 'brandName'), commissionBps: 0, categoryTags: str(row, 'category') }}
      submit={(v) =>
        api.approveMallApply(str(row, 'id'), {
          shopName: v.shopName,
          commissionBps: v.commissionBps,
          categoryTags: (v.categoryTags ?? '')
            .split(/[,，\s]+/)
            .map((t) => t.trim())
            .filter(Boolean),
        })
      }
    >
      <Form.Item name="shopName" label="店铺名" rules={[{ required: true, message: '请输入店铺名' }]}>
        <Input maxLength={64} autoComplete="off" />
      </Form.Item>
      <Form.Item name="categoryTags" label="分类标签（逗号分隔，用于周边商家 Tab）">
        <Input maxLength={60} autoComplete="off" />
      </Form.Item>
      <Form.Item name="commissionBps" label="平台佣金（基点）" extra={bpsHelp}>
        <InputNumber min={0} max={10000} style={{ width: '100%' }} />
      </Form.Item>
    </FormDialogButton>
  )
}

export function RejectApplyButton({ row, ctx }: { row: Row; ctx: ResourceCtx }) {
  return (
    <FormDialogButton<{ reason: string }>
      ctx={ctx}
      danger
      label="驳回"
      title={`驳回入驻：${str(row, 'brandName')}`}
      okText="驳回"
      successText="已驳回"
      submit={(v) => api.rejectMallApply(str(row, 'id'), v.reason)}
    >
      <Form.Item
        name="reason"
        label="驳回原因（申请人可见）"
        rules={[{ required: true, message: '请填写驳回原因' }]}
      >
        <Input.TextArea rows={3} maxLength={200} showCount />
      </Form.Item>
    </FormDialogButton>
  )
}

export function EditShopButton({ row, ctx }: { row: Row; ctx: ResourceCtx }) {
  const official = str(row, 'kind') === 'OFFICIAL'
  return (
    <FormDialogButton<{
      name: string
      slogan?: string
      sortOrder: number
      commissionBps: number
      allowWelfare: boolean
      on: boolean
    }>
      ctx={ctx}
      label="编辑"
      title={`编辑店铺 #${str(row, 'id')}`}
      initial={{
        name: str(row, 'name'),
        slogan: str(row, 'slogan'),
        sortOrder: num(row, 'sortOrder'),
        commissionBps: num(row, 'commissionBps'),
        allowWelfare: String(row.allowWelfare) === 'true',
        on: str(row, 'status') === 'ON',
      }}
      submit={(v) =>
        api.patchMallShop(str(row, 'id'), {
          name: v.name,
          slogan: v.slogan ?? '',
          sortOrder: v.sortOrder ?? 0,
          status: v.on ? 'ON' : 'OFF',
          ...(official ? { allowWelfare: v.allowWelfare } : { commissionBps: v.commissionBps ?? 0 }),
        })
      }
    >
      <Form.Item name="name" label="店名" rules={[{ required: true, message: '请输入店名' }]}>
        <Input maxLength={64} autoComplete="off" />
      </Form.Item>
      <Form.Item name="slogan" label="简介">
        <Input maxLength={120} autoComplete="off" />
      </Form.Item>
      <Form.Item name="sortOrder" label="排序（越小越靠前）">
        <InputNumber style={{ width: '100%' }} />
      </Form.Item>
      {official ? (
        <Form.Item name="allowWelfare" label="允许福利 U币" valuePropName="checked">
          <Switch />
        </Form.Item>
      ) : (
        <Form.Item name="commissionBps" label="平台佣金（基点）" extra={bpsHelp}>
          <InputNumber min={0} max={10000} style={{ width: '100%' }} />
        </Form.Item>
      )}
      <Form.Item name="on" label="营业（上架）" valuePropName="checked">
        <Switch />
      </Form.Item>
    </FormDialogButton>
  )
}

type ProductValues = {
  shopId: number
  title: string
  subtitle?: string
  description?: string
  iconUrl?: string
  priceU: number
  stock: number
  sortOrder?: number
  active: boolean
}

function ProductFields() {
  return (
    <>
      <Form.Item name="shopId" label="所属店铺 ID" rules={[{ required: true, message: '请输入店铺 ID' }]}>
        <InputNumber min={1} style={{ width: '100%' }} />
      </Form.Item>
      <Form.Item name="title" label="商品名" rules={[{ required: true, message: '请输入商品名' }]}>
        <Input maxLength={64} autoComplete="off" />
      </Form.Item>
      <Form.Item name="subtitle" label="副标题">
        <Input maxLength={120} autoComplete="off" />
      </Form.Item>
      <Form.Item name="description" label="商品详情">
        <Input.TextArea rows={4} maxLength={1000} showCount />
      </Form.Item>
      <Form.Item name="iconUrl" label="主图地址">
        <Input placeholder="https://… 或 /api/ugb/media/file/…" autoComplete="off" />
      </Form.Item>
      <Form.Item name="priceU" label="价格（U币）" rules={[{ required: true, message: '请输入价格' }]}>
        <InputNumber min={1} style={{ width: '100%' }} />
      </Form.Item>
      <Form.Item name="stock" label="库存" rules={[{ required: true, message: '请输入库存' }]}>
        <InputNumber min={0} style={{ width: '100%' }} />
      </Form.Item>
      <Form.Item name="sortOrder" label="排序">
        <InputNumber style={{ width: '100%' }} />
      </Form.Item>
      <Form.Item name="active" label="上架" valuePropName="checked">
        <Switch />
      </Form.Item>
    </>
  )
}

const productBody = (v: ProductValues) => ({
  shopId: v.shopId,
  title: v.title,
  subtitle: v.subtitle ?? '',
  description: v.description ?? '',
  iconUrl: v.iconUrl ?? '',
  priceU: v.priceU,
  stock: v.stock,
  sortOrder: v.sortOrder ?? 0,
  status: v.active ? 'ACTIVE' : 'OFF',
})

export function CreateProductButton({ ctx }: { ctx: ResourceCtx }) {
  return (
    <FormDialogButton<ProductValues>
      ctx={ctx}
      primary
      label="新建商品"
      title="新建商品"
      okText="创建"
      successText="已创建"
      initial={{ stock: 0, sortOrder: 0, active: true }}
      submit={(v) => api.createMallProduct(productBody(v))}
    >
      <ProductFields />
    </FormDialogButton>
  )
}

export function EditProductButton({ row, ctx }: { row: Row; ctx: ResourceCtx }) {
  return (
    <FormDialogButton<ProductValues>
      ctx={ctx}
      label="编辑"
      title={`编辑商品 #${str(row, 'id')}`}
      initial={{
        shopId: num(row, 'shopId'),
        title: str(row, 'title'),
        subtitle: str(row, 'subtitle'),
        description: str(row, 'description'),
        iconUrl: str(row, 'iconUrl'),
        priceU: num(row, 'priceU'),
        stock: num(row, 'stock'),
        sortOrder: num(row, 'sortOrder'),
        active: str(row, 'status') === 'ACTIVE',
      }}
      submit={(v) => api.patchMallProduct(str(row, 'id'), productBody(v))}
    >
      <ProductFields />
    </FormDialogButton>
  )
}

export function RefundOrderButton({ row, ctx }: { row: Row; ctx: ResourceCtx }) {
  const [open, setOpen] = useState(false)
  const [reason, setReason] = useState('')
  const trimmed = reason.trim()
  return (
    <>
      <MoneyActionTrigger
        label="退款"
        danger
        onClick={() => {
          setReason('')
          setOpen(true)
        }}
      />
      <MoneyActionDialog
        open={open}
        title={`退款订单 ${str(row, 'orderNo')}`}
        okText="确认退款"
        danger
        successText="已退款"
        onCancel={() => setOpen(false)}
        onDone={ctx.refresh}
        intro={
          <>
            共 <b>{num(row, 'amountU')}</b> U币（福利 {num(row, 'welfareDebit')} / 充值{' '}
            {num(row, 'paidDebit')}）将<b>原路退回</b>，库存回补；商家应付若已结算会生成负数
            冲正行。此操作<b>不可逆</b>并写入审计。
          </>
        }
        fields={
          <Form.Item label="退款原因（用户可见）" required extra="APP 端订单详情会展示这句话">
            <Input.TextArea
              value={reason}
              onChange={(e) => setReason(e.target.value)}
              rows={2}
              maxLength={120}
              showCount
              placeholder="如：用户取消，商品缺货"
            />
          </Form.Item>
        }
        fieldsReady={trimmed.length > 0}
        fieldsHint="请填写退款原因（用户可见），否则无法提交"
        onSubmit={(reauth) => api.refundMallOrder(str(row, 'id'), trimmed, reauth)}
      />
    </>
  )
}

export function SettleShopButton({ row, ctx }: { row: Row; ctx: ResourceCtx }) {
  const pending = num(row, 'pendingFen')
  // hooks 必须先于「无待结算就隐藏」的早退，否则行数变化会打乱 hooks 顺序
  const [open, setOpen] = useState(false)
  const [settleRef, setSettleRef] = useState('')
  const trimmed = settleRef.trim()
  if (num(row, 'pendingCount') === 0) return null
  return (
    <>
      <MoneyActionTrigger
        label="确认打款"
        primary
        onClick={() => {
          setSettleRef('')
          setOpen(true)
        }}
      />
      <MoneyActionDialog
        open={open}
        title={`确认打款：${str(row, 'shopName')}`}
        okText="标记已结算"
        successText="已标记结算"
        onCancel={() => setOpen(false)}
        onDone={ctx.refresh}
        intro={
          <>
            本次净额 <b>¥{(pending / 100).toFixed(2)}</b>（含退款冲正行）。请先
            <b>线下完成打款</b>，再填写打款凭证号；标记后不可改，只能对新的应付单重新结算。
          </>
        }
        fields={
          <Form.Item label="打款凭证号" required extra="银行 / 微信转账单号，商家侧对账用">
            <Input
              value={settleRef}
              onChange={(e) => setSettleRef(e.target.value)}
              maxLength={120}
              autoComplete="off"
              allowClear
              placeholder="如 2026121000001"
            />
          </Form.Item>
        }
        fieldsReady={trimmed.length > 0}
        fieldsHint="请填写打款凭证号，否则无法与商家对账"
        onSubmit={(reauth) => api.settleMallPayables(num(row, 'shopId'), trimmed, reauth)}
      />
    </>
  )
}
