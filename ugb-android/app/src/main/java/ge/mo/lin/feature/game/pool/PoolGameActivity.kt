package ge.mo.lin.feature.game.pool

import android.content.Context
import android.content.Intent
import android.content.pm.ActivityInfo
import android.app.Dialog
import android.graphics.Color
import android.graphics.drawable.ColorDrawable
import android.graphics.drawable.GradientDrawable
import android.os.Bundle
import android.view.Gravity
import android.view.LayoutInflater
import android.view.ViewGroup
import android.view.WindowManager
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.SeekBar
import android.widget.TextView
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import androidx.core.view.isVisible
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.databinding.ActivityPoolGameBinding
import kotlin.math.roundToInt

/**
 * 台球小游戏（横屏）：球桌居中铺满中间，顶部是记分板，底部一条控制栏。
 *
 * 分工：[PoolGameView] 只负责台面渲染 / 触摸瞄准 / 物理与规则；
 * 记分板、自由球提示、胜负横幅、两条滑块都在本页的 XML 里，
 * 数据通过 [PoolGameView.hudState] 一次性拉取，避免把文字画进画布。
 */
class PoolGameActivity : BaseActivity<ActivityPoolGameBinding>() {
    override val fitsSystemWindowInsets = false
    override val edgeToEdgeLightBars = false

    /** 界面只通过仓库读写台球状态；联机版换实现即可，不动本页 UI。 */
    private lateinit var gameRepository: PoolGameRepository

    override fun inflateBinding(inflater: LayoutInflater) = ActivityPoolGameBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        requestedOrientation = ActivityInfo.SCREEN_ORIENTATION_SENSOR_LANDSCAPE
        super.onCreate(savedInstanceState)
        // 一局可能连着打，屏幕别黑
        window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        // 游戏页沉浸：系统栏隐藏，划一下边缘还能临时唤出
        WindowCompat.setDecorFitsSystemWindows(window, false)
        WindowInsetsControllerCompat(window, binding.root).apply {
            hide(WindowInsetsCompat.Type.systemBars())
            systemBarsBehavior = WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
        }
        // 横屏时挖孔在侧边，给记分板和按钮行让出安全区
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { view, insets ->
            val cut = insets.getInsets(WindowInsetsCompat.Type.displayCutout())
            view.setPadding(cut.left, cut.top, cut.right, cut.bottom)
            insets
        }

        val gameView = binding.poolView
        gameRepository = LocalPoolGameRepository(gameView)
        binding.backButton.setOnClickListener { finish() }

        binding.resetButton.setOnClickListener {
            // 球还在动时点击无效，不闪退；静止/已进袋时母球回开球点、目标球重摆
            gameRepository.resetIfStopped()
        }

        // 击球：先瞄准 → 再调力度 → 点这里才真正打出去（滑完松手不会击球）
        binding.shootButton.setOnClickListener { gameRepository.shoot() }

        // 力度滑块：只改 power，不碰瞄准角度
        binding.powerBar.setOnSeekBarChangeListener(object : SeekBar.OnSeekBarChangeListener {
            override fun onProgressChanged(seekBar: SeekBar?, progress: Int, fromUser: Boolean) {
                gameRepository.setPowerPercent(progress)
                binding.powerLabel.text = getString(R.string.pool_power_label, progress)
            }

            override fun onStartTrackingTouch(seekBar: SeekBar?) = Unit

            override fun onStopTrackingTouch(seekBar: SeekBar?) = Unit
        })
        binding.powerBar.progress = DEFAULT_POWER_PERCENT
        gameRepository.setPowerPercent(DEFAULT_POWER_PERCENT)
        binding.powerLabel.text = getString(R.string.pool_power_label, DEFAULT_POWER_PERCENT)

        // 瞄准滑块：0..90 映射到 -45°..+45°，只改 aimAngle，不碰力度
        binding.aimBar.max = AIM_SLIDER_MAX
        binding.aimBar.setOnSeekBarChangeListener(object : SeekBar.OnSeekBarChangeListener {
            override fun onProgressChanged(seekBar: SeekBar?, progress: Int, fromUser: Boolean) {
                if (!fromUser) return // 程序同步滑块时不要再回头改 View，避免来回抖
                val degrees = progress - AIM_SLIDER_CENTER
                gameRepository.setAimDegrees(degrees.toFloat())
                binding.aimLabel.text = getString(R.string.pool_aim_label, degrees)
            }

            override fun onStartTrackingTouch(seekBar: SeekBar?) = Unit

            override fun onStopTrackingTouch(seekBar: SeekBar?) = Unit
        })

