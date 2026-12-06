package ge.mo.lin.feature.trend

import android.Manifest
import android.content.Intent
import android.content.pm.PackageManager
import android.media.MediaPlayer
import android.media.MediaRecorder
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.os.SystemClock
import android.text.Editable
import android.text.TextWatcher
import android.view.HapticFeedbackConstants
import android.view.LayoutInflater
import android.view.MotionEvent
import android.view.View
import android.view.ViewGroup
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.TextView
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.core.content.ContextCompat
import androidx.core.graphics.ColorUtils
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.updatePadding
import kotlin.math.ln
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import coil.load
import coil.dispose
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.location.LocationHelper
import ge.mo.lin.common.location.RegionSession
import ge.mo.lin.common.media.MediaAuditWait
import ge.mo.lin.common.media.VideoPoster
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.MediaUploadItem
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.TrendPublishRequest
import ge.mo.lin.common.network.TrendQuota
import ge.mo.lin.databinding.ActivityTrendPostBinding
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import ge.mo.lin.common.network.SessionIntent
import ge.mo.lin.common.network.SessionChangedException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.sync.Semaphore
import kotlinx.coroutines.sync.withPermit
import okhttp3.RequestBody.Companion.toRequestBody
import android.provider.OpenableColumns
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.MultipartBody
import okhttp3.RequestBody.Companion.asRequestBody
import java.io.File
import ge.mo.lin.common.ui.UgbTip

/** 发布动态（page030）：话题 chips + 字数实时 + 图片/视频上传 + 语音附件。 */
class TrendPostActivity : BaseActivity<ActivityTrendPostBinding>() {
    private val api = NetworkModule.api
    private val draftOrigin = NetworkModule.sessions.snapshot()
    private val uploadedImages = mutableListOf<MediaUploadItem>()
    private val pendingUploads = linkedMapOf<String, Boolean>()
    private val uploadSlots = Semaphore(3)
    private val visualStates = linkedMapOf<String, UploadVisual>()
    private val selectionOrder = linkedSetOf<String>()
    private val uploadedSources = linkedMapOf<String, String>()
    private var nextUploadStart = 0L
    private val previewAdapter = ImagePreviewAdapter(
        onAdd = { openMediaPicker() },
        onRemove = { preview -> removePreview(preview) },
        onRetry = { preview -> uploadMedia(Uri.parse(preview.source)) },
    )
    private val failedUploads = linkedSetOf<String>()
    private var publishing = false
    private val localVideoSources = linkedMapOf<String, String>()
    private val chosenVideoUris = linkedSetOf<String>()
    private val videoPosters = linkedMapOf<String, String>()
    /** Videos whose extracted frame was rejected by image audit; they must be removed before publishing. */
    private val blockedPosters = linkedSetOf<String>()
    private var attachedVoiceUrl: String? = null
    private var attachedVoiceSeconds: Int = 0
    private var voiceUploading = false
    private var voiceUploadJob: Job? = null
    private var voiceRecorder: MediaRecorder? = null
    private var voiceRecordFile: File? = null
    private var voiceRecordStart = 0L
    private var voiceDraftFile: File? = null
    private var voiceDraftSeconds = 0
    private var voiceDraftUrl: String? = null
    private var voicePlayer: MediaPlayer? = null
    private val voiceHandler = Handler(Looper.getMainLooper())
    private var voiceLevelPulse: Runnable? = null
    private var voiceTouchStartY = 0f
    private var voiceCancelArmed = false
    private var latestQuota: TrendQuota? = null

    private val pickImage = registerForActivityResult(
        ActivityResultContracts.PickVisualMedia(),
    ) { uri -> uri?.let { uploadMedia(it) } }

    private var askedLocationThisDraft = false
    private var pendingOpenVoiceSheet = false

    private val locationPermission = registerForActivityResult(
        ActivityResultContracts.RequestMultiplePermissions(),
    ) { _ ->
        // publishing already true from the request gate; continue publish with GPS or profile fallback.
        publishAfterLocationReady(alreadyPublishing = true)
    }

    private val micPermission = registerForActivityResult(
        ActivityResultContracts.RequestPermission(),
    ) { granted ->
        if (granted && pendingOpenVoiceSheet) showVoiceSheet() else if (!granted) tip(R.string.trend_voice_need_mic)
        pendingOpenVoiceSheet = false
    }

