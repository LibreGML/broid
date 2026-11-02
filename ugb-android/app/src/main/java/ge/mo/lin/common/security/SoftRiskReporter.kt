package ge.mo.lin.common.security

import android.content.Context
import android.content.pm.ApplicationInfo
import android.os.Build
import android.os.Debug
import android.os.SystemClock
import ge.mo.lin.common.network.ClientRiskReport
import ge.mo.lin.common.network.NetworkModule
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.launch

/** Advisory only: never changes access, balances or app navigation. */
object SoftRiskReporter {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private var lastAttempt = 0L

    @Synchronized
    fun onForeground(context: Context) {
        val now = SystemClock.elapsedRealtime()
        if (!NetworkModule.sessions.hasSession || (lastAttempt != 0L && now - lastAttempt < 3_600_000L)) return
        lastAttempt = now
        val report = ClientRiskReport(
            debuggable = context.applicationInfo.flags and ApplicationInfo.FLAG_DEBUGGABLE != 0,
            debuggerAttached = Debug.isDebuggerConnected(),
            testKeys = Build.TAGS?.contains("test-keys") == true,
        )
        scope.launch {
            try {
                NetworkModule.api.reportRisk(report)
            } catch (e: CancellationException) {
                throw e
            } catch (_: Exception) {
                // No retry storm, raw error/body logging, or disruption of normal use.
            }
        }
    }
}
