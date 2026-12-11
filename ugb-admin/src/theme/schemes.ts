import { palette, type TonalPalette } from './tonal'

/**
 * 主题：与 GMLocation「雾蓝」色板同族。
 * 六档主色取自参考截图（雾蓝/黛青/暮紫/松石/琥珀/石墨），
 * 中性色统一带主色相、低彩度——这是「有温度但不脏」的来源。
 */
export type ThemeId = 'mist' | 'jing' | 'plum' | 'jade' | 'amber' | 'graphite'
export type ThemeMode = 'light' | 'dark'

export type ThemeSpec = {
  id: ThemeId
  label: string
  /** 选择器上的取色点 */
  swatch: string
  primaryHue: number
  primaryChroma: number
  /** 第三色相对主色的角度偏移 */
  tertiaryShift: number
}

export const THEMES: ThemeSpec[] = [
  // 雾蓝 #4B67B4 —— GMLocation 品牌主色
  { id: 'mist', label: '雾蓝', swatch: '#4B67B4', primaryHue: 262, primaryChroma: 0.135, tertiaryShift: 88 },
  // 黛青 #5AA0C8
  { id: 'jing', label: '黛青', swatch: '#5AA0C8', primaryHue: 232, primaryChroma: 0.11, tertiaryShift: 74 },
  // 暮紫 #9A86C4
  { id: 'plum', label: '暮紫', swatch: '#9A86C4', primaryHue: 302, primaryChroma: 0.105, tertiaryShift: 62 },
  // 松石 #63B49C
  { id: 'jade', label: '松石', swatch: '#63B49C', primaryHue: 168, primaryChroma: 0.1, tertiaryShift: 70 },
  // 琥珀 #C8995E
  { id: 'amber', label: '琥珀', swatch: '#C8995E', primaryHue: 68, primaryChroma: 0.1, tertiaryShift: 96 },
  // 石墨 #8E96A6
  { id: 'graphite', label: '石墨', swatch: '#8E96A6', primaryHue: 258, primaryChroma: 0.025, tertiaryShift: 84 },
]

export const DEFAULT_THEME: ThemeId = 'mist'

export type ColorScheme = Record<string, string>

type Palettes = {
  p: TonalPalette
  s: TonalPalette
  t: TonalPalette
  e: TonalPalette
  n: TonalPalette
  nv: TonalPalette
  ok: TonalPalette
  warn: TonalPalette
  /** 零彩度的纯中性灰：控件描边/分隔线用 */
  neutral: TonalPalette
  /** 白天偏蓝的页面底（与主色同色相、极低彩度） */
  bgLight: TonalPalette
  /** 夜间偏紫的页面底（色相往紫偏 40°、低彩度） */
  bgDark: TonalPalette
}

function palettesFor(spec: ThemeSpec): Palettes {
  const h = spec.primaryHue
  return {
    p: palette(h, spec.primaryChroma),
    s: palette(h, spec.primaryChroma * 0.36),
    t: palette(h + spec.tertiaryShift, spec.primaryChroma * 0.8),
    // 状态色：错误保持红系色相，成功/警告保留语义色相，只降彩度贴雾蓝底
    e: palette(25, 0.12),
    // 中性色只留一丝色温：太大会让整页看起来像「染了一层主题色」
    n: palette(h, 0.0035),
    nv: palette(h, 0.009),
    // 页面底与表面：零彩度纯灰，换主题时底色不变色，避免「忽然一层蓝/紫」
    neutral: palette(h, 0),
    // 页面最底层底色：原 neutral 是零彩度纯灰，底色永远发灰、没有品牌感。
    // 按用户要求：白天偏蓝的白（与主色同色相、极低彩度），
    // 夜间偏紫的黑（色相往紫偏 40°、低彩度）。
    bgLight: palette(h, 0.022),
    bgDark: palette(h + 40, 0.03),
    ok: palette(152, 0.1),
    warn: palette(72, 0.11),
  }
}

/**
 * 浅色：背景用雾蓝双色（EBF1FE → F6F7FC）。
 * surface 取 n(98)，container 逐级压暗 96/94/92/90，
 * 与 gm_bg_top / gm_surface / gm_surface_variant 对齐。
 */
function lightScheme(q: Palettes): ColorScheme {
  return {
    primary: q.p(44),
    onPrimary: q.p(100),
    primaryContainer: q.p(91),
    onPrimaryContainer: q.p(20),
    inversePrimary: q.p(78),

    secondary: q.s(45),
    onSecondary: q.s(100),
    secondaryContainer: q.s(92),
    onSecondaryContainer: q.s(22),

    tertiary: q.t(42),
    onTertiary: q.t(100),
    tertiaryContainer: q.t(91),
    onTertiaryContainer: q.t(18),

    error: q.e(48),
    onError: q.e(100),
    errorContainer: q.e(93),
    onErrorContainer: q.e(20),

    success: q.ok(42),
    onSuccess: q.ok(100),
    successContainer: q.ok(92),
    onSuccessContainer: q.ok(18),

    warning: q.warn(45),
    onWarning: q.warn(100),
    warningContainer: q.warn(93),
    onWarningContainer: q.warn(18),

    /* 页面底与表面：白天偏蓝的白（像 QQ 安卓版的浅蓝底），
       用主色相 + 极低彩度，不再是零彩度纯灰。 */
    background: q.bgLight(96),
    onBackground: q.nv(20),
    surface: q.bgLight(98),
    onSurface: q.nv(20),
    surfaceDim: q.neutral(88),
    surfaceBright: q.neutral(100),
    surfaceContainerLowest: q.neutral(100),
    surfaceContainerLow: q.neutral(97),
    surfaceContainer: q.neutral(94),
    surfaceContainerHigh: q.neutral(92),
    surfaceContainerHighest: q.neutral(90),
    surfaceVariant: q.neutral(92),
    onSurfaceVariant: q.nv(40),

    outline: q.nv(66),
    outlineVariant: q.nv(84),
    scrim: q.n(0),
    shadow: q.n(0),
    inverseSurface: q.n(22),
    inverseOnSurface: q.n(96),
  }
}

