package ge.mo.lin.feature.trend

import android.Manifest
import android.content.ContentUris
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.provider.MediaStore
import android.provider.OpenableColumns
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.TextView
import android.util.Size
import android.media.MediaMetadataRetriever
import androidx.lifecycle.lifecycleScope
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.core.content.ContextCompat
import androidx.core.content.FileProvider
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.updatePadding
import androidx.recyclerview.widget.GridLayoutManager
import androidx.recyclerview.widget.RecyclerView
import coil.dispose
import coil.load
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.media.ShareableMediaCache
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivitySelectVideoPhotoBinding

/** Separate image/video collections, immutable row types and a permission-free system picker. */
class SelectVideoAndPhotoActivity : BaseActivity<ActivitySelectVideoPhotoBinding>() {
    private enum class Mode { ALBUM, VIDEO }
    private var mode = Mode.ALBUM
    private var pickerMode = Mode.ALBUM
    private val selected = linkedSetOf<Uri>()
    private val items = mutableListOf<Cell>()
    private var cameraUri: Uri? = null
    private var pendingCameraPermission = false
    private var loadJob: Job? = null
    private var loadGeneration = 0
    private lateinit var adapter: MediaAdapter

    private val requestPermission = registerForActivityResult(ActivityResultContracts.RequestMultiplePermissions()) { granted ->
        if (pendingCameraPermission) {
            pendingCameraPermission = false
            if (granted[Manifest.permission.CAMERA] == true) launchCamera()
            else UgbTip.show(binding.root, "拍照需要相机权限，可继续从相册选择图片或视频")
        } else loadMedia()
    }

    private val systemPicker = registerForActivityResult(ActivityResultContracts.PickVisualMedia()) { uri ->
        if (uri != null) inspectSystemSelection(uri, pickerMode)
    }

    private val takePicture = registerForActivityResult(ActivityResultContracts.TakePicture()) { ok ->
        if (ok) cameraUri?.let { selected.clear(); selected.add(it); goTrendPost() }
    }

