import { InboxOutlined, WarningOutlined } from '@ant-design/icons'
import type { CSSProperties, ReactNode } from 'react'
import { useLocation } from 'react-router-dom'
import { ALL_NAV_ITEMS } from '../shell/nav'

/**
 * PageHeader —— 页面自带头。
 *
 * 没有全局标题栏之后，页名与所属域由每页自己承担：
 * 域（小号大写）+ 页名（大标题）+ 说明 + 右侧操作，四段间距都来自 --gap-*。
 */
export function PageHeader({
  title,
  description,
  actions,
  eyebrow,
}: {
  title: ReactNode
  description?: ReactNode
  actions?: ReactNode
  eyebrow?: ReactNode
}) {
  const location = useLocation()
  const item = ALL_NAV_ITEMS.find((i) => i.path === location.pathname)
  const crumb = eyebrow ?? item?.group

  return (
    <header className="page__head">
      <div className="page__head-text">
        {crumb ? (
          <div className="page__eyebrow">
            <span className="page__crumb-dot" aria-hidden />
            {crumb}
          </div>
        ) : null}
        <h1 className="page__title">{title}</h1>
        {description ? <p className="page__desc">{description}</p> : null}
      </div>
      {actions ? <div className="page__head-actions">{actions}</div> : null}
    </header>
  )
}

/** 玻璃面板：容器色 glass + 0.5dp 描边 + 近零投影，层次靠色阶 */
export function Surface({
  title,
  actions,
  children,
  flat,
  padded = true,
  className = '',
  subtitle,
}: {
  title?: ReactNode
  subtitle?: ReactNode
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
          <div style={{ minWidth: 0 }}>
            <h3>{title}</h3>
            {subtitle ? (
              <div className="md-body-small text-variant" style={{ marginTop: 2, fontWeight: 400 }}>
                {subtitle}
              </div>
            ) : null}
          </div>
          {actions ? <div className="surface__head-actions">{actions}</div> : null}
        </div>
      ) : null}
      <div className={padded ? 'surface__body' : ''}>{children}</div>
    </section>
  )
}

export type StatTone = 'primary' | 'tertiary' | 'success' | 'warning' | 'error'

/** 指标卡：44dp 圆图标底 + 大号等宽数字 + 右上角色雾 */
export function StatCard({
  label,
  value,
  unit,
  icon,
  tone = 'primary',
  footer,
  delta,
  hint,
}: {
  label: ReactNode
  value: ReactNode
  unit?: string
  icon: ReactNode
  tone?: StatTone
  footer?: ReactNode
  /** 与上期的变化百分比；正数绿、负数红，0 不显示 */
  delta?: number | null
  hint?: ReactNode
}) {
  const showDelta = typeof delta === 'number' && Number.isFinite(delta) && delta !== 0
  return (
    <article className="stat">
      <div className="stat__top">
        <span className={`stat__icon stat__icon--${tone}`}>{icon}</span>
        <span className="stat__label">{label}</span>
        {showDelta ? (
          <span className={`stat__delta${delta! < 0 ? ' stat__delta--down' : ''}`}>
            {delta! > 0 ? '▲' : '▼'} {Math.abs(delta!).toFixed(1)}%
          </span>
        ) : null}
      </div>
      <div className="stat__value">
        {value}
        {unit ? <small>{unit}</small> : null}
      </div>
      {footer ? <div className="stat__foot">{footer}</div> : null}
      {hint ? <div className="stat__hint">{hint}</div> : null}
    </article>
  )
}

export type ChipTone = 'neutral' | 'success' | 'warning' | 'error' | 'info' | 'accent'

export function Chip({ tone = 'neutral', children }: { tone?: ChipTone; children: ReactNode }) {
  return <span className={`chip chip--${tone}`}>{children}</span>
}

/** 细进度条：用于额度/占比，轨道玻璃底、值用渐变 */
export function MeterBar({
  value,
  max = 100,
  tone = 'primary',
  label,
  hint,
  style,
}: {
  value: number
  max?: number
  tone?: StatTone
  label?: ReactNode
  hint?: ReactNode
  style?: CSSProperties
}) {
  const pct = max > 0 ? Math.max(0, Math.min(100, (value / max) * 100)) : 0
  return (
    <div className="meter" style={style}>
      {label || hint ? (
        <div className="meter__head">
          {label ? <span className="meter__label">{label}</span> : null}
          {hint ? <span className="meter__hint num">{hint}</span> : null}
        </div>
      ) : null}
      <div
        className="meter__track"
        role="progressbar"
        aria-valuenow={Math.round(pct)}
        aria-valuemin={0}
        aria-valuemax={100}
      >
        <div className={`meter__fill meter__fill--${tone}`} style={{ width: `${pct}%` }} />
      </div>
    </div>
  )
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

/** 健康检查行：左侧状态点 + 名称 + 右侧胶囊 */
export function HealthRow({
  label,
  ok,
  hint,
}: {
  label: string
  ok: boolean
  hint?: string
}) {
  return (
    <div className="health-row">
      <span className={`health-row__dot${ok ? ' health-row__dot--ok' : ' health-row__dot--bad'}`} />
      <span className="health-row__label">{label}</span>
      {hint ? <span className="health-row__hint md-body-small">{hint}</span> : null}
      <Chip tone={ok ? 'success' : 'error'}>{ok ? '正常' : '异常'}</Chip>
    </div>
  )
}
