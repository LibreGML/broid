const THEME_ORIGIN_PROPERTIES = [
  '--theme-origin-x',
  '--theme-origin-y',
  '--theme-reveal-radius',
] as const

/** 将主题切换的圆形揭幕动画锚定到用户刚触摸/点击的控件。 */
export function primeThemeTransition(origin: HTMLElement): void {
  const rect = origin.getBoundingClientRect()
  const x = rect.left + rect.width / 2
  const y = rect.top + rect.height / 2
  const farthestX = Math.max(x, window.innerWidth - x)
  const farthestY = Math.max(y, window.innerHeight - y)
  const radius = Math.ceil(Math.hypot(farthestX, farthestY))
  const root = document.documentElement

  root.style.setProperty('--theme-origin-x', `${x}px`)
  root.style.setProperty('--theme-origin-y', `${y}px`)
  root.style.setProperty('--theme-reveal-radius', `${radius}px`)
}

export function clearThemeTransitionOrigin(): void {
  const root = document.documentElement
  THEME_ORIGIN_PROPERTIES.forEach((property) => root.style.removeProperty(property))
}
