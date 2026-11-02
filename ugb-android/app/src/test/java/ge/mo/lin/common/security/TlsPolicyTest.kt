package ge.mo.lin.common.security

import okhttp3.CertificatePinner
import okhttp3.ConnectionSpec
import okhttp3.Dns
import okhttp3.OkHttpClient
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okhttp3.tls.HandshakeCertificates
import okhttp3.tls.HeldCertificate
import org.junit.Assert.assertEquals
import org.junit.Assert.assertSame
import org.junit.Assert.assertThrows
import org.junit.Test
import java.net.InetAddress
import java.util.concurrent.TimeUnit
import javax.net.ssl.SSLPeerUnverifiedException

/** All private test keys live only in JVM memory; no production rotation evidence. */
class TlsPolicyTest {
    private val active = certificate()
    private val backup = certificate()
    private val third = certificate()

    private fun certificate() = HeldCertificate.Builder()
        .commonName("UGB isolated TLS test")
        .addSubjectAlternativeName(TlsPolicy.PIN_HOST)
        .addSubjectAlternativeName("media.example.test")
        .build()

    private fun digest(cert: HeldCertificate) = CertificatePinner.pin(cert.certificate).removePrefix("sha256/")

    private fun settings() = TlsPinSettings(true, digest(active), digest(backup), true)

    private fun client(debuggable: Boolean = false): OkHttpClient {
        // Trust all THREE test certificates: third-key rejection must come from
        // the real pinner, not an untrusted CA or a failed hostname check.
        val trusted = HandshakeCertificates.Builder()
            .addTrustedCertificate(active.certificate)
            .addTrustedCertificate(backup.certificate)
            .addTrustedCertificate(third.certificate)
            .build()
        return TlsPolicy.configure(OkHttpClient.Builder())
            .sslSocketFactory(trusted.sslSocketFactory(), trusted.trustManager)
            .certificatePinner(TlsPolicy.pinner(settings(), debuggable))
            .dns(object : Dns {
                override fun lookup(hostname: String): List<InetAddress> = listOf(InetAddress.getByName("127.0.0.1"))
            })
            .connectTimeout(2, TimeUnit.SECONDS)
            .readTimeout(2, TimeUnit.SECONDS)
            .build()
    }

    private fun request(cert: HeldCertificate, client: OkHttpClient, host: String = TlsPolicy.PIN_HOST): String {
        val server = MockWebServer()
        val handshake = HandshakeCertificates.Builder().heldCertificate(cert).build()
        server.useHttps(handshake.sslSocketFactory(), false)
        server.enqueue(MockResponse().setBody("tls-ok"))
        server.start()
        try {
            val url = server.url("/api/test").newBuilder().host(host).build()
            return client.newCall(okhttp3.Request.Builder().url(url).build()).execute().use {
                it.body!!.string()
            }
        } finally {
            server.shutdown()
        }
    }

    @Test
    fun bothActiveAndIndependentBackupWorkAcrossRealTlsHandshakes() {
        val client = client()
        assertEquals("tls-ok", request(active, client))
        assertEquals("tls-ok", request(backup, client))
        assertEquals("tls-ok", request(active, client)) // rollback to original key
    }

    @Test
    fun otherwiseTrustedThirdKeyIsRejectedForExactApiHost() {
        val error = assertThrows(SSLPeerUnverifiedException::class.java) { request(third, client()) }
        org.junit.Assert.assertTrue(error.message.orEmpty().contains("Certificate pinning failure"))
    }

    @Test
    fun otherHostIsNotPinned() {
        assertEquals("tls-ok", request(third, client(), "media.example.test"))
    }

    @Test
    fun debugInspectionModeDisablesOkHttpPinsWhileNonDebugKeepsThem() {
        assertSame(CertificatePinner.DEFAULT, TlsPolicy.pinner(settings(), debuggable = true))
        assertEquals("tls-ok", request(third, client(debuggable = true)))
        assertThrows(SSLPeerUnverifiedException::class.java) { request(third, client(debuggable = false)) }
    }

    @Test
    fun invalidConfigurationCannotEnableEvenInDebug() {
        val invalid = listOf(
            settings().copy(active = ""),
            settings().copy(backup = ""),
            settings().copy(backup = digest(active)),
            settings().copy(rotationValidated = false),
            settings().copy(active = "sha256/${digest(active)}"),
            settings().copy(active = "not-a-digest"),
        )
        for (config in invalid) {
            for (debug in listOf(false, true)) {
                assertThrows(IllegalArgumentException::class.java) { TlsPolicy.pinner(config, debug) }
            }
        }
    }

    @Test
    fun disabledEmptyConfigDoesNotInstallPins() {
        assertSame(CertificatePinner.DEFAULT, TlsPolicy.pinner(TlsPinSettings(false, "", "", false), false))
    }

    @Test
    fun sharedPolicyHasNoCleartextOrLegacyTlsFallback() {
        assertEquals(listOf(ConnectionSpec.MODERN_TLS), TlsPolicy.configure(OkHttpClient.Builder()).build().connectionSpecs)
    }

    @Test
    fun unpinnedHostStillRequiresValidCertificateHostname() {
        assertThrows(SSLPeerUnverifiedException::class.java) { request(third, client(), "wrong.example.test") }
    }
}
