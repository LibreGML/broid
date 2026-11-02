package ge.mo.lin.feature.mine

import android.graphics.Color
import android.os.Bundle
import android.view.LayoutInflater
import android.view.ViewGroup
import android.view.animation.DecelerateInterpolator
import androidx.core.content.ContextCompat
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.isVisible
import androidx.core.view.updatePadding
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.LoginSession
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.common.widget.AcrylicBlurView
import ge.mo.lin.databinding.ActivityLoginDevicesBinding
import ge.mo.lin.databinding.ItemLoginDeviceBinding
import ge.mo.lin.ui.common.UgbDialog
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.launch

/** MD3 登录设备管理：列表 + 单设备 / 其它设备真实吊销。 */
class LoginDevicesActivity : BaseActivity<ActivityLoginDevicesBinding>() {
    private val adapter = DeviceAdapter(
        onRevoke = { session -> confirmRevoke(session.id, single = true) },
    )
    private var busy = false
    private var confirmDialog: UgbDialog? = null
    private var sessions: List<LoginSession> = emptyList()

    override fun inflateBinding(inflater: LayoutInflater) = ActivityLoginDevicesBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            val titleH = (56 * resources.displayMetrics.density).toInt()
            val topChromeH = bars.top + titleH
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            val topLp = binding.devicesTopChrome.layoutParams
            if (topLp.height != topChromeH) {
                topLp.height = topChromeH
                binding.devicesTopChrome.layoutParams = topLp
            }
            binding.bottomBar.updatePadding(bottom = 16 + bars.bottom)
            binding.root.post { syncScrollChromePadding() }
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.devicesTopChromeBlur.setupWith(
            target = binding.devicesBlurCapture,
            overlay = AcrylicBlurView.CHROME_OVERLAY,
            radiusDp = 52f,
            downsample = 4f,
        )
        binding.devicesBottomChromeBlur.setupWith(
            target = binding.devicesBlurCapture,
            overlay = AcrylicBlurView.CHROME_OVERLAY,
            radiusDp = 52f,
            downsample = 4f,
        )
        binding.devicesBottomBar.post { syncScrollChromePadding() }

        binding.backButton.setOnClickListener { finish() }
        binding.deviceList.layoutManager = LinearLayoutManager(this)
        binding.deviceList.adapter = adapter
        binding.deviceList.itemAnimator = null
        binding.refreshLayout.setColorSchemeColors(ContextCompat.getColor(this, R.color.devices_primary))
        binding.refreshLayout.setOnRefreshListener { loadDevices(fromPull = true) }
        binding.btnRevokeOthers.setOnClickListener { confirmRevoke(null, single = false) }

