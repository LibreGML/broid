package ge.mo.lin.feature.mine

import android.util.LruCache
import ge.mo.lin.common.security.ExternalImageUrlPolicy
import ge.mo.lin.common.security.TlsPolicy
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext
import okhttp3.OkHttpClient
import okhttp3.Request
import java.nio.charset.Charset
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.TimeUnit

data class ChatLinkPreviewData(
    val url: String,
    val title: String,
    val siteName: String,
    val description: String,
) {
    val hasUsefulContent: Boolean
        get() = title.isNotBlank() || description.isNotBlank() || siteName.isNotBlank()
}

/**
 * 抓取页面 Open Graph / `<title>` 摘要。
 * 使用无鉴权 HTTPS 客户端，避免把会话 Token 打到第三方站点。
 */
object ChatLinkPreviewStore {

    private const val MAX_BYTES = 256 * 1024
    private const val CACHE_CAP = 80

    private val memory = LruCache<String, ChatLinkPreviewData>(CACHE_CAP)
    private val negative = LruCache<String, Long>(CACHE_CAP)
    private val inflight = ConcurrentHashMap<String, Mutex>()

    private val http: OkHttpClient by lazy {
        TlsPolicy.configure(OkHttpClient.Builder())
            .followRedirects(true)
            .followSslRedirects(true)
            .connectTimeout(8, TimeUnit.SECONDS)
            .readTimeout(12, TimeUnit.SECONDS)
            .callTimeout(20, TimeUnit.SECONDS)
            .addNetworkInterceptor { chain ->
                val req = chain.request()
                if (req.url.scheme != "https") {
                    throw java.io.IOException("https only")
                }
                if (req.url.username.isNotEmpty() || req.url.password.isNotEmpty()) {
                    throw java.io.IOException("userinfo blocked")
                }
                chain.proceed(req)
            }
            .build()
    }

    fun peek(url: String): ChatLinkPreviewData? {
        val key = ExternalImageUrlPolicy.httpsUrl(url) ?: return null
        return synchronized(memory) { memory.get(key) }
    }

    suspend fun load(url: String): ChatLinkPreviewData? = withContext(Dispatchers.IO) {
        val key = ExternalImageUrlPolicy.httpsUrl(url) ?: return@withContext null
        if (ChatHttpsLinks.firstHttpsUrl(key) == null) return@withContext null
        synchronized(memory) { memory.get(key) }?.let { return@withContext it }
        val negAt = synchronized(negative) { negative.get(key) }
        if (negAt != null && System.currentTimeMillis() - negAt < 10 * 60_000L) {
            return@withContext null
        }
        val gate = inflight.getOrPut(key) { Mutex() }
        try {
            gate.withLock {
                synchronized(memory) { memory.get(key) }?.let { return@withContext it }
                val fetched = runCatching { fetch(key) }.getOrNull()
                if (fetched != null && fetched.hasUsefulContent) {
                    synchronized(memory) { memory.put(key, fetched) }
                    fetched
                } else {
                    synchronized(negative) { negative.put(key, System.currentTimeMillis()) }
                    null
                }
            }
        } finally {
            inflight.remove(key, gate)
        }
    }

