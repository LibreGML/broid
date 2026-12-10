package ge.mo.lin.feature.friend

import android.animation.Animator
import android.animation.AnimatorListenerAdapter
import android.animation.AnimatorSet
import android.animation.ObjectAnimator
import android.animation.PropertyValuesHolder
import android.annotation.SuppressLint
import android.content.Context
import android.util.AttributeSet
import android.graphics.Outline
import android.view.LayoutInflater
import android.view.MotionEvent
import android.view.View
import android.view.ViewConfiguration
import android.view.ViewGroup
import android.view.ViewOutlineProvider
import android.view.animation.DecelerateInterpolator
import android.view.animation.OvershootInterpolator
import android.widget.FrameLayout
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.TextView
import androidx.core.content.ContextCompat
import coil.load
import com.google.android.material.card.MaterialCardView
import ge.mo.lin.R
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.network.DiscoverUserItem
import ge.mo.lin.common.ui.UgbTip
import kotlin.math.abs
import kotlin.math.sign

/**
 * 交友发现 · 卡片模式：
 * - 中间顶卡最大，两侧/下层卡片带透视缩放
 * - 拖拽顶卡带旋转；超阈飞出；松手不足则过冲回中
 * - 下一张顶上来回弹对齐；划完从队首循环，永不结束
 */
class DiscoverCardStackView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : FrameLayout(context, attrs) {

    interface Listener {
        fun onOpen(user: DiscoverUserItem)
        fun onFollow(user: DiscoverUserItem)
        fun onNearEnd()
        fun onVisibleUsersChanged()
    }

    var listener: Listener? = null

    private val density = resources.displayMetrics.density
    private val touchSlop = ViewConfiguration.get(context).scaledTouchSlop
    private val users = ArrayList<DiscoverUserItem>()
    private var presence = emptyMap<String, Boolean>()
    private var cursor = 0
    private var dragging = false
    private var animating = false
    private var downX = 0f
    private var downY = 0f
    private var lastX = 0f
    private var activePointerId = MotionEvent.INVALID_POINTER_ID
    /** 动画期间到达的 submit/rebuild 排队，动画结束只推进一次。 */
    private val deferred = ge.mo.lin.common.ui.DeferredRebuild()
    private var pendingSubmit: Pair<List<DiscoverUserItem>, Boolean>? = null

    init {
        clipChildren = false
        clipToPadding = false
        isClickable = true
    }

    fun submit(list: List<DiscoverUserItem>, resetCursor: Boolean = true) {
        if (!deferred.request()) {
            // 飞卡动画中：排队，等动画结束再重建，不能抽走正在飞的卡片。
            pendingSubmit = list to resetCursor
            return
        }
        applySubmit(list, resetCursor)
    }

    private fun applySubmit(list: List<DiscoverUserItem>, resetCursor: Boolean) {
        users.clear()
        users.addAll(list)
        if (users.isEmpty()) {
            cursor = 0
            removeAllViews()
            listener?.onVisibleUsersChanged()
            return
        }
        if (resetCursor) {
            cursor = 0
        } else {
            cursor %= users.size
        }
        rebuild()
    }

    fun patchFollow(userId: String, following: Boolean) {
        val i = users.indexOfFirst { it.id == userId }
        if (i < 0) return
        users[i] = users[i].copy(isFollowing = following)
        rebuild(keepTopTransform = true)
    }

    /** 循环取用户：offset 相对当前顶卡。 */
    private fun userAt(offset: Int): DiscoverUserItem {
        val n = users.size
        val i = ((cursor + offset) % n + n) % n
        return users[i]
    }

    private fun visibleDepth(): Int = minOf(VISIBLE_DEPTH, users.size)

    fun visibleUserIds(): Set<String> = (0 until visibleDepth()).mapTo(mutableSetOf()) { userAt(it).id }

    fun updatePresence(statuses: Map<String, Boolean>) {
        presence = statuses
        for (index in 0 until childCount) {
            val dot = getChildAt(index).findViewById<View>(R.id.cardOnlineDot)
            dot.visibility = if (presence[dot.tag as? String] == true) View.VISIBLE else View.GONE
        }
    }

