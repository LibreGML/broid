package ge.mo.lin.feature.trend

import android.graphics.Color
import android.os.Bundle
import android.text.SpannableString
import android.text.Spanned
import android.text.style.ForegroundColorSpan
import android.view.LayoutInflater
import android.view.ViewGroup
import android.widget.LinearLayout
import android.view.View
import android.widget.ImageView
import android.widget.TextView
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsAnimationCompat
import androidx.core.view.isVisible
import androidx.core.view.updatePadding
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import ge.mo.lin.common.widget.AcrylicBlurView
import ge.mo.lin.common.ui.ProgressiveFeedImages
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.TrendCommentItem
import ge.mo.lin.common.network.TrendItem
import ge.mo.lin.common.network.TrendLikerItem
import ge.mo.lin.databinding.ActivityTrendDetailBinding
import ge.mo.lin.feature.mine.ReportUserSheet
import kotlinx.coroutines.launch
import ge.mo.lin.common.ui.UgbTip

/** 动态详情+评论（page040 简版）：真实详情/点赞/评论接口。 */
class TrendDetailActivity : BaseActivity<ActivityTrendDetailBinding>() {
    private val api = NetworkModule.api
    private lateinit var attachments: TrendCommentAttachments
    private val trendId: String by lazy { intent.getStringExtra(EXTRA_TREND_ID).orEmpty() }
    private val focusCommentOnOpen: Boolean by lazy { intent.getBooleanExtra(EXTRA_FOCUS_COMMENT, false) }
    private var liked = false
    private var trend: TrendItem? = null
    private var following = false
    private var focusCommentConsumed = false
    private var likerItems: List<TrendLikerItem> = emptyList()
    private var replyTarget: ReplyTarget? = null
    private var replyAnchor: View? = null
    private val expandedReplyRoots = mutableSetOf<String>()
    private val deletingComments = mutableSetOf<String>()

    /** 自行处理 inset：亚克力延伸进系统栏，输入面板跟随真实 IME 高度。 */
    override val fitsSystemWindowInsets = false

