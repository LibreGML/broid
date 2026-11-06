package ge.mo.lin.feature.main

/**
 * App 开发者（最高级用户）身份：手机号 18952131770，线上 User.id=3。
 * 长按首页 Tab 开发者卡片 / 私聊入口以此为准。
 */
object UgbDeveloper {
    const val PHONE = "18952131770"
    const val USER_ID = "3"
    const val DISPLAY_NAME = "葛墨林"
    const val BLOG_URL = "https://libregml.github.io"

    /** 当前登录用户是否就是开发者本人（禁止自聊）。 */
    fun isSelf(userId: String?): Boolean =
        !userId.isNullOrBlank() && userId.trim() == USER_ID
}
