package ge.mo.lin.feature.mine

import androidx.lifecycle.ViewModel
import ge.mo.lin.common.network.ChatMessage
import ge.mo.lin.common.network.ChatOutboundRequest

/** One retry keeps the exact same server idempotency key and message content. */
class ChatMotionViewModel : ViewModel() {
    data class Pending(
        var request: ChatOutboundRequest,
        var message: ChatMessage,
        val origin: ge.mo.lin.common.network.TokenSnapshot,
    )
    val pending = linkedMapOf<String, Pending>()
    val inFlight = linkedSetOf<String>()
}
