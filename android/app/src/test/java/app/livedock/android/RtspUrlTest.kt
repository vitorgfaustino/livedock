package app.livedock.android

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Test

class RtspUrlTest {
    @Test
    fun keepsRtspEndpointWithoutCredentials() {
        val url = "rtsp://camera.example:8554/live"
        assertEquals(url, sanitizeRtspUrlForStorage(url))
    }

    @Test
    fun removesUserAndPassword() {
        val result = sanitizeRtspUrlForStorage("rtsp://viewer:fictional-pass@camera.example/live")
        assertEquals("rtsp://camera.example/live", result)
        assertFalse(result.contains("fictional-pass"))
    }

    @Test
    fun removesUserWithoutPassword() {
        assertEquals("rtsp://camera.example/live", sanitizeRtspUrlForStorage("rtsp://viewer@camera.example/live"))
    }

    @Test
    fun removesEncodedCredentialsAndKeepsEncodedPath() {
        val result = sanitizeRtspUrlForStorage("rtsp://view%40er:fictional%3Apass@camera.example/a%2Fb%20c")
        assertEquals("rtsp://camera.example/a%2Fb%20c", result)
        assertFalse(result.contains("fictional%3Apass"))
    }

    @Test
    fun removesQueryAndFragmentWithoutChangingPath() {
        assertEquals(
            "rtsp://camera.example/live;channel=1",
            sanitizeRtspUrlForStorage("rtsp://camera.example/live;channel=1?token=sample#fragment")
        )
    }

    @Test
    fun keepsIpv6BracketsAndPort() {
        val url = "rtsp://[2001:db8::1]:8554/live"
        assertEquals(url, sanitizeRtspUrlForStorage(url))
    }

    @Test
    fun keepsRtspsSchemeForStorage() {
        val url = "rtsps://camera.example/live"
        assertEquals(url, sanitizeRtspUrlForStorage(url))
    }

    @Test
    fun emptyInputHasNoEndpoint() {
        assertEquals("", sanitizeRtspUrlForStorage(""))
        assertEquals("", sanitizeRtspUrlForStorage("   "))
    }

    @Test
    fun rejectsMissingHostInvalidSyntaxAndUnsupportedScheme() {
        listOf("camera.example", "rtsp:///live", "rtsp://camera.example/live preview", "https://camera.example/live")
            .forEach { assertEquals("", sanitizeRtspUrlForStorage(it)) }
    }
}
