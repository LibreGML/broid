import { BarChart, LineChart, PieChart } from 'echarts/charts'
import {
  GridComponent,
  LegendComponent,
  TitleComponent,
  TooltipComponent,
} from 'echarts/components'
import * as echarts from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import * as EChartsCoreNS from 'echarts-for-react/lib/core'
import type { ComponentType, CSSProperties } from 'react'

// echarts-for-react/lib/core 是 CJS，Vite 8 的打包器不会自动解包 default，
// 直接当组件用会得到模块对象（React error #130）。这里显式取出组件本身。
type ChartCoreProps = {
  echarts: unknown
  option: Record<string, unknown>
  style?: CSSProperties
  notMerge?: boolean
  lazyUpdate?: boolean
  opts?: Record<string, unknown>
}
// CJS 互操作下 default 可能被多层包裹（ns.default.default…），逐层下钻到真正的组件函数
function resolveComponent(mod: unknown): ComponentType<ChartCoreProps> {
  let c: unknown = mod
  for (let i = 0; i < 4; i += 1) {
    if (typeof c === 'function') return c as ComponentType<ChartCoreProps>
    if (c && typeof c === 'object' && 'default' in c) {
      c = (c as { default: unknown }).default
    } else break
  }
  return c as ComponentType<ChartCoreProps>
}
const ReactEChartsCore = resolveComponent(EChartsCoreNS)

// 只注册实际用到的图表与组件，整包 echarts 会多带约 700 kB
echarts.use([
  LineChart,
  BarChart,
  PieChart,
  GridComponent,
  TooltipComponent,
  LegendComponent,
  TitleComponent,
  CanvasRenderer,
])

export function Chart({
  option,
  style,
}: {
  option: Record<string, unknown>
  style?: CSSProperties
}) {
  return (
    <ReactEChartsCore
      echarts={echarts}
      option={option}
      style={style}
      notMerge
      lazyUpdate
      opts={{ renderer: 'canvas' }}
    />
  )
}
