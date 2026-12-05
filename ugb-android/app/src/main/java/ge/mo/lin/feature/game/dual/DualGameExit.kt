package ge.mo.lin.feature.game.dual

import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob

/**
 * 联机小游戏「退出」用的进程级 scope。
 *
 * 离房请求原先挂在 lifecycleScope：finish 一调，协程立刻被取消，服务端从没收到 leave，
 * 对手一直等一个已经走了的人。请求必须活到 Activity 销毁之后。
 */
object DualGameExit {
    val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
}
