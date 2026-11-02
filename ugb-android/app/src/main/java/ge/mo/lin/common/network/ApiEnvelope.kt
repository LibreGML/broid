package ge.mo.lin.common.network

import kotlinx.serialization.Serializable

/**
 * Shared success envelope for UGB-owned endpoints: `{"data": ..., "meta": {...}}`.
 * Nest-replica endpoints (auth/user/im) still return bare bodies until their
 * registered envelope-migration task lands; those are decoded directly.
 */
@Serializable
data class ApiEnvelope<T>(val data: T, val meta: ApiMeta = ApiMeta())

@Serializable
data class ApiMeta(
    val requestId: String? = null,
    val timestamp: String? = null,
    val pagination: ApiPagination? = null,
)

@Serializable
data class ApiPagination(val nextCursor: String? = null, val hasMore: Boolean = false)

/** Common failure body: `{"error": {"code", "message", "details", "requestId"}}`. */
@Serializable
data class ApiErrorEnvelope(val error: ApiError)

@Serializable
data class ApiError(
    val code: String,
    val message: String,
    val details: List<ApiErrorDetail> = emptyList(),
    val requestId: String? = null,
)

@Serializable
data class ApiErrorDetail(val field: String? = null, val reason: String? = null)
