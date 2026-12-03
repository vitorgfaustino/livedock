package app.livedock.android

import org.junit.Assert.assertEquals
import org.junit.Test

class SdpNormalizerTest {
    @Test
    fun replacesEmptyMediaMtxSessionName() {
        val sdp = "v=0\r\no=- 0 0 IN IP4 127.0.0.1\r\ns= \r\nc=IN IP4 0.0.0.0\r\nt=0 0\r\n"
        assertEquals(
            "v=0\r\no=- 0 0 IN IP4 127.0.0.1\r\ns=LiveDock\r\nc=IN IP4 0.0.0.0\r\nt=0 0\r\n",
            normalizeSdpSessionName(sdp)
        )
    }

    @Test
    fun preservesNonEmptySessionNameSemantics() {
        val sdp = "v=0\r\ns=Existing\r\n"
        assertEquals("v=0\r\ns=LiveDock\r\n", normalizeSdpSessionName(sdp))
    }
}
