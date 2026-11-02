package ge.mo.lin.common.navigation

/** Central feature map; M2+ bind these destinations to concrete screens. */
sealed class UgbDestination(val route: String) {
    data object Login : UgbDestination("login")
    data object Friend : UgbDestination("friend")
    data object Trend : UgbDestination("trend")
    data object VoiceRoom : UgbDestination("voice-room")
    data object Message : UgbDestination("message")
    data object Mine : UgbDestination("mine")
    data object Wallet : UgbDestination("wallet")
    data object Web : UgbDestination("web")
}