        loadDevices(fromPull = false)
    }

    private fun syncScrollChromePadding() {
        val top = binding.devicesTopChrome.height.coerceAtLeast(0)
        val bottom = binding.devicesBottomBar.height.coerceAtLeast(0)
        binding.devicesScroll.updatePadding(top = top, bottom = bottom)
    }

    private fun loadDevices(fromPull: Boolean) {
        if (busy && !fromPull) return
        busy = true
        if (!fromPull && sessions.isEmpty()) {
            binding.loadingBar.isVisible = true
            binding.emptyState.isVisible = false
        }
        lifecycleScope.launch {
            try {
                val list = NetworkModule.api.loginSessions()
                    .sortedWith(
                        compareByDescending<LoginSession> { it.isCurrent }
                            .thenByDescending { it.createdAt },
                    )
                if (isFinishing || isDestroyed) return@launch
                sessions = list
                render(list)
                playListEntrance()
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                if (!isFinishing && !isDestroyed) {
                    UgbTip.show(this@LoginDevicesActivity, ApiErrorMapper.message(e))
                    if (sessions.isEmpty()) {
                        binding.emptyState.isVisible = true
                        binding.deviceList.isVisible = false
                    }
                }
            } finally {
                busy = false
                binding.loadingBar.isVisible = false
                binding.refreshLayout.isRefreshing = false
                updateCta()
            }
        }
    }

    private fun render(list: List<LoginSession>) {
        adapter.submit(list)
        binding.deviceList.isVisible = list.isNotEmpty()
        binding.emptyState.isVisible = list.isEmpty()
        binding.deviceCountText.text = getString(R.string.account_devices_count_fmt, list.size)
        binding.heroSubtitle.text = if (list.isEmpty()) {
            getString(R.string.account_devices_empty)
        } else {
            getString(R.string.account_devices_hint)
        }
        updateCta()
    }

    private fun updateCta() {
        val others = sessions.count { !it.isCurrent }
        val enabled = others > 0 && !busy
        binding.btnRevokeOthers.isEnabled = enabled
        binding.btnRevokeOthers.alpha = if (enabled) 1f else 0.55f
        binding.btnRevokeOthers.background = ContextCompat.getDrawable(
            this,
            if (enabled) R.drawable.bg_devices_cta else R.drawable.bg_devices_cta_disabled,
        )
        binding.btnRevokeOthers.text = if (others > 0) {
            getString(R.string.account_devices_revoke_others_count, others)
        } else {
            getString(R.string.account_devices_revoke_others)
        }
    }

    private fun playListEntrance() {
        val rv = binding.deviceList
        rv.post {
            for (i in 0 until rv.childCount) {
                val child = rv.getChildAt(i) ?: continue
                child.alpha = 0f
                child.translationY = 18f * resources.displayMetrics.density
                child.animate()
                    .alpha(1f)
                    .translationY(0f)
                    .setStartDelay((i * 45L).coerceAtMost(220L))
                    .setDuration(280L)
                    .setInterpolator(DecelerateInterpolator())
                    .start()
            }
        }
    }

    private fun confirmRevoke(id: String?, single: Boolean) {
        if (busy) return
        if (id != null) {
            val target = sessions.firstOrNull { it.id == id } ?: return
            if (target.isCurrent) {
                UgbTip.show(this, R.string.account_device_current_hint)
                return
            }
        } else if (sessions.none { !it.isCurrent }) {
            UgbTip.show(this, R.string.account_devices_no_others)
            return
        }
        confirmDialog?.dismiss()
        confirmDialog = UgbDialog.builder(this)
            .setTitle(
                if (single) R.string.account_device_revoke else R.string.account_devices_revoke_others,
            )
            .setMessage(
                if (single) R.string.account_devices_confirm_one else R.string.account_devices_confirm,
            )
            .setNegativeButton(R.string.account_devices_cancel)
            .setPositiveButton(R.string.account_devices_confirm_action) { revoke(id) }
            .show()
    }

    private fun revoke(id: String?) {
        if (busy) return
        if (id != null) {
            val target = sessions.firstOrNull { it.id == id }
            if (target == null || target.isCurrent) {
                UgbTip.show(this, R.string.account_device_current_hint)
                return
            }
        }
        busy = true
        updateCta()
        lifecycleScope.launch {
            try {
                if (id == null) {
                    NetworkModule.api.revokeOtherSessions()
                } else {
                    NetworkModule.api.revokeLoginSession(id)
                }
                if (!isFinishing && !isDestroyed) {
                    UgbTip.show(this@LoginDevicesActivity, R.string.account_devices_revoked)
                }
                val list = NetworkModule.api.loginSessions()
                    .sortedWith(
                        compareByDescending<LoginSession> { it.isCurrent }
                            .thenByDescending { it.createdAt },
                    )
                if (!isFinishing && !isDestroyed) {
                    sessions = list
                    render(list)
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                if (!isFinishing && !isDestroyed) {
                    UgbTip.show(this@LoginDevicesActivity, ApiErrorMapper.message(e))
                }
            } finally {
                busy = false
                if (!isFinishing && !isDestroyed) updateCta()
            }
        }
    }

    override fun onDestroy() {
        confirmDialog?.dismiss()
        confirmDialog = null
        super.onDestroy()
    }

    private class DeviceAdapter(
        private val onRevoke: (LoginSession) -> Unit,
    ) : RecyclerView.Adapter<DeviceAdapter.Holder>() {
        private val items = mutableListOf<LoginSession>()

        fun submit(list: List<LoginSession>) {
            items.clear()
            items.addAll(list)
            notifyDataSetChanged()
        }

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
            val binding = ItemLoginDeviceBinding.inflate(LayoutInflater.from(parent.context), parent, false)
            return Holder(binding)
        }

        override fun onBindViewHolder(holder: Holder, position: Int) {
            holder.bind(items[position], onRevoke)
        }

        override fun getItemCount() = items.size

        class Holder(private val binding: ItemLoginDeviceBinding) : RecyclerView.ViewHolder(binding.root) {
            fun bind(session: LoginSession, onRevoke: (LoginSession) -> Unit) {
                val ctx = binding.root.context
                val name = session.device.ifBlank { ctx.getString(R.string.account_device_unknown) }.take(80)
                binding.deviceName.text = name
                binding.deviceMeta.text = ctx.getString(
                    R.string.account_devices_login_at,
                    formatSessionTime(session.createdAt),
                )
                if (session.isCurrent) {
                    binding.deviceCard.setBackgroundResource(R.drawable.bg_devices_card_current)
                    binding.iconRing.setBackgroundResource(R.drawable.bg_devices_icon_ring_current)
                    binding.deviceIcon.setColorFilter(Color.WHITE)
                    binding.currentChip.isVisible = true
                    binding.btnRevoke.isVisible = false
                    binding.btnRevoke.setOnClickListener(null)
                } else {
                    binding.deviceCard.setBackgroundResource(R.drawable.bg_devices_card)
                    binding.iconRing.setBackgroundResource(R.drawable.bg_devices_icon_ring)
                    binding.deviceIcon.clearColorFilter()
                    binding.currentChip.isVisible = false
                    binding.btnRevoke.isVisible = true
                    binding.btnRevoke.setOnClickListener { onRevoke(session) }
                }
            }
        }
    }

    companion object {
        fun formatSessionTime(raw: String): String {
            if (raw.isBlank()) return "—"
            val normalized = raw.trim().replace('T', ' ')
            return when {
                normalized.length >= 16 -> normalized.take(16)
                else -> normalized.take(19)
            }
        }
    }
}
