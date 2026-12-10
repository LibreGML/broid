import {
  CreditCardOutlined,
  CrownOutlined,
  CustomerServiceOutlined,
  FileImageOutlined,
  FlagOutlined,
  ReloadOutlined,
  RiseOutlined,
  ThunderboltOutlined,
  WalletOutlined,
} from '@ant-design/icons'
import { useQuery } from '@tanstack/react-query'
import { Button, Skeleton, Tooltip } from 'antd'
import { useNavigate } from 'react-router-dom'
import { api } from '../api/admin'
import { fen } from '../components/cells'
import { Chip, HealthRow, MeterBar, StatCard, Surface } from '../components/ui'
import { permForPath } from '../shell/nav'
import { useAuthStore, usePermissions } from '../stores/auth'

/** 今日日期，用于头图上的「生产库实时」时间戳 */
function todayLabel(): string {
  const now = new Date()
  const week = ['日', '一', '二', '三', '四', '五', '六'][now.getDay()]
  return `${now.getMonth() + 1} 月 ${now.getDate()} 日 · 周${week}`
}

function greeting(): string {
  const h = new Date().getHours()
  if (h < 6) return '凌晨好'
  if (h < 11) return '早上好'
  if (h < 14) return '中午好'
  if (h < 18) return '下午好'
  return '晚上好'
}

