import { SearchOutlined } from '@ant-design/icons'
import { Modal } from 'antd'
import { useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { ALL_NAV_ITEMS } from './nav'
import { usePermissions } from '../stores/auth'

type Entry = {
  key: string
  perm: (typeof ALL_NAV_ITEMS)[number]['perm']
  label: string
  group: string
  path: string
  haystack: string
}

const ENTRIES: Entry[] = ALL_NAV_ITEMS.map((i) => ({
  key: i.path,
  perm: i.perm,
  label: i.label,
  group: i.group,
  path: i.path,
  haystack: `${i.label} ${i.group} ${i.keywords ?? ''} ${i.path}`.toLowerCase(),
}))

export function CommandPalette({ open, onClose }: { open: boolean; onClose: () => void }) {
  const navigate = useNavigate()
  const [query, setQuery] = useState('')
  const [cursor, setCursor] = useState(0)
  const inputRef = useRef<HTMLInputElement>(null)
  const listRef = useRef<HTMLDivElement>(null)
  const can = usePermissions()
  const entries = useMemo(() => ENTRIES.filter((e) => can(e.perm)), [can])

  const results = useMemo(() => {
    const needle = query.trim().toLowerCase()
    if (!needle) return entries.slice(0, 40)
    const tokens = needle.split(/\s+/)
    return entries.filter((e) => tokens.every((t) => e.haystack.includes(t))).slice(0, 40)
  }, [query, entries])

  useEffect(() => {
    if (!open) return
    setQuery('')
    setCursor(0)
    const id = window.setTimeout(() => inputRef.current?.focus(), 60)
    return () => window.clearTimeout(id)
  }, [open])

  useEffect(() => setCursor(0), [query])

  useEffect(() => {
    listRef.current?.querySelector('.cmdk__item--active')?.scrollIntoView({ block: 'nearest' })
  }, [cursor])

  const go = (path: string) => {
    navigate(path)
    onClose()
  }

  return (
    <Modal
      open={open}
      onCancel={onClose}
      footer={null}
      closable={false}
      width={620}
      destroyOnClose
      styles={{ body: { padding: 0 }, content: { padding: 0, overflow: 'hidden' } }}
    >
      <div
        onKeyDown={(e) => {
          if (e.key === 'ArrowDown') {
            e.preventDefault()
            setCursor((c) => Math.min(c + 1, results.length - 1))
          } else if (e.key === 'ArrowUp') {
            e.preventDefault()
            setCursor((c) => Math.max(c - 1, 0))
          } else if (e.key === 'Enter' && results[cursor]) {
            e.preventDefault()
            go(results[cursor].path)
          }
        }}
      >
        <div className="cmdk__input">
          <SearchOutlined style={{ fontSize: 18, color: 'var(--md-sys-color-on-surface-variant)' }} />
          <input
            ref={inputRef}
            value={query}
            placeholder="搜索页面、功能域…"
            onChange={(e) => setQuery(e.target.value)}
            aria-label="命令面板搜索"
          />
        </div>
        <div className="cmdk__list" ref={listRef}>
          {results.length === 0 ? (
            <div className="cmdk__empty">
              没有匹配「{query}」的页面
              <div className="md-body-small" style={{ marginTop: 6 }}>
                试试「用户」「流水」「审核」「公告」
              </div>
            </div>
          ) : (
            results.map((e, i) => (
              <button
                key={e.key}
                type="button"
                className={`cmdk__item${i === cursor ? ' cmdk__item--active' : ''}`}
                onMouseEnter={() => setCursor(i)}
                onClick={() => go(e.path)}
              >
                <span style={{ fontWeight: 500 }}>{e.label}</span>
                <span className="md-body-small text-variant">{e.group}</span>
                <span className="cmdk__item-path">{e.path}</span>
              </button>
            ))
          )}
        </div>
      </div>
    </Modal>
  )
}
