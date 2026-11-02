import { theme as antdTheme, type ThemeConfig } from 'antd'
import type { ColorScheme, ThemeMode } from './schemes'

/**
 * MD3 色彩角色 → Ant Design 5 token。
 * 只映射语义层；形状与动效留给 antd-md3.css，避免同一属性两处打架。
 */
export function buildAntdTheme(scheme: ColorScheme, mode: ThemeMode): ThemeConfig {
  const isDark = mode === 'dark'
  return {
    algorithm: isDark ? antdTheme.darkAlgorithm : antdTheme.defaultAlgorithm,
    cssVar: true,
    hashed: false,
    token: {
      colorPrimary: scheme.primary,
      colorInfo: scheme.primary,
      colorSuccess: scheme.success,
      colorWarning: scheme.warning,
      colorError: scheme.error,
      colorLink: scheme.primary,

      colorBgBase: scheme.surface,
      colorBgContainer: scheme.surfaceContainerLow,
      colorBgElevated: scheme.surfaceContainerHigh,
      colorBgLayout: scheme.background,
      colorBgSpotlight: scheme.inverseSurface,
      colorBgMask: isDark ? 'rgba(0, 0, 0, 0.55)' : 'rgba(0, 0, 0, 0.32)',

      colorTextBase: scheme.onSurface,
      colorText: scheme.onSurface,
      colorTextSecondary: scheme.onSurfaceVariant,
      colorTextTertiary: scheme.onSurfaceVariant,
      colorTextQuaternary: scheme.outline,
      colorTextPlaceholder: scheme.onSurfaceVariant,

      colorBorder: scheme.outline,
      colorBorderSecondary: scheme.outlineVariant,
      colorSplit: scheme.outlineVariant,

      colorFillQuaternary: scheme.surfaceContainer,
      colorFillTertiary: scheme.surfaceContainerHigh,
      colorFillSecondary: scheme.surfaceContainerHigh,
      colorFill: scheme.surfaceContainerHighest,

      fontFamily: 'var(--md-font-sans)',
      fontFamilyCode: 'var(--md-font-mono)',
      fontSize: 14,

      // 形状与 --md-shape-* 对齐，避免组件内部计算出非 MD3 的半径
      borderRadius: 12,
      borderRadiusLG: 16,
      borderRadiusSM: 8,
      borderRadiusXS: 6,

      controlHeight: 38,
      controlHeightLG: 44,
      controlHeightSM: 30,

      lineWidth: 1,
      wireframe: false,

      // MD3 的时长与曲线
      motionDurationFast: '0.15s',
      motionDurationMid: '0.25s',
      motionDurationSlow: '0.35s',
      motionEaseInOut: 'cubic-bezier(0.2, 0, 0, 1)',
      motionEaseOut: 'cubic-bezier(0.05, 0.7, 0.1, 1)',

      boxShadow: 'var(--md-elev-2)',
      boxShadowSecondary: 'var(--md-elev-3)',
      boxShadowTertiary: 'var(--md-elev-1)',
    },
    components: {
      Button: {
        primaryShadow: 'none',
        dangerShadow: 'none',
        defaultShadow: 'none',
        fontWeight: 500,
        paddingInline: 20,
        paddingInlineLG: 24,
      },
      Table: {
        headerBg: scheme.surfaceContainer,
        headerColor: scheme.onSurfaceVariant,
        headerSplitColor: 'transparent',
        borderColor: scheme.outlineVariant,
        rowHoverBg: 'transparent', // hover 由 table.css 的状态层接管
        rowSelectedBg: scheme.secondaryContainer,
        rowSelectedHoverBg: scheme.secondaryContainer,
        cellPaddingBlock: 11,
        cellPaddingInline: 16,
        cellPaddingBlockSM: 7,
        cellPaddingInlineSM: 16,
        footerBg: scheme.surfaceContainer,
        stickyScrollBarBg: scheme.outlineVariant,
        headerBorderRadius: 0,
        borderRadius: 0,
      },
      Modal: {
        contentBg: scheme.surfaceContainerHigh,
        headerBg: 'transparent',
        titleFontSize: 20,
      },
      Drawer: {
        footerPaddingBlock: 16,
        footerPaddingInline: 24,
      },
      Menu: {
        itemBorderRadius: 999,
        itemSelectedBg: scheme.secondaryContainer,
        itemSelectedColor: scheme.onSecondaryContainer,
        itemHeight: 44,
        activeBarWidth: 0,
      },
      Tabs: {
        inkBarColor: scheme.primary,
        itemSelectedColor: scheme.primary,
        itemHoverColor: scheme.onSurface,
        horizontalItemPadding: '12px 16px',
      },
      Input: { paddingInline: 14, activeShadow: 'none' },
      InputNumber: { paddingInline: 14, activeShadow: 'none' },
      Select: { optionSelectedBg: scheme.secondaryContainer, optionSelectedFontWeight: 600 },
      Segmented: { itemSelectedBg: scheme.surfaceContainerLowest, trackBg: scheme.surfaceContainerHigh },
      Tag: { defaultBg: scheme.surfaceContainerHighest, defaultColor: scheme.onSurfaceVariant },
      Tooltip: { colorBgSpotlight: scheme.inverseSurface, colorTextLightSolid: scheme.inverseOnSurface },
      Pagination: { itemActiveBg: scheme.primary },
      Descriptions: { labelBg: scheme.surfaceContainer },
      Card: { headerBg: 'transparent' },
      Alert: { colorInfoBg: scheme.primaryContainer, colorInfoBorder: 'transparent' },
    },
  }
}
