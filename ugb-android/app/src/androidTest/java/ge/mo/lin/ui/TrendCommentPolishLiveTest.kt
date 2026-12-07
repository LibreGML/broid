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

/** Real own-account fixture; no edits or deletes against pre-existing comments. */
@RunWith(AndroidJUnit4::class)
class TrendCommentPolishLiveTest {
    @Test fun controlledCaptionVoiceAndDelete() = runBlocking {
        LiveTestEnv.requireStagingBase()
        val instrument=InstrumentationRegistry.getInstrumentation();val context=instrument.targetContext
        val phase=requireNotNull(InstrumentationRegistry.getArguments().getString("commentPolishPhase"))
        val file=File(context.cacheDir,"comment-polish-fixture.json");val api=NetworkModule.api
        fun evidence(info: JSONObject){instrument.sendStatus(0,Bundle().apply {putString("ugbEvidence",info.toString())})}
        when(phase){
            "prepare"->{
                check(!file.exists()){"Previous fixture needs cleanup"}
                val post=api.publishTrend(TrendPublishRequest("security-smoke-comment-polish · 图文语音与删除验证，完成后删除")).data
                val info=JSONObject().put("postId",post.id);file.writeText(info.toString())
                val values=ContentValues().apply {
                    put(MediaStore.Images.Media.DISPLAY_NAME,"UGB-comment-polish.png");put(MediaStore.Images.Media.MIME_TYPE,"image/png")
                    if(android.os.Build.VERSION.SDK_INT>=29)put(MediaStore.Images.Media.RELATIVE_PATH,"Pictures/UGBVerification")
                }
                val uri=requireNotNull(context.contentResolver.insert(MediaStore.Images.Media.EXTERNAL_CONTENT_URI,values))
                info.put("photoUri",uri.toString());file.writeText(info.toString())
                val bitmap=Bitmap.createBitmap(400,300,Bitmap.Config.ARGB_8888);val canvas=Canvas(bitmap)
                canvas.drawColor(Color.rgb(240,234,250));val paint=Paint(Paint.ANTI_ALIAS_FLAG).apply {color=Color.rgb(128,104,186)}
                canvas.drawRoundRect(20f,20f,380f,280f,24f,24f,paint);paint.color=Color.WHITE;paint.textSize=30f;canvas.drawText("UGB caption + image",40f,155f,paint)
                context.contentResolver.openOutputStream(uri)!!.use {bitmap.compress(Bitmap.CompressFormat.PNG,100,it)};bitmap.recycle();evidence(info)
            }
            "sent"->{
                val info=JSONObject(file.readText());val detail=api.trendDetail(info.getString("postId")).data
                assertEquals(3,detail.trend.commentsCount);assertEquals(3,detail.comments.size)
                assertTrue(detail.comments.all {it.userId==NetworkModule.sessions.userId&&!it.deleted})
                val image=detail.comments.single {it.media?.type=="IMAGE"};assertEquals("caption-image-smoke",image.text);assertEquals("caption-image-smoke",image.content)
                val voices=detail.comments.filter {it.media?.type=="AUDIO"};assertEquals(2,voices.size)
                assertTrue(voices.all {it.text=="" && requireNotNull(it.media).durationSeconds in 1..60})
                val rootVoice=voices.single {it.parentId.isNullOrBlank()};val reply=voices.single {!it.parentId.isNullOrBlank()}
                assertEquals(image.id,reply.parentId)
                info.put("imageId",image.id).put("rootVoiceId",rootVoice.id).put("replyId",reply.id);file.writeText(info.toString());evidence(info)
            }
            "rootDeleted"->{
                val info=JSONObject(file.readText());val detail=api.trendDetail(info.getString("postId")).data
                assertEquals(2,detail.trend.commentsCount);assertEquals(3,detail.comments.size)
                val root=detail.comments.single {it.id==info.getString("imageId")};assertTrue(root.deleted);assertNull(root.media);assertEquals("该评论已删除",root.content)
                assertFalse(detail.comments.single {it.id==info.getString("replyId")}.deleted)
            }
            "allDeleted"->{
                val info=JSONObject(file.readText());val id=info.getString("postId")
                api.deleteTrendComment(id,info.getString("imageId"));api.deleteTrendComment(id,info.getString("rootVoiceId"))
                val detail=api.trendDetail(id).data;assertEquals(0,detail.trend.commentsCount);assertTrue(detail.comments.isEmpty())
            }
            "cleanup"->{
                val info=JSONObject(file.readText());api.deleteTrend(info.getString("postId"))
                info.optString("photoUri").takeIf{it.isNotBlank()}?.let {context.contentResolver.delete(android.net.Uri.parse(it),null,null)}
                assertTrue(file.delete())
            }
            else->error("Explicit fixture phase required")
        }
    }
}
