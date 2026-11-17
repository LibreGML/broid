package ge.mo.lin.feature.main

import android.os.SystemClock
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.CurrentUser
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.util.Zodiac
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import java.util.Calendar

class MineViewModel : ViewModel() {
    private val api = NetworkModule.api
    private val sessions = NetworkModule.sessions
    private val mutableState = MutableStateFlow(
        MineUiState(
            userId = sessions.userId,
            nickname = sessions.nickname,
        )
    )
    val state = mutableState.asStateFlow()

    private var loaded = false
    private var lastProfileAtMs = 0L
    private var profileInFlight = false

    fun load() {
        if (loaded || mutableState.value.loading || profileInFlight) return
        fetchProfile(showLoading = true)
    }

    /** 钻石余额：ugb_wallet 真实余额，懒建行后为 0。失败不阻塞资料展示。 */
    private fun loadWallet() {
        viewModelScope.launch {
            runCatching { api.walletMe() }
                .onSuccess { balance ->
                    mutableState.update { it.copy(balanceDiamond = balance.data.uBalance()) }
                }
        }
    }

    fun retry() {
        loaded = false
        lastProfileAtMs = 0L
        load()
    }

    /** 编辑资料/上传背景等：强制重拉资料。 */
    fun refresh() {
        loaded = false
        lastProfileAtMs = 0L
        fetchProfile(showLoading = false)
    }

    /**
     * 底栏切回「我的」：角标/钱包常刷；完整资料节流，避免每次都打 currentUser
     * 并触发头像/背景 Coil 重绑闪烁。
     */
    fun refreshOnResume() {
        loadWallet()
        loadSocialBadges()
        loadVipStatus()
        val uid = mutableState.value.userId
        if (uid.isNotBlank()) loadStats(uid)
        val now = SystemClock.elapsedRealtime()
        if (loaded && now - lastProfileAtMs < PROFILE_RESUME_TTL_MS) return
        fetchProfile(showLoading = false)
    }

    private fun fetchProfile(showLoading: Boolean) {
        if (profileInFlight) return
        profileInFlight = true
        if (showLoading) {
            mutableState.update { it.copy(loading = true, error = null) }
        }
        viewModelScope.launch {
            runCatching { api.currentUser() }
                .onSuccess { user ->
                    loaded = true
                    lastProfileAtMs = SystemClock.elapsedRealtime()
                    // 同内容也 update：角标等可能并行改过；图片层靠 URL 去重避免闪
                    mutableState.value = user.toUiState(
                        keepCounts = mutableState.value,
                    )
                    loadWallet()
                    loadStats(user.id)
                    loadSocialBadges()
                    loadVipStatus()
                }
                .onFailure { throwable ->
                    if (!loaded) {
                        mutableState.update {
                            it.copy(loading = false, error = ApiErrorMapper.message(throwable))
                        }
                    }
                }
            profileInFlight = false
        }
    }

    private fun CurrentUser.toUiState(keepCounts: MineUiState? = null) = MineUiState(
        loading = false,
        userId = id,
        publicId = publicId,
        nickname = nickname,
        avatarUrl = avatarUrl,
        backgroundUrl = backgroundUrl,
        city = city,
        region = region,
        bio = bio,
        gender = gender,
        birthYear = birthYear,
        birthday = birthday,
        zodiacLabel = Zodiac.labelWithBirthday(birthday),
        voiceType = voiceType,
        personaTags = personaTags,
        interests = buildTags(interests, personaTags),
        verified = verified,
        isNewbie = isNewbie,
        followingCount = keepCounts?.followingCount ?: 0,
        followersCount = keepCounts?.followersCount ?: 0,
        visitorCount = keepCounts?.visitorCount ?: 0,
        newFans = keepCounts?.newFans ?: 0,
        newVisitors = keepCounts?.newVisitors ?: 0,
        balanceDiamond = keepCounts?.balanceDiamond ?: 0,
        vipActive = keepCounts?.vipActive ?: false,
        vipTier = keepCounts?.vipTier ?: "NONE",
        vipDesc = keepCounts?.vipDesc?.ifBlank { null } ?: "未开通",
    )

