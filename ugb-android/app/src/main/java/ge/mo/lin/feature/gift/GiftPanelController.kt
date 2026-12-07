package ge.mo.lin.feature.gift

import android.app.Activity
import android.content.Intent
import android.graphics.BitmapFactory
import android.graphics.Color
import android.graphics.Outline
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.view.ViewOutlineProvider
import android.widget.ImageView
import android.widget.TextView
import androidx.core.view.isVisible
import androidx.lifecycle.LifecycleOwner
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import coil.load
import com.google.android.material.bottomsheet.BottomSheetDialog
import ge.mo.lin.R
import ge.mo.lin.common.data.GiftRepository
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.GiftItem
import ge.mo.lin.common.network.GiftSendResult
import ge.mo.lin.common.ui.CircularAvatar
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.common.widget.AcrylicBlurView
import ge.mo.lin.feature.mine.GiftPanelLayout
import ge.mo.lin.feature.mine.RechargeActivity
import ge.mo.lin.common.security.protectSensitiveTouch
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.launch
import java.io.InputStream

/**
 * Shared gift panel for chat + voice room: catalog / wallet / select / send.
 * Grid is locked to 3x4 via [GiftPanelLayout].
 */
class GiftPanelController(
    private val activity: Activity,
    private val lifecycleOwner: LifecycleOwner,
    private val blurTarget: View? = null,
) {
    interface SeatOccupant {
        fun memberId(): String?
        fun seatId(): String
        fun seatNo(): Int
        fun avatarUrl(): String?
    }

    data class Config(
        val roomId: String = "0",
        val receiverUserId: String? = null,
        val showSeatPicker: Boolean = false,
        val seats: List<SeatOccupant> = emptyList(),
        val countOptions: IntArray = intArrayOf(1),
        val balanceFlow: StateFlow<Long?>? = null,
        val giftsFlow: StateFlow<List<GiftItem>>? = null,
        val onBeforeSend: (() -> Unit)? = null,
        val sendOverride: (suspend (gift: GiftItem, count: Int, receiverMemberIds: List<String>) -> GiftSendResult)? = null,
        val onSent: (GiftItem, GiftSendResult) -> Unit = { _, _ -> },
    )

    fun open(config: Config) {
        lifecycleOwner.lifecycleScope.launch {
            val repo = GiftRepository()
            val balance = config.balanceFlow?.value
                ?: runCatching { repo.wallet().uBalance() }.getOrNull()
            val gifts = config.giftsFlow?.value
                ?: runCatching { repo.giftList() }.getOrDefault(emptyList())

            val sheet = BottomSheetDialog(activity, R.style.Theme_Ugb_GiftSheet)
            val sheetJob = Job()
            val sheetScope = CoroutineScope(sheetJob + Dispatchers.Main)
            val panel = activity.layoutInflater.inflate(R.layout.view_gift_panel, null)
            panel.clipToOutline = true
            val density = activity.resources.displayMetrics.density
            val topRadius = 24f * density
            panel.outlineProvider = object : ViewOutlineProvider() {
                override fun getOutline(view: View, outline: Outline) {
                    outline.setRoundRect(0, 0, view.width, view.height + topRadius.toInt(), topRadius)
                }
            }
            blurTarget?.let { target ->
                panel.findViewById<AcrylicBlurView>(R.id.giftPanelBlur)?.setupWith(
                    target = target,
                    overlay = AcrylicBlurView.DEFAULT_OVERLAY,
                    radiusDp = 52f,
                    downsample = 4f,
                )
            }

            val balanceText = panel.findViewById<TextView>(R.id.giftBalanceText)
            val emptyHint = panel.findViewById<TextView>(R.id.giftEmptyHint)
            val contentHost = panel.findViewById<View>(R.id.giftContentHost)
            val contentColumn = panel.findViewById<View>(R.id.giftPanelContent)
            val chargeText = panel.findViewById<TextView>(R.id.giftChargeText)
            val sendButton = panel.findViewById<TextView>(R.id.giftSendButton)
            val seatRow = panel.findViewById<View>(R.id.giftSeatRow)
            val seatCancel = panel.findViewById<TextView>(R.id.giftSeatCancel)
            val seatList = panel.findViewById<RecyclerView>(R.id.giftSeatList)
            val grid = panel.findViewById<RecyclerView>(R.id.giftGrid)
            val countText = panel.findViewById<TextView>(R.id.giftSendCount)

            grid.layoutManager = GiftPanelLayout.fixedGrid(activity, 4)
            GiftPanelLayout.lockRecycler(grid)
            val giftAdapter = GiftGridAdapter()
            grid.adapter = giftAdapter

            seatList.layoutManager = LinearLayoutManager(activity, LinearLayoutManager.HORIZONTAL, false)
            val seatAdapter = SeatAdapter()
            seatList.adapter = seatAdapter
            seatCancel.setOnClickListener { seatAdapter.clearSelection() }

            var countIndex = 0
            val counts = config.countOptions
            countText.text = counts.firstOrNull()?.toString() ?: "1"
            countText.setOnClickListener {
                if (counts.isEmpty()) return@setOnClickListener
                countIndex = (countIndex + 1) % counts.size
                countText.text = counts[countIndex].toString()
            }

            chargeText.setOnClickListener {
                sheet.dismiss()
                activity.startActivity(Intent(activity, RechargeActivity::class.java))
            }

            sendButton.protectSensitiveTouch()
            var sending = false
            sendButton.setOnClickListener {
                if (sending) return@setOnClickListener
                val gift = giftAdapter.selected()
                if (gift == null) {
                    UgbTip.show(panel, R.string.gift_pick_required)
                    return@setOnClickListener
                }
                val receivers = seatAdapter.selectedMemberIds()
                if (config.showSeatPicker && seatRow.isVisible && receivers.isEmpty()) {
                    UgbTip.show(panel, "请选择送礼对象")
                    return@setOnClickListener
                }
                val count = counts.getOrElse(countIndex) { 1 }
                config.onBeforeSend?.invoke()
                sending = true
                sendButton.isEnabled = false
                sheetScope.launch {
                    runCatching {
                        val override = config.sendOverride
                        if (override != null) {
                            override(gift, count, receivers)
                        } else {
                            repo.sendGift(
                                roomId = config.roomId,
                                giftId = gift.id,
                                count = count,
                                receiverUserId = config.receiverUserId,
                                receiverMemberId = receivers.firstOrNull(),
                            )
                        }
                    }.onSuccess { result ->
                        balanceText.text = result.uBalance().toString()
                        // 先回调动效，再 dismiss（避免 sheetJob.cancel 掐断 onSent）
                        config.onSent(gift, result)
                        sheet.dismiss()
                    }.onFailure {
                        sending = false
                        sendButton.isEnabled = true
                        UgbTip.show(panel, ApiErrorMapper.message(it))
                    }
                }
            }

            giftAdapter.submit(gifts)
            emptyHint.isVisible = gifts.isEmpty()
            emptyHint.text = activity.getString(R.string.gift_empty)
            grid.isVisible = gifts.isNotEmpty()
            GiftPanelLayout.sizeGrid(contentHost, gifts.size.coerceAtLeast(12))
            GiftPanelLayout.applyContentNavPadding(contentColumn, GiftPanelLayout.navInset(activity))

            balanceText.text = (balance ?: 0L).toString()
            seatRow.isVisible = config.showSeatPicker && config.seats.isNotEmpty()
            if (seatRow.isVisible) {
                seatAdapter.submit(config.seats)
            }

            config.giftsFlow?.let { flow ->
                sheetScope.launch {
                    flow.collect { latest ->
                        giftAdapter.submit(latest)
                        emptyHint.isVisible = latest.isEmpty()
                        grid.isVisible = latest.isNotEmpty()
                        GiftPanelLayout.sizeGrid(contentHost, latest.size.coerceAtLeast(12))
                    }
                }
            }
            config.balanceFlow?.let { flow ->
                sheetScope.launch {
                    flow.collect { value ->
                        balanceText.text = (value ?: 0L).toString()
                    }
                }
            }

            GiftPanelLayout.attach(
                sheet,
                panel,
                activity,
                sheetBgRes = R.drawable.bg_gift_panel_sheet,
                sheetFill = GiftPanelLayout.GIFT_SHEET_FILL,
            )
            sheet.setOnDismissListener { sheetJob.cancel() }
            sheet.show()
        }
    }

    private class GiftGridAdapter : RecyclerView.Adapter<GiftGridAdapter.Holder>() {
        private val items = mutableListOf<GiftItem>()
        private var selectedId: String? = null

        fun submit(gifts: List<GiftItem>) {
            items.clear()
            items.addAll(gifts)
            if (selectedId == null || items.none { it.id == selectedId }) {
                selectedId = items.firstOrNull()?.id
            }
            notifyDataSetChanged()
        }

        fun selected(): GiftItem? = items.firstOrNull { it.id == selectedId }

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
            val view = LayoutInflater.from(parent.context).inflate(R.layout.view_gift_item, parent, false)
            return Holder(view)
        }

        override fun getItemCount(): Int = items.size

        override fun onBindViewHolder(holder: Holder, position: Int) {
            val gift = items[position]
            holder.bind(gift, gift.id == selectedId) {
                val old = selectedId
                selectedId = gift.id
                val oldIndex = items.indexOfFirst { it.id == old }
                if (oldIndex >= 0) notifyItemChanged(oldIndex)
                notifyItemChanged(position)
            }
        }

        class Holder(view: View) : RecyclerView.ViewHolder(view) {
            private val icon: ImageView = view.findViewById(R.id.giftIcon)
            private val name: TextView = view.findViewById(R.id.giftName)
            private val price: TextView = view.findViewById(R.id.giftPrice)

            fun bind(gift: GiftItem, selected: Boolean, onClick: () -> Unit) {
                itemView.isSelected = selected
                name.text = gift.name
                price.text = itemView.context.getString(R.string.gift_price_format, gift.priceDiamond)
                icon.setBackgroundColor(Color.TRANSPARENT)
                GiftIcons.bind(icon, gift)
                itemView.setOnClickListener { onClick() }
            }
        }
    }

    private class SeatAdapter : RecyclerView.Adapter<SeatAdapter.SeatHolder>() {
        private val items = mutableListOf<SeatOccupant>()
        private val selected = linkedSetOf<String>()

        fun submit(seats: List<SeatOccupant>) {
            items.clear()
            items.addAll(seats)
            if (selected.isEmpty()) {
                // 默认只选席号最小的一位，避免误扣全麦
                seats.minByOrNull { it.seatNo() }?.seatId()?.let { selected.add(it) }
            } else {
                selected.retainAll(seats.map { it.seatId() }.toSet())
            }
            notifyDataSetChanged()
        }

        fun clearSelection() {
            selected.clear()
            notifyDataSetChanged()
        }

        fun selectedMemberIds(): List<String> =
            items.mapNotNull { seat ->
                val mid = seat.memberId()
                if (mid != null && selected.contains(seat.seatId())) mid else null
            }

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): SeatHolder {
            val view = LayoutInflater.from(parent.context).inflate(R.layout.view_gift_seat_item, parent, false)
            return SeatHolder(view)
        }

        override fun getItemCount(): Int = items.size

        override fun onBindViewHolder(holder: SeatHolder, position: Int) {
            val seat = items[position]
            holder.bind(seat, selected.contains(seat.seatId())) {
                if (selected.contains(seat.seatId())) selected.remove(seat.seatId()) else selected.add(seat.seatId())
                notifyItemChanged(position)
            }
        }

        class SeatHolder(view: View) : RecyclerView.ViewHolder(view) {
            private val ring: View = view.findViewById(R.id.giftSeatSelectRing)
            private val avatar: ImageView = view.findViewById(R.id.giftSeatAvatar)
            private val seatNo: TextView = view.findViewById(R.id.giftSeatNo)

            fun bind(seat: SeatOccupant, selected: Boolean, onClick: () -> Unit) {
                ring.visibility = if (selected) View.VISIBLE else View.INVISIBLE
                seatNo.text = seat.seatNo().toString()
                CircularAvatar.load(
                    avatar,
                    seat.avatarUrl(),
                    placeholder = R.drawable.gift_icon_holder,
                )
                itemView.setOnClickListener { onClick() }
            }
        }
    }
}

