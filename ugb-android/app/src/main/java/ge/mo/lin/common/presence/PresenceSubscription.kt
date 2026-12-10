package ge.mo.lin.common.presence

import kotlinx.serialization.Serializable

@Serializable
internal data class WatchPresence(val revision: Int, val ids: Set<String>)

@Serializable
internal data class PresenceUpdate(
    val revision: Int,
    val snapshot: Boolean,
    val items: Map<String, Boolean>,
)

/** Missing users have unknown status until the server confirms them. */
internal class PresenceSubscription {
    private var revision = 0
    private var confirmedRevision = 0
    private var watched = emptySet<String>()
    var statuses: Map<String, Boolean> = emptyMap()
        private set

    fun watch(ids: Set<String>, self: String): WatchPresence {
        watched = ids + self
        retain(watched)
        return WatchPresence(++revision, ids)
    }

    fun retain(ids: Set<String>) {
        statuses = statuses.filterKeys(ids::contains)
    }

    fun apply(update: PresenceUpdate): Boolean {
        if (update.revision != revision || (!update.snapshot && confirmedRevision != revision)) return false
        val items = update.items.filterKeys(watched::contains)
        statuses = if (update.snapshot) items else statuses + items
        confirmedRevision = revision
        return true
    }
}
