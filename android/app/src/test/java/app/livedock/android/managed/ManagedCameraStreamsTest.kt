package app.livedock.android.managed

import org.junit.Assert.assertEquals
import org.junit.Test

class ManagedCameraStreamsTest {
    @Test
    fun gridPrefersSubAndIndividualPrefersMain() {
        val camera = ManagedCamera(
            id = "c1",
            name = "Duplex",
            enabled = true,
            path = "livedock-c1",
            endpoint = "rtsp://gateway.example:8554/livedock-c1",
            main = ManagedStream("livedock-c1", "rtsp://gateway.example:8554/livedock-c1"),
            sub = ManagedStream("livedock-c1-sub", "rtsp://gateway.example:8554/livedock-c1-sub")
        )
        assertEquals("livedock-c1-sub", camera.gridStream()?.path)
        assertEquals("livedock-c1", camera.mainStream().path)
    }

    @Test
    fun singleStreamFallsBackToTheAvailablePath() {
        val camera = ManagedCamera(
            id = "c1",
            name = "Only SUB",
            enabled = true,
            path = "livedock-c1",
            endpoint = "rtsp://gateway.example:8554/livedock-c1",
            main = null,
            sub = ManagedStream("livedock-c1", "rtsp://gateway.example:8554/livedock-c1")
        )
        assertEquals("livedock-c1", camera.gridStream()?.path)
        assertEquals("livedock-c1", camera.mainStream().path)
    }
}
