package ge.mo.lin.common.realtime

internal class TimSendException(val code: Int, description: String) :
    IllegalStateException("消息发送失败（$code）") {
    // Classify once, then discard vendor text which may contain credentials.
    val needsFreshCredential: Boolean = code == 6014 || description.contains("not login", ignoreCase = true) ||
            (code == -10001 && description.contains("key is expired", ignoreCase = true))
}

/** Retry only a definite credential rejection, exactly once; all other failures propagate. */
internal suspend fun <T> sendWithCredentialRecovery(send: suspend () -> T, refresh: suspend () -> Unit): T =
    try {
        send()
    } catch (error: TimSendException) {
        if (!error.needsFreshCredential) throw error
        refresh()
        send()
    }
