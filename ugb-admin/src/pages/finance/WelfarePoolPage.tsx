import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { App, Button, InputNumber, Skeleton, Tag } from 'antd'
import { useState } from 'react'
import { api } from '../../api/admin'
import { ApiError } from '../../api/http'
import { PageHeader, StatCard, Surface } from '../../components/ui'
import { BankOutlined, LockOutlined, SendOutlined, WalletOutlined, SwapOutlined } from '@ant-design/icons'

export default function WelfarePoolPage() {
  const { message, modal } = App.useApp()
  const qc = useQueryClient()
  const [frozen, setFrozen] = useState<number | null>(null)

  const { data, isLoading } = useQuery({
    queryKey: ['welfare-pool'],
    queryFn: api.welfarePool,
    staleTime: 0,
    refetchInterval: 15_000,
    refetchOnWindowFocus: true,
  })

  const save = useMutation({
    mutationFn: (value: number) => api.patchWelfarePool(value),
    onSuccess: () => {
      message.success('发放上限冻结值已更新')
      void qc.invalidateQueries({ queryKey: ['welfare-pool'] })
      setFrozen(null)
    },
    onError: (e) => message.error(e instanceof ApiError ? e.message : '更新失败'),
  })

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
  const available =
    data.available ??
    Math.max(0, data.total - (data.companyReserve ?? 1_000_000) - (data.specialExtraTotal ?? 200_000_000) - first1000 * 1000)
  const circulating = data.circulating ?? data.issued
  const invariantOk = data.invariantOk ?? circulating === data.issued
  const lockedTarget = data.remainingLocked ?? 298_000_000

  return (
    <div className="page">
      <PageHeader
        title="福利总池"
        description="可用额度 = 5亿 − 公司内部100万 − 两老总各1亿 − 前1000真实人数×1000；满1000名时剩余正好 2.98 亿"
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
          label="方案最终剩余（满1000）"
          value={lockedTarget.toLocaleString('zh-CN')}
          icon={<LockOutlined />}
          tone="warning"
        />
        <StatCard
          label="可用额度"
          value={available.toLocaleString('zh-CN')}
          icon={<WalletOutlined />}
          tone="tertiary"
          footer={`前1000已占用 ${first1000.toLocaleString('zh-CN')} / 1000（台账实时统计）`}
        />
      </div>

      <Surface title="发放上限（技术冻结值）">
        <p className="md-body-medium text-variant" style={{ marginBottom: 16 }}>
          「冻结」只是口头上的最终剩余口径：满 1000 名后剩下 {lockedTarget.toLocaleString('zh-CN')}。
          库里的冻结值仅用于限制最大可发放（总额 − 冻结 = 可发放上限 2.02 亿），不直接扣减上方可用额度。仅超级管理员可改。
        </p>
        <div style={{ display: 'flex', gap: 12, alignItems: 'center', flexWrap: 'wrap' }}>
          <InputNumber
            min={0}
            max={data.total}
            style={{ width: 220 }}
            value={frozen ?? data.frozen}
            onChange={(v) => setFrozen(Number(v ?? 0))}
            addonBefore="冻结"
          />
          <Button
            type="primary"
            loading={save.isPending}
            disabled={frozen == null || frozen === data.frozen}
            onClick={() =>
              modal.confirm({
                title: '调整发放上限冻结值',
                content: `将冻结值从 ${data.frozen.toLocaleString('zh-CN')} 调整为 ${(frozen ?? 0).toLocaleString('zh-CN')}（影响可发放上限，不改写可用额度口径）。`,
                okText: '确认调整',
                cancelText: '取消',
                okButtonProps: { danger: true },
                onOk: () => save.mutateAsync(frozen ?? 0),
              })
            }
          >
            保存
          </Button>
          {frozen != null && frozen !== data.frozen ? (
            <Button type="text" onClick={() => setFrozen(null)}>
              撤销修改
            </Button>
          ) : null}
        </div>
      </Surface>
    </div>
  )
}
