package ge.mo.lin.feature.voiceroom

/** 与 ugb-server/assets/room-covers 对齐的可选封面（相对路径，经 MediaUrl 解析）。 */
object PartyRoomCovers {
    val relativePaths: List<String> = listOf(
        "room_cover_g01.png",
        "room_cover_g02.png",
        "room_cover_g03.png",
        "room_cover_b01.png",
        "room_cover_b02.png",
        "room_cover_m01.png",
        "room_cover_m02.png",
        "room_cover_m03.png",
        "room_cover_goddess_01.png",
        "room_cover_guys_01.png",
        "room_cover_portrait_a.png",
        "room_cover_portrait_b.png",
        "room_cover_sing_01.png",
    )

    fun apiPath(fileName: String): String = "/api/party/media/room-covers/$fileName"
}
