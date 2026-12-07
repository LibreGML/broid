package ge.mo.lin.ui

import android.os.Bundle
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import ge.mo.lin.LiveTestEnv
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.TrendCommentRequest
import ge.mo.lin.common.network.TrendPublishRequest
import kotlinx.coroutines.runBlocking
import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File

/** Temporary own-account content only. Real API flags, identity and recording publication. */
@RunWith(AndroidJUnit4::class)
class TrendCommentIdentityLiveTest {
    @Test fun avatarTombstoneAndVoice() = runBlocking {
        LiveTestEnv.requireStagingBase()
        val instrument=InstrumentationRegistry.getInstrumentation()
        val file=File(instrument.targetContext.cacheDir,"comment-identity-fixture.json")
        val api=NetworkModule.api
        val phase=requireNotNull(InstrumentationRegistry.getArguments().getString("commentIdentityPhase"))
        fun evidence(info:JSONObject){instrument.sendStatus(0,Bundle().apply {putString("ugbEvidence",info.toString())})}
        when(phase){
            "prepare"->{
                check(!file.exists()){"Previous fixture needs cleanup"}
                val post=api.publishTrend(TrendPublishRequest("security-smoke-comment-identity · 头像与删除样式验证，完成后删除")).data
                val info=JSONObject().put("postId",post.id);file.writeText(info.toString())
                val literal=api.commentTrend(post.id,TrendCommentRequest("该评论已删除")).data
                val root=api.commentTrend(post.id,TrendCommentRequest("temporary root")).data
                val reply=api.commentTrend(post.id,TrendCommentRequest("reply preserved",root.id)).data
                info.put("literalId",literal.id).put("rootId",root.id).put("replyId",reply.id);file.writeText(info.toString())
                api.deleteTrendComment(post.id,root.id)
                val detail=api.trendDetail(post.id).data
                val profile=api.userProfile(requireNotNull(NetworkModule.sessions.userId))
                assertFalse(profile.avatarUrl.isNullOrBlank())
                assertEquals(profile.avatarUrl,detail.trend.avatarUrl)
                assertEquals(3,detail.comments.size)
                assertTrue(detail.comments.all {it.avatarUrl==profile.avatarUrl})
                assertFalse(detail.comments.single {it.id==literal.id}.deleted)
                assertTrue(detail.comments.single {it.id==root.id}.deleted)
                info.put("avatarMatchesProfile",true);evidence(info)
            }
            "sent"->{
                val info=JSONObject(file.readText());val detail=api.trendDetail(info.getString("postId")).data
                val voice=detail.comments.single {it.media?.type=="AUDIO"}
                assertTrue(requireNotNull(voice.media).durationSeconds in 1..60)
                assertEquals("",voice.text);assertEquals(3,detail.trend.commentsCount)
                assertEquals(detail.trend.avatarUrl,voice.avatarUrl)
                info.put("voiceId",voice.id);file.writeText(info.toString());evidence(info)
            }
            "cleanup"->{
                val info=JSONObject(file.readText());val id=info.getString("postId")
                api.trendDetail(id).data.comments.filterNot {it.deleted}.forEach {api.deleteTrendComment(id,it.id)}
                assertTrue(api.trendDetail(id).data.comments.isEmpty())
                api.deleteTrend(id);assertTrue(file.delete())
            }
            else->error("Explicit phase required")
        }
    }
}
