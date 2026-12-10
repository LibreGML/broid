import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Button, InputNumber, Skeleton, Tag } from 'antd'
import { useState } from 'react'
import { api } from '../../api/admin'
import { PageHeader, StatCard, Surface } from '../../components/ui'
import { MoneyActionDialog } from './MoneyActionDialog'
import { usePerm } from '../../stores/auth'
import { BankOutlined, LockOutlined, SendOutlined, WalletOutlined, SwapOutlined } from '@ant-design/icons'

export default function WelfarePoolPage() {
  const qc = useQueryClient()
  const [frozen, setFrozen] = useState<number | null>(null)
  // PATCH /finance/welfare-pool 已加 moneyGate：必须走带二次校验的弹窗（#73），
  // 原先只有 modal.confirm，请求里不带任何校验字段，必然 403。
  const [confirmOpen, setConfirmOpen] = useState(false)

  const { data, isLoading } = useQuery({
    queryKey: ['welfare-pool'],
    queryFn: api.welfarePool,
    staleTime: 0,
    refetchInterval: 15_000,
    refetchOnWindowFocus: true,
  })

  // 后端 PATCH /finance/welfare-pool 需要 requireSuperAdmin；其余角色只读
  const canEdit = usePerm('super')

  if (isLoading || !data) {
    return (
      <div className="page">
        <PageHeader title="福利总池" />
        <Surface>
          <Skeleton active paragraph={{ rows: 4 }} />
        </Surface>
      </div>
    )
  }

  const first1000 = data.registerSlotsUsed
  const unissued =
    data.unissued ?? data.available ?? Math.max(0, data.total - data.issued)
  const planAvailable =
    data.planAvailable ??
    Math.max(
      0,
      data.total -
        (data.companyReserve ?? 1_000_000) -
        (data.specialExtraTotal ?? 200_000_000) -
        first1000 * 1000,
    )
  const circulating = data.circulating ?? data.issued
  const invariantOk = data.invariantOk ?? circulating === data.issued
  const lockedTarget = data.remainingLocked ?? 298_000_000
  // 弹窗提交时要用的目标值；用户没改就等同当前值（此时保存按钮本身已禁用）
  const nextFrozen = frozen ?? data.frozen

  return (
    <div className="page">
      <PageHeader
        title="福利总池"
        description="总额 5 亿固定；冻结锁定 2.98 亿（5亿−2亿−200万）不可动用。未发放＝总额−已发放；前1000/两老总/公司测试均在可发放 2.02 亿内。"
        actions={
          <Tag color={invariantOk ? 'success' : 'error'}>
            {invariantOk ? '账面对齐' : '账面倒挂'}
          </Tag>
        }
      />

      <div className="grid grid--kpi md-stagger">
        <StatCard label="总额度" value={data.total.toLocaleString('zh-CN')} icon={<BankOutlined />} />
        <StatCard
          label="已发放（池计数）"
          value={data.issued.toLocaleString('zh-CN')}
          icon={<SendOutlined />}
          tone="success"
        />
        <StatCard
          label="用户福利合计"
          value={circulating.toLocaleString('zh-CN')}
          icon={<SwapOutlined />}
          tone={invariantOk ? 'success' : 'warning'}
        />
        <StatCard
          label="未发放额度"
          value={unissued.toLocaleString('zh-CN')}
          icon={<WalletOutlined />}
          tone="tertiary"
          footer="总额 − 已发放；调账后会变"
        />
        <StatCard
          label="方案锁定剩余（2.98亿）"
          value={lockedTarget.toLocaleString('zh-CN')}
          icon={<LockOutlined />}
          tone="warning"
          footer={`硬锁不可发放；满前1000后方案可用亦等于此值（现方案可用 ${planAvailable.toLocaleString('zh-CN')}，前1000 ${first1000}/1000）`}
        />
      </div>

      <Surface title="发放上限（技术冻结值）">
        <p className="md-body-medium text-variant" style={{ marginBottom: 16 }}>
          冻结硬锁 {lockedTarget.toLocaleString('zh-CN')}：总额 − 冻结 = 可发放上限 2.02 亿（两老总 2 亿 + 前1000 共 100 万 + 公司测试 100 万）。
          禁止把冻结调到低于 {lockedTarget.toLocaleString('zh-CN')}。仅超级管理员可上调。
        </p>
        {canEdit ? (
          <div style={{ display: 'flex', gap: 12, alignItems: 'center', flexWrap: 'wrap' }}>
            <InputNumber
              min={0}
              max={data.total}
              style={{ width: 220 }}
              value={frozen ?? data.frozen}
              onChange={(v) => setFrozen(Number(v ?? 0))}
              prefix={<span className="field-unit field-unit--lead">冻结</span>}
            />
            <Button
              type="primary"
              disabled={frozen == null || frozen === data.frozen}
              onClick={() => setConfirmOpen(true)}
            >
              保存
            </Button>
            {frozen != null && frozen !== data.frozen ? (
              <Button type="text" onClick={() => setFrozen(null)}>
                撤销修改
              </Button>
            ) : null}
          </div>
        ) : (
          <p className="md-body-medium text-variant">
            当前冻结值 {data.frozen.toLocaleString('zh-CN')}（只读：调整需超级管理员）
          </p>
        )}
      </Surface>

      <MoneyActionDialog
        open={confirmOpen}
        title="调整发放上限冻结值"
        okText="确认调整"
        danger
        successText="发放上限冻结值已更新"
        intro={
          <>
            将冻结值从 <b>{data.frozen.toLocaleString('zh-CN')}</b> 调整为{' '}
            <b>{nextFrozen.toLocaleString('zh-CN')}</b>（影响可发放上限，不改写可用额度口径）。
            冻结值不得低于 2.98 亿，下调会让账面倒挂。
          </>
        }
        reauthHint="福利池调整属于资金操作，需服务端二次校验"
        onCancel={() => setConfirmOpen(false)}
        onSubmit={(reauth) => api.patchWelfarePool(nextFrozen, reauth)}
        onDone={() => {
          void qc.invalidateQueries({ queryKey: ['welfare-pool'] })
          setFrozen(null)
        }}
      />
    </div>
  )
}