    private fun fetch(url: String): ChatLinkPreviewData? {
        val req = Request.Builder()
            .url(url)
            .header(
                "User-Agent",
                "Mozilla/5.0 (Linux; Android 14) AppleWebKit/537.36 " +
                    "(KHTML, like Gecko) Chrome/120.0.0.0 Mobile Safari/537.36 UGBLinkPreview/1.0",
            )
            .header("Accept", "text/html,application/xhtml+xml;q=0.9,*/*;q=0.8")
            .header("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
            .get()
            .build()
        http.newCall(req).execute().use { resp ->
            if (!resp.isSuccessful) return null
            val finalUrl = resp.request.url
            if (finalUrl.scheme != "https") return null
            if (ExternalImageUrlPolicy.httpsUrl(finalUrl.toString()) == null) return null
            val body = resp.body ?: return null
            val ctype = body.contentType()
            val type = ctype?.type?.lowercase()
            val subtype = ctype?.subtype?.lowercase().orEmpty()
            if (type != null && type != "text" && type != "application") return null
            if (type == "application" && !subtype.contains("html") && !subtype.contains("xml")) {
                return null
            }
            val charset: Charset = ctype?.charset(Charsets.UTF_8) ?: Charsets.UTF_8
            val source = body.source()
            val buf = okio.Buffer()
            var read = 0L
            while (read < MAX_BYTES && !source.exhausted()) {
                val step = source.read(buf, (MAX_BYTES - read).coerceAtMost(8192))
                if (step < 0) break
                read += step
            }
            val html = buf.readString(charset)
            return parseHtml(finalUrl.toString(), html)
        }
    }

    internal fun parseHtml(url: String, html: String): ChatLinkPreviewData? {
        val title = metaContent(html, "og:title")
            ?: metaName(html, "twitter:title")
            ?: tagTitle(html)
            ?: ""
        val siteName = metaContent(html, "og:site_name")
            ?: hostLabel(url)
        val description = metaContent(html, "og:description")
            ?: metaName(html, "description")
            ?: metaName(html, "twitter:description")
            ?: ""
        val cleanTitle = decodeEntities(collapseWs(title)).take(80)
        val cleanSite = decodeEntities(collapseWs(siteName)).take(60)
        val cleanDesc = decodeEntities(collapseWs(description)).take(180)
        val data = ChatLinkPreviewData(
            url = url,
            title = cleanTitle,
            siteName = cleanSite,
            description = cleanDesc,
        )
        return data.takeIf { it.hasUsefulContent }
    }

    private fun hostLabel(url: String): String =
        runCatching { java.net.URI(url).host.orEmpty().removePrefix("www.") }.getOrDefault("")

    private fun metaContent(html: String, property: String): String? {
        val re = Regex(
            """<meta\s+[^>]*property\s*=\s*["']${Regex.escape(property)}["'][^>]*>""",
            setOf(RegexOption.IGNORE_CASE, RegexOption.DOT_MATCHES_ALL),
        )
        val tag = re.find(html)?.value ?: run {
            val re2 = Regex(
                """<meta\s+[^>]*property\s*=\s*["']${Regex.escape(property)}["'][^>]*>""",
                RegexOption.IGNORE_CASE,
            )
            re2.find(html)?.value
        } ?: return null
        return attr(tag, "content")
    }

    private fun metaName(html: String, name: String): String? {
        val re = Regex(
            """<meta\s+[^>]*name\s*=\s*["']${Regex.escape(name)}["'][^>]*>""",
            RegexOption.IGNORE_CASE,
        )
        val tag = re.find(html)?.value ?: return null
        return attr(tag, "content")
    }

    private fun tagTitle(html: String): String? {
        val re = Regex("""<title[^>]*>(.*?)</title>""", setOf(RegexOption.IGNORE_CASE, RegexOption.DOT_MATCHES_ALL))
        return re.find(html)?.groupValues?.getOrNull(1)
    }

    private fun attr(tag: String, name: String): String? {
        val re = Regex(
            """\b${Regex.escape(name)}\s*=\s*(?:"([^"]*)"|'([^']*)')""",
            RegexOption.IGNORE_CASE,
        )
        val m = re.find(tag) ?: return null
        return m.groupValues[1].ifEmpty { m.groupValues[2] }.ifBlank { null }
    }

    private fun collapseWs(s: String): String =
        s.replace('\u00A0', ' ').replace(Regex("""\s+"""), " ").trim()

    private fun decodeEntities(s: String): String {
        var t = s
        t = t.replace("&amp;", "&", ignoreCase = true)
        t = t.replace("&lt;", "<", ignoreCase = true)
        t = t.replace("&gt;", ">", ignoreCase = true)
        t = t.replace("&quot;", "\"", ignoreCase = true)
        t = t.replace("&#39;", "'")
        t = t.replace("&apos;", "'", ignoreCase = true)
        t = t.replace("&nbsp;", " ", ignoreCase = true)
        t = Regex("""&#(\d+);""").replace(t) { m ->
            m.groupValues[1].toIntOrNull()?.toChar()?.toString() ?: m.value
        }
        t = Regex("""&#x([0-9a-fA-F]+);""").replace(t) { m ->
            m.groupValues[1].toIntOrNull(16)?.toChar()?.toString() ?: m.value
        }
        return t
    }
}
