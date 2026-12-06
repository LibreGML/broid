package ge.mo.lin.feature.trend

import android.Manifest
import android.content.pm.PackageManager
import android.media.MediaPlayer
import android.media.MediaRecorder
import android.net.Uri
import android.os.Build
import android.os.Handler
import android.os.Looper
import android.os.SystemClock
import android.view.HapticFeedbackConstants
import android.view.MotionEvent
import android.view.View
import android.widget.ImageView
import android.widget.LinearLayout
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.appcompat.app.AppCompatActivity
import androidx.core.content.ContextCompat
import androidx.core.view.isVisible
import androidx.lifecycle.lifecycleScope
import coil.load
import ge.mo.lin.R
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.media.MediaAuditWait
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.SessionIntent
import ge.mo.lin.common.network.TrendCommentMedia
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityTrendDetailBinding
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.MultipartBody
import okhttp3.RequestBody.Companion.asRequestBody
import okhttp3.RequestBody.Companion.toRequestBody
import java.io.File
import kotlin.math.ln

/** Hold to record, slide up to cancel, release to review; explicit send owns publication. */
internal class TrendCommentAttachments(private val activity: AppCompatActivity, private val binding: ActivityTrendDetailBinding) {
    val origin = NetworkModule.sessions.snapshot()
    var media: TrendCommentMedia? = null; private set
    var busy = false; private set
    var sending = false
        set(value) { field=value;refreshControls() }
    val readyForSend get() = !busy && !sending && recorder==null && (!attachmentRequired || media!=null)
    private var attachmentRequired=false
    private var job: Job?=null
    private var uploadVersion=0L
    private var recorder: MediaRecorder?=null
    private var recordingFile: File?=null
    private var recordingStart=0L
    private var draftVoice: File?=null
    private var draftSeconds=0
    private var retryImage: Uri?=null
    private var voiceMode=false
    private var downY=0f
    private var cancelGesture=false
    private val levels=mutableListOf<Float>()
    private val handler=Handler(Looper.getMainLooper())
    private var player: MediaPlayer?=null
    private var playbackKey: String?=null
    private var prepared=false
    private var playbackUpdate: ((Boolean,Boolean,Float)->Unit)?=null
    private val permission=activity.registerForActivityResult(ActivityResultContracts.RequestPermission()) { granted ->
        if(granted) setVoiceMode(true) else show("请允许麦克风权限后录音")
    }
    private val picker=activity.registerForActivityResult(ActivityResultContracts.PickVisualMedia()) { uri ->
        if(uri!=null && sameAccount()) uploadImage(uri)
    }
    private val recordTick=object: Runnable {
        override fun run() {
            val record=recorder?:return
            val amplitude=runCatching { record.maxAmplitude }.getOrDefault(0)
            levels.add((ln(1.0+amplitude)/ln(32768.0)).toFloat().coerceIn(.12f,1f))
            binding.commentVoiceHold.level=levels.last()
            handler.postDelayed(this,100)
        }
    }
    private val playbackTick=object: Runnable {
        override fun run() {
            val p=player?:return
            if(prepared) {
                val progress=runCatching { p.currentPosition.toFloat()/p.duration.coerceAtLeast(1) }.getOrDefault(0f)
                playbackUpdate?.invoke(false,p.isPlaying,progress)
                if(p.isPlaying) handler.postDelayed(this,100)
            }
        }
    }
    init {
        binding.commentImageButton.setOnClickListener { if(!busy&&!sending) picker.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly)) }
        binding.voiceToggle.setOnClickListener {
            if(busy||sending) return@setOnClickListener
            if(ContextCompat.checkSelfPermission(activity,Manifest.permission.RECORD_AUDIO)!=PackageManager.PERMISSION_GRANTED) permission.launch(Manifest.permission.RECORD_AUDIO)
            else setVoiceMode(!voiceMode)
        }
        // Accessibility click offers start/stop; normal touch stays a hold gesture.
        binding.commentVoiceHold.setOnClickListener { if(recorder==null)startRecording()else finishRecording() }
        binding.commentVoiceHold.setOnTouchListener { view,event ->
            when(event.actionMasked) {
                MotionEvent.ACTION_DOWN -> {
                    if(busy||sending) return@setOnTouchListener true
                    view.parent.requestDisallowInterceptTouchEvent(true);downY=event.rawY;cancelGesture=false
                    view.isPressed=true;startRecording();true
                }
                MotionEvent.ACTION_MOVE -> {
                    if(recorder!=null) {
                        val distance=downY-event.rawY
                        // Separate enter/exit thresholds prevent jitter near the cancellation edge.
                        val nextCancel=distance>dp(if(cancelGesture)48 else 64)
                        if(nextCancel!=cancelGesture){cancelGesture=nextCancel;renderRecordingHint()}
                    };true
                }
                MotionEvent.ACTION_UP,MotionEvent.ACTION_CANCEL -> {
                    view.isPressed=false;view.parent.requestDisallowInterceptTouchEvent(false)
                    if(recorder!=null) {
                        if(event.actionMasked==MotionEvent.ACTION_CANCEL||cancelGesture) cancelRecording() else finishRecording()
                    }
                    true
                }
                else -> true
            }
        }
        binding.commentAttachmentRemove.setOnClickListener { if(!sending) clear() }
        binding.commentAttachmentStatus.setOnClickListener {
            if(!busy&&!sending&&media==null) draftVoice?.let { uploadVoice(it,draftSeconds) } ?: retryImage?.let(::uploadImage)
        }
        binding.commentVoicePreviewPlay.setOnClickListener {
            draftVoice?.let { file -> togglePlayback(file.toURI().toString()) { loading,playing,progress ->
                binding.commentVoicePreviewPlay.setImageResource(if(playing) R.drawable.ic_comment_pause else R.drawable.ic_comment_play)
                binding.commentVoicePreviewPlay.alpha=if(loading) .45f else 1f
                binding.commentVoicePreviewPlay.contentDescription=if(playing) "暂停试听" else "试听录音"
                binding.commentVoiceWave.setProgress(progress)
            } }
        }
        refreshControls()
    }
    fun sameAccount()=NetworkModule.sessions.snapshot().generation==origin.generation
    fun showTextInput(){setVoiceMode(false)}
    private fun dp(n:Int)=(n*activity.resources.displayMetrics.density).toInt()
    private fun show(text:String){UgbTip.show(binding.root,text)}
    private fun status(text:String){binding.commentAttachmentPanel.isVisible=true;binding.commentAttachmentStatus.text=text}
    private fun renderRecordingHint(){
        val label=if(cancelGesture) "松开取消" else "松开试听"
        if(binding.commentVoiceHold.text.toString()!=label)binding.commentVoiceHold.text=label
        binding.commentVoiceHold.canceling=cancelGesture
        binding.commentVoiceHold.contentDescription=label
    }
    private fun refreshControls(){
        binding.commentImageButton.isEnabled=!busy&&!sending&&recorder==null
        binding.voiceToggle.isEnabled=!busy&&!sending
        binding.commentVoiceHold.contentDescription=if(recorder!=null) {if(cancelGesture) "松开取消" else "松开试听"} else "开始录音，按住说话，上滑取消"
        binding.commentAttachmentRemove.isEnabled=!sending
        binding.sendComment.isEnabled=readyForSend
        binding.sendComment.alpha=if(readyForSend) 1f else .5f
    }
    private fun setVoiceMode(value:Boolean){
        if(!value&&recorder!=null) cancelRecording()
        voiceMode=value
        binding.commentVoiceHold.isVisible=value
        binding.commentTextInputFrame.isVisible=!value
        binding.voiceToggle.setImageResource(if(value) R.drawable.ic_comment_keyboard else R.drawable.ic_comment_microphone)
        binding.voiceToggle.contentDescription=if(value) "切换文字输入" else "切换语音输入"
        if(value){binding.commentInput.clearFocus();androidx.core.view.WindowCompat.getInsetsController(activity.window,binding.root).hide(androidx.core.view.WindowInsetsCompat.Type.ime())}
    }
    private fun uploadImage(uri:Uri){
        if(busy||sending||recorder!=null||!sameAccount()) return
        val mime=activity.contentResolver.getType(uri)?.substringBefore(';')?.lowercase().orEmpty()
        val ext=when(mime){"image/jpeg"->".jpg";"image/png"->".png";"image/webp"->".webp";else->{show("请选择 JPG、PNG 或 WebP 图片");return}}
        clear();retryImage=uri;attachmentRequired=true;busy=true;status("正在上传图片…");refreshControls()
        binding.commentAttachmentPreview.isVisible=true;binding.commentAttachmentPreview.load(uri)
        val version=uploadVersion
        job=activity.lifecycleScope.launch {
            var file:File?=null
            try {
                file=withContext(Dispatchers.IO){
                    val cache=File.createTempFile("comment_",ext,activity.cacheDir)
                    try{activity.contentResolver.openInputStream(uri)?.use { input->cache.outputStream().use { output->
                        val buffer=ByteArray(65536);var total=0L
                        while(true){val n=input.read(buffer);if(n<0)break;total+=n;check(total<=8L*1024*1024){"图片不能超过8MB"};output.write(buffer,0,n)}
                        check(total>0){"图片为空"}
                    }}?:error("图片不可读，请重新选择");cache}catch(e:Throwable){cache.delete();throw e}
                }
                val part=MultipartBody.Part.createFormData("file",file.name,file.asRequestBody(mime.toMediaType()))
                val item=SessionIntent.run(origin){NetworkModule.mediaApi.uploadMedia(part,"trend".toRequestBody()).data}
                if(!sameAccount()||version!=uploadVersion)return@launch
                // trend images are gated: the server only accepts the reference after audit PASS.
                // Waiting here (send stays disabled) replaces the old misleading "200字" rejection.
                val audit=when{
                    item.auditStatus.equals("PASS",true)->MediaAuditWait.Result("PASS","",item.url)
                    item.auditStatus.equals("BLOCK",true)->MediaAuditWait.Result("BLOCK",item.auditReason,item.url)
                    else->{status("图片审核中，通过后可发送…");MediaAuditWait.await(NetworkModule.api,item.id)}
                }
                if(!sameAccount()||version!=uploadVersion)return@launch
                when(audit.status){
                    "PASS"->{media=TrendCommentMedia("IMAGE",audit.url.ifBlank{item.url});status("图片已添加 · 可同时输入文字")}
                    "BLOCK"->{
                        retryImage=null
                        val reason=audit.reason.takeIf{it.isNotBlank()}?.let{"（$it）"}.orEmpty()
                        status("图片未通过审核$reason · 请移除后更换")
                        UgbTip.error(activity,"图片未通过审核$reason，请更换后重试")
                    }
                    else->status("图片审核较慢 · 点击重试")
                }
            }catch(e:Throwable){if(e is CancellationException)throw e;if(sameAccount()&&version==uploadVersion){status("上传失败 · 点击重试");show(ge.mo.lin.common.network.ApiErrorMapper.message(e))}}
            finally{file?.delete();if(version==uploadVersion){busy=false;refreshControls()}}
        }
    }
    @Suppress("DEPRECATION") private fun startRecording(){
        if(busy||sending||!sameAccount()||activity.isFinishing)return
        if(ContextCompat.checkSelfPermission(activity,Manifest.permission.RECORD_AUDIO)!=PackageManager.PERMISSION_GRANTED){permission.launch(Manifest.permission.RECORD_AUDIO);return}
        clear(keepVoiceMode=true);setVoiceMode(true);stopPlayback();levels.clear();cancelGesture=false
        val file=File.createTempFile("comment_voice_",".m4a",activity.cacheDir)
        val record=if(Build.VERSION.SDK_INT>=31)MediaRecorder(activity)else MediaRecorder()
        try{
            record.setAudioSource(MediaRecorder.AudioSource.MIC);record.setOutputFormat(MediaRecorder.OutputFormat.MPEG_4)
            record.setAudioEncoder(MediaRecorder.AudioEncoder.AAC);record.setAudioSamplingRate(44100);record.setAudioEncodingBitRate(64000)
            record.setOutputFile(file.absolutePath);record.setMaxDuration(60000)
            record.setOnInfoListener { _,what,_->if(what==MediaRecorder.MEDIA_RECORDER_INFO_MAX_DURATION_REACHED)finishRecording() }
            record.prepare();record.start();recorder=record;recordingFile=file;recordingStart=SystemClock.elapsedRealtime()
            binding.commentVoiceHold.recording=true;binding.commentVoiceHold.canceling=false
            renderRecordingHint()
            binding.commentVoiceHold.performHapticFeedback(HapticFeedbackConstants.LONG_PRESS)
            handler.post(recordTick)
        }catch(e:Exception){record.release();file.delete();show("无法录音，请检查麦克风权限")}
        refreshControls()
    }
    private fun cancelRecording(){
        handler.removeCallbacks(recordTick)
        recorder?.let { runCatching { it.stop() };it.release() };recorder=null
        recordingFile?.delete();recordingFile=null
        binding.commentVoiceHold.recording=false;binding.commentVoiceHold.canceling=false;binding.commentAttachmentPanel.isVisible=false
        binding.commentVoiceHold.text="按住说话";binding.commentVoiceHold.isPressed=false;refreshControls()
    }
    private fun finishRecording(){
        val record=recorder?:return;recorder=null;handler.removeCallbacks(recordTick)
        val file=recordingFile;recordingFile=null
        val elapsed=SystemClock.elapsedRealtime()-recordingStart
        val success=runCatching { record.stop() }.isSuccess;record.release()
        binding.commentVoiceHold.recording=false;binding.commentVoiceHold.text="按住说话";setVoiceMode(false)
        if(!success||file==null||elapsed<700||file.length()==0L){file?.delete();binding.commentAttachmentPanel.isVisible=false;show("录音太短，请重试");refreshControls();return}
        draftVoice=file;draftSeconds=((elapsed+999)/1000).toInt().coerceIn(1,60);attachmentRequired=true
        binding.commentVoicePreviewPlay.isVisible=true;binding.commentVoiceWave.isVisible=true
        binding.commentVoiceWave.setLevels(levels);binding.commentVoiceWave.setProgress(0f)
        uploadVoice(file,draftSeconds)
    }
    private fun uploadVoice(file:File,seconds:Int){
        if(busy||sending||!sameAccount())return
        val version=++uploadVersion;busy=true;media=null;status(voiceTime(seconds)+" · 正在上传，可试听");refreshControls()
        job=activity.lifecycleScope.launch {
            try{
                val part=MultipartBody.Part.createFormData("file",file.name,file.asRequestBody("audio/mp4".toMediaType()))
                val item=SessionIntent.run(origin){NetworkModule.mediaApi.uploadMedia(part,"trend_voice".toRequestBody()).data}
                if(!sameAccount()||version!=uploadVersion)return@launch
                media=TrendCommentMedia("AUDIO",item.url,seconds);status(voiceTime(seconds)+" · 试听后发送")
            }catch(e:Throwable){if(e is CancellationException)throw e;if(sameAccount()&&version==uploadVersion){status(voiceTime(seconds)+" · 上传失败，点击重试");show(ge.mo.lin.common.network.ApiErrorMapper.message(e))}}
            finally{if(version==uploadVersion){busy=false;refreshControls()}}
        }
    }
    fun clear(keepVoiceMode:Boolean=false){
        val restoreVoice=keepVoiceMode&&voiceMode
        uploadVersion++;job?.cancel();job=null;cancelRecording();stopPlayback()
        draftVoice?.delete();draftVoice=null;retryImage=null;media=null;busy=false;attachmentRequired=false
        binding.commentAttachmentPreview.setImageDrawable(null);binding.commentAttachmentPreview.isVisible=false
        binding.commentVoicePreviewPlay.isVisible=false;binding.commentVoicePreviewPlay.setImageResource(R.drawable.ic_comment_play)
        binding.commentVoiceWave.isVisible=false;binding.commentAttachmentPanel.isVisible=false
        setVoiceMode(restoreVoice);refreshControls()
    }
    fun onStop(){if(recorder!=null)cancelRecording();stopPlayback()}
    fun close(){clear();handler.removeCallbacksAndMessages(null)}
    fun stopCommentPlayback(){stopPlayback()}
    private fun stopPlayback(){
        handler.removeCallbacks(playbackTick);player?.release();player=null;prepared=false;playbackKey=null
        playbackUpdate?.invoke(false,false,0f);playbackUpdate=null
    }
    private fun togglePlayback(source:String,update:(Boolean,Boolean,Float)->Unit){
        val current=player
        if(playbackKey==source&&prepared&&current!=null){
            if(current.isPlaying)current.pause()else current.start()
            playbackUpdate=update;handler.removeCallbacks(playbackTick);handler.post(playbackTick);return
        }
        stopPlayback();playbackKey=source;playbackUpdate=update;update(true,false,0f)
        val next=MediaPlayer();player=next
        next.setOnPreparedListener { if(player===it){prepared=true;it.start();handler.post(playbackTick)} }
        next.setOnCompletionListener { stopPlayback() }
        next.setOnErrorListener { _,_,_->stopPlayback();show("播放失败，请重试");true }
        try{next.setDataSource(activity,Uri.parse(source));next.prepareAsync()}catch(e:Exception){stopPlayback();show("播放失败，请重试")}
    }
    fun bind(container:LinearLayout,media:TrendCommentMedia?){
        container.removeAllViews();container.isVisible=media!=null
        if(media==null)return
        val url=MediaUrl.resolve(media.url)?:return
        if(media.type=="IMAGE"){
            val image=ImageView(activity).apply{
                layoutParams=LinearLayout.LayoutParams(dp(160),dp(160));scaleType=ImageView.ScaleType.CENTER_CROP
                contentDescription="查看评论图片";background=ContextCompat.getDrawable(activity,R.drawable.bg_trend_comment_input);clipToOutline=true
                load(url);setOnClickListener { ImageViewerActivity.start(activity,listOf(media.url),0,0,0) }
            };container.addView(image)
        }else if(media.type=="AUDIO"){
            val voice=CommentVoiceMessageView(activity,media.durationSeconds)
            voice.onToggle={togglePlayback(url,voice::update)};container.addView(voice)
        }
    }
}
