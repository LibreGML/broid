package ge.mo.lin.feature.main

import ge.mo.lin.common.util.runCatchingCancellable
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import ge.mo.lin.common.data.HomeRepository
import ge.mo.lin.common.data.PartyRoomRepository
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.HomeBannerItem
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.PartyCategory
import ge.mo.lin.common.network.PartyPreviewUser
import ge.mo.lin.common.network.PartyRoom
import ge.mo.lin.common.network.RecentGiftItem
import ge.mo.lin.common.network.RoomVisitItem
import ge.mo.lin.feature.voiceroom.PartyRoomCategories
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

class VoiceRoomRecommendViewModel : ViewModel() {
    private val repository = PartyRoomRepository()
    private val homeRepository = HomeRepository()
    private val mutableState = MutableStateFlow(VoiceRoomRecommendUiState())
    val state = mutableState.asStateFlow()
    private var requestGeneration = 0

    fun load() {
        if (mutableState.value.initialized || mutableState.value.loading) return
        loadCategories()
        loadBanners()
        loadRecentGift()
        loadPage(page = 1, refreshing = false)
    }

    fun selectCategory(categoryId: String?) {
        // 精选（null）默认落到女神，保证副栏选中态
        val resolved = when {
            categoryId == FAVORITE_CATEGORY_ID -> FAVORITE_CATEGORY_ID
            categoryId.isNullOrBlank() -> PartyRoomCategories.GODDESS
            else -> categoryId
        }
        if (mutableState.value.selectedCategory == resolved) {
            refresh()
            return
        }
        val favorite = resolved == FAVORITE_CATEGORY_ID
        val recent = PartyRoomCategories.isRecentTab(resolved)
        mutableState.update {
            it.copy(
                selectedCategory = resolved,
                rooms = emptyList(),
                initialized = false,
                favoriteMode = favorite,
                recentMode = recent,
            )
        }
        when {
            favorite -> loadFavorites()
            recent -> loadRecentVisits()
            else -> loadPage(page = 1, refreshing = false)
        }
    }

    fun refresh() {
        mutableState.update { it.copy(auxFailed = false) }
        loadCategories()
        loadBanners()
        loadRecentGift()
        when {
            mutableState.value.favoriteMode -> loadFavorites(refreshing = true)
            mutableState.value.recentMode -> loadRecentVisits(refreshing = true)
            else -> loadPage(page = 1, refreshing = true)
        }
    }

    private fun loadFavorites(refreshing: Boolean = false) {
        val generation = ++requestGeneration
        mutableState.update {
            it.copy(
                loading = !refreshing,
                refreshing = refreshing,
                loadingMore = false,
                error = null,
                favoriteMode = true,
                recentMode = false,
            )
        }
        viewModelScope.launch {
            runCatching { repository.favoriteRooms(page = 1, pageSize = PAGE_SIZE) }
                .onSuccess { result ->
                    if (generation != requestGeneration || !mutableState.value.favoriteMode) return@onSuccess
                    mutableState.update {
                        it.copy(
                            initialized = true,
                            loading = false,
                            refreshing = false,
                            rooms = result.items,
                            page = result.page,
                            hasMore = result.hasMore,
                            error = null,
                        )
                    }
                }
                .onFailure { throwable ->
                    if (generation != requestGeneration) return@onFailure
                    mutableState.update {
                        it.copy(
                            initialized = true,
                            loading = false,
                            refreshing = false,
                            rooms = emptyList(),
                            error = ApiErrorMapper.message(throwable),
                        )
                    }
                }
        }
    }

    private fun loadRecentVisits(refreshing: Boolean = false) {
        val generation = ++requestGeneration
        mutableState.update {
            it.copy(
                loading = !refreshing,
                refreshing = refreshing,
                loadingMore = false,
                error = null,
                favoriteMode = false,
                recentMode = true,
            )
        }
        viewModelScope.launch {
            runCatchingCancellable {
                NetworkModule.api.recentRoomVisits(limit = RECENT_LIMIT).data.items
            }.onSuccess { items ->
                if (generation != requestGeneration || !mutableState.value.recentMode) return@onSuccess
                mutableState.update {
                    it.copy(
                        initialized = true,
                        loading = false,
                        refreshing = false,
                        rooms = items.map { visit -> visit.toPartyRoom() },
                        page = 1,
                        hasMore = false,
                        error = null,
                    )
                }
            }.onFailure { throwable ->
                if (generation != requestGeneration) return@onFailure
                mutableState.update {
                    it.copy(
                        initialized = true,
                        loading = false,
                        refreshing = false,
                        rooms = emptyList(),
                        error = ApiErrorMapper.message(throwable),
                    )
                }
            }
        }
    }

