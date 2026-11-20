import {
  CreditCardOutlined,
  CrownOutlined,
  CustomerServiceOutlined,
  FileImageOutlined,
  FlagOutlined,
  RiseOutlined,
  ThunderboltOutlined,
  WalletOutlined,
} from '@ant-design/icons'
import { useQuery } from '@tanstack/react-query'
import { Button, Skeleton } from 'antd'
import { useNavigate } from 'react-router-dom'
import { api } from '../api/admin'
import { fen } from '../components/cells'
import { Chip, PageHeader, StatCard, Surface } from '../components/ui'
import { permForPath } from '../shell/nav'
import { usePermissions } from '../stores/auth'

function HealthRow({ label, ok, hint }: { label: string; ok: boolean; hint?: string }) {
  return (
    <div
      style={{
        display: 'flex',
        alignItems: 'center',
        gap: 12,
        padding: '11px 0',
        borderBottom: '1px solid var(--md-sys-color-outline-variant)',
      }}
    >
      <span style={{ flex: 1, fontWeight: 500 }}>{label}</span>
      {hint ? <span className="md-body-small text-variant">{hint}</span> : null}
      <Chip tone={ok ? 'success' : 'error'}>{ok ? '正常' : '异常'}</Chip>
    </div>
  )
}

export default function DashboardPage() {
  const navigate = useNavigate()
  const can = usePermissions()
  const canFinance = can('finance')
  const stats = useQuery({ queryKey: ['dashboard'], queryFn: api.dashboard, staleTime: 30_000 })
  const health = useQuery({ queryKey: ['health'], queryFn: api.systemHealth, staleTime: 60_000 })
  const pool = useQuery({
    queryKey: ['welfare-pool'],
    queryFn: api.welfarePool,
    staleTime: 0,
    refetchOnWindowFocus: true,
    // 福利池接口要求 finance 权限，无权限的角色不发请求，避免必然 403
    enabled: canFinance,
  })

  const d = stats.data
  const h = health.data

  return (
    <div className="page">
      <PageHeader
        title="工作台"
        description="今日经营与待办概览 · 数据来自生产库实时聚合"
        actions={
          can(permForPath('/finance/dashboard')) ? (
            <Button icon={<RiseOutlined />} onClick={() => navigate('/finance/dashboard')}>
              经营看板
            </Button>
          ) : null
        }
      />

      {stats.isLoading ? (
        <Surface>
          <Skeleton active paragraph={{ rows: 3 }} />
        </Surface>
      ) : (
        <div className="grid grid--kpi md-stagger">
          <StatCard
            label="今日充值 GMV"
            value={fen(d?.dayGmvFen ?? 0)}
            icon={<CreditCardOutlined />}
            tone="primary"
            footer="已支付的现金充值单合计"
          />
          <StatCard
            label="今日入账 U 币"
            value={(d?.dayUIn ?? 0).toLocaleString('zh-CN')}
            icon={<WalletOutlined />}
            tone="tertiary"
            footer="资产流水中当日正向变动"
          />
          <StatCard
            label="会员订单"
            value={(d?.vipOrders ?? 0).toLocaleString('zh-CN')}
            unit="单"
            icon={<CrownOutlined />}
            tone="success"
            footer="累计已支付 VIP 单"
          />
          <StatCard
            label="充值订单"
            value={(d?.rechargeOrders ?? 0).toLocaleString('zh-CN')}
            unit="单"
            icon={<RiseOutlined />}
            tone="success"
            footer="累计已支付充值单"
          />
        </div>
      )}

      <div className="grid grid--kpi md-stagger">
        <StatCard
          label="待审图片"
          value={(d?.pendingAudits ?? 0).toLocaleString('zh-CN')}
          icon={<FileImageOutlined />}
          tone="warning"
          footer={
            can(permForPath('/content/audits')) ? (
              <Button type="link" size="small" style={{ padding: 0 }} onClick={() => navigate('/content/audits')}>
                去处理 →
              </Button>
            ) : null
          }
        />
        <StatCard
          label="未结举报"
          value={(d?.openReports ?? 0).toLocaleString('zh-CN')}
          icon={<FlagOutlined />}
          tone="error"
          footer={
            can(permForPath('/moderation/reports')) ? (
              <Button type="link" size="small" style={{ padding: 0 }} onClick={() => navigate('/moderation/reports')}>
                去处理 →
              </Button>
            ) : null
          }
        />
        <StatCard
          label="24 小时活跃会话"
          value={(d?.openCs ?? 0).toLocaleString('zh-CN')}
          icon={<CustomerServiceOutlined />}
          tone="primary"
          footer={
            can(permForPath('/cs/inbox')) ? (
              <Button type="link" size="small" style={{ padding: 0 }} onClick={() => navigate('/cs/inbox')}>
                进客服台 →
              </Button>
            ) : null
          }
        />
        {canFinance ? (
          <StatCard
            label="福利池未发放"
            value={(pool.data?.unissued ?? pool.data?.available ?? 0).toLocaleString('zh-CN')}
            icon={<ThunderboltOutlined />}
            tone="tertiary"
            footer={`已发 ${(pool.data?.issued ?? 0).toLocaleString('zh-CN')} · 前1000 ${(pool.data?.registerSlotsUsed ?? 0).toLocaleString('zh-CN')} / 1000`}
          />
        ) : null}
      </div>

      <div className="grid grid--half">
        <Surface title="依赖健康">
          {health.isLoading ? (
            <Skeleton active paragraph={{ rows: 3 }} />
          ) : (
            <>
              <HealthRow label="MySQL" ok={!!h?.mysql} />
              <HealthRow
                label="Redis"
                ok={!!h?.redis?.ok}
                hint={h?.redis?.skipped ? '未配置，已跳过' : undefined}
              />
              <HealthRow label="微信支付" ok={!!h?.envPresent?.wechatPayEnabled} hint="开关状态" />
              <HealthRow
                label="腾讯云内容安全凭据"
                ok={!!h?.envPresent?.tencentSecretId}
                hint="SecretId 是否注入"
              />
              <HealthRow
                label="审核回调验签密钥"
                ok={!!h?.envPresent?.imageAuditCallbackSecret}
                hint="回调签名校验"
              />
            </>
          )}
        </Surface>

        {canFinance ? (
          <Surface title="福利池">
            {pool.isLoading ? (
              <Skeleton active paragraph={{ rows: 3 }} />
            ) : (
              <div className="kv">
                <div className="kv__item">
                  <span className="kv__k">总额度</span>
                  <span className="kv__v num">{(pool.data?.total ?? 0).toLocaleString('zh-CN')}</span>
                </div>
                <div className="kv__item">
                  <span className="kv__k">已发放</span>
                  <span className="kv__v num">{(pool.data?.issued ?? 0).toLocaleString('zh-CN')}</span>
                </div>
                <div className="kv__item">
                  <span className="kv__k">未发放</span>
                  <span className="kv__v num">
                    {(pool.data?.unissued ?? pool.data?.available ?? 0).toLocaleString('zh-CN')}
                  </span>
                </div>
                <div className="kv__item">
                  <span className="kv__k">前1000已占用（实时）</span>
                  <span className="kv__v num">
                    {(pool.data?.registerSlotsUsed ?? 0).toLocaleString('zh-CN')} / 1000
                  </span>
                </div>
                <div className="kv__item">
                  <span className="kv__k">方案可用（前1000口径）</span>
                  <span className="kv__v num">
                    {(pool.data?.planAvailable ?? 0).toLocaleString('zh-CN')}
                  </span>
                </div>
              </div>
            )}
          </Surface>
        ) : null}
      </div>
    </div>
  )
}
