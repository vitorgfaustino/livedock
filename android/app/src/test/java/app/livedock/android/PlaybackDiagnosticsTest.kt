package app.livedock.android

import androidx.media3.common.PlaybackException
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class PlaybackDiagnosticsTest {
    @Test
    fun callbackGateRejectsCallbacksFromOldPlayers() {
        val gate = CallbackGate()
        val first = gate.next()
        assertTrue(gate.isCurrent(first))
        val second = gate.next()
        assertFalse(gate.isCurrent(first))
        assertTrue(gate.isCurrent(second))
        gate.invalidate()
        assertFalse(gate.isCurrent(second))
        assertFalse(gate.isCurrent(0))
    }

    @Test
    fun classifierKeepsTransportFailuresRetryable() {
        assertEquals(
            PlaybackFailure.TRANSIENT,
            playbackFailureKind(PlaybackException.ERROR_CODE_IO_NETWORK_CONNECTION_FAILED)
        )
        assertEquals(
            PlaybackFailure.TRANSIENT,
            playbackFailureKind(PlaybackException.ERROR_CODE_IO_UNSPECIFIED)
        )
        assertEquals(
            PlaybackFailure.TRANSIENT,
            playbackFailureKind(PlaybackException.ERROR_CODE_TIMEOUT)
        )
        assertEquals(
            PlaybackFailure.TRANSIENT,
            playbackFailureKind(PlaybackException.ERROR_CODE_DECODING_FAILED)
        )
        assertEquals(
            PlaybackFailure.TRANSIENT,
            playbackFailureKind(PlaybackException.ERROR_CODE_AUDIO_TRACK_INIT_FAILED)
        )
    }

    @Test
    fun classifierTreatsDecoderAndFormatFailuresAsUnsupported() {
        assertEquals(
            PlaybackFailure.UNSUPPORTED,
            playbackFailureKind(PlaybackException.ERROR_CODE_DECODER_INIT_FAILED)
        )
        assertEquals(
            PlaybackFailure.UNSUPPORTED,
            playbackFailureKind(PlaybackException.ERROR_CODE_DECODING_FORMAT_UNSUPPORTED)
        )
        assertEquals(
            PlaybackFailure.UNSUPPORTED,
            playbackFailureKind(PlaybackException.ERROR_CODE_DECODING_FORMAT_EXCEEDS_CAPABILITIES)
        )
        assertEquals(
            PlaybackFailure.UNSUPPORTED,
            playbackFailureKind(PlaybackException.ERROR_CODE_PARSING_CONTAINER_UNSUPPORTED)
        )
        assertEquals(
            PlaybackFailure.UNSUPPORTED,
            playbackFailureKind(PlaybackException.ERROR_CODE_IO_UNSPECIFIED, codecCause = true)
        )
    }

    @Test
    fun hevcIdentificationCoversTheFormatsUsedByRtp() {
        assertTrue(isHevcCodec("hvc1.1.6.L150"))
        assertTrue(isHevcCodec("hev1.1.6.L150"))
        assertTrue(isHevcCodec("HVC1.2.4.L120.B0"))
        assertTrue(isHevcCodec("hvc3"))
        assertTrue(isHevcCodec(null, "video/hevc"))
        assertFalse(isHevcCodec("avc1.64001F", "video/avc"))
        assertFalse(isHevcCodec(""))
        assertFalse(isHevcCodec(null))
    }

    @Test
    fun errorSanitizerRemovesCredentialsAndQueryTokens() {
        assertEquals(
            "failed rtsp://***@gateway.example:8554/livedock-c1?***",
            sanitizePlaybackError("failed rtsp://user:secret@gateway.example:8554/livedock-c1?token=abc")
        )
        assertEquals(
            "RTSPS blocked rtsp://***@example.invalid/path",
            sanitizePlaybackError("RTSPS blocked rtsp://user:secret@example.invalid/path")
        )
        assertEquals("DESCRIBE 401", sanitizePlaybackError("DESCRIBE 401"))
        assertEquals(null, sanitizePlaybackError(null))
        assertEquals(null, sanitizePlaybackError(""))
    }

    @Test
    fun gridReconnectDelaysRemainBoundedAndSpread() {
        assertEquals(0L, reconnectSlotSpreadMs(0))
        assertEquals(250L, reconnectSlotSpreadMs(1))
        assertEquals(1_250L, reconnectSlotSpreadMs(5))
        assertEquals(1_500L, reconnectSlotSpreadMs(99))
        assertEquals(2_000L, reconnectDelayMsForSlot(1, 0))
        assertEquals(2_250L, reconnectDelayMsForSlot(1, 1))
        assertEquals(3_250L, reconnectDelayMsForSlot(1, 5))
        assertEquals(3_500L, reconnectDelayMsForSlot(1, 99))
        assertEquals(31_250L, reconnectDelayMsForSlot(5, 5))
        assertEquals(1_500L, RECONNECT_SLOT_SPREAD_MAX_MS)
    }
}
