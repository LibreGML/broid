import { theme as antdTheme, type ThemeConfig } from 'antd'
import type { ColorScheme, ThemeMode } from './schemes'

/**
 * 色彩角色 → Ant Design 5 token。
 * 与 GMLocation 同族：容器底用 glass/solid，圆角 24/28，控件 44dp。
 * 只映射语义层；形状细节与状态层留给 antd-md3.css。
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
      colorBgMask: isDark ? 'rgba(0, 0, 0, 0.55)' : 'rgba(16, 26, 46, 0.28)',

      colorTextBase: scheme.onSurface,
      colorText: scheme.onSurface,
      colorTextSecondary: scheme.onSurfaceVariant,
      colorTextTertiary: scheme.onSurfaceVariant,
      colorTextQuaternary: scheme.outline,
      colorTextPlaceholder: scheme.onSurfaceVariant,

      colorBorder: scheme.outlineVariant,
      colorBorderSecondary: scheme.outlineVariant,
      colorSplit: scheme.outlineVariant,

      colorFillQuaternary: scheme.surfaceContainer,
      colorFillTertiary: scheme.surfaceContainerHigh,
      colorFillSecondary: scheme.surfaceContainerHigh,
      colorFill: scheme.surfaceContainerHighest,

      fontFamily: 'var(--md-font-sans)',
      fontFamilyCode: 'var(--md-font-mono)',
      fontSize: 14,

      // 形状与 --md-shape-*（8/12/16/24/28/999）对齐；控件整体走胶囊
      borderRadius: 16,
      borderRadiusLG: 24,
      borderRadiusSM: 12,
      borderRadiusXS: 8,

      controlHeight: 40,
      controlHeightLG: 50,
      controlHeightSM: 30,

      lineWidth: 1,
      wireframe: false,

      // MD3 时长与曲线
      motionDurationFast: '0.14s',
      motionDurationMid: '0.24s',
      motionDurationSlow: '0.36s',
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
        fontWeight: 560,
        paddingInline: 22,
        paddingInlineLG: 26,
        borderRadius: 999,
        borderRadiusLG: 999,
        borderRadiusSM: 999,
      },
      Table: {
        headerBg: 'transparent',
        headerColor: scheme.onSurfaceVariant,
        headerSplitColor: 'transparent',
        borderColor: 'transparent',
        rowHoverBg: 'transparent', // hover 由 table.css 状态层接管
        rowSelectedBg: scheme.primaryContainer,
        rowSelectedHoverBg: scheme.primaryContainer,
        cellPaddingBlock: 12,
        cellPaddingInline: 16,
        cellPaddingBlockSM: 8,
        cellPaddingInlineSM: 14,
        footerBg: 'transparent',
        stickyScrollBarBg: scheme.outlineVariant,
        // 表格自身圆角必须为 0：AntD 用 CSS-in-JS 运行时注入这几个 token，
        // 优先级高于 table.css 里的静态规则（这就是前几轮怎么改都改不掉的
        // 真正原因）。设置成 0 之后，表头首格不再被切出圆弧，ID 列与普通列一致。
        // 卡片（.dt）的圆角、边框、搜索栏、分页都不在这里，不受影响。
        headerBorderRadius: 0,
        borderRadius: 0,
        borderRadiusLG: 0,
        borderRadiusSM: 0,
      },
      Modal: {
        contentBg: 'var(--gm-overlay)',
        headerBg: 'transparent',
        titleFontSize: 20,
      },
      Drawer: {
        footerPaddingBlock: 16,
        footerPaddingInline: 24,
      },
      Menu: {
        itemBorderRadius: 999,
        itemSelectedBg: scheme.primaryContainer,
        itemSelectedColor: scheme.onPrimaryContainer,
        itemHeight: 46,
        activeBarWidth: 0,
      },
      Tabs: {
        inkBarColor: scheme.primary,
        itemSelectedColor: scheme.primary,
        itemHoverColor: scheme.onSurface,
        horizontalItemPadding: '12px 16px',
      },
      // 输入框是 999 全圆角胶囊：左右内边距必须大于圆弧半径的视觉占比，
      // 否则文字落在圆弧里，看着就是「贴着边框」。16px 在 40px 高的胶囊里
      // 明显偏紧（水平圆弧半径 20px），这里放到 22px 并补上下留白。
      Input: {
        paddingInline: 26,
        paddingBlock: 12,
        activeShadow: 'none',
        // 输入框是方形直角（不是胶囊），留白放到 26 才不显挤
        borderRadius: 0,
        borderRadiusLG: 0,
      },
      InputNumber: { paddingInline: 26, paddingBlock: 12, activeShadow: 'none' },
      Select: {
        optionSelectedBg: scheme.primaryContainer,
        optionSelectedFontWeight: 620,
        // 选择器与输入框同为方形直角
        borderRadius: 0,
        borderRadiusLG: 0,
      },
      Segmented: {
        itemSelectedBg: 'var(--gm-overlay)',
        trackBg: 'transparent',
        borderRadius: 999,
        borderRadiusLG: 999,
        borderRadiusSM: 999,
      },
      Tag: { defaultBg: scheme.surfaceContainerHigh, defaultColor: scheme.onSurfaceVariant },
      Tooltip: {
        colorBgSpotlight: scheme.inverseSurface,
        colorTextLightSolid: scheme.inverseOnSurface,
        borderRadius: 12,
      },
      Pagination: { itemActiveBg: scheme.primary, borderRadius: 999 },
      Descriptions: { labelBg: scheme.surfaceContainer },
      Card: { headerBg: 'transparent', borderRadiusLG: 24 },
      Alert: {
        colorInfoBg: 'transparent',
        colorInfoBorder: 'transparent',
        borderRadiusLG: 24,
      },
      Message: { contentBg: scheme.inverseSurface },
      Notification: { borderRadiusLG: 24 },
    },
  }
}
