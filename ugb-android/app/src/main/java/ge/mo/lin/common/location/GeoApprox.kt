package ge.mo.lin.common.location

import kotlin.math.atan2
import kotlin.math.cos
import kotlin.math.sin
import kotlin.math.sqrt

/**
 * Coarse offline city match from GPS when Tencent / system Geocoder are unavailable.
 * Still requires a real fix — never uses profile city.
 */
object GeoApprox {
    private data class CityCenter(val name: String, val lat: Double, val lng: Double)

    // Major CN city centers (approx); enough for publish tags when map APIs fail.
    private val centers = listOf(
        CityCenter("北京", 39.9042, 116.4074),
        CityCenter("上海", 31.2304, 121.4737),
        CityCenter("广州", 23.1291, 113.2644),
        CityCenter("深圳", 22.5431, 114.0579),
        CityCenter("杭州", 30.2741, 120.1551),
        CityCenter("成都", 30.5728, 104.0665),
        CityCenter("重庆", 29.5630, 106.5516),
        CityCenter("武汉", 30.5928, 114.3055),
        CityCenter("西安", 34.3416, 108.9398),
        CityCenter("南京", 32.0603, 118.7969),
        CityCenter("苏州", 31.2989, 120.5853),
        CityCenter("长沙", 28.2282, 112.9388),
        CityCenter("郑州", 34.7466, 113.6254),
        CityCenter("天津", 39.3434, 117.3616),
        CityCenter("青岛", 36.0671, 120.3826),
        CityCenter("徐州", 34.2044, 117.2857),
        CityCenter("合肥", 31.8206, 117.2272),
        CityCenter("福州", 26.0745, 119.2965),
        CityCenter("厦门", 24.4798, 118.0894),
        CityCenter("济南", 36.6512, 117.1201),
        CityCenter("大连", 38.9140, 121.6147),
        CityCenter("沈阳", 41.8057, 123.4315),
        CityCenter("哈尔滨", 45.8038, 126.5340),
        CityCenter("长春", 43.8171, 125.3235),
        CityCenter("昆明", 25.0389, 102.7183),
        CityCenter("南昌", 28.6820, 115.8579),
        CityCenter("南宁", 22.8170, 108.3669),
        CityCenter("贵阳", 26.6477, 106.6302),
        CityCenter("兰州", 36.0611, 103.8343),
        CityCenter("石家庄", 38.0428, 114.5149),
        CityCenter("太原", 37.8706, 112.5489),
        CityCenter("呼和浩特", 40.8424, 111.7492),
        CityCenter("乌鲁木齐", 43.8256, 87.6168),
        CityCenter("银川", 38.4872, 106.2309),
        CityCenter("西宁", 36.6171, 101.7782),
        CityCenter("海口", 20.0440, 110.1999),
        CityCenter("三亚", 18.2528, 109.5119),
        CityCenter("拉萨", 29.6525, 91.1721),
        CityCenter("无锡", 31.4912, 120.3119),
        CityCenter("宁波", 29.8683, 121.5440),
        CityCenter("温州", 27.9938, 120.6994),
        CityCenter("佛山", 23.0219, 113.1214),
        CityCenter("东莞", 23.0207, 113.7518),
        CityCenter("珠海", 22.2710, 113.5767),
    )

    /**
     * @param maxKm radius for accepting a nearest center. Keep tight so border
     * towns do not stamp a neighbor city when Geocoder is unavailable.
     */
    fun nearestCity(latitude: Double, longitude: Double, maxKm: Double = 55.0): String? {
        var best: CityCenter? = null
        var bestMeters = Double.MAX_VALUE
        for (c in centers) {
            val d = distanceMeters(latitude, longitude, c.lat, c.lng)
            if (d < bestMeters) {
                bestMeters = d
                best = c
            }
        }
        val hit = best ?: return null
        return if (bestMeters <= maxKm * 1000.0) hit.name else null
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
