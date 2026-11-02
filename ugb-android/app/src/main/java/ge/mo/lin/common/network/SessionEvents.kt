package ge.mo.lin.common.network

import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.asSharedFlow

object SessionEvents {
    /** replay=1：Main 在二级页时过期也能在回到前台后收到，避免卡在无 token 的首页空态。 */
    private val mutableExpired = MutableSharedFlow<SessionExpiry>(
        replay = 1,
        extraBufferCapacity = 1,
        onBufferOverflow = kotlinx.coroutines.channels.BufferOverflow.DROP_OLDEST,
    )
    val expired = mutableExpired.asSharedFlow()

    fun notifyExpired(clearedGeneration: Long) {
        mutableExpired.tryEmit(SessionExpiry(clearedGeneration))
    }
}

/** A replayed event belongs only to the precise logout tombstone that emitted it. */
data class SessionExpiry(val clearedGeneration: Long) {
    fun shouldRedirect(current: TokenSnapshot, hasSession: Boolean): Boolean =
        !hasSession && current.generation == clearedGeneration
}