    override fun inflateBinding(inflater: LayoutInflater) = ActivityTrendPostBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        if (savedInstanceState != null && savedInstanceState.getLong("draft_generation", draftOrigin.generation) != draftOrigin.generation) {
            finish(); return
        }
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { v, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            v.updatePadding(top = bars.top, bottom = bars.bottom)
            insets
        }
        binding.backButton.setOnClickListener { finish() }
        // 从话题页"参加话题"预填 #话题#；从写文字页带入正文
        intent.getStringExtra(EXTRA_TOPIC)?.let { topic ->
            if (topic.isNotBlank()) {
                binding.contentInput.setText("#$topic# ")
                binding.contentInput.setSelection(binding.contentInput.text?.length ?: 0)
            }
        }
        intent.getStringExtra(EXTRA_TEXT)?.let { text ->
            if (text.isNotBlank() && binding.contentInput.text.isNullOrBlank()) {
                binding.contentInput.setText(text)
            }
        }
        // 从选图页带入已选 URI，自动上传预览
        if (savedInstanceState != null) {
            selectionOrder.addAll(savedInstanceState.getStringArrayList("media_selection_order").orEmpty())
            val uploadSourceUrls = savedInstanceState.getStringArrayList("upload_source_urls").orEmpty()
            val uploadSourceUris = savedInstanceState.getStringArrayList("upload_source_uris").orEmpty()
            uploadSourceUrls.forEachIndexed { index, url -> uploadSourceUris.getOrNull(index)?.let { uploadedSources[url] = it } }
            blockedPosters.addAll(savedInstanceState.getStringArrayList("blocked_posters").orEmpty())
            val posterVideos = savedInstanceState.getStringArrayList("poster_videos").orEmpty()
            val posterUrls = savedInstanceState.getStringArrayList("poster_urls").orEmpty()
            posterVideos.forEachIndexed { i, video -> posterUrls.getOrNull(i)?.let { videoPosters[video] = it } }
            val sourceUrls = savedInstanceState.getStringArrayList("video_source_urls").orEmpty()
            val sourceUris = savedInstanceState.getStringArrayList("video_source_uris").orEmpty()
            sourceUrls.forEachIndexed { i, url -> sourceUris.getOrNull(i)?.let { localVideoSources[url] = it } }
            chosenVideoUris.addAll(savedInstanceState.getStringArrayList("chosen_video_uris").orEmpty())
            val urls = savedInstanceState.getStringArrayList("uploaded_urls").orEmpty()
            val ids = savedInstanceState.getStringArrayList("uploaded_ids").orEmpty()
            val mimes = savedInstanceState.getStringArrayList("uploaded_mimes").orEmpty()
            val audits = savedInstanceState.getStringArrayList("uploaded_audits").orEmpty()
            val reasons = savedInstanceState.getStringArrayList("uploaded_reasons").orEmpty()
            urls.forEachIndexed { i, url ->
                uploadedImages += MediaUploadItem(
                    ids.getOrElse(i) { "" },
                    url,
                    mimes.getOrElse(i) { "" },
                    auditStatus = audits.getOrElse(i) { "" },
                    auditReason = reasons.getOrElse(i) { "" },
                )
            }
            uploadedImages.forEach { selectionOrder.add(uploadedSources[it.url] ?: localVideoSources[it.url] ?: it.url) }
            // An audit still in REVIEW when the Activity was recreated must keep polling, or publish stays locked.
            uploadedImages.filter { it.mime.startsWith("image/") && it.auditStatus.equals("REVIEW", true) }.forEach(::resumeImageAudit)
            attachedVoiceUrl = savedInstanceState.getString("voice_url")
            attachedVoiceSeconds = savedInstanceState.getInt("voice_seconds", 0)
            savedInstanceState.getStringArrayList("pending_uris").orEmpty().forEach { uploadMedia(Uri.parse(it)) }
        } else {
            intent.getStringArrayListExtra(EXTRA_IMAGE_URIS)?.forEach { raw ->
                runCatching { Uri.parse(raw) }.getOrNull()?.let { uploadMedia(it) }
            }
        }
        binding.imagePreviewList.layoutManager =
            LinearLayoutManager(this, LinearLayoutManager.HORIZONTAL, false)
        binding.imagePreviewList.itemAnimator = null
        binding.imagePreviewList.adapter = previewAdapter
        renderImagePreviews()
        // 字数实时统计（对照 page030 0/150）
        val maxLen = 150
        binding.charCount.text = "${binding.contentInput.text?.length ?: 0}/$maxLen"
        binding.contentInput.addTextChangedListener(object : TextWatcher {
            override fun beforeTextChanged(s: CharSequence?, st: Int, c: Int, a: Int) = Unit
            override fun onTextChanged(s: CharSequence?, st: Int, c: Int, a: Int) = Unit
            override fun afterTextChanged(s: Editable?) {
                val len = s?.toString()?.length ?: 0
                binding.charCount.text = "$len/$maxLen"
                binding.charCount.setTextColor(
                    if (len > maxLen) 0xFFFF3E4E.toInt() else 0xFF888A8F.toInt(),
                )
            }
        })
        binding.uploadStatus.setOnClickListener {
            failedUploads.toList().forEach { uploadMedia(Uri.parse(it)) }
        }
        binding.uploadStatus.setOnLongClickListener {
            failedUploads.forEach { visualStates.remove(it); selectionOrder.remove(it) }
            failedUploads.clear()
            // Audit-rejected images and videos are failures too; drop them so publish is not locked forever.
            uploadedImages.filter { it.auditStatus.equals("BLOCK", true) || it.url in blockedPosters }.forEach(::dropUploaded)
            renderImagePreviews()
            refreshUploadState()
            true
        }
        refreshUploadState()
        loadTopicChips()
        binding.publishButton.setOnClickListener { publish() }
        binding.addImageRow.setOnClickListener { openMediaPicker() }
        binding.addVoiceRow.setOnClickListener { openVoiceSheet() }
        binding.voiceClearButton.setOnClickListener { clearAttachedVoice() }
        renderVoiceChip()
        refreshQuotaHint()
    }

    override fun onResume() {
        super.onResume()
        refreshQuotaHint()
    }

    private fun refreshQuotaHint() {
        lifecycleScope.launch {
            val quota = TrendQuotaGate.fetch() ?: return@launch
            latestQuota = quota
            binding.quotaHint.visibility = View.VISIBLE
            binding.quotaHint.text = TrendQuotaGate.remainingLabel(this@TrendPostActivity, quota)
            binding.quotaHint.setTextColor(
                when {
                    quota.needsCleanup || !quota.canPublish -> 0xFFFF3E4E.toInt()
                    quota.unlimited || quota.vipActive -> 0xFF2F6BFF.toInt()
                    else -> 0xFF888A8F.toInt()
                },
            )
        }
    }

    private fun openMediaPicker() {
        pickImage.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageAndVideo))
    }

    private fun tip(res: Int) {
        UgbTip.show(binding.root, res)
    }

    private fun hasVideoMedia(): Boolean =
        uploadedImages.any { it.mime == "video/mp4" } ||
            pendingUploads.values.any { it } ||
            failedUploads.any { it in chosenVideoUris }

    private fun maxImageSlots(): Int = if (attachedVoiceUrl != null) 8 else 9

    private fun renderVoiceChip() {
        val attached = !attachedVoiceUrl.isNullOrBlank()
        binding.voiceAttachedChip.visibility = if (attached) View.VISIBLE else View.GONE
        binding.voiceClearButton.visibility = if (attached) View.VISIBLE else View.GONE
        if (attached) {
            binding.voiceAttachedChip.text = "${attachedVoiceSeconds.coerceAtLeast(1)}″"
        }
    }

    private fun clearAttachedVoice() {
        if (publishing) return
        attachedVoiceUrl = null
        attachedVoiceSeconds = 0
        renderVoiceChip()
    }

    private fun openVoiceSheet() {
        if (publishing) return
        if (hasVideoMedia()) {
            tip(R.string.trend_voice_with_video)
            return
        }
        if (ContextCompat.checkSelfPermission(this, Manifest.permission.RECORD_AUDIO) != PackageManager.PERMISSION_GRANTED) {
            pendingOpenVoiceSheet = true
            micPermission.launch(Manifest.permission.RECORD_AUDIO)
            return
        }
        showVoiceSheet()
    }

    /** 按住录音（私聊同款 CommentVoiceHoldView）→ 上传 trend_voice → 确认挂到草稿。 */
    @Suppress("ClickableViewAccessibility", "DEPRECATION")
    private fun showVoiceSheet() {
        releaseVoiceCapture()
        val sheet = com.google.android.material.bottomsheet.BottomSheetDialog(this, R.style.Theme_Ugb_BottomSheet)
        val panel = layoutInflater.inflate(R.layout.bottom_sheet_trend_attach, null)
        val title = panel.findViewById<TextView>(R.id.attachTitle)
        val hint = panel.findViewById<TextView>(R.id.attachHint)
        val preview = panel.findViewById<View>(R.id.attachPreviewChip)
        val previewText = panel.findViewById<TextView>(R.id.attachPreviewText)
        val record = panel.findViewById<CommentVoiceHoldView>(R.id.attachRecordButton)
        val retryHint = panel.findViewById<TextView>(R.id.attachRetryHint)
        val confirm = panel.findViewById<TextView>(R.id.attachConfirmButton)
        title.setText(R.string.trend_attach_voice_title)
        hint.setText(R.string.chat_voice_slide_cancel)
        val accent = ContextCompat.getColor(this, R.color.chat_composer_accent)
        record.waveColor = ColorUtils.setAlphaComponent(accent, 0x40)
        record.waveCancelColor = 0x40D65A77
        record.setText(R.string.chat_hold_to_talk)
        confirm.alpha = 0.45f
        confirm.isEnabled = false

        fun stopHoldWave() {
            voiceLevelPulse?.let { record.removeCallbacks(it) }
            voiceLevelPulse = null
            record.recording = false
            record.canceling = false
            record.level = 0.12f
            record.setText(R.string.chat_hold_to_talk)
            voiceCancelArmed = false
        }

        fun startHoldWave() {
            stopHoldWave()
            voiceCancelArmed = false
            record.recording = true
            record.canceling = false
            record.level = 0.12f
            record.setText(R.string.chat_voice_release_send)
            hint.setText(R.string.chat_voice_slide_cancel)
            val pulse = object : Runnable {
                override fun run() {
                    val rec = voiceRecorder ?: return
                    val amp = runCatching { rec.maxAmplitude }.getOrDefault(0)
                    record.level = (ln(1.0 + amp) / ln(32768.0)).toFloat().coerceIn(0.12f, 1f)
                    record.postDelayed(this, 100L)
                }
            }
            voiceLevelPulse = pulse
            record.post(pulse)
        }

        fun updateHoldWave(canceling: Boolean) {
            record.canceling = canceling
            record.setText(
                if (canceling) R.string.chat_voice_release_cancel else R.string.chat_voice_release_send,
            )
            hint.setText(
                if (canceling) R.string.chat_voice_release_cancel else R.string.chat_voice_slide_cancel,
            )
        }

        fun markReady(seconds: Int) {
            preview.visibility = View.VISIBLE
            previewText.text = getString(R.string.trend_attach_voice_chip, seconds)
            confirm.isEnabled = voiceDraftUrl != null && !voiceUploading
            confirm.alpha = if (confirm.isEnabled) 1f else 0.45f
            retryHint.visibility = if (voiceDraftUrl == null && !voiceUploading) View.VISIBLE else View.GONE
            if (voiceUploading) retryHint.text = getString(R.string.trend_voice_uploading)
            else if (voiceDraftUrl == null) retryHint.text = getString(R.string.trend_voice_too_short)
            else retryHint.visibility = View.GONE
            hint.setText(R.string.chat_voice_slide_cancel)
        }

        fun uploadDraft(file: File, seconds: Int) {
            voiceUploading = true
            voiceDraftSeconds = seconds
            voiceDraftUrl = null
            markReady(seconds)
            voiceUploadJob?.cancel()
            voiceUploadJob = lifecycleScope.launch {
                try {
                    val part = MultipartBody.Part.createFormData(
                        "file",
                        file.name,
                        file.asRequestBody("audio/mp4".toMediaType()),
                    )
                    val item = SessionIntent.run(draftOrigin) {
                        NetworkModule.mediaApi.uploadMedia(part, "trend_voice".toRequestBody()).data
                    }
                    if (!sameDraftAccount()) return@launch
                    voiceDraftUrl = item.url
                    voiceDraftSeconds = seconds
                } catch (e: Throwable) {
                    if (e is CancellationException) throw e
                    if (sameDraftAccount()) UgbTip.show(binding.root, ApiErrorMapper.message(e))
                    voiceDraftUrl = null
                } finally {
                    voiceUploading = false
                    if (sameDraftAccount()) markReady(voiceDraftSeconds.coerceAtLeast(1))
                }
            }
        }

        fun finishRecording(cancel: Boolean) {
            val recordEngine = voiceRecorder ?: return
            voiceRecorder = null
            val file = voiceRecordFile
            voiceRecordFile = null
            val elapsed = SystemClock.elapsedRealtime() - voiceRecordStart
            val ok = runCatching { recordEngine.stop() }.isSuccess
            recordEngine.release()
            stopHoldWave()
            record.isPressed = false
            if (cancel || !ok || file == null || elapsed < 700L || file.length() == 0L) {
                file?.delete()
                if (!cancel) tip(R.string.trend_voice_too_short)
                return
            }
            voiceDraftFile?.delete()
            voiceDraftFile = file
            val seconds = ((elapsed + 999) / 1000).toInt().coerceIn(1, 60)
            uploadDraft(file, seconds)
            preview.setOnClickListener {
                val playable = voiceDraftFile?.absolutePath ?: return@setOnClickListener
                stopVoicePreview()
                val player = MediaPlayer()
                voicePlayer = player
                player.setOnCompletionListener { stopVoicePreview() }
                player.setOnErrorListener { _, _, _ -> stopVoicePreview(); true }
                runCatching {
                    player.setDataSource(playable)
                    player.prepare()
                    player.start()
                }.onFailure { stopVoicePreview() }
            }
            markReady(seconds)
        }

        fun startRecording() {
            if (publishing) return
            stopHoldWave()
            // 重新录制时丢掉未确认草稿与进行中的上传，但不要误删本次即将写入的文件。
            voiceUploadJob?.cancel()
            voiceUploadJob = null
            voiceUploading = false
            voiceRecorder?.let { runCatching { it.stop() }; it.release() }
            voiceRecorder = null
            voiceRecordFile?.delete()
            voiceRecordFile = null
            voiceDraftFile?.delete()
            voiceDraftFile = null
            voiceDraftUrl = null
            voiceDraftSeconds = 0
            stopVoicePreview()
            preview.visibility = View.GONE
            confirm.isEnabled = false
            confirm.alpha = 0.45f
            retryHint.visibility = View.GONE
            val file = File.createTempFile("trend_voice_", ".m4a", cacheDir)
            val engine = if (Build.VERSION.SDK_INT >= 31) MediaRecorder(this) else MediaRecorder()
            try {
                engine.setAudioSource(MediaRecorder.AudioSource.MIC)
                engine.setOutputFormat(MediaRecorder.OutputFormat.MPEG_4)
                engine.setAudioEncoder(MediaRecorder.AudioEncoder.AAC)
                engine.setAudioSamplingRate(44100)
                engine.setAudioEncodingBitRate(64000)
                engine.setOutputFile(file.absolutePath)
                engine.setMaxDuration(60_000)
                engine.setOnInfoListener { _, what, _ ->
                    if (what == MediaRecorder.MEDIA_RECORDER_INFO_MAX_DURATION_REACHED) {
                        voiceCancelArmed = false
                        finishRecording(false)
                    }
                }
                engine.prepare()
                engine.start()
                voiceRecorder = engine
                voiceRecordFile = file
                voiceRecordStart = SystemClock.elapsedRealtime()
                startHoldWave()
                record.performHapticFeedback(HapticFeedbackConstants.LONG_PRESS)
            } catch (_: Exception) {
                engine.release()
                file.delete()
                stopHoldWave()
                tip(R.string.trend_voice_need_mic)
            }
        }

        record.setOnTouchListener { view, event ->
            when (event.actionMasked) {
                MotionEvent.ACTION_DOWN -> {
                    voiceTouchStartY = event.rawY
                    voiceCancelArmed = false
                    view.isPressed = true
                    startRecording()
                    true
                }
                MotionEvent.ACTION_MOVE -> {
                    if (voiceRecorder != null) {
                        val cancel = voiceTouchStartY - event.rawY > 72f * resources.displayMetrics.density
                        if (cancel != voiceCancelArmed) {
                            voiceCancelArmed = cancel
                            updateHoldWave(canceling = cancel)
                        }
                    }
                    true
                }
                MotionEvent.ACTION_UP -> {
                    view.isPressed = false
                    if (voiceRecorder != null) {
                        if (voiceCancelArmed) finishRecording(true) else finishRecording(false)
                    }
                    true
                }
                MotionEvent.ACTION_CANCEL -> {
                    view.isPressed = false
                    if (voiceRecorder != null) finishRecording(true)
                    true
                }
                else -> false
            }
        }
        confirm.setOnClickListener {
            val url = voiceDraftUrl ?: return@setOnClickListener
            if (voiceUploading || hasVideoMedia()) return@setOnClickListener
            attachedVoiceUrl = url
            attachedVoiceSeconds = voiceDraftSeconds.coerceAtLeast(1)
            renderVoiceChip()
            UgbTip.show(
                binding.root,
                getString(R.string.trend_attach_added, getString(R.string.trend_attach_voice_chip, attachedVoiceSeconds)),
            )
            sheet.dismiss()
        }
        sheet.setOnDismissListener {
            stopHoldWave()
            releaseVoiceCapture()
        }
        sheet.setContentView(panel)
        sheet.show()
    }

    private fun stopVoicePreview() {
        voicePlayer?.release()
        voicePlayer = null
    }

    private fun releaseVoiceCapture(keepDraft: Boolean = false) {
        voiceLevelPulse = null
        voiceHandler.removeCallbacksAndMessages(null)
        voiceUploadJob?.cancel()
        voiceUploadJob = null
        voiceUploading = false
        voiceRecorder?.let { runCatching { it.stop() }; it.release() }
        voiceRecorder = null
        voiceRecordFile?.delete()
        voiceRecordFile = null
        voiceCancelArmed = false
        stopVoicePreview()
        if (!keepDraft) {
            voiceDraftFile?.delete()
            voiceDraftFile = null
            voiceDraftUrl = null
            voiceDraftSeconds = 0
        }
    }

    /** 话题 chips：真实热门话题 + 点击插入输入框。 */
    private fun loadTopicChips() {
        lifecycleScope.launch {
            runCatching { api.trendTopics() }
                .onSuccess { result ->
                    val density = resources.displayMetrics.density
                    result.data.items.take(6).forEach { topic ->
                        val chip = TextView(this@TrendPostActivity).apply {
                            text = "#${topic.name}"
                            textSize = 13f
                            setTextColor(0xFF181818.toInt())
                            includeFontPadding = false
                            background = ContextCompat.getDrawable(
                                this@TrendPostActivity, R.drawable.bg_mine_tag_pill,
                            )
                            setPadding(
                                (12 * density).toInt(), (6 * density).toInt(),
                                (12 * density).toInt(), (6 * density).toInt(),
                            )
                            layoutParams = LinearLayout.LayoutParams(
                                ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT,
                            ).apply { marginEnd = (8 * density).toInt() }
                            setOnClickListener {
                                val input = binding.contentInput
                                val cur = input.text?.toString().orEmpty()
                                input.setText("${cur}#${topic.name}#")
                                input.setSelection(input.text?.length ?: 0)
                            }
                        }
                        binding.topicChips.addView(chip)
                    }
                    // 「更多」chip — 对照 page030 黑底白字气泡。
                    val more = TextView(this@TrendPostActivity).apply {
                        text = getString(R.string.trend_topic_more)
                        textSize = 12f
                        setTextColor(0xFF181818.toInt())
                        includeFontPadding = false
                        background = ContextCompat.getDrawable(
                            this@TrendPostActivity, R.drawable.shape_f4f8fb_r12,
                        )
                        setPadding(
                            (8 * density).toInt(), (4 * density).toInt(),
                            (8 * density).toInt(), (4 * density).toInt(),
                        )
                        setCompoundDrawablesWithIntrinsicBounds(R.drawable.icon_trend_post_topic, 0, 0, 0)
                        compoundDrawablePadding = (2 * density).toInt()
                        layoutParams = LinearLayout.LayoutParams(
                            ViewGroup.LayoutParams.WRAP_CONTENT, (24 * density).toInt(),
                        )
                        gravity = android.view.Gravity.CENTER_VERTICAL
                        setOnClickListener {
                            startActivity(Intent(this@TrendPostActivity, TopicActivity::class.java))
                        }
                    }
                    binding.topicChips.addView(more)
                }
        }
    }

    private fun publish() {
        if (!sameDraftAccount()) return
        val content = binding.contentInput.text?.toString()?.trim().orEmpty()
        if (blockedPosters.isNotEmpty()) {
            UgbTip.error(this, "视频画面未通过审核，请移除该视频后重新选择")
            return
        }
        if (failedUploads.isNotEmpty()) {
            UgbTip.show(binding.root, "有媒体上传失败，请点击提示重试，或长按提示移除失败项")
            return
        }
        if (uploadedImages.any { it.mime.startsWith("image/") && it.auditStatus.equals("BLOCK", true) }) {
            UgbTip.error(this, "有图片未通过审核，请移除或更换后发布")
            return
        }
        if (uploadedImages.any { it.mime.startsWith("image/") && !it.auditStatus.equals("PASS", true) }) {
            UgbTip.show(binding.root, "图片仍在审核中，请稍候再发布")
            return
        }
        if (pendingUploads.isNotEmpty()) {
            UgbTip.show(binding.root, "媒体正在上传，请稍候")
            return
        }
        if (publishing) return
        if (content.length > 150) {
            UgbTip.show(binding.root, "动态正文不能超过150字")
            return
        }
        if (content.isEmpty()) {
            UgbTip.show(binding.root, R.string.trend_content_required)
            return
        }
        if (ge.mo.lin.common.security.SensitiveWords.contains(this, content)) {
            UgbTip.show(binding.root, ge.mo.lin.common.security.SensitiveWords.TIP_BLOCKED)
            return
        }
        lifecycleScope.launch {
            if (!TrendQuotaGate.ensureCanPublish(this@TrendPostActivity)) {
                refreshQuotaHint()
                return@launch
            }
            if (!LocationHelper.hasPermission(this@TrendPostActivity) && !askedLocationThisDraft) {
                askedLocationThisDraft = true
                // Gate double-tap while the system permission sheet is up.
                publishing = true
                binding.publishButton.isEnabled = false
                locationPermission.launch(
                    arrayOf(
                        Manifest.permission.ACCESS_FINE_LOCATION,
                        Manifest.permission.ACCESS_COARSE_LOCATION,
                    ),
                )
                return@launch
            }
            // Denied once: still try profile-city fallback inside publishAfterLocationReady.
            publishAfterLocationReady(alreadyPublishing = false)
        }
    }

    /**
     * Resolve GPS city then POST.
     * GPS miss / no permission → fall back to profile city so 同城 Tab can still match.
     * Does not rewrite profile via updateLocation.
     */
    private fun publishAfterLocationReady(alreadyPublishing: Boolean) {
        val content = binding.contentInput.text?.toString()?.trim().orEmpty()
        if (content.isEmpty() || content.length > 150) {
            publishing = false
            binding.publishButton.isEnabled = true
            return
        }
        if (!alreadyPublishing) {
            if (publishing) return
            publishing = true
            binding.publishButton.isEnabled = false
        }
        lifecycleScope.launch {
            try {
                if (!sameDraftAccount()) {
                    publishing = false
                    binding.publishButton.isEnabled = true
                    return@launch
                }
                val me = NetworkModule.sessions.userId
                val gpsCity = if (LocationHelper.hasPermission(this@TrendPostActivity)) {
                    try {
                        RegionSession.resolveForPublish(this@TrendPostActivity, userId = me)
                    } catch (cancelled: CancellationException) {
                        throw cancelled
                    } catch (_: Exception) {
                        ""
                    }
                } else {
                    ""
                }
                val city = gpsCity.ifBlank {
                    try {
                        SessionIntent.run(draftOrigin) {
                            LocationHelper.normalizeCity(api.currentUser().city.orEmpty())
                        }
                    } catch (cancelled: CancellationException) {
                        throw cancelled
                    } catch (_: Exception) {
                        ""
                    }
                }
                if (city.isBlank()) {
                    UgbTip.show(binding.root, R.string.trend_publish_city_skipped)
                } else if (gpsCity.isBlank()) {
                    UgbTip.show(binding.root, R.string.trend_publish_city_profile_fallback)
                }
                SessionIntent.run(draftOrigin) {
                    api.publishTrend(
                        TrendPublishRequest(
                            content = content,
                            mediaJson = imageJson(),
                            city = city,
                        ),
                    )
                }
                if (!sameDraftAccount()) return@launch
                startActivity(
                    Intent(this@TrendPostActivity, ge.mo.lin.MainActivity::class.java)
                        .putExtra(ge.mo.lin.MainActivity.EXTRA_SELECTED_TAB, ge.mo.lin.MainActivity.TAB_TREND)
                        .addFlags(Intent.FLAG_ACTIVITY_CLEAR_TOP or Intent.FLAG_ACTIVITY_SINGLE_TOP),
                )
                finish()
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (error: Exception) {
                publishing = false
                binding.publishButton.isEnabled = true
                refreshQuotaHint()
                if (!TrendQuotaGate.handlePublishError(this@TrendPostActivity, error)) {
                    UgbTip.show(binding.root, ApiErrorMapper.message(error))
                }
            }
        }
    }

    /** Copy bounded content on IO, preserving the real MIME; uploads never run on the UI thread. */
    private fun uploadMedia(uri: Uri) {
        if (!sameDraftAccount()) return
        if (publishing || pendingUploads.containsKey(uri.toString()) || uri.toString() in uploadedSources.values) return
        val mime = runCatching { contentResolver.getType(uri) }.getOrNull()?.lowercase()?.substringBefore(';').orEmpty()
        val extension = when (mime) {
            "image/jpeg" -> ".jpg"
            "image/png" -> ".png"
            "image/webp" -> ".webp"
            "video/mp4" -> ".mp4"
            else -> { UgbTip.show(binding.root, "请选择 JPG、PNG、WebP 图片或 MP4 视频"); return }
        }
        val video = mime == "video/mp4"
        val remainingFailures = failedUploads.filter { it != uri.toString() }
        val hasVideo = uploadedImages.any { it.mime == "video/mp4" } || pendingUploads.values.any { it } || remainingFailures.any { it in chosenVideoUris }
        if (video && !attachedVoiceUrl.isNullOrBlank()) {
            tip(R.string.trend_voice_with_video)
            return
        }
        if ((video && (uploadedImages.isNotEmpty() || pendingUploads.isNotEmpty() || remainingFailures.isNotEmpty())) || (!video && hasVideo)) {
            UgbTip.show(binding.root, "每条动态可选1个视频或最多9张图片，请先移除已选媒体")
            return
        }
        val imageCap = maxImageSlots()
        if (uploadedImages.size + pendingUploads.size + remainingFailures.size >= imageCap) {
            UgbTip.show(binding.root, if (attachedVoiceUrl != null) getString(R.string.trend_images_with_voice_limit) else "最多选择9张图片")
            return
        }
        val origin = draftOrigin
        val now = android.os.SystemClock.uptimeMillis()
        val startAt = maxOf(now, nextUploadStart)
        nextUploadStart = startAt + 300L
        selectionOrder.add(uri.toString())
        visualStates[uri.toString()] = UploadVisual()
        failedUploads.remove(uri.toString())
        pendingUploads[uri.toString()] = video
        if (video) chosenVideoUris.add(uri.toString())
        renderImagePreviews()
        refreshUploadState()
        lifecycleScope.launch {
            var cache: File? = null
            var poster: File? = null
            var uploadedPoster: MediaUploadItem? = null
            try {
                delay((startAt - android.os.SystemClock.uptimeMillis()).coerceAtLeast(0L))
                if (NetworkModule.sessions.snapshot().generation != origin.generation) throw SessionChangedException()
                visualStates[uri.toString()] = UploadVisual(0f, UploadState.UPLOADING)
                renderImagePreviews()
                val result = SessionIntent.run(origin) { uploadSlots.withPermit {
                    cache = withContext(Dispatchers.IO) {
                        val maxBytes = if (video) 64L * 1024 * 1024 else 8L * 1024 * 1024
                        contentResolver.query(uri, arrayOf(OpenableColumns.SIZE), null, null, null)?.use { cursor ->
                            if (cursor.moveToFirst() && !cursor.isNull(0) && cursor.getLong(0) > maxBytes) error(if (video) "视频不能超过64MB" else "图片不能超过8MB")
                        }
                        val file = File.createTempFile("trend_", extension, cacheDir)
                        try {
                            contentResolver.openInputStream(uri)?.use { input ->
                                file.outputStream().use { output ->
                                    val buffer = ByteArray(64 * 1024)
                                    var total = 0L
                                    while (true) {
                                        val read = input.read(buffer)
                                        if (read < 0) break
                                        total += read
                                        check(total <= maxBytes) { if (video) "视频不能超过64MB" else "图片不能超过8MB" }
                                        output.write(buffer, 0, read)
                                    }
                                    check(total > 0) { "媒体文件为空" }
                                }
                            } ?: error("媒体不可读，请重新选择")
                            file
                        } catch (failure: Throwable) {
                            file.delete()
                            throw failure
                        }
                    }
                    val file = requireNotNull(cache)
                    val progressBody = UploadProgressBody(file.asRequestBody(mime.toMediaType())) { progress ->
                        binding.root.post {
                            if (!isDestroyed && NetworkModule.sessions.snapshot().generation == origin.generation && uri.toString() in pendingUploads) {
                                visualStates[uri.toString()] = UploadVisual(progress, UploadState.UPLOADING)
                                previewAdapter.updateProgress(uri.toString(), visualStates.getValue(uri.toString()))
                            }
                        }
                    }
                    val part = MultipartBody.Part.createFormData("file", file.name, progressBody)
                    val uploaded = NetworkModule.mediaApi.uploadMedia(part, "trend".toRequestBody())
                    if (video) {
                        // The poster is optional (feeds fall back to ranged frame extraction), so it can never
                        // fail or stall an already uploaded video. Extract from the local copy: it avoids
                        // provider/permission quirks and is bounded in time inside VideoPoster.
                        poster = VideoPoster.writeJpeg(applicationContext, file, uri, prefix = "trend_poster_")
                        poster?.let { jpeg ->
                            try {
                                val posterPart = MultipartBody.Part.createFormData("file", jpeg.name, jpeg.asRequestBody("image/jpeg".toMediaType()))
                                uploadedPoster = NetworkModule.mediaApi.uploadMedia(posterPart, "trend".toRequestBody()).data
                            } catch (failure: Throwable) {
                                if (failure is CancellationException) throw failure
                                uploadedPoster = null
                            }
                        }
                    }
                    uploaded
                } }
                if (NetworkModule.sessions.snapshot().generation != origin.generation) throw SessionChangedException()
                var item = result.data
                if (!video && item.mime.startsWith("image/")) {
                    item = awaitImageAudit(item, uri.toString(), "trend")
                } else {
                    visualStates[uri.toString()] = UploadVisual(1f, UploadState.DONE)
                }
                // Key by the final URL: a PASS swaps the preview URL for the CDN one.
                uploadedSources[item.url] = uri.toString()
                uploadedPoster?.let { posterItem -> applyPosterAudit(item.url, uri.toString(), posterItem) }
                uploadedImages += item
                if (video) localVideoSources[item.url] = uri.toString()
                renderImagePreviews()
            } catch (failure: Throwable) {
                if (failure is CancellationException) throw failure
                if (NetworkModule.sessions.snapshot().generation != origin.generation) return@launch
                visualStates[uri.toString()] = UploadVisual(0f, UploadState.FAILED)
                failedUploads += uri.toString()
                UgbTip.show(binding.root, if (failure is IllegalStateException) failure.message ?: "媒体上传失败" else ApiErrorMapper.message(failure))
            } finally {
                cache?.delete()
                poster?.delete()
                pendingUploads.remove(uri.toString())
                renderImagePreviews()
                refreshUploadState()
            }
        }
    }

    private suspend fun awaitImageAudit(item: MediaUploadItem, sourceKey: String, kind: String): MediaUploadItem {
        if (item.auditStatus.equals("PASS", true) || item.auditStatus.isBlank() && !item.mime.startsWith("image/")) {
            visualStates[sourceKey] = UploadVisual(1f, UploadState.DONE)
            return item
        }
        visualStates[sourceKey] = UploadVisual(1f, UploadState.AUDITING)
        renderImagePreviews()
        val result = MediaAuditWait.await(api, item.id)
        return when (result.status) {
            "PASS" -> {
                visualStates[sourceKey] = UploadVisual(1f, UploadState.DONE)
                item.copy(
                    url = result.url.ifBlank { item.url },
                    auditStatus = "PASS",
                    auditReason = "",
                )
            }
            "BLOCK" -> {
                visualStates[sourceKey] = UploadVisual(0f, UploadState.AUDIT_FAILED)
                failedUploads += sourceKey
                UgbTip.error(this, MediaAuditWait.blockMessage(kind, result.reason))
                item.copy(auditStatus = "BLOCK", auditReason = result.reason)
            }
            else -> {
                visualStates[sourceKey] = UploadVisual(1f, UploadState.AUDITING)
                UgbTip.show(binding.root, "审核较慢，请稍后在消息中查看结果后再发布")
                item.copy(auditStatus = "REVIEW")
            }
        }
    }

    /**
     * Poster audit never touches [failedUploads]/[visualStates] of other keys: a synthetic key there used to lock
     * publish forever. PASS attaches the poster, BLOCK rejects the video (its frame is the video's content),
     * slow audit simply publishes without a poster.
     */
    private suspend fun applyPosterAudit(videoUrl: String, sourceKey: String, posterItem: MediaUploadItem) {
        val result = when {
            posterItem.auditStatus.equals("PASS", true) -> MediaAuditWait.Result("PASS", "", posterItem.url)
            posterItem.auditStatus.equals("BLOCK", true) -> MediaAuditWait.Result("BLOCK", posterItem.auditReason, posterItem.url)
            else -> {
                visualStates[sourceKey] = UploadVisual(1f, UploadState.AUDITING)
                renderImagePreviews()
                MediaAuditWait.await(api, posterItem.id, timeoutMs = POSTER_AUDIT_TIMEOUT_MS)
            }
        }
        when (result.status) {
            "PASS" -> {
                videoPosters[videoUrl] = result.url.ifBlank { posterItem.url }
                visualStates[sourceKey] = UploadVisual(1f, UploadState.DONE)
            }
            "BLOCK" -> {
                blockedPosters.add(videoUrl)
                visualStates[sourceKey] = UploadVisual(0f, UploadState.AUDIT_FAILED)
                UgbTip.error(this, "视频画面未通过审核" + result.reason.takeIf { it.isNotBlank() }?.let { "（$it）" }.orEmpty() + "，请移除后更换视频")
            }
            else -> visualStates[sourceKey] = UploadVisual(1f, UploadState.DONE)
        }
    }

    private fun resumeImageAudit(item: MediaUploadItem) {
        val source = uploadedSources[item.url] ?: item.url
        lifecycleScope.launch {
            val audited = awaitImageAudit(item, source, "trend")
            val index = uploadedImages.indexOfFirst { it.url == item.url }
            if (index < 0) return@launch
            uploadedImages[index] = audited
            if (audited.url != item.url) {
                uploadedSources.remove(item.url)?.let { uploadedSources[audited.url] = it }
            }
            renderImagePreviews()
            refreshUploadState()
        }
    }

    private fun dropUploaded(item: MediaUploadItem) {
        val source = uploadedSources[item.url] ?: localVideoSources[item.url] ?: item.url
        uploadedImages.remove(item)
        uploadedSources.remove(item.url)
        localVideoSources.remove(item.url)
        videoPosters.remove(item.url)
        blockedPosters.remove(item.url)
        failedUploads.remove(source)
        visualStates.remove(source)
        selectionOrder.remove(source)
        chosenVideoUris.remove(source)
    }

    private fun sameDraftAccount(): Boolean {
        if (NetworkModule.sessions.snapshot().generation == draftOrigin.generation) return true
        finish()
        return false
    }

    private fun refreshUploadState() {
        val auditing = uploadedImages.any {
            it.mime.startsWith("image/") && it.auditStatus.equals("REVIEW", true)
        } || visualStates.values.any { it.state == UploadState.AUDITING }
        binding.publishButton.isEnabled =
            pendingUploads.isEmpty() && failedUploads.isEmpty() &&
                blockedPosters.isEmpty() && !publishing && !voiceUploading && !auditing &&
                uploadedImages.none { it.mime.startsWith("image/") && it.auditStatus.equals("BLOCK", true) }
        binding.uploadStatus.text = when {
            voiceUploading -> getString(R.string.trend_voice_uploading)
            auditing -> "图片审核中，通过后可发布…"
            blockedPosters.isNotEmpty() -> "视频画面未通过审核 · 点视频右上角 × 或长按此处移除后更换"
            failedUploads.isNotEmpty() -> "${failedUploads.size}个媒体上传失败 · 点击重试，长按移除失败项"
            else -> "最多9张图片（8MB/张）或1个MP4视频（64MB），可另加语音；点右上角 × 移除"
        }
        binding.publishButton.text = when {
            pendingUploads.isNotEmpty() -> "上传中（${pendingUploads.size}）"
            auditing -> "审核中"
            else -> getString(R.string.trend_publish)
        }
    }

    override fun onSaveInstanceState(outState: Bundle) {
        outState.putLong("draft_generation", draftOrigin.generation)
        outState.putStringArrayList("media_selection_order", ArrayList(selectionOrder))
        outState.putStringArrayList("upload_source_urls", ArrayList(uploadedSources.keys))
        outState.putStringArrayList("upload_source_uris", ArrayList(uploadedSources.values))
        outState.putStringArrayList("blocked_posters", ArrayList(blockedPosters))
        outState.putStringArrayList("poster_videos", ArrayList(videoPosters.keys))
        outState.putStringArrayList("poster_urls", ArrayList(videoPosters.values))
        outState.putStringArrayList("video_source_urls", ArrayList(localVideoSources.keys))
        outState.putStringArrayList("video_source_uris", ArrayList(localVideoSources.values))
        outState.putStringArrayList("chosen_video_uris", ArrayList(chosenVideoUris))
        outState.putStringArrayList("uploaded_urls", ArrayList(uploadedImages.map { it.url }))
        outState.putStringArrayList("uploaded_ids", ArrayList(uploadedImages.map { it.id }))
        outState.putStringArrayList("uploaded_mimes", ArrayList(uploadedImages.map { it.mime }))
        outState.putStringArrayList("uploaded_audits", ArrayList(uploadedImages.map { it.auditStatus }))
        outState.putStringArrayList("uploaded_reasons", ArrayList(uploadedImages.map { it.auditReason }))
        outState.putStringArrayList("pending_uris", ArrayList(pendingUploads.keys + failedUploads))
        outState.putString("voice_url", attachedVoiceUrl)
        outState.putInt("voice_seconds", attachedVoiceSeconds)
        super.onSaveInstanceState(outState)
    }

    override fun onDestroy() {
        releaseVoiceCapture()
        TrendVoicePlayback.stop()
        super.onDestroy()
    }

    private fun imageJson(): String {
        val visuals = stableUploadOrder(uploadedImages, selectionOrder) {
            uploadedSources[it.url] ?: localVideoSources[it.url] ?: it.url
        }.flatMap { item -> listOfNotNull(item.url, if (item.mime == "video/mp4") videoPosters[item.url] else null) }
        val urls = visuals + listOfNotNull(attachedVoiceUrl)
        return if (urls.isEmpty()) "" else Json.encodeToString(urls)
    }

    private fun removePreview(preview: PostMediaPreview) {
        if (publishing || preview.uploading) return
        preview.media?.let(::dropUploaded)
        failedUploads.remove(preview.source)
        visualStates.remove(preview.source)
        selectionOrder.remove(preview.source)
        chosenVideoUris.remove(preview.source)
        renderImagePreviews()
        refreshUploadState()
    }

    private fun renderImagePreviews() {
        val previews = uploadedImages.map { item ->
            val source = uploadedSources[item.url] ?: localVideoSources[item.url] ?: item.url
            PostMediaPreview(item, source, item.mime == "video/mp4", false,
                visualStates[source] ?: UploadVisual(1f, UploadState.DONE), (item.url in uploadedSources || item.url in localVideoSources) && (source.startsWith("content:") || source.startsWith("file:")))
        }.toMutableList()
        (pendingUploads.keys + failedUploads).filter { it !in uploadedSources.values && it !in localVideoSources.values }.forEach { raw ->
            previews += PostMediaPreview(null, raw, raw in chosenVideoUris, raw in pendingUploads,
                visualStates[raw] ?: UploadVisual(0f, UploadState.FAILED), true)
        }
        val orderedPreviews = stableUploadOrder(previews, selectionOrder) { it.source }
        // 始终展示「添加」格，避免空列表把 RecyclerView GONE 掉后状态难恢复
        previewAdapter.submit(orderedPreviews)
    }

    companion object {
        const val EXTRA_TOPIC = "topic"
        const val EXTRA_TEXT = "text"
        const val EXTRA_IMAGE_URIS = "image_uris"
        private const val POSTER_AUDIT_TIMEOUT_MS = 20_000L
    }
}

