package ge.mo.lin.common.network

import kotlinx.serialization.KSerializer
import kotlinx.serialization.descriptors.PrimitiveKind
import kotlinx.serialization.descriptors.PrimitiveSerialDescriptor
import kotlinx.serialization.encoding.Decoder
import kotlinx.serialization.encoding.Encoder
import kotlinx.serialization.json.JsonDecoder
import kotlinx.serialization.json.jsonPrimitive

/**
 * 用户 ID 统一按字符串处理（AGENTS 铁律 §3），但服务端历史接口不一致：
 * /following、/followers、/blocks 返回数字 id，/friends 返回字符串 id。
 * 直接声明 String 会让数字响应反序列化失败，因此按 JSON 字面量读成 String。
 */
object StringIdSerializer : KSerializer<String> {
    override val descriptor = PrimitiveSerialDescriptor("ugb.StringId", PrimitiveKind.STRING)

    override fun serialize(encoder: Encoder, value: String) {
        encoder.encodeString(value)
    }

    override fun deserialize(decoder: Decoder): String {
        // Json 字面量：数字 123 与字符串 "123" 都归一成 "123"。
        val json = decoder as? JsonDecoder ?: return decoder.decodeString()
        return json.decodeJsonElement().jsonPrimitive.content
    }
}