        // 齿轮：每次精确 1°，改的也是同一个角度
        binding.gearPlus.setOnClickListener { gameRepository.rotateAim(AIM_STEP_DEGREES) }
        binding.gearMinus.setOnClickListener { gameRepository.rotateAim(-AIM_STEP_DEGREES) }

        // 加塞：白球按钮弹出 9 点圆盘，选中即写回 PoolGameView；关闭不清空击点
        binding.spinButton.setOnClickListener { showSpinPad() }

        // View 端角度变化（划屏粗瞄 / 齿轮 / 重新开球）同步回滑块与标签
        gameRepository.setOnAimChanged { degrees -> runOnUiThread { syncAimUi(degrees) } }
        syncAimUi(gameRepository.aimDegrees())

        // 记分板：渲染线程只在状态变了才回调一次，这里转到主线程刷 UI
        gameRepository.setOnStateChanged { runOnUiThread { refreshHud() } }
        refreshHud()

        // 结束时点横幅直接开新局
        binding.bannerText.setOnClickListener {
            if (gameRepository.resetIfStopped()) refreshHud()
        }
    }

    override fun onResume() {
        super.onResume()
        // 从后台回来球桌可能已经重排，记分板跟着刷一次
        refreshHud()
    }

    /**
     * 最小加塞圆盘：Dialog 里放 [SpinPadView]，点 9 个位置之一写回击点，
     * 双击复位。关闭 Dialog 只收起 UI，不清空 [PoolGameView] 里的击点。
     */
    private fun showSpinPad() {
        val pad = SpinPadView(this)
        val spin = gameRepository.spin()
        pad.setInitialSpin(spin[0], spin[1])
        pad.onSpinChanged = { touchX, touchY, cx, cy, r ->
            gameRepository.setSpinFromDisc(touchX, touchY, cx, cy, r)
        }
        pad.onSpinReset = { gameRepository.clearSpin() }

        val hint = TextView(this).apply {
            text = getString(R.string.pool_spin_hint)
            setTextColor(0xFF9A8C70.toInt())
            textSize = 12f
            gravity = Gravity.CENTER
            setPadding(0, dp(10), 0, 0)
        }
        val container = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER_HORIZONTAL
            setPadding(dp(14), dp(14), dp(14), dp(10))
            background = GradientDrawable().apply {
                cornerRadius = dp(20).toFloat()
                setColor(0xF21A140D.toInt())
                setStroke(dp(1), 0xFF4A3D28.toInt())
            }
            addView(pad, LinearLayout.LayoutParams(dp(248), dp(248)))
            addView(
                hint,
                LinearLayout.LayoutParams(
                    ViewGroup.LayoutParams.MATCH_PARENT,
                    ViewGroup.LayoutParams.WRAP_CONTENT,
                ),
            )
        }

        val dialog = Dialog(this, android.R.style.Theme_Translucent_NoTitleBar)
        dialog.setContentView(container)
        dialog.setCanceledOnTouchOutside(true)
        dialog.window?.apply {
            setBackgroundDrawable(ColorDrawable(Color.TRANSPARENT))
            addFlags(WindowManager.LayoutParams.FLAG_DIM_BEHIND)
            setDimAmount(0.45f)
            setGravity(Gravity.CENTER)
            setLayout(dp(276), ViewGroup.LayoutParams.WRAP_CONTENT)
        }
        dialog.show()
    }

    private fun dp(value: Int): Int = (value * resources.displayMetrics.density).roundToInt()

    /** 把 View 里的角度写回滑块和标签；滑块程序化赋值不会反过来改 View。 */
    private fun syncAimUi(degrees: Float) {
        val clamped = degrees.coerceIn(-AIM_SLIDER_CENTER.toFloat(), AIM_SLIDER_CENTER.toFloat())
        val shown = clamped.roundToInt()
        val progress = AIM_SLIDER_CENTER + shown
        if (binding.aimBar.progress != progress) {
            binding.aimBar.progress = progress
        }
        binding.aimLabel.text = getString(R.string.pool_aim_label, shown)
    }

    /** 记分板 + 轮次提示 + 结束横幅，全部按 [PoolGameView.hudState] 的一次快照重画。 */
    private fun refreshHud() {
        val state = gameRepository.snapshot()
        val finished = state.finished

        binding.panelA.setBackgroundResource(
            panelBackground(state, PLAYER_A, finished)
        )
        binding.panelB.setBackgroundResource(
            panelBackground(state, PLAYER_B, finished)
        )
        bindPlayer(
            avatar = binding.avatarA,
            nickname = binding.nameA,
            groupIcon = binding.groupIconA,
            groupText = binding.groupA,
            tag = binding.tagA,
            info = PlayerInfoMock.forPlayer(PLAYER_A, state.groupA),
            showTag = !finished && state.ballInHand && state.current == PLAYER_A,
        )
        bindPlayer(
            avatar = binding.avatarB,
            nickname = binding.nameB,
            groupIcon = binding.groupIconB,
            groupText = binding.groupB,
            tag = binding.tagB,
            info = PlayerInfoMock.forPlayer(PLAYER_B, state.groupB),
            showTag = !finished && state.ballInHand && state.current == PLAYER_B,
        )
        binding.trayA.setBalls(state.numbersA, state.pottedA)
        binding.trayB.setBalls(state.numbersB, state.pottedB)

        val currentName = playerName(state.current)
        binding.turnArrow.text = getString(
            if (state.current == PLAYER_A) R.string.pool_turn_arrow_left
            else R.string.pool_turn_arrow_right
        )
        binding.gameMsg.text = when {
            finished -> ""
            state.ballInHand -> getString(R.string.pool_ball_in_hand, currentName)
            state.foulActive -> getString(R.string.pool_foul_msg, playerName(state.foulPlayer))
            state.isBreak -> getString(R.string.pool_break_ready)
            else -> getString(R.string.pool_turn_msg, currentName)
        }

        if (finished) {
            binding.bannerText.isVisible = true
            binding.bannerText.text = if (state.winner == PLAYER_A ||
                state.winner == PLAYER_B
            ) {
                getString(R.string.pool_winner, playerName(state.winner))
            } else {
                getString(R.string.pool_game_over)
            }
        } else {
            binding.bannerText.isVisible = false
        }

        // 犯规提示只留一小会儿（规则层 1.5s），到点自动收回成"轮到谁"
        if (state.foulActive && !finished) {
            binding.root.removeCallbacks(foulRefresh)
            binding.root.postDelayed(foulRefresh, FOUL_HINT_MS)
        }
    }

    private val foulRefresh = Runnable { refreshHud() }

    private fun panelBackground(state: PoolGameUiState, player: Int, finished: Boolean): Int {
        val foul = state.foulActive && state.foulPlayer == player
        return when {
            foul -> R.drawable.bg_pool_panel_foul
            !finished && state.current == player -> R.drawable.bg_pool_panel_active
            else -> R.drawable.bg_pool_panel
        }
    }

    /**
     * 顶部玩家面板：头像 + 昵称 + 球组小图标/文字 + 自由球小标签。
     * 头像当前统一显示占位图；接入用户系统后按 [PlayerInfo.avatarUrl] 加载真实头像。
     */
    private fun bindPlayer(
        avatar: ImageView,
        nickname: TextView,
        groupIcon: ImageView,
        groupText: TextView,
        tag: TextView,
        info: PlayerInfo,
        showTag: Boolean,
    ) {
        avatar.setImageResource(R.drawable.ic_pool_avatar_placeholder)
        nickname.text = info.nickname
        groupIcon.setImageResource(
            when (info.ballGroup) {
                BallGroup.SOLID -> R.drawable.ic_pool_group_solid
                BallGroup.STRIPE -> R.drawable.ic_pool_group_stripe
                null -> R.drawable.ic_pool_group_undecided
            }
        )
        groupText.text = groupLabel(info.ballGroup)
        tag.isVisible = showTag
    }

    private fun groupLabel(group: BallGroup?): String = when (group) {
        BallGroup.SOLID -> getString(R.string.pool_group_solid)
        BallGroup.STRIPE -> getString(R.string.pool_group_stripe)
        null -> getString(R.string.pool_group_undecided)
    }

    private fun playerName(player: Int): String = getString(
        if (player == PLAYER_A) R.string.pool_player_a else R.string.pool_player_b
    )

    override fun onDestroy() {
        if (::binding.isInitialized) {
            binding.root.removeCallbacks(foulRefresh)
            // 渲染线程可能还在跑，销毁后不要再回调进来刷已经不存在的界面
            if (::gameRepository.isInitialized) {
                gameRepository.setOnStateChanged(null)
                gameRepository.setOnAimChanged(null)
            }
        }
        super.onDestroy()
    }

    companion object {
        /** 默认力度百分比（与布局里 SeekBar 的 progress 保持一致）。 */
        private const val DEFAULT_POWER_PERCENT = 50

        /** 瞄准滑块的最大值：0..90 对应 -45°..+45°。 */
        private const val AIM_SLIDER_MAX = 90
        private const val AIM_SLIDER_CENTER = 45

        /** 齿轮每点一次的旋转角度。 */
        private const val AIM_STEP_DEGREES = 1f

        /** 犯规提示停留时长，和规则层 [PoolGameRules] 的闪烁窗口对齐。 */
        private const val FOUL_HINT_MS = 1600L

        fun intent(context: Context): Intent = Intent(context, PoolGameActivity::class.java)
    }
}