export default function DashboardPage() {
  const navigate = useNavigate()
  const can = usePermissions()
  const displayName = useAuthStore((s) => s.displayName)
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
  const p = pool.data

  // 待处理总量：图片审核 + 举报，头图上的「待办」胶囊
  const todo = (d?.pendingAudits ?? 0) + (d?.openReports ?? 0)

  // 福利池口径：未发放 = total − issued（调账守恒主口径）
  const poolTotal = p?.total ?? 0
  const poolIssued = p?.issued ?? 0
  const poolUnissued = p?.unissued ?? p?.available ?? 0
  const slotsUsed = p?.registerSlotsUsed ?? 0
  const slotsPct = Math.min(100, (slotsUsed / 1000) * 100)

  const healthOk = !!h?.mysql && (!!h?.redis?.ok || !!h?.redis?.skipped)

  const quickLinks = [
    { path: '/content/audits', label: '图片审核', desc: '人审队列', icon: <FileImageOutlined />, tone: 'warning' as const, badge: d?.pendingAudits ?? 0 },
    { path: '/moderation/reports', label: '举报工单', desc: '待结处理', icon: <FlagOutlined />, tone: 'error' as const, badge: d?.openReports ?? 0 },
    { path: '/cs/inbox', label: '客服台', desc: '会话工作台', icon: <CustomerServiceOutlined />, tone: 'primary' as const, badge: d?.openCs ?? 0 },
    ...(canFinance
      ? [{ path: '/finance/welfare-pool', label: '福利总池', desc: '额度与发放', icon: <ThunderboltOutlined />, tone: 'tertiary' as const, badge: 0 }]
      : []),
  ].filter((q) => can(permForPath(q.path)))

  return (
    <div className="page">
      <section className="hero md-enter">
        <div className="hero__glow" aria-hidden />
        <div className="hero__body">
          <div className="hero__eyebrow">
            <span className="hero__pulse" aria-hidden />
            生产库实时 · {todayLabel()}
          </div>
          <h1 className="hero__title">
            {greeting()}
            {displayName ? `，${displayName}` : ''}
          </h1>
          <p className="hero__sub">
            今日经营与待办概览，数据每秒随请求刷新；异常项会在下方「依赖健康」里标红。
          </p>
          <div className="hero__chips">
            <span className={`hero__chip${todo > 0 ? ' hero__chip--alert' : ''}`}>
              {todo > 0 ? `${todo} 项待处理` : '待办已清空'}
            </span>
            <span className="hero__chip">{healthOk ? '依赖健康' : '依赖异常'}</span>
            <span className="hero__chip">
              今日 GMV {fen(d?.dayGmvFen ?? 0)}
            </span>
          </div>
        </div>
        <div className="hero__actions">
          {can(permForPath('/finance/dashboard')) ? (
            <Button type="primary" icon={<RiseOutlined />} onClick={() => navigate('/finance/dashboard')}>
              经营看板
            </Button>
          ) : null}
          <Tooltip title="重新拉取全部数据">
            <Button
              icon={<ReloadOutlined />}
              loading={stats.isFetching || health.isFetching}
              onClick={() => {
                void stats.refetch()
                void health.refetch()
                if (canFinance) void pool.refetch()
              }}
            />
          </Tooltip>
        </div>
      </section>

      {stats.isLoading ? (
        <Surface>
          <Skeleton active paragraph={{ rows: 3 }} />
        </Surface>
      ) : (
        <>
          <div className="grid grid--kpi md-stagger">
            <StatCard
              label="今日充值 GMV"
              value={fen(d?.dayGmvFen ?? 0)}
              icon={<CreditCardOutlined />}
              tone="primary"
              footer="已支付现金充值单合计"
            />
            <StatCard
              label="今日入账 U 币"
              value={(d?.dayUIn ?? 0).toLocaleString('zh-CN')}
              icon={<WalletOutlined />}
              tone="tertiary"
              footer="资产流水当日正向变动"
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

          <div className="grid grid--kpi md-stagger">
            <StatCard
              label="待审图片"
              value={(d?.pendingAudits ?? 0).toLocaleString('zh-CN')}
              icon={<FileImageOutlined />}
              tone="warning"
              footer={
                can(permForPath('/content/audits'))
                  ? <Button type="link" size="small" style={{ padding: 0 }} onClick={() => navigate('/content/audits')}>去处理 →</Button>
                  : null
              }
            />
            <StatCard
              label="未结举报"
              value={(d?.openReports ?? 0).toLocaleString('zh-CN')}
              icon={<FlagOutlined />}
              tone="error"
              footer={
                can(permForPath('/moderation/reports'))
                  ? <Button type="link" size="small" style={{ padding: 0 }} onClick={() => navigate('/moderation/reports')}>去处理 →</Button>
                  : null
              }
            />
            <StatCard
              label="24 小时活跃会话"
              value={(d?.openCs ?? 0).toLocaleString('zh-CN')}
              icon={<CustomerServiceOutlined />}
              tone="primary"
              footer={
                can(permForPath('/cs/inbox'))
                  ? <Button type="link" size="small" style={{ padding: 0 }} onClick={() => navigate('/cs/inbox')}>进客服台 →</Button>
                  : null
              }
            />
            {canFinance ? (
              <StatCard
                label="福利池未发放"
                value={poolUnissued.toLocaleString('zh-CN')}
                icon={<ThunderboltOutlined />}
                tone="tertiary"
                footer={`已发 ${poolIssued.toLocaleString('zh-CN')}`}
                hint={`前 1000 名额占用 ${slotsUsed.toLocaleString('zh-CN')} / 1000`}
              />
            ) : null}
          </div>
        </>
      )}

      {quickLinks.length > 0 ? (
        <Surface title="快捷入口" subtitle="按当前账号权限展示，点击直达对应工作区" padded={false}>
          <div className="quick-grid">
            {quickLinks.map((q) => (
              <button
                key={q.path}
                type="button"
                className="quick"
                onClick={() => navigate(q.path)}
              >
                <span className={`quick__icon quick__icon--${q.tone}`}>{q.icon}</span>
                <span className="quick__text">
                  <b>{q.label}</b>
                  <span className="md-body-small text-variant">{q.desc}</span>
                </span>
                {q.badge > 0 ? <span className="quick__badge">{q.badge > 99 ? '99+' : q.badge}</span> : <span className="quick__arrow">→</span>}
              </button>
            ))}
          </div>
        </Surface>
      ) : null}

      <div className="grid grid--half">
        <Surface
          title="依赖健康"
          subtitle="MySQL / Redis / 第三方凭据可用性"
          actions={
            <Chip tone={healthOk ? 'success' : 'error'}>
              {healthOk ? '全部正常' : '存在异常'}
            </Chip>
          }
        >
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
          <Surface title="福利总池" subtitle="调账守恒口径 · total − issued = 未发放">
            {pool.isLoading ? (
              <Skeleton active paragraph={{ rows: 3 }} />
            ) : (
              <div className="pool">
                <div className="pool__hero">
                  <div className="pool__k">未发放额度</div>
                  <div className="pool__v num">{poolUnissued.toLocaleString('zh-CN')}</div>
                  <div className="pool__kv">
                    <span>总额度 <b className="num">{poolTotal.toLocaleString('zh-CN')}</b></span>
                    <span>已发放 <b className="num">{poolIssued.toLocaleString('zh-CN')}</b></span>
                  </div>
                </div>
                <div className="pool__meters">
                  <MeterBar
                    value={poolIssued}
                    max={Math.max(poolTotal, 1)}
                    label="发放进度"
                    hint={`${poolTotal > 0 ? ((poolIssued / poolTotal) * 100).toFixed(1) : '0.0'}%`}
                    tone="primary"
                  />
                  <MeterBar
                    value={slotsUsed}
                    max={1000}
                    label="前 1000 名额占用"
                    hint={`${slotsUsed.toLocaleString('zh-CN')} / 1000`}
                    tone={slotsPct > 85 ? 'warning' : 'tertiary'}
                  />
                </div>
                <div className="pool__kv pool__kv--foot">
                  <span>方案可用（前1000口径） <b className="num">{(p?.planAvailable ?? 0).toLocaleString('zh-CN')}</b></span>
                </div>
              </div>
            )}
          </Surface>
        ) : null}
      </div>
    </div>
  )
}
