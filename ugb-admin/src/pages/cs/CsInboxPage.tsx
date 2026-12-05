import { SendOutlined, UserOutlined } from '@ant-design/icons'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { App, Avatar, Button, Input, Skeleton } from 'antd'
import { useEffect, useMemo, useRef, useState } from 'react'
import { api } from '../../api/admin'
import { ApiError } from '../../api/http'
import { Chip, EmptyState, PageHeader } from '../../components/ui'
import './cs.css'

export default function CsInboxPage() {
  const { message, modal } = App.useApp()
  const qc = useQueryClient()
  const [activeKey, setActiveKey] = useState<string | null>(null)
  const [draft, setDraft] = useState('')
  const [filter, setFilter] = useState('')
  const endRef = useRef<HTMLDivElement>(null)

  const threads = useQuery({
    queryKey: ['cs-threads'],
    queryFn: api.csThreads,
    refetchInterval: 20_000,
  })

  const messages = useQuery({
    queryKey: ['cs-messages', activeKey],
    queryFn: () => api.csMessages(activeKey!),
    enabled: !!activeKey,
    refetchInterval: 10_000,
  })

  const reply = useMutation({
    mutationFn: (content: string) => api.csReply(activeKey!, content),
    onSuccess: () => {
      setDraft('')
      void qc.invalidateQueries({ queryKey: ['cs-messages', activeKey] })
      void qc.invalidateQueries({ queryKey: ['cs-threads'] })
    },
    onError: (e) => message.error(e instanceof ApiError ? e.message : '发送失败'),
  })

  const close = useMutation({
    mutationFn: () => api.csClose(activeKey!),
    onSuccess: () => {
      message.success('会话已关闭')
      void qc.invalidateQueries({ queryKey: ['cs-threads'] })
      void qc.invalidateQueries({ queryKey: ['cs-messages', activeKey] })
    },
    onError: (e) => message.error(e instanceof ApiError ? e.message : '操作失败'),
  })

  const list = useMemo(() => {
    const all = threads.data ?? []
    const needle = filter.trim().toLowerCase()
    if (!needle) return all
    return all.filter((t) =>
      `${t.userId ?? ''} ${t.guestId ?? ''} ${t.lastContent} ${t.category}`
        .toLowerCase()
        .includes(needle),
    )
  }, [threads.data, filter])

  useEffect(() => {
    if (!activeKey && list.length) setActiveKey(list[0].key)
  }, [list, activeKey])

  useEffect(() => {
    endRef.current?.scrollIntoView({ behavior: 'smooth', block: 'end' })
  }, [messages.data])

  const active = list.find((t) => t.key === activeKey)

  const send = () => {
    const text = draft.trim()
    // 发送中再按一次 Ctrl+Enter 会重复入库：先早退，按钮同时置灰（#57）。
    if (!text || !activeKey || reply.isPending) return
    reply.mutate(text)
  }

  return (
    <div className="page page--fill">
      <PageHeader
        title="客服工作台"
        description="左侧为最近会话，右侧为消息时间线；坐席回复以 agent 身份入库"
      />

      <div className="cs">
        <aside className="cs__list">
          <div className="cs__search">
            <Input.Search
              allowClear
              placeholder="搜索用户 / 内容"
              onSearch={setFilter}
              onChange={(e) => {
                if (!e.target.value) setFilter('')
              }}
            />
          </div>
          <div className="cs__scroll">
            {threads.isLoading ? (
              <div style={{ padding: 16 }}>
                <Skeleton active paragraph={{ rows: 6 }} />
              </div>
            ) : list.length === 0 ? (
              <EmptyState title="没有会话" />
            ) : (
              list.map((t) => (
                <button
                  key={t.key}
                  type="button"
                  className={`cs__thread${t.key === activeKey ? ' cs__thread--active' : ''}`}
                  onClick={() => setActiveKey(t.key)}
                >
                  <Avatar size={38} icon={<UserOutlined />} className="cs__avatar" />
                  <span className="cs__thread-main">
                    <span className="cs__thread-top">
                      <b>{t.userId ? `用户 ${t.userId}` : `访客 ${t.guestId ?? '匿名'}`}</b>
                      <span className="cs__time">{String(t.lastAt ?? '').slice(5, 16).replace('T', ' ')}</span>
                    </span>
                    <span className="cs__preview">{t.lastContent || '（无内容）'}</span>
                  </span>
                  {!t.open ? <Chip tone="neutral">已关闭</Chip> : null}
                </button>
              ))
            )}
          </div>
        </aside>

        <section className="cs__panel">
          {!activeKey ? (
            <EmptyState title="选择左侧会话开始处理" />
          ) : (
            <>
              <header className="cs__panel-head">
                <div>
                  <div className="md-title-medium">
                    {active?.userId ? `用户 ${active.userId}` : `访客 ${active?.guestId ?? ''}`}
                  </div>
                  <div className="md-body-small text-variant">
                    分类 {active?.category || '未分类'} · 线程 {activeKey}
                  </div>
                </div>
                <Button
                  danger
                  onClick={() =>
                    modal.confirm({
                      title: `关闭会话 ${activeKey}`,
                      content: '关闭后会向用户发送一条系统提示。',
                      okText: '关闭会话',
                      cancelText: '取消',
                      okButtonProps: { danger: true },
                      onOk: () => close.mutateAsync(),
                    })
                  }
                >
                  关闭会话
                </Button>
              </header>

              <div className="cs__messages">
                {messages.isLoading ? (
                  <Skeleton active paragraph={{ rows: 8 }} />
                ) : (
                  <>
                    {(messages.data ?? []).map((m) => (
                      <div
                        key={m.id}
                        className={`cs__bubble-row${m.role === 'agent' ? ' cs__bubble-row--me' : ''}`}
                      >
                        <div className={`cs__bubble${m.role === 'agent' ? ' cs__bubble--me' : ''}`}>
                          {m.content}
                          <span className="cs__bubble-time">
                            {String(m.createdAt ?? '').slice(5, 16).replace('T', ' ')}
                          </span>
                        </div>
                      </div>
                    ))}
                    <div ref={endRef} />
                  </>
                )}
              </div>

              <footer className="cs__composer">
                <Input.TextArea
                  value={draft}
                  onChange={(e) => setDraft(e.target.value)}
                  placeholder="输入回复内容，Ctrl + Enter 发送"
                  autoSize={{ minRows: 2, maxRows: 5 }}
                  onKeyDown={(e) => {
                    if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
                      e.preventDefault()
                      if (reply.isPending) return
                      send()
                    }
                  }}
                />
                <Button
                  type="primary"
                  icon={<SendOutlined />}
                  loading={reply.isPending}
                  disabled={!draft.trim() || reply.isPending}
                  onClick={send}
                >
                  发送
                </Button>
              </footer>
            </>
          )}
        </section>
      </div>
    </div>
  )
}
