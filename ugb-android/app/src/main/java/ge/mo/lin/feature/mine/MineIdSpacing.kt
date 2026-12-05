package ge.mo.lin.feature.mine

/**
 * 「地区」行隐藏时 UID 不缩进，显示时才留 6dp 间距。
 * 历史代码在不同页面分别写了 0 / 6，容易一处漏改导致 UID 贴住地区文案。
 */
object MineIdSpacing {
    private const val GAP_DP = 6

    fun marginStartDp(ipVisible: Boolean): Int = if (ipVisible) GAP_DP else 0
}
