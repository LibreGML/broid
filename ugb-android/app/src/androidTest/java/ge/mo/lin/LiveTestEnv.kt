package ge.mo.lin

import androidx.test.platform.app.InstrumentationRegistry
import ge.mo.lin.common.config.ApiConfig

/**
 * Live 测试的基址守卫（#41）。
 *
 * 为什么需要：Live 用例会真实写内容（发帖、评论、图片语音、已读），直连生产
 * 就是在正式数据上做写操作。这里把基址改成 instrumentation 参数
 * `ugbApiBaseUrl`（staging 环境），并验证已安装包也是同一个 staging 基址；
 * 缺参数、指向生产域名、或包与参数不一致都直接失败，而不是默默跑在生产上。
 *
 * 跑法：
 *   adb shell am instrument -w -e ugbApiBaseUrl https://<staging>/ugb-api \
 *     -e class ge.mo.lin.ui.TrendCommentPolishLiveTest \
 *     ge.mo.lin.staging.test/androidx.test.runner.AndroidJUnitRunner
 */
object LiveTestEnv {
    const val ARG_BASE_URL = "ugbApiBaseUrl"

    /** 生产域名：出现在基址里就拒绝。 */
    private const val PRODUCTION_HOST = "minip.jsxzygb.com"

    /** 返回 staging 基址（已去掉末尾斜杠）；不满足条件直接失败。 */
    fun requireStagingBase(): String {
        val instrumentation = InstrumentationRegistry.getInstrumentation()
        val raw = instrumentation.arguments.getString(ARG_BASE_URL)?.trim()?.trimEnd('/')
        val base = requireNotNull(raw?.takeIf { it.isNotBlank() }) {
            "缺少 -e $ARG_BASE_URL：Live 测试只允许对 staging 基址执行，禁止直连生产"
        }
        require(!base.contains(PRODUCTION_HOST, ignoreCase = true)) {
            "拒绝生产基址 $base：Live 测试会真实写内容，只允许在 staging 跑"
        }
        val appBase = ApiConfig.baseUrl.trimEnd('/')
        require(appBase == base) {
            "已安装包基址 $appBase 与 staging 基址 $base 不一致：请先装 staging 构建再跑 Live 测试"
        }
        return base
    }
}
