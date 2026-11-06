package ge.mo.lin.common.media

import android.content.ContentResolver
import android.content.Context
import android.net.Uri
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.ApiService
import ge.mo.lin.common.ui.UgbTip
import kotlinx.coroutines.delay
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.MultipartBody
import okhttp3.RequestBody.Companion.asRequestBody
import okhttp3.RequestBody.Companion.toRequestBody
import java.io.File

/** 上传可审图片并短轮询至 PASS；资料编辑 / 我的页背景等共用。 */
object MediaAuditWait {
    class FailedException(message: String) : Exception(message)

    data class Result(
        val status: String,
        val reason: String,
        val url: String,
    )

    suspend fun await(
        api: ApiService,
        mediaId: String,
        timeoutMs: Long = 45_000L,
        intervalMs: Long = 1_500L,
    ): Result {
        val deadline = System.currentTimeMillis() + timeoutMs
        var last = Result("REVIEW", "", "")
        while (System.currentTimeMillis() < deadline) {
            val wire = runCatching { api.mediaAudit(mediaId).data }.getOrNull()
            if (wire != null) {
                last = Result(
                    status = wire.status.uppercase(),
                    reason = wire.reason.orEmpty(),
                    url = wire.url,
                )
                when (last.status) {
                    "PASS", "BLOCK" -> return last
                }
            }
            delay(intervalMs)
        }
        return last.copy(status = "TIMEOUT")
    }

    fun blockMessage(kind: String, reason: String, flash: Boolean = false): String {
        val r = reason.ifBlank { "内容" }
        if (flash) return "审核失败，闪照不合规（$r）"
        return when (kind) {
            "avatar" -> "审核失败，头像不合规（$r）"
            "photo" -> "审核失败，相册照片不合规（$r）"
            "background" -> "审核失败，主页背景不合规（$r）"
            "chat_image" -> "审核失败，聊天图片不合规（$r）"
            else -> "审核失败，动态图片不合规（$r）"
        }
    }

    /**
     * 读 URI → 上传 → 轮询审结；通过返回 mediaId，驳回/超时抛 [FailedException]。
     * 资料编辑与「我的」页切换主页背景必须走此路径。
     */
    suspend fun uploadAndAwait(
        contentResolver: ContentResolver,
        cacheDir: File,
        api: ApiService,
        uri: Uri,
        kind: String,
        filePrefix: String = "audit",
        unreadableMessage: String = "无法读取图片",
    ): String {
        val bytes = contentResolver.openInputStream(uri)?.use { it.readBytes() }
            ?: error(unreadableMessage)
        val cache = File(cacheDir, "${filePrefix}_${System.currentTimeMillis()}.jpg")
        cache.writeBytes(bytes)
        val part = MultipartBody.Part.createFormData(
            "file",
            cache.name,
            cache.asRequestBody("image/jpeg".toMediaType()),
        )
        val kindBody = kind.toRequestBody("text/plain".toMediaType())
        val uploaded = api.uploadMedia(part, kindBody).data
        if (uploaded.auditStatus.equals("PASS", true)) return uploaded.id
        if (uploaded.auditStatus.equals("BLOCK", true)) {
            throw FailedException(blockMessage(kind, uploaded.auditReason))
        }
        val result = await(api, uploaded.id)
        return when (result.status) {
            "PASS" -> uploaded.id
            "BLOCK" -> throw FailedException(blockMessage(kind, result.reason))
            else -> throw FailedException("审核较慢，请稍后在消息中查看结果后再试")
        }
    }

    /** 审核失败立刻 UgbTip.error，不能只靠系统消息。 */
    fun tipFailure(context: Context, t: Throwable) {
        val msg = when (t) {
            is FailedException -> t.message
            else -> t.message?.takeIf { it.startsWith("审核") } ?: ApiErrorMapper.message(t)
        }
        UgbTip.error(context, msg.orEmpty().ifBlank { ApiErrorMapper.message(t) })
    }
}