/** Decode assets PNG into ImageView; used by wall / panel. */
fun loadAssetPng(imageView: ImageView, assetPath: String?) {
    if (assetPath.isNullOrBlank()) {
        imageView.setImageResource(R.drawable.gift_icon_holder)
        return
    }
    val ctx = imageView.context
    // 按目标尺寸预解码并缓存：原先每次 bind 都主线程 decodeStream 全尺寸 PNG，
    // 滑动面板时同几张 512² 反复解码、反复占几十 MB 堆。
    val density = ctx.resources.displayMetrics.density
    val targetW = imageView.layoutParams?.width?.takeIf { it > 0 } ?: (48 * density).toInt()
    val targetH = imageView.layoutParams?.height?.takeIf { it > 0 } ?: (48 * density).toInt()
    val bounds = BitmapFactory.Options().apply { inJustDecodeBounds = true }
    val readable = runCatching {
        ctx.assets.open(assetPath).use { stream: InputStream ->
            BitmapFactory.decodeStream(stream, null, bounds)
        }
        bounds.outWidth > 0 && bounds.outHeight > 0
    }.getOrDefault(false)
    val sample = if (readable) {
        GiftAssetDecode.sampleSize(bounds.outWidth, bounds.outHeight, targetW, targetH)
    } else {
        1
    }
    GiftAssetDecode.cached(assetPath, sample)?.let { cached ->
        imageView.setImageBitmap(cached)
        return
    }
    runCatching {
        ctx.assets.open(assetPath).use { stream: InputStream ->
            val options = BitmapFactory.Options().apply { inSampleSize = sample }
            val bmp = BitmapFactory.decodeStream(stream, null, options)
            if (bmp != null) {
                GiftAssetDecode.store(assetPath, sample, bmp)
                imageView.setImageBitmap(bmp)
            } else {
                imageView.setImageResource(R.drawable.gift_icon_holder)
            }
        }
    }.onFailure {
        // Coil file asset fallback
        imageView.load("file:///android_asset/$assetPath") {
            placeholder(R.drawable.gift_icon_holder)
            error(R.drawable.gift_icon_holder)
        }
    }
}