    private fun rebuild(keepTopTransform: Boolean = false) {
        // 动画中 deferred.request 返回 false：等动画结束后统一重建一次。
        if (!deferred.request()) return
        applyRebuild(keepTopTransform)
    }

    private fun applyRebuild(keepTopTransform: Boolean = false) {
        val topTx = if (keepTopTransform && childCount > 0) getChildAt(childCount - 1).translationX else 0f
        val topTy = if (keepTopTransform && childCount > 0) getChildAt(childCount - 1).translationY else 0f
        val topRot = if (keepTopTransform && childCount > 0) getChildAt(childCount - 1).rotation else 0f
        removeAllViews()
        if (users.isEmpty()) return
        val depthMax = visibleDepth() - 1
        // 先加底层，后加顶卡（最后 child = 顶卡）
        for (depth in depthMax downTo 0) {
            val card = inflateCard(userAt(depth), depth)
            addView(card)
            layoutStacked(card, depth, animate = false)
            if (depth == 0 && keepTopTransform) {
                card.translationX = topTx
                card.translationY = topTy
                card.rotation = topRot
            }
        }
        listener?.onVisibleUsersChanged()
        maybePrefetch()
    }

    private fun inflateCard(user: DiscoverUserItem, depth: Int): View {
        val card = LayoutInflater.from(context).inflate(R.layout.item_friend_discover_card, this, false)
        if (card is MaterialCardView) {
            card.cardElevation = 0f
            card.maxCardElevation = 0f
        }
        // 透视阴影会拉出斜边伪影；彻底关掉 Z 阴影
        card.elevation = 0f
        card.translationZ = 0f
        val lp = LayoutParams(
            (width.takeIf { it > 0 } ?: resources.displayMetrics.widthPixels) - (48 * density).toInt(),
            LayoutParams.WRAP_CONTENT,
        ).apply {
            gravity = android.view.Gravity.CENTER
            topMargin = (8 * density).toInt()
            bottomMargin = (8 * density).toInt()
        }
        card.layoutParams = lp
        bindCard(card, user, interactive = depth == 0)
        card.cameraDistance = 16_000f * density
        return card
    }

