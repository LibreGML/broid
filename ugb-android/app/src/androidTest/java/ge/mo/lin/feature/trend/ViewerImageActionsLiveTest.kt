package ge.mo.lin.feature.trend

import android.content.Intent
import android.graphics.BitmapFactory
import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Color
import android.net.Uri
import android.os.Bundle
import android.provider.MediaStore
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import ge.mo.lin.LiveTestEnv
import ge.mo.lin.common.network.NetworkModule
import kotlinx.coroutines.runBlocking
import org.json.JSONArray
import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File
import java.security.MessageDigest

/** Uses one existing image read-only; deletes only album rows created by this fixture. */
@RunWith(AndroidJUnit4::class)
class ViewerImageActionsLiveTest {
    @Test fun realImageAlbumAndReadOnlySharing()=runBlocking {
        // 基址只来自 staging 参数；缺参数/生产域名直接失败（#41）。
        LiveTestEnv.requireStagingBase()
        val instrument=InstrumentationRegistry.getInstrumentation();val context=instrument.targetContext
        val phase=requireNotNull(InstrumentationRegistry.getArguments().getString("viewerImagePhase"))
        val fixture=File(context.cacheDir,"viewer-image-fixture.json")
        fun evidence(info:JSONObject){instrument.sendStatus(0,Bundle().apply {putString("ugbEvidence",info.toString())})}
        fun hash(bytes:ByteArray)=MessageDigest.getInstance("SHA-256").digest(bytes).joinToString(""){"%02x".format(it)}
        when(phase){
            "prepare"->{
                check(!fixture.exists()){"Existing fixture needs cleanup"}
                val post=NetworkModule.api.trends(limit=50).data.items.first {it.content=="不能送你"}
                val urls=JSONArray(post.mediaJson)
                val first=urls.get(0)
                val url=if(first is String)first else (first as JSONObject).getString("url")
                val before=JSONArray()
                context.contentResolver.query(MediaStore.Images.Media.EXTERNAL_CONTENT_URI,arrayOf(MediaStore.Images.Media._ID),"${MediaStore.Images.Media.DISPLAY_NAME} LIKE ?",arrayOf("UGB_%"),null)!!.use {c->while(c.moveToNext())before.put(c.getLong(0))}
                val info=JSONObject().put("postId",post.id).put("imageUrl",url).put("beforeIds",before)
                fixture.writeText(info.toString());evidence(JSONObject().put("postId",post.id))
            }
            "saved"->{
                val info=JSONObject(fixture.readText());val old=info.getJSONArray("beforeIds");val ids=(0 until old.length()).map{old.getLong(it)}.toSet()
                val created=mutableListOf<Long>()
                context.contentResolver.query(MediaStore.Images.Media.EXTERNAL_CONTENT_URI,arrayOf(MediaStore.Images.Media._ID),"${MediaStore.Images.Media.DISPLAY_NAME} LIKE ?",arrayOf("UGB_%"),null)!!.use {c->while(c.moveToNext()){val id=c.getLong(0);if(id !in ids)created+=id}}
                assertEquals(1,created.size)
                val uri=Uri.withAppendedPath(MediaStore.Images.Media.EXTERNAL_CONTENT_URI,created.single().toString())
                info.put("savedUri",uri.toString());fixture.writeText(info.toString())
                val prepared=ViewerImageActions.prepare(context,info.getString("imageUrl"))
                try{
                    val bytes=context.contentResolver.openInputStream(uri)!!.use {it.readBytes()}
                    assertEquals(hash(prepared.file.readBytes()),hash(bytes))
                    assertNotNull(BitmapFactory.decodeByteArray(bytes,0,bytes.size))
                    val send=ViewerImageActions.shareIntent(context,prepared)
                    assertEquals(Intent.ACTION_SEND,send.action);assertEquals(prepared.mime,send.type)
                    @Suppress("DEPRECATION") val stream=send.getParcelableExtra<Uri>(Intent.EXTRA_STREAM)!!
                    assertEquals("content",stream.scheme);assertEquals("ge.mo.lin.fileprovider",stream.authority)
                    assertTrue(send.flags and Intent.FLAG_GRANT_READ_URI_PERMISSION!=0)
                    assertEquals(0,send.flags and Intent.FLAG_GRANT_WRITE_URI_PERMISSION)
                    assertEquals(stream,send.clipData!!.getItemAt(0).uri)
                    assertEquals(hash(bytes),hash(context.contentResolver.openInputStream(stream)!!.use {it.readBytes()}))
                    if(android.os.Build.VERSION.SDK_INT>=29)context.contentResolver.query(uri,arrayOf(MediaStore.Images.Media.IS_PENDING,MediaStore.Images.Media.RELATIVE_PATH),null,null,null)!!.use {c->assertTrue(c.moveToFirst());assertEquals(0,c.getInt(0));assertEquals("Pictures/UGB/",c.getString(1))}
                }finally{prepared.file.delete()}
                evidence(JSONObject().put("albumExactBytes",true).put("readOnlyImageShare",true).put("savedImageCount",1))
            }
            "editor"->{
                instrument.runOnMainSync {
                    val themed=android.view.ContextThemeWrapper(context,ge.mo.lin.R.style.Theme_Ugbandroid)
                    val panel=android.view.LayoutInflater.from(themed).inflate(ge.mo.lin.R.layout.activity_trend_detail,null)
                    val edit=panel.findViewById<android.widget.EditText>(ge.mo.lin.R.id.commentInput)
                    if(android.os.Build.VERSION.SDK_INT>=29){
                        for(drawable in listOf(edit.textCursorDrawable,edit.textSelectHandle,edit.textSelectHandleLeft,edit.textSelectHandleRight)){
                            val image=Bitmap.createBitmap(40,40,Bitmap.Config.ARGB_8888)
                            requireNotNull(drawable).setBounds(0,0,40,40);drawable.draw(Canvas(image))
                            val pixels=IntArray(1600);image.getPixels(pixels,0,40,0,0,40,40)
                            assertTrue(pixels.any {Color.alpha(it)>200 && (it and 0xFFFFFF)==0x237FA5});image.recycle()
                        }
                    }
                    assertEquals(0x40237FA5,edit.highlightColor)
                }
                evidence(JSONObject().put("cursorAndThreeHandlesBlue",true))
            }
            "cleanup"->{
                val info=JSONObject(fixture.readText());info.optString("savedUri").takeIf{it.isNotBlank()}?.let {assertEquals(1,context.contentResolver.delete(Uri.parse(it),null,null))}
                assertTrue(fixture.delete())
            }
            else->error("Explicit fixture phase required")
        }
    }
}
