import { Component, type ErrorInfo, type ReactNode } from 'react'
import { Button } from 'antd'
import { EmptyState } from './ui'

type Props = { children: ReactNode; resetKey?: string }
type State = { error: Error | null; reloading: boolean }

function isChunkError(error: Error | null): boolean {
  if (!error) return false
  return /Failed to fetch dynamically imported module|Loading chunk|Importing a module script failed/i.test(
    error.message,
  )
}

/**
 * 单页崩溃不得掀翻整个壳。按路由 key 重置，切页后自动恢复。
 * chunk 过期（部署后旧 hash）自动整页刷新一次。
 */
export class RouteErrorBoundary extends Component<Props, State> {
  state: State = { error: null, reloading: false }

  static getDerivedStateFromError(error: Error): Partial<State> {
    return { error }
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error('[RouteErrorBoundary]', error, info.componentStack)
    if (!isChunkError(error) || typeof sessionStorage === 'undefined') return
    const key = 'ugb-admin:chunk-reload'
    if (sessionStorage.getItem(key)) {
      sessionStorage.removeItem(key)
      return
    }
    sessionStorage.setItem(key, '1')
    this.setState({ reloading: true })
    window.location.reload()
  }

  componentDidUpdate(prev: Props) {
    if (prev.resetKey !== this.props.resetKey && this.state.error) {
      this.setState({ error: null, reloading: false })
    }
  }

  render() {
    if (this.state.reloading) {
      return (
        <div className="page">
          <EmptyState title="资源已更新" hint="正在加载最新版本…" />
        </div>
      )
    }
    if (!this.state.error) return this.props.children
    const chunk = isChunkError(this.state.error)
    return (
      <div className="page">
        <EmptyState
          title={chunk ? '资源版本已过期' : '页面渲染失败'}
          hint={
            chunk
              ? '刚完成部署，请刷新页面加载最新资源'
              : this.state.error.message || '该页发生未捕获异常，其它页面仍可使用'
          }
        />
        <div style={{ display: 'flex', justifyContent: 'center', gap: 12, marginTop: 16 }}>
          <Button type="primary" onClick={() => window.location.reload()}>
            刷新页面
          </Button>
          {!chunk ? (
            <Button onClick={() => this.setState({ error: null })}>重试本页</Button>
          ) : null}
        </div>
      </div>
    )
  }
}
