package app.livedock.android.managed

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class ManagedRepositoryTest {
    private val now = 1_000_000_000_000L

    @Test
    fun restoresPersistedSessionAndCachedCatalog() {
        val stored = session()
        val cached = catalog()
        val remote = FakeRemote()
        val store = FakeStore(session = stored, catalog = cached)
        val repository = ManagedRepository(remote, store) { now }

        assertEquals(stored, repository.loadSession())
        assertEquals(stored, repository.cachedSnapshot()?.session)
        assertEquals(cached, repository.cachedSnapshot()?.catalog)
        assertTrue(repository.cachedSnapshot()?.fromCache == true)
        assertEquals(0, remote.catalogCalls)
    }

    @Test
    fun refreshesAccessAndPersistsRotatedRefreshToken() {
        val expired = session(accessExpiresAt = now + 1_000L)
        val refreshed = session(
            accessToken = "access-2",
            accessExpiresAt = now + 600_000L,
            refreshToken = "refresh-2",
            refreshExpiresAt = now + 20_000_000L
        )
        val remote = FakeRemote().apply {
            refreshResult = refreshed
            catalogAction = { _, _ -> catalog() }
        }
        val store = FakeStore(session = expired)
        val repository = ManagedRepository(remote, store) { now }

        repository.sync()

        assertEquals(1, remote.refreshCalls)
        assertEquals("access-2", remote.catalogAccessToken)
        assertEquals("access-2", store.session?.accessToken)
        assertEquals("refresh-2", store.session?.refreshToken)
        assertTrue(store.savedSessions.isNotEmpty())
    }

    @Test
    fun optionalUpdateCheckKeepsManagedStateOnLostRefresh() {
        val stored = session(accessExpiresAt = now + 1_000L)
        val store = FakeStore(
            session = stored,
            catalog = catalog(),
            selection = listOf("camera-1")
        )
        val remote = FakeRemote().apply {
            refreshAction = { throw ManagedAuthException("invalid_refresh", "session lost") }
        }
        val repository = ManagedRepository(remote, store) { now }

        assertNull(repository.sessionForUpdateCheck())

        assertEquals(0, store.clearCalls)
        assertEquals(stored, store.session)
        assertNotNull(store.catalog)
        assertEquals(listOf("camera-1"), store.selection)
    }

    @Test
    fun retriesCatalogOnceAfterTokenExpired() {
        val refreshed = session(
            accessToken = "access-2",
            accessExpiresAt = now + 600_000L,
            refreshToken = "refresh-2",
            refreshExpiresAt = now + 20_000_000L
        )
        val remote = FakeRemote().apply {
            refreshResult = refreshed
            catalogAction = { _, call ->
                if (call == 1) throw ManagedAuthException("token_expired", "expired") else catalog()
            }
        }
        val store = FakeStore(session = session())
        val repository = ManagedRepository(remote, store) { now }

        repository.sync()

        assertEquals(2, remote.catalogCalls)
        assertEquals(1, remote.refreshCalls)
        assertEquals("access-2", store.session?.accessToken)
        assertEquals("refresh-2", store.session?.refreshToken)
    }

    @Test
    fun concurrentSyncRefreshesOnlyOnce() {
        val refreshed = session(
            accessToken = "access-2",
            accessExpiresAt = now + 600_000L,
            refreshToken = "refresh-2",
            refreshExpiresAt = now + 20_000_000L
        )
        val remote = FakeRemote().apply {
            refreshResult = refreshed
            catalogAction = { _, _ -> catalog() }
        }
        val store = FakeStore(session = session(accessExpiresAt = now - 1L))
        val repository = ManagedRepository(remote, store) { now }

        val threads = List(2) {
            Thread { runCatching { repository.sync() } }
        }
        threads.forEach(Thread::start)
        threads.forEach(Thread::join)

        assertEquals(1, remote.refreshCalls)
        assertEquals("refresh-2", store.session?.refreshToken)
    }

    @Test
    fun rejectedAccessTokenRetriesARefreshBeforeLogout() {
        val refreshed = session(
            accessToken = "access-2",
            accessExpiresAt = now + 600_000L,
            refreshToken = "refresh-2",
            refreshExpiresAt = now + 20_000_000L
        )
        val remote = FakeRemote().apply {
            refreshResult = refreshed
            catalogAction = { _, call ->
                if (call == 1) {
                    throw ManagedAuthException("invalid_token", "stale access token")
                }
                catalog()
            }
        }
        val store = FakeStore(session = session())
        val repository = ManagedRepository(remote, store) { now }

        repository.sync()

        assertEquals(1, remote.refreshCalls)
        assertEquals(2, remote.catalogCalls)
        assertNotNull(store.session)
        assertEquals(0, store.clearCalls)
    }

    @Test
    fun rejectedAccessTokenClearsOnlyAfterRefreshDefinitelyFails() {
        val remote = FakeRemote().apply {
            refreshAction = { throw ManagedAuthException("invalid_refresh", "revoked") }
            catalogAction = { _, _ ->
                throw ManagedAuthException("unauthorized", "stale access token")
            }
        }
        val store = FakeStore(session = session())
        val repository = ManagedRepository(remote, store) { now }

        assertTrue(runCatching { repository.sync() }.isFailure)
        assertEquals(1, remote.refreshCalls)
        assertEquals(1, store.clearCalls)
        assertNull(store.session)
    }

    @Test
    fun offlinePlaybackWithExpiredCachedGrantDoesNotStart() {
        val remote = FakeRemote().apply {
            catalogAction = { _, _ -> throw ManagedOfflineException() }
        }
        val stored = session(playbackExpiresAt = now - 1L)
        val store = FakeStore(session = stored, catalog = catalog())
        val repository = ManagedRepository(remote, store) { now }

        val error = runCatching { repository.syncOrCached() }.exceptionOrNull()

        assertTrue(error is ManagedException)
        assertEquals(0, store.clearCalls)
        assertNotNull(store.session)
    }

    @Test
    fun offlineSyncUsesCacheWithoutClearingSession() {
        val stored = session()
        val cached = catalog()
        val remote = FakeRemote().apply {
            catalogAction = { _, _ -> throw ManagedOfflineException() }
        }
        val store = FakeStore(session = stored, catalog = cached)
        val repository = ManagedRepository(remote, store) { now }

        val snapshot = repository.syncOrCached()

        assertEquals(stored, snapshot.session)
        assertEquals(cached, snapshot.catalog)
        assertTrue(snapshot.fromCache)
        assertEquals(stored, store.session)
        assertEquals(0, store.clearCalls)
    }

    @Test
    fun temporaryServerErrorDoesNotLogOut() {
        val remote = FakeRemote().apply {
            catalogAction = { _, _ -> throw ManagedException("HTTP 503") }
        }
        val store = FakeStore(session = session(), catalog = catalog())
        val repository = ManagedRepository(remote, store) { now }

        assertTrue(runCatching { repository.sync() }.isFailure)
        assertNotNull(store.session)
        assertEquals(0, store.clearCalls)
    }

    @Test
    fun rateLimitDoesNotLogOut() {
        val remote = FakeRemote().apply {
            catalogAction = { _, _ -> throw ManagedAuthException("rate_limited", "wait") }
        }
        val store = FakeStore(session = session(), catalog = catalog())
        val repository = ManagedRepository(remote, store) { now }

        assertTrue(runCatching { repository.sync() }.isFailure)
        assertNotNull(store.session)
        assertEquals(0, store.clearCalls)
    }

    @Test
    fun administrativeRevocationClearsSessionCatalogAndSelection() {
        val remote = FakeRemote().apply {
            catalogAction = { _, _ -> throw ManagedAuthException("device_revoked", "revoked") }
        }
        val store = FakeStore(
            session = session(),
            catalog = catalog(),
            selection = listOf("camera-1", "camera-2")
        )
        val repository = ManagedRepository(remote, store) { now }

        assertTrue(runCatching { repository.sync() }.isFailure)
        assertEquals(1, store.clearCalls)
        assertNull(store.session)
        assertNull(store.catalog)
        assertTrue(store.selection.isEmpty())
    }

    @Test
    fun voluntaryDisconnectClearsLocalStateEvenWhenServerIsOffline() {
        val remote = FakeRemote().apply {
            disconnectAction = { throw ManagedOfflineException() }
        }
        val store = FakeStore(
            session = session(),
            catalog = catalog(),
            selection = listOf("camera-1")
        )
        val repository = ManagedRepository(remote, store) { now }

        repository.disconnect()

        assertEquals(1, remote.disconnectCalls)
        assertEquals(1, store.clearCalls)
        assertNull(store.session)
        assertNull(store.catalog)
        assertTrue(store.selection.isEmpty())
    }

    @Test
    fun expiredRefreshClearsSessionWithoutCallingServer() {
        val remote = FakeRemote()
        val store = FakeStore(session = session(refreshExpiresAt = now - 1L))
        val repository = ManagedRepository(remote, store) { now }

        val error = runCatching { repository.sync() }.exceptionOrNull()

        assertTrue(error is ManagedAuthException)
        assertEquals("refresh_expired", (error as ManagedAuthException).code)
        assertEquals(0, remote.catalogCalls)
        assertEquals(0, remote.refreshCalls)
        assertEquals(1, store.clearCalls)
    }

    @Test
    fun connectReplacesOldStateWithoutStoringAccountPassword() {
        val remote = FakeRemote().apply { registerResult = session() }
        val store = FakeStore(
            session = session(accessToken = "old"),
            catalog = catalog(),
            selection = listOf("old-camera")
        )
        val repository = ManagedRepository(remote, store) { now }

        val connected = repository.connect(
            "https://livedock.example",
            "viewer",
            "account-password",
            "Tablet"
        )

        assertEquals("account-password", remote.registeredPassword)
        assertEquals(connected, store.session)
        assertEquals(1, store.clearCalls)
        assertNull(store.catalog)
        assertTrue(store.selection.isEmpty())
        assertFalse(store.session.toString().contains("account-password"))
    }

    @Test
    fun selectionSurvivesRepositoryRecreation() {
        val store = FakeStore(
            session = session(),
            selection = listOf("camera-1", "camera-2")
        )
        val first = ManagedRepository(FakeRemote(), store) { now }
        assertEquals(listOf("camera-1", "camera-2"), first.loadSelection())

        first.saveSelection(listOf("camera-2"))
        val second = ManagedRepository(FakeRemote(), store) { now }
        assertEquals(listOf("camera-2"), second.loadSelection())
    }

    @Test
    fun selectionIsScopedToServerAccountAndDevice() {
        val store = FakeStore(session = session(), selection = listOf("camera-1"))
        val repository = ManagedRepository(FakeRemote(), store) { now }
        assertEquals(listOf("camera-1"), repository.loadSelection())
        repository.saveSelection(listOf("camera-1"))

        store.session = session().copy(deviceId = "device-2")
        assertTrue(repository.loadSelection().isEmpty())

        store.session = session().copy(username = "other-user")
        assertTrue(repository.loadSelection().isEmpty())

        store.session = session().copy(serverBase = "https://other.example")
        assertTrue(repository.loadSelection().isEmpty())

        store.session = session()
        assertEquals(listOf("camera-1"), repository.loadSelection())
    }

    @Test
    fun unknownAuthCodePreservesSessionForRetry() {
        val remote = FakeRemote().apply {
            catalogAction = { _, _ -> throw ManagedAuthException("temporary_gateway_error", "retry") }
        }
        val store = FakeStore(session = session(), catalog = catalog())
        val repository = ManagedRepository(remote, store) { now }

        assertTrue(runCatching { repository.sync() }.isFailure)
        assertNotNull(store.session)
        assertEquals(0, store.clearCalls)
    }

    @Test
    fun unknownRefreshFailurePreservesSessionForRetry() {
        val remote = FakeRemote().apply {
            refreshAction = { throw ManagedAuthException("temporary_gateway_error", "retry") }
        }
        val store = FakeStore(session = session(accessExpiresAt = now - 1L))
        val repository = ManagedRepository(remote, store) { now }

        assertTrue(runCatching { repository.sync() }.isFailure)
        assertNotNull(store.session)
        assertEquals(0, store.clearCalls)
        assertEquals(1, remote.refreshCalls)
    }

    private fun session(
        accessToken: String = "access-1",
        accessExpiresAt: Long = now + 600_000L,
        refreshToken: String = "refresh-1",
        refreshExpiresAt: Long = now + 20_000_000L,
        playbackExpiresAt: Long = now + 20_000_000L
    ) = ManagedSession(
        serverBase = "https://livedock.example",
        deviceId = "device-1",
        deviceName = "Tablet",
        username = "viewer",
        accessToken = accessToken,
        accessExpiresAt = accessExpiresAt,
        refreshToken = refreshToken,
        refreshExpiresAt = refreshExpiresAt,
        playbackUsername = "dev#device-1",
        playbackPassword = "playback-secret",
        playbackExpiresAt = playbackExpiresAt
    )

    private fun catalog() = ManagedCatalog(
        version = "v1",
        fetchedAtMillis = now,
        cameras = listOf(
            ManagedCamera(
                id = "camera-1",
                name = "Portão",
                enabled = true,
                path = "livedock-camera-1",
                endpoint = "rtsp://gateway.example/livedock-camera-1",
                main = ManagedStream("livedock-camera-1", "rtsp://gateway.example/livedock-camera-1"),
                sub = ManagedStream("livedock-camera-1-sub", "rtsp://gateway.example/livedock-camera-1-sub")
            )
        ),
        playbackExpiresAt = now + 20_000_000L
    )

    private class FakeRemote : ManagedRemote {
        var registerResult: ManagedSession? = null
        var registeredPassword: String? = null
        var refreshResult: ManagedSession? = null
        var refreshAction: (ManagedSession) -> ManagedSession = { error("refresh not configured") }
        var refreshCalls = 0
        var catalogCalls = 0
        var disconnectCalls = 0
        var catalogAccessToken: String? = null
        var catalogAction: (ManagedSession, Int) -> ManagedCatalog = { _, _ -> error("not configured") }
        var disconnectAction: (ManagedSession) -> Unit = {}

        override fun register(
            server: ManagedServer,
            username: String,
            password: String,
            deviceName: String
        ): ManagedSession {
            registeredPassword = password
            return registerResult ?: error("register not configured")
        }

        override fun refresh(session: ManagedSession): ManagedSession {
            refreshCalls += 1
            return refreshResult ?: refreshAction(session)
        }

        override fun catalog(session: ManagedSession): ManagedCatalog {
            catalogCalls += 1
            catalogAccessToken = session.accessToken
            return catalogAction(session, catalogCalls)
        }

        override fun disconnect(session: ManagedSession) {
            disconnectCalls += 1
            disconnectAction(session)
        }
    }

    private class FakeStore(
        var session: ManagedSession? = null,
        var catalog: ManagedCatalog? = null,
        var selection: List<String> = emptyList()
    ) : ManagedSessionStorage {
        val savedSessions = mutableListOf<ManagedSession>()
        var clearCalls = 0
        private var selectionScope: String? = null

        override fun loadSession() = session

        override fun saveSession(session: ManagedSession): Boolean {
            this.session = session
            savedSessions += session
            return true
        }

        override fun loadCatalog(session: ManagedSession) = catalog

        override fun saveCatalog(session: ManagedSession, catalog: ManagedCatalog): Boolean {
            this.catalog = catalog
            return true
        }

        override fun clearAll() {
            clearCalls += 1
            session = null
            catalog = null
            selection = emptyList()
            selectionScope = null
        }

        override fun loadSelection(scope: String): List<String> =
            if (selectionScope == null || selectionScope == scope) selection else emptyList()

        override fun saveSelection(scope: String, cameraIds: List<String>) {
            selectionScope = scope
            selection = cameraIds
        }
    }
}
