package ge.mo.lin.feature.main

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

    fun load() {
        if (loaded || mutableState.value.loading) return
        mutableState.update { it.copy(loading = true, error = null) }
        viewModelScope.launch {
            runCatching { api.currentUser() }
                .onSuccess { user ->
                    loaded = true
                    mutableState.value = user.toUiState()
                    loadWallet()
                    loadStats(user.id)
                    loadSocialBadges()
                    loadVipStatus()
                }
                .onFailure { throwable ->
                    mutableState.update {
                        it.copy(loading = false, error = ApiErrorMapper.message(throwable))
                    }
                }
        }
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
        load()
    }

    /** 编辑资料/充值返回后强制重拉，保证回显真实服务端状态。 */
    fun refresh() {
        loaded = false
        load()
    }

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

    private fun CurrentUser.toUiState() = MineUiState(
        loading = false,
        // Do not parse, generate, hash, or otherwise remap this shared legacy ID.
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
    )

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
