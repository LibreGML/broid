package ge.mo.lin.common.security

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Base64
import java.security.KeyStore
import javax.crypto.KeyGenerator
import javax.crypto.Mac
import javax.crypto.SecretKey

/** Android Keystore–backed HMAC key material for MMKV cryptKey. */
object SecureStoreKey {
    private const val ALIAS = "ugb_mmkv_hmac_v1"
    private const val ANDROID_KEYSTORE = "AndroidKeyStore"

    fun mmkvCryptKey(context: Context): String {
        val key = getOrCreateHmacKey()
        val mac = Mac.getInstance("HmacSHA256")
        mac.init(key)
        // Stable per-install derived key (not the raw Keystore key bytes).
        val material = mac.doFinal(("ugb:" + context.packageName).toByteArray(Charsets.UTF_8))
        return Base64.encodeToString(material, Base64.NO_WRAP)
    }

    private fun getOrCreateHmacKey(): SecretKey {
        val ks = KeyStore.getInstance(ANDROID_KEYSTORE).apply { load(null) }
        (ks.getEntry(ALIAS, null) as? KeyStore.SecretKeyEntry)?.secretKey?.let { return it }
        val gen = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_HMAC_SHA256, ANDROID_KEYSTORE)
        gen.init(
            KeyGenParameterSpec.Builder(ALIAS, KeyProperties.PURPOSE_SIGN or KeyProperties.PURPOSE_VERIFY)
                .setDigests(KeyProperties.DIGEST_SHA256)
                .build(),
        )
        return gen.generateKey()
    }
}
