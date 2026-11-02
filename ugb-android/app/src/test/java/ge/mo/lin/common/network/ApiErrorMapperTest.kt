package ge.mo.lin.common.network

import okhttp3.MediaType.Companion.toMediaType
import okhttp3.ResponseBody.Companion.toResponseBody
import org.junit.Assert.*
import org.junit.Test
import retrofit2.HttpException
import retrofit2.Response

class ApiErrorMapperTest {
    private fun failure(code: Int, raw: String) = HttpException(Response.error<Any>(code, raw.toResponseBody("application/json".toMediaType())))

    @Test fun authStringErrorPreservesBusinessMessageAndReason() {
        val error = failure(400, """{"success":false,"code":400,"error":"PASSWORD_INCORRECT","message":"原密码错误"}""")
        assertEquals("原密码错误", ApiErrorMapper.message(error))
        assertEquals("PASSWORD_INCORRECT", ApiErrorMapper.reason(error))
        // Calling reason/message twice must reuse the one-shot error body.
        assertEquals("原密码错误", ApiErrorMapper.message(error))
    }
    @Test fun nestedEnvelopeAndTopLevelReasonRemainCompatible() {
        val error = failure(409, """{"error":{"code":"IDEMPOTENCY_CONFLICT","message":"请求参数冲突"},"reason":"CONFLICT"}""")
        assertEquals("请求参数冲突", ApiErrorMapper.message(error))
        assertEquals("CONFLICT", ApiErrorMapper.reason(error))
    }
    @Test fun nullOrNonObjectErrorDoesNotDiscardRootMessage() {
        for (raw in listOf("""{"error":null,"message":"请输入有效参数"}""", """{"error":[],"message":"请输入有效参数"}""")) {
            assertEquals("请输入有效参数", ApiErrorMapper.message(failure(400, raw)))
        }
    }
    @Test fun malformedOrEmptyBodiesKeepSafeFallback() {
        assertEquals("请先登录", ApiErrorMapper.message(failure(401, "")))
        assertEquals("服务暂不可用，请稍后重试", ApiErrorMapper.message(failure(503, "<html>upstream error</html>")))
    }
}
