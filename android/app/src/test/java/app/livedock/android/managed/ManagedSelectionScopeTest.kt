package app.livedock.android.managed

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Test

class ManagedSelectionScopeTest {
    private fun session(
        server: String = "https://livedock.example",
        user: String = "viewer",
        device: String = "device-1"
    ) = ManagedSession(
        serverBase = server,
        deviceId = device,
        deviceName = "Tablet",
        username = user,
        accessToken = "access",
        accessExpiresAt = 1L,
        refreshToken = "refresh",
        refreshExpiresAt = 2L,
        playbackUsername = "dev#device-1",
        playbackPassword = "playback",
        playbackExpiresAt = 3L
    )

    @Test
    fun scopeIsStableForTheSameIdentity() {
        assertEquals(
            ManagedSelectionScope.of(session()),
            ManagedSelectionScope.of(session())
        )
    }

    @Test
    fun scopeChangesWithServerAccountOrDevice() {
        val base = ManagedSelectionScope.of(session())
        assertNotEquals(base, ManagedSelectionScope.of(session(server = "https://other.example")))
        assertNotEquals(base, ManagedSelectionScope.of(session(user = "other-user")))
        assertNotEquals(base, ManagedSelectionScope.of(session(device = "device-2")))
    }

    @Test
    fun scopeDoesNotExposeTheServerOrAccountText() {
        val scope = ManagedSelectionScope.of(session())
        assert(!scope.contains("livedock.example"))
        assert(!scope.contains("viewer"))
        assert(!scope.contains("device-1"))
        assertEquals(64, scope.length)
    }
}
