package ge.mo.lin.common.network

import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import retrofit2.HttpException
import java.util.Collections
import java.util.WeakHashMap

object ApiErrorMapper {
    private val json = Json { ignoreUnknownKeys = true }
    private val cache = Collections.synchronizedMap(WeakHashMap<Throwable, Parsed>())

    fun message(throwable: Throwable): String = parsed(throwable).message

    fun reason(throwable: Throwable): String? = parsed(throwable).reason

    private fun parsed(throwable: Throwable): Parsed {
        // 协程取消不是失败：返回空串，UgbTip 会直接忽略，避免弹出 "was cancelled"。
        if (throwable is kotlinx.coroutines.CancellationException) return Parsed("", null)
        cache[throwable]?.let { return it }
        val result = when (throwable) {
            // Decoder errors can embed complete token responses; transport
            // exceptions can embed URLs. Neither is a user-facing message.
            is kotlinx.serialization.SerializationException -> Parsed("服务响应异常，请稍后重试", null)
            is java.io.IOException -> Parsed("网络异常，请稍后重试", null)
            !is HttpException -> Parsed(
                message = throwable.message?.takeIf { it.isNotBlank() } ?: "网络异常，请稍后重试",
                reason = null,
            )
            else -> {
                val code = throwable.code()
                val raw = throwable.response()?.errorBody()?.string().orEmpty()
                if (raw.isBlank()) {
                    Parsed(
                        message = when (code) {
                            401, 403 -> "请先登录"
                            else -> "服务暂不可用，请稍后重试"
                        },
                        reason = if (code == 401) "UNAUTHORIZED" else null,
                    )
                } else {
                    runCatching {
                        val root = json.parseToJsonElement(raw).jsonObject
                        val errValue = root["error"]
                        val errObj = errValue as? JsonObject
                        val message = root["message"]?.jsonPrimitive?.content
                            ?: errObj?.get("message")?.jsonPrimitive?.content
                            ?: when (code) {
                                401, 403 -> "请先登录"
                                else -> "服务暂不可用，请稍后重试"
                            }
                        val reason = root["reason"]?.jsonPrimitive?.content
                            ?: errObj?.get("reason")?.jsonPrimitive?.content
                            ?: errObj?.get("code")?.jsonPrimitive?.content
                            ?: (errValue as? JsonPrimitive)?.takeIf { it.isString }?.content
                        Parsed(message, reason)
                    }.getOrDefault(
                        Parsed(
                            message = when (code) {
                                401, 403 -> "请先登录"
                                else -> "服务暂不可用，请稍后重试"
                            },
                            reason = null,
                        ),
                    )
                }
            }
        }
        cache[throwable] = result
        return result
    }

    private data class Parsed(val message: String, val reason: String?)
}