    private fun loadBanners() {
        loadAux {
            val items = homeRepository.banners("home_hot")
            mutableState.update { it.copy(hotBanners = items) }
        }
        loadAux {
            val items = homeRepository.banners("home_footer")
            mutableState.update { it.copy(footerBanners = items) }
        }
    }

    private fun loadRecentGift() {
        loadAux {
            val items = homeRepository.recentGifts()
            mutableState.update { it.copy(recentGifts = items) }
        }
    }

    fun loadMore() {
        val current = mutableState.value
        if (current.recentMode || current.favoriteMode) return
        if (!current.initialized || current.loading || current.refreshing || current.loadingMore || !current.hasMore) return
        loadPage(page = current.page + 1, refreshing = false, appending = true)
    }

    fun retry() {
        when {
            mutableState.value.favoriteMode -> loadFavorites()
            mutableState.value.recentMode -> loadRecentVisits()
            else -> loadPage(page = 1, refreshing = false)
        }
    }

    private fun loadCategories() {
        loadAux {
            val result = repository.categories()
            mutableState.update { it.copy(categories = PartyRoomCategories.filterHomeTabs(result.items)) }
        }
    }

    private fun loadAux(block: suspend () -> Unit) {
        mutableState.update { it.copy(auxLoading = it.auxLoading + 1) }
        viewModelScope.launch {
            try { block() }
            catch (cancelled: kotlinx.coroutines.CancellationException) { throw cancelled }
            catch (_: Exception) { mutableState.update { it.copy(auxFailed = true) } }
            finally { mutableState.update { it.copy(auxLoading = (it.auxLoading - 1).coerceAtLeast(0)) } }
        }
    }

    private fun loadPage(page: Int, refreshing: Boolean, appending: Boolean = false) {
        val generation = ++requestGeneration
        mutableState.update {
            it.copy(
                loading = !refreshing && !appending,
                refreshing = refreshing,
                loadingMore = appending,
                error = null,
                favoriteMode = false,
                recentMode = false,
            )
        }
        viewModelScope.launch {
            val category = mutableState.value.selectedCategory
            runCatching { repository.rooms(category = category, page = page, pageSize = PAGE_SIZE) }
                .onSuccess { result ->
                    if (generation != requestGeneration || category != mutableState.value.selectedCategory) return@onSuccess
                    mutableState.update { current ->
                        current.copy(
                            initialized = true,
                            loading = false,
                            refreshing = false,
                            loadingMore = false,
                            rooms = if (appending) (current.rooms + result.items).distinctBy(PartyRoom::id) else result.items,
                            page = result.page,
                            hasMore = result.hasMore,
                            error = null,
                        )
                    }
                }
                .onFailure { throwable ->
                    if (generation != requestGeneration) return@onFailure
                    mutableState.update {
                        it.copy(
                            initialized = it.initialized || appending,
                            loading = false,
                            refreshing = false,
                            loadingMore = false,
                            error = ApiErrorMapper.message(throwable),
                        )
                    }
                }
        }
    }

    companion object {
        internal const val FAVORITE_CATEGORY_ID = "ugb:favorite"
        private const val PAGE_SIZE = 20
        private const val RECENT_LIMIT = 50
    }
}

private fun RoomVisitItem.toPartyRoom(): PartyRoom = PartyRoom(
    id = roomId,
    ownerUserId = "",
    title = title.ifBlank { "语音房" },
    category = category,
    coverUrl = coverUrl.ifBlank { null },
    status = if (open) "OPEN" else "CLOSED",
    owner = PartyPreviewUser(id = "", nickname = ""),
    listenerCount = if (open) 1 else 0,
)

data class VoiceRoomRecommendUiState(
    val auxLoading: Int = 0,
    val auxFailed: Boolean = false,
    val initialized: Boolean = false,
    val loading: Boolean = false,
    val refreshing: Boolean = false,
    val loadingMore: Boolean = false,
    val categories: List<PartyCategory> = emptyList(),
    val selectedCategory: String? = PartyRoomCategories.GODDESS,
    val rooms: List<PartyRoom> = emptyList(),
    val page: Int = 0,
    val hasMore: Boolean = false,
    val error: String? = null,
    val hotBanners: List<HomeBannerItem> = emptyList(),
    val footerBanners: List<HomeBannerItem> = emptyList(),
    val recentGifts: List<RecentGiftItem> = emptyList(),
    val favoriteMode: Boolean = false,
    val recentMode: Boolean = false,
)
