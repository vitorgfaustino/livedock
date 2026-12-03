package app.livedock.android.managed

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import java.net.URI

class ManagedHlsEndpointTest {
    @Test
    fun deviceMediaIsBoundToHttpsServerAndGrantedStream() {
        val endpoint = ManagedHlsEndpoint(ManagedServer.parse("https://example.com:8443/livedock"), "livedock-fixture-sub")
        val directory = "https://example.com:8443/livedock/api/v1/devices/media/hls/livedock-fixture-sub/"
        assertEquals(directory + "index.m3u8", endpoint.playbackUrl)
        assertTrue(endpoint.allows(URI(directory + "seg-1.mp4")))
        for (url in listOf(
            directory.replace("https", "http") + "seg-1.mp4",
            directory.replace("8443", "443") + "seg-1.mp4",
            directory.replace("example.com", "example.net") + "seg-1.mp4",
            directory.replace("example.com", "viewer@example.com") + "seg-1.mp4",
            directory.replace("fixture-sub", "fixture") + "seg-1.mp4",
            directory + "../livedock-fixture/seg-1.mp4",
            directory + "%2e%2e.mp4",
            directory + "seg-1.mp4?key=unexpected",
            directory + "seg-1.mp4#time"
        )) assertFalse(url, endpoint.allows(URI(url)))
    }
}
