package app.livedock.android

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class PlaybackRecoveryTest {
    @Test
    fun backoffStartsAtTwoSecondsAndCapsAtThirtySeconds() {
        val backoff = ReconnectBackoff()
        assertEquals(0, backoff.attempts)
        assertEquals(listOf(2_000L, 4_000L, 8_000L, 16_000L, 30_000L, 30_000L),
            List(6) { backoff.nextDelayMs() })
        assertEquals(6, backoff.attempts)
    }

    @Test
    fun resetRestartsOnlyTheSelectedBackoff() {
        val first = ReconnectBackoff()
        val second = ReconnectBackoff()
        repeat(4) { first.nextDelayMs() }
        assertEquals(2_000L, second.nextDelayMs())
        first.reset()
        assertEquals(0, first.attempts)
        assertEquals(2_000L, first.nextDelayMs())
        assertEquals(4_000L, second.nextDelayMs())
    }

    @Test
    fun invalidAttemptValuesCannotProduceInvalidDelays() {
        assertEquals(2_000L, reconnectDelayMs(Int.MIN_VALUE))
        assertEquals(2_000L, reconnectDelayMs(0))
        assertEquals(30_000L, reconnectDelayMs(Int.MAX_VALUE))
    }

    @Test
    fun checksEveryTwoSeconds() {
        assertEquals(2_000L, WATCHDOG_INTERVAL_MS)
    }

    @Test
    fun reconnectsOnlyAfterTenSecondsWithoutFrames() {
        assertNull(watchdogRecoveryReason(11_000L, true, 1_000L, 0L, 1_000L))
        assertEquals("no-new-frames", watchdogRecoveryReason(11_001L, true, 1_000L, 0L, 1_000L))
    }

    @Test
    fun reconnectsOnlyAfterFifteenSecondsOfBufferingAfterFirstFrame() {
        assertNull(watchdogRecoveryReason(16_000L, true, 1_000L, 1_000L, 15_000L))
        assertEquals("buffering-15s", watchdogRecoveryReason(16_001L, true, 1_000L, 1_000L, 15_000L))
    }

    @Test
    fun usesConnectionDeadlineBeforeFirstFrameRegardlessOfRecentBuffering() {
        assertNull(watchdogRecoveryReason(31_000L, false, 1_000L, 30_000L, 1_000L))
        assertEquals("connect-timeout", watchdogRecoveryReason(31_001L, false, 1_000L, 30_000L, 1_000L))
    }

    @Test
    fun preservesBufferingReasonWhenBothConnectionDeadlinesExpire() {
        assertEquals("buffering-30s", watchdogRecoveryReason(31_001L, false, 1_000L, 1_000L, 1_000L))
    }

    @Test
    fun canDetectMissingFramesBeforeTheBufferingDeadline() {
        assertEquals("no-new-frames", watchdogRecoveryReason(12_000L, true, 500L, 1_000L, 1_000L))
    }

    @Test
    fun missingTimestampsDoNotRequestRecovery() {
        assertNull(watchdogRecoveryReason(100_000L, false, 0L, 0L, 0L))
        assertNull(watchdogRecoveryReason(100_000L, true, 0L, 0L, 0L))
    }

    @Test
    fun stabilityRequiresThirtySecondsAndAnInitializedTimestamp() {
        assertFalse(hasReachedStablePlayback(100_000L, 0L))
        assertFalse(hasReachedStablePlayback(30_999L, 1_000L))
        assertTrue(hasReachedStablePlayback(31_000L, 1_000L))
    }
}
