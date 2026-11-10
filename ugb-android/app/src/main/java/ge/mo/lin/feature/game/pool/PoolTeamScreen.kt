package ge.mo.lin.feature.game.pool

import android.app.Activity
import android.app.Dialog
import android.content.Context
import android.graphics.Color
import android.graphics.drawable.ColorDrawable
import android.graphics.drawable.GradientDrawable
import android.util.Log
import android.view.Gravity
import android.view.View
import android.view.ViewGroup
import android.view.WindowManager
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.TextView
import android.widget.Toast
import ge.mo.lin.R

/**
 * 组队座位（展示用数据结构）。
 * [occupied] = false 表示空位，此时 [nickname] 只是占位文案。
 */
data class TeamSeat(
    val playerId: String,
    /** 头像地址；null/空串时显示本地占位头像。 */
    val avatarUrl: String?,
    val nickname: String,
    val ready: Boolean,
    val occupied: Boolean,
)

/** 组队房间（展示用数据结构）。 */
data class TeamRoom(
    val roomCode: String,
    val seats: List<TeamSeat>,
)

/**
 * 组队接口：建房、邀请、准备、开始。
 * 方法只留签名，等同事接真实联机后实现；界面这边不感知传输细节。
 */
interface TeamRepository {
    /** 创建房间，回调房间号；失败回调 null。 */
    fun createRoom(onResult: (String?) -> Unit)

    /** 邀请指定座位的玩家进房。 */
    fun invite(roomCode: String, seatIndex: Int, onResult: (Boolean) -> Unit)

    /** 上报自己的准备状态。 */
    fun setReady(roomCode: String, seatIndex: Int, ready: Boolean, onResult: (Boolean) -> Unit)

    /** 请求开始对局。 */
    fun startGame(roomCode: String, onResult: (Boolean) -> Unit)
}

/**
 * 真实实现由同事注入；为 null 时界面只走本地 Mock 演示，不发任何网络请求。
 */
object TeamRepositoryHolder {
    var repository: TeamRepository? = null
}

/**
 * 台球组队界面：房间号 + 两个座位 + 邀请 / 准备 / 开始。
 *
 * 当前数据全部为 Mock，按钮只打日志或弹 Toast（以及本地切换准备状态）；
 * 等 [TeamRepositoryHolder.repository] 注入实现后，同一套 UI 直接改走接口。
 * 用法：`PoolTeamScreen.show(activity)`。
 */
