package ge.mo.lin.common.location

import android.Manifest
import android.annotation.SuppressLint
import android.content.Context
import android.content.pm.PackageManager
import android.location.Address
import android.location.Geocoder
import android.location.Location
import android.location.LocationListener
import android.location.LocationManager
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import androidx.core.content.ContextCompat
import java.util.Locale
import kotlin.coroutines.resume
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull

/** One-shot GPS / network location via system LocationManager (no GMS). */
object LocationHelper {
    data class Fix(val latitude: Double, val longitude: Double)

    fun hasPermission(context: Context): Boolean {
        val fine = ContextCompat.checkSelfPermission(context, Manifest.permission.ACCESS_FINE_LOCATION)
        val coarse = ContextCompat.checkSelfPermission(context, Manifest.permission.ACCESS_COARSE_LOCATION)
        return fine == PackageManager.PERMISSION_GRANTED || coarse == PackageManager.PERMISSION_GRANTED
    }

    @SuppressLint("MissingPermission")
    suspend fun currentFix(context: Context, timeoutMs: Long = 12_000L): Fix? {
        if (!hasPermission(context)) return null
        val manager = context.getSystemService(Context.LOCATION_SERVICE) as? LocationManager ?: return null
        val last = bestLastKnown(manager)
        if (last != null && System.currentTimeMillis() - last.time < 3 * 60_000L) {
            return Fix(last.latitude, last.longitude)
        }
        return suspendCancellableCoroutine { cont ->
            val handler = Handler(Looper.getMainLooper())
            var finished = false
            fun complete(fix: Fix?) {
                if (finished) return
                finished = true
                handler.removeCallbacksAndMessages(null)
                if (cont.isActive) cont.resume(fix)
            }
            val listener = object : LocationListener {
                override fun onLocationChanged(location: Location) {
                    manager.removeUpdates(this)
                    complete(Fix(location.latitude, location.longitude))
                }

                @Deprecated("Deprecated in Java")
                override fun onStatusChanged(provider: String?, status: Int, extras: Bundle?) = Unit
                override fun onProviderEnabled(provider: String) = Unit
                override fun onProviderDisabled(provider: String) = Unit
            }
            val providers = buildList {
                if (manager.isProviderEnabled(LocationManager.GPS_PROVIDER)) add(LocationManager.GPS_PROVIDER)
                if (manager.isProviderEnabled(LocationManager.NETWORK_PROVIDER)) add(LocationManager.NETWORK_PROVIDER)
                if (manager.isProviderEnabled(LocationManager.PASSIVE_PROVIDER)) add(LocationManager.PASSIVE_PROVIDER)
            }
            if (providers.isEmpty()) {
                complete(last?.let { Fix(it.latitude, it.longitude) })
                return@suspendCancellableCoroutine
            }
            try {
                providers.forEach { provider ->
                    manager.requestLocationUpdates(provider, 0L, 0f, listener, Looper.getMainLooper())
                }
            } catch (_: SecurityException) {
                complete(null)
                return@suspendCancellableCoroutine
            }
            handler.postDelayed({
                manager.removeUpdates(listener)
                complete(last?.let { Fix(it.latitude, it.longitude) })
            }, timeoutMs)
            cont.invokeOnCancellation {
                finished = true
                handler.removeCallbacksAndMessages(null)
                manager.removeUpdates(listener)
            }
        }
    }

    @SuppressLint("MissingPermission")
    private fun bestLastKnown(manager: LocationManager): Location? {
        val candidates = listOfNotNull(
            runCatching { manager.getLastKnownLocation(LocationManager.GPS_PROVIDER) }.getOrNull(),
            runCatching { manager.getLastKnownLocation(LocationManager.NETWORK_PROVIDER) }.getOrNull(),
            runCatching { manager.getLastKnownLocation(LocationManager.PASSIVE_PROVIDER) }.getOrNull(),
        )
        return candidates.maxByOrNull { it.time }
    }

    /** Local reverse-geocode fallback when server map quota / key is unavailable. */
    suspend fun reverseCity(context: Context, latitude: Double, longitude: Double): String? {
        if (!Geocoder.isPresent()) return null
        val geocoder = Geocoder(context, Locale.CHINA)
        val addresses = if (Build.VERSION.SDK_INT >= 33) {
            // API 33+ 回调有三路（成功 / onError / 超时）：GeocodeCompletion 保证只结束一次，
            // 否则 Geocoder 出错时协程永不恢复，调用方会一直停在「正在定位」。
            withTimeoutOrNull(REVERSE_GEOCODE_TIMEOUT_MS) {
                val completion = GeocodeCompletion()
                suspendCancellableCoroutine { cont ->
                    val listener = object : Geocoder.GeocodeListener {
                        override fun onGeocode(addresses: MutableList<Address>) {
                            if (completion.complete() && cont.isActive) cont.resume(addresses)
                        }

                        override fun onError(errorMessage: String?) {
                            // 失败也要恢复：调用方据此回落到服务端城市名。
                            if (completion.complete() && cont.isActive) cont.resume(emptyList())
                        }
                    }
                    runCatching { geocoder.getFromLocation(latitude, longitude, 1, listener) }
                        .onFailure {
                            if (completion.complete() && cont.isActive) cont.resume(emptyList())
                        }
                }
            } ?: emptyList()
        } else {
            withContext(Dispatchers.IO) {
                runCatching {
                    @Suppress("DEPRECATION")
                    geocoder.getFromLocation(latitude, longitude, 1).orEmpty()
                }.getOrDefault(emptyList())
            }
        }
        return cityFromAddress(addresses.firstOrNull())
    }

    /** 地理编码超时：语义定位失败时不要无限等待，回落到服务端城市名。 */
    private const val REVERSE_GEOCODE_TIMEOUT_MS = 3_000L

    private fun cityFromAddress(addr: Address?): String? {
        if (addr == null) return null
        val raw = addr.locality?.takeIf { it.isNotBlank() }
            ?: addr.subAdminArea?.takeIf { it.isNotBlank() }
            ?: addr.adminArea?.takeIf { it.isNotBlank() }
            ?: return null
        return normalizeCity(raw)
    }

    /**
     * Best-effort last fix. [maxAgeMs] <= 0 keeps any age; publish uses a bound
     * so stale coordinates do not stamp the wrong city.
     */
    @SuppressLint("MissingPermission")
    fun lastKnownFix(context: Context, maxAgeMs: Long = 0L): Fix? {
        if (!hasPermission(context)) return null
        val manager = context.getSystemService(Context.LOCATION_SERVICE) as? LocationManager ?: return null
        val loc = bestLastKnown(manager) ?: return null
        if (maxAgeMs > 0L && System.currentTimeMillis() - loc.time > maxAgeMs) return null
        return Fix(loc.latitude, loc.longitude)
    }

    fun normalizeCity(city: String): String {
        var value = city.trim()
        listOf("特别行政区", "壮族自治区", "回族自治区", "维吾尔自治区", "自治区", "市", "地区", "盟").forEach { suffix ->
            if (value.endsWith(suffix) && value.length > suffix.length) {
                value = value.removeSuffix(suffix)
            }
        }
        return value
    }
}
