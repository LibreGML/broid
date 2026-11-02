package ge.mo.lin.common.security

import ge.mo.lin.BuildConfig
import okhttp3.CertificatePinner
import okhttp3.ConnectionSpec
import okhttp3.OkHttpClient
import okio.ByteString.Companion.decodeBase64

internal data class TlsPinSettings(
    val enforce: Boolean,
    val active: String,
    val backup: String,
    val rotationValidated: Boolean,
) {
    fun validate() {
        fun valid(value: String): Boolean = value.decodeBase64()?.let { it.size == 32 && it.base64() == value } ?: false
        require((active.isEmpty() || valid(active)) && (backup.isEmpty() || valid(backup))) {
            "TLS pins must be canonical Base64 SHA-256 SPKI digests"
        }
        require(!enforce || (valid(active) && valid(backup) && active != backup && rotationValidated)) {
            "TLS enforcement requires distinct valid active/backup keys and verified rotation"
        }
    }
}

/** Platform trust and hostname checks stay intact; never use a custom trust-all manager. */
object TlsPolicy {
    internal const val PIN_HOST = "minip.jsxzygb.com"

    internal fun pinner(settings: TlsPinSettings, debuggable: Boolean): CertificatePinner {
        settings.validate()
        // NSC debug-overrides trusts user CAs and bypasses its pins for those chains.
        // Match that debug-only inspection mode; non-debug variants enforce both layers.
        if (!settings.enforce || debuggable) return CertificatePinner.DEFAULT
        return CertificatePinner.Builder()
            .add(PIN_HOST, "sha256/${settings.active}", "sha256/${settings.backup}")
            .build()
    }

    fun configure(builder: OkHttpClient.Builder): OkHttpClient.Builder = builder
        .connectionSpecs(listOf(ConnectionSpec.MODERN_TLS))
        .certificatePinner(
        pinner(
            TlsPinSettings(
                BuildConfig.UGB_TLS_PIN_ENFORCE,
                BuildConfig.UGB_TLS_PIN_ACTIVE,
                BuildConfig.UGB_TLS_PIN_BACKUP,
                BuildConfig.UGB_TLS_PIN_ROTATION_VALIDATED,
            ),
            BuildConfig.DEBUG,
        ),
    )
}
