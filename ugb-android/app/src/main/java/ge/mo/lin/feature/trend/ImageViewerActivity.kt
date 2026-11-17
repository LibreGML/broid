package ge.mo.lin.feature.trend

import android.Manifest
import android.content.pm.PackageManager
import android.os.Build
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.ImageView
import androidx.activity.result.contract.ActivityResultContracts
import androidx.core.content.ContextCompat
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.RecyclerView
import androidx.viewpager2.widget.ViewPager2
import com.google.android.material.bottomsheet.BottomSheetDialog
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.ui.ProgressiveFeedImages
import ge.mo.lin.common.ui.UgbSheets
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityImageViewerBinding
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.launch

/** Image-only viewer; actions keep the long-pressed image even if the page changes. */
class ImageViewerActivity : BaseActivity<ActivityImageViewerBinding>() {
    override val fitsSystemWindowInsets=false
    override val edgeToEdgeLightBars=false
    private val images by lazy {intent.getStringArrayExtra(EXTRA_URLS)?.toList().orEmpty()}
    private val origin by lazy {NetworkModule.sessions.snapshot().generation}
    private var busy=false
    private var actionSheet:BottomSheetDialog?=null
    private var pendingSave:String?=null
    private val storagePermission=registerForActivityResult(ActivityResultContracts.RequestPermission()){granted->
        val url=pendingSave;pendingSave=null
        if(granted&&url!=null)export(url,true)else if(url!=null)UgbTip.show(binding.root,"未保存，请允许相册存储权限")
    }
    override fun inflateBinding(inflater:LayoutInflater)=ActivityImageViewerBinding.inflate(inflater)
    override fun onCreate(savedInstanceState:Bundle?){
        super.onCreate(savedInstanceState)
        if(images.isEmpty()){finish();return}
        origin // Bind exports to the account that opened this viewer.
        ViewCompat.setOnApplyWindowInsetsListener(binding.root){_,insets->
            val bars=insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.statusBarSpace.layoutParams=binding.statusBarSpace.layoutParams.also {it.height=bars.top};insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.closeButton.setOnClickListener {finish()}
        binding.saveButton.setOnClickListener {
            val pos=binding.viewPager.currentItem.coerceIn(images.indices)
            val url=images.getOrNull(pos)?:return@setOnClickListener
            requestSave(url)
        }
        binding.viewPager.adapter=PagerAdapter(images,::showImageActions)
        val index=(savedInstanceState?.getInt("viewer_index")?:intent.getIntExtra(EXTRA_INDEX,0)).coerceIn(images.indices)
        binding.viewPager.registerOnPageChangeCallback(object:ViewPager2.OnPageChangeCallback(){
            override fun onPageSelected(position:Int){binding.pageIndicator.text=getString(R.string.viewer_page_fmt,position+1,images.size)}
        })
        binding.viewPager.setCurrentItem(index,false)
        binding.pageIndicator.text=getString(R.string.viewer_page_fmt,index+1,images.size)
        binding.pageIndicator.visibility=if(images.size>1)View.VISIBLE else View.GONE
    }
    private fun requestSave(url:String){
        if(Build.VERSION.SDK_INT<=28&&ContextCompat.checkSelfPermission(this,Manifest.permission.WRITE_EXTERNAL_STORAGE)!=PackageManager.PERMISSION_GRANTED){
            pendingSave=url;storagePermission.launch(Manifest.permission.WRITE_EXTERNAL_STORAGE)
        }else export(url,true)
    }
    private fun showImageActions(url:String){
        if(busy||isFinishing||actionSheet?.isShowing==true)return
        val sheet=UgbSheets.dialog(this)
        val panel=layoutInflater.inflate(R.layout.bottom_sheet_viewer_image,null)
        panel.findViewById<View>(R.id.viewerSaveImage).setOnClickListener {
            sheet.dismiss()
            requestSave(url)
        }
        panel.findViewById<View>(R.id.viewerShareImage).setOnClickListener {sheet.dismiss();export(url,false)}
        panel.findViewById<View>(R.id.viewerCancelActions).setOnClickListener {sheet.dismiss()}
        sheet.setContentView(panel);UgbSheets.padContentForNavigationBar(panel);UgbSheets.edgeToEdge(sheet)
        sheet.setOnDismissListener {if(actionSheet===sheet)actionSheet=null}
        actionSheet=sheet;sheet.show();UgbSheets.clearGestureReserve(sheet)
    }
    private fun export(url:String,save:Boolean){
        if(busy||NetworkModule.sessions.snapshot().generation!=origin)return
        busy=true
        UgbTip.show(binding.root,if(save)"正在保存图片…"else"正在准备转发…")
        lifecycleScope.launch {
            var prepared:ViewerImageActions.ImageFile?=null
            var shared=false
            try{
                prepared=ViewerImageActions.prepare(this@ImageViewerActivity,url)
                if(NetworkModule.sessions.snapshot().generation!=origin)return@launch
                if(save){
                    ViewerImageActions.saveToAlbum(this@ImageViewerActivity,prepared)
                    if(!isFinishing)UgbTip.show(binding.root,"已保存到相册")
                }else{
                    startActivity(android.content.Intent.createChooser(ViewerImageActions.shareIntent(this@ImageViewerActivity,prepared),"转发图片"))
                    shared=true // Receiver may read the granted cache file after the chooser opens.
                }
            }catch(e:CancellationException){throw e}
            catch(e:Exception){if(!isFinishing)UgbTip.show(binding.root,if(save)"保存失败，请稍后重试"else"转发失败，请稍后重试")}
            finally{if(!shared)prepared?.file?.delete();busy=false}
        }
    }
    override fun onSaveInstanceState(outState:Bundle){outState.putInt("viewer_index",binding.viewPager.currentItem);super.onSaveInstanceState(outState)}
    override fun onDestroy(){actionSheet?.dismiss();actionSheet=null;super.onDestroy()}
    private class PagerAdapter(private val items:List<String>,private val onLongPress:(String)->Unit):RecyclerView.Adapter<PagerAdapter.Holder>(){
        class Holder(view:View):RecyclerView.ViewHolder(view){val image:ImageView=view.findViewById(R.id.viewerImage)}
        override fun onCreateViewHolder(parent:ViewGroup,viewType:Int)=Holder(LayoutInflater.from(parent.context).inflate(R.layout.item_image_viewer,parent,false))
        override fun getItemCount()=items.size
        override fun onBindViewHolder(holder:Holder,position:Int){
            ProgressiveFeedImages.bind(
                holder.image,
                MediaUrl.resolve(items[position]),
                quality = ProgressiveFeedImages.Quality.FULL,
            ) { holder.image.setImageResource(R.drawable.icon_trend_pic) }
            holder.image.contentDescription="图片，右上角可保存，长按可保存或转发"
            holder.image.setOnLongClickListener {onLongPress(items[position]);true}
        }
        override fun onViewRecycled(holder:Holder){ProgressiveFeedImages.clear(holder.image);super.onViewRecycled(holder)}
    }
    companion object{
        const val EXTRA_URLS="urls"
        const val EXTRA_INDEX="index"
        const val EXTRA_LIKE_COUNT="like_count"
        const val EXTRA_COMMENT_COUNT="comment_count"
        // Existing callers stay compatible; counts no longer add viewer UI.
        @Suppress("UNUSED_PARAMETER")
        fun start(context:android.content.Context,urls:List<String>,index:Int,likeCount:Int=0,commentCount:Int=0){
            context.startActivity(android.content.Intent(context,ImageViewerActivity::class.java).putExtra(EXTRA_URLS,urls.toTypedArray()).putExtra(EXTRA_INDEX,index))
        }
    }
}
