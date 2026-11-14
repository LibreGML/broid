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
        // 词典含孤立 "http" 时会把 https:// 打成 ****s://；先抽出 URL 再脱敏。
        val held = ArrayList<String>(2)
        val tokenized = URL_HOLD_REGEX.replace(text.toString()) { m ->
            val i = held.size
            held.add(m.value)
            urlToken(i)
        }
        var masked = ensureReady(context).mask(tokenized)
        held.forEachIndexed { i, url ->
            masked = masked.replace(urlToken(i), url)
        }
        return masked
    }

    /** 展示侧修复：历史消息里已被削成 `s://` / `****s://` 的 https 链接。 */
    fun repairBrokenHttpsSchemes(text: String): String {
        if (text.isEmpty() || !text.contains("s://", ignoreCase = true)) return text
        var t = STAR_S_SCHEME.replace(text, "https://")
        t = BARE_S_SCHEME.replace(t) { m ->
            "https://" + m.groupValues[1]
        }
        return t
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
                reader.lineSequence()
                    .map { it.trim() }
                    .filter { it.isNotEmpty() }
                    // 孤立协议名会毁掉所有链接；完整钓鱼域名仍保留在词库
                    .filter { it !in PROTOCOL_NOISE },
            )
        }
        engineRef.compareAndSet(null, engine)
        return engineRef.get() ?: engine
    }

    private fun urlToken(index: Int): String = "\uE050${index}\uE051"

    private val URL_HOLD_REGEX = Regex(
        """https?://[A-Za-z0-9\-._~:/?#\[\]@!$&'()*+,;=%]+""",
        RegexOption.IGNORE_CASE,
    )
    private val STAR_S_SCHEME = Regex("""\*{2,8}s://""", RegexOption.IGNORE_CASE)
    private val BARE_S_SCHEME = Regex(
        """(?<![A-Za-z0-9.*/])s://([A-Za-z0-9][A-Za-z0-9.\-]*\.[A-Za-z]{2,}[^\s]*)""",
        RegexOption.IGNORE_CASE,
    )
    private val PROTOCOL_NOISE = setOf("http", "https", "ftp", "HTTP", "HTTPS", "FTP")
}
