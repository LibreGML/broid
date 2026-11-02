package ge.mo.lin.feature.trend

import android.content.ClipData
import android.content.ContentValues
import android.content.Context
import android.content.Intent
import android.graphics.BitmapFactory
import android.net.Uri
import android.os.Build
import android.os.Environment
import android.provider.MediaStore
import androidx.core.content.FileProvider
import ge.mo.lin.common.media.ShareableMediaCache
import ge.mo.lin.feature.mine.ChatMediaActions
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.withContext
import java.io.File
import java.util.UUID
import kotlin.coroutines.coroutineContext

/** Authenticated HTTPS reader and validated images; FileProvider grants only this file. */
internal object ViewerImageActions{
    data class ImageFile(val file:File,val mime:String,val suffix:String)
    suspend fun prepare(context:Context,url:String):ImageFile=withContext(Dispatchers.IO){
        val cache=File(context.cacheDir,"ugb_media")
        val cutoff=System.currentTimeMillis()-24L*60*60*1000
        cache.listFiles()?.take(256)?.filter {it.name.startsWith("viewer_image_")&&it.isFile&&it.lastModified()<cutoff}
            ?.forEach {if(it.canonicalFile==it.absoluteFile)it.delete()}
        val source=requireNotNull(ChatMediaActions.downloadToCache(context,url,"viewer_image")){"图片下载失败"}
        var output:File?=null
        try{
            coroutineContext.ensureActive()
            val bounds=BitmapFactory.Options().apply {inJustDecodeBounds=true}
            BitmapFactory.decodeFile(source.absolutePath,bounds)
            require(bounds.outWidth>0&&bounds.outHeight>0)
            val mime=bounds.outMimeType
            val suffix=when(mime){"image/jpeg"->".jpg";"image/png"->".png";"image/webp"->".webp";"image/gif"->".gif";else->error("不支持的图片格式")}
            output=ShareableMediaCache.create(context.cacheDir,"viewer_image",suffix)
            source.inputStream().use {input->output.outputStream().use {input.copyTo(it)}}
            coroutineContext.ensureActive()
            ImageFile(output,mime,suffix)
        }catch(e:Throwable){output?.delete();throw e}finally{source.delete()}
    }
    suspend fun saveToAlbum(context:Context,image:ImageFile):Uri=withContext(Dispatchers.IO){
        val name="UGB_${UUID.randomUUID()}${image.suffix}"
        val values=ContentValues().apply {
            put(MediaStore.Images.Media.DISPLAY_NAME,name);put(MediaStore.Images.Media.MIME_TYPE,image.mime)
            if(Build.VERSION.SDK_INT>=29){put(MediaStore.Images.Media.RELATIVE_PATH,"Pictures/UGB");put(MediaStore.Images.Media.IS_PENDING,1)}
            else{
                @Suppress("DEPRECATION")val directory=File(Environment.getExternalStoragePublicDirectory(Environment.DIRECTORY_PICTURES),"UGB")
                check(directory.isDirectory||directory.mkdirs())
                @Suppress("DEPRECATION")put(MediaStore.Images.Media.DATA,File(directory,name).absolutePath)
            }
        }
        val resolver=context.contentResolver
        val uri=requireNotNull(resolver.insert(MediaStore.Images.Media.EXTERNAL_CONTENT_URI,values))
        try{
            coroutineContext.ensureActive()
            requireNotNull(resolver.openOutputStream(uri,"w")).use {out->image.file.inputStream().use {it.copyTo(out)}}
            coroutineContext.ensureActive()
            if(Build.VERSION.SDK_INT>=29)check(resolver.update(uri,ContentValues().apply {put(MediaStore.Images.Media.IS_PENDING,0)},null,null)==1)
            uri
        }catch(e:Throwable){runCatching {resolver.delete(uri,null,null)};throw e}
    }
    fun shareIntent(context:Context,image:ImageFile):Intent{
        val uri=FileProvider.getUriForFile(context,"${context.packageName}.fileprovider",image.file)
        return Intent(Intent.ACTION_SEND).apply {
            type=image.mime;putExtra(Intent.EXTRA_STREAM,uri)
            clipData=ClipData.newUri(context.contentResolver,"UGB图片",uri)
            addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
        }
    }
}
