import { palette, type TonalPalette } from './tonal'

export type ThemeId = 'aurora' | 'ocean' | 'verdant'
export type ThemeMode = 'light' | 'dark'

export type ThemeSpec = {
  id: ThemeId
  label: string
  /** 导航与主题选择器上的取色点 */
  swatch: string
  primaryHue: number
  primaryChroma: number
  /** 第三色相对主色的角度偏移，MD3 默认 +60° */
  tertiaryShift: number
}

export const THEMES: ThemeSpec[] = [
  { id: 'aurora', label: '极光紫', swatch: '#8E6BFF', primaryHue: 292, primaryChroma: 0.17, tertiaryShift: 62 },
  { id: 'ocean', label: '深海蓝', swatch: '#3B7DFF', primaryHue: 254, primaryChroma: 0.16, tertiaryShift: 58 },
  { id: 'verdant', label: '青峦绿', swatch: '#1E9E78', primaryHue: 162, primaryChroma: 0.14, tertiaryShift: 64 },
]

export const DEFAULT_THEME: ThemeId = 'aurora'

/** MD3 色彩角色全集 + UGB 追加的 success/warning 语义对 */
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
}

function palettesFor(spec: ThemeSpec): Palettes {
  const h = spec.primaryHue
  return {
    p: palette(h, spec.primaryChroma),
    s: palette(h, spec.primaryChroma * 0.34),
    t: palette(h + spec.tertiaryShift, spec.primaryChroma * 0.8),
    e: palette(27, 0.18),
    // 中性色带一点主色相 —— MD3 的 surface 不是纯灰，这是整体「有温度」的来源
    n: palette(h, 0.006),
    nv: palette(h, 0.018),
    ok: palette(152, 0.13),
    warn: palette(78, 0.14),
  }
}

function lightScheme(q: Palettes): ColorScheme {
  return {
    primary: q.p(40),
    onPrimary: q.p(100),
    primaryContainer: q.p(90),
    onPrimaryContainer: q.p(10),
    inversePrimary: q.p(80),

    secondary: q.s(40),
    onSecondary: q.s(100),
    secondaryContainer: q.s(90),
    onSecondaryContainer: q.s(10),

    tertiary: q.t(40),
    onTertiary: q.t(100),
    tertiaryContainer: q.t(90),
    onTertiaryContainer: q.t(10),

    error: q.e(40),
    onError: q.e(100),
    errorContainer: q.e(90),
    onErrorContainer: q.e(10),

    success: q.ok(38),
    onSuccess: q.ok(100),
    successContainer: q.ok(90),
    onSuccessContainer: q.ok(10),

    warning: q.warn(38),
    onWarning: q.warn(100),
    warningContainer: q.warn(90),
    onWarningContainer: q.warn(10),

    background: q.n(98),
    onBackground: q.n(10),
    surface: q.n(98),
    onSurface: q.n(10),
    surfaceDim: q.n(87),
    surfaceBright: q.n(98),
    surfaceContainerLowest: q.n(100),
    surfaceContainerLow: q.n(96),
    surfaceContainer: q.n(94),
    surfaceContainerHigh: q.n(92),
    surfaceContainerHighest: q.n(90),
    surfaceVariant: q.nv(90),
    onSurfaceVariant: q.nv(30),

    outline: q.nv(50),
    outlineVariant: q.nv(80),
    scrim: q.n(0),
    shadow: q.n(0),
    inverseSurface: q.n(20),
    inverseOnSurface: q.n(95),
  }
}

function darkScheme(q: Palettes): ColorScheme {
  return {
    primary: q.p(80),
    onPrimary: q.p(20),
    primaryContainer: q.p(30),
    onPrimaryContainer: q.p(90),
    inversePrimary: q.p(40),

    secondary: q.s(80),
    onSecondary: q.s(20),
    secondaryContainer: q.s(30),
    onSecondaryContainer: q.s(90),

    tertiary: q.t(80),
    onTertiary: q.t(20),
    tertiaryContainer: q.t(30),
    onTertiaryContainer: q.t(90),

    error: q.e(80),
    onError: q.e(20),
    errorContainer: q.e(30),
    onErrorContainer: q.e(90),

    success: q.ok(80),
    onSuccess: q.ok(20),
    successContainer: q.ok(30),
    onSuccessContainer: q.ok(90),

    warning: q.warn(80),
    onWarning: q.warn(20),
    warningContainer: q.warn(30),
    onWarningContainer: q.warn(90),

    background: q.n(6),
    onBackground: q.n(90),
    surface: q.n(6),
    onSurface: q.n(90),
    surfaceDim: q.n(6),
    surfaceBright: q.n(24),
    surfaceContainerLowest: q.n(4),
    surfaceContainerLow: q.n(10),
    surfaceContainer: q.n(12),
    surfaceContainerHigh: q.n(17),
    surfaceContainerHighest: q.n(22),
    surfaceVariant: q.nv(30),
    onSurfaceVariant: q.nv(80),

    outline: q.nv(60),
    outlineVariant: q.nv(30),
    scrim: q.n(0),
    shadow: q.n(0),
    inverseSurface: q.n(90),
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

/** camelCase 角色名 → `--md-sys-color-on-surface` 形式的 CSS 变量名 */
export function cssVarName(role: string): string {
  return `--md-sys-color-${role.replace(/[A-Z]/g, (m) => `-${m.toLowerCase()}`)}`
}

export function applyScheme(root: HTMLElement, scheme: ColorScheme): void {
  for (const [role, value] of Object.entries(scheme)) {
    root.style.setProperty(cssVarName(role), value)
  }
}
