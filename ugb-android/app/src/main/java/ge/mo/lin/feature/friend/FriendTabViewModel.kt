package ge.mo.lin.feature.friend

import ge.mo.lin.common.util.runCatchingCancellable
import android.content.Context
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import ge.mo.lin.common.location.RegionSession
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.CityCatalog
import ge.mo.lin.common.network.DiscoverUserItem
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.UpdateLocationRequest
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch

class FriendTabViewModel : ViewModel() {
    private val api = NetworkModule.api
    private val mutableState = MutableStateFlow(FriendTabUiState())
    val state = mutableState.asStateFlow()
    private var loadJob: Job? = null
    private var presenceJob: Job? = null
    private var requestGeneration = 0
    /** 只有「前台 + 页面可见」才轮询在线点；退后台 / 切 Tab 时停。 */
    private val presenceGate = ge.mo.lin.common.presence.PresencePollGate()

    init {
        presenceJob = viewModelScope.launch {
            while (isActive) {
                delay(5_000L)
                if (!presenceGate.shouldPoll) continue
                refreshPresenceDots()
            }
        }
    }

    /** 页面 onStart/onStop 驱动：退后台或切走时停止 5s 轮询。 */
    fun setPresenceVisible(visible: Boolean) {
        presenceGate.setForeground(visible)
        presenceGate.setHostVisible(visible)
        if (visible) {
            // 回到前台立刻校正一次，避免绿点在后台期间已经过期。
            viewModelScope.launch { refreshPresenceDots() }
        }
    }

    fun load(force: Boolean = false) {
        if (!force && (mutableState.value.initialized || mutableState.value.loading)) return
        refresh()
    }

    /** 列表在线点：不整表刷新，只批量校正 presence，避免退后台后绿点卡死约 1 分钟。 */
    private suspend fun refreshPresenceDots() {
        val users = mutableState.value.users
        if (users.isEmpty()) return
        val ids = users.map { it.id }.filter { it.isNotBlank() }.distinct().take(100)
        if (ids.isEmpty()) return
        val onlineMap = runCatchingCancellable {
            api.presenceBatch(ids.joinToString(",")).data.items.associate { it.id to it.online }
        }.getOrNull() ?: return
        mutableState.update { state ->
            var changed = false
            val next = state.users.map { u ->
                val o = onlineMap[u.id] ?: return@map u
                if (u.online == o) u else {
                    changed = true
                    u.copy(online = o)
                }
            }
            if (!changed) state else state.copy(users = next)
        }
    }

    fun refresh() {
        loadPage(page = 1, appending = false)
    }

    /** 换一批：只有存在下一页时才翻页；结果全在首屏时禁用，避免第 2 页空列表清空。 */
    fun shuffleDiscover() {
        val current = mutableState.value
        val nextPage = ge.mo.lin.feature.friend.DiscoverShufflePolicy.nextPage(
            page = current.page,
            hasMore = current.hasMore,
            total = current.total,
            pageSize = PAGE_SIZE,
        ) ?: return
        loadPage(page = nextPage, appending = false)
    }

    fun loadMore() {
        val current = mutableState.value
        if (!current.initialized || current.loading || current.loadingMore || !current.hasMore) return
        loadPage(page = current.page + 1, appending = true)
    }

    fun setKeyword(keyword: String) {
        mutableState.update { it.copy(keyword = keyword.trim()) }
    }

    fun setGender(gender: String?) {
        if (mutableState.value.gender == gender) return
        mutableState.update { it.copy(gender = gender) }
        refresh()
    }

    fun setAgeRange(minAge: Int?, maxAge: Int?) {
        val first = minAge?.coerceIn(ge.mo.lin.common.util.AgeBounds.MIN, ge.mo.lin.common.util.AgeBounds.MAX)
        val last = maxAge?.coerceIn(ge.mo.lin.common.util.AgeBounds.MIN, ge.mo.lin.common.util.AgeBounds.MAX)
        val minimum = if (first != null && last != null) minOf(first, last) else first
        val maximum = if (first != null && last != null) maxOf(first, last) else last
        val current = mutableState.value
        if (current.minAge == minimum && current.maxAge == maximum) return
        mutableState.update { it.copy(minAge = minimum, maxAge = maximum) }
        refresh()
    }

    fun setZodiac(zodiac: String?) {
        val normalized = zodiac?.trim()?.takeIf { it.isNotEmpty() }
        if (mutableState.value.zodiac == normalized) return
        mutableState.update { it.copy(zodiac = normalized) }
        refresh()
    }

    fun setVoiceType(voiceType: String?) {
        val normalized = voiceType?.trim()?.takeIf { it.isNotEmpty() }
        if (mutableState.value.voiceType == normalized) return
        mutableState.update { it.copy(voiceType = normalized) }
        refresh()
    }

    fun setCity(city: String, refreshNow: Boolean = true) {
        val normalized = city.trim()
        if (mutableState.value.city == normalized) {
            if (refreshNow) refresh()
            return
        }
        mutableState.update { it.copy(city = normalized) }
        if (refreshNow) refresh()
    }

    fun applySearch() {
        refresh()
    }