    private fun bindCard(root: View, user: DiscoverUserItem, interactive: Boolean) {
        val avatar = root.findViewById<ImageView>(R.id.cardAvatar)
        val online = root.findViewById<View>(R.id.cardOnlineDot)
        val nickname = root.findViewById<TextView>(R.id.cardNickname)
        val bio = root.findViewById<TextView>(R.id.cardBio)
        val metaRow = root.findViewById<LinearLayout>(R.id.cardMetaRow)
        val publicId = root.findViewById<TextView>(R.id.cardPublicId)
        val idChip = root.findViewById<View>(R.id.cardIdChip)
        val copyId = root.findViewById<View>(R.id.cardCopyId)
        val follow = root.findViewById<TextView>(R.id.cardFollow)

        ge.mo.lin.common.ui.CircularAvatar.load(avatar, user.avatarUrl)
        online.tag = user.id
        online.visibility = if (presence[user.id] == true) View.VISIBLE else View.GONE
        nickname.text = user.nickname.ifBlank { "用户${user.id}" }
        bio.text = user.bio?.takeIf { it.isNotBlank() } ?: "这个人很懒，什么都没写"
        val uid = user.publicId?.takeIf { it.isNotBlank() } ?: user.id
        publicId.text = context.getString(R.string.friend_user_id_fmt, uid)
        val copy = View.OnClickListener {
            val cm = context.getSystemService(Context.CLIPBOARD_SERVICE) as android.content.ClipboardManager
            cm.setPrimaryClip(android.content.ClipData.newPlainText("ugb_uid", uid))
            UgbTip.show(this, R.string.friend_user_id_copied)
        }
        idChip.setOnClickListener(if (interactive) copy else null)
        copyId.setOnClickListener(if (interactive) copy else null)

        metaRow.removeAllViews()
        data class Meta(val label: String, val bg: Int, val color: Int)
        val tags = buildList {
            user.gender?.takeIf { it.isNotBlank() }?.let { g ->
                val n = when (g.trim().lowercase()) {
                    "female", "f", "2", "女", "女生" -> "女"
                    "male", "m", "1", "男", "男生" -> "男"
                    else -> g
                }
                when (n) {
                    "女" -> add(Meta("女", R.drawable.bg_friend_tag_female, R.color.friend_tag_female_text))
                    "男" -> add(Meta("男", R.drawable.bg_friend_tag_male, R.color.friend_tag_male_text))
                    else -> add(Meta(n, R.drawable.bg_friend_tag_city, R.color.friend_tag_city_text))
                }
            }
            user.age?.takeIf { it > 0 }?.let {
                add(Meta("${it}岁", R.drawable.bg_friend_tag_age, R.color.friend_tag_age_text))
            }
            user.city?.takeIf { it.isNotBlank() }?.let {
                add(Meta(it, R.drawable.bg_friend_tag_city, R.color.friend_tag_city_text))
            }
        }
        metaRow.visibility = if (tags.isEmpty()) View.GONE else View.VISIBLE
        tags.forEachIndexed { index, meta ->
            val tv = TextView(context).apply {
                text = meta.label
                textSize = 11f
                setTextColor(ContextCompat.getColor(context, meta.color))
                includeFontPadding = false
                background = ContextCompat.getDrawable(context, meta.bg)
                gravity = android.view.Gravity.CENTER
                setPadding((8 * density).toInt(), (3 * density).toInt(), (8 * density).toInt(), (3 * density).toInt())
                layoutParams = LinearLayout.LayoutParams(
                    ViewGroup.LayoutParams.WRAP_CONTENT,
                    ViewGroup.LayoutParams.WRAP_CONTENT,
                ).apply { if (index > 0) marginStart = (6 * density).toInt() }
            }
            metaRow.addView(tv)
        }

        val following = user.isFollowing
        follow.text = context.getString(if (following) R.string.follow_action_done else R.string.follow_action)
        follow.setBackgroundResource(
            if (following) R.drawable.bg_friend_card_md3_follow_done else R.drawable.bg_friend_card_md3_follow,
        )
        follow.setTextColor(
            if (following) {
                ContextCompat.getColor(context, R.color.friend_accent_deep)
            } else {
                0xFFFFFFFF.toInt()
            },
        )
        follow.setOnClickListener(if (interactive) View.OnClickListener { listener?.onFollow(user) } else null)
        follow.isClickable = interactive
        root.setOnClickListener(if (interactive) View.OnClickListener { listener?.onOpen(user) } else null)
        root.isClickable = interactive
    }

    private fun layoutStacked(card: View, depth: Int, animate: Boolean) {
        // 用位移+缩放做层叠；不用 rotationY（圆角斜边伪影）
        val scale = 1f - depth * 0.055f
        val ty = depth * 12f * density
        val tx = when (depth) {
            1 -> -18f * density
            2 -> 18f * density
            else -> 0f
        }
        val alpha = 1f - depth * 0.06f
        card.elevation = 0f
        card.translationZ = 0f
        if (card is MaterialCardView) {
            card.cardElevation = 0f
            card.maxCardElevation = 0f
        }
        if (!animate) {
            card.scaleX = scale
            card.scaleY = scale
            card.translationY = ty
            card.translationX = tx
            card.rotation = 0f
            card.rotationY = 0f
            card.alpha = alpha
            return
        }
        AnimatorSet().apply {
            playTogether(
                ObjectAnimator.ofFloat(card, View.SCALE_X, card.scaleX, scale),
                ObjectAnimator.ofFloat(card, View.SCALE_Y, card.scaleY, scale),
                ObjectAnimator.ofFloat(card, View.TRANSLATION_Y, card.translationY, ty),
                ObjectAnimator.ofFloat(card, View.TRANSLATION_X, card.translationX, tx),
                ObjectAnimator.ofFloat(card, View.ROTATION_Y, card.rotationY, 0f),
                ObjectAnimator.ofFloat(card, View.ALPHA, card.alpha, alpha),
            )
            duration = 280
            interpolator = OvershootInterpolator(1.35f)
            start()
        }
    }

    private fun topCard(): View? = if (childCount == 0) null else getChildAt(childCount - 1)

