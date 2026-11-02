package ge.mo.lin.common.security

import android.content.Context
import android.content.SharedPreferences
import ge.mo.lin.common.network.NetworkModule
import java.security.MessageDigest
import java.util.UUID

/** Keeps one unresolved intent per action/account across network and process loss.
 * Only hashes and random request IDs are stored; never tokens or business data.
 */
object AssetRequestIds {
    private lateinit var preferences: SharedPreferences

    fun initialize(context: Context) {
        preferences = context.getSharedPreferences("asset_request_receipts", Context.MODE_PRIVATE)
    }

    @Synchronized
    private fun acquire(action: String, params: String): Pair<String, String> {
        val scope = "${NetworkModule.sessions.userId}:$action"
        val hash = MessageDigest.getInstance("SHA-256").digest(params.toByteArray())
            .joinToString("") { "%02x".format(it) }
        val existing = preferences.getString(scope, null)?.split(':', limit = 2)
        val id = if (existing?.size == 2 && existing[0] == hash) existing[1] else UUID.randomUUID().toString()
        check(preferences.edit().putString(scope, "$hash:$id").commit()) { "无法保存本次操作，请释放手机空间后重试" }
        return scope to "$hash:$id"
    }

    @Synchronized
    private fun complete(scope: String, receipt: String) {
        if (preferences.getString(scope, null) == receipt) preferences.edit().remove(scope).commit()
    }

    suspend fun <T> execute(action: String, params: String, block: suspend (String) -> T): T {
        val snapshot = NetworkModule.sessions.snapshot()
        val (scope, receipt) = acquire(action, params)
        val result = ge.mo.lin.common.network.SessionIntent.run(snapshot) {
            if (NetworkModule.sessions.snapshot().generation != snapshot.generation) throw ge.mo.lin.common.network.SessionChangedException()
            block(receipt.substringAfter(':'))
        }
        if (NetworkModule.sessions.snapshot().generation != snapshot.generation) throw ge.mo.lin.common.network.SessionChangedException()
        complete(scope, receipt)
        return result
    }

    /** Stable per-recipient keys preserve partial batch success on retries. */
    fun child(parent: String, recipient: String): String =
        MessageDigest.getInstance("SHA-256").digest("$parent:$recipient".toByteArray(Charsets.UTF_8))
            .joinToString("") { "%02x".format(it) }
}