private data class PostMediaPreview(val media: MediaUploadItem?, val source: String, val video: Boolean, val uploading: Boolean, val visual: UploadVisual, val local: Boolean)

private sealed class PreviewRow {
    data object Add : PreviewRow()
    data class Media(val preview: PostMediaPreview) : PreviewRow()
}

private class ImagePreviewAdapter(
    private val onAdd: () -> Unit,
    private val onRemove: (PostMediaPreview) -> Unit,
    private val onRetry: (PostMediaPreview) -> Unit,
) : RecyclerView.Adapter<RecyclerView.ViewHolder>() {
    private var rows: List<PreviewRow> = listOf(PreviewRow.Add)

    fun submit(previews: List<PostMediaPreview>) {
        val next = buildList {
            add(PreviewRow.Add)
            addAll(previews.map { PreviewRow.Media(it) })
        }
        val previous = rows
        rows = next
        val diff = androidx.recyclerview.widget.DiffUtil.calculateDiff(object : androidx.recyclerview.widget.DiffUtil.Callback() {
            override fun getOldListSize() = previous.size
            override fun getNewListSize() = next.size
            override fun areItemsTheSame(old: Int, new: Int): Boolean {
                val a = previous[old]
                val b = next[new]
                return when {
                    a is PreviewRow.Add && b is PreviewRow.Add -> true
                    a is PreviewRow.Media && b is PreviewRow.Media -> a.preview.source == b.preview.source
                    else -> false
                }
            }
            override fun areContentsTheSame(old: Int, new: Int): Boolean = previous[old] == next[new]
            override fun getChangePayload(old: Int, new: Int): Any = "state"
        })
        diff.dispatchUpdatesTo(this)
    }

    fun updateProgress(source: String, visual: UploadVisual) {
        val index = rows.indexOfFirst { it is PreviewRow.Media && it.preview.source == source }
        if (index < 0) return
        val current = (rows[index] as PreviewRow.Media).preview
        rows = rows.toMutableList().also {
            it[index] = PreviewRow.Media(current.copy(visual = visual))
        }
        notifyItemChanged(index, "state")
    }

    override fun getItemViewType(position: Int): Int = when (rows[position]) {
        is PreviewRow.Add -> 1
        is PreviewRow.Media -> 2
    }

    override fun getItemCount(): Int = rows.size

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): RecyclerView.ViewHolder {
        val inflater = LayoutInflater.from(parent.context)
        val tile = parent.resources.getDimensionPixelSize(R.dimen.dimen_104_dp)
        val gap = parent.resources.getDimensionPixelSize(R.dimen.dimen_8_dp)
        val view = inflater.inflate(
            if (viewType == 1) R.layout.item_trend_post_add_tile else R.layout.item_trend_image_preview,
            parent,
            false,
        )
        // 添加格与预览图强制同尺寸，避免 XML/边距差导致垂直不对齐
        view.layoutParams = RecyclerView.LayoutParams(tile, tile).apply { marginEnd = gap }
        return if (viewType == 1) AddHolder(view) else MediaHolder(view)
    }

    override fun onViewRecycled(holder: RecyclerView.ViewHolder) {
        if (holder is MediaHolder) TrendVideoFrames.clear(holder.image)
        super.onViewRecycled(holder)
    }

    override fun onBindViewHolder(holder: RecyclerView.ViewHolder, position: Int, payloads: MutableList<Any>) {
        if (holder is MediaHolder && payloads.isNotEmpty()) {
            val row = rows[position] as? PreviewRow.Media ?: return
            bindState(holder, row.preview)
        } else {
            onBindViewHolder(holder, position)
        }
    }

    override fun onBindViewHolder(holder: RecyclerView.ViewHolder, position: Int) {
        when (val row = rows[position]) {
            is PreviewRow.Add -> {
                holder.itemView.setOnClickListener { onAdd() }
            }
            is PreviewRow.Media -> {
                val mediaHolder = holder as MediaHolder
                val item = row.preview
                TrendVideoFrames.clear(mediaHolder.image)
                ge.mo.lin.common.ui.RoundedImages.clip(mediaHolder.image, 12f)
                ge.mo.lin.common.ui.RoundedImages.clip(mediaHolder.progress, 12f)
                mediaHolder.badge.visibility = if (item.video) View.VISIBLE else View.GONE
                if (item.video) {
                    mediaHolder.badge.text = if (item.uploading) "▶ 上传中" else "▶ 预览"
                    TrendVideoFrames.bind(mediaHolder.image, item.source, allowSelectedContent = true) {
                        mediaHolder.badge.text = "点击预览"
                    }
                } else {
                    mediaHolder.image.scaleType = ImageView.ScaleType.CENTER_CROP
                    mediaHolder.image.load(if (item.local) Uri.parse(item.source) else item.source) { crossfade(true) }
                }
                mediaHolder.itemView.contentDescription =
                    if (item.video) "视频封面，点击预览" else "图片预览"
                mediaHolder.remove.setOnClickListener { onRemove(item) }
                bindState(mediaHolder, item)
            }
        }
    }

    private fun bindState(holder: MediaHolder, item: PostMediaPreview) {
        holder.progress.bind(item.visual.progress, item.visual.state)
        if (item.video) holder.badge.text = if (item.uploading) "▶ 上传中" else "▶ 预览"
        holder.itemView.setOnClickListener {
            if (item.visual.state == UploadState.FAILED || item.visual.state == UploadState.AUDIT_FAILED) onRetry(item)
            else if (item.video) TrendVideoPlayerActivity.startSelectedPreview(holder.image.context, item.source, item.media?.url)
            else if (!item.local) ImageViewerActivity.start(holder.image.context, listOf(item.source), 0, 0, 0)
            else {
                val dialog = android.app.Dialog(holder.image.context, android.R.style.Theme_Black_NoTitleBar_Fullscreen)
                val image = ImageView(holder.image.context).apply {
                    scaleType = ImageView.ScaleType.FIT_CENTER
                    contentDescription = "已选择图片，点击关闭预览"
                    load(Uri.parse(item.source))
                    setOnClickListener { dialog.dismiss() }
                }
                dialog.setContentView(image)
                val owner = holder.image.context as? androidx.lifecycle.LifecycleOwner
                val observer = object : androidx.lifecycle.DefaultLifecycleObserver {
                    override fun onStop(owner: androidx.lifecycle.LifecycleOwner) { dialog.dismiss() }
                }
                owner?.lifecycle?.addObserver(observer)
                dialog.setOnDismissListener {
                    owner?.lifecycle?.removeObserver(observer)
                    image.dispose()
                    image.setImageDrawable(null)
                }
                dialog.show()
            }
        }
        // 不再用长按删除：打字/键盘重布局时易误触，导致「一打字图就没了」
        holder.itemView.setOnLongClickListener(null)
    }

    private class AddHolder(view: View) : RecyclerView.ViewHolder(view)

    private class MediaHolder(view: View) : RecyclerView.ViewHolder(view) {
        val image: ImageView = view.findViewById(R.id.previewImage)
        val badge: TextView = view.findViewById(R.id.previewVideoBadge)
        val progress: UploadProgressView = view.findViewById(R.id.uploadProgress)
        val remove: View = view.findViewById(R.id.previewRemove)
    }
}

/** Selection, restoration and retry share this order; completion speed must never reorder a post. */
internal fun <T> stableUploadOrder(items: List<T>, order: Collection<String>, source: (T) -> String): List<T> {
    val ranks = order.withIndex().associate { it.value to it.index }
    return items.sortedBy { ranks[source(it)] ?: Int.MAX_VALUE }
}
