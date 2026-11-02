/**
 * MD3 色调调色板（tonal palette）生成。
 *
 * MD3 的 tone 0–100 是感知亮度，与 OKLCH 的 L 几乎线性对应，因此这里用 OKLCH
 * 取代 HCT：同样得到感知均匀的色阶，但不必引入 material-color-utilities。
 * 产出一律是 hex —— Ant Design 的调色算法（tinycolor）不认 oklch()。
 */

/** 色度在两端收敛，否则 tone 10/95 会脏成荧光色 */
const CHROMA_FALLOFF: Array<[number, number]> = [
  [0, 0],
  [10, 0.55],
  [20, 0.8],
  [30, 0.95],
  [40, 1],
  [60, 1],
  [70, 0.88],
  [80, 0.72],
  [90, 0.46],
  [95, 0.3],
  [99, 0.1],
  [100, 0],
]

function falloffAt(tone: number): number {
  for (let i = 1; i < CHROMA_FALLOFF.length; i += 1) {
    const [t1, f1] = CHROMA_FALLOFF[i]
    if (tone <= t1) {
      const [t0, f0] = CHROMA_FALLOFF[i - 1]
      const k = t1 === t0 ? 0 : (tone - t0) / (t1 - t0)
      return f0 + (f1 - f0) * k
    }
  }
  return 0
}

function gammaEncode(x: number): number {
  return x <= 0.0031308 ? 12.92 * x : 1.055 * Math.pow(x, 1 / 2.4) - 0.055
}

function clamp255(x: number): number {
  return Math.max(0, Math.min(255, Math.round(x * 255)))
}

function hex2(n: number): string {
  return n.toString(16).padStart(2, '0')
}

/** OKLCH → sRGB hex（超出色域时按通道截断，视觉上等同于去饱和） */
export function oklch(lPercent: number, chroma: number, hueDeg: number): string {
  const L = lPercent / 100
  const h = (hueDeg * Math.PI) / 180
  const a = chroma * Math.cos(h)
  const b = chroma * Math.sin(h)

  const l_ = L + 0.3963377774 * a + 0.2158037573 * b
  const m_ = L - 0.1055613458 * a - 0.0638541728 * b
  const s_ = L - 0.0894841775 * a - 1.291485548 * b
  const l3 = l_ * l_ * l_
  const m3 = m_ * m_ * m_
  const s3 = s_ * s_ * s_

  const r = 4.0767416621 * l3 - 3.3077115913 * m3 + 0.2309699292 * s3
  const g = -1.2684380046 * l3 + 2.6097574011 * m3 - 0.3413193965 * s3
  const bl = -0.0041960863 * l3 - 0.7034186147 * m3 + 1.707614701 * s3

  return `#${hex2(clamp255(gammaEncode(r)))}${hex2(clamp255(gammaEncode(g)))}${hex2(clamp255(gammaEncode(bl)))}`
}

export type TonalPalette = (tone: number) => string

export function palette(hue: number, chroma: number): TonalPalette {
  const cache = new Map<number, string>()
  return (tone: number) => {
    const hit = cache.get(tone)
    if (hit) return hit
    const value = oklch(tone, chroma * falloffAt(tone), hue)
    cache.set(tone, value)
    return value
  }
}

/** 叠加状态层：MD3 的 hover/focus/pressed 是 on-color 以固定透明度压在底色上 */
export function stateLayer(onColor: string, opacity: number): string {
  const n = parseInt(onColor.slice(1), 16)
  const r = (n >> 16) & 255
  const g = (n >> 8) & 255
  const b = n & 255
  return `rgba(${r}, ${g}, ${b}, ${opacity})`
}