    @SuppressLint("ClickableViewAccessibility")
    override fun onInterceptTouchEvent(ev: MotionEvent): Boolean {
        if (animating || topCard() == null) return false
        when (ev.actionMasked) {
            MotionEvent.ACTION_DOWN -> {
                activePointerId = ev.getPointerId(0)
                downX = ev.x
                downY = ev.y
                lastX = ev.x
                dragging = false
                parent?.requestDisallowInterceptTouchEvent(false)
            }
            MotionEvent.ACTION_MOVE -> {
                val dx = abs(ev.x - downX)
                val dy = abs(ev.y - downY)
                if (dx > touchSlop && dx > dy * 1.15f) {
                    dragging = true
                    parent?.requestDisallowInterceptTouchEvent(true)
                    return true
                }
            }
            MotionEvent.ACTION_CANCEL, MotionEvent.ACTION_UP -> {
                dragging = false
                activePointerId = MotionEvent.INVALID_POINTER_ID
            }
        }
        return false
    }

    @SuppressLint("ClickableViewAccessibility")
    override fun onTouchEvent(event: MotionEvent): Boolean {
        val card = topCard() ?: return false
        when (event.actionMasked) {
            MotionEvent.ACTION_DOWN -> {
                activePointerId = event.getPointerId(0)
                downX = event.x
                downY = event.y
                lastX = event.x
                dragging = false
                return true
            }
            MotionEvent.ACTION_MOVE -> {
                val idx = event.findPointerIndex(activePointerId)
                if (idx < 0) return false
                val x = event.getX(idx)
                val y = event.getY(idx)
                val dx = x - downX
                val dy = y - downY
                if (!dragging && abs(dx) > touchSlop && abs(dx) > abs(dy) * 1.15f) {
                    dragging = true
                    parent?.requestDisallowInterceptTouchEvent(true)
                }
                if (dragging) {
                    applyDrag(card, dx, dy)
                    lastX = x
                    return true
                }
                return false
            }
            MotionEvent.ACTION_UP, MotionEvent.ACTION_CANCEL -> {
                val idx = event.findPointerIndex(activePointerId)
                val x = if (idx >= 0) event.getX(idx) else lastX
                val dx = x - downX
                val vx = x - lastX
                val wasDragging = dragging
                if (wasDragging) {
                    settleOrFly(card, dx, vx)
                }
                dragging = false
                activePointerId = MotionEvent.INVALID_POINTER_ID
                parent?.requestDisallowInterceptTouchEvent(false)
                return wasDragging
            }
        }
        return false
    }

    private fun applyDrag(card: View, dx: Float, dy: Float) {
        card.translationX = dx
        card.translationY = dy * 0.18f
        card.rotation = (dx / width.coerceAtLeast(1)) * 18f
        card.rotationY = 0f
        for (i in 0 until childCount - 1) {
            val behind = getChildAt(i)
            val depth = childCount - 1 - i
            val progress = (abs(dx) / (width * 0.55f)).coerceIn(0f, 1f)
            val targetScale = (1f - depth * 0.055f) + progress * 0.055f
            behind.scaleX = targetScale
            behind.scaleY = targetScale
            behind.translationY = (depth * 12f * density) * (1f - progress)
            behind.translationX = when (depth) {
                1 -> -18f * density * (1f - progress)
                2 -> 18f * density * (1f - progress)
                else -> 0f
            }
            behind.rotationY = 0f
        }
    }

    private fun settleOrFly(card: View, dx: Float, vx: Float) {
        val threshold = width * 0.28f
        val fling = abs(vx) > 18f * density
        if (abs(dx) > threshold || (fling && abs(dx) > touchSlop * 2)) {
            flyOut(card, if (dx == 0f) sign(vx) else sign(dx))
        } else {
            snapBack(card)
        }
    }

    private fun snapBack(card: View) {
        animating = true
        deferred.beginAnimation()
        AnimatorSet().apply {
            playTogether(
                ObjectAnimator.ofFloat(card, View.TRANSLATION_X, 0f),
                ObjectAnimator.ofFloat(card, View.TRANSLATION_Y, 0f),
                ObjectAnimator.ofFloat(card, View.ROTATION, 0f),
                ObjectAnimator.ofFloat(card, View.ROTATION_Y, 0f),
            )
            duration = 320
            interpolator = OvershootInterpolator(1.6f)
            addListener(object : AnimatorListenerAdapter() {
                override fun onAnimationEnd(animation: Animator) {
                    for (i in 0 until childCount - 1) {
                        val depth = childCount - 1 - i
                        layoutStacked(getChildAt(i), depth, animate = true)
                    }
                    settleAnimation()
                }
            })
            start()
        }
    }

