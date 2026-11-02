import { useEffect, useLayoutEffect, useRef, useState, type ReactNode } from 'react'
import { createPortal } from 'react-dom'

/**
 * 自管浮层：不用 AntD Popover/Dropdown。
 * React 19 + rc-trigger 的 cloneElement 链会吞掉 click；浮层根节点一旦带 transform
 * 还会覆盖定位。这里用固定坐标 + body portal，开关完全由调用方控制。
 */
export function Flyout({
  open,
  onOpenChange,
  align = 'end',
  width = 280,
  labelledBy,
  children,
  trigger,
}: {
  open: boolean
  onOpenChange: (next: boolean) => void
  align?: 'start' | 'end'
  width?: number
  labelledBy?: string
  children: ReactNode
  trigger: ReactNode
}) {
  const triggerRef = useRef<HTMLDivElement>(null)
  const panelRef = useRef<HTMLDivElement>(null)
  const [pos, setPos] = useState({ top: 8, left: 8 })

  useLayoutEffect(() => {
    if (!open || !triggerRef.current) return
    const r = triggerRef.current.getBoundingClientRect()
    const left = align === 'end' ? r.right - width : r.left
    const maxLeft = window.innerWidth - width - 8
    setPos({
      top: Math.min(r.bottom + 10, window.innerHeight - 16),
      left: Math.max(8, Math.min(left, maxLeft)),
    })
  }, [open, align, width])

  useEffect(() => {
    if (!open) return
    const onPointer = (e: PointerEvent) => {
      const node = e.target as Node
      if (triggerRef.current?.contains(node) || panelRef.current?.contains(node)) return
      onOpenChange(false)
    }
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onOpenChange(false)
    }
    const onReposition = () => onOpenChange(false)
    document.addEventListener('pointerdown', onPointer)
    document.addEventListener('keydown', onKey)
    window.addEventListener('resize', onReposition)
    window.addEventListener('scroll', onReposition, true)
    return () => {
      document.removeEventListener('pointerdown', onPointer)
      document.removeEventListener('keydown', onKey)
      window.removeEventListener('resize', onReposition)
      window.removeEventListener('scroll', onReposition, true)
    }
  }, [open, onOpenChange])

  return (
    <>
      <div ref={triggerRef} className="flyout-trigger">
        {trigger}
      </div>
      {open
        ? createPortal(
            <div
              ref={panelRef}
              className="flyout"
              style={{ top: pos.top, left: pos.left, width }}
              role="menu"
              aria-labelledby={labelledBy}
            >
              <div className="flyout__panel">{children}</div>
            </div>,
            document.body,
          )
        : null}
    </>
  )
}
