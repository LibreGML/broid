package ge.mo.lin.common.location

import android.content.Context
import kotlin.math.atan2
import kotlin.math.cos
import kotlin.math.sin
import kotlin.math.sqrt
import kotlinx.coroutines.withTimeoutOrNull

/**
 * Publish-time region resolve. Prefer local Geocoder / offline approx.
 * Does **not** call updateLocation (avoids rewriting profile city on publish).
 * Plaza city tab does not use this — it reads profile city.
 */
object RegionSession {
    private const val PREFS = "ugb_region_session"
    private const val KEY_CITY = "city"
    private const val KEY_PROVINCE = "province"
    private const val KEY_LAT = "lat"
    private const val KEY_LNG = "lng"
    private const val KEY_AT = "at"
    private const val KEY_UID = "uid"
    private const val TTL_MS = 2L * 60L * 60_000L
    private const val REUSE_METERS = 5_000.0
    private const val GEOCODER_TIMEOUT_MS = 2_500L
    /** Keep publish snappy; miss → caller falls back to profile city. */
    private const val PUBLISH_FIX_TIMEOUT_MS = 4_000L
    /** Ignore lastKnown older than this for publish tags. */
    private const val LAST_KNOWN_MAX_AGE_MS = 30L * 60_000L

    data class Snapshot(
        val city: String,
        val province: String,
        val latitude: Double,
        val longitude: Double,
        val resolvedAtMs: Long,
    )

    @Volatile
    private var cache: Snapshot? = null
    @Volatile
    private var cacheUserId: String = ""
    @Volatile
    private var appContext: Context? = null

    fun init(context: Context) {
        appContext = context.applicationContext
    }

    fun cachedCity(): String = cache?.city.orEmpty()

    /** Drop in-memory + disk cache (call on logout / account switch). */
    fun clear(context: Context? = null) {
        cache = null
        cacheUserId = ""
        val app = context?.applicationContext ?: appContext ?: return
        app.getSharedPreferences(PREFS, Context.MODE_PRIVATE).edit().clear().apply()
    }

    /** Seed cache after an explicit locate (e.g. friend tab) so publish can skip map. */
    fun remember(
        context: Context,
        city: String,
        latitude: Double,
        longitude: Double,
        province: String = "",
        userId: String = "",
    ) {
        val normalized = LocationHelper.normalizeCity(city)
        if (normalized.isBlank()) return
        val uid = userId.trim()
        // Never persist under a blank uid — that leaks across accounts.
        if (uid.isBlank()) return
        val snap = Snapshot(
            city = normalized,
            province = province.trim(),
            latitude = latitude,
            longitude = longitude,
            resolvedAtMs = System.currentTimeMillis(),
        )
        cache = snap
        cacheUserId = uid
        persist(context.applicationContext, snap, uid)
    }

    /**
     * Resolve city for trend publish. Uses GPS to prove "here now", then:
     * 1) in-memory / disk cache (TTL + 5km, same user)
     * 2) local Geocoder / offline approx — **no profile write, no Tencent**
     * Miss → caller falls back to profile city.
     */
    suspend fun resolveForPublish(context: Context, userId: String = ""): String {
        val app = context.applicationContext
        appContext = app
        val uid = userId.trim()
        ensureLoaded(app, uid)
        val fix = LocationHelper.currentFix(context, timeoutMs = PUBLISH_FIX_TIMEOUT_MS)
            ?: LocationHelper.lastKnownFix(context, maxAgeMs = LAST_KNOWN_MAX_AGE_MS)
            ?: return ""
        val now = System.currentTimeMillis()
        hitCache(fix, now, uid)?.let { return it.city }

        val local = resolveLocal(context, fix.latitude, fix.longitude)
        if (local.isBlank()) return ""
        val snap = Snapshot(
            city = local,
            province = "",
            latitude = fix.latitude,
            longitude = fix.longitude,
            resolvedAtMs = now,
        )
        // Only cache when we know which account owns the fix.
        if (uid.isNotBlank()) {
            cache = snap
            cacheUserId = uid
            persist(app, snap, uid)
        }
        return local
    }

    private suspend fun resolveLocal(context: Context, latitude: Double, longitude: Double): String {
        val fromGeocoder = withTimeoutOrNull(GEOCODER_TIMEOUT_MS) {
            LocationHelper.reverseCity(context, latitude, longitude)
        }.orEmpty()
        if (fromGeocoder.isNotBlank()) return LocationHelper.normalizeCity(fromGeocoder)
        return GeoApprox.nearestCity(latitude, longitude).orEmpty()
    }

    private fun hitCache(fix: LocationHelper.Fix, now: Long, userId: String): Snapshot? {
        if (userId.isBlank()) return null
        val hit = cache ?: return null
        if (cacheUserId != userId) return null
        if (hit.city.isBlank()) return null
        if (now - hit.resolvedAtMs >= TTL_MS) return null
        if (distanceMeters(hit.latitude, hit.longitude, fix.latitude, fix.longitude) >= REUSE_METERS) return null
        return hit
    }

    private fun ensureLoaded(app: Context, userId: String) {
        synchronized(this) {
            if (userId.isBlank()) {
                cache = null
                cacheUserId = ""
                return
            }
            if (cache != null && cacheUserId == userId) return
            if (cache != null && cacheUserId != userId) {
                cache = null
                cacheUserId = ""
            }
            val prefs = app.getSharedPreferences(PREFS, Context.MODE_PRIVATE)
            val storedUid = prefs.getString(KEY_UID, "")?.trim().orEmpty()
            if (storedUid.isBlank() || storedUid != userId) {
                // Stale/other-account disk row: wipe so it cannot resurrect.
                if (storedUid.isNotBlank() && storedUid != userId) {
                    prefs.edit().clear().apply()
                }
                return
            }
            val city = prefs.getString(KEY_CITY, null)?.trim().orEmpty()
            if (city.isBlank()) return
            val at = prefs.getLong(KEY_AT, 0L)
            if (at <= 0L || System.currentTimeMillis() - at >= TTL_MS) return
            cache = Snapshot(
                city = LocationHelper.normalizeCity(city),
                province = prefs.getString(KEY_PROVINCE, "")?.trim().orEmpty(),
                latitude = Double.fromBits(prefs.getLong(KEY_LAT, 0L)),
                longitude = Double.fromBits(prefs.getLong(KEY_LNG, 0L)),
                resolvedAtMs = at,
            )
            cacheUserId = storedUid
        }
    }

    private fun persist(app: Context, snap: Snapshot, userId: String) {
        if (userId.isBlank()) return
        app.getSharedPreferences(PREFS, Context.MODE_PRIVATE).edit()
            .putString(KEY_CITY, snap.city)
            .putString(KEY_PROVINCE, snap.province)
            .putString(KEY_UID, userId)
            .putLong(KEY_LAT, snap.latitude.toRawBits())
            .putLong(KEY_LNG, snap.longitude.toRawBits())
            .putLong(KEY_AT, snap.resolvedAtMs)
            .apply()
    }

    private fun distanceMeters(lat1: Double, lon1: Double, lat2: Double, lon2: Double): Double {
        val r = 6_371_000.0
        val p1 = Math.toRadians(lat1)
        val p2 = Math.toRadians(lat2)
        val dLat = Math.toRadians(lat2 - lat1)
        val dLon = Math.toRadians(lon2 - lon1)
        val a = sin(dLat / 2) * sin(dLat / 2) +
            cos(p1) * cos(p2) * sin(dLon / 2) * sin(dLon / 2)
        return 2 * r * atan2(sqrt(a), sqrt(1 - a))
    }
}
