package ge.mo.lin.feature.login

/** One presentation per Activity, bound to the session actually persisted by login. */
internal class LoginCompletionGate {
    private var presented: Long? = null

    fun claim(completedGeneration: Long?, currentGeneration: Long, hasSession: Boolean): Boolean {
        if (!currentLoginCompletion(completedGeneration, currentGeneration, hasSession) ||
            presented == completedGeneration) return false
        presented = completedGeneration
        return true
    }
}

internal fun currentLoginCompletion(completedGeneration: Long?, currentGeneration: Long, hasSession: Boolean): Boolean =
    completedGeneration != null && hasSession && completedGeneration == currentGeneration

/** Existing signed-in account-security flows must never shortcut an unfinished OTP step. */
internal fun recoverPersistedLogin(
    savedCompletion: Long?, knownEntry: Boolean, entryHadSession: Boolean,
    entryGeneration: Long, currentGeneration: Long, hasSession: Boolean,
): Long? = when {
    currentLoginCompletion(savedCompletion, currentGeneration, hasSession) -> currentGeneration
    savedCompletion == null && knownEntry && !entryHadSession && hasSession &&
        entryGeneration < Long.MAX_VALUE && currentGeneration == entryGeneration + 1 -> currentGeneration
    else -> null
}