    /** 关注/粉丝：users/:id 真实 Follow 计数。 */
    private fun loadStats(userId: String) {
        viewModelScope.launch {
            runCatching { api.userProfile(userId) }
                .onSuccess { profile ->
                    mutableState.update {
                        it.copy(
                            followersCount = profile.followersCount,
                            followingCount = profile.followingCount,
                        )
                    }
                }
        }
    }

    /** 访客总数 + 未读新访客/新粉丝角标（进入对应列表后服务端清零）。 */
    private fun loadSocialBadges() {
        viewModelScope.launch {
            runCatching { api.socialSummary() }
                .onSuccess { envelope ->
                    val data = envelope.data
                    mutableState.update {
                        it.copy(
                            visitorCount = data.visitorCount,
                            newVisitors = data.newVisitors,
                            newFans = data.newFans,
                        )
                    }
                }
        }
    }

    /** 进入访客页后立刻本地清角标，并通知服务端已读。 */
    fun markVisitorsRead() {
        mutableState.update { it.copy(newVisitors = 0) }
        viewModelScope.launch {
            runCatching { api.markVisitorsRead() }
        }
    }

    /** 进入关注/粉丝页后立刻本地清角标，并通知服务端已读。 */
    fun markFansRead() {
        mutableState.update { it.copy(newFans = 0) }
        viewModelScope.launch {
            runCatching { api.markFansRead() }
        }
    }

    /** 会员态：驱动「我的」会员卡 / 联盟解锁文案。 */
    private fun loadVipStatus() {
        viewModelScope.launch {
            runCatching { api.vipStatus() }
                .onSuccess { envelope ->
                    val st = envelope.data
                    android.util.Log.i(
                        "UGB_VIP",
                        "mineVipStatus loaded",
                    )
                    val active = st.active || st.permanent
                    val desc = when {
                        !active -> "未开通"
                        st.permanent -> "${st.tierLabel.ifBlank { "紫钻" }} · 永久"
                        st.daysLeft > 0 -> "${st.tierLabel.ifBlank { "会员" }} · ${st.daysLeft}天"
                        else -> st.tierLabel.ifBlank { "已开通" }
                    }
                    mutableState.update {
                        it.copy(
                            vipActive = active,
                            vipTier = st.tier,
                            vipDesc = desc,
                        )
                    }
                }
        }
    }

    private fun buildTags(
        interests: List<String>,
        personaTags: List<String>,
    ): List<String> {
        return (personaTags + interests)
            .map { it.trim() }
            .filter { it.isNotBlank() }
            .distinct()
            .take(6)
    }

    companion object {
        /** 切 Tab 12s 内不重拉完整资料（编辑页返回会走 refresh() 强制）。 */
        private const val PROFILE_RESUME_TTL_MS = 12_000L
    }
}

data class MineUiState(
    val loading: Boolean = false,
    val userId: String = "",
    val publicId: String? = null,
    val nickname: String = "",
    val avatarUrl: String? = null,
    val backgroundUrl: String? = null,
    val city: String? = null,
    val region: String? = null,
    val bio: String? = null,
    val gender: String? = null,
    val birthYear: Int? = null,
    val birthday: String? = null,
    /** 「摩羯座 · 2000-01-01」，无生日为 null。 */
    val zodiacLabel: String? = null,
    val voiceType: String? = null,
    val personaTags: List<String> = emptyList(),
    val interests: List<String> = emptyList(),
    val verified: Boolean = false,
    val isNewbie: Boolean = false,
    val error: String? = null,
    val balanceDiamond: Long = 0,
    val followersCount: Int = 0,
    val followingCount: Int = 0,
    val visitorCount: Int = 0,
    val newVisitors: Int = 0,
    val newFans: Int = 0,
    val vipActive: Boolean = false,
    val vipTier: String = "NONE",
    val vipDesc: String = "未开通",
) {
    /** IP 属地徽章：仅在有归属地数据时展示。 */
    val ipLabel: String?
        get() = (region?.takeIf(String::isNotBlank) ?: city?.takeIf(String::isNotBlank))

    /** 性别年龄胶囊：资料齐全才展示，年龄按出生年推算。 */
    val ageLabel: Int?
        get() = birthYear?.takeIf { it in 1900..Calendar.getInstance().get(Calendar.YEAR) }
            ?.let { Calendar.getInstance().get(Calendar.YEAR) - it }
}
