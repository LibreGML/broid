package ge.mo.lin.common.network

import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.Assert.*
import org.junit.Test
import java.io.IOException

class ApiOriginGuardTest {
    @Test fun foreignTargetsNeverReceiveApiRequestsOrBodies() {
        MockWebServer().use { origin -> MockWebServer().use { external ->
            origin.start(); external.start()
            origin.enqueue(MockResponse().setResponseCode(307).setHeader("Location", external.url("/collect")))
            val client = OkHttpClient.Builder().addNetworkInterceptor(ApiOriginGuard(origin.url("/ugb-api/").toString())).build()
            val request = Request.Builder().url(origin.url("/ugb-api/login")).header("Authorization","Bearer isolated-test").build()
            assertThrows(IOException::class.java) { client.newCall(request).execute().close() }
            val foreignPost = Request.Builder().url(external.url("/collect"))
                .header("Authorization","Bearer isolated-test").post("private test payload".toRequestBody()).build()
            assertThrows(IOException::class.java) { client.newCall(foreignPost).execute().close() }
            assertEquals(1,origin.requestCount); assertEquals(0,external.requestCount)
        } }
    }
    @Test fun sameHostOtherApplicationIsNotAnApiCredentialTarget() {
        MockWebServer().use { server ->
            server.start(); server.enqueue(MockResponse().setResponseCode(302).setHeader("Location",server.url("/other-app")))
            val client = OkHttpClient.Builder().addNetworkInterceptor(ApiOriginGuard(server.url("/ugb-api/").toString())).build()
            assertThrows(IOException::class.java) { client.newCall(Request.Builder().url(server.url("/ugb-api/me")).build()).execute().close() }
            assertEquals(1,server.requestCount)
        }
    }
    @Test fun canonicalRedirectInsideTheApiStillWorks() {
        MockWebServer().use { server ->
            server.start(); server.enqueue(MockResponse().setResponseCode(302).setHeader("Location",server.url("/ugb-api/me/")))
            server.enqueue(MockResponse().setBody("normal response"))
            val client = OkHttpClient.Builder().addNetworkInterceptor(ApiOriginGuard(server.url("/ugb-api/").toString())).build()
            client.newCall(Request.Builder().url(server.url("/ugb-api/me")).build()).execute().use { assertEquals("normal response",it.body!!.string()) }
            assertEquals(2,server.requestCount)
        }
    }
    @Test fun encodedSeparatorsCannotEscapeTheProxyPrefix() {
        MockWebServer().use { server ->
            server.start()
            val client = OkHttpClient.Builder().addNetworkInterceptor(ApiOriginGuard(server.url("/ugb-api/").toString())).build()
            for (path in listOf("/ugb-api/%2f..%2fother-app", "/ugb-api/%5c..%5cother-app", "/ugb-api/%00")) {
                val target = server.url("/").newBuilder().encodedPath(path).build()
                assertThrows(IOException::class.java) { client.newCall(Request.Builder().url(target).build()).execute().close() }
            }
            assertEquals(0,server.requestCount)
        }
    }
}
