package ge.mo.lin.ui

import android.os.Bundle
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import ge.mo.lin.LiveTestEnv
import ge.mo.lin.common.network.NetworkModule
import kotlinx.coroutines.runBlocking
import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File

/** Read-only acceptance around a human-visible edit of an existing controlled smoke message. */
@RunWith(AndroidJUnit4::class)
class ChatEditLiveHistoryTest {
    @Test fun existingControlledMessageKeepsIdentityAfterEditing() = runBlocking {
        LiveTestEnv.requireStagingBase()
        val args = InstrumentationRegistry.getArguments()
        val peerName = requireNotNull(args.getString("editTestPeerName")) { "explicit controlled peer required" }
        val phase = requireNotNull(args.getString("editTestPhase"))
        val api = NetworkModule.api
        val conv = requireNotNull(api.conversations().data.items.singleOrNull { it.otherNickname == peerName }) { "controlled peer not found" }
        val messages = api.chatMessages(conv.conversationId).data.items
        val cache = File(InstrumentationRegistry.getInstrumentation().targetContext.cacheDir, "chat-edit-acceptance.json")
        if (phase == "before") {
            val message = requireNotNull(messages.lastOrNull { it.senderId == NetworkModule.sessions.userId && it.type == "TEXT" && it.content.startsWith("security-smoke") }) { "controlled smoke text absent" }
            val before = JSONObject().put("id",message.id).put("conversationId",conv.conversationId)
                .put("content",message.content).put("createdAt",message.createdAt).put("clientId",message.clientMessageId)
                .put("externalId",message.externalMessageId).put("ids",messages.joinToString(",") { it.id })
            cache.writeText(before.toString())
            InstrumentationRegistry.getInstrumentation().sendStatus(0, Bundle().apply {
                putString("ugbEvidence",JSONObject().put("messageId",message.id).put("conversationId",conv.conversationId).put("messageCount",messages.size).toString())
            })
        } else {
            assertEquals("after",phase)
            val before = JSONObject(cache.readText())
            val message = messages.single { it.id == before.getString("id") }
            assertEquals(before.getString("content") + "-edited", message.content)
            assertEquals(before.getString("ids"),messages.joinToString(",") { it.id })
            assertEquals(before.getString("createdAt"),message.createdAt)
            assertEquals(before.getString("clientId"),message.clientMessageId)
            assertEquals(before.getString("externalId"),message.externalMessageId)
            val content = JSONObject(message.contentJson)
            assertTrue(content.getLong("editedRevision") > 0)
            assertTrue(content.getString("editedAt").isNotBlank())
            assertEquals(message.content, content.getString("text"))
            assertTrue(cache.delete())
        }
    }
}
