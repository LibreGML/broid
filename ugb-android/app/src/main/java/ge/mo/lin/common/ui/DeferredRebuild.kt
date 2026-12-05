package ge.mo.lin.common.ui

/**
 * 卡片堆在飞卡动画期间收到 submit/rebuild 时不能立刻 removeAllViews，
 * 否则正在飞的卡片被抽走、动画结束又重复推进。改为排队，动画结束只推进一次。
 */
class DeferredRebuild {
    private var animating = false
    private var pending = false

    fun beginAnimation() { animating = true }

    /** @return true 表示动画期间有排队的重建，调用方应在结束后执行一次。 */
    fun endAnimation(): Boolean {
        animating = false
        val had = pending
        pending = false
        return had
    }

    /** @return true 表示现在可以执行；false 表示动画中，已排队等动画结束后执行。 */
    fun request(): Boolean {
        if (animating) {
            pending = true
            return false
        }
        return true
    }

    fun cancel() {
        animating = false
        pending = false
    }
}
