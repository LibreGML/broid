package ge.mo.lin.feature.mine

import ge.mo.lin.common.config.ApiConfig
import ge.mo.lin.common.network.NetworkModule
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.withContext
import okhttp3.Call
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONArray
import org.json.JSONObject
import java.io.BufferedReader
import java.io.InputStreamReader
import java.util.concurrent.atomic.AtomicReference
import kotlin.coroutines.coroutineContext

/**
 * Streams CS assistant replies via ugb-server proxy (`/api/ugb/cs/ai/stream`).
 * Reasoning channels are ignored; [sanitizeAssistantText] strips leftover think markup.
 */
object CsAiChatClient {
    data class Turn(val role: String, val content: String)

    private val thinkBlock = Regex(
        pattern = "<(?:think|thinking|reasoning)\\b[^>]*>.*?</(?:think|thinking|reasoning)>",
        options = setOf(RegexOption.IGNORE_CASE, RegexOption.DOT_MATCHES_ALL),
    )
    private val thinkOpen = Regex(
        pattern = "<(?:think|thinking|reasoning)\\b[^>]*>.*$",
        options = setOf(RegexOption.IGNORE_CASE, RegexOption.DOT_MATCHES_ALL),
    )

    private val activeCall = AtomicReference<Call?>(null)

    /** Abort in-flight SSE when the CS page is destroyed. */
    fun cancelActive() {
        activeCall.getAndSet(null)?.cancel()
    }

    suspend fun streamReply(
        history: List<Turn>,
        guestId: String,
        onDelta: suspend (String) -> Unit,
    ): String = withContext(Dispatchers.IO) {
        val messages = JSONArray().apply {
            history.takeLast(12).forEach { turn ->
                put(JSONObject().put("role", turn.role).put("content", turn.content))
            }
        }
        val body = JSONObject()
            .put("messages", messages)
            .put("guestId", guestId)
            .toString()
            .toRequestBody("application/json; charset=utf-8".toMediaType())

        val url = ApiConfig.baseUrl.trimEnd('/') + "/api/ugb/cs/ai/stream"
        val request = Request.Builder()
            .url(url)
            .post(body)
            .header("Accept", "text/event-stream")
            .header("X-Ugb-Guest-Id", guestId)
            .build()

        val call = NetworkModule.authorizedHttp.newCall(request)
        activeCall.set(call)
        try {
            call.execute().use { response ->
                if (!response.isSuccessful) {
                    throw IllegalStateException("AI 服务暂不可用（${response.code}）")
                }
                val source = response.body?.byteStream()
                    ?: throw IllegalStateException("AI 服务无响应内容")
                val reader = BufferedReader(InputStreamReader(source, Charsets.UTF_8))
                val full = StringBuilder()
                while (true) {
                    coroutineContext.ensureActive()
                    val line = reader.readLine() ?: break
                    if (line.isEmpty() || line.startsWith(":")) continue
                    if (!line.startsWith("data:")) continue
                    val payload = line.removePrefix("data:").trim()
                    if (payload == "[DONE]") break
                    if (payload.startsWith("{") && payload.contains("\"error\"")) {
                        throw IllegalStateException("AI 服务暂不可用")
                    }
                    val piece = extractDelta(payload) ?: continue
                    if (piece.isEmpty()) continue
                    full.append(piece)
                    onDelta(piece)
                }
                val finalText = sanitizeAssistantText(full.toString()).trim()
                if (finalText.isEmpty()) throw IllegalStateException("AI 未返回有效内容")
                finalText
            }
        } finally {
            activeCall.compareAndSet(call, null)
        }
    }

    fun sanitizeAssistantText(raw: String): String {
        var s = raw.replace("\r\n", "\n")
        s = thinkBlock.replace(s, "")
        s = thinkOpen.replace(s, "")
        // Soften markdown emphasis from some models for chat bubbles.
        s = s.replace(Regex("""\*\*(.+?)\*\*"""), "$1")
        return s.trimStart('\uFEFF', '\u200B', '\u200E', '\u200F')
    }

    private fun extractDelta(payload: String): String? {
        return runCatching {
            val root = JSONObject(payload)
            val choice = root.optJSONArray("choices")?.optJSONObject(0) ?: return null
            val delta = choice.optJSONObject("delta") ?: return null
            // Never surface reasoning / thinking channels.
            when {
                delta.has("content") && !delta.isNull("content") -> delta.optString("content")
                else -> null
            }
        }.getOrNull()
    }
}