class PoolTeamScreen(context: Context) :
    Dialog(context, android.R.style.Theme_Translucent_NoTitleBar) {

    private var room: TeamRoom = mockRoom()

    private val seatContainer: LinearLayout
    private val prepareButton: TextView

    init {
        val panel = LinearLayout(context).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER_HORIZONTAL
            setPadding(dp(18), dp(16), dp(18), dp(16))
            background = GradientDrawable().apply {
                cornerRadius = dp(20).toFloat()
                setColor(0xF21A140D.toInt())
                setStroke(dp(1), 0xFF4A3D28.toInt())
            }
        }

        panel.addView(
            textView(context.getString(R.string.pool_team_title), 17f, 0xFFE0B65E.toInt(), bold = true),
            LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.WRAP_CONTENT,
                ViewGroup.LayoutParams.WRAP_CONTENT,
            ),
        )

        // 房间号：标签 + 大号数字
        val roomRow = LinearLayout(context).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.CENTER_VERTICAL
            setPadding(0, dp(8), 0, 0)
        }
        roomRow.addView(textView(context.getString(R.string.pool_team_room_label), 12f, 0xFF9A8C70.toInt()))
        roomRow.addView(
            textView(room.roomCode, 20f, 0xFFE8DDC8.toInt(), bold = true).apply {
                letterSpacing = 0.12f
                setPadding(dp(8), 0, 0, 0)
            },
        )
        panel.addView(
            roomRow,
            LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                ViewGroup.LayoutParams.WRAP_CONTENT,
            ),
        )

        panel.addView(
            View(context).apply { setBackgroundColor(0x33FFFFFF) },
            LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                dp(1),
            ).apply { topMargin = dp(10); bottomMargin = dp(4) },
        )

        seatContainer = LinearLayout(context).apply { orientation = LinearLayout.VERTICAL }
        panel.addView(
            seatContainer,
            LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                ViewGroup.LayoutParams.WRAP_CONTENT,
            ),
        )

        val buttonRow = LinearLayout(context).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.CENTER_VERTICAL
            setPadding(0, dp(12), 0, 0)
        }
        val inviteButton = actionButton(context.getString(R.string.pool_team_invite), primary = false)
        prepareButton = actionButton(context.getString(R.string.pool_team_ready), primary = false)
        val startButton = actionButton(context.getString(R.string.pool_team_start), primary = true)

        fun buttonParams(): LinearLayout.LayoutParams = LinearLayout.LayoutParams(
            0,
            dp(40),
            1f,
        ).apply { marginStart = dp(5); marginEnd = dp(5) }

        buttonRow.addView(inviteButton, buttonParams())
        buttonRow.addView(prepareButton, buttonParams())
        buttonRow.addView(startButton, buttonParams())
        panel.addView(
            buttonRow,
            LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                ViewGroup.LayoutParams.WRAP_CONTENT,
            ),
        )

        setContentView(panel)
        window?.apply {
            setBackgroundDrawable(ColorDrawable(Color.TRANSPARENT))
            addFlags(WindowManager.LayoutParams.FLAG_DIM_BEHIND)
            setDimAmount(0.5f)
            setGravity(Gravity.CENTER)
        }

        inviteButton.setOnClickListener { onInvite() }
        prepareButton.setOnClickListener { onToggleReady() }
        startButton.setOnClickListener { onStartGame() }

        renderSeats()
    }

    override fun show() {
        super.show()
        window?.setLayout(dp(330), ViewGroup.LayoutParams.WRAP_CONTENT)
    }

    // ── 座位渲染 ──

    private fun renderSeats() {
        seatContainer.removeAllViews()
        room.seats.forEachIndexed { index, seat ->
            seatContainer.addView(
                buildSeatRow(seat),
                LinearLayout.LayoutParams(
                    ViewGroup.LayoutParams.MATCH_PARENT,
                    ViewGroup.LayoutParams.WRAP_CONTENT,
                ).apply { topMargin = dp(6) },
            )
            if (index == 0) {
                seatContainer.addView(
                    View(context).apply { setBackgroundColor(0x22FFFFFF) },
                    LinearLayout.LayoutParams(
                        ViewGroup.LayoutParams.MATCH_PARENT,
                        dp(1),
                    ),
                )
            }
        }
    }

    private fun buildSeatRow(seat: TeamSeat): View {
        val row = LinearLayout(context).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.CENTER_VERTICAL
            setPadding(dp(2), dp(7), dp(2), dp(7))
        }

        val avatar = ImageView(context).apply {
            setBackgroundResource(R.drawable.bg_pool_avatar)
            setImageResource(R.drawable.ic_pool_avatar_placeholder)
            setPadding(dp(7), dp(7), dp(7), dp(7))
            contentDescription = context.getString(R.string.pool_player_avatar)
            if (!seat.occupied) alpha = 0.45f
        }
        row.addView(
            avatar,
            LinearLayout.LayoutParams(dp(40), dp(40)),
        )

        val info = LinearLayout(context).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(10), 0, 0, 0)
        }
        info.addView(
            textView(seat.nickname, 14f, if (seat.occupied) 0xFFE8DDC8.toInt() else 0xFF9A8C70.toInt(), bold = true),
        )
        val statusText = when {
            !seat.occupied -> context.getString(R.string.pool_team_seat_empty)
            seat.ready -> context.getString(R.string.pool_team_seat_ready)
            else -> context.getString(R.string.pool_team_seat_not_ready)
        }
        val statusColor = if (seat.occupied && seat.ready) 0xFFE0B65E.toInt() else 0xFF9A8C70.toInt()
        info.addView(textView(statusText, 11f, statusColor).apply { setPadding(0, dp(2), 0, 0) })
        row.addView(
            info,
            LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f),
        )

        return row
    }

    // ── 按钮行为：只打日志 / Toast，不接真实网络 ──

    private fun onInvite() {
        Log.d(TAG, "invite room=${room.roomCode} (mock)")
        val repository = TeamRepositoryHolder.repository
        if (repository != null) {
            repository.invite(room.roomCode, SEAT_OPPONENT) { ok ->
                Log.d(TAG, "invite result=$ok")
            }
        } else {
            toast(context.getString(R.string.pool_team_invite_toast))
        }
    }

    private fun onToggleReady() {
        val self = room.seats.getOrNull(SEAT_SELF) ?: return
        val nextReady = !self.ready
        room = room.copy(
            seats = room.seats.mapIndexed { index, seat ->
                if (index == SEAT_SELF && seat.occupied) seat.copy(ready = nextReady) else seat
            },
        )
        renderSeats()
        Log.d(TAG, "ready=${nextReady} room=${room.roomCode} (mock)")

        val repository = TeamRepositoryHolder.repository
        if (repository != null) {
            repository.setReady(room.roomCode, SEAT_SELF, nextReady) { ok ->
                Log.d(TAG, "setReady result=$ok")
            }
        } else {
            toast(context.getString(R.string.pool_team_ready_toast))
        }
    }

    private fun onStartGame() {
        val bothReady = room.seats.all { it.occupied && it.ready }
        Log.d(TAG, "start room=${room.roomCode} bothReady=$bothReady (mock)")
        val repository = TeamRepositoryHolder.repository
        if (repository != null) {
            repository.startGame(room.roomCode) { ok -> Log.d(TAG, "start result=$ok") }
        } else {
            toast(
                context.getString(
                    if (bothReady) R.string.pool_team_start_toast
                    else R.string.pool_team_start_wait,
                ),
            )
        }
    }

    // ── 小工具 ──

    private fun actionButton(label: String, primary: Boolean): TextView =
        textView(label, 13f, if (primary) 0xFF201810.toInt() else 0xFFE8DDC8.toInt(), bold = true).apply {
            gravity = Gravity.CENTER
            setBackgroundResource(if (primary) R.drawable.bg_pool_button_primary else R.drawable.bg_pool_button)
            isClickable = true
            isFocusable = true
        }

    private fun textView(
        text: String,
        sizeSp: Float,
        color: Int,
        bold: Boolean = false,
    ): TextView = TextView(context).apply {
        this.text = text
        textSize = sizeSp
        setTextColor(color)
        includeFontPadding = false
        if (bold) setTypeface(typeface, android.graphics.Typeface.BOLD)
    }

    private fun toast(message: String) {
        Toast.makeText(context, message, Toast.LENGTH_SHORT).show()
    }

    private fun dp(value: Int): Int =
        (value * context.resources.displayMetrics.density).toInt()

    companion object {
        private const val TAG = "PoolTeamScreen"

        /** 自己固定坐 1 号位，对手坐 2 号位（Mock 阶段）。 */
        private const val SEAT_SELF = 0
        private const val SEAT_OPPONENT = 1
        private const val PLAYER_SELF_ID = "me"

        /** Mock 房间：两个座位、一准备一未准备，等接真实数据后替换。 */
        private fun mockRoom(): TeamRoom = TeamRoom(
            roomCode = "882604",
            seats = listOf(
                TeamSeat(
                    playerId = PLAYER_SELF_ID,
                    avatarUrl = null,
                    nickname = "玩家 A",
                    ready = true,
                    occupied = true,
                ),
                TeamSeat(
                    playerId = "opponent",
                    avatarUrl = null,
                    nickname = "玩家 B",
                    ready = false,
                    occupied = true,
                ),
            ),
        )

        /** 弹出组队界面；真实入口（大厅/房间列表）后续接。 */
        fun show(host: Activity): PoolTeamScreen {
            val screen = PoolTeamScreen(host)
            screen.show()
            return screen
        }
    }
}
