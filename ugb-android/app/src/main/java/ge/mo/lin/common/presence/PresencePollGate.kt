package ge.mo.lin.common.presence

/**
 * 交友页在线点的 5s 轮询只在「前台 + 页面可见」时运行。
 * 退后台或切到别的 Tab 后继续轮询，既白耗流量，又会让绿点看起来常亮。
 */
class PresencePollGate {
    @Volatile private var foreground = false
    @Volatile private var hostVisible = false

    fun setForeground(value: Boolean) { foreground = value }

    fun setHostVisible(value: Boolean) { hostVisible = value }

    val shouldPoll: Boolean get() = foreground && hostVisible

    fun reset() {
        foreground = false
        hostVisible = false
    }
}
