import { useQuery } from '@tanstack/react-query'
import { Skeleton } from 'antd'
import { useMemo } from 'react'
import { Chart } from '../../components/Chart'
import { api, list } from '../../api/admin'
import type { Row } from '../../api/http'
import { fen, num, pick } from '../../components/cells'
import { PageHeader, StatCard, Surface } from '../../components/ui'
import { useChartTheme } from '../../hooks/useChartTheme'
import { CreditCardOutlined, CrownOutlined, RiseOutlined, WalletOutlined } from '@ant-design/icons'

/** 把流水按天聚合成趋势序列；服务端只给窗口数据，这里做纯前端汇总 */
function aggregateByDay(rows: Row[], valueKey: string) {
  const bucket = new Map<string, number>()
  for (const r of rows) {
    const raw = pick(r, 'createdAt', 'created_at')
    if (!raw) continue
    const day = String(raw).slice(0, 10)
    bucket.set(day, (bucket.get(day) ?? 0) + num(r, valueKey))
  }
  return [...bucket.entries()].sort((a, b) => a[0].localeCompare(b[0])).slice(-14)
}

export default function FinanceDashboardPage() {
  const chart = useChartTheme()
  const stats = useQuery({ queryKey: ['dashboard'], queryFn: api.dashboard, staleTime: 30_000 })
  const ledgers = useQuery({
    queryKey: ['resource', '/finance/ledgers', { limit: 200 }],
    queryFn: () => list('/finance/ledgers', { limit: 200 }),
    staleTime: 60_000,
  })
  const orders = useQuery({
    queryKey: ['resource', '/finance/orders', { limit: 200 }],
    queryFn: () => list('/finance/orders', { limit: 200 }),
    staleTime: 60_000,
  })

  const ledgerTrend = useMemo(() => aggregateByDay(ledgers.data ?? [], 'delta'), [ledgers.data])
  const orderTrend = useMemo(() => aggregateByDay(orders.data ?? [], 'amountFen'), [orders.data])

  const bizMix = useMemo(() => {
    const bucket = new Map<string, number>()
    for (const r of ledgers.data ?? []) {
      const t = String(pick(r, 'bizType') ?? '未分类')
      bucket.set(t, (bucket.get(t) ?? 0) + Math.abs(num(r, 'delta')))
    }
    return [...bucket.entries()]
      .sort((a, b) => b[1] - a[1])
      .slice(0, 8)
      .map(([name, value]) => ({ name, value }))
  }, [ledgers.data])

  const d = stats.data
  const loading = ledgers.isLoading || orders.isLoading

  return (
    <div className="page">
      <PageHeader
        title="经营看板"
        description="基于最近 200 条流水与订单的窗口聚合 · 明细可到资金中心下钻"
      />

      <div className="grid grid--kpi md-stagger">
        <StatCard label="今日充值 GMV" value={fen(d?.dayGmvFen ?? 0)} icon={<CreditCardOutlined />} />
        <StatCard
          label="今日入账 U 币"
          value={(d?.dayUIn ?? 0).toLocaleString('zh-CN')}
          icon={<WalletOutlined />}
          tone="tertiary"
        />
        <StatCard
          label="累计会员单"
          value={(d?.vipOrders ?? 0).toLocaleString('zh-CN')}
          unit="单"
          icon={<CrownOutlined />}
          tone="success"
        />
        <StatCard
          label="累计充值单"
          value={(d?.rechargeOrders ?? 0).toLocaleString('zh-CN')}
          unit="单"
          icon={<RiseOutlined />}
          tone="success"
        />
      </div>

      <Surface title="U 币净流入趋势（近 14 天）">
        {loading ? (
          <Skeleton active paragraph={{ rows: 6 }} />
        ) : (
          <Chart
            style={{ height: 300 }}
            option={{
              ...chart.base,
              grid: { left: 56, right: 24, top: 24, bottom: 36 },
              tooltip: { ...chart.tooltip, trigger: 'axis' },
              xAxis: { ...chart.categoryAxis, data: ledgerTrend.map(([d]) => d.slice(5)) },
              yAxis: chart.valueAxis,
              series: [
                {
                  type: 'line',
                  smooth: true,
                  symbol: 'circle',
                  symbolSize: 7,
                  data: ledgerTrend.map(([, v]) => v),
                  lineStyle: { width: 3 },
                  itemStyle: { color: chart.palette[0] },
                  areaStyle: { color: chart.areaGradient(chart.palette[0]) },
                },
              ],
            }}
          />
        )}
      </Surface>

      <div className="grid grid--half">
        <Surface title="现金充值趋势（近 14 天）">
          {loading ? (
            <Skeleton active paragraph={{ rows: 5 }} />
          ) : (
            <Chart
              style={{ height: 272 }}
              option={{
                ...chart.base,
                grid: { left: 60, right: 20, top: 20, bottom: 36 },
                tooltip: {
                  ...chart.tooltip,
                  trigger: 'axis',
                  valueFormatter: (v: number) => fen(v),
                },
                xAxis: { ...chart.categoryAxis, data: orderTrend.map(([d]) => d.slice(5)) },
                yAxis: {
                  ...chart.valueAxis,
                  axisLabel: { ...chart.valueAxis.axisLabel, formatter: (v: number) => `¥${v / 100}` },
                },
                series: [
                  {
                    type: 'bar',
                    data: orderTrend.map(([, v]) => v),
                    barMaxWidth: 26,
                    itemStyle: { color: chart.palette[1], borderRadius: [6, 6, 0, 0] },
                  },
                ],
              }}
            />
          )}
        </Surface>

        <Surface title="流水业务类型分布">
          {loading ? (
            <Skeleton active paragraph={{ rows: 5 }} />
          ) : (
            <Chart
              style={{ height: 272 }}
              option={{
                ...chart.base,
                tooltip: { ...chart.tooltip, trigger: 'item' },
                legend: { ...chart.legend, orient: 'vertical', right: 8, top: 'middle' },
                series: [
                  {
                    type: 'pie',
                    radius: ['46%', '72%'],
                    center: ['38%', '50%'],
                    avoidLabelOverlap: true,
                    itemStyle: { borderRadius: 8, borderColor: chart.surface, borderWidth: 2 },
                    label: { show: false },
                    data: bizMix,
                  },
                ],
              }}
            />
          )}
        </Surface>
      </div>
    </div>
  )
}
