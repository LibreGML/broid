package ge.mo.lin.common.location

// GeoApproxTest.kt — 离线城市匹配的工业级边界测试。
//
// 为什么需要这个文件：GeoApprox 是腾讯地图/系统 Geocoder 都失败时的兜底，
// 直接把 GPS 坐标映射成发布动态的城市标签。匹配错了用户就会被打上错误的城市。
// 此前零测试。
//
// 覆盖维度：
//   - 正常：各主要城市中心点必须精确命中
//   - 边界：maxKm 半径刚好内/外、城市之间的归属
//   - 异常：极地坐标、越界经纬度、NaN/Infinity、海洋坐标必须返回 null
//   - 默认参数：不传 maxKm 时用 55km

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class GeoApproxTest {

    // ── 正常：城市中心必须命中 ───────────────────────────────────

    @Test
    fun cityCentersHitThemselves() {
        val centers = mapOf(
            "北京" to (39.9042 to 116.4074),
            "上海" to (31.2304 to 121.4737),
            "广州" to (23.1291 to 113.2644),
            "深圳" to (22.5431 to 114.0579),
            "杭州" to (30.2741 to 120.1551),
            "成都" to (30.5728 to 104.0665),
            "武汉" to (30.5928 to 114.3055),
            "西安" to (34.3416 to 108.9398),
            "南京" to (32.0603 to 118.7969),
            "哈尔滨" to (45.8038 to 126.5340),
        )
        centers.forEach { (name, coord) ->
            assertEquals("$name 中心点应命中自己", name, GeoApprox.nearestCity(coord.first, coord.second))
        }
    }

    @Test
    fun nearbyPointStillMatchesCity() {
        // 北京市中心东北约 20km。
        assertEquals("北京", GeoApprox.nearestCity(40.05, 116.55))
    }

    // ── 边界：半径 ───────────────────────────────────────────────

    @Test
    fun pointOutsideDefaultRadiusReturnsNull() {
        // 太平洋中部，离任何城市都远超 55km。
        assertNull(GeoApprox.nearestCity(0.0, -160.0))
    }

    @Test
    fun maxKmZeroMatchesExactCenterOnly() {
        // 距离判定是 `bestMeters <= maxKm*1000`，所以 maxKm=0 时
        // 只有距离恰好为 0 的坐标（正中心点）能命中。
        // 这验证了参数确实参与判定，而不是被忽略。
        assertEquals("中心点距离为 0，maxKm=0 仍命中", "北京",
            GeoApprox.nearestCity(39.9042, 116.4074, maxKm = 0.0))
        // 偏离中心一点就必须落空。
        assertNull("偏离中心点后 maxKm=0 应落空",
            GeoApprox.nearestCity(39.91, 116.41, maxKm = 0.0))
    }

    @Test
    fun largeMaxKmAlwaysMatchesNearest() {
        // 半径极大时，任何陆地坐标都应返回某个城市。
        val result = GeoApprox.nearestCity(39.9042, 116.4074, maxKm = 20000.0)
        assertEquals("北京", result)
    }

    @Test
    fun negativeMaxKmReturnsNull() {
        assertNull("负半径应返回 null", GeoApprox.nearestCity(39.9042, 116.4074, maxKm = -1.0))
    }

    // ── 异常输入 ─────────────────────────────────────────────────

    @Test
    fun extremeLatLngReturnsNullOrFarCity() {
        // 北极点：离哈尔滨约 3000km，默认 55km 半径必然落空。
        assertNull("北极点不应匹配城市", GeoApprox.nearestCity(90.0, 0.0))
        // 南极点同理。
        assertNull("南极点不应匹配城市", GeoApprox.nearestCity(-90.0, 0.0))
    }

    @Test
    fun outOfRangeCoordinatesDoNotCrash() {
        // 纬度超界（>90）不应对崩溃，只是结果无意义。
        val r1 = GeoApprox.nearestCity(120.0, 200.0)
        val r2 = GeoApprox.nearestCity(-120.0, -200.0)
        // 不崩溃即可；返回 null 或某个城市都接受，但不能抛异常。
        assert(r1 == null || r1.isNotEmpty())
        assert(r2 == null || r2.isNotEmpty())
    }

    @Test
    fun nanCoordinatesReturnNullOrNoCrash() {
        val r = GeoApprox.nearestCity(Double.NaN, Double.NaN)
        assertNull("NaN 不应匹配任何城市", r)
    }

    @Test
    fun infiniteCoordinatesDoNotCrash() {
        // Infinity 参与距离计算会得到 NaN/Inf，最终比较为 false，应返回 null。
        val r = GeoApprox.nearestCity(Double.POSITIVE_INFINITY, 0.0)
        assertNull("Infinity 不应匹配城市", r)
    }

    // ── 城市归属：相邻城市不能串 ─────────────────────────────────

    @Test
    fun adjacentCitiesDoNotSwap() {
        // 上海 vs 苏州（约 100km），各取中心点必须各归其主。
        assertEquals("上海", GeoApprox.nearestCity(31.2304, 121.4737))
        assertEquals("苏州", GeoApprox.nearestCity(31.2989, 120.5853))
        // 广州 vs 深圳（约 100km）。
        assertEquals("广州", GeoApprox.nearestCity(23.1291, 113.2644))
        assertEquals("深圳", GeoApprox.nearestCity(22.5431, 114.0579))
    }

    @Test
    fun returnsNullWhenNearestExceedsMaxKm() {
        // 在深圳，但把半径压到 1km 之外的偏移点应落空。
        assertNull(GeoApprox.nearestCity(22.5431 + 1.0, 114.0579, maxKm = 55.0))
    }
}
