import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  App,
  Button,
  Form,
  Input,
  InputNumber,
  Modal,
  Skeleton,
  Switch,
  Table,
  Tag,
  type TableColumnsType,
} from 'antd'
import { useEffect, useMemo, useState } from 'react'
import { CrownOutlined, DollarOutlined, ShopOutlined, SwapOutlined } from '@ant-design/icons'
import { api } from '../../api/admin'
import { ApiError, type Row } from '../../api/http'
import type { VipPlanConfig, VipPlanUpdate, VipTier } from '../../api/types'
import { DateCell, fen, num, pick, str } from '../../components/cells'
import { ReauthField, reauthPayload, reauthReady } from '../../components/ReauthField'
import { Chip, PageHeader, StatCard, Surface, type ChipTone } from '../../components/ui'
import { usePerm } from '../../stores/auth'
import './vip-plans.css'

/** 档位顺序：与 APP 会员中心的展示顺序一致（sort 相同时兜底） */
const TIER_ORDER: VipTier[] = ['BLUE', 'RED', 'GOLD', 'PURPLE']

const TIER_LABEL: Record<VipTier, string> = {
  BLUE: '蓝钻',
  RED: '红钻',
  GOLD: '金钻',
  PURPLE: '紫钻',
}

const TIER_TONE: Record<VipTier, ChipTone> = {
  BLUE: 'info',
  RED: 'error',
  GOLD: 'warning',
  PURPLE: 'accent',
}

function toBool(row: Row, ...keys: string[]): boolean {
  const v = pick(row, ...keys)
  return v === true || v === 1 || v === '1' || v === 'true'
}

/** 后端字段有 camelCase / PascalCase 两种来源，这里统一归一成 VipPlanConfig */
function normalizePlan(row: Row): VipPlanConfig {
  const rawTier = str(row, 'tier').toUpperCase()
  const tier = (TIER_ORDER.includes(rawTier as VipTier) ? rawTier : 'BLUE') as VipTier
  return {
    id: str(row, 'id'),
    tier,
    name: str(row, 'name'),
    subtitle: str(row, 'subtitle'),
    days: num(row, 'days'),
    priceFen: num(row, 'priceFen'),
    priceYuan: num(row, 'priceYuan'),
    priceDiamond: num(row, 'priceDiamond'),
    priceU: num(row, 'priceU'),
    giftU: num(row, 'giftU'),
    tag: str(row, 'tag'),
    recommend: toBool(row, 'recommend'),
    sort: num(row, 'sort'),
    enabled: toBool(row, 'enabled'),
    updatedAt: str(row, 'updatedAt'),
  }
}

type PlanFormValues = {
  name: string
  subtitle?: string
  tag?: string
  priceFen: number
  giftU?: number
  recommend?: boolean
  sort?: number
  enabled?: boolean
}

type SaveArgs = {
  id: string
  body: VipPlanUpdate
  successText: string
}

