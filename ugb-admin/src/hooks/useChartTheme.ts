import { useMemo } from 'react'
import { schemeOf } from '../theme/schemes'
import { systemMode, useThemeStore } from '../theme/themeStore'
import { palette } from '../theme/tonal'
import { THEMES } from '../theme/schemes'

/**
 * ECharts 没有 CSS 变量能力，必须拿到实际色值。
 * 这里直接复用主题的 tonal 调色板，保证图表与界面同源同色。
 */
export function useChartTheme() {
  const themeId = useThemeStore((s) => s.themeId)
  const pref = useThemeStore((s) => s.mode)
  const mode = pref === 'system' ? systemMode() : pref

  return useMemo(() => {
    const scheme = schemeOf(themeId, mode)
    const spec = THEMES.find((t) => t.id === themeId) ?? THEMES[0]
    const p = palette(spec.primaryHue, spec.primaryChroma)
    const t = palette(spec.primaryHue + spec.tertiaryShift, spec.primaryChroma * 0.8)
    const s = palette(spec.primaryHue - 40, spec.primaryChroma * 0.6)
    const tone = mode === 'dark' ? 70 : 45

    // 8 色序列按 主/三/次 色相轮转，相邻色相差足够区分
    const chartPalette = [
      p(tone),
      t(tone),
      s(tone),
      p(tone + 18),
      t(tone - 16),
      s(tone + 20),
      p(tone - 20),
      t(tone + 22),
    ]

    const axisLine = { lineStyle: { color: scheme.outlineVariant } }
    const axisLabel = { color: scheme.onSurfaceVariant, fontSize: 11 }

    return {
      palette: chartPalette,
      surface: scheme.surfaceContainerLow,
      base: {
        color: chartPalette,
        backgroundColor: 'transparent',
        textStyle: { fontFamily: 'var(--md-font-sans)', color: scheme.onSurface },
        animationDuration: 500,
        animationEasing: 'cubicOut' as const,
      },
      tooltip: {
        backgroundColor: scheme.inverseSurface,
        borderWidth: 0,
        textStyle: { color: scheme.inverseOnSurface, fontSize: 12 },
        padding: [8, 12],
        extraCssText: 'border-radius:10px;box-shadow:var(--md-elev-3);',
      },
      legend: {
        textStyle: { color: scheme.onSurfaceVariant, fontSize: 12 },
        icon: 'roundRect' as const,
        itemWidth: 10,
        itemHeight: 10,
      },
      categoryAxis: {
        type: 'category' as const,
        boundaryGap: true,
        axisLine,
        axisTick: { show: false },
        axisLabel,
      },
      valueAxis: {
        type: 'value' as const,
        axisLine: { show: false },
        axisTick: { show: false },
        axisLabel,
        splitLine: { lineStyle: { color: scheme.outlineVariant, type: 'dashed' as const } },
      },
      areaGradient: (color: string) => ({
        type: 'linear' as const,
        x: 0,
        y: 0,
        x2: 0,
        y2: 1,
        colorStops: [
          { offset: 0, color: `${color}55` },
          { offset: 1, color: `${color}05` },
        ],
      }),
    }
  }, [themeId, mode])
}
