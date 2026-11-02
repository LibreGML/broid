package ge.mo.lin.common.model

import kotlinx.serialization.Serializable

/** Wire IDs are decimal strings: never deserialize backend BigInt values into Long. */
@Serializable
@JvmInline
value class EntityId(val value: String) {
    init { require(value.isNotBlank()) { "Entity ID must not be blank" } }
}