    fun resetFilters() {
        mutableState.update {
            it.copy(
                keyword = "",
                gender = null,
                city = "",
                minAge = null,
                maxAge = null,
                zodiac = null,
                voiceType = null,
            )
        }
        refresh()
    }

    fun ensureCityCatalog(
        localFallback: () -> CityCatalog?,
        onReady: (CityCatalog) -> Unit,
        onError: ((String) -> Unit)? = null,
    ) {
        val cached = mutableState.value.cityCatalog
        if (cached != null) {
            onReady(cached)
            return
        }
        viewModelScope.launch {
            val remote = runCatching { api.cityCatalog().data }.getOrNull()
            val catalog = when {
                remote != null && remote.provinces.isNotEmpty() -> remote
                else -> runCatching { localFallback() }.getOrNull()
            }
            if (catalog == null || catalog.provinces.isEmpty()) {
                val message = "城市列表加载失败"
                mutableState.update { it.copy(error = message) }
                onError?.invoke(message)
                return@launch
            }
            mutableState.update { it.copy(cityCatalog = catalog, error = null) }
            onReady(catalog)
        }
    }

    fun locateByGps(
        context: Context,
        latitude: Double,
        longitude: Double,
        localCityFallback: String? = null,
    ) {
        val appCtx = context.applicationContext
        viewModelScope.launch {
            mutableState.update { it.copy(locating = true, error = null) }
            val remote = runCatchingCancellable {
                api.updateLocation(
                    UpdateLocationRequest(
                        latitude = latitude,
                        longitude = longitude,
                        cityHint = localCityFallback,
                    ),
                ).data
            }.getOrNull()
            val city = remote?.city?.trim().orEmpty()
                .ifBlank { localCityFallback?.trim().orEmpty() }
            if (city.isBlank()) {
                mutableState.update {
                    it.copy(locating = false, error = "定位失败，请手动选择城市")
                }
                return@launch
            }
            // Seed publish-time cache so later posts skip Tencent when still nearby.
            RegionSession.remember(
                context = appCtx,
                city = city,
                latitude = latitude,
                longitude = longitude,
                province = remote?.province.orEmpty(),
                userId = NetworkModule.sessions.userId,
            )
            mutableState.update {
                it.copy(
                    locating = false,
                    city = city,
                    locateMessage = city,
                    error = null,
                )
            }
            refresh()
        }
    }

    fun clearLocateMessage() {
        mutableState.update { it.copy(locateMessage = null) }
    }

    fun toggleFollow(user: DiscoverUserItem) {
        viewModelScope.launch {
            runCatching {
                if (user.isFollowing) api.unfollowUser(user.id) else api.followUser(user.id)
            }.onSuccess {
                mutableState.update { state ->
                    state.copy(
                        users = state.users.map {
                            if (it.id == user.id) it.copy(isFollowing = !user.isFollowing) else it
                        },
                    )
                }
            }.onFailure { throwable ->
                mutableState.update { it.copy(error = ApiErrorMapper.message(throwable)) }
            }
        }
    }

    private fun loadPage(page: Int, appending: Boolean) {
        val generation = ++requestGeneration
        loadJob?.cancel()
        mutableState.update {
            it.copy(
                loading = !appending,
                loadingMore = appending,
                error = null,
            )
        }
        val snapshot = mutableState.value
        loadJob = viewModelScope.launch {
            runCatchingCancellable {
                api.discoverUsers(
                    keyword = snapshot.keyword.ifBlank { null },
                    gender = snapshot.gender,
                    city = snapshot.city.ifBlank { null },
                    minAge = snapshot.minAge,
                    maxAge = snapshot.maxAge,
                    zodiac = snapshot.zodiac,
                    voiceType = snapshot.voiceType,
                    page = page,
                    pageSize = PAGE_SIZE,
                ).data
            }.onSuccess { result ->
                if (generation != requestGeneration) return@onSuccess
                mutableState.update { current ->
                    current.copy(
                        initialized = true,
                        loading = false,
                        loadingMore = false,
                        users = if (appending) {
                            (current.users + result.items).distinctBy(DiscoverUserItem::id)
                        } else {
                            result.items
                        },
                        page = result.page,
                        hasMore = result.hasMore,
                        total = result.total,
                        error = null,
                    )
                }
            }.onFailure { throwable ->
                if (generation != requestGeneration) return@onFailure
                mutableState.update {
                    it.copy(
                        initialized = it.initialized || appending,
                        loading = false,
                        loadingMore = false,
                        error = ApiErrorMapper.message(throwable),
                    )
                }
            }
        }
    }

    companion object {
        /** 分页大小：换一批的可用性判定与请求共用同一个值。 */
        const val PAGE_SIZE = 20
    }
}

data class FriendTabUiState(
    val initialized: Boolean = false,
    val loading: Boolean = false,
    val loadingMore: Boolean = false,
    val locating: Boolean = false,
    val users: List<DiscoverUserItem> = emptyList(),
    val page: Int = 0,
    val hasMore: Boolean = false,
    val total: Long = 0,
    val keyword: String = "",
    val gender: String? = null,
    val city: String = "",
    val minAge: Int? = null,
    val maxAge: Int? = null,
    val zodiac: String? = null,
    val voiceType: String? = null,
    val cityCatalog: CityCatalog? = null,
    val locateMessage: String? = null,
    val error: String? = null,
)
