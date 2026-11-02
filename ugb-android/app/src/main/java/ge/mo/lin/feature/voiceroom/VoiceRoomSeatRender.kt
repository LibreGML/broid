package ge.mo.lin.feature.voiceroom

import ge.mo.lin.common.network.PartyHandItem
import ge.mo.lin.common.network.PartySeatItem

/**
 * Business-state rendering of one seat, mirroring the original VoiceRoomSeat
 * state machine (docs/02 §4.2, authoritative table in PROGRESS manual §I.2).
 * The APPLY state is member-level (hand list), not seat-level; AUDIO_CLOSED
 * (self mic mute) is a pure client RTC state that never reaches the server.
 */
enum class VoiceRoomSeatState { INIT, ON, CLOSED, AUDIO_MUTED }

object VoiceRoomSeatRender {

    fun state(item: PartySeatItem): VoiceRoomSeatState = when {
        item.status == "LOCKED" -> VoiceRoomSeatState.CLOSED
        item.occupantMemberId == null -> VoiceRoomSeatState.INIT
        item.muted -> VoiceRoomSeatState.AUDIO_MUTED
        else -> VoiceRoomSeatState.ON
    }

    fun isOwnSeat(item: PartySeatItem, memberId: String?): Boolean =
        memberId != null && item.occupantMemberId == memberId

    fun handsSummary(hands: List<PartyHandItem>): String =
        if (hands.isEmpty()) "" else hands.joinToString("、") { it.nickname }
}
