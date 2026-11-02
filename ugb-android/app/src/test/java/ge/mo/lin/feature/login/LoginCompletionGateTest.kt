package ge.mo.lin.feature.login

import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import org.junit.Assert.*
import org.junit.Test

class LoginCompletionGateTest {
    @Test fun completionSurvivesNoSubscribersAndNewPresentationOwner() = runBlocking {
        val state = MutableStateFlow(LoginUiState(stage = LoginStage.CODE, loading = true))
        // No foreground UI is collecting when the real login completes.
        state.value = state.value.copy(loading = false, authenticatedGeneration = 42L)
        val resumed = state.first()
        val originalActivityGate = LoginCompletionGate()
        assertTrue(originalActivityGate.claim(resumed.authenticatedGeneration, 42L, true))
        // Countdown/repeated StateFlow renders must not restart green cells or routing.
        state.value = state.value.copy(retryAfter = 3)
        assertFalse(originalActivityGate.claim(state.first().authenticatedGeneration, 42L, true))
        // The retained state can be consumed by a newly recreated Activity owner.
        assertTrue(LoginCompletionGate().claim(state.first().authenticatedGeneration, 42L, true))
    }

    @Test fun absentSessionOrNewerAccountNeverConsumesOldCompletion() {
        val gate = LoginCompletionGate()
        assertFalse(gate.claim(null, 42L, true))
        assertFalse(gate.claim(42L, 42L, false))
        assertFalse(gate.claim(42L, 43L, true))
        assertTrue(gate.claim(43L, 43L, true))
        assertFalse(currentLoginCompletion(43L, 44L, true))
    }

    @Test fun processRestoreResumesOnlyProvenPersistedLogin() {
        assertEquals(42L, recoverPersistedLogin(42L, true, true, 41L, 42L, true))
        assertEquals(42L, recoverPersistedLogin(null, true, false, 41L, 42L, true))
        // Having an older signed-in session is not proof that an OTP finished.
        assertNull(recoverPersistedLogin(null, true, true, 41L, 41L, true))
        assertNull(recoverPersistedLogin(null, true, true, 41L, 42L, true))
        assertNull(recoverPersistedLogin(null, false, false, 41L, 42L, true))
        assertNull(recoverPersistedLogin(null, true, false, 41L, 41L, false))
        assertNull(recoverPersistedLogin(null, true, false, 41L, 43L, true))
        assertNull(recoverPersistedLogin(42L, true, false, 41L, 43L, true))
    }
}