    override fun inflateBinding(inflater: LayoutInflater) = ActivitySelectVideoPhotoBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        cameraUri = savedInstanceState?.getString("camera_uri")?.let(Uri::parse)
        pendingCameraPermission = savedInstanceState?.getBoolean("pending_camera_permission") ?: false
        mode = if (savedInstanceState?.getBoolean("video_mode") == true) Mode.VIDEO else Mode.ALBUM
        pickerMode = if (savedInstanceState?.getBoolean("picker_video_mode") == true) Mode.VIDEO else Mode.ALBUM
        savedInstanceState?.getStringArrayList("selected_uris")?.forEach { selected.add(Uri.parse(it)) }
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { view, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            view.updatePadding(top = bars.top, bottom = bars.bottom)
            insets
        }
        adapter = MediaAdapter(lifecycleScope, items, { selected.contains(it) }, ::toggle,
            { launchCamera() }, {
                startActivity(Intent(this, WriteTextActivity::class.java))
                finish()
            })
        binding.mediaGrid.layoutManager = GridLayoutManager(this, 3)
        binding.mediaGrid.adapter = adapter
        binding.closeButton.setOnClickListener { finish() }
        binding.doneButton.setOnClickListener { if (selected.isNotEmpty()) goTrendPost() }
        binding.tabAlbum.setOnClickListener { switchMode(Mode.ALBUM) }
        binding.tabVideo.setOnClickListener { switchMode(Mode.VIDEO) }
        binding.systemPickerButton.setOnClickListener { launchSystemPicker() }
        renderMode()
        refreshDone()
        ensurePermissionAndLoad()
    }

    private fun toggle(item: Cell.Media) {
        GalleryMediaRules.rejection(item.kind, item.mime, item.sizeBytes)?.let {
            UgbTip.show(binding.root, it)
            return
        }
        if (selected.contains(item.uri)) selected.remove(item.uri) else {
            if (item.kind == GalleryMediaRules.Kind.VIDEO) selected.clear()
            if (selected.size >= MAX_SELECT) {
                UgbTip.show(binding.root, "最多选择9张图片")
                return
            }
            selected.add(item.uri)
        }
        refreshDone()
        adapter.notifyDataSetChanged()
    }

    private fun ensurePermissionAndLoad() {
        val permission = if (Build.VERSION.SDK_INT >= 33) {
            if (mode == Mode.VIDEO) Manifest.permission.READ_MEDIA_VIDEO else Manifest.permission.READ_MEDIA_IMAGES
        } else Manifest.permission.READ_EXTERNAL_STORAGE
        if (ContextCompat.checkSelfPermission(this, permission) != PackageManager.PERMISSION_GRANTED) {
            // Only request the current tab's media scope. The system picker remains
            // available when access is denied or limited to user-selected photos.
            requestPermission.launch(arrayOf(permission))
        } else loadMedia()
    }

    private fun switchMode(next: Mode) {
        if (mode == next) return
        mode = next
        selected.clear()
        renderMode()
        refreshDone()
        ensurePermissionAndLoad()
    }

    private fun renderMode() {
        val album = mode == Mode.ALBUM
        binding.tabAlbumText.setTextColor(if (album) 0xFFFFFFFF.toInt() else 0x99FFFFFF.toInt())
        binding.tabVideoText.setTextColor(if (album) 0x99FFFFFF.toInt() else 0xFFFFFFFF.toInt())
        binding.tabAlbumIndicator.visibility = if (album) View.VISIBLE else View.GONE
        binding.tabVideoIndicator.visibility = if (album) View.GONE else View.VISIBLE
        binding.albumTitle.setText(if (album) R.string.select_media_all_images else R.string.select_media_all_videos)
        // Remove the previous tab immediately; old image cells never stand in for videos.
        loadJob?.cancel()
        loadGeneration++
        items.clear()
        adapter.notifyDataSetChanged()
        binding.galleryStatus.text = if (album) "最多9张图片，8MB/张" else "视频单选 · MP4最大64MB"
    }

    private fun loadMedia() {
        loadJob?.cancel()
        val requestedMode = mode
        val generation = ++loadGeneration
        binding.galleryStatus.text = "正在读取${if (requestedMode == Mode.VIDEO) "视频" else "图片"}…"
        loadJob = lifecycleScope.launch {
            var denied = false
            var failed = false
            val media = withContext(Dispatchers.IO) {
                try { queryMedia(requestedMode) }
                catch (failure: CancellationException) { throw failure }
                catch (_: SecurityException) { denied = true; emptyList() }
                catch (_: Exception) { failed = true; emptyList() }
            }
            if (generation != loadGeneration || requestedMode != mode) return@launch
            items.clear()
            items.addAll(media)
            if (requestedMode == Mode.ALBUM) {
                items.add(Cell.TakePhoto)
                items.add(Cell.WriteText)
            }
            val visibleUris = media.map { it.uri }.toSet()
            selected.retainAll(visibleUris)
            // Selection is explicit; never silently choose a different media after refresh.
            adapter.notifyDataSetChanged()
            refreshDone()
            binding.galleryStatus.text = when {
                denied -> "未获得${if (requestedMode == Mode.VIDEO) "视频" else "图片"}权限，可点右侧系统选择"
                failed -> "相册暂时无法读取，请使用右侧系统选择"
                media.isEmpty() -> "暂无可访问的${if (requestedMode == Mode.VIDEO) "视频" else "图片"}，可点右侧系统选择"
                requestedMode == Mode.VIDEO -> "${media.size}个视频 · 仅MP4≤64MB可发布"
                else -> "最多9张图片，8MB/张"
            }
        }
    }

    private fun queryMedia(requestedMode: Mode): List<Cell.Media> {
        val video = requestedMode == Mode.VIDEO
        val collection = if (video) MediaStore.Video.Media.EXTERNAL_CONTENT_URI else MediaStore.Images.Media.EXTERNAL_CONTENT_URI
        val projection = mutableListOf(MediaStore.MediaColumns._ID, MediaStore.MediaColumns.MIME_TYPE,
            MediaStore.MediaColumns.DISPLAY_NAME, MediaStore.MediaColumns.SIZE, MediaStore.Files.FileColumns.MEDIA_TYPE)
        if (video) projection += MediaStore.Video.VideoColumns.DURATION
        val result = mutableListOf<Cell.Media>()
        // No MP4 SQL filter: other real videos stay visible with their format restriction.
        val sort = "${MediaStore.MediaColumns.DATE_ADDED} DESC"
        val cursorResult = try {
            contentResolver.query(collection, projection.toTypedArray(), null, null, sort)
        } catch (_: IllegalArgumentException) {
            // Some vendor Video/Images views omit MEDIA_TYPE; the typed collection
            // plus MIME/duration checks remain mandatory for that compatibility path.
            contentResolver.query(collection, projection.filterNot { it == MediaStore.Files.FileColumns.MEDIA_TYPE }.toTypedArray(), null, null, sort)
        }
        cursorResult?.use { cursor ->
            val id = cursor.getColumnIndexOrThrow(MediaStore.MediaColumns._ID)
            val mimeIndex = cursor.getColumnIndexOrThrow(MediaStore.MediaColumns.MIME_TYPE)
            val typeIndex = cursor.getColumnIndex(MediaStore.Files.FileColumns.MEDIA_TYPE)
            val name = cursor.getColumnIndexOrThrow(MediaStore.MediaColumns.DISPLAY_NAME)
            val size = cursor.getColumnIndexOrThrow(MediaStore.MediaColumns.SIZE)
            val duration = if (video) cursor.getColumnIndexOrThrow(MediaStore.Video.VideoColumns.DURATION) else -1
            while (cursor.moveToNext() && result.size < 200) {
                val mime = GalleryMediaRules.normalizeMime(cursor.getString(mimeIndex))
                val durationMillis = if (duration >= 0) cursor.getLong(duration) else 0
                val mediaType = if (typeIndex >= 0 && !cursor.isNull(typeIndex)) cursor.getInt(typeIndex) else null
                val kind = GalleryMediaRules.classify(video, mime, durationMillis, mediaType) ?: continue
                result += Cell.Media(ContentUris.withAppendedId(collection, cursor.getLong(id)), kind, mime,
                    cursor.getLong(size), durationMillis, cursor.getString(name).orEmpty())
            }
        }
        return result
    }

    private fun launchSystemPicker() {
        pickerMode = mode
        val type = if (mode == Mode.VIDEO) ActivityResultContracts.PickVisualMedia.VideoOnly else ActivityResultContracts.PickVisualMedia.ImageOnly
        systemPicker.launch(PickVisualMediaRequest(type))
    }

    private fun inspectSystemSelection(uri: Uri, requestedMode: Mode) {
        lifecycleScope.launch {
            val item = withContext(Dispatchers.IO) {
                runCatching {
                    val mime = GalleryMediaRules.normalizeMime(contentResolver.getType(uri))
                    val kind = if (requestedMode == Mode.VIDEO) GalleryMediaRules.Kind.VIDEO else GalleryMediaRules.Kind.IMAGE
                    val actuallyMatches = if (kind == GalleryMediaRules.Kind.VIDEO) mime.startsWith("video/") else mime.startsWith("image/")
                    check(actuallyMatches) { "无法确认文件类型，请重新选择" }
                    var size = -1L
                    contentResolver.query(uri, arrayOf(OpenableColumns.SIZE), null, null, null)?.use { cursor ->
                        if (cursor.moveToFirst() && !cursor.isNull(0)) size = cursor.getLong(0)
                    }
                    Cell.Media(uri, kind, mime, size, 0, "")
                }
            }
            item.onSuccess { media ->
                val rejection = GalleryMediaRules.rejection(media.kind, media.mime, media.sizeBytes)
                if (rejection != null) UgbTip.show(binding.root, rejection) else {
                    // The system picker is single-select and returns an explicit user choice.
                    selected.clear()
                    selected.add(media.uri)
                    goTrendPost()
                }
            }.onFailure { failure ->
                if (failure is CancellationException) throw failure
                UgbTip.show(binding.root, "媒体不可读或类型不匹配，请重新选择")
            }
        }
    }

    private fun launchCamera() {
        if (ContextCompat.checkSelfPermission(this, Manifest.permission.CAMERA) != PackageManager.PERMISSION_GRANTED) {
            pendingCameraPermission = true
            requestPermission.launch(arrayOf(Manifest.permission.CAMERA))
            return
        }
        runCatching {
            val file = ShareableMediaCache.create(cacheDir, "camera", ".jpg")
            val uri = FileProvider.getUriForFile(this, "ge.mo.lin.fileprovider", file)
            cameraUri = uri
            takePicture.launch(uri)
        }.onFailure {
            cameraUri = null
            UgbTip.show(binding.root, "无法打开相机，请稍后重试")
        }
    }

    private fun goTrendPost() {
        lifecycleScope.launch {
            if (!TrendQuotaGate.ensureCanPublish(this@SelectVideoAndPhotoActivity)) return@launch
            startActivity(
                Intent(this@SelectVideoAndPhotoActivity, TrendPostActivity::class.java)
                    .putStringArrayListExtra(
                        TrendPostActivity.EXTRA_IMAGE_URIS,
                        ArrayList(selected.map { it.toString() }),
                    ),
            )
            finish()
        }
    }

    override fun onSaveInstanceState(outState: Bundle) {
        outState.putString("camera_uri", cameraUri?.toString())
        outState.putBoolean("pending_camera_permission", pendingCameraPermission)
        outState.putBoolean("video_mode", mode == Mode.VIDEO)
        outState.putBoolean("picker_video_mode", pickerMode == Mode.VIDEO)
        outState.putStringArrayList("selected_uris", ArrayList(selected.map { it.toString() }))
        super.onSaveInstanceState(outState)
    }

    override fun onDestroy() {
        loadJob?.cancel()
        if (::adapter.isInitialized) {
            adapter.clear()
            binding.mediaGrid.adapter = null
        }
        super.onDestroy()
    }

    private fun refreshDone() {
        val count = selected.size
        binding.doneButton.isEnabled = count > 0
        binding.doneButton.setTextColor(if (count > 0) 0xFFFFFFFF.toInt() else 0x66FFFFFF.toInt())
        binding.doneButton.text = if (count > 0) getString(R.string.select_media_done_count, count) else getString(R.string.select_media_done)
    }

    private sealed class Cell {
        data class Media(val uri: Uri, val kind: GalleryMediaRules.Kind, val mime: String,
            val sizeBytes: Long, val durationMillis: Long, val displayName: String) : Cell()
        data object TakePhoto : Cell()
        data object WriteText : Cell()
    }

    private class MediaAdapter(
        private val thumbnailScope: CoroutineScope,
        private val items: List<Cell>,
        private val isSelected: (Uri) -> Boolean,
        private val onToggle: (Cell.Media) -> Unit,
        private val onTakePhoto: () -> Unit,
        private val onWriteText: () -> Unit,
    ) : RecyclerView.Adapter<MediaAdapter.Holder>() {
        private val boundHolders = mutableSetOf<Holder>()
        fun clear() {
            boundHolders.forEach { it.reset() }
            boundHolders.clear()
        }

        class Holder(view: View) : RecyclerView.ViewHolder(view) {
            val thumb: ImageView = view.findViewById(R.id.thumb)
            val actionTile: LinearLayout = view.findViewById(R.id.actionTile)
            val actionIcon: ImageView = view.findViewById(R.id.actionIcon)
            val actionLabel: TextView = view.findViewById(R.id.actionLabel)
            val selectedMask: View = view.findViewById(R.id.selectedMask)
            val checkMark: ImageView = view.findViewById(R.id.checkMark)
            val videoBadge: TextView = view.findViewById(R.id.videoBadge)
            var thumbnailJob: Job? = null
            fun reset() {
                thumbnailJob?.cancel()
                thumbnailJob = null
                // ImageView.setImageBitmap alone does not cancel Coil's old image request.
                thumb.dispose()
                thumb.tag = null
                thumb.setImageDrawable(null)
                videoBadge.visibility = View.GONE
                selectedMask.visibility = View.GONE
                checkMark.visibility = View.GONE
            }
        }

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int) = Holder(
            LayoutInflater.from(parent.context).inflate(R.layout.item_select_media_cell, parent, false))

        override fun getItemCount() = items.size

        override fun onViewRecycled(holder: Holder) {
            holder.reset()
            boundHolders.remove(holder)
            super.onViewRecycled(holder)
        }

        override fun onBindViewHolder(holder: Holder, position: Int) {
            boundHolders.add(holder)
            holder.reset()
            val parentWidth = (holder.itemView.parent as? View)?.width?.takeIf { it > 0 }
                ?: holder.itemView.resources.displayMetrics.widthPixels
            val cellSize = parentWidth / 3 - 2
            holder.itemView.layoutParams = RecyclerView.LayoutParams(cellSize, cellSize).apply { setMargins(1, 1, 1, 1) }
            when (val item = items[position]) {
                is Cell.Media -> {
                    holder.thumb.visibility = View.VISIBLE
                    holder.actionTile.visibility = View.GONE
                    holder.thumb.alpha = 1f
                    if (item.kind == GalleryMediaRules.Kind.VIDEO) bindVideo(holder, item) else {
                        holder.thumb.scaleType = ImageView.ScaleType.CENTER_CROP
                        holder.thumb.load(item.uri) { crossfade(true) }
                        holder.thumb.contentDescription = "图片"
                    }
                    val selected = isSelected(item.uri)
                    holder.selectedMask.visibility = if (selected) View.VISIBLE else View.GONE
                    holder.checkMark.visibility = if (selected) View.VISIBLE else View.GONE
                    holder.itemView.setOnClickListener { onToggle(item) }
                }
                Cell.TakePhoto -> bindAction(holder, R.drawable.ic_camera_in_pick, R.string.select_media_take_photo, onTakePhoto)
                Cell.WriteText -> bindAction(holder, R.drawable.ic_write_txt_in_pick, R.string.writetext_title, onWriteText)
            }
        }

        private fun bindAction(holder: Holder, icon: Int, label: Int, action: () -> Unit) {
            holder.thumb.visibility = View.GONE
            holder.actionTile.visibility = View.VISIBLE
            holder.actionIcon.setImageResource(icon)
            holder.actionLabel.setText(label)
            holder.itemView.setOnClickListener { action() }
        }

        private fun bindVideo(holder: Holder, item: Cell.Media) {
            val identity = Any()
            holder.thumb.tag = identity
            holder.thumb.setImageResource(android.R.drawable.ic_media_play)
            holder.thumb.scaleType = ImageView.ScaleType.CENTER_INSIDE
            holder.thumb.contentDescription = "视频 ${GalleryMediaRules.durationLabel(item.durationMillis)}"
            holder.videoBadge.visibility = View.VISIBLE
            val unavailable = GalleryMediaRules.rejection(item.kind, item.mime, item.sizeBytes) != null
            holder.videoBadge.text = if (unavailable) "▶ ${GalleryMediaRules.durationLabel(item.durationMillis)} · 暂不支持" else "▶ ${GalleryMediaRules.durationLabel(item.durationMillis)}"
            holder.thumb.alpha = if (unavailable) 0.65f else 1f
            val context = holder.itemView.context
            holder.thumbnailJob = thumbnailScope.launch {
                val thumbnail = withContext(Dispatchers.IO) {
                    runCatching {
                        if (Build.VERSION.SDK_INT >= 29) context.contentResolver.loadThumbnail(item.uri, Size(300, 300), null)
                        else {
                            val retriever = MediaMetadataRetriever()
                            try { retriever.setDataSource(context, item.uri); retriever.getFrameAtTime(0) }
                            finally { retriever.release() }
                        }
                    }.getOrNull()
                }
                if (holder.thumb.tag === identity && thumbnail != null) {
                    holder.thumb.scaleType = ImageView.ScaleType.CENTER_CROP
                    holder.thumb.setImageBitmap(thumbnail)
                }
            }
        }
    }

    companion object { private const val MAX_SELECT = 9 }
}
