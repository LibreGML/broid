package ge.mo.lin.common.realtime

import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch

/**
 * 单聊「正在输入」发送侧：有字才 start，停打/清空/主动 stop 发 stop；
 * 打字中每 [KEEPALIVE_MS] 再发 start 保活。失败静默。
 */
class ChatTypingEmitter(
    private val scope: CoroutineScope,
    private val send: suspend (state: String) -> Unit,
) {
    companion object {
        const val IDLE_STOP_MS = 3_000L
        const val KEEPALIVE_MS = 3_000L
        /** 对端无 keep-alive 后收起气泡 */
        const val PEER_HIDE_MS = 5_000L
    }

    @Volatile
    private var active = false
    private var idleJob: Job? = null
    private var keepaliveJob: Job? = null

    fun onUserText(hasText: Boolean) {
        if (!hasText) {
            stop()
            return
        }
        if (!active) {
            active = true
            fire("start")
            startKeepalive()
        }
        resetIdleTimer()
    }

    fun stop() {
        if (!active) {
            idleJob?.cancel()
            idleJob = null
            keepaliveJob?.cancel()
            keepaliveJob = null
            return
        }
        active = false
        idleJob?.cancel()
        idleJob = null
        keepaliveJob?.cancel()
        keepaliveJob = null
        fire("stop")
    }

    fun release() {
        active = false
        idleJob?.cancel()
        idleJob = null
        keepaliveJob?.cancel()
        keepaliveJob = null
    }

    private fun resetIdleTimer() {
        idleJob?.cancel()
        idleJob = scope.launch {
            delay(IDLE_STOP_MS)
            if (!isActive) return@launch
            if (active) stop()
        }
    }

    private fun startKeepalive() {
        keepaliveJob?.cancel()
        keepaliveJob = scope.launch {
            while (isActive && active) {
                delay(KEEPALIVE_MS)
                if (!isActive || !active) break
                fire("start")
            }
        }
    }

    private fun fire(state: String) {
        scope.launch {
            runCatching { send(state) }
        }
    }
}