/**
 * 深色：页面底色 = 雾蓝夜（1D222C → 1B1C23）。
 * 层级靠「越高越亮」，最低容器 4、最高 22，与 GM 深色卡一致。
 */
function darkScheme(q: Palettes): ColorScheme {
  return {
    primary: q.p(82),
    onPrimary: q.p(18),
    primaryContainer: q.p(32),
    onPrimaryContainer: q.p(92),
    inversePrimary: q.p(44),

    secondary: q.s(82),
    onSecondary: q.s(18),
    secondaryContainer: q.s(30),
    onSecondaryContainer: q.s(92),

    tertiary: q.t(84),
    onTertiary: q.t(18),
    tertiaryContainer: q.t(30),
    onTertiaryContainer: q.t(92),

    error: q.e(82),
    onError: q.e(16),
    errorContainer: q.e(30),
    onErrorContainer: q.e(92),

    success: q.ok(82),
    onSuccess: q.ok(16),
    successContainer: q.ok(28),
    onSuccessContainer: q.ok(92),

    warning: q.warn(84),
    onWarning: q.warn(16),
    warningContainer: q.warn(28),
    onWarningContainer: q.warn(92),

    /* 深色底：用户要求偏紫的黑（不再是中性深灰），
       色相往紫偏 40°；tone 仍取 11/13 保证面板与底有色阶层次，
       太黑（tone < 8）会让面板与底色糊成一片。 */
    background: q.bgDark(11),
    onBackground: q.nv(91),
    surface: q.bgDark(13),
    onSurface: q.nv(91),
    surfaceDim: q.neutral(13),
    surfaceBright: q.neutral(30),
    surfaceContainerLowest: q.neutral(11),
    surfaceContainerLow: q.neutral(17),
    surfaceContainer: q.neutral(19),
    surfaceContainerHigh: q.neutral(22),
    surfaceContainerHighest: q.neutral(26),
    surfaceVariant: q.neutral(26),
    onSurfaceVariant: q.nv(80),

    outline: q.nv(50),
    outlineVariant: q.nv(26),
    scrim: q.n(0),
    shadow: q.n(0),
    inverseSurface: q.n(91),
    inverseOnSurface: q.n(20),
  }
}

const cache = new Map<string, ColorScheme>()

export function schemeOf(id: ThemeId, mode: ThemeMode): ColorScheme {
  const key = `${id}:${mode}`
  const hit = cache.get(key)
  if (hit) return hit
  const spec = THEMES.find((t) => t.id === id) ?? THEMES[0]
  const q = palettesFor(spec)
  const scheme = mode === 'dark' ? darkScheme(q) : lightScheme(q)
  cache.set(key, scheme)
  return scheme
}

/** camelCase 角色名 → `--md-sys-color-on-surface` */
export function cssVarName(role: string): string {
  return `--md-sys-color-${role.replace(/[A-Z]/g, (m) => `-${m.toLowerCase()}`)}`
}

/**
 * 写入色彩角色，同时派生出页面背景渐变与品牌渐变。
 * 背景渐变直接对应 GMLocation 的 gm_bg_top → gm_bg_bottom。
 */
export function applyScheme(root: HTMLElement, scheme: ColorScheme): void {
  for (const [role, value] of Object.entries(scheme)) {
    root.style.setProperty(cssVarName(role), value)
  }
  // 页面底：顶部主色微晕 → 底部中性，与原生 gm_bg 竖向渐变同构
  // 页面底：纯中性单色（不掺任何主题色相）。
  // 之前顶部用 primaryContainer，等于给整页糊了一条彩色顶带，非常突兀。
  root.style.setProperty('--gm-bg-gradient', scheme.background)
  // 品牌渐变：主色 → 第三色，用于 logo 与强调胶囊。
  // 必须取「深色端」做底：深色模式的 primary 是浅色端（tone 82），
  // 直接拿来当底会让白色 logo 字几乎看不见，所以这里统一压到 primaryContainer 的色相深度。
  root.style.setProperty(
    '--gm-brand-gradient',
    `linear-gradient(135deg, ${scheme.primary} 0%, ${scheme.tertiary} 100%)`,
  )
  // 独立的「品牌深底」：logo 方块与强调胶囊始终用这一层，保证白字对比度
  root.style.setProperty(
    '--gm-brand-solid',
    `linear-gradient(135deg, color-mix(in srgb, ${scheme.primary} 74%, #0b1220) 0%, color-mix(in srgb, ${scheme.tertiary} 62%, #0b1220) 100%)`,
  )
  root.style.setProperty(
    '--gm-brand-solid-text',
    '#ffffff',
  )
}
