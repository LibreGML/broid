package ge.mo.lin.feature.trend

/** 展示层兜底：adb/错误编码写入的 %XX 文案解码为可读中文。 */
internal fun displayTrendContent(raw: String): String {
    if (!raw.contains('%')) return raw
    return runCatching {
        java.net.URLDecoder.decode(raw.replace("+", "%2B"), Charsets.UTF_8.name())
    }.getOrDefault(raw)
}
