import { useEffect, useState } from 'react'

/** 与 shell.css 窄屏断点对齐 */
export const MOBILE_BP = 820

export function useIsMobile(bp = MOBILE_BP): boolean {
  const [mobile, setMobile] = useState(() =>
    typeof window !== 'undefined' ? window.innerWidth <= bp : false,
  )

  useEffect(() => {
    const mq = window.matchMedia(`(max-width: ${bp}px)`)
    const apply = () => setMobile(mq.matches)
    apply()
    mq.addEventListener('change', apply)
    return () => mq.removeEventListener('change', apply)
  }, [bp])

  return mobile
}
