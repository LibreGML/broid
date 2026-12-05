import { Component, type ErrorInfo, type ReactNode } from "react";

type Props = { fallback: ReactNode; children: ReactNode };
type State = { failed: boolean };

/** R3F 画布错误边界：WebGL 上下文丢失或 three 初始化失败时降级，而不是整页白屏（#62.4）。 */
export class CanvasErrorBoundary extends Component<Props, State> {
  state: State = { failed: false };

  static getDerivedStateFromError(): State {
    return { failed: true };
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    // 只记错误摘要：不把画布数据/用户内容写进控制台。
    console.warn("hero canvas failed, fallback shown", error.message, info.componentStack);
  }

  render() {
    return this.state.failed ? this.props.fallback : this.props.children;
  }
}
