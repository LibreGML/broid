import { InboxOutlined, WarningOutlined } from '@ant-design/icons'
import type { ReactNode } from 'react'

export function PageHeader({
  title,
  description,
  actions,
}: {
  title: ReactNode
  description?: ReactNode
  actions?: ReactNode
}) {
  return (
    <header className="page__head">
      <div className="page__head-text">
        <h1 className="md-headline-small">{title}</h1>
        {description ? (
          <p className="md-body-medium text-variant" style={{ marginTop: 4 }}>
            {description}
          </p>
        ) : null}
      </div>
      {actions ? <div className="page__head-actions">{actions}</div> : null}
    </header>
  )
}

export function Surface({
  title,
  actions,
  children,
  flat,
  padded = true,
  className = '',
}: {
  title?: ReactNode
  actions?: ReactNode
  children: ReactNode
  flat?: boolean
  padded?: boolean
  className?: string
}) {
  return (
    <section className={`surface${flat ? ' surface--flat' : ''} ${className}`}>
      {title ? (
        <div className="surface__head">
          <h3>{title}</h3>
          {actions ? <div className="surface__head-actions">{actions}</div> : null}
        </div>
      ) : null}
      <div className={padded ? 'surface__body' : ''}>{children}</div>
    </section>
  )
}

export type StatTone = 'primary' | 'tertiary' | 'success' | 'warning' | 'error'

export function StatCard({
  label,
  value,
  unit,
  icon,
  tone = 'primary',
  footer,
}: {
  label: ReactNode
  value: ReactNode
  unit?: string
  icon: ReactNode
  tone?: StatTone
  footer?: ReactNode
}) {
  return (
    <article className="stat">
      <div className="stat__top">
        <span className={`stat__icon stat__icon--${tone}`}>{icon}</span>
        <span className="stat__label">{label}</span>
      </div>
      <div className="stat__value">
        {value}
        {unit ? <small>{unit}</small> : null}
      </div>
      {footer ? <div className="stat__foot">{footer}</div> : null}
    </article>
  )
}

export type ChipTone = 'neutral' | 'success' | 'warning' | 'error' | 'info' | 'accent'

export function Chip({ tone = 'neutral', children }: { tone?: ChipTone; children: ReactNode }) {
  return <span className={`chip chip--${tone}`}>{children}</span>
}

export function EmptyState({
  title = '暂无数据',
  hint,
  icon,
}: {
  title?: string
  hint?: ReactNode
  icon?: ReactNode
}) {
  return (
    <div className="empty">
      <span className="empty__icon">{icon ?? <InboxOutlined />}</span>
      <span className="empty__title">{title}</span>
      {hint ? <span className="md-body-small">{hint}</span> : null}
    </div>
  )
}

/** 后端尚未提供能力时的说明条，让壳完整但不假装已实现 */
export function TodoNote({ children }: { children: ReactNode }) {
  return (
    <div className="todo-note">
      <WarningOutlined style={{ marginTop: 2 }} />
      <span>{children}</span>
    </div>
  )
}

export function KeyValue({ items }: { items: Array<{ k: ReactNode; v: ReactNode }> }) {
  return (
    <div className="kv">
      {items.map((it, i) => (
        <div className="kv__item" key={i}>
          <span className="kv__k">{it.k}</span>
          <span className="kv__v">{it.v}</span>
        </div>
      ))}
    </div>
  )
}
