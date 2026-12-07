package ge.mo.lin.common.security

import java.net.URI

/**
 * 消息里的链接不可信：重发与预览只接受公网 http(s)，并拒绝内网地址。
 *
 * 之前用正则直接抓消息里的 http(s) 片段或 /api/ 片段就交给请求层，
 * 等于让聊天里的任意 URL（含 127.0.0.1、192.168.x）变成客户端请求。
 */
object OutboundUrlPolicy {
    fun httpUrl(raw: String): String? {
        val value = raw.trim()
        if (value.isEmpty() || value.length > 2048) return null
        val uri = runCatching { URI(value) }.getOrNull() ?: return null
        if (!uri.scheme.equals("http", true) && !uri.scheme.equals("https", true)) return null
        if (uri.isOpaque || uri.rawUserInfo != null) return null
        // URI.getHost() 对 IPv6 返回 "[::1]" 形式，先剥掉方括号再判断。
        val host = uri.host?.lowercase()?.removeSurrounding("[", "]") ?: return null
        if (host == "localhost" || host == "0.0.0.0" || host.endsWith(".local")) return null
        if (isPrivateHost(host)) return null
        return value
    }

    /** 私有 / 回环 / 链路本地 / 运营级 NAT：链接预览与重发都不能访问这些地址。 */
    private fun isPrivateHost(host: String): Boolean {
        if (host.contains(':')) {
            return host == "::1" || host.startsWith("fe80") || host.startsWith("fc") || host.startsWith("fd")
        }
        val parts = host.split('.')
        if (parts.size != 4) return false
        val nums = parts.map { it.toIntOrNull() ?: return false }
        val a = nums[0]
        val b = nums[1]
        return a == 0 || a == 10 || a == 127 ||
            (a == 172 && b in 16..31) ||
            (a == 192 && b == 168) ||
            (a == 169 && b == 254) ||
            (a == 100 && b in 64..127)
    }
}
