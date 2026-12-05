package ge.mo.lin.ui

import android.content.ContentValues
import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import android.os.Bundle
import android.provider.MediaStore
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import ge.mo.lin.LiveTestEnv
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.TrendPublishRequest
import kotlinx.coroutines.runBlocking
import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File

/** Explicit temporary own-account post; UI sends real attachments, cleanup removes post and test photo. */
@RunWith(AndroidJUnit4::class)
class TrendCommentMediaLiveTest {
    @Test fun controlledMediaFixture() = runBlocking {
        LiveTestEnv.requireStagingBase()
        val instrument = InstrumentationRegistry.getInstrumentation()
        val context = instrument.targetContext
        val phase = requireNotNull(InstrumentationRegistry.getArguments().getString("trendMediaPhase"))
        val file = File(context.cacheDir, "trend-comment-media-fixture.json")
        val api = NetworkModule.api
        when (phase) {
            "prepare" -> {
                check(!file.exists()) { "Previous fixture requires cleanup first" }
                val post = api.publishTrend(TrendPublishRequest(content = "security-smoke-comment-media · 图片语音功能验证，完成后删除")).data
                val info = JSONObject().put("postId", post.id)
                file.writeText(info.toString())
                val values = ContentValues().apply {
                    put(MediaStore.Images.Media.DISPLAY_NAME, "UGB-comment-verification.png")
                    put(MediaStore.Images.Media.MIME_TYPE, "image/png")
                    if (android.os.Build.VERSION.SDK_INT >= 29) put(MediaStore.Images.Media.RELATIVE_PATH, "Pictures/UGBVerification")
                }
                val uri = requireNotNull(context.contentResolver.insert(MediaStore.Images.Media.EXTERNAL_CONTENT_URI, values))
                info.put("photoUri", uri.toString()); file.writeText(info.toString())
                val bitmap = Bitmap.createBitmap(400, 300, Bitmap.Config.ARGB_8888)
                val canvas = Canvas(bitmap); canvas.drawColor(Color.rgb(239, 231, 250))
                val paint = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = Color.rgb(128, 104, 186); textSize = 32f }
                canvas.drawRoundRect(24f,24f,376f,276f,24f,24f,paint)
                paint.color = Color.WHITE; canvas.drawText("UGB media test", 72f,160f,paint)
                context.contentResolver.openOutputStream(uri)!!.use { bitmap.compress(Bitmap.CompressFormat.PNG, 100, it) }; bitmap.recycle()
                instrument.sendStatus(0, Bundle().apply { putString("ugbFixture", info.toString()) })
            }
            "inspect" -> {
                val info = JSONObject(file.readText()); val detail = api.trendDetail(info.getString("postId")).data
                assertEquals(NetworkModule.sessions.userId, detail.trend.userId)
                assertEquals(4, detail.comments.size)
                assertEquals(4, detail.trend.commentsCount)
                for (type in listOf("IMAGE", "AUDIO")) {
                    assertEquals(1, detail.comments.count { it.media?.type == type && it.parentId.isNullOrBlank() })
                    assertEquals(1, detail.comments.count { it.media?.type == type && !it.parentId.isNullOrBlank() })
                }
                detail.comments.forEach {
                    val media = requireNotNull(it.media)
                    assertEquals(NetworkModule.sessions.userId, it.userId)
                    if (media.type == "AUDIO") assertTrue(media.durationSeconds in 1..60)
                }
                instrument.sendStatus(0, Bundle().apply { putString("ugbEvidence", "four persisted image/audio comments and replies verified") })
            }
            "cleanup" -> {
                val info = JSONObject(file.readText()); api.deleteTrend(info.getString("postId"))
                info.optString("photoUri").takeIf { it.isNotBlank() }?.let { context.contentResolver.delete(android.net.Uri.parse(it), null, null) }
                assertTrue(file.delete())
            }
            else -> error("Explicit prepare/inspect/cleanup required")
        }
    }
}
