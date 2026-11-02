package ge.mo.lin.common.security

import android.content.Context
import java.util.concurrent.atomic.AtomicReference

/**
 * App-wide sensitive-word gate. Dictionary: `assets/sensitive/words.txt`.
 * - Trends: [contains] → block publish
 * - Chat: [mask] → replace hits with `*`
 */
object SensitiveWords {
    const val TIP_BLOCKED = "含有敏感词"
    private const val ASSET = "sensitive/words.txt"

    private val engineRef = AtomicReference<SensitiveWordEngine?>()

    fun warm(context: Context) {
        if (engineRef.get() != null) return
        val app = context.applicationContext
        Thread({
            runCatching { load(app) }.onFailure {
                android.util.Log.w("SensitiveWords", "warm failed", it)
            }
        }, "ugb-sensitive-warm").apply {
            isDaemon = true
            start()
        }
    }

    fun ensureReady(context: Context): SensitiveWordEngine {
        engineRef.get()?.let { return it }
        synchronized(this) {
            engineRef.get()?.let { return it }
            return load(context.applicationContext)
        }
    }

    fun contains(context: Context, text: CharSequence): Boolean =
        ensureReady(context).contains(text)

    fun mask(context: Context, text: CharSequence): String {
        if (text.isEmpty()) return text.toString()
        return ensureReady(context).mask(text)
    }

    /** Test / server-parity helper: build from an explicit word list. */
    fun installForTest(engine: SensitiveWordEngine) {
        engineRef.set(engine)
    }

    fun resetForTest() {
        engineRef.set(null)
    }

    private fun load(context: Context): SensitiveWordEngine {
        val engine = context.assets.open(ASSET).bufferedReader(Charsets.UTF_8).use { reader ->
            SensitiveWordEngine.build(
                reader.lineSequence().map { it.trim() }.filter { it.isNotEmpty() },
            )
        }
        engineRef.compareAndSet(null, engine)
        return engineRef.get() ?: engine
    }
}
