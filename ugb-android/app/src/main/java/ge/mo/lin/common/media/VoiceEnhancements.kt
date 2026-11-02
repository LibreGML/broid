package ge.mo.lin.common.media

import android.media.audiofx.AcousticEchoCanceler
import android.media.audiofx.AutomaticGainControl
import android.media.audiofx.NoiseSuppressor

/** Optional AGC / NS / AEC on a recording audio session (kept for future AudioRecord path). */
object VoiceEnhancements {
    private var agc: AutomaticGainControl? = null
    private var ns: NoiseSuppressor? = null
    private var aec: AcousticEchoCanceler? = null

    fun isPartiallyAvailable(): Boolean =
        AutomaticGainControl.isAvailable() ||
            NoiseSuppressor.isAvailable() ||
            AcousticEchoCanceler.isAvailable()

    fun init(audioSessionId: Int) {
        if (audioSessionId <= 0) return
        release()
        if (AutomaticGainControl.isAvailable()) {
            agc = AutomaticGainControl.create(audioSessionId)?.also { it.enabled = true }
        }
        if (NoiseSuppressor.isAvailable()) {
            ns = NoiseSuppressor.create(audioSessionId)?.also { it.enabled = true }
        }
        if (AcousticEchoCanceler.isAvailable()) {
            aec = AcousticEchoCanceler.create(audioSessionId)?.also { it.enabled = true }
        }
    }

    fun release() {
        agc?.runCatching { release() }
        ns?.runCatching { release() }
        aec?.runCatching { release() }
        agc = null
        ns = null
        aec = null
    }
}
