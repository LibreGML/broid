package ge.mo.lin.common.location

import android.content.Context
import ge.mo.lin.common.network.CityCatalog
import ge.mo.lin.common.network.CityProvinceItem
import kotlinx.serialization.builtins.ListSerializer
import kotlinx.serialization.json.Json

/** Bundled China city catalog used when the network catalog is unavailable. */
object CityCatalogLocal {
    private val json = Json { ignoreUnknownKeys = true }
    private val hot = listOf(
        "北京", "上海", "广州", "深圳", "杭州", "成都", "重庆", "武汉",
        "西安", "南京", "苏州", "长沙", "郑州", "天津", "青岛",
    )

    fun load(context: Context): CityCatalog {
        val text = context.assets.open("geo/cities.json").bufferedReader().use { it.readText() }
        val provinces = json.decodeFromString(ListSerializer(CityProvinceItem.serializer()), text)
        return CityCatalog(hot = hot, provinces = provinces)
    }
}