export default function VipPlansPage() {
  const { message, modal } = App.useApp()
  const qc = useQueryClient()
  // 改价是资金参数：后端 PUT /vip/plans/:id 要求 finance 权限（客服/运营的 write 不行），
  // 前端按钮必须与后端同一口径，否则点了只会拿到 403。
  const canEdit = usePerm('finance')
  const [editing, setEditing] = useState<VipPlanConfig | null>(null)
  const [form] = Form.useForm<PlanFormValues>()
  // 改价/改赠币是资金参数：服务端要求二次校验（绑 MFA 用动态码，未绑用密码）。
  // 只改文案/排序/上下架时不要求，因此这两个输入框只在动价格时才需要填。
  const [password, setPassword] = useState('')
  const [mfaCode, setMfaCode] = useState('')
  const me = useQuery({
    queryKey: ['admin-me'],
    queryFn: () => api.me(),
    staleTime: 60_000,
  })
  const mfaEnabled = me.data?.mfaEnabled === true
  // 实时展示「分 → 元」，避免运营把 3000 分当成 3000 元
  const priceFenWatch = Form.useWatch('priceFen', form) as unknown as number | null | undefined
  const giftUWatch = Form.useWatch('giftU', form) as unknown as number | null | undefined
  // 只有价格/赠币变动才算「动钱」：这类提交才需要二次校验
  const moneyChanged = Boolean(
    editing &&
      (Number(priceFenWatch) !== editing.priceFen || Number(giftUWatch ?? 0) !== editing.giftU),
  )

  const { data, isLoading } = useQuery({
    queryKey: ['vip-plans'],
    queryFn: api.vipPlans,
    staleTime: 0,
    refetchOnWindowFocus: true,
  })

  const plans = useMemo(() => {
    const rows = (data?.items ?? []).map(normalizePlan)
    return rows.sort(
      (a, b) => a.sort - b.sort || TIER_ORDER.indexOf(a.tier) - TIER_ORDER.indexOf(b.tier),
    )
  }, [data])

  useEffect(() => {
    if (!editing) return
    setPassword('')
    setMfaCode('')
    form.setFieldsValue({
      name: editing.name,
      subtitle: editing.subtitle,
      tag: editing.tag,
      priceFen: editing.priceFen,
      giftU: editing.giftU,
      recommend: editing.recommend,
      sort: editing.sort,
      enabled: editing.enabled,
    })
  }, [editing, form])

  const save = useMutation({
    mutationFn: ({ id, body }: SaveArgs) => api.updateVipPlan(id, body),
    onSuccess: (_saved, args) => {
      message.success(args.successText)
      setEditing(null)
      void qc.invalidateQueries({ queryKey: ['vip-plans'] })
    },
    onError: (e) => message.error(e instanceof ApiError ? e.message : '保存失败'),
  })

  const pendingId = save.isPending ? save.variables?.id : undefined

  const toggle = (plan: VipPlanConfig, next: boolean) => {
    modal.confirm({
      title: (next ? '上架「' : '下架「') + plan.name + '」',
      content: next
        ? '上架后 APP 会员中心会展示该档位。'
        : '下架后 APP 会员中心不再展示该档位；历史订单与已开通会员不受影响。',
      okText: next ? '上架' : '下架',
      cancelText: '取消',
      okButtonProps: next ? undefined : { danger: true },
      onOk: () =>
        save.mutateAsync({
          id: plan.id,
          body: { enabled: next },
          successText: next
            ? '已上架 · APP 端下次进入会员中心即显示新价'
            : '已下架 · APP 端下次进入会员中心即显示新价',
        }),
    })
  }

  const submitEdit = (values: PlanFormValues) => {
    if (!editing) return
    if (moneyChanged && !reauthReady(mfaEnabled, password, mfaCode)) {
      message.error(mfaEnabled ? '改价格/赠币需输入验证器上的 6 位动态码' : '改价格/赠币需输入登录密码')
      return
    }
    save.mutate({
      id: editing.id,
      body: {
        name: (values.name ?? '').trim(),
        subtitle: (values.subtitle ?? '').trim(),
        tag: (values.tag ?? '').trim(),
        priceFen: values.priceFen,
        giftU: values.giftU ?? 0,
        recommend: values.recommend ?? false,
        sort: values.sort ?? 0,
        enabled: values.enabled ?? true,
        // 乐观锁：带上打开时读到的版本，别人先改过就会被 409 挡住。
        version: editing.version,
        ...(moneyChanged ? reauthPayload(mfaEnabled, password, mfaCode) : {}),
      },
      successText: '已保存 · APP 端下次进入会员中心即显示新价',
    })
  }

  const enabledCount = plans.filter((p) => p.enabled).length
  const priced = plans.map((p) => p.priceFen).filter((v) => v > 0)
  const minFen = priced.length ? Math.min(...priced) : 0
  const maxFen = priced.length ? Math.max(...priced) : 0
  const purple = plans.find((p) => p.tier === 'PURPLE')

  const columns: TableColumnsType<VipPlanConfig> = [
    {
      key: 'tier',
      title: '钻级',
      dataIndex: 'tier',
      width: 132,
      render: (_: unknown, p: VipPlanConfig) => (
        <span style={{ display: 'inline-flex', gap: 6, alignItems: 'center', flexWrap: 'wrap' }}>
          <Chip tone={TIER_TONE[p.tier]}>{TIER_LABEL[p.tier]}</Chip>
          {p.recommend ? <Tag color="gold" style={{ marginInlineEnd: 0 }}>推荐</Tag> : null}
        </span>
      ),
    },
    {
      key: 'name',
      title: '名称',
      dataIndex: 'name',
      width: 220,
      render: (_: unknown, p: VipPlanConfig) => (
        <div>
          <div className="md-title-small">{p.name}</div>
          <div className="md-body-small text-variant">{p.subtitle || '—'}</div>
        </div>
      ),
    },
    {
      key: 'days',
      title: '天数',
      dataIndex: 'days',
      width: 96,
      align: 'center',
      render: (_: unknown, p: VipPlanConfig) => (
        <span>{p.days === 0 ? '终身' : p.days + ' 天'}</span>
      ),
    },
    {
      key: 'priceFen',
      title: '价格（元）',
      dataIndex: 'priceFen',
      width: 132,
      align: 'right',
      sorter: (a, b) => a.priceFen - b.priceFen,
      render: (_: unknown, p: VipPlanConfig) => <span className="dt__money">{fen(p.priceFen)}</span>,
    },
    {
      key: 'giftU',
      title: '赠 U',
      dataIndex: 'giftU',
      width: 96,
      align: 'right',
      render: (_: unknown, p: VipPlanConfig) =>
        p.giftU > 0 ? ('+' + p.giftU.toLocaleString('zh-CN')) : <span className="text-variant">—</span>,
    },
    {
      key: 'tag',
      title: '标签',
      dataIndex: 'tag',
      width: 120,
      render: (_: unknown, p: VipPlanConfig) =>
        p.tag ? <Chip tone="info">{p.tag}</Chip> : <span className="text-variant">—</span>,
    },
    {
      key: 'sort',
      title: '排序',
      dataIndex: 'sort',
      width: 88,
      align: 'center',
    },
    {
      key: 'enabled',
      title: '上架',
      dataIndex: 'enabled',
      width: 96,
      align: 'center',
      render: (_: unknown, p: VipPlanConfig) => (
        <Switch
          checked={p.enabled}
          disabled={!canEdit || pendingId === p.id}
          loading={pendingId === p.id}
          onChange={(next) => toggle(p, next)}
        />
      ),
    },
    {
      key: 'updatedAt',
      title: '更新时间',
      dataIndex: 'updatedAt',
      width: 140,
      render: (_: unknown, p: VipPlanConfig) => <DateCell value={p.updatedAt} />,
    },
    {
      key: 'actions',
      title: '操作',
      width: 96,
      align: 'center',
      // 不冻结操作列：AntD 冻结列会在内侧画边界投影，
      // 横向滚动时就是「操作」旁那条竖向阴影线。表格本就很窄，无需冻结。
      render: (_: unknown, p: VipPlanConfig) => (
        <Button size="small" type="text" disabled={!canEdit} onClick={() => setEditing(p)}>
          编辑
        </Button>
      ),
    },
  ]

  if (isLoading || !data) {
    return (
      <div className="page">
        <PageHeader title="会员定价" description="四档套餐价格与赠 U；保存后 APP 下次进入会员中心即生效" />
        <Surface>
          <Skeleton active paragraph={{ rows: 5 }} />
        </Surface>
      </div>
    )
  }

  return (
    <div className="page">
      <PageHeader
        title="会员定价"
        description="蓝钻 / 红钻 / 金钻 / 紫钻四档套餐的唯一事实源；改价后 APP 下次进入会员中心即读到新价。紫钻为终身档（days 固定 0），档位与天数不可改。"
        actions={<Tag color={canEdit ? 'success' : 'default'}>{canEdit ? '可编辑' : '只读'}</Tag>}
      />

      {!canEdit ? (
        <p className="md-body-medium text-variant">
          当前账号只读：可以查看价格与上架状态；改价 / 上下架需要写权限（write）。
        </p>
      ) : null}

      <div className="grid grid--kpi md-stagger">
        <StatCard
          label="在售档位"
          value={enabledCount + ' / ' + plans.length}
          icon={<ShopOutlined />}
          tone="success"
        />
        <StatCard label="最低价（四档）" value={fen(minFen)} icon={<DollarOutlined />} tone="tertiary" />
        <StatCard label="最高价（四档）" value={fen(maxFen)} icon={<SwapOutlined />} tone="warning" />
        <StatCard
          label="紫钻终身价"
          value={purple ? fen(purple.priceFen) : '—'}
          icon={<CrownOutlined />}
          tone="primary"
          footer="终身档；days = 0"
        />
      </div>

      <Surface title="四档套餐">
        <p className="md-body-medium text-variant" style={{ marginBottom: 16 }}>
          价格以「分」保存、按「元」展示（priceFen ÷ 100）；赠 U 为开通即赠，推荐档会在 APP 高亮。
        </p>
        <div className="vip-plans__table-frame">
          <Table<VipPlanConfig>
            rowKey="id"
            dataSource={plans}
            columns={columns}
            pagination={false}
            loading={isLoading}
            scroll={{ x: 1240 }}
            size="middle"
            className="vip-plans__table"
            rowClassName={(plan) =>
              `vip-plan-row vip-plan-row--${plan.tier.toLowerCase()}${plan.enabled ? '' : ' vip-plan-row--disabled'}`
            }
          />
        </div>
      </Surface>

      <Modal
        title={editing ? '编辑「' + editing.name + '」' : '编辑套餐'}
        open={editing != null}
        onCancel={() => setEditing(null)}
        onOk={() => form.submit()}
        okText="保存"
        cancelText="取消"
        confirmLoading={save.isPending}
        width={520}
      >
        {editing ? (
          <p className="md-body-medium text-variant" style={{ marginBottom: 16 }}>
            档位 {TIER_LABEL[editing.tier]}（{editing.tier}）· 有效期{' '}
            {editing.days === 0 ? '终身' : editing.days + ' 天'} · 档位与天数不可在此修改
          </p>
        ) : null}
        <Form form={form} layout="vertical" onFinish={submitEdit} requiredMark={false}>
          <Form.Item
            label="名称"
            name="name"
            rules={[{ required: true, whitespace: true, message: '套餐名称不能为空' }]}
          >
            <Input maxLength={40} placeholder="如：金钻会员 · 30 天" />
          </Form.Item>
          <Form.Item label="副标题" name="subtitle">
            <Input maxLength={80} placeholder="展示在名称下方的一句话" />
          </Form.Item>
          <Form.Item label="标签" name="tag">
            <Input maxLength={20} placeholder="如：超值 / 限时" />
          </Form.Item>
          <Form.Item
            label="微信支付价格（分）"
            name="priceFen"
            extra={
              '单位「分」，100 分 = 1 元' +
              (priceFenWatch && Number(priceFenWatch) > 0
                ? '；当前 ≈ ¥' + (Number(priceFenWatch) / 100).toFixed(2)
                : '')
            }
            rules={[
              { required: true, message: '请填写价格（分）' },
              { type: 'number', min: 1, max: 10_000_000, message: '价格需在 1 ~ 10000000 分之间' },
            ]}
          >
            <InputNumber
              min={1}
              max={10_000_000}
              precision={0}
              style={{ width: '100%' }}
              suffix={<span className="field-unit">分</span>}
            />
          </Form.Item>
          <Form.Item
            label="开通赠 U"
            name="giftU"
            rules={[{ type: 'number', min: 0, message: '赠 U 不能为负数' }]}
            extra="APP 会员中心展示的赠送 U 币数量；0 表示不赠"
          >
            <InputNumber
              min={0}
              precision={0}
              style={{ width: '100%' }}
              suffix={<span className="field-unit">U</span>}
            />
          </Form.Item>
          <Form.Item
            label="排序"
            name="sort"
            rules={[{ type: 'number', min: 0, message: '排序不能为负数' }]}
            extra="数值小的排前面"
          >
            <InputNumber min={0} precision={0} style={{ width: '100%' }} />
          </Form.Item>
          <div style={{ display: 'flex', gap: 32, flexWrap: 'wrap' }}>
            <Form.Item label="推荐档" name="recommend" valuePropName="checked">
              <Switch />
            </Form.Item>
            <Form.Item label="上架" name="enabled" valuePropName="checked">
              <Switch />
            </Form.Item>
          </div>
          {/* 二次校验：只有价格/赠币变动才必填（改文案、排序、上下架不需要） */}
          {editing && moneyChanged ? (
            <ReauthField
              mfaEnabled={mfaEnabled}
              password={password}
              onPasswordChange={setPassword}
              code={mfaCode}
              onCodeChange={setMfaCode}
              hint="改价格或赠币需要服务端二次校验；只改文案/排序/上下架不需要"
            />
          ) : null}
        </Form>
      </Modal>
    </div>
  )
}