    private fun flyOut(card: View, dir: Float) {
        animating = true
        deferred.beginAnimation()
        val targetX = dir * width * 1.35f
        AnimatorSet().apply {
            playTogether(
                ObjectAnimator.ofFloat(card, View.TRANSLATION_X, targetX),
                ObjectAnimator.ofFloat(card, View.TRANSLATION_Y, -40f * density),
                ObjectAnimator.ofFloat(card, View.ROTATION, dir * 28f),
                ObjectAnimator.ofFloat(card, View.ALPHA, 0f),
            )
            duration = 260
            interpolator = DecelerateInterpolator()
            addListener(object : AnimatorListenerAdapter() {
                override fun onAnimationEnd(animation: Animator) {
                    removeView(card)
                    if (users.isNotEmpty()) {
                        cursor = (cursor + 1) % users.size
                    }
                    promoteNext()
                }
            })
            start()
        }
    }

    private fun promoteNext() {
        if (users.isEmpty()) {
            animating = false
            deferred.cancel()
            pendingSubmit = null
            removeAllViews()
            return
        }
        val want = visibleDepth()
        val remaining = childCount
        for (i in 0 until remaining) {
            val depth = remaining - 1 - i
            layoutStacked(getChildAt(i), depth, animate = true)
        }
        // 循环补底层，直到凑满可见层
        if (remaining < want) {
            val depth = remaining
            val card = inflateCard(userAt(depth), depth)
            addView(card, 0)
            card.scaleX = 0.82f
            card.scaleY = 0.82f
            card.alpha = 0f
            layoutStacked(card, depth, animate = true)
        }
        listener?.onVisibleUsersChanged()
        val top = topCard()
        if (top != null) {
            // 顶卡换人后需重绑交互（原 depth>0 无点击）
            bindCard(top, userAt(0), interactive = true)
            top.pivotX = top.width / 2f
            top.pivotY = top.height / 2f
            val bounce = ObjectAnimator.ofPropertyValuesHolder(
                top,
                PropertyValuesHolder.ofFloat(View.SCALE_X, top.scaleX, 1.04f, 1f),
                PropertyValuesHolder.ofFloat(View.SCALE_Y, top.scaleY, 1.04f, 1f),
                PropertyValuesHolder.ofFloat(View.ROTATION_Y, top.rotationY, 0f),
                PropertyValuesHolder.ofFloat(View.TRANSLATION_X, top.translationX, 0f),
                PropertyValuesHolder.ofFloat(View.TRANSLATION_Y, top.translationY, 0f),
            )
            bounce.duration = 380
            bounce.interpolator = OvershootInterpolator(1.8f)
            bounce.addListener(object : AnimatorListenerAdapter() {
                override fun onAnimationEnd(animation: Animator) {
                    settleAnimation()
                    maybePrefetch()
                }
            })
            bounce.start()
        } else {
            // 没有顶卡属于异常兜底：清掉排队状态后立即重建，避免空卡堆。
            animating = false
            deferred.cancel()
            rebuild()
        }
    }

    /** 动画收尾：先放掉排队标记，再只应用一次排队中的 submit/rebuild。 */
    private fun settleAnimation() {
        animating = false
        if (!deferred.endAnimation()) return
        val pending = pendingSubmit
        pendingSubmit = null
        if (pending != null) {
            applySubmit(pending.first, pending.second)
        } else {
            applyRebuild()
        }
    }

    private fun maybePrefetch() {
        if (users.isEmpty()) return
        // 接近列表尾部时仍预取更多；循环本身不依赖分页
        val untilEnd = users.size - cursor
        if (untilEnd in 1..4) listener?.onNearEnd()
    }

    override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) {
        super.onSizeChanged(w, h, oldw, oldh)
        if (w > 0 && users.isNotEmpty()) rebuild()
    }

    companion object {
        private const val VISIBLE_DEPTH = 3
    }
}
