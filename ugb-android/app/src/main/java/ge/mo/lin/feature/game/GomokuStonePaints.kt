package ge.mo.lin.feature.game

/**
 * 棋子渐变的复用键。
 *
 * 原先 onDraw 里每个棋子都新建 2 个 RadialGradient 和 Paint（白子再加一个描边 Paint），
 * 19×19 满盘每帧就是两百多个对象，掉帧且触发 GC。把「同半径同颜色复用同一 shader」
 * 需要的键与局部平移量抽成纯逻辑，绘制时只 setLocalMatrix 平移。
 */
object GomokuStonePaints {
    /** 键：同一半径、同一配色只需建一次 shader。 */
    fun key(radiusPx: Float, color: Int): String = "$color@${radiusPx.toInt()}"

    /** shader 圆心相对棋子中心的偏移（左上高光），平移用。 */
    fun shaderOffset(radiusPx: Float): Float = -radiusPx * 0.35f
}