    override fun inflateBinding(inflater: LayoutInflater) = ActivityTrendDetailBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setupAcrylicChrome()
        applyFullscreenInsets()
        attachments = TrendCommentAttachments(this, binding)
        binding.backButton.setOnClickListener { finish() }
        binding.likeButton.setOnClickListener { toggleLike() }
        binding.sendComment.setOnClickListener { sendComment() }
        binding.replyCancel.setOnClickListener { clearReplyTarget() }
        binding.moreButton.setOnClickListener { showMoreMenu() }
        binding.shareButton.setOnClickListener { shareTrend() }
        binding.hiButton.setOnClickListener { sendHi() }
        binding.followButton.setOnClickListener { toggleFollow() }
        binding.authorAvatar.setOnClickListener { openAuthorProfile() }
        binding.authorName.setOnClickListener { openAuthorProfile() }
        binding.likesSummary.setOnClickListener { showLikersSheet() }
        binding.likeAvatars.setOnClickListener { showLikersSheet() }
        bindFastChips()
        load()
    }

    private fun setupAcrylicChrome() {
        val radius = 32f * resources.displayMetrics.density
        binding.bottomChrome.outlineProvider = object : android.view.ViewOutlineProvider() {
            override fun getOutline(view: View, outline: android.graphics.Outline) {
                outline.setRoundRect(0, 0, view.width, view.height + radius.toInt(), radius)
            }
        }
        binding.bottomChrome.clipToOutline = true
        for (blur in listOf(binding.topChromeBlur, binding.bottomChromeBlur)) {
            blur.setupWith(
                target = binding.detailBlurCapture,
                overlay = AcrylicBlurView.CHROME_OVERLAY,
                radiusDp = 52f,
                downsample = 4f,
            )
        }
        val sync = View.OnLayoutChangeListener { _, _, _, _, _, _, _, _, _ -> syncScrollChromePadding() }
        binding.topChrome.addOnLayoutChangeListener(sync)
        binding.bottomChrome.addOnLayoutChangeListener(sync)
        binding.root.post { syncScrollChromePadding() }
    }

    private fun syncScrollChromePadding() {
        // Content scrolls behind the frost, while first/last rows remain fully reachable.
        val top = binding.topChrome.height
        val bottom = binding.bottomChrome.height
        if (binding.detailScroll.paddingTop != top || binding.detailScroll.paddingBottom != bottom) {
            binding.detailScroll.updatePadding(top = top, bottom = bottom)
        }
    }

    private fun applyFullscreenInsets() {
        window.statusBarColor = Color.TRANSPARENT
        window.navigationBarColor = Color.TRANSPARENT
        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.Q) {
            window.isNavigationBarContrastEnforced = false
            window.isStatusBarContrastEnforced = false
        }
        WindowCompat.getInsetsController(window, window.decorView).apply {
            isAppearanceLightStatusBars = true
            isAppearanceLightNavigationBars = true
        }
        val baseBottom = (8f * resources.displayMetrics.density).toInt()
        var imeAnimating = false
        var imeVisible = false
        binding.bottomChromeContent.updatePadding(bottom = baseBottom)
        fun keepReplyVisible() {
            val anchor = replyAnchor ?: return
            binding.detailScroll.post {
                if (!isDestroyed && imeVisible && anchor.isAttachedToWindow) {
                    anchor.requestRectangleOnScreen(android.graphics.Rect(0, 0, anchor.width, anchor.height), false)
                }
            }
        }
        fun applyInsets(insets: WindowInsetsCompat) {
            val bars = insets.getInsets(
                WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout(),
            )
            val ime = insets.getInsets(WindowInsetsCompat.Type.ime())
            if (binding.statusBarSpace.height != bars.top) {
                binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also { it.height = bars.top }
            }
            // Resize the available page, never turn the composer into a keyboard-sized spacer.
            val visible = ime.bottom > bars.bottom
            binding.root.updatePadding(left = bars.left, right = bars.right, bottom = if (visible) ime.bottom else 0)
            binding.bottomChromeContent.updatePadding(bottom = baseBottom + if (visible) 0 else bars.bottom)
            binding.fastCommentsScroll.isVisible = !visible
            if (visible != imeVisible) {
                imeVisible = visible
                if (visible && !imeAnimating) keepReplyVisible()
            }
        }
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            if (!imeAnimating) applyInsets(insets)
            insets
        }
        ViewCompat.setWindowInsetsAnimationCallback(binding.root, object : WindowInsetsAnimationCompat.Callback(DISPATCH_MODE_CONTINUE_ON_SUBTREE) {
            override fun onPrepare(animation: WindowInsetsAnimationCompat) {
                if (animation.typeMask and WindowInsetsCompat.Type.ime() != 0) imeAnimating = true
            }
            override fun onProgress(insets: WindowInsetsCompat, runningAnimations: MutableList<WindowInsetsAnimationCompat>): WindowInsetsCompat {
                if (imeAnimating) applyInsets(insets)
                return insets
            }
            override fun onEnd(animation: WindowInsetsAnimationCompat) {
                if (animation.typeMask and WindowInsetsCompat.Type.ime() != 0) {
                    imeAnimating = false
                    ViewCompat.getRootWindowInsets(binding.root)?.let(::applyInsets)
                    keepReplyVisible()
                }
            }
        })
        ViewCompat.requestApplyInsets(binding.root)
    }

    private fun bindFastChips() {
        val container = binding.fastComments
        for (i in 0 until container.childCount) {
            val child = container.getChildAt(i)
            if (child is TextView && child.id != R.id.civilCommentReminder) {
                child.setOnClickListener {
                    val chip = child.text?.toString().orEmpty()
                    attachments.showTextInput()
                    binding.commentInput.setText(chip)
                    binding.commentInput.setSelection(chip.length)
                }
            }
        }
    }

    private fun load() {
        if (trendId.isBlank()) return
        lifecycleScope.launch {
            runCatching { api.trendDetail(trendId) }
                .onSuccess { result ->
                    val item = result.data.trend
                    trend = item
                    liked = item.liked
                    binding.contentText.text = displayTrendContent(item.content)
                    renderImages(item.mediaJson, item.likesCount, item.commentsCount)
                    binding.authorName.text = item.nickname
                    binding.timeText.text = relativeTime(item.createdAt).orEmpty()
                    binding.authorAvatar.clipToOutline = true
                    binding.authorAvatar.outlineProvider = object : android.view.ViewOutlineProvider() {
                        override fun getOutline(view: View, outline: android.graphics.Outline) {
                            outline.setOval(0, 0, view.width, view.height)
                        }
                    }
                    bindCircleAvatar(binding.authorAvatar, item.avatarUrl)
                    renderLike(item.likesCount)
                    binding.commentsCount.text = item.commentsCount.toString()
                    binding.commentsTitle.text = getString(R.string.trend_comments_count_fmt, item.commentsCount)
                    renderComments(result.data.comments)
                    val me = ge.mo.lin.common.storage.SessionStore().userId
                    val isSelf = item.userId.isNotBlank() && item.userId == me
                    binding.hiFollowCombo.visibility = if (isSelf) View.GONE else View.VISIBLE
                    following = item.following
                    renderFollow()
                    if (!isSelf && !item.following) refreshFollowState(item.userId)
                    refreshLikers()
                    maybeFocusComment()
                }
                .onFailure {
                    UgbTip.show(binding.root, ApiErrorMapper.message(it))
                }
        }
    }

    private fun refreshLikers() {
        if (trendId.isBlank()) return
        lifecycleScope.launch {
            val items = runCatching { api.trendLikers(trendId).data.items }
                .getOrDefault(emptyList())
            likerItems = items
            bindLikeAvatars(items)
            binding.likesSummary.text = getString(
                R.string.trend_likes_fmt,
                trend?.likesCount ?: items.size,
            )
        }
    }

    private fun bindLikeAvatars(likers: List<TrendLikerItem>) {
        val row = binding.likeAvatars
        row.removeAllViews()
        val likeCount = trend?.likesCount ?: likers.size
        if (likeCount <= 0 && likers.isEmpty()) {
            row.visibility = View.GONE
            return
        }
        row.visibility = View.VISIBLE
        val density = resources.displayMetrics.density
        val size = (22 * density).toInt()
        val overlap = (-6 * density).toInt()
        val urls = likers.mapNotNull { it.avatarUrl?.takeIf { url -> url.isNotBlank() } }
        val show = when {
            urls.isNotEmpty() -> urls.size.coerceAtMost(3)
            likeCount > 0 -> 1
            else -> 0
        }
        if (show == 0) {
            row.visibility = View.GONE
            return
        }
        repeat(show) { index ->
            val iv = ImageView(this).apply {
                layoutParams = LinearLayout.LayoutParams(size, size).also {
                    if (index > 0) it.marginStart = overlap
                }
                scaleType = ImageView.ScaleType.CENTER_CROP
                clipToOutline = true
                outlineProvider = object : android.view.ViewOutlineProvider() {
                    override fun getOutline(view: View, outline: android.graphics.Outline) {
                        outline.setOval(0, 0, view.width, view.height)
                    }
                }
            }
            val url = urls.getOrNull(index)
            if (url.isNullOrBlank()) {
                iv.setImageResource(R.drawable.bg_mine_avatar)
            } else {
                bindCircleAvatar(iv, url)
            }
            row.addView(iv)
        }
    }

    private fun renderImages(mediaJson: String, likeCount: Int = 0, commentCount: Int = 0) {
        val parts = TrendMedia.parts(mediaJson, ge.mo.lin.common.config.ApiConfig.baseUrl)
        val urls = parts.visuals
        binding.imageGrid.removeAllViews()
        if (!TrendVideoUi.bind(binding.imageGrid, urls)) {
            TrendImageGrid.bind(binding.imageGrid, urls, likeCount, commentCount)
        }
        TrendVoiceUi.bind(binding.voiceSlot, parts.audioUrl)
    }

    private fun renderLike(count: Int) {
        binding.likesCount.text = count.toString()
        binding.likesSummary.text = getString(R.string.trend_likes_fmt, count)
        bindLikeAvatars(likerItems)
        binding.likeButton.setImageResource(
            if (liked) R.drawable.icon_trend_praise else R.drawable.icon_trend_no_praise,
        )
    }

    private fun toggleLike() {
        lifecycleScope.launch {
            runCatching {
                if (liked) api.unlikeTrend(trendId) else api.likeTrend(trendId)
            }.onSuccess { result ->
                liked = result.data.liked
                val count = result.data.likesCount
                trend = trend?.copy(likesCount = count, liked = liked)
                renderLike(count)
                refreshLikers()
            }.onFailure {
                UgbTip.show(binding.root, ApiErrorMapper.message(it))
            }
        }
    }

    private fun openAuthorProfile() {
        val uid = trend?.userId?.takeIf { it.isNotBlank() } ?: return
        ge.mo.lin.feature.mine.UserProfileActivity.start(this, uid)
    }

    private fun shareTrend() {
        val item = trend ?: return
        val payload = "${item.nickname}：${displayTrendContent(item.content)}"
        val sheet = com.google.android.material.bottomsheet.BottomSheetDialog(
            this,
            R.style.Theme_Ugb_BottomSheet,
        )
        val panel = layoutInflater.inflate(R.layout.bottom_sheet_trend_share, null)
        panel.findViewById<TextView>(R.id.trendSharePreview).text = payload
        panel.findViewById<View>(R.id.trendShareCopy).setOnClickListener {
            copyShareText(payload)
            sheet.dismiss()
            UgbTip.show(binding.root, R.string.trend_share_copied)
        }
        panel.findViewById<View>(R.id.trendShareSystem).setOnClickListener {
            sheet.dismiss()
            val send = android.content.Intent(android.content.Intent.ACTION_SEND).apply {
                type = "text/plain"
                putExtra(android.content.Intent.EXTRA_TEXT, payload)
            }
            val chooser = android.content.Intent.createChooser(send, getString(R.string.trend_share))
            if (chooser.resolveActivity(packageManager) != null) {
                runCatching { startActivity(chooser) }.onFailure {
                    copyShareText(payload)
                    UgbTip.show(binding.root, R.string.trend_share_no_app)
                }
            } else {
                copyShareText(payload)
                UgbTip.show(binding.root, R.string.trend_share_no_app)
            }
        }
        panel.findViewById<View>(R.id.trendShareCancel).setOnClickListener { sheet.dismiss() }
        sheet.setContentView(panel)
        sheet.show()
    }

    private fun copyShareText(text: String) {
        val cm = getSystemService(CLIPBOARD_SERVICE) as android.content.ClipboardManager
        cm.setPrimaryClip(android.content.ClipData.newPlainText("trend", text))
    }

    private fun maybeFocusComment() {
        if (!focusCommentOnOpen || focusCommentConsumed || isFinishing) return
        focusCommentConsumed = true
        binding.root.post {
            if (isFinishing) return@post
            attachments.showTextInput()
            binding.commentInput.requestFocus()
            val imm = getSystemService(android.content.Context.INPUT_METHOD_SERVICE)
                as? android.view.inputmethod.InputMethodManager
            imm?.showSoftInput(binding.commentInput, android.view.inputmethod.InputMethodManager.SHOW_IMPLICIT)
        }
    }

    private fun sendHi() {
        val uid = trend?.userId?.takeIf { it.isNotBlank() } ?: return
        val me = ge.mo.lin.common.storage.SessionStore().userId
        if (uid == me) return
        lifecycleScope.launch {
            runCatching {
                val conv = api.directConversation(
                    ge.mo.lin.common.network.DirectConversationRequest(uid),
                )
                startActivity(
                    android.content.Intent(this@TrendDetailActivity, ge.mo.lin.feature.mine.ChatActivity::class.java)
                        .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_CONVERSATION_ID, conv.data.conversationId)
                        .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_PEER_ID, uid)
                        .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_PEER_NAME, trend?.nickname.orEmpty())
                        .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_PEER_AVATAR, trend?.avatarUrl),
                )
            }.onFailure {
                UgbTip.show(binding.root, ApiErrorMapper.message(it))
            }
        }
    }

    private fun refreshFollowState(userId: String) {
        if (userId.isBlank()) return
        lifecycleScope.launch {
            runCatching { api.userProfile(userId) }
                .onSuccess { following = it.isFollowing; renderFollow() }
        }
    }

    private fun toggleFollow() {
        val uid = trend?.userId?.takeIf { it.isNotBlank() } ?: return
        lifecycleScope.launch {
            runCatching {
                if (following) api.unfollowUser(uid) else api.followUser(uid)
            }.onSuccess {
                following = it.following
                renderFollow()
            }.onFailure {
                UgbTip.show(binding.root, ApiErrorMapper.message(it))
            }
        }
    }

    private fun renderFollow() {
        binding.followButton.text = getString(
            if (following) R.string.trend_following else R.string.trend_follow,
        )
    }

    private fun showMoreMenu() {
        val uid = trend?.userId.orEmpty()
        val me = ge.mo.lin.common.storage.SessionStore().userId
        val isSelf = uid.isNotBlank() && uid == me
        val sheet = com.google.android.material.bottomsheet.BottomSheetDialog(
            this,
            R.style.Theme_Ugb_BottomSheet,
        )
        val panel = layoutInflater.inflate(R.layout.bottom_sheet_trend_more, null)
        val profile = panel.findViewById<android.view.View>(R.id.trendMoreProfile)
        val report = panel.findViewById<android.view.View>(R.id.trendMoreReport)
        val delete = panel.findViewById<android.view.View>(R.id.trendMoreDelete)
        profile.visibility = if (uid.isBlank() || isSelf) android.view.View.GONE else android.view.View.VISIBLE
        report.visibility = if (isSelf) android.view.View.GONE else android.view.View.VISIBLE
        delete.visibility = if (isSelf) android.view.View.VISIBLE else android.view.View.GONE
        panel.findViewById<android.view.View>(R.id.trendMoreShare).setOnClickListener {
            sheet.dismiss()
            shareTrend()
        }
        report.setOnClickListener {
            sheet.dismiss()
            ReportUserSheet.show(this)
        }
        profile.setOnClickListener {
            sheet.dismiss()
            openAuthorProfile()
        }
        delete.setOnClickListener {
            sheet.dismiss()
            confirmDeleteOwnTrend()
        }
        panel.findViewById<android.view.View>(R.id.trendMoreCancel).setOnClickListener { sheet.dismiss() }
        sheet.setContentView(panel)
        sheet.show()
    }

    private fun confirmDeleteOwnTrend() {
        if (trendId.isBlank()) return
        ge.mo.lin.ui.common.UgbDialog.Builder(this)
            .setTitle(getString(R.string.trend_delete_confirm_title))
            .setMessage(getString(R.string.trend_delete_confirm_message))
            .setPositiveButtonStyle(R.drawable.bg_trend_send)
            .setNegativeButtonStyle(
                R.drawable.bg_trend_comment_cancel,
                androidx.core.content.ContextCompat.getColor(this, R.color.trend_comment_blue),
            )
            .setNegativeButton(getString(R.string.common_cancel))
            .setPositiveButton(getString(R.string.trend_delete)) {
                lifecycleScope.launch {
                    runCatching { api.deleteTrend(trendId) }
                        .onSuccess {
                            UgbTip.success(this@TrendDetailActivity, getString(R.string.trend_delete_done))
                            setResult(RESULT_OK)
                            finish()
                        }
                        .onFailure {
                            UgbTip.show(binding.root, ApiErrorMapper.message(it))
                        }
                }
            }
            .show()
    }

    override fun onStop() {
        if (::attachments.isInitialized) attachments.onStop()
        TrendVoicePlayback.stop()
        super.onStop()
    }

    override fun onDestroy() {
        if (::attachments.isInitialized) attachments.close()
        TrendVoicePlayback.stop()
        super.onDestroy()
    }

    private fun sendComment() {
        if (!attachments.readyForSend || !attachments.sameAccount()) return
        val raw = binding.commentInput.text?.toString().orEmpty()
        val content = raw.trim()
        val media = attachments.media
        if (content.isEmpty() && media == null) return
        if (content.codePointCount(0, content.length) > 200) { UgbTip.show(binding.root, "评论最多200字"); return }
        val parent = replyTarget
        attachments.sending = true
        lifecycleScope.launch {
            try {
                ge.mo.lin.common.network.SessionIntent.run(attachments.origin) {
                    api.commentTrend(trendId, ge.mo.lin.common.network.TrendCommentRequest(content, parent?.parentId, media))
                }
                if (!attachments.sameAccount()) return@launch
                if (binding.commentInput.text?.toString() == raw) binding.commentInput.setText("")
                if (replyTarget == parent) clearReplyTarget()
                attachments.clear()
                WindowCompat.getInsetsController(window, binding.root).hide(WindowInsetsCompat.Type.ime())
                load()
            } catch (failure: Throwable) {
                if (failure is kotlinx.coroutines.CancellationException) throw failure
                if (attachments.sameAccount()) UgbTip.show(binding.root, ApiErrorMapper.message(failure))
            } finally { attachments.sending = false }
        }
    }

    private fun beginReply(parentId: String, nickname: String, anchor: View) {
        attachments.showTextInput()
        replyTarget = ReplyTarget(parentId = parentId, replyToNickname = nickname)
        replyAnchor = anchor
        binding.replyTargetBar.visibility = View.VISIBLE
        binding.replyTargetLabel.text = getString(R.string.trend_reply_hint, nickname)
        binding.commentInput.hint = getString(R.string.trend_reply_hint, nickname)
        binding.commentInput.requestFocus()
        val imm = getSystemService(INPUT_METHOD_SERVICE) as? android.view.inputmethod.InputMethodManager
        imm?.showSoftInput(binding.commentInput, android.view.inputmethod.InputMethodManager.SHOW_IMPLICIT)
        if (ViewCompat.getRootWindowInsets(binding.root)?.isVisible(WindowInsetsCompat.Type.ime()) == true) {
            binding.detailScroll.post {
                if (anchor.isAttachedToWindow) anchor.requestRectangleOnScreen(android.graphics.Rect(0, 0, anchor.width, anchor.height), false)
            }
        }
    }

    private fun clearReplyTarget() {
        replyTarget = null
        replyAnchor = null
        binding.replyTargetBar.visibility = View.GONE
        binding.replyTargetLabel.text = ""
        binding.commentInput.hint = getString(R.string.trend_comment_hint_detail)
    }

    private fun renderComments(comments: List<TrendCommentItem>) = with(binding) {
        commentsList.removeAllViews()
        val trees = groupCommentTrees(comments)
        commentsEmpty.visibility = if (trees.isEmpty()) View.VISIBLE else View.GONE
        trees.forEach { (root, replies) ->
            val row = layoutInflater.inflate(R.layout.item_trend_comment_row, commentsList, false)
            row.findViewById<TextView>(R.id.commentName).text = root.nickname
            row.findViewById<TextView>(R.id.commentContent).apply { text = commentText(root); isVisible = !root.deleted && text.isNotBlank() }
            row.findViewById<View>(R.id.commentDeletedNotice).isVisible = root.deleted
            attachments.bind(row.findViewById(R.id.commentMedia), root.media.takeUnless { root.deleted })
            bindOwnDelete(row.findViewById(R.id.commentDelete), root)
            row.findViewById<TextView>(R.id.commentReply).isVisible = !root.deleted
            row.findViewById<TextView>(R.id.commentTime).text = relativeTime(root.createdAt).orEmpty()
            bindCircleAvatar(row.findViewById(R.id.commentAvatar), root.avatarUrl)
            row.findViewById<TextView>(R.id.commentReply).setOnClickListener {
                beginReply(root.id, root.nickname, row.findViewById(if (root.media != null && commentText(root).isBlank()) R.id.commentMedia else R.id.commentContent))
            }
            bindReplyBlock(
                repliesContainer = row.findViewById(R.id.repliesContainer),
                expandView = row.findViewById(R.id.repliesExpand),
                root = root,
                replies = replies,
            )
            commentsList.addView(row)
        }
    }

    private fun bindReplyBlock(
        repliesContainer: LinearLayout,
        expandView: TextView,
        root: TrendCommentItem,
        replies: List<TrendCommentItem>,
    ) {
        repliesContainer.removeAllViews()
        if (replies.isEmpty()) {
            repliesContainer.visibility = View.GONE
            expandView.visibility = View.GONE
            return
        }
        repliesContainer.visibility = View.VISIBLE
        val expanded = root.id in expandedReplyRoots
        val visible = if (expanded || replies.size <= DEFAULT_VISIBLE_REPLIES) {
            replies
        } else {
            replies.take(DEFAULT_VISIBLE_REPLIES)
        }
        visible.forEach { reply ->
            val replyRow = layoutInflater.inflate(R.layout.item_trend_comment_reply, repliesContainer, false)
            replyRow.findViewById<TextView>(R.id.replyName).text = reply.nickname
            attachments.bind(replyRow.findViewById(R.id.replyMedia), reply.media)
            replyRow.findViewById<TextView>(R.id.replyContent).apply { text = formatReplyContent(reply, root.nickname); isVisible = text.isNotBlank() }
            bindOwnDelete(replyRow.findViewById(R.id.replyDelete), reply)
            replyRow.findViewById<TextView>(R.id.replyTime).text =
                relativeTime(reply.createdAt).orEmpty()
            bindCircleAvatar(replyRow.findViewById(R.id.replyAvatar), reply.avatarUrl)
            replyRow.findViewById<TextView>(R.id.replyAction).setOnClickListener {
                // 传被点回复的 id：服务端会归一 parent 到根，并正确填 replyTo
                beginReply(reply.id, reply.nickname, replyRow.findViewById(if (reply.media != null && commentText(reply).isBlank()) R.id.replyMedia else R.id.replyContent))
            }
            repliesContainer.addView(replyRow)
        }
        if (replies.size <= DEFAULT_VISIBLE_REPLIES) {
            expandView.visibility = View.GONE
            return
        }
        expandView.visibility = View.VISIBLE
        if (expanded) {
            expandView.text = getString(R.string.trend_replies_collapse)
            expandView.setOnClickListener {
                expandedReplyRoots.remove(root.id)
                bindReplyBlock(repliesContainer, expandView, root, replies)
            }
        } else {
            val hidden = replies.size - DEFAULT_VISIBLE_REPLIES
            expandView.text = getString(R.string.trend_replies_expand_fmt, hidden)
            expandView.setOnClickListener {
                expandedReplyRoots.add(root.id)
                bindReplyBlock(repliesContainer, expandView, root, replies)
            }
        }
    }

    private fun formatReplyContent(reply: TrendCommentItem, rootAuthorNickname: String): CharSequence {
        val target = reply.replyToNickname?.takeIf { it.isNotBlank() }
        if (target != null && !target.equals(rootAuthorNickname, ignoreCase = false)) {
            val prefix = getString(R.string.trend_reply_prefix, target)
            val spannable = SpannableString(prefix + commentText(reply))
            spannable.setSpan(
                ForegroundColorSpan(0xFF999999.toInt()),
                0,
                prefix.length,
                Spanned.SPAN_EXCLUSIVE_EXCLUSIVE,
            )
            return spannable
        }
        return commentText(reply)
    }

    private fun commentText(item: TrendCommentItem): String = when {
        item.deleted -> "该评论已删除"
        item.media == null -> item.content
        item.text != null -> item.text
        item.content == "[图片]" || item.content == "[语音]" -> ""
        else -> item.content
    }

    private fun bindOwnDelete(button: TextView, item: TrendCommentItem) {
        button.isVisible = !item.deleted && item.userId.isNotBlank() && item.userId == NetworkModule.sessions.userId
        button.isEnabled = item.id !in deletingComments
        button.contentDescription = if (item.parentId.isNullOrBlank()) "删除自己的评论" else "删除自己的回复"
        button.setOnClickListener {
            if (!attachments.sameAccount() || item.id in deletingComments) return@setOnClickListener
            ge.mo.lin.ui.common.UgbDialog.Builder(this)
                .setTitle("删除这条评论？")
                .setMessage("删除后无法恢复。该评论下的其他回复会保留。")
                .setPositiveButtonStyle(R.drawable.bg_trend_send)
                .setNegativeButtonStyle(R.drawable.bg_trend_comment_cancel, androidx.core.content.ContextCompat.getColor(this, R.color.trend_comment_blue))
                .setNegativeButton("取消")
                .setPositiveButton("删除") {
                    if (deletingComments.add(item.id)) {
                        button.isEnabled = false
                        lifecycleScope.launch {
                            try {
                                ge.mo.lin.common.network.SessionIntent.run(attachments.origin) { api.deleteTrendComment(trendId, item.id) }
                                if (attachments.sameAccount()) {
                                    if (replyTarget?.parentId == item.id) clearReplyTarget()
                                    attachments.stopCommentPlayback()
                                    load()
                                }
                            } catch (failure: Throwable) {
                                if (failure is kotlinx.coroutines.CancellationException) throw failure
                                if (attachments.sameAccount()) UgbTip.show(binding.root, ApiErrorMapper.message(failure))
                            } finally { deletingComments.remove(item.id); button.isEnabled = true }
                        }
                    }
                }.show().asDialog().findViewById<View>(R.id.dialogCard)?.apply {
                    (background?.mutate() as? android.graphics.drawable.GradientDrawable)?.apply {
                        setColor(android.graphics.Color.WHITE)
                        setStroke((resources.displayMetrics.density + .5f).toInt(), 0xFFD7EDF5.toInt())
                    }
                    elevation = 0f
                    invalidateOutline()
                }
        }
    }

    private fun bindCircleAvatar(view: ImageView, url: String?) {
        view.scaleType = ImageView.ScaleType.CENTER_CROP
        view.clipToOutline = true
        view.outlineProvider = object : android.view.ViewOutlineProvider() {
            override fun getOutline(view: View, outline: android.graphics.Outline) {
                outline.setOval(0, 0, view.width.coerceAtLeast(1), view.height.coerceAtLeast(1))
            }
        }
        ProgressiveFeedImages.bind(view, MediaUrl.resolve(url)) {
            view.setImageResource(R.drawable.bg_mine_avatar)
        }
        if (url.isNullOrBlank()) view.setImageResource(R.drawable.bg_mine_avatar)
    }

    private fun groupCommentTrees(
        comments: List<TrendCommentItem>,
    ): List<Pair<TrendCommentItem, List<TrendCommentItem>>> {
        val byId = comments.associateBy { it.id }
        val roots = comments.filter { it.parentId.isNullOrBlank() }
        val rootIds = roots.map { it.id }.toSet()
        val children = mutableMapOf<String, MutableList<TrendCommentItem>>()
        comments.forEach { comment ->
            val rawParent = comment.parentId?.takeIf { it.isNotBlank() } ?: return@forEach
            val parent = byId[rawParent]
            val rootId = when {
                parent == null -> null
                parent.parentId.isNullOrBlank() -> parent.id
                else -> parent.parentId
            }
            if (rootId != null && rootId in rootIds) {
                children.getOrPut(rootId) { mutableListOf() }.add(comment)
            }
        }
        return roots.map { root -> root to (children[root.id] ?: emptyList()) }
    }

    /** 点赞人数摘要 → 点赞用户列表（对照 CUCU 动态详情）。 */
    private fun showLikersSheet() {
        val sheet = com.google.android.material.bottomsheet.BottomSheetDialog(this)
        val panel = layoutInflater.inflate(R.layout.bottom_sheet_trend_likers, null)
        val title = panel.findViewById<TextView>(R.id.likersTitle)
        val empty = panel.findViewById<TextView>(R.id.likersEmpty)
        val list = panel.findViewById<RecyclerView>(R.id.likersList)
        val count = trend?.likesCount ?: likerItems.size
        title.text = getString(R.string.trend_likes_title_fmt, count)
        list.layoutManager = LinearLayoutManager(this)
        empty.visibility = View.GONE
        sheet.setContentView(panel)
        sheet.show()
        lifecycleScope.launch {
            val items = runCatching { api.trendLikers(trendId).data.items }
                .onFailure {
                    UgbTip.show(binding.root, ApiErrorMapper.message(it))
                }
                .getOrDefault(emptyList())
            likerItems = items
            bindLikeAvatars(items)
            if (items.isEmpty()) {
                title.text = getString(R.string.trend_likes_title_fmt, 0)
                empty.visibility = View.VISIBLE
                list.visibility = View.GONE
                return@launch
            }
            title.text = getString(R.string.trend_likes_title_fmt, items.size)
            empty.visibility = View.GONE
            list.visibility = View.VISIBLE
            list.adapter = object : RecyclerView.Adapter<RecyclerView.ViewHolder>() {
                override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): RecyclerView.ViewHolder {
                    val row = layoutInflater.inflate(R.layout.item_trend_liker_row, parent, false)
                    return object : RecyclerView.ViewHolder(row) {}
                }

                override fun getItemCount() = items.size

                override fun onBindViewHolder(holder: RecyclerView.ViewHolder, position: Int) {
                    val item = items[position]
                    val root = holder.itemView
                    root.findViewById<TextView>(R.id.likerName).text =
                        item.nickname.ifBlank { getString(R.string.app_name) }
                    root.findViewById<TextView>(R.id.likerBio).text =
                        item.bio.ifBlank { "这个人很懒，什么都没写" }
                    root.findViewById<ImageView>(R.id.likerAvatar).apply {
                        clipToOutline = true
                        outlineProvider = object : android.view.ViewOutlineProvider() {
                            override fun getOutline(view: View, outline: android.graphics.Outline) {
                                outline.setOval(0, 0, view.width.coerceAtLeast(1), view.height.coerceAtLeast(1))
                            }
                        }
                        bindCircleAvatar(this, item.avatarUrl)
                    }
                    root.setOnClickListener {
                        if (item.userId.isNotBlank()) {
                            ge.mo.lin.feature.mine.UserProfileActivity.start(this@TrendDetailActivity, item.userId)
                        }
                    }
                }
            }
        }
    }

    private data class ReplyTarget(
        val parentId: String,
        val replyToNickname: String,
    )

    companion object {
        const val EXTRA_TREND_ID = "trend_id"
        const val EXTRA_FOCUS_COMMENT = "focus_comment"
        private const val DEFAULT_VISIBLE_REPLIES = 2
    }

    private fun relativeTime(createdAt: String?): String? {
        if (createdAt.isNullOrBlank()) return null
        return try {
            val format = java.text.SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss", java.util.Locale.US)
            format.timeZone = java.util.TimeZone.getTimeZone("UTC")
            val parsed = format.parse(createdAt.substringBefore('.')) ?: return null
            val diffMin = (System.currentTimeMillis() - parsed.time) / 60000
            when {
                diffMin < 1 -> "刚刚"
                diffMin < 60 -> "${diffMin}分钟前"
                diffMin < 60 * 24 -> "${diffMin / 60}小时前"
                else -> "${diffMin / (60 * 24)}天前"
            }
        } catch (_: Exception) {
            null
        }
    }
}
