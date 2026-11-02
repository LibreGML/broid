package ge.mo.lin.ui

import android.graphics.Bitmap
import android.graphics.Canvas
import android.view.ContextThemeWrapper
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.LinearLayout
import android.widget.TextView
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import ge.mo.lin.R
import ge.mo.lin.common.ui.FeedLoadingController
import ge.mo.lin.common.ui.SpringRefreshLayout
import ge.mo.lin.feature.login.OtpCodeInput
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class LoadingRecoveryTest {
    private fun ui(action: (android.content.Context) -> Unit) = InstrumentationRegistry.getInstrumentation().runOnMainSync {
        action(ContextThemeWrapper(InstrumentationRegistry.getInstrumentation().targetContext, R.style.Theme_Ugbandroid))
    }
    /** No global idle wait: the app has live acrylic/RTC frame callbacks. All waits are bounded. */
    private fun withLoginActivity(action: (ge.mo.lin.feature.login.LoginByPhoneActivity) -> Unit) {
        val instrumentation=InstrumentationRegistry.getInstrumentation()
        val context=instrumentation.targetContext
        // Enter through the exported launcher exactly as a user/ADB launch does.
        // OEMs reject test Activity starts while the target has no foreground window.
        val launch=instrumentation.uiAutomation.executeShellCommand("am start -W -n ge.mo.lin/.SplashActivity")
        android.os.ParcelFileDescriptor.AutoCloseInputStream(launch).use { it.readBytes() }
        var foreground=false
        val foregroundDeadline=android.os.SystemClock.uptimeMillis()+8000
        while(!foreground && android.os.SystemClock.uptimeMillis()<foregroundDeadline) {
            instrumentation.runOnMainSync {
                foreground=androidx.test.runner.lifecycle.ActivityLifecycleMonitorRegistry.getInstance()
                    .getActivitiesInStage(androidx.test.runner.lifecycle.Stage.RESUMED).any { it is ge.mo.lin.MainActivity }
            }
            if(!foreground) Thread.sleep(100)
        }
        assertTrue("Normal UGB launcher must reach foreground",foreground)
        instrumentation.runOnMainSync {
            context.startActivity(android.content.Intent(context,ge.mo.lin.feature.login.LoginByPhoneActivity::class.java)
                .addFlags(android.content.Intent.FLAG_ACTIVITY_NEW_TASK))
        }
        var activity:ge.mo.lin.feature.login.LoginByPhoneActivity?=null
        val deadline=android.os.SystemClock.uptimeMillis()+8000
        while(activity==null && android.os.SystemClock.uptimeMillis()<deadline) {
            instrumentation.runOnMainSync {
                activity=androidx.test.runner.lifecycle.ActivityLifecycleMonitorRegistry.getInstance()
                    .getActivitiesInStage(androidx.test.runner.lifecycle.Stage.RESUMED)
                    .filterIsInstance<ge.mo.lin.feature.login.LoginByPhoneActivity>().firstOrNull()
            }
            if(activity==null) Thread.sleep(100)
        }
        assertNotNull("Login Activity must become visible within bounded wait",activity)
        try { action(activity!!) } finally { instrumentation.runOnMainSync { activity!!.finish() } }
    }
    @Test fun codeStageInflationHasSixMeasuredVisibleCellsAndNativePasteDelete() = ui { context ->
        val page = LayoutInflater.from(context).inflate(R.layout.activity_login_by_phone, null)
        page.findViewById<View>(R.id.phoneContainer).visibility = View.GONE
        page.findViewById<View>(R.id.passwordSpacer).visibility = View.GONE
        val code = page.findViewById<OtpCodeInput>(R.id.codeInput)
        code.visibility = View.VISIBLE
        page.measure(View.MeasureSpec.makeMeasureSpec(1080, View.MeasureSpec.EXACTLY), View.MeasureSpec.makeMeasureSpec(2400, View.MeasureSpec.EXACTLY))
        page.layout(0,0,1080,2400)
        val row = code.getChildAt(1) as LinearLayout
        assertEquals(6,row.childCount)
        assertTrue(code.width > 0 && code.height > 0)
        repeat(6) { assertTrue(row.getChildAt(it).width > 0); assertTrue(row.getChildAt(it).height > 0) }
        code.text!!.replace(0,0,"123456")
        assertEquals("123456",code.text.toString())
        repeat(6) { assertEquals((it+1).toString(),(row.getChildAt(it) as TextView).text.toString()) }
        code.text!!.delete(5,6)
        assertEquals("12345",code.text.toString())
        assertEquals("",(row.getChildAt(5) as TextView).text.toString())
        val bitmap=Bitmap.createBitmap(code.width,code.height,Bitmap.Config.ARGB_8888)
        code.draw(Canvas(bitmap))
        assertTrue(bitmap.getPixel(row.getChildAt(0).width/2,code.height/2) != 0)
        bitmap.recycle()
    }
    @Test fun verificationFeedbackDoesNotTurnAllCellsGreenBeforeStagger() {
        val context=InstrumentationRegistry.getInstrumentation().targetContext
        val done=java.util.concurrent.CountDownLatch(1)
        var code:OtpCodeInput?=null
        withLoginActivity { activity ->
            InstrumentationRegistry.getInstrumentation().runOnMainSync {
                code=OtpCodeInput(activity)
                activity.addContentView(code,ViewGroup.LayoutParams(-1,180))
                code!!.text!!.replace(0,0,"123456")
                code!!.showVerified { done.countDown() }
                val row=code!!.getChildAt(1) as LinearLayout
                val last=row.getChildAt(5).background as android.graphics.drawable.GradientDrawable
                assertNotEquals(0xFFE8F8EF.toInt(),last.color!!.defaultColor)
            }
            assertTrue("Verified animation must finish once",done.await(3,java.util.concurrent.TimeUnit.SECONDS))
            InstrumentationRegistry.getInstrumentation().runOnMainSync {
                val row=code!!.getChildAt(1) as LinearLayout
                repeat(6) { assertEquals(0xFFE8F8EF.toInt(),(row.getChildAt(it).background as android.graphics.drawable.GradientDrawable).color!!.defaultColor) }
            }
        }
    }
    @Test fun realSmsRequestDisplaysCodeStageWithoutReplacingExistingSession() {
        val context=InstrumentationRegistry.getInstrumentation().targetContext
        val before=ge.mo.lin.common.network.NetworkModule.sessions.snapshot().generation
        withLoginActivity { activity ->
            InstrumentationRegistry.getInstrumentation().runOnMainSync {
                assertTrue(activity.window.attributes.flags and android.view.WindowManager.LayoutParams.FLAG_SECURE != 0)
                val button=activity.findViewById<View>(R.id.loginButton)
                assertTrue(button.isEnabled)
                button.performClick()
            }
            var visible=false
            val deadline=android.os.SystemClock.uptimeMillis()+8000
            while(!visible && android.os.SystemClock.uptimeMillis()<deadline) {
                InstrumentationRegistry.getInstrumentation().runOnMainSync {
                    val code=activity.findViewById<OtpCodeInput>(R.id.codeInput)
                    visible=code.isShown && code.width>0 && code.height>0
                    if(visible) {
                        val row=code.getChildAt(1) as LinearLayout
                        repeat(6) { assertTrue(row.getChildAt(it).isShown); assertTrue(row.getChildAt(it).width>0) }
                    }
                }
                if(!visible) Thread.sleep(100)
            }
            assertTrue("Successful SMS response must reveal six visible cells",visible)
        }
        assertEquals(before,ge.mo.lin.common.network.NetworkModule.sessions.snapshot().generation)
    }
    @Test fun homepageRoomCardRetainsMeasuredHeightWithoutSkeleton() = ui { context ->
        val parent=RecyclerView(context).apply { layoutManager = androidx.recyclerview.widget.GridLayoutManager(context,2) }
        val card=LayoutInflater.from(context).inflate(R.layout.item_party_room,parent,false)
        card.measure(View.MeasureSpec.makeMeasureSpec(500,View.MeasureSpec.EXACTLY),View.MeasureSpec.makeMeasureSpec(0,View.MeasureSpec.UNSPECIFIED))
        assertTrue("Home grid cards need nonzero height", card.measuredHeight > 100)
    }
    @Test fun emptySkeletonReservesRowsAndReleasesHeightWhenReady() = ui { context ->
        val list=RecyclerView(context)
        list.layoutManager=LinearLayoutManager(context)
        list.minimumHeight=17
        val controller=FeedLoadingController(list,R.layout.item_conversation)
        controller.setLoading(true)
        assertTrue(list.minimumHeight > 17)
        list.adapter=object:RecyclerView.Adapter<RecyclerView.ViewHolder>() {
            override fun getItemCount()=1
            override fun onCreateViewHolder(parent:ViewGroup,type:Int)=object:RecyclerView.ViewHolder(TextView(context).apply { text="loaded"; layoutParams=RecyclerView.LayoutParams(-1,100) }){}
            override fun onBindViewHolder(holder:RecyclerView.ViewHolder,position:Int) = Unit
        }
        list.measure(View.MeasureSpec.makeMeasureSpec(1080,View.MeasureSpec.EXACTLY),View.MeasureSpec.makeMeasureSpec(800,View.MeasureSpec.EXACTLY)); list.layout(0,0,1080,800)
        controller.ready(listOf("one")); controller.setLoading(true); controller.ready(listOf("one"))
        assertEquals(1f,list.getChildAt(0).alpha,0f)
        assertEquals(0f,list.getChildAt(0).translationY,0f)
        assertEquals(17,list.minimumHeight)
        controller.dispose()
    }
    @Test fun chatBubbleMotionKeepsPendingStatusStationary() = ui { context ->
        val row = LayoutInflater.from(context).inflate(R.layout.item_chat_message_mine, null) as ViewGroup
        listOf(R.id.gomokuInviteCard,R.id.flashInviteCard,R.id.giftCard,R.id.voiceBubble,R.id.messageImage)
            .forEach { row.findViewById<View>(it).visibility = View.GONE }
        val bubble = row.findViewById<TextView>(R.id.messageText).apply { text = "pending" }
        val status = row.findViewById<TextView>(R.id.readStatus).apply {
            visibility = View.VISIBLE; text = ""
            setCompoundDrawablesRelativeWithIntrinsicBounds(0,0,R.drawable.ic_chat_sending_clock,0)
        }
        row.measure(View.MeasureSpec.makeMeasureSpec(1080,View.MeasureSpec.EXACTLY),View.MeasureSpec.makeMeasureSpec(0,View.MeasureSpec.UNSPECIFIED))
        row.layout(0,0,1080,row.measuredHeight)
        val before = android.graphics.Rect()
        status.getDrawingRect(before); row.offsetDescendantRectToMyCoords(status,before)
        assertTrue(status.height >= status.compoundDrawablesRelative[2].intrinsicHeight + status.paddingTop + status.paddingBottom)
        assertTrue(before.bottom <= row.height - row.paddingBottom)
        ge.mo.lin.common.ui.UgbMotion.enterChatBubble(bubble)
        val after = android.graphics.Rect()
        status.getDrawingRect(after); row.offsetDescendantRectToMyCoords(status,after)
        assertEquals(before,after)
        assertEquals(1f,row.alpha,0f); assertEquals(0f,row.translationY,0f)
        assertEquals(1f,status.alpha,0f); assertEquals(0f,status.translationY,0f)
        bubble.animate().cancel(); bubble.alpha=1f; bubble.translationY=0f
    }
    @Test fun composerSurfacesLeaveTheSharedAcrylicVisible() = ui { context ->
        val page = LayoutInflater.from(context).inflate(R.layout.activity_chat, null)
        assertEquals("Extended upper-corner outline must not cast a rectangular shadow into the panel",0f,page.findViewById<View>(R.id.bottomChrome).elevation,0f)
        for(id in listOf(R.drawable.bg_composer_field,R.drawable.bg_composer_surface)) {
            val drawable = androidx.core.content.ContextCompat.getDrawable(context,id)!!
            for(state in arrayOf(intArrayOf(),intArrayOf(android.R.attr.state_focused))) {
                drawable.state = state
                val bitmap = Bitmap.createBitmap(160,160,Bitmap.Config.ARGB_8888)
                drawable.setBounds(0,0,160,160); drawable.draw(Canvas(bitmap))
                assertEquals("Composer background must not add an opaque central plate",0,android.graphics.Color.alpha(bitmap.getPixel(80,80)))
                bitmap.recycle()
            }
        }
    }
    @Test fun outgoingFooterStaysBelowBubbleWithoutCoveringContent() = ui { context ->
        val samples = listOf("?", "想买就买细看", "😀😁", "第一行\n第二行",
            "Long message with wrapping and averylongunbrokenword01234567890123456789", "مرحبا بالعالم")
        for (width in listOf(360, 700, 1080)) for (size in listOf(16f, 23f)) for (sample in samples) {
            val row = LayoutInflater.from(context).inflate(R.layout.item_chat_message_mine, null)
            listOf(R.id.gomokuInviteCard,R.id.flashInviteCard,R.id.giftCard,R.id.voiceBubble,R.id.messageImage)
                .forEach { row.findViewById<View>(it).visibility = View.GONE }
            val bubble = row.findViewById<ge.mo.lin.common.ui.OutgoingMessageLayout>(R.id.outgoingBubble)
            val text = row.findViewById<TextView>(R.id.messageText).apply { this.text = sample; textSize = size }
            val footer = row.findViewById<TextView>(R.id.readStatus).apply {
                visibility = View.VISIBLE; this.text = ""
                setCompoundDrawablesRelativeWithIntrinsicBounds(0, 0, R.drawable.ic_chat_delivered_checks, 0)
            }
            val rowWidth = width + (144 * context.resources.displayMetrics.density).toInt()
            row.measure(View.MeasureSpec.makeMeasureSpec(rowWidth, View.MeasureSpec.EXACTLY),
                View.MeasureSpec.makeMeasureSpec(0, View.MeasureSpec.UNSPECIFIED))
            row.layout(0, 0, row.measuredWidth, row.measuredHeight)
            assertNotSame(bubble,footer.parent)
            val surface = android.graphics.Rect(); bubble.getDrawingRect(surface)
            (row as ViewGroup).offsetDescendantRectToMyCoords(bubble,surface)
            val status = android.graphics.Rect(); footer.getDrawingRect(status)
            row.offsetDescendantRectToMyCoords(footer,status)
            assertTrue("Status overlaps bubble: $sample/$width/$size", status.top >= surface.bottom)
            assertTrue(status.bottom <= row.height - row.paddingBottom)
            assertTrue(status.left >= 0 && status.right <= row.width)
            assertEquals("",footer.text.toString())
            assertTrue(text.bottom <= bubble.height)
        }
    }
    @Test fun focusPreviewPreservesBubbleTransparencyWithoutWhiteBacking() = ui { context ->
        for ((width, height) in listOf(300 to 120, 700 to 200, 900 to 360)) {
            val source = android.widget.FrameLayout(context).apply {
                background = ge.mo.lin.common.ui.OutgoingBubbleDrawable(context)
            }
            source.measure(View.MeasureSpec.makeMeasureSpec(width, View.MeasureSpec.EXACTLY),
                View.MeasureSpec.makeMeasureSpec(height, View.MeasureSpec.EXACTLY))
            source.layout(0, 0, width, height)
            val original = Bitmap.createBitmap(width, height, Bitmap.Config.ARGB_8888)
            source.draw(Canvas(original))
            val preview = android.widget.ImageView(context).apply {
                scaleType = android.widget.ImageView.ScaleType.FIT_XY
                setBackgroundColor(android.graphics.Color.WHITE)
                clipToOutline = true
            }
            ge.mo.lin.common.widget.FocusContextMenu.preparePreview(preview, source)
            preview.setImageBitmap(original)
            preview.measure(View.MeasureSpec.makeMeasureSpec(width, View.MeasureSpec.EXACTLY),
                View.MeasureSpec.makeMeasureSpec(height, View.MeasureSpec.EXACTLY))
            preview.layout(0, 0, width, height)
            val rendered = Bitmap.createBitmap(width, height, Bitmap.Config.ARGB_8888)
            preview.draw(Canvas(rendered))
            val expected = IntArray(width * height); val actual = IntArray(width * height)
            original.getPixels(expected, 0, width, 0, 0, width, height)
            rendered.getPixels(actual, 0, width, 0, 0, width, height)
            assertTrue(expected.any { android.graphics.Color.alpha(it) == 0 })
            expected.indices.filter { android.graphics.Color.alpha(expected[it]) == 0 }.forEach {
                assertEquals("Transparent bubble edge gained a backing pixel at $it", 0, android.graphics.Color.alpha(actual[it]))
            }
            assertEquals(original.getPixel(width / 2, height / 2), rendered.getPixel(width / 2, height / 2))
            assertFalse(preview.clipToOutline)
            original.recycle(); rendered.recycle()
        }
    }
    @Test fun refreshCompletesImmediatelyAndNeverDisplacesPage() = ui { context ->
        val refresh=SpringRefreshLayout(context)
        val content=View(context); refresh.addView(content)
        refresh.isRefreshing=true
        assertTrue(refresh.isRefreshing)
        refresh.finishRefresh()
        assertFalse(refresh.isRefreshing)
        assertEquals(0f,content.translationY,0f)
        refresh.isRefreshing=true; refresh.finishRefresh(false)
        assertFalse(refresh.isRefreshing)
    }
}
