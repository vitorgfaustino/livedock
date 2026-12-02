package app.livedock.android.managed

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class ManagedServerTest {
    @Test
    fun acceptsHttpsAndNormalizesTrailingSlash() {
        val server = ManagedServer.parse("https://livedock.example/")
        assertEquals("https://livedock.example", server.baseUrl)
        assertEquals("livedock.example", server.displayHost)
        assertEquals("https://livedock.example/api/v1/devices/me", server.apiUrl("/api/v1/devices/me"))
    }

    @Test
    fun keepsPortAndPathPrefix() {
        val server = ManagedServer.parse("https://livedock.example:8443/livedock/")
        assertEquals("https://livedock.example:8443/livedock", server.baseUrl)
        assertEquals("livedock.example:8443", server.displayHost)
    }

    @Test
    fun rejectsCleartextAndUnsafeAddresses() {
        for (value in listOf(
            "http://livedock.example",
            "ftp://livedock.example",
            "https://user:pass@livedock.example",
            "https://livedock.example/?token=1",
            "https://livedock.example/#fragment",
            "https://livedock.example/../admin",
            "https://livedock.example/%2e%2e/admin",
            "https:// livedock.example",
            ""
        )) {
            val error = runCatching { ManagedServer.parse(value) }.exceptionOrNull()
            assertTrue("accepted unsafe address: $value", error is ManagedInputException)
        }
    }

    @Test
    fun accessRefreshPolicyUsesMargin() {
        val session = ManagedSession(
            serverBase = "https://livedock.example",
            deviceId = "device",
            deviceName = "APP",
            username = "viewer",
            accessToken = "access",
            accessExpiresAt = 120_000L,
            refreshToken = "refresh",
            refreshExpiresAt = 1_000_000L,
            playbackUsername = "dev_device",
            playbackPassword = "playback",
            playbackExpiresAt = 1_000_000L
        )
        assertTrue(session.accessNeedsRefresh(40_000L))
        assertFalse(session.accessNeedsRefresh(10_000L))
    }

    @Test
    fun activeCatalogIgnoresDisabledCameras() {
        val catalog = ManagedCatalog(
            version = "v1",
            fetchedAtMillis = 1L,
            cameras = listOf(
                ManagedCamera("1", "Ativa", true, "livedock-1", "rtsp://gateway/livedock-1"),
                ManagedCamera("2", "Desativada", false, "livedock-2", "rtsp://gateway/livedock-2")
            )
        )
        assertEquals(setOf("1"), catalog.activeById().keys)
        assertNull(catalog.activeById()["2"])
    }
}
